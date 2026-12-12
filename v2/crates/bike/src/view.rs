//! Generic 2D scene primitives and view builders for placed bicycles and sub-trees.
//!
//! [`Scene`] and its layers are plain, serialization-friendly world-space
//! drawing values decoupled from any particular chart layout or SVG renderer.

use std::collections::{BTreeMap, VecDeque};

use crate::assembly::{BikeLoad, GroundPlacement, find_unique_feature_link, place_on_ground};
use crate::error::BikeError;
use crate::features::{FeatureKind, FeatureName};
use crate::geometry::{Heading, PartLocal, Point, Pose, Transform, Vector, World};
use crate::load_state::LoadState;
use crate::reach::{BrpParallelogram, CockpitReach};
use crate::sketch::{LayerStyle, LinkSketches, Shape, StyleRole};
use crate::units::{Deg, Mm};
use kinematics::{Configuration, JointMotion, JointRole, JointValue, Placement, Tree};

/// World-space text annotation placed in a [`SceneLayer`].
#[derive(Clone, Debug, PartialEq)]
pub struct SceneLabel {
    /// Anchor position in [`World`].
    pub point: Point<World>,
    /// Text to display near `point`.
    pub text: String,
    /// Semantic role governing text color.
    pub role: StyleRole,
}

/// Named group of 2D primitives sharing a [`LayerStyle`] and optional legend entry.
#[derive(Clone, Debug, PartialEq)]
pub struct SceneLayer {
    /// Machine-readable layer identifier (such as a link name, `"ground"`, or `"joints"`).
    pub name: String,
    /// Optional human-readable label included in the legend when present.
    pub legend_label: Option<String>,
    /// Style hints applied across this layer's primitives.
    pub style: LayerStyle,
    /// World-space geometry primitives in draw order.
    pub shapes: Vec<Shape<World>>,
    /// World-space text labels attached to this layer.
    pub labels: Vec<SceneLabel>,
}

/// Validated axis-aligned bounding box in [`World`] with `min.x() < max.x()`
/// and `min.y() < max.y()`.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct WorldBounds {
    min: Point<World>,
    max: Point<World>,
}

impl WorldBounds {
    /// Builds validated [`WorldBounds`] requiring strictly positive width and height.
    ///
    /// # Errors
    ///
    /// Returns [`BikeError::InvalidInput`] if `min.x() >= max.x()` or `min.y() >= max.y()`.
    pub fn new(min: Point<World>, max: Point<World>) -> Result<Self, BikeError> {
        if min.x() >= max.x() || min.y() >= max.y() {
            return Err(BikeError::InvalidInput(format!(
                "world bounds must satisfy min < max on both axes, got ({}, {})..({}, {})",
                min.x(),
                min.y(),
                max.x(),
                max.y()
            )));
        }
        Ok(Self { min, max })
    }

    /// Lower-left corner `(min_x, min_y)` in [`World`].
    pub const fn min(self) -> Point<World> {
        self.min
    }

    /// Upper-right corner `(max_x, max_y)` in [`World`].
    pub const fn max(self) -> Point<World> {
        self.max
    }
}

/// Zoomed viewport camera over the enclosing [`Scene`]'s layers, with optional
/// detail labels shown inside the zoomed region.
#[derive(Clone, Debug, PartialEq)]
pub struct SceneInset {
    /// Heading displayed at the top of the zoomed panel.
    pub title: String,
    /// Explicit world-space `(min, max)` window for the inset camera.
    pub bounds: WorldBounds,
    /// Additional world-space labels shown inside the zoomed inset.
    pub labels: Vec<SceneLabel>,
}

/// Plain, serialization-friendly 2D scene ready for any renderer backend.
#[derive(Clone, Debug, PartialEq)]
pub struct Scene {
    /// Primary diagram title.
    pub title: String,
    /// Secondary subtitle line (load state, units, configuration summary).
    pub subtitle: String,
    /// Ordered layers drawn back-to-front.
    pub layers: Vec<SceneLayer>,
    /// Optional explicit world-space `(min, max)` framing bounds for the main panel.
    pub view_bounds: Option<WorldBounds>,
    /// Optional zoomed inset camera rendered alongside the main view.
    pub inset: Option<SceneInset>,
}

impl Scene {
    /// Creates a [`Scene`] with the given title, subtitle, and layers.
    pub fn new(
        title: impl Into<String>,
        subtitle: impl Into<String>,
        layers: Vec<SceneLayer>,
    ) -> Self {
        Self {
            title: title.into(),
            subtitle: subtitle.into(),
            layers,
            view_bounds: None,
            inset: None,
        }
    }

    /// Returns the tight axis-aligned bounding box `(min, max)` across all shapes and labels,
    /// or `None` if the scene has no geometry.
    pub fn bounds(&self) -> Option<(Point<World>, Point<World>)> {
        let mut acc = BoundsAcc::default();
        for layer in &self.layers {
            for shape in &layer.shapes {
                acc.include_shape(shape);
            }
            for label in &layer.labels {
                acc.include_point(label.point);
            }
        }
        acc.finish()
    }
}

fn require_link_sketches<'a, Data>(
    tree: &Tree<Data>,
    sketches: &'a LinkSketches,
) -> Result<Vec<(&'a crate::sketch::PartSketch, usize, String)>, BikeError> {
    let mut resolved = Vec::with_capacity(tree.links().len());
    for (idx, link) in tree.links().iter().enumerate() {
        let sketch = sketches.get(link.name()).ok_or_else(|| {
            BikeError::InvalidInput(format!("missing sketch for link {}", link.name()))
        })?;
        resolved.push((sketch, idx, link.name().to_owned()));
    }
    Ok(resolved)
}

fn joint_attachment_points<Data, Space>(
    tree: &Tree<Data>,
    joint: &kinematics::Joint,
    link_tf: impl Fn(&str) -> Result<Transform<PartLocal, Space>, BikeError>,
) -> Result<(Point<Space>, Point<Space>), BikeError> {
    let parent_link = tree.link(&joint.parent().link).ok_or_else(|| {
        BikeError::InvalidInput(format!(
            "joint {} names missing parent link {}",
            joint.name(),
            joint.parent().link
        ))
    })?;
    let child_link = tree.link(&joint.child().link).ok_or_else(|| {
        BikeError::InvalidInput(format!(
            "joint {} names missing child link {}",
            joint.name(),
            joint.child().link
        ))
    })?;
    let parent_frame = parent_link.frame(&joint.parent().frame).ok_or_else(|| {
        BikeError::InvalidInput(format!(
            "joint {} names missing parent frame {}.{}",
            joint.name(),
            joint.parent().link,
            joint.parent().frame
        ))
    })?;
    let child_frame = child_link.frame(&joint.child().frame).ok_or_else(|| {
        BikeError::InvalidInput(format!(
            "joint {} names missing child frame {}.{}",
            joint.name(),
            joint.child().link,
            joint.child().frame
        ))
    })?;
    let p_pt = link_tf(&joint.parent().link)?.apply_point(parent_frame.pose().origin());
    let c_pt = link_tf(&joint.child().link)?.apply_point(child_frame.pose().origin());
    Ok((p_pt, c_pt))
}

fn build_joints_layer<Data>(
    tree: &Tree<Data>,
    label_joints: bool,
    link_tf: impl Fn(&str) -> Result<Transform<PartLocal, World>, BikeError>,
) -> Result<SceneLayer, BikeError> {
    let mut shapes = Vec::new();
    let mut labels = Vec::new();
    for joint in tree.joints() {
        let (p_pt, c_pt) = joint_attachment_points(tree, joint, &link_tf)?;
        if p_pt.distance_to(c_pt) > Mm::from_const(0.5) {
            shapes.push(Shape::Marker {
                point: p_pt,
                label: None,
                role: StyleRole::Joint,
            });
            shapes.push(Shape::Segment {
                start: p_pt,
                end: c_pt,
                role: StyleRole::Guide,
            });
            shapes.push(Shape::Marker {
                point: c_pt,
                label: None,
                role: StyleRole::Joint,
            });
            if label_joints {
                labels.push(SceneLabel {
                    point: p_pt + (c_pt - p_pt).scale(0.5),
                    text: joint.name().to_owned(),
                    role: StyleRole::Joint,
                });
            }
        } else {
            shapes.push(Shape::Marker {
                point: p_pt,
                label: label_joints.then(|| joint.name().to_owned()),
                role: StyleRole::Joint,
            });
        }
    }
    Ok(SceneLayer {
        name: "joints".into(),
        legend_label: None,
        style: LayerStyle::neutral(),
        shapes,
        labels,
    })
}

/// Builds a full-bicycle [`Scene`] from a [`GroundPlacement`] and its part [`LinkSketches`].
///
/// Includes a `"ground"` layer with the ground line and tire contacts, one layer
/// per link in tree order, and a `"joints"` layer marking kinematic attachments
/// and prismatic slide offsets.
///
/// # Errors
///
/// Returns [`BikeError::InvalidInput`] if any link in `placement.tree()` is missing
/// from `sketches` or `placement`.
pub fn assembled_view(
    title: impl Into<String>,
    subtitle: impl Into<String>,
    placement: &GroundPlacement,
    sketches: &LinkSketches,
) -> Result<Scene, BikeError> {
    let tree = placement.tree();
    let link_entries = require_link_sketches(tree, sketches)?;
    let rear_contact = placement.rear_tire_contact().point();
    let front_contact = placement.front_tire_contact().point();
    let ground_y = rear_contact.y();
    let pad = Mm::from_const(120.0);
    let ground_left = rear_contact.x().min(front_contact.x()).checked_sub(pad)?;
    let ground_right = rear_contact.x().max(front_contact.x()).checked_add(pad)?;

    let mut layers = Vec::with_capacity(link_entries.len() + 2);
    layers.push(SceneLayer {
        name: "ground".into(),
        legend_label: None,
        style: LayerStyle::neutral(),
        shapes: vec![
            Shape::Segment {
                start: Point::new(ground_left, ground_y),
                end: Point::new(ground_right, ground_y),
                role: StyleRole::Ground,
            },
            Shape::Marker {
                point: rear_contact,
                label: None,
                role: StyleRole::Ground,
            },
            Shape::Marker {
                point: front_contact,
                label: None,
                role: StyleRole::Ground,
            },
        ],
        labels: Vec::new(),
    });

    for (sketch, idx, name) in link_entries {
        let tf = placement.link_in_world(&name).ok_or_else(|| {
            BikeError::InvalidInput(format!("link {name} is missing from placement"))
        })?;
        layers.push(SceneLayer {
            name: name.clone(),
            legend_label: Some(name),
            style: LayerStyle::solid(idx),
            shapes: sketch.transform(tf),
            labels: Vec::new(),
        });
    }

    let joints_layer = build_joints_layer(tree, false, |link| {
        placement.link_in_world(link).ok_or_else(|| {
            BikeError::InvalidInput(format!("link {link} is missing from placement"))
        })
    })?;
    layers.push(joints_layer);

    Ok(Scene::new(title, subtitle, layers))
}

/// Builds a [`Scene`] for any placed sub-tree in its base link's coordinate frame.
///
/// # Errors
///
/// Returns [`BikeError::InvalidInput`] if any link in `tree` is missing from
/// `sketches` or `placement`.
pub fn subtree_view<Data>(
    title: impl Into<String>,
    subtitle: impl Into<String>,
    tree: &Tree<Data>,
    placement: &Placement,
    sketches: &LinkSketches,
) -> Result<Scene, BikeError> {
    let link_entries = require_link_sketches(tree, sketches)?;
    let base_to_view = Transform::<PartLocal, World>::from_origin_pose(Pose::at_origin());
    let mut layers = Vec::with_capacity(link_entries.len() + 1);

    for (sketch, idx, name) in link_entries {
        let link_in_base = placement.link_in_base(&name).ok_or_else(|| {
            BikeError::InvalidInput(format!("link {name} is missing from placement"))
        })?;
        layers.push(SceneLayer {
            name: name.clone(),
            legend_label: Some(name),
            style: LayerStyle::solid(idx),
            shapes: sketch.transform(link_in_base.compose(base_to_view)),
            labels: Vec::new(),
        });
    }

    let joints_layer = build_joints_layer(tree, true, |link| {
        placement
            .link_in_base(link)
            .map(|tf| tf.compose(base_to_view))
            .ok_or_else(|| {
                BikeError::InvalidInput(format!("link {link} is missing from placement"))
            })
    })?;
    layers.push(joints_layer);

    Ok(Scene::new(title, subtitle, layers))
}

/// Separation settings for [`exploded_view`].
#[derive(Clone, Debug, PartialEq)]
pub struct ExplodeOptions {
    separation: Mm,
    joint_directions: BTreeMap<String, Heading<World>>,
}

impl ExplodeOptions {
    /// Creates [`ExplodeOptions`] with uniform per-joint separation in millimeters.
    ///
    /// # Errors
    ///
    /// Returns [`BikeError::InvalidInput`] if `separation` is negative.
    pub fn new(separation: Mm) -> Result<Self, BikeError> {
        if separation < Mm::ZERO {
            return Err(BikeError::InvalidInput(format!(
                "explode separation must be non-negative, got {separation}"
            )));
        }
        Ok(Self {
            separation,
            joint_directions: BTreeMap::new(),
        })
    }

    /// Overrides the world-space separation direction used for `joint_name`.
    #[must_use]
    pub fn with_joint_direction(
        mut self,
        joint_name: impl Into<String>,
        heading: Heading<World>,
    ) -> Self {
        self.joint_directions.insert(joint_name.into(), heading);
        self
    }

    /// Returns the per-joint separation distance in millimeters.
    pub const fn separation(&self) -> Mm {
        self.separation
    }

    /// Returns any explicit per-joint separation direction overrides.
    pub fn joint_directions(&self) -> &BTreeMap<String, Heading<World>> {
        &self.joint_directions
    }
}

impl Default for ExplodeOptions {
    fn default() -> Self {
        Self {
            separation: Mm::from_const(60.0),
            joint_directions: BTreeMap::new(),
        }
    }
}

fn default_explode_direction(
    parent_link_in_world: Transform<PartLocal, World>,
    parent_pose_world: Pose<World>,
    child_kind: FeatureKind,
) -> Heading<World> {
    match child_kind {
        FeatureKind::WheelHub { .. } | FeatureKind::BbShellSeat { .. } => {
            Heading::new(Deg::from_const(-90.0))
        }
        FeatureKind::SaddleRails { .. } => parent_pose_world.heading().turn(Deg::from_const(90.0)),
        // `SeatpostLinkageBase` points along the downward/rearward sag-compression vector, so
        // explode along the seatpost shaft's local +Y axis to lift `seatpost_cradle` outward.
        FeatureKind::SeatpostLinkageSlider { .. } => parent_link_in_world
            .apply_pose(Pose::new(
                Point::origin(),
                Heading::new(Deg::from_const(90.0)),
            ))
            .heading(),
        _ => parent_pose_world.heading(),
    }
}

/// Builds an exploded assembly [`Scene`] by pulling each child sub-tree away
/// from its parent along the joint's assembly axis.
///
/// # Errors
///
/// Returns [`BikeError::InvalidInput`] if any link in `placement.tree()` is
/// missing from `sketches` or `placement`.
pub fn exploded_view(
    title: impl Into<String>,
    subtitle: impl Into<String>,
    placement: &GroundPlacement,
    sketches: &LinkSketches,
    options: &ExplodeOptions,
) -> Result<Scene, BikeError> {
    let tree = placement.tree();
    let link_entries = require_link_sketches(tree, sketches)?;

    let mut children_by_parent: BTreeMap<&str, Vec<&kinematics::Joint>> = BTreeMap::new();
    for joint in tree.joints() {
        children_by_parent
            .entry(joint.parent().link.as_str())
            .or_default()
            .push(joint);
    }

    let mut offsets: BTreeMap<&str, Vector<World>> = BTreeMap::new();
    let mut parent_joint_by_child: BTreeMap<&str, &str> = BTreeMap::new();
    offsets.insert(tree.base_name(), Vector::new(Mm::ZERO, Mm::ZERO));
    let mut queue = VecDeque::from([tree.base_name()]);
    let mut guide_shapes = Vec::new();

    while let Some(parent_name) = queue.pop_front() {
        let parent_offset = offsets[parent_name];
        let Some(joints) = children_by_parent.get(parent_name) else {
            continue;
        };
        for &joint in joints {
            let child_name = joint.child().link.as_str();
            let parent_tf = placement.link_in_world(parent_name).ok_or_else(|| {
                BikeError::InvalidInput(format!("link {parent_name} is missing from placement"))
            })?;
            let child_tf = placement.link_in_world(child_name).ok_or_else(|| {
                BikeError::InvalidInput(format!("link {child_name} is missing from placement"))
            })?;
            let parent_frame = tree
                .link(parent_name)
                .and_then(|l| l.frame(&joint.parent().frame))
                .ok_or_else(|| {
                    BikeError::InvalidInput(format!(
                        "joint {} missing parent frame {}.{}",
                        joint.name(),
                        parent_name,
                        joint.parent().frame
                    ))
                })?;
            let child_frame = tree
                .link(child_name)
                .and_then(|l| l.frame(&joint.child().frame))
                .ok_or_else(|| {
                    BikeError::InvalidInput(format!(
                        "joint {} missing child frame {}.{}",
                        joint.name(),
                        child_name,
                        joint.child().frame
                    ))
                })?;

            let parent_pose_world = parent_tf.apply_pose(parent_frame.pose());
            let child_pose_world = child_tf.apply_pose(child_frame.pose());
            let dir = options
                .joint_directions
                .get(joint.name())
                .copied()
                .unwrap_or_else(|| {
                    default_explode_direction(parent_tf, parent_pose_world, *child_frame.data())
                });
            let child_offset = parent_offset + Vector::along(dir, options.separation);
            offsets.insert(child_name, child_offset);
            parent_joint_by_child.insert(child_name, joint.name());
            queue.push_back(child_name);

            let p_exploded = parent_pose_world.origin() + parent_offset;
            let c_exploded = child_pose_world.origin() + child_offset;
            guide_shapes.push(Shape::Marker {
                point: p_exploded,
                label: None,
                role: StyleRole::Joint,
            });
            if p_exploded.distance_to(c_exploded) > Mm::from_const(1.0) {
                guide_shapes.push(Shape::Segment {
                    start: p_exploded,
                    end: c_exploded,
                    role: StyleRole::Guide,
                });
                guide_shapes.push(Shape::Marker {
                    point: c_exploded,
                    label: None,
                    role: StyleRole::Joint,
                });
            }
        }
    }

    let mut layers = Vec::with_capacity(link_entries.len() + 1);
    for (sketch, idx, name) in link_entries {
        let link_in_world = placement.link_in_world(&name).ok_or_else(|| {
            BikeError::InvalidInput(format!("link {name} is missing from placement"))
        })?;
        let offset = offsets.get(name.as_str()).copied().ok_or_else(|| {
            BikeError::InvalidInput(format!("link {name} is not reachable from base"))
        })?;
        let shift = Transform::<World, World>::from_origin_pose(Pose::new(
            Point::origin() + offset,
            Heading::new(Deg::ZERO),
        ));
        let legend_label = match parent_joint_by_child.get(name.as_str()) {
            Some(joint_name) => format!("{name} ({joint_name})"),
            None => format!("{name} (base)"),
        };
        layers.push(SceneLayer {
            name,
            legend_label: Some(legend_label),
            style: LayerStyle::solid(idx),
            shapes: sketch.transform(link_in_world.compose(shift)),
            labels: Vec::new(),
        });
    }

    layers.push(SceneLayer {
        name: "guides".into(),
        legend_label: None,
        style: LayerStyle::neutral(),
        shapes: guide_shapes,
        labels: Vec::new(),
    });

    Ok(Scene::new(title, subtitle, layers))
}

/// One ground placement included in [`placement_overlay_view`].
#[derive(Clone, Debug)]
pub struct PlacementOverlayEntry<'a> {
    /// Legend label identifying this placement in the overlay.
    pub label: String,
    /// Ground placement to draw.
    pub placement: &'a GroundPlacement,
    /// Style applied across every link of this placement.
    pub style: LayerStyle,
}

/// Overlays multiple [`GroundPlacement`]s of the same kinematic tree on a shared canvas.
///
/// Each entry becomes one [`SceneLayer`] containing all its links and ground line,
/// followed by a `"highlights"` layer plotting `highlight_features` across entries
/// and marking first-to-last displacements larger than `0.1 mm`.
///
/// # Errors
///
/// Returns [`BikeError::InvalidInput`] if `entries` is empty, if entries use
/// different kinematic trees, or if any link sketch or highlighted feature is missing.
pub fn placement_overlay_view(
    title: impl Into<String>,
    subtitle: impl Into<String>,
    sketches: &LinkSketches,
    entries: &[PlacementOverlayEntry<'_>],
    highlight_features: &[FeatureName],
) -> Result<Scene, BikeError> {
    let first_entry = entries
        .first()
        .ok_or_else(|| BikeError::InvalidInput("overlay requires at least one placement".into()))?;
    let tree = first_entry.placement.tree();
    let link_entries = require_link_sketches(tree, sketches)?;

    for entry in entries.iter().skip(1) {
        if entry.placement.tree() != tree {
            return Err(BikeError::InvalidInput(
                "overlay placements must share the same kinematic tree".into(),
            ));
        }
    }

    let mut layers = Vec::with_capacity(entries.len() + 1);
    let pad = Mm::from_const(100.0);
    for (idx, entry) in entries.iter().enumerate() {
        let mut shapes = Vec::new();
        let rear_contact = entry.placement.rear_tire_contact().point();
        let front_contact = entry.placement.front_tire_contact().point();
        let ground_y = rear_contact.y();
        shapes.push(Shape::Segment {
            start: Point::new(
                rear_contact.x().min(front_contact.x()).checked_sub(pad)?,
                ground_y,
            ),
            end: Point::new(
                rear_contact.x().max(front_contact.x()).checked_add(pad)?,
                ground_y,
            ),
            role: StyleRole::Ground,
        });
        for (sketch, _, name) in &link_entries {
            let tf = entry.placement.link_in_world(name).ok_or_else(|| {
                BikeError::InvalidInput(format!("link {name} is missing from placement"))
            })?;
            for shape in sketch.transform(tf) {
                shapes.push(match shape {
                    Shape::Marker { point, role, .. } => Shape::Marker {
                        point,
                        label: None,
                        role,
                    },
                    other => other,
                });
            }
        }
        layers.push(SceneLayer {
            name: format!("overlay_{idx}"),
            legend_label: Some(entry.label.clone()),
            style: entry.style,
            shapes,
            labels: Vec::new(),
        });
    }

    if !highlight_features.is_empty() {
        let mut shapes = Vec::new();
        let mut labels = Vec::new();
        for &feature in highlight_features {
            let link = find_unique_feature_link(tree, feature)?;
            let mut pts = Vec::with_capacity(entries.len());
            for entry in entries {
                let pt = entry.placement.feature_point(link, feature)?.point();
                pts.push(pt);
                shapes.push(Shape::Marker {
                    point: pt,
                    label: None,
                    role: StyleRole::Highlight,
                });
            }
            if let (Some(&first), Some(&last)) = (pts.first(), pts.last()) {
                let delta = first.distance_to(last);
                if delta > Mm::from_const(0.1) {
                    shapes.push(Shape::Segment {
                        start: first,
                        end: last,
                        role: StyleRole::Highlight,
                    });
                    let mid = first + (last - first).scale(0.5);
                    labels.push(SceneLabel {
                        point: mid,
                        text: format!("{feature:?} Δ{:.1} mm", delta.value()),
                        role: StyleRole::Highlight,
                    });
                } else {
                    labels.push(SceneLabel {
                        point: first,
                        text: format!("{feature:?}"),
                        role: StyleRole::Highlight,
                    });
                }
            }
        }
        layers.push(SceneLayer {
            name: "highlights".into(),
            legend_label: None,
            style: LayerStyle::neutral(),
            shapes,
            labels,
        });
    }

    Ok(Scene::new(title, subtitle, layers))
}

/// Shared reference frame used to align distinct bicycles in [`compare_bikes_view`].
#[derive(Copy, Clone, Debug, Eq, PartialEq)]
pub enum OverlayAlignment {
    /// Aligns every bicycle so its [`FeatureName::BbSpindle`] sits at `(0, 0)`.
    BottomBracketSpindle,
    /// Aligns every bicycle so its placed [`FeatureName::Brp`] sits at `(0, 0)`
    /// in both `Dynamic` and `Static` views, making `RearLimit` rail stops directly visible.
    PlacedBrp,
    /// Aligns every bicycle so its [`FeatureName::BbSpindle`] sits at `x = 0`
    /// and its leveled tire contacts sit on `y = 0`.
    GroundAndBottomBracketX,
}

/// 1:1 camera framing region for [`compare_bikes_view`].
#[derive(Copy, Clone, Debug, Eq, PartialEq)]
pub enum ViewRegion {
    /// Leaves [`Scene::view_bounds`] as `None` so the renderer frames the entire bicycle.
    FullBike,
    /// Crops [`Scene::view_bounds`] around the aligned saddle, BRP envelope, and target BRP.
    SaddleEnvelope,
    /// Crops [`Scene::view_bounds`] around the aligned cockpit, stem/bar reach, and target grip.
    CockpitEnvelope,
}

/// One placed dynamic bicycle and optional reach envelopes included in [`ComparisonOverlay::Dynamic`].
#[derive(Clone, Debug)]
pub struct DynamicBikeOverlayEntry<'a> {
    /// Legend label identifying this build in the comparison overlay.
    pub label: String,
    /// Grounded dynamic placement of this bicycle.
    pub placement: &'a GroundPlacement,
    /// Link sketches matching `placement.tree()`.
    pub sketches: &'a LinkSketches,
    /// Series color and stroke/opacity style applied across this build's layers.
    pub style: LayerStyle,
    /// Optional reachable BRP parallelogram in spindle-relative coordinates.
    pub brp_reach: Option<&'a BrpParallelogram>,
    /// Optional reachable cockpit stem/spacer segments in spindle-relative coordinates.
    pub cockpit_reach: Option<&'a CockpitReach>,
}

/// One placed static bicycle included in [`ComparisonOverlay::Static`].
#[derive(Clone, Debug)]
pub struct StaticBikeOverlayEntry<'a> {
    /// Legend label identifying this build in the comparison overlay.
    pub label: String,
    /// Grounded static placement of this bicycle.
    pub placement: &'a GroundPlacement,
    /// Link sketches matching `placement.tree()`.
    pub sketches: &'a LinkSketches,
    /// Series color and stroke/opacity style applied across this build's layers.
    pub style: LayerStyle,
}

/// Load-state-segregated overlay payload for [`compare_bikes_view`].
///
/// Encoding dynamic fit targets and reach envelopes strictly inside [`Self::Dynamic`]
/// makes attaching dynamic overlays to static placements unrepresentable at compile time.
#[derive(Copy, Clone, Debug)]
pub enum ComparisonOverlay<'a> {
    /// Dynamic (seated) placements with optional BRP/cockpit reach envelopes and fit target.
    Dynamic {
        /// Dynamic bike entries to overlay (at least one required).
        entries: &'a [DynamicBikeOverlayEntry<'a>],
        /// Optional dynamic fit target markers and grip ellipse anchored to the first bike's spindle.
        target: Option<&'a FitTargetOverlay>,
    },
    /// Static (unloaded) workshop placements with no dynamic overlays.
    Static {
        /// Static bike entries to overlay (at least one required).
        entries: &'a [StaticBikeOverlayEntry<'a>],
    },
}

/// Plain geometric target or uncertainty ellipse in [`World`], carrying no
/// Layer-3 acceptance or classification semantics.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct TargetEllipse {
    /// Minor semi-axis length in millimeters (must be positive).
    pub semi_minor: Mm,
    /// Major semi-axis length in millimeters (must be positive).
    pub semi_major: Mm,
    /// World heading of the major axis.
    pub major_axis_heading: Heading<World>,
}

impl TargetEllipse {
    /// Rejects non-positive semi-axes.
    ///
    /// # Errors
    ///
    /// Returns [`BikeError::InvalidInput`] if `semi_minor <= 0` or `semi_major <= 0`.
    pub fn validate(self) -> Result<(), BikeError> {
        if self.semi_minor <= Mm::ZERO || self.semi_major <= Mm::ZERO {
            return Err(BikeError::InvalidInput(
                "ellipse semi-axes must be positive".into(),
            ));
        }
        Ok(())
    }
}

/// Optional fit target markers, grip acceptance ellipse, and constant-BRP-height arc
/// overlaid relative to the primary build's dynamic crank spindle in [`compare_bikes_view`].
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct FitTargetOverlay {
    /// Spindle-to-BRP target displacement in dynamic [`World`].
    pub brp_offset: Vector<World>,
    /// Spindle-to-grip target displacement in dynamic [`World`].
    pub grip_offset: Vector<World>,
    /// Optional elliptical hand-grip acceptance region centered at `grip_offset`.
    pub grip_ellipse: Option<TargetEllipse>,
    /// When `true`, draws a constant-BRP-height arc of radius `brp_offset.norm()`.
    pub show_brp_arc: bool,
}

fn alignment_anchor_point(
    placement: &GroundPlacement,
    alignment: OverlayAlignment,
) -> Result<Point<World>, BikeError> {
    let spindle_link = find_unique_feature_link(placement.tree(), FeatureName::BbSpindle)?;
    let spindle_pt = placement
        .feature_point(spindle_link, FeatureName::BbSpindle)?
        .point();
    match alignment {
        OverlayAlignment::BottomBracketSpindle => Ok(spindle_pt),
        OverlayAlignment::PlacedBrp => {
            let brp_link = find_unique_feature_link(placement.tree(), FeatureName::Brp)?;
            Ok(placement.feature_point(brp_link, FeatureName::Brp)?.point())
        }
        OverlayAlignment::GroundAndBottomBracketX => {
            let ground_y = placement.rear_tire_contact().point().y();
            Ok(Point::new(spindle_pt.x(), ground_y))
        }
    }
}

fn aligned_ground_segment(
    placement: &GroundPlacement,
    align_tf: Transform<World, World>,
    pad: Mm,
) -> Result<Shape<World>, BikeError> {
    let rear_contact = align_tf.apply_point(placement.rear_tire_contact().point());
    let front_contact = align_tf.apply_point(placement.front_tire_contact().point());
    let ground_y = rear_contact.y();
    Ok(Shape::Segment {
        start: Point::new(
            rear_contact.x().min(front_contact.x()).checked_sub(pad)?,
            ground_y,
        ),
        end: Point::new(
            rear_contact.x().max(front_contact.x()).checked_add(pad)?,
            ground_y,
        ),
        role: StyleRole::Ground,
    })
}

fn padded_world_bounds(
    acc: BoundsAcc,
    min_pad: Mm,
    pad_frac: f64,
) -> Result<Option<WorldBounds>, BikeError> {
    let Some((min_pt, max_pt)) = acc.finish() else {
        return Ok(None);
    };
    let span_x = max_pt.x().value() - min_pt.x().value();
    let span_y = max_pt.y().value() - min_pt.y().value();
    let pad = Mm::try_new((span_x.max(span_y) * pad_frac).max(min_pad.value()))?;
    Ok(Some(WorldBounds::new(
        Point::new(min_pt.x().checked_sub(pad)?, min_pt.y().checked_sub(pad)?),
        Point::new(max_pt.x().checked_add(pad)?, max_pt.y().checked_add(pad)?),
    )?))
}

/// Overlays one or more distinct placed bicycles (with optional dynamic BRP/cockpit
/// reach envelopes and fit target markers) on a shared canvas.
///
/// Unlike [`placement_overlay_view`], each entry may use a different frame, fork,
/// seatpost, or stem tree; entries are aligned according to `alignment`, and
/// [`Scene::view_bounds`] is framed according to `region`.
///
/// # Errors
///
/// Returns [`BikeError::InvalidInput`] if `overlay` has no entries, if any entry is
/// missing link sketches or required alignment features, or if `target` carries an
/// invalid `grip_ellipse` or zero `brp_offset` when `show_brp_arc` is `true`. Returns
/// [`BikeError::LoadStateMismatch`] if any placement's runtime [`LoadState`] disagrees
/// with the selected [`ComparisonOverlay`] variant.
pub fn compare_bikes_view(
    title: impl Into<String>,
    subtitle: impl Into<String>,
    alignment: OverlayAlignment,
    region: ViewRegion,
    overlay: ComparisonOverlay<'_>,
) -> Result<Scene, BikeError> {
    struct CommonEntry<'a> {
        label: &'a str,
        placement: &'a GroundPlacement,
        sketches: &'a LinkSketches,
        style: LayerStyle,
        brp_reach: Option<&'a BrpParallelogram>,
        cockpit_reach: Option<&'a CockpitReach>,
    }

    let (expected_state, target, common_entries): (
        LoadState,
        Option<&FitTargetOverlay>,
        Vec<CommonEntry<'_>>,
    ) = match overlay {
        ComparisonOverlay::Dynamic { entries, target } => (
            LoadState::Dynamic,
            target,
            entries
                .iter()
                .map(|e| CommonEntry {
                    label: &e.label,
                    placement: e.placement,
                    sketches: e.sketches,
                    style: e.style,
                    brp_reach: e.brp_reach,
                    cockpit_reach: e.cockpit_reach,
                })
                .collect(),
        ),
        ComparisonOverlay::Static { entries } => (
            LoadState::Static,
            None,
            entries
                .iter()
                .map(|e| CommonEntry {
                    label: &e.label,
                    placement: e.placement,
                    sketches: e.sketches,
                    style: e.style,
                    brp_reach: None,
                    cockpit_reach: None,
                })
                .collect(),
        ),
    };

    if common_entries.is_empty() {
        return Err(BikeError::InvalidInput(
            "bike comparison overlay requires at least one entry".into(),
        ));
    }
    for entry in &common_entries {
        if entry.placement.load_state() != expected_state {
            return Err(BikeError::LoadStateMismatch {
                expected: expected_state,
                actual: entry.placement.load_state(),
            });
        }
    }
    if let Some(t) = target {
        if let Some(ellipse) = t.grip_ellipse {
            ellipse.validate()?;
        }
        if t.show_brp_arc && t.brp_offset.norm() <= Mm::ZERO {
            return Err(BikeError::InvalidInput(
                "fit target BRP offset must be non-zero when show_brp_arc is enabled".into(),
            ));
        }
    }

    struct ResolvedEntry<'a> {
        entry: CommonEntry<'a>,
        link_entries: Vec<(&'a crate::sketch::PartSketch, usize, String)>,
        align_tf: Transform<World, World>,
        aligned_spindle: Point<World>,
    }

    let mut resolved = Vec::with_capacity(common_entries.len());
    for entry in common_entries {
        let link_entries = require_link_sketches(entry.placement.tree(), entry.sketches)?;
        let anchor_pt = alignment_anchor_point(entry.placement, alignment)?;
        let shift = Point::origin() - anchor_pt;
        let align_tf = Transform::<World, World>::from_origin_pose(Pose::new(
            Point::origin() + shift,
            Heading::new(Deg::ZERO),
        ));
        let spindle_link =
            find_unique_feature_link(entry.placement.tree(), FeatureName::BbSpindle)?;
        let raw_spindle = entry
            .placement
            .feature_point(spindle_link, FeatureName::BbSpindle)?
            .point();
        let aligned_spindle = align_tf.apply_point(raw_spindle);
        resolved.push(ResolvedEntry {
            entry,
            link_entries,
            align_tf,
            aligned_spindle,
        });
    }

    let pad = Mm::from_const(100.0);
    let mut layers = Vec::new();

    if alignment == OverlayAlignment::GroundAndBottomBracketX {
        let mut min_x = f64::INFINITY;
        let mut max_x = f64::NEG_INFINITY;
        for item in &resolved {
            let rear_x = item
                .align_tf
                .apply_point(item.entry.placement.rear_tire_contact().point())
                .x()
                .value();
            let front_x = item
                .align_tf
                .apply_point(item.entry.placement.front_tire_contact().point())
                .x()
                .value();
            min_x = min_x.min(rear_x.min(front_x));
            max_x = max_x.max(rear_x.max(front_x));
        }
        let ground_seg = Shape::Segment {
            start: Point::new(Mm::try_new(min_x)?.checked_sub(pad)?, Mm::ZERO),
            end: Point::new(Mm::try_new(max_x)?.checked_add(pad)?, Mm::ZERO),
            role: StyleRole::Ground,
        };
        layers.push(SceneLayer {
            name: "ground".into(),
            legend_label: None,
            style: LayerStyle::neutral(),
            shapes: vec![ground_seg],
            labels: Vec::new(),
        });
    }

    for (idx, item) in resolved.iter().enumerate() {
        if let Some(para) = item.entry.brp_reach {
            layers.push(SceneLayer {
                name: format!("brp_reach_{idx}"),
                legend_label: None,
                style: LayerStyle::new(item.entry.style.series_index, 0.35, false)?,
                shapes: vec![Shape::Polygon {
                    points: para
                        .corners()
                        .iter()
                        .map(|&v| item.aligned_spindle + v)
                        .collect(),
                    role: StyleRole::Region,
                }],
                labels: Vec::new(),
            });
        }
        if let Some(cockpit) = item.entry.cockpit_reach {
            let segments: Vec<Shape<World>> = cockpit
                .stem_segments()
                .into_iter()
                .map(|(_, a, b)| Shape::Segment {
                    start: item.aligned_spindle + a,
                    end: item.aligned_spindle + b,
                    role: StyleRole::SecondaryDetail,
                })
                .collect();
            if !segments.is_empty() {
                layers.push(SceneLayer {
                    name: format!("cockpit_reach_{idx}"),
                    legend_label: None,
                    style: LayerStyle::new(item.entry.style.series_index, 0.45, false)?,
                    shapes: segments,
                    labels: Vec::new(),
                });
            }
        }
    }

    for (idx, item) in resolved.iter().enumerate() {
        let mut shapes = Vec::new();
        if alignment != OverlayAlignment::GroundAndBottomBracketX {
            shapes.push(aligned_ground_segment(
                item.entry.placement,
                item.align_tf,
                pad,
            )?);
        }
        for (sketch, _, name) in &item.link_entries {
            let link_in_world = item.entry.placement.link_in_world(name).ok_or_else(|| {
                BikeError::InvalidInput(format!("link {name} is missing from placement"))
            })?;
            let tf = link_in_world.compose(item.align_tf);
            for shape in sketch.transform(tf) {
                shapes.push(match shape {
                    Shape::Marker { point, role, .. } => Shape::Marker {
                        point,
                        label: None,
                        role,
                    },
                    other => other,
                });
            }
        }
        layers.push(SceneLayer {
            name: format!("bike_{idx}"),
            legend_label: Some(item.entry.label.to_owned()),
            style: item.entry.style,
            shapes,
            labels: Vec::new(),
        });
    }

    if let Some(t) = target {
        let anchor_spindle = resolved[0].aligned_spindle;
        let brp_pt = anchor_spindle + t.brp_offset;
        let grip_pt = anchor_spindle + t.grip_offset;
        let mut shapes = Vec::new();
        if t.show_brp_arc
            && let Some(heading) = t.brp_offset.heading()
        {
            shapes.push(Shape::Arc {
                center: anchor_spindle,
                radius: t.brp_offset.norm(),
                start_angle: heading.turn(Deg::from_const(-12.0)).deg(),
                sweep_angle: Deg::from_const(24.0),
                role: StyleRole::Reference,
            });
        }
        if let Some(ellipse) = t.grip_ellipse {
            shapes.push(Shape::Ellipse {
                center: grip_pt,
                semi_major: ellipse.semi_major,
                semi_minor: ellipse.semi_minor,
                major_axis_angle: ellipse.major_axis_heading.deg(),
                role: StyleRole::Region,
            });
        }
        let qualify_primary =
            resolved.len() > 1 && alignment != OverlayAlignment::BottomBracketSpindle;
        let (brp_label, grip_label, legend_label) = if qualify_primary {
            (
                "Target BRP (1st bike)",
                "Target Grip (1st bike)",
                "Target BRP & Grip (1st bike spindle)",
            )
        } else {
            ("Target BRP", "Target Grip", "Target BRP & Grip")
        };
        shapes.push(Shape::Marker {
            point: brp_pt,
            label: Some(brp_label.into()),
            role: StyleRole::Highlight,
        });
        shapes.push(Shape::Marker {
            point: grip_pt,
            label: Some(grip_label.into()),
            role: StyleRole::Highlight,
        });
        layers.push(SceneLayer {
            name: "fit_target".into(),
            legend_label: Some(legend_label.into()),
            style: LayerStyle::neutral(),
            shapes,
            labels: Vec::new(),
        });
    }

    let view_bounds = match region {
        ViewRegion::FullBike => None,
        ViewRegion::SaddleEnvelope => {
            let mut acc = BoundsAcc::default();
            for item in &resolved {
                for (sketch, _, name) in &item.link_entries {
                    if !matches!(name.as_str(), "saddle" | "clamp_head" | "seatpost_cradle") {
                        continue;
                    }
                    if let Some(link_in_world) = item.entry.placement.link_in_world(name) {
                        let tf = link_in_world.compose(item.align_tf);
                        for shape in sketch.transform(tf) {
                            acc.include_shape(&shape);
                        }
                    }
                }
                if let Ok(brp_link) =
                    find_unique_feature_link(item.entry.placement.tree(), FeatureName::Brp)
                    && let Ok(pt) = item
                        .entry
                        .placement
                        .feature_point(brp_link, FeatureName::Brp)
                {
                    acc.include_point(item.align_tf.apply_point(pt.point()));
                }
                if let Some(para) = item.entry.brp_reach {
                    for &corner in &para.corners() {
                        acc.include_point(item.aligned_spindle + corner);
                    }
                }
            }
            if let Some(t) = target {
                acc.include_point(resolved[0].aligned_spindle + t.brp_offset);
            }
            padded_world_bounds(acc, Mm::from_const(35.0), 0.12)?
        }
        ViewRegion::CockpitEnvelope => {
            let mut acc = BoundsAcc::default();
            for item in &resolved {
                let mut has_cockpit_geometry = false;
                for (sketch, _, name) in &item.link_entries {
                    if !matches!(name.as_str(), "upper_headset" | "stem" | "handlebar") {
                        continue;
                    }
                    if let Some(link_in_world) = item.entry.placement.link_in_world(name) {
                        let tf = link_in_world.compose(item.align_tf);
                        for shape in sketch.transform(tf) {
                            acc.include_shape(&shape);
                            has_cockpit_geometry = true;
                        }
                    }
                }
                if let Ok(grip_link) =
                    find_unique_feature_link(item.entry.placement.tree(), FeatureName::HandGrip)
                    && let Ok(pt) = item
                        .entry
                        .placement
                        .feature_point(grip_link, FeatureName::HandGrip)
                {
                    acc.include_point(item.align_tf.apply_point(pt.point()));
                    has_cockpit_geometry = true;
                }
                if let Some(cockpit) = item.entry.cockpit_reach {
                    for (_, a, b) in cockpit.stem_segments() {
                        acc.include_point(item.aligned_spindle + a);
                        acc.include_point(item.aligned_spindle + b);
                        has_cockpit_geometry = true;
                    }
                }
                if !has_cockpit_geometry
                    && let Ok(ht_link) = find_unique_feature_link(
                        item.entry.placement.tree(),
                        FeatureName::HeadTubeTop,
                    )
                    && let Ok(pt) = item
                        .entry
                        .placement
                        .feature_point(ht_link, FeatureName::HeadTubeTop)
                {
                    acc.include_point(item.align_tf.apply_point(pt.point()));
                }
            }
            if let Some(t) = target {
                let grip_pt = resolved[0].aligned_spindle + t.grip_offset;
                acc.include_point(grip_pt);
                if let Some(ellipse) = t.grip_ellipse {
                    acc.include_shape(&Shape::Ellipse {
                        center: grip_pt,
                        semi_major: ellipse.semi_major,
                        semi_minor: ellipse.semi_minor,
                        major_axis_angle: ellipse.major_axis_heading.deg(),
                        role: StyleRole::Region,
                    });
                }
            }
            padded_world_bounds(acc, Mm::from_const(35.0), 0.12)?
        }
    };

    let mut scene = Scene::new(title, subtitle, layers);
    scene.view_bounds = view_bounds;
    Ok(scene)
}

/// Overlays a bicycle's [`LoadState::Static`] and [`LoadState::Dynamic`] placements.
///
/// Highlights the sag-induced displacement of [`FeatureName::FrontAxle`],
/// [`FeatureName::Brp`], and [`FeatureName::HandGrip`].
///
/// # Errors
///
/// Returns [`BikeError::LoadStateMismatch`] if `static_placement` is not static
/// or `dynamic_placement` is not dynamic, or [`BikeError::InvalidInput`] if
/// the placements do not share a tree or sketches are missing.
pub fn static_dynamic_overlay(
    title: impl Into<String>,
    subtitle: impl Into<String>,
    static_placement: &GroundPlacement,
    dynamic_placement: &GroundPlacement,
    sketches: &LinkSketches,
) -> Result<Scene, BikeError> {
    if static_placement.load_state() != LoadState::Static {
        return Err(BikeError::LoadStateMismatch {
            expected: LoadState::Static,
            actual: static_placement.load_state(),
        });
    }
    if dynamic_placement.load_state() != LoadState::Dynamic {
        return Err(BikeError::LoadStateMismatch {
            expected: LoadState::Dynamic,
            actual: dynamic_placement.load_state(),
        });
    }
    placement_overlay_view(
        title,
        subtitle,
        sketches,
        &[
            PlacementOverlayEntry {
                label: "Static (unloaded)".into(),
                placement: static_placement,
                style: LayerStyle::ghost(0),
            },
            PlacementOverlayEntry {
                label: "Dynamic (seated sag)".into(),
                placement: dynamic_placement,
                style: LayerStyle::solid(1),
            },
        ],
        &[
            FeatureName::FrontAxle,
            FeatureName::Brp,
            FeatureName::HandGrip,
        ],
    )
}

fn configuration_with_bb_angle(
    tree: &Tree<FeatureKind>,
    base_config: &Configuration,
    bb_angle: Deg,
) -> Result<Configuration, BikeError> {
    let mut entries = Vec::new();
    for joint in tree.joints() {
        if joint.role() != Some(JointRole::Active) {
            continue;
        }
        let value = if joint.name() == "bottom_bracket" {
            JointValue::Angle(bb_angle)
        } else {
            base_config.get(joint.name()).ok_or_else(|| {
                BikeError::InvalidInput(format!(
                    "base configuration is missing active joint {}",
                    joint.name()
                ))
            })?
        };
        entries.push((joint.name().to_owned(), value));
    }
    Ok(Configuration::new(entries)?)
}

/// Overlays an eccentric-BB bicycle at its minimum and maximum adjustment limits,
/// together with the crank spindle's circular orbit and midpoint marker.
///
/// # Errors
///
/// Returns [`BikeError::InvalidInput`] if `tree` has no bounded `"bottom_bracket"`
/// revolute joint, if the spindle has zero eccentric offset, if `base_config` is
/// missing an active joint, or if any link sketch is missing.
pub fn eccentric_bb_range_overlay(
    title: impl Into<String>,
    subtitle: impl Into<String>,
    tree: &Tree<FeatureKind>,
    load: &BikeLoad,
    base_config: &Configuration,
    sketches: &LinkSketches,
) -> Result<Scene, BikeError> {
    let bb_joint = tree
        .joints()
        .iter()
        .find(|j| j.name() == "bottom_bracket")
        .ok_or_else(|| {
            BikeError::InvalidInput(
                "eccentric bottom bracket overlay requires a bottom_bracket joint".into(),
            )
        })?;
    let (min_deg, max_deg) = match bb_joint.motion() {
        JointMotion::Revolute {
            limits: Some(limits),
        } => limits,
        _ => {
            return Err(BikeError::InvalidInput(
                "eccentric bottom bracket overlay requires a bounded bottom_bracket revolute joint"
                    .into(),
            ));
        }
    };

    let spindle_link = find_unique_feature_link(tree, FeatureName::BbSpindle)?;
    let shell_seat_link = find_unique_feature_link(tree, FeatureName::BbShellSeat)?;
    if spindle_link != shell_seat_link {
        return Err(BikeError::InvalidInput(
            "BbShellSeat and BbSpindle must reside on the same bottom bracket link".into(),
        ));
    }
    let seat_origin = tree
        .link(shell_seat_link)
        .and_then(|l| {
            l.frame(crate::assembly::feature_frame_name(
                FeatureName::BbShellSeat,
            ))
        })
        .ok_or_else(|| BikeError::InvalidInput("missing BbShellSeat frame".into()))?
        .pose()
        .origin();
    let spindle_origin = tree
        .link(spindle_link)
        .and_then(|l| l.frame(crate::assembly::feature_frame_name(FeatureName::BbSpindle)))
        .ok_or_else(|| BikeError::InvalidInput("missing BbSpindle frame".into()))?
        .pose()
        .origin();
    let spindle_offset = seat_origin.distance_to(spindle_origin);
    if spindle_offset <= Mm::ZERO {
        return Err(BikeError::InvalidInput(
            "eccentric bottom bracket overlay requires positive spindle offset".into(),
        ));
    }

    let mid_deg = Deg::try_new((min_deg.value() + max_deg.value()) / 2.0)?;
    let cfg_min = configuration_with_bb_angle(tree, base_config, min_deg)?;
    let cfg_mid = configuration_with_bb_angle(tree, base_config, mid_deg)?;
    let cfg_max = configuration_with_bb_angle(tree, base_config, max_deg)?;

    let placed_min = place_on_ground(tree, &cfg_min, load)?;
    let placed_mid = place_on_ground(tree, &cfg_mid, load)?;
    let placed_max = place_on_ground(tree, &cfg_max, load)?;

    let mut scene = placement_overlay_view(
        title,
        subtitle,
        sketches,
        &[
            PlacementOverlayEntry {
                label: format!("EBB min ({:.0}°)", min_deg.value()),
                placement: &placed_min,
                style: LayerStyle::ghost(0),
            },
            PlacementOverlayEntry {
                label: format!("EBB max ({:.0}°)", max_deg.value()),
                placement: &placed_max,
                style: LayerStyle::solid(1),
            },
        ],
        &[FeatureName::BbSpindle],
    )?;

    let frame_link = find_unique_feature_link(tree, FeatureName::BbShell)?;
    let bb_shell_pose = placed_min.feature_pose(frame_link, FeatureName::BbShell)?;
    let p_min = placed_min
        .feature_point(spindle_link, FeatureName::BbSpindle)?
        .point();
    let p_mid = placed_mid
        .feature_point(spindle_link, FeatureName::BbSpindle)?
        .point();
    let p_max = placed_max
        .feature_point(spindle_link, FeatureName::BbSpindle)?
        .point();

    let sweep = max_deg.checked_sub(min_deg)?;
    scene.layers.push(SceneLayer {
        name: "spindle_orbit".into(),
        legend_label: Some(format!(
            "Spindle orbit (r = {:.1} mm)",
            spindle_offset.value()
        )),
        style: LayerStyle::neutral(),
        shapes: vec![
            Shape::Arc {
                center: bb_shell_pose.origin(),
                radius: spindle_offset,
                start_angle: bb_shell_pose.heading().turn(min_deg).deg(),
                sweep_angle: sweep,
                role: StyleRole::Reference,
            },
            Shape::Marker {
                point: p_min,
                label: Some(format!("min {:.0}°", min_deg.value())),
                role: StyleRole::Highlight,
            },
            Shape::Marker {
                point: p_mid,
                label: Some(format!("mid {:.0}°", mid_deg.value())),
                role: StyleRole::Highlight,
            },
            Shape::Marker {
                point: p_max,
                label: Some(format!("max {:.0}°", max_deg.value())),
                role: StyleRole::Highlight,
            },
        ],
        labels: Vec::new(),
    });

    Ok(scene)
}

#[derive(Default)]
struct BoundsAcc {
    bounds: Option<(f64, f64, f64, f64)>,
}

impl BoundsAcc {
    fn include_xy(&mut self, x: f64, y: f64) {
        self.bounds = Some(match self.bounds {
            None => (x, x, y, y),
            Some((min_x, max_x, min_y, max_y)) => {
                (min_x.min(x), max_x.max(x), min_y.min(y), max_y.max(y))
            }
        });
    }

    fn include_point(&mut self, pt: Point<World>) {
        self.include_xy(pt.x().value(), pt.y().value());
    }

    fn include_shape(&mut self, shape: &Shape<World>) {
        match shape {
            Shape::Segment { start, end, .. } => {
                self.include_point(*start);
                self.include_point(*end);
            }
            Shape::Polyline { points, .. } | Shape::Polygon { points, .. } => {
                for &pt in points {
                    self.include_point(pt);
                }
            }
            Shape::Circle { center, radius, .. } => {
                let cx = center.x().value();
                let cy = center.y().value();
                let r = radius.value().abs();
                self.include_xy(cx - r, cy - r);
                self.include_xy(cx + r, cy + r);
            }
            Shape::Arc {
                center,
                radius,
                start_angle,
                sweep_angle,
                ..
            } => {
                let r_abs = radius.value().abs();
                let sweep = sweep_angle.value();
                if sweep.abs() >= 360.0 {
                    let cx = center.x().value();
                    let cy = center.y().value();
                    self.include_xy(cx - r_abs, cy - r_abs);
                    self.include_xy(cx + r_abs, cy + r_abs);
                    return;
                }
                let r = Mm::from_const(r_abs);
                let a0 = start_angle.value().rem_euclid(360.0);
                let a1 = a0 + sweep;
                let include_angle = |acc: &mut Self, deg: f64| {
                    if let Ok(d) = Deg::try_new(deg) {
                        acc.include_point(*center + Vector::along(Heading::new(d), r));
                    }
                };
                include_angle(self, a0);
                include_angle(self, a1);
                let lo = a0.min(a1);
                let hi = a0.max(a1);
                let k_start = (lo / 90.0).ceil() as i64;
                let k_end = (hi / 90.0).floor() as i64;
                for k in k_start..=k_end {
                    include_angle(self, (k as f64) * 90.0);
                }
            }
            Shape::Ellipse {
                center,
                semi_major,
                semi_minor,
                major_axis_angle,
                ..
            } => {
                let cx = center.x().value();
                let cy = center.y().value();
                let a = semi_major.value().abs();
                let b = semi_minor.value().abs();
                let theta = major_axis_angle.value().to_radians();
                let half_w = (a * theta.cos()).hypot(b * theta.sin());
                let half_h = (a * theta.sin()).hypot(b * theta.cos());
                self.include_xy(cx - half_w, cy - half_h);
                self.include_xy(cx + half_w, cy + half_h);
            }
            Shape::Marker { point, .. } => {
                self.include_point(*point);
            }
        }
    }

    fn finish(self) -> Option<(Point<World>, Point<World>)> {
        let (min_x, max_x, min_y, max_y) = self.bounds?;
        Some((
            Point::new(Mm::try_new(min_x).ok()?, Mm::try_new(min_y).ok()?),
            Point::new(Mm::try_new(max_x).ok()?, Mm::try_new(max_y).ok()?),
        ))
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn world_bounds_validates_strictly_ordered_corners() {
        let min = Point::new(Mm::from_const(-10.0), Mm::from_const(5.0));
        let max = Point::new(Mm::from_const(20.0), Mm::from_const(30.0));
        let valid = WorldBounds::new(min, max).unwrap();
        assert_eq!(valid.min(), min);
        assert_eq!(valid.max(), max);

        assert!(matches!(
            WorldBounds::new(max, min),
            Err(BikeError::InvalidInput(_))
        ));
        assert!(matches!(
            WorldBounds::new(min, Point::new(min.x(), max.y())),
            Err(BikeError::InvalidInput(_))
        ));
        assert!(matches!(
            WorldBounds::new(min, Point::new(max.x(), min.y())),
            Err(BikeError::InvalidInput(_))
        ));
        assert!(matches!(
            WorldBounds::new(min, min),
            Err(BikeError::InvalidInput(_))
        ));
    }

    #[test]
    fn scene_bounds_covers_rotated_ellipses() {
        let make_ellipse = |angle_deg: f64| {
            Scene::new(
                "Ellipse",
                "bounds test",
                vec![SceneLayer {
                    name: "ellipse".into(),
                    legend_label: None,
                    style: LayerStyle::neutral(),
                    shapes: vec![Shape::Ellipse {
                        center: Point::new(Mm::from_const(10.0), Mm::from_const(20.0)),
                        semi_major: Mm::from_const(15.0),
                        semi_minor: Mm::from_const(10.0),
                        major_axis_angle: Deg::from_const(angle_deg),
                        role: StyleRole::Region,
                    }],
                    labels: Vec::new(),
                }],
            )
        };

        let (min0, max0) = make_ellipse(0.0).bounds().unwrap();
        assert!((min0.x().value() - (-5.0)).abs() < 1e-9);
        assert!((max0.x().value() - 25.0).abs() < 1e-9);
        assert!((min0.y().value() - 10.0).abs() < 1e-9);
        assert!((max0.y().value() - 30.0).abs() < 1e-9);

        let (min90, max90) = make_ellipse(90.0).bounds().unwrap();
        assert!((min90.x().value() - 0.0).abs() < 1e-9);
        assert!((max90.x().value() - 20.0).abs() < 1e-9);
        assert!((min90.y().value() - 5.0).abs() < 1e-9);
        assert!((max90.y().value() - 35.0).abs() < 1e-9);

        let (min45, max45) = make_ellipse(45.0).bounds().unwrap();
        let half_45 = ((15.0_f64.powi(2) + 10.0_f64.powi(2)) / 2.0).sqrt();
        assert!((min45.x().value() - (10.0 - half_45)).abs() < 1e-9);
        assert!((max45.x().value() - (10.0 + half_45)).abs() < 1e-9);
        assert!((min45.y().value() - (20.0 - half_45)).abs() < 1e-9);
        assert!((max45.y().value() - (20.0 + half_45)).abs() < 1e-9);
    }

    #[test]
    fn scene_bounds_covers_circles_arcs_and_empty_scenes() {
        let empty = Scene::new("Empty", "none", Vec::new());
        assert_eq!(empty.bounds(), None);

        let scene = Scene::new(
            "Shapes",
            "bounds test",
            vec![SceneLayer {
                name: "test".into(),
                legend_label: None,
                style: LayerStyle::neutral(),
                shapes: vec![
                    Shape::Circle {
                        center: Point::new(Mm::from_const(10.0), Mm::from_const(20.0)),
                        radius: Mm::from_const(5.0),
                        role: StyleRole::PrimaryOutline,
                    },
                    Shape::Arc {
                        center: Point::new(Mm::from_const(100.0), Mm::from_const(0.0)),
                        radius: Mm::from_const(10.0),
                        start_angle: Deg::from_const(45.0),
                        sweep_angle: Deg::from_const(90.0),
                        role: StyleRole::Reference,
                    },
                ],
                labels: vec![SceneLabel {
                    point: Point::new(Mm::from_const(-20.0), Mm::from_const(50.0)),
                    text: "label".into(),
                    role: StyleRole::Landmark,
                }],
            }],
        );
        let (min, max) = scene.bounds().unwrap();
        assert!((min.x().value() - (-20.0)).abs() < 1e-9);
        assert!((min.y().value() - (10.0 * 45.0_f64.to_radians().sin())).abs() < 1e-9);
        assert!((max.x().value() - (100.0 + 10.0 * 45.0_f64.to_radians().cos())).abs() < 1e-9);
        assert!((max.y().value() - 50.0).abs() < 1e-9);
    }

    #[test]
    fn scene_bounds_handles_full_circle_negative_and_extreme_arc_sweeps() {
        let make_arc_scene = |start_deg: f64, sweep_deg: f64| {
            Scene::new(
                "Arc",
                "sweep test",
                vec![SceneLayer {
                    name: "arc".into(),
                    legend_label: None,
                    style: LayerStyle::neutral(),
                    shapes: vec![Shape::Arc {
                        center: Point::new(Mm::from_const(100.0), Mm::ZERO),
                        radius: Mm::from_const(10.0),
                        start_angle: Deg::from_const(start_deg),
                        sweep_angle: Deg::from_const(sweep_deg),
                        role: StyleRole::Reference,
                    }],
                    labels: Vec::new(),
                }],
            )
        };

        // Positive 90 deg sweep across +Y cardinal (45..135) must hit y = +10.
        let (min, max) = make_arc_scene(45.0, 90.0).bounds().unwrap();
        assert!((min.x().value() - (100.0 - 10.0 * 45.0_f64.to_radians().cos())).abs() < 1e-9);
        assert!((max.y().value() - 10.0).abs() < 1e-9);

        // Negative sweep covering the same arc (135..-90) must also hit y = +10.
        let (neg_min, neg_max) = make_arc_scene(135.0, -90.0).bounds().unwrap();
        assert!((neg_min.x().value() - min.x().value()).abs() < 1e-9);
        assert!((neg_max.y().value() - 10.0).abs() < 1e-9);

        // Full-circle, negative multi-turn, huge, and overflowing sweeps finish immediately
        // with full circle bounds [90, 110] x [-10, 10].
        for (start, sweep) in [(0.0, 360.0), (30.0, -720.0), (15.0, 1e12), (1e308, 1e308)] {
            let (b_min, b_max) = make_arc_scene(start, sweep).bounds().unwrap();
            assert!((b_min.x().value() - 90.0).abs() < 1e-9);
            assert!((b_min.y().value() - (-10.0)).abs() < 1e-9);
            assert!((b_max.x().value() - 110.0).abs() < 1e-9);
            assert!((b_max.y().value() - 10.0).abs() < 1e-9);
        }
    }

    fn sample_bike_parts() -> crate::BikeParts {
        use crate::parts::{
            BottomBracketSpec, ForkSpec, FrameChart, FrameSpec, HandlebarSpec, LowerBore,
            LowerCupSpec, LowerCupStandard, ReachDimension, SaddleMeasurements, SaddleSpec,
            SeatTubeDimension, SeatpostSpec, Steerer, StemSpec, UpperHeadsetSpec, WheelSpec,
        };

        let frame = FrameSpec::new(FrameChart {
            reach: ReachDimension::Reach(Mm::from_const(426.2)),
            stack: Mm::from_const(643.2),
            head_tube_angle: Deg::from_const(67.84),
            seat_tube_angle: Deg::from_const(74.84),
            head_tube_length: Mm::from_const(140.0),
            seat_tube: SeatTubeDimension::Length(Mm::from_const(490.0)),
            bb_drop: Mm::from_const(72.0),
            chainstay: Mm::from_const(450.0),
            lower_bore: LowerBore::Pressed44,
            min_post_insertion: Mm::ZERO,
            max_post_insertion: Mm::from_const(290.0),
        })
        .unwrap();
        let wheel = WheelSpec::new(Mm::from_const(372.0)).unwrap();
        crate::BikeParts {
            frame,
            bottom_bracket: BottomBracketSpec::concentric(),
            lower_cup: LowerCupSpec::new(LowerCupStandard::Ec44, Mm::from_const(12.0)).unwrap(),
            upper_headset: UpperHeadsetSpec::new(Mm::from_const(6.0)).unwrap(),
            fork: ForkSpec::suspension(
                Mm::from_const(514.5),
                Mm::from_const(44.0),
                Mm::from_const(110.0),
                Steerer::Tapered,
            )
            .unwrap(),
            rear_wheel: wheel,
            front_wheel: wheel,
            seatpost: SeatpostSpec::linkage(
                Mm::from_const(350.0),
                Mm::from_const(100.0),
                Mm::from_const(260.0),
                Mm::from_const(7.0),
                Mm::from_const(44.0),
                Mm::from_const(-4.3),
                Mm::from_const(5.5),
            )
            .unwrap(),
            saddle: SaddleSpec::new(SaddleMeasurements {
                rail_center_to_brp: Mm::from_const(20.0),
                rail_center_to_sit_bones: Mm::from_const(-47.0),
                rail_to_brp_height: Mm::from_const(37.25),
                sit_bones_elevation: Mm::from_const(12.75),
                rail_length: Mm::from_const(60.0),
                nose_x: Mm::from_const(148.0),
                tail_x: Mm::from_const(-127.0),
                level_rail_pitch: Deg::from_const(5.0),
            })
            .unwrap(),
            stem: StemSpec::new(
                Mm::from_const(40.0),
                Mm::from_const(80.0),
                Deg::from_const(-6.0),
            )
            .unwrap(),
            handlebar: HandlebarSpec::new(Vector::new(Mm::from_const(-58.0), Mm::from_const(36.0)))
                .unwrap(),
        }
    }

    fn sample_fork_sag() -> Option<crate::units::SagPct> {
        Some(crate::units::SagPct::new(15.0).unwrap())
    }

    fn sample_max_spacers() -> Mm {
        Mm::from_const(40.0)
    }

    fn neutral_config(tree: &Tree<crate::FeatureKind>) -> kinematics::Configuration {
        let mut entries = Vec::new();
        for joint in tree.joints() {
            if joint.role() != Some(kinematics::JointRole::Active) {
                continue;
            }
            let val = match joint.motion() {
                kinematics::JointMotion::Prismatic { min, max, .. } => {
                    kinematics::JointValue::Distance(
                        Mm::try_new((min.value() + max.value()) / 2.0).unwrap(),
                    )
                }
                kinematics::JointMotion::Revolute { .. } => {
                    kinematics::JointValue::Angle(Deg::ZERO)
                }
                kinematics::JointMotion::Fixed => continue,
            };
            entries.push((joint.name().to_owned(), val));
        }
        kinematics::Configuration::new(entries).unwrap()
    }

    #[test]
    fn assembled_view_covers_every_link_and_rejects_missing_sketches() {
        let parts = sample_bike_parts();
        let assembled =
            crate::assemble_bike(&parts, sample_fork_sag(), sample_max_spacers()).unwrap();
        let sketches = crate::bike_sketches(&parts).unwrap();
        let config = neutral_config(&assembled.tree);
        let placed =
            crate::place_on_ground(&assembled.tree, &config, &assembled.dynamic_load).unwrap();

        let scene = assembled_view("Test Bike", "dynamic", &placed, &sketches).unwrap();
        assert_eq!(scene.layers.len(), assembled.tree.links().len() + 2);
        assert_eq!(scene.layers[0].name, "ground");
        assert_eq!(scene.layers.last().unwrap().name, "joints");
        assert!(scene.layers[0].shapes.iter().any(|s| matches!(
            s,
            Shape::Marker { point, role: StyleRole::Ground, .. }
                if *point == placed.rear_tire_contact().point()
        )));

        let partial = LinkSketches::new();
        assert!(matches!(
            assembled_view("Missing", "err", &placed, &partial),
            Err(BikeError::InvalidInput(_))
        ));
    }

    #[test]
    fn subtree_view_covers_every_link_and_rejects_missing_sketches() {
        let parts = sample_bike_parts();
        let assembled =
            crate::assemble_bike(&parts, sample_fork_sag(), sample_max_spacers()).unwrap();
        let sketches = crate::bike_sketches(&parts).unwrap();
        let config = neutral_config(&assembled.tree);
        let load = match &assembled.dynamic_load {
            crate::BikeLoad::Dynamic(l) => l.clone(),
            crate::BikeLoad::Static => unreachable!(),
        };
        let placed = kinematics::place(&assembled.tree, &config, &load).unwrap();

        let scene =
            subtree_view("Subtree", "base frame", &assembled.tree, &placed, &sketches).unwrap();
        assert_eq!(scene.layers.len(), assembled.tree.links().len() + 1);
        assert_eq!(scene.layers.last().unwrap().name, "joints");

        let partial = LinkSketches::new();
        assert!(matches!(
            subtree_view("Missing", "err", &assembled.tree, &placed, &partial),
            Err(BikeError::InvalidInput(_))
        ));
    }

    #[test]
    fn exploded_view_validates_separation_and_shifts_descendants_cumulatively() {
        assert!(matches!(
            ExplodeOptions::new(Mm::from_const(-1.0)),
            Err(BikeError::InvalidInput(_))
        ));

        let parts = sample_bike_parts();
        let assembled =
            crate::assemble_bike(&parts, sample_fork_sag(), sample_max_spacers()).unwrap();
        let sketches = crate::bike_sketches(&parts).unwrap();
        let config = neutral_config(&assembled.tree);
        let placed =
            crate::place_on_ground(&assembled.tree, &config, &assembled.dynamic_load).unwrap();

        let zero_scene = exploded_view(
            "Zero",
            "0 mm",
            &placed,
            &sketches,
            &ExplodeOptions::new(Mm::ZERO).unwrap(),
        )
        .unwrap();
        let assembled_scene = assembled_view("Assembled", "0 mm", &placed, &sketches).unwrap();
        let find_shapes = |scene: &Scene, name: &str| {
            scene
                .layers
                .iter()
                .find(|l| l.name == name)
                .unwrap()
                .shapes
                .clone()
        };
        assert_eq!(
            find_shapes(&zero_scene, "saddle"),
            find_shapes(&assembled_scene, "saddle")
        );

        let sep = Mm::from_const(50.0);
        let exploded = exploded_view(
            "Exploded",
            "50 mm",
            &placed,
            &sketches,
            &ExplodeOptions::new(sep).unwrap(),
        )
        .unwrap();

        let Shape::Circle {
            center: rw_zero, ..
        } = find_shapes(&zero_scene, "rear_wheel")[0]
        else {
            panic!("expected rear_wheel circle");
        };
        let Shape::Circle { center: rw_exp, .. } = find_shapes(&exploded, "rear_wheel")[0] else {
            panic!("expected rear_wheel circle");
        };
        assert!((rw_exp.x().value() - rw_zero.x().value()).abs() < 1e-9);
        assert!((rw_exp.y().value() - (rw_zero.y().value() - sep.value())).abs() < 1e-9);

        let Shape::Segment {
            start: sad_zero, ..
        } = find_shapes(&zero_scene, "saddle")[0]
        else {
            panic!("expected saddle segment");
        };
        let Shape::Segment { start: sad_exp, .. } = find_shapes(&exploded, "saddle")[0] else {
            panic!("expected saddle segment");
        };
        assert!(sad_zero.distance_to(sad_exp).value() > sep.value() * 2.0);

        let shape_ref_y = |scene: &Scene, name: &str| -> f64 {
            match &find_shapes(scene, name)[0] {
                Shape::Segment { start, .. } => start.y().value(),
                Shape::Polygon { points, .. } | Shape::Polyline { points, .. } => {
                    points[0].y().value()
                }
                Shape::Circle { center, .. } => center.y().value(),
                _ => panic!("unexpected shape in layer {name}"),
            }
        };
        let dy_shaft =
            shape_ref_y(&exploded, "seatpost_shaft") - shape_ref_y(&zero_scene, "seatpost_shaft");
        let dy_cradle =
            shape_ref_y(&exploded, "seatpost_cradle") - shape_ref_y(&zero_scene, "seatpost_cradle");
        let dy_clamp =
            shape_ref_y(&exploded, "clamp_head") - shape_ref_y(&zero_scene, "clamp_head");
        let dy_saddle = shape_ref_y(&exploded, "saddle") - shape_ref_y(&zero_scene, "saddle");
        assert!(
            dy_shaft < dy_cradle && dy_cradle < dy_clamp && dy_clamp < dy_saddle,
            "expected monotonic upward explosion along seatpost stack, got shaft={dy_shaft:.2}, cradle={dy_cradle:.2}, clamp={dy_clamp:.2}, saddle={dy_saddle:.2}"
        );

        let custom = exploded_view(
            "Override",
            "custom",
            &placed,
            &sketches,
            &ExplodeOptions::new(sep)
                .unwrap()
                .with_joint_direction("rear_wheel", Heading::new(Deg::from_const(180.0))),
        )
        .unwrap();
        let Shape::Circle {
            center: rw_custom, ..
        } = find_shapes(&custom, "rear_wheel")[0]
        else {
            panic!("expected rear_wheel circle");
        };
        assert!((rw_custom.x().value() - (rw_zero.x().value() - sep.value())).abs() < 1e-9);
        assert!((rw_custom.y().value() - rw_zero.y().value()).abs() < 1e-9);
    }

    #[test]
    fn static_dynamic_overlay_enforces_load_states() {
        let parts = sample_bike_parts();
        let assembled =
            crate::assemble_bike(&parts, sample_fork_sag(), sample_max_spacers()).unwrap();
        let sketches = crate::bike_sketches(&parts).unwrap();
        let config = neutral_config(&assembled.tree);
        let placed_static = place_on_ground(&assembled.tree, &config, &BikeLoad::Static).unwrap();
        let placed_dynamic =
            place_on_ground(&assembled.tree, &config, &assembled.dynamic_load).unwrap();

        assert!(matches!(
            static_dynamic_overlay("Bad", "swapped", &placed_dynamic, &placed_static, &sketches),
            Err(BikeError::LoadStateMismatch { .. })
        ));
        assert!(matches!(
            static_dynamic_overlay(
                "Bad",
                "both static",
                &placed_static,
                &placed_static,
                &sketches
            ),
            Err(BikeError::LoadStateMismatch { .. })
        ));

        let scene = static_dynamic_overlay(
            "Static vs Dynamic",
            "sag comparison",
            &placed_static,
            &placed_dynamic,
            &sketches,
        )
        .unwrap();
        assert!(scene.layers.iter().any(|l| l.name == "highlights"));
        let overlay_marker_labels: usize = scene
            .layers
            .iter()
            .filter(|l| l.name.starts_with("overlay_"))
            .flat_map(|l| l.shapes.iter())
            .filter(|s| matches!(s, Shape::Marker { label: Some(_), .. }))
            .count();
        assert_eq!(overlay_marker_labels, 0);
    }

    #[test]
    fn eccentric_bb_range_overlay_rejects_concentric_and_places_spindle_on_orbit() {
        let conc_parts = sample_bike_parts();
        let conc_assembled =
            crate::assemble_bike(&conc_parts, sample_fork_sag(), sample_max_spacers()).unwrap();
        let conc_sketches = crate::bike_sketches(&conc_parts).unwrap();
        let conc_cfg = neutral_config(&conc_assembled.tree);
        assert!(matches!(
            eccentric_bb_range_overlay(
                "Concentric",
                "should fail",
                &conc_assembled.tree,
                &conc_assembled.dynamic_load,
                &conc_cfg,
                &conc_sketches,
            ),
            Err(BikeError::InvalidInput(_))
        ));

        let mut ecc_parts = sample_bike_parts();
        let offset = Mm::from_const(8.5);
        ecc_parts.bottom_bracket = crate::BottomBracketSpec::eccentric(
            offset,
            Deg::from_const(-90.0),
            Deg::from_const(90.0),
        )
        .unwrap();
        let ecc_assembled =
            crate::assemble_bike(&ecc_parts, sample_fork_sag(), sample_max_spacers()).unwrap();
        let ecc_sketches = crate::bike_sketches(&ecc_parts).unwrap();
        let ecc_cfg = neutral_config(&ecc_assembled.tree);
        let scene = eccentric_bb_range_overlay(
            "EBB Range",
            "-90 to +90 deg",
            &ecc_assembled.tree,
            &ecc_assembled.dynamic_load,
            &ecc_cfg,
            &ecc_sketches,
        )
        .unwrap();
        let orbit_layer = scene
            .layers
            .iter()
            .find(|l| l.name == "spindle_orbit")
            .unwrap();
        let placed =
            place_on_ground(&ecc_assembled.tree, &ecc_cfg, &ecc_assembled.dynamic_load).unwrap();
        let bb_shell = placed
            .feature_point("frame", FeatureName::BbShell)
            .unwrap()
            .point();
        let marker_count = orbit_layer
            .shapes
            .iter()
            .filter_map(|s| match s {
                Shape::Marker { point, .. } => Some(*point),
                _ => None,
            })
            .inspect(|pt| {
                assert!((pt.distance_to(bb_shell).value() - offset.value()).abs() < 1e-9);
            })
            .count();
        assert_eq!(marker_count, 3);
    }

    #[test]
    fn compare_bikes_view_validates_inputs_and_aligns_distinct_bikes() {
        use crate::{
            ForkSpec, FrameChart, FrameSpec, LowerBore, ReachDimension, SeatTubeDimension, Steerer,
        };
        let find_shapes = |scene: &Scene, name: &str| {
            scene
                .layers
                .iter()
                .find(|l| l.name == name)
                .unwrap()
                .shapes
                .clone()
        };

        let parts_a = sample_bike_parts();
        let assembled_a =
            crate::assemble_bike(&parts_a, sample_fork_sag(), sample_max_spacers()).unwrap();
        let sketches_a = crate::bike_sketches(&parts_a).unwrap();
        let cfg_a = neutral_config(&assembled_a.tree);
        let placed_a_dyn =
            place_on_ground(&assembled_a.tree, &cfg_a, &assembled_a.dynamic_load).unwrap();
        let placed_a_stat = place_on_ground(&assembled_a.tree, &cfg_a, &BikeLoad::Static).unwrap();

        let mut parts_b = sample_bike_parts();
        parts_b.frame = FrameSpec::new(FrameChart {
            reach: ReachDimension::Reach(Mm::from_const(470.0)),
            stack: Mm::from_const(621.0),
            head_tube_angle: Deg::from_const(69.0),
            seat_tube_angle: Deg::from_const(73.0),
            head_tube_length: Mm::from_const(120.0),
            seat_tube: SeatTubeDimension::Length(Mm::from_const(521.0)),
            bb_drop: Mm::from_const(65.0),
            chainstay: Mm::from_const(435.0),
            lower_bore: LowerBore::Pressed44,
            min_post_insertion: Mm::ZERO,
            max_post_insertion: Mm::from_const(501.0),
        })
        .unwrap();
        parts_b.fork = ForkSpec::rigid(
            Mm::from_const(483.0),
            Mm::from_const(47.0),
            Steerer::Tapered,
        )
        .unwrap();
        let assembled_b = crate::assemble_bike(&parts_b, None, sample_max_spacers()).unwrap();
        let sketches_b = crate::bike_sketches(&parts_b).unwrap();
        let cfg_b = neutral_config(&assembled_b.tree);
        let placed_b_dyn =
            place_on_ground(&assembled_b.tree, &cfg_b, &assembled_b.dynamic_load).unwrap();

        let placed_b_stat = place_on_ground(&assembled_b.tree, &cfg_b, &BikeLoad::Static).unwrap();

        // Empty entries rejected for both Dynamic and Static variants.
        assert!(matches!(
            compare_bikes_view(
                "Empty",
                "none",
                OverlayAlignment::BottomBracketSpindle,
                ViewRegion::FullBike,
                ComparisonOverlay::Dynamic {
                    entries: &[],
                    target: None,
                },
            ),
            Err(BikeError::InvalidInput(_))
        ));
        assert!(matches!(
            compare_bikes_view(
                "Empty Static",
                "none",
                OverlayAlignment::BottomBracketSpindle,
                ViewRegion::FullBike,
                ComparisonOverlay::Static { entries: &[] },
            ),
            Err(BikeError::InvalidInput(_))
        ));

        // Mixed or wrong runtime LoadState inside Dynamic or Static variants rejected.
        assert!(matches!(
            compare_bikes_view(
                "Mixed",
                "load mismatch",
                OverlayAlignment::BottomBracketSpindle,
                ViewRegion::FullBike,
                ComparisonOverlay::Dynamic {
                    entries: &[
                        DynamicBikeOverlayEntry {
                            label: "A".into(),
                            placement: &placed_a_stat,
                            sketches: &sketches_a,
                            style: LayerStyle::solid(0),
                            brp_reach: None,
                            cockpit_reach: None,
                        },
                        DynamicBikeOverlayEntry {
                            label: "B".into(),
                            placement: &placed_b_dyn,
                            sketches: &sketches_b,
                            style: LayerStyle::solid(1),
                            brp_reach: None,
                            cockpit_reach: None,
                        },
                    ],
                    target: None,
                },
            ),
            Err(BikeError::LoadStateMismatch {
                expected: LoadState::Dynamic,
                actual: LoadState::Static,
            })
        ));
        assert!(matches!(
            compare_bikes_view(
                "Dynamic in Static",
                "load mismatch",
                OverlayAlignment::BottomBracketSpindle,
                ViewRegion::FullBike,
                ComparisonOverlay::Static {
                    entries: &[StaticBikeOverlayEntry {
                        label: "A".into(),
                        placement: &placed_a_dyn,
                        sketches: &sketches_a,
                        style: LayerStyle::solid(0),
                    }],
                },
            ),
            Err(BikeError::LoadStateMismatch {
                expected: LoadState::Static,
                actual: LoadState::Dynamic,
            })
        ));

        let entries = [
            DynamicBikeOverlayEntry {
                label: "Bike A".into(),
                placement: &placed_a_dyn,
                sketches: &sketches_a,
                style: LayerStyle::solid(0),
                brp_reach: None,
                cockpit_reach: None,
            },
            DynamicBikeOverlayEntry {
                label: "Bike B".into(),
                placement: &placed_b_dyn,
                sketches: &sketches_b,
                style: LayerStyle::solid(1),
                brp_reach: None,
                cockpit_reach: None,
            },
        ];

        // BottomBracketSpindle puts both ground segments at y = rear_contact.y() - spindle.y(),
        // and aligns both concentric spindles at (0, 0).
        let bb_scene = compare_bikes_view(
            "BB Aligned",
            "spindle",
            OverlayAlignment::BottomBracketSpindle,
            ViewRegion::FullBike,
            ComparisonOverlay::Dynamic {
                entries: &entries,
                target: None,
            },
        )
        .unwrap();
        assert_eq!(bb_scene.view_bounds, None);
        let tire_centers = |scene: &Scene, layer_name: &str| -> Vec<Point<World>> {
            find_shapes(scene, layer_name)
                .into_iter()
                .filter_map(|s| match s {
                    Shape::Circle {
                        center,
                        role: StyleRole::Tire,
                        ..
                    } => Some(center),
                    _ => None,
                })
                .collect()
        };
        // BottomBracketSpindle aligns both concentric spindles at (0, 0), so each
        // bike's tire centers sit at y = leveled_bb_drop.
        let metrics_a = crate::handling_metrics(&placed_a_dyn).unwrap();
        let metrics_b = crate::handling_metrics(&placed_b_dyn).unwrap();
        assert!(
            (metrics_a.leveled_bb_drop.value() - metrics_b.leveled_bb_drop.value()).abs() > 1.0
        );
        let tires_a_bb = tire_centers(&bb_scene, "bike_0");
        let tires_b_bb = tire_centers(&bb_scene, "bike_1");
        assert_eq!(tires_a_bb.len(), 2);
        assert_eq!(tires_b_bb.len(), 2);
        assert!((tires_a_bb[0].y().value() - metrics_a.leveled_bb_drop.value()).abs() < 1e-6);
        assert!((tires_b_bb[0].y().value() - metrics_b.leveled_bb_drop.value()).abs() < 1e-6);

        // GroundAndBottomBracketX shares one ground layer at y = 0 and puts both tires at y = wheel_radius.
        let ground_scene = compare_bikes_view(
            "Ground Aligned",
            "ground",
            OverlayAlignment::GroundAndBottomBracketX,
            ViewRegion::FullBike,
            ComparisonOverlay::Dynamic {
                entries: &entries,
                target: None,
            },
        )
        .unwrap();
        let ground_shapes = find_shapes(&ground_scene, "ground");
        assert!(matches!(
            ground_shapes[0],
            Shape::Segment { start, end, role: StyleRole::Ground }
                if start.y().value().abs() < 1e-9 && end.y().value().abs() < 1e-9
        ));
        let tires_a_g = tire_centers(&ground_scene, "bike_0");
        let tires_b_g = tire_centers(&ground_scene, "bike_1");
        assert!((tires_a_g[0].y().value() - 372.0).abs() < 1e-6);
        assert!((tires_b_g[0].y().value() - 372.0).abs() < 1e-6);

        // PlacedBrp aligns both bikes' placed BRP at (0, 0) in both Dynamic and Static.
        let brp_dyn_scene = compare_bikes_view(
            "Placed BRP Dynamic",
            "brp at origin",
            OverlayAlignment::PlacedBrp,
            ViewRegion::FullBike,
            ComparisonOverlay::Dynamic {
                entries: &entries,
                target: None,
            },
        )
        .unwrap();
        let bike_a_brp_shift = placed_a_dyn
            .feature_point("saddle", FeatureName::Brp)
            .unwrap()
            .point();
        let bike_b_brp_shift = placed_b_dyn
            .feature_point("saddle", FeatureName::Brp)
            .unwrap()
            .point();
        let tires_a_brp = tire_centers(&brp_dyn_scene, "bike_0");
        let tires_b_brp = tire_centers(&brp_dyn_scene, "bike_1");
        let raw_tire_a = placed_a_dyn
            .feature_point("frame", FeatureName::RearAxle)
            .unwrap()
            .point();
        let raw_tire_b = placed_b_dyn
            .feature_point("frame", FeatureName::RearAxle)
            .unwrap()
            .point();
        assert!(
            tires_a_brp[0]
                .distance_to(Point::origin() + (raw_tire_a - bike_a_brp_shift))
                .value()
                < 1e-9
        );
        assert!(
            tires_b_brp[0]
                .distance_to(Point::origin() + (raw_tire_b - bike_b_brp_shift))
                .value()
                < 1e-9
        );

        let static_entries = [
            StaticBikeOverlayEntry {
                label: "Static A".into(),
                placement: &placed_a_stat,
                sketches: &sketches_a,
                style: LayerStyle::solid(0),
            },
            StaticBikeOverlayEntry {
                label: "Static B".into(),
                placement: &placed_b_stat,
                sketches: &sketches_b,
                style: LayerStyle::solid(1),
            },
        ];
        let brp_stat_scene = compare_bikes_view(
            "Placed BRP Static",
            "static brp at origin",
            OverlayAlignment::PlacedBrp,
            ViewRegion::FullBike,
            ComparisonOverlay::Static {
                entries: &static_entries,
            },
        )
        .unwrap();
        let stat_brp_a = placed_a_stat
            .feature_point("saddle", FeatureName::Brp)
            .unwrap()
            .point();
        let stat_raw_tire_a = placed_a_stat
            .feature_point("frame", FeatureName::RearAxle)
            .unwrap()
            .point();
        assert!(
            tire_centers(&brp_stat_scene, "bike_0")[0]
                .distance_to(Point::origin() + (stat_raw_tire_a - stat_brp_a))
                .value()
                < 1e-9
        );

        let valid_target = FitTargetOverlay {
            brp_offset: Vector::new(Mm::from_const(-210.0), Mm::from_const(720.0)),
            grip_offset: Vector::new(Mm::from_const(450.0), Mm::from_const(740.0)),
            grip_ellipse: Some(TargetEllipse {
                semi_minor: Mm::from_const(10.0),
                semi_major: Mm::from_const(20.0),
                major_axis_heading: Heading::new(Deg::from_const(60.0)),
            }),
            show_brp_arc: true,
        };
        let para_a = BrpParallelogram::from_tree(
            &assembled_a.tree,
            &assembled_a.dynamic_load,
            Deg::ZERO,
            None,
        )
        .unwrap();
        let cockpit_a = CockpitReach::from_trees(
            std::slice::from_ref(&assembled_a.tree),
            &assembled_a.dynamic_load,
            Heading::new(Deg::ZERO),
            None,
            Mm::from_const(5.0),
        )
        .unwrap();

        // Invalid TargetEllipse and zero brp_offset with show_brp_arc are rejected;
        // grip_ellipse = None omits the ellipse shape while keeping target markers.
        let mut bad_oval = valid_target;
        bad_oval.grip_ellipse.as_mut().unwrap().semi_minor = Mm::ZERO;
        assert!(matches!(
            compare_bikes_view(
                "Bad oval",
                "err",
                OverlayAlignment::BottomBracketSpindle,
                ViewRegion::FullBike,
                ComparisonOverlay::Dynamic {
                    entries: &entries,
                    target: Some(&bad_oval),
                },
            ),
            Err(BikeError::InvalidInput(_))
        ));
        let no_ellipse_target = FitTargetOverlay {
            grip_ellipse: None,
            ..valid_target
        };
        let no_ellipse_scene = compare_bikes_view(
            "No ellipse",
            "markers only",
            OverlayAlignment::BottomBracketSpindle,
            ViewRegion::FullBike,
            ComparisonOverlay::Dynamic {
                entries: &entries,
                target: Some(&no_ellipse_target),
            },
        )
        .unwrap();
        let no_ellipse_layer = no_ellipse_scene
            .layers
            .iter()
            .find(|l| l.name == "fit_target")
            .unwrap();
        assert!(
            !no_ellipse_layer
                .shapes
                .iter()
                .any(|s| matches!(s, Shape::Ellipse { .. }))
        );
        let mut zero_brp = valid_target;
        zero_brp.brp_offset = Vector::new(Mm::ZERO, Mm::ZERO);
        assert!(matches!(
            compare_bikes_view(
                "Zero BRP",
                "err",
                OverlayAlignment::BottomBracketSpindle,
                ViewRegion::FullBike,
                ComparisonOverlay::Dynamic {
                    entries: &entries,
                    target: Some(&zero_brp),
                },
            ),
            Err(BikeError::InvalidInput(_))
        ));

        // Reach layers, FitTargetOverlay, and 1:1 SaddleEnvelope / CockpitEnvelope region crops.
        let dyn_with_reach = [
            DynamicBikeOverlayEntry {
                label: "Bike A".into(),
                placement: &placed_a_dyn,
                sketches: &sketches_a,
                style: LayerStyle::solid(0),
                brp_reach: Some(&para_a),
                cockpit_reach: Some(&cockpit_a),
            },
            entries[1].clone(),
        ];
        let full_brp_aligned = compare_bikes_view(
            "Full PlacedBrp",
            "reach + target",
            OverlayAlignment::PlacedBrp,
            ViewRegion::FullBike,
            ComparisonOverlay::Dynamic {
                entries: &dyn_with_reach,
                target: Some(&valid_target),
            },
        )
        .unwrap();
        assert!(
            full_brp_aligned
                .layers
                .iter()
                .any(|l| l.name == "brp_reach_0")
        );
        assert!(
            full_brp_aligned
                .layers
                .iter()
                .any(|l| l.name == "cockpit_reach_0")
        );
        let target_layer = full_brp_aligned
            .layers
            .iter()
            .find(|l| l.name == "fit_target")
            .unwrap();
        assert_eq!(
            target_layer.legend_label.as_deref(),
            Some("Target BRP & Grip (1st bike spindle)")
        );
        let expected_r = valid_target.brp_offset.norm().value();
        assert!(target_layer.shapes.iter().any(|s| matches!(
            s,
            Shape::Arc { radius, role: StyleRole::Reference, .. }
                if (radius.value() - expected_r).abs() < 1e-9
        )));
        assert!(target_layer.shapes.iter().any(|s| matches!(
            s,
            Shape::Marker { label: Some(lbl), .. } if lbl == "Target BRP (1st bike)"
        )));

        let saddle_crop = compare_bikes_view(
            "Saddle Crop",
            "bb aligned",
            OverlayAlignment::BottomBracketSpindle,
            ViewRegion::SaddleEnvelope,
            ComparisonOverlay::Dynamic {
                entries: &dyn_with_reach,
                target: Some(&valid_target),
            },
        )
        .unwrap();
        let sb = saddle_crop
            .view_bounds
            .expect("SaddleEnvelope sets view_bounds");
        // Includes BRP reach corners, target BRP, and excludes front grip / ground.
        for c in para_a.corners() {
            assert!(c.dx() >= sb.min().x() && c.dx() <= sb.max().x());
            assert!(c.dy() >= sb.min().y() && c.dy() <= sb.max().y());
        }
        assert!(
            valid_target.brp_offset.dx() >= sb.min().x()
                && valid_target.brp_offset.dx() <= sb.max().x()
        );
        assert!(
            valid_target.brp_offset.dy() >= sb.min().y()
                && valid_target.brp_offset.dy() <= sb.max().y()
        );
        assert!(sb.max().x() < Mm::from_const(100.0));
        assert!(sb.min().y() > Mm::from_const(200.0));

        let cockpit_crop = compare_bikes_view(
            "Cockpit Crop",
            "bb aligned",
            OverlayAlignment::BottomBracketSpindle,
            ViewRegion::CockpitEnvelope,
            ComparisonOverlay::Dynamic {
                entries: &dyn_with_reach,
                target: Some(&valid_target),
            },
        )
        .unwrap();
        let cb = cockpit_crop
            .view_bounds
            .expect("CockpitEnvelope sets view_bounds");
        // Includes cockpit stem segments, target grip, and excludes saddle/rear tire.
        for (_, a, b) in cockpit_a.stem_segments() {
            for pt in [a, b] {
                assert!(pt.dx() >= cb.min().x() && pt.dx() <= cb.max().x());
                assert!(pt.dy() >= cb.min().y() && pt.dy() <= cb.max().y());
            }
        }
        assert!(
            valid_target.grip_offset.dx() >= cb.min().x()
                && valid_target.grip_offset.dx() <= cb.max().x()
        );
        assert!(
            valid_target.grip_offset.dy() >= cb.min().y()
                && valid_target.grip_offset.dy() <= cb.max().y()
        );
        assert!(cb.min().x() > Mm::from_const(150.0));
        assert!(cb.min().y() > Mm::from_const(200.0));

        // Eccentric BB aligns BbSpindle (the 10 mm spindle ring) at (0, 0), not BbShell.
        let mut ecc_parts = sample_bike_parts();
        let ecc_offset = Mm::from_const(8.5);
        ecc_parts.bottom_bracket = crate::BottomBracketSpec::eccentric(
            ecc_offset,
            Deg::from_const(-90.0),
            Deg::from_const(90.0),
        )
        .unwrap();
        let ecc_assembled =
            crate::assemble_bike(&ecc_parts, sample_fork_sag(), sample_max_spacers()).unwrap();
        let ecc_sketches = crate::bike_sketches(&ecc_parts).unwrap();
        let ecc_cfg = neutral_config(&ecc_assembled.tree);
        let placed_ecc =
            place_on_ground(&ecc_assembled.tree, &ecc_cfg, &ecc_assembled.dynamic_load).unwrap();
        let ecc_scene = compare_bikes_view(
            "Eccentric BB",
            "spindle at origin",
            OverlayAlignment::BottomBracketSpindle,
            ViewRegion::FullBike,
            ComparisonOverlay::Dynamic {
                entries: &[DynamicBikeOverlayEntry {
                    label: "Eccentric".into(),
                    placement: &placed_ecc,
                    sketches: &ecc_sketches,
                    style: LayerStyle::solid(0),
                    brp_reach: None,
                    cockpit_reach: None,
                }],
                target: None,
            },
        )
        .unwrap();
        let bike_shapes = find_shapes(&ecc_scene, "bike_0");
        assert!(bike_shapes.iter().any(|s| matches!(
            s,
            Shape::Circle { center, radius, role: StyleRole::PrimaryOutline }
                if (radius.value() - 10.0).abs() < 1e-9
                    && center.distance_to(Point::origin()).value() < 1e-9
        )));
        assert!(bike_shapes.iter().any(|s| matches!(
            s,
            Shape::Circle { center, radius, role: StyleRole::SecondaryDetail }
                if (radius.value() - 22.0).abs() < 1e-9
                    && (center.distance_to(Point::origin()).value() - ecc_offset.value()).abs() < 1e-6
        )));
    }

    #[test]
    fn compare_bikes_view_envelope_crops_cover_static_alignments_and_no_target() {
        use crate::parts::{
            ForkSpec, FrameChart, FrameSpec, LowerBore, ReachDimension, SeatTubeDimension, Steerer,
        };

        let parts_a = sample_bike_parts();
        let assembled_a =
            crate::assemble_bike(&parts_a, sample_fork_sag(), sample_max_spacers()).unwrap();
        let sketches_a = crate::bike_sketches(&parts_a).unwrap();
        let cfg_a = neutral_config(&assembled_a.tree);
        let placed_a_dyn =
            place_on_ground(&assembled_a.tree, &cfg_a, &assembled_a.dynamic_load).unwrap();
        let placed_a_stat = place_on_ground(&assembled_a.tree, &cfg_a, &BikeLoad::Static).unwrap();

        let mut parts_b = sample_bike_parts();
        parts_b.frame = FrameSpec::new(FrameChart {
            reach: ReachDimension::Reach(Mm::from_const(470.0)),
            stack: Mm::from_const(621.0),
            head_tube_angle: Deg::from_const(69.0),
            seat_tube_angle: Deg::from_const(73.0),
            head_tube_length: Mm::from_const(120.0),
            seat_tube: SeatTubeDimension::Length(Mm::from_const(521.0)),
            bb_drop: Mm::from_const(65.0),
            chainstay: Mm::from_const(435.0),
            lower_bore: LowerBore::Pressed44,
            min_post_insertion: Mm::ZERO,
            max_post_insertion: Mm::from_const(501.0),
        })
        .unwrap();
        parts_b.fork = ForkSpec::rigid(
            Mm::from_const(483.0),
            Mm::from_const(47.0),
            Steerer::Tapered,
        )
        .unwrap();
        let assembled_b = crate::assemble_bike(&parts_b, None, sample_max_spacers()).unwrap();
        let sketches_b = crate::bike_sketches(&parts_b).unwrap();
        let cfg_b = neutral_config(&assembled_b.tree);
        let placed_b_dyn =
            place_on_ground(&assembled_b.tree, &cfg_b, &assembled_b.dynamic_load).unwrap();
        let placed_b_stat = place_on_ground(&assembled_b.tree, &cfg_b, &BikeLoad::Static).unwrap();

        let dyn_entries = [
            DynamicBikeOverlayEntry {
                label: "Bike A".into(),
                placement: &placed_a_dyn,
                sketches: &sketches_a,
                style: LayerStyle::solid(0),
                brp_reach: None,
                cockpit_reach: None,
            },
            DynamicBikeOverlayEntry {
                label: "Bike B".into(),
                placement: &placed_b_dyn,
                sketches: &sketches_b,
                style: LayerStyle::solid(1),
                brp_reach: None,
                cockpit_reach: None,
            },
        ];
        let stat_entries = [
            StaticBikeOverlayEntry {
                label: "Static A".into(),
                placement: &placed_a_stat,
                sketches: &sketches_a,
                style: LayerStyle::solid(0),
            },
            StaticBikeOverlayEntry {
                label: "Static B".into(),
                placement: &placed_b_stat,
                sketches: &sketches_b,
                style: LayerStyle::solid(1),
            },
        ];

        let contains = |bounds: WorldBounds, pt: Point<World>| {
            pt.x() >= bounds.min().x()
                && pt.x() <= bounds.max().x()
                && pt.y() >= bounds.min().y()
                && pt.y() <= bounds.max().y()
        };

        let aligned_point = |placement: &GroundPlacement,
                             alignment: OverlayAlignment,
                             link: &str,
                             feat: FeatureName| {
            let pt = placement.feature_point(link, feat).unwrap().point();
            let spindle = placement
                .feature_point("bottom_bracket", FeatureName::BbSpindle)
                .unwrap()
                .point();
            let anchor = match alignment {
                OverlayAlignment::BottomBracketSpindle => spindle,
                OverlayAlignment::PlacedBrp => placement
                    .feature_point("saddle", FeatureName::Brp)
                    .unwrap()
                    .point(),
                OverlayAlignment::GroundAndBottomBracketX => {
                    Point::new(spindle.x(), placement.rear_tire_contact().point().y())
                }
            };
            Point::origin() + (pt - anchor)
        };

        // Dynamic target: None and ComparisonOverlay::Static across all three alignments.
        for alignment in [
            OverlayAlignment::BottomBracketSpindle,
            OverlayAlignment::PlacedBrp,
            OverlayAlignment::GroundAndBottomBracketX,
        ] {
            for (kind, overlay, placements) in [
                (
                    "dyn_no_target",
                    ComparisonOverlay::Dynamic {
                        entries: &dyn_entries,
                        target: None,
                    },
                    [&placed_a_dyn, &placed_b_dyn],
                ),
                (
                    "static",
                    ComparisonOverlay::Static {
                        entries: &stat_entries,
                    },
                    [&placed_a_stat, &placed_b_stat],
                ),
            ] {
                let saddle_scene = compare_bikes_view(
                    "Saddle",
                    kind,
                    alignment,
                    ViewRegion::SaddleEnvelope,
                    overlay,
                )
                .unwrap();
                let sb = saddle_scene
                    .view_bounds
                    .expect("SaddleEnvelope view_bounds");
                for p in placements {
                    let brp = aligned_point(p, alignment, "saddle", FeatureName::Brp);
                    let grip = aligned_point(p, alignment, "handlebar", FeatureName::HandGrip);
                    assert!(
                        contains(sb, brp),
                        "{kind} {alignment:?} SaddleEnvelope missing BRP {brp:?} in {sb:?}"
                    );
                    assert!(
                        !contains(sb, grip),
                        "{kind} {alignment:?} SaddleEnvelope should exclude grip {grip:?}"
                    );
                }

                let cockpit_scene = compare_bikes_view(
                    "Cockpit",
                    kind,
                    alignment,
                    ViewRegion::CockpitEnvelope,
                    overlay,
                )
                .unwrap();
                let cb = cockpit_scene
                    .view_bounds
                    .expect("CockpitEnvelope view_bounds");
                for p in placements {
                    let grip = aligned_point(p, alignment, "handlebar", FeatureName::HandGrip);
                    let brp = aligned_point(p, alignment, "saddle", FeatureName::Brp);
                    assert!(
                        contains(cb, grip),
                        "{kind} {alignment:?} CockpitEnvelope missing grip {grip:?} in {cb:?}"
                    );
                    assert!(
                        !contains(cb, brp),
                        "{kind} {alignment:?} CockpitEnvelope should exclude BRP {brp:?}"
                    );
                }
            }
        }
    }

    #[test]
    fn compare_bikes_view_cockpit_envelope_includes_head_tube_top_for_rear_only_frameset() {
        let parts = sample_bike_parts();
        let rear_parts = crate::RearFramesetParts {
            frame: parts.frame,
            bottom_bracket: parts.bottom_bracket,
            lower_cup: parts.lower_cup,
            fork: parts.fork,
            rear_wheel: parts.rear_wheel,
            front_wheel: parts.front_wheel,
            seatpost: parts.seatpost,
            saddle: parts.saddle,
        };
        let rear_assembled = crate::assemble_rear_frameset(&rear_parts, sample_fork_sag()).unwrap();
        let rear_sketches = crate::rear_frameset_sketches(&rear_parts).unwrap();
        let rear_cfg = neutral_config(&rear_assembled.tree);
        let rear_placed = place_on_ground(
            &rear_assembled.tree,
            &rear_cfg,
            &rear_assembled.dynamic_load,
        )
        .unwrap();

        let spindle = rear_placed
            .feature_point("bottom_bracket", FeatureName::BbSpindle)
            .unwrap()
            .point();
        let ht_top = rear_placed
            .feature_point("frame", FeatureName::HeadTubeTop)
            .unwrap()
            .point();
        let aligned_ht_top = Point::origin() + (ht_top - spindle);

        // Place target grip far from HeadTubeTop so HeadTubeTop can only enter view_bounds
        // if CockpitEnvelope explicitly includes it for entries without cockpit geometry.
        let far_target = FitTargetOverlay {
            brp_offset: Vector::new(Mm::from_const(-210.0), Mm::from_const(720.0)),
            grip_offset: Vector::new(Mm::from_const(580.0), Mm::from_const(790.0)),
            grip_ellipse: Some(TargetEllipse {
                semi_minor: Mm::from_const(10.0),
                semi_major: Mm::from_const(20.0),
                major_axis_heading: Heading::new(Deg::from_const(60.0)),
            }),
            show_brp_arc: false,
        };
        assert!(
            (aligned_ht_top - (Point::origin() + far_target.grip_offset))
                .norm()
                .value()
                > 150.0
        );

        let rear_entry = [DynamicBikeOverlayEntry {
            label: "Rear Only".into(),
            placement: &rear_placed,
            sketches: &rear_sketches,
            style: LayerStyle::solid(0),
            brp_reach: None,
            cockpit_reach: None,
        }];
        let scene = compare_bikes_view(
            "Rear-only Cockpit Crop",
            "with target",
            OverlayAlignment::BottomBracketSpindle,
            ViewRegion::CockpitEnvelope,
            ComparisonOverlay::Dynamic {
                entries: &rear_entry,
                target: Some(&far_target),
            },
        )
        .unwrap();
        let bounds = scene
            .view_bounds
            .expect("CockpitEnvelope sets view_bounds for rear-only frameset");
        assert!(
            aligned_ht_top.x() >= bounds.min().x() && aligned_ht_top.x() <= bounds.max().x(),
            "aligned HeadTubeTop {aligned_ht_top:?} outside x bounds {bounds:?}"
        );
        assert!(
            aligned_ht_top.y() >= bounds.min().y() && aligned_ht_top.y() <= bounds.max().y(),
            "aligned HeadTubeTop {aligned_ht_top:?} outside y bounds {bounds:?}"
        );
        let grip_pt = Point::origin() + far_target.grip_offset;
        assert!(
            grip_pt.x() >= bounds.min().x()
                && grip_pt.x() <= bounds.max().x()
                && grip_pt.y() >= bounds.min().y()
                && grip_pt.y() <= bounds.max().y()
        );

        // Mixed full bike + shorter rear-only frameset: per-entry check still includes
        // the rear-only frameset's HeadTubeTop even when another entry contributes cockpit geometry.
        use crate::parts::{FrameChart, FrameSpec, LowerBore, ReachDimension, SeatTubeDimension};
        let full_assembled =
            crate::assemble_bike(&parts, sample_fork_sag(), sample_max_spacers()).unwrap();
        let full_sketches = crate::bike_sketches(&parts).unwrap();
        let full_cfg = neutral_config(&full_assembled.tree);
        let full_placed = place_on_ground(
            &full_assembled.tree,
            &full_cfg,
            &full_assembled.dynamic_load,
        )
        .unwrap();

        let mut short_rear_parts = rear_parts;
        short_rear_parts.frame = FrameSpec::new(FrameChart {
            reach: ReachDimension::Reach(Mm::from_const(340.0)),
            stack: Mm::from_const(530.0),
            head_tube_angle: Deg::from_const(67.84),
            seat_tube_angle: Deg::from_const(74.84),
            head_tube_length: Mm::from_const(110.0),
            seat_tube: SeatTubeDimension::Length(Mm::from_const(450.0)),
            bb_drop: Mm::from_const(72.0),
            chainstay: Mm::from_const(450.0),
            lower_bore: LowerBore::Pressed44,
            min_post_insertion: Mm::ZERO,
            max_post_insertion: Mm::from_const(290.0),
        })
        .unwrap();
        let short_rear_assembled =
            crate::assemble_rear_frameset(&short_rear_parts, sample_fork_sag()).unwrap();
        let short_rear_sketches = crate::rear_frameset_sketches(&short_rear_parts).unwrap();
        let short_rear_cfg = neutral_config(&short_rear_assembled.tree);
        let short_rear_placed = place_on_ground(
            &short_rear_assembled.tree,
            &short_rear_cfg,
            &short_rear_assembled.dynamic_load,
        )
        .unwrap();
        let short_spindle = short_rear_placed
            .feature_point("bottom_bracket", FeatureName::BbSpindle)
            .unwrap()
            .point();
        let short_ht_top = short_rear_placed
            .feature_point("frame", FeatureName::HeadTubeTop)
            .unwrap()
            .point();
        let aligned_short_ht_top = Point::origin() + (short_ht_top - short_spindle);

        let mixed_scene = compare_bikes_view(
            "Mixed Full + Rear-only",
            "per-entry HeadTubeTop",
            OverlayAlignment::BottomBracketSpindle,
            ViewRegion::CockpitEnvelope,
            ComparisonOverlay::Dynamic {
                entries: &[
                    DynamicBikeOverlayEntry {
                        label: "Full".into(),
                        placement: &full_placed,
                        sketches: &full_sketches,
                        style: LayerStyle::solid(0),
                        brp_reach: None,
                        cockpit_reach: None,
                    },
                    DynamicBikeOverlayEntry {
                        label: "Short Rear".into(),
                        placement: &short_rear_placed,
                        sketches: &short_rear_sketches,
                        style: LayerStyle::solid(1),
                        brp_reach: None,
                        cockpit_reach: None,
                    },
                ],
                target: Some(&far_target),
            },
        )
        .unwrap();
        let mixed_bounds = mixed_scene
            .view_bounds
            .expect("mixed CockpitEnvelope bounds");
        assert!(
            aligned_short_ht_top.x() >= mixed_bounds.min().x()
                && aligned_short_ht_top.x() <= mixed_bounds.max().x()
                && aligned_short_ht_top.y() >= mixed_bounds.min().y()
                && aligned_short_ht_top.y() <= mixed_bounds.max().y(),
            "short rear HeadTubeTop {aligned_short_ht_top:?} outside {mixed_bounds:?}"
        );
    }
}
