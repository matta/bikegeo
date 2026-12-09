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
        use crate::units::SagPct;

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
            default_lower_cup: LowerCupSpec::new(LowerCupStandard::Ec44, Mm::from_const(12.0))
                .unwrap(),
            max_post_insertion: Some(Mm::from_const(290.0)),
            min_frame_insertion: Mm::ZERO,
        })
        .unwrap();
        let wheel = WheelSpec::new(Mm::from_const(372.0)).unwrap();
        crate::BikeParts {
            frame,
            bottom_bracket: BottomBracketSpec::concentric(),
            lower_cup: frame.chart().default_lower_cup,
            upper_headset: UpperHeadsetSpec::new(Mm::from_const(6.0), Mm::from_const(40.0))
                .unwrap(),
            fork: ForkSpec::suspension(
                Mm::from_const(514.5),
                Mm::from_const(44.0),
                Mm::from_const(110.0),
                SagPct::new(15.0).unwrap(),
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
        let assembled = crate::assemble_bike(&parts).unwrap();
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
        let assembled = crate::assemble_bike(&parts).unwrap();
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
        let assembled = crate::assemble_bike(&parts).unwrap();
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
        let assembled = crate::assemble_bike(&parts).unwrap();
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
        let conc_assembled = crate::assemble_bike(&conc_parts).unwrap();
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
        let ecc_assembled = crate::assemble_bike(&ecc_parts).unwrap();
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
}
