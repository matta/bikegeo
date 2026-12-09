//! Part-local 2D outline primitives and per-link sketch collections.
//!
//! Sketches stay separate from [`Features`] so kinematic assembly never depends
//! on how parts are drawn. All shapes here are plain, serialization-friendly
//! values parameterized by coordinate space (`PartLocal` on parts, `World`
//! after placement), carrying semantic [`StyleRole`] tags rather than colors.
//!
//! [`Features`]: crate::Features

use std::collections::BTreeMap;

use crate::error::BikeError;
use crate::geometry::{Heading, PartLocal, Point, Transform};
use crate::units::{Deg, Mm};

/// Semantic visual role of a sketch or scene primitive.
///
/// Rendering crates map roles onto concrete stroke widths, dash patterns, and
/// accessible colors without embedding styling choices in `bikegeo-core`.
#[derive(Copy, Clone, Debug, PartialEq, Eq, Hash)]
pub enum StyleRole {
    /// Main structural outline of a physical part (tubes, arms, blades).
    PrimaryOutline,
    /// Secondary structural geometry (rims, spokes, shell rings, ticks).
    SecondaryDetail,
    /// Centerline, orbit, or neutral construction reference.
    Reference,
    /// Named fit or geometry landmark (BRP, sit bones, grip, collar).
    Landmark,
    /// Outer tire circumference.
    Tire,
    /// Ground contact line.
    Ground,
    /// Kinematic joint attachment marker.
    Joint,
    /// Dashed assembly guide connecting exploded parent and child frames.
    Guide,
    /// Emphasized comparison delta or motion highlight.
    Highlight,
    /// Softly filled region such as an acceptance oval, target band, or ribbon interior.
    Region,
    /// Dashed hollow measurement-uncertainty contour such as 1σ or 2σ ellipses.
    Uncertainty,
}

/// Visual style hints attached to a scene or plot layer.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct LayerStyle {
    /// Optional categorical series index mapped to a palette color by renderers.
    pub series_index: Option<usize>,
    opacity: f64,
    /// Draws outlines dashed (for ghost/reference placements) when `true`.
    pub dashed: bool,
}

impl LayerStyle {
    /// Builds a validated [`LayerStyle`] with opacity in `(0.0, 1.0]`.
    ///
    /// # Errors
    ///
    /// Returns [`BikeError::InvalidInput`] if `opacity` is non-finite or outside `(0.0, 1.0]`.
    pub fn new(series_index: Option<usize>, opacity: f64, dashed: bool) -> Result<Self, BikeError> {
        if !opacity.is_finite() || opacity <= 0.0 || opacity > 1.0 {
            return Err(BikeError::InvalidInput(format!(
                "layer opacity must be in (0.0, 1.0], got {opacity}"
            )));
        }
        Ok(Self {
            series_index,
            opacity,
            dashed,
        })
    }

    /// Solid opaque style assigned to categorical series `series_index`.
    pub const fn solid(series_index: usize) -> Self {
        Self {
            series_index: Some(series_index),
            opacity: 1.0,
            dashed: false,
        }
    }

    /// Semi-transparent dashed style for ghost/reference placements.
    pub const fn ghost(series_index: usize) -> Self {
        Self {
            series_index: Some(series_index),
            opacity: 0.55,
            dashed: true,
        }
    }

    /// Neutral full-opacity style with no series color override.
    pub const fn neutral() -> Self {
        Self {
            series_index: None,
            opacity: 1.0,
            dashed: false,
        }
    }

    /// Returns the validated layer opacity in `(0.0, 1.0]`.
    pub const fn opacity(self) -> f64 {
        self.opacity
    }
}

impl Default for LayerStyle {
    fn default() -> Self {
        Self::neutral()
    }
}

/// One 2D drawing primitive in coordinate space `S`.
#[derive(Clone, Debug, PartialEq)]
pub enum Shape<S> {
    /// Straight line segment between `start` and `end`.
    Segment {
        /// Start point in space `S`.
        start: Point<S>,
        /// End point in space `S`.
        end: Point<S>,
        /// Semantic style role.
        role: StyleRole,
    },
    /// Open sequence of connected line segments.
    Polyline {
        /// Ordered vertices along the polyline.
        points: Vec<Point<S>>,
        /// Semantic style role.
        role: StyleRole,
    },
    /// Closed polygon defined by its boundary vertices.
    Polygon {
        /// Ordered vertices around the polygon perimeter.
        points: Vec<Point<S>>,
        /// Semantic style role.
        role: StyleRole,
    },
    /// Full circle centered at `center` with the given `radius`.
    Circle {
        /// Center point in space `S`.
        center: Point<S>,
        /// Circle radius in millimeters.
        radius: Mm,
        /// Semantic style role.
        role: StyleRole,
    },
    /// Circular arc starting at `start_angle` and sweeping counterclockwise by `sweep_angle`.
    Arc {
        /// Center point in space `S`.
        center: Point<S>,
        /// Arc radius in millimeters.
        radius: Mm,
        /// Starting angle in degrees, counterclockwise from `+X` in space `S`.
        start_angle: Deg,
        /// Signed angular sweep in degrees (positive is counterclockwise).
        sweep_angle: Deg,
        /// Semantic style role.
        role: StyleRole,
    },
    /// Full ellipse centered at `center`, rotated counterclockwise by `major_axis_angle`.
    Ellipse {
        /// Center point in space `S`.
        center: Point<S>,
        /// Semi-axis length along `major_axis_angle` in millimeters.
        semi_major: Mm,
        /// Semi-axis length perpendicular to `major_axis_angle` in millimeters.
        semi_minor: Mm,
        /// Counterclockwise angle of the `semi_major` axis from `+X` in space `S`.
        major_axis_angle: Deg,
        /// Semantic style role.
        role: StyleRole,
    },
    /// Point marker with an optional short text label.
    Marker {
        /// Marker position in space `S`.
        point: Point<S>,
        /// Optional short label placed near the marker.
        label: Option<String>,
        /// Semantic style role.
        role: StyleRole,
    },
}

impl<S> Shape<S> {
    /// Transforms this shape from coordinate space `S` into `To`.
    pub fn transform<To>(&self, tf: Transform<S, To>) -> Shape<To> {
        match self {
            Self::Segment { start, end, role } => Shape::Segment {
                start: tf.apply_point(*start),
                end: tf.apply_point(*end),
                role: *role,
            },
            Self::Polyline { points, role } => Shape::Polyline {
                points: points.iter().map(|&p| tf.apply_point(p)).collect(),
                role: *role,
            },
            Self::Polygon { points, role } => Shape::Polygon {
                points: points.iter().map(|&p| tf.apply_point(p)).collect(),
                role: *role,
            },
            Self::Circle {
                center,
                radius,
                role,
            } => Shape::Circle {
                center: tf.apply_point(*center),
                radius: *radius,
                role: *role,
            },
            Self::Arc {
                center,
                radius,
                start_angle,
                sweep_angle,
                role,
            } => Shape::Arc {
                center: tf.apply_point(*center),
                radius: *radius,
                start_angle: Heading::<S>::new(*start_angle)
                    .turn(tf.pose_in_dst().heading().deg())
                    .deg(),
                sweep_angle: *sweep_angle,
                role: *role,
            },
            Self::Ellipse {
                center,
                semi_major,
                semi_minor,
                major_axis_angle,
                role,
            } => Shape::Ellipse {
                center: tf.apply_point(*center),
                semi_major: *semi_major,
                semi_minor: *semi_minor,
                major_axis_angle: Heading::<S>::new(*major_axis_angle)
                    .turn(tf.pose_in_dst().heading().deg())
                    .deg(),
                role: *role,
            },
            Self::Marker { point, label, role } => Shape::Marker {
                point: tf.apply_point(*point),
                label: label.clone(),
                role: *role,
            },
        }
    }
}

/// Side-view outline of one bicycle part or rigid link in `PartLocal`.
#[derive(Clone, Debug, Default, PartialEq)]
pub struct PartSketch {
    shapes: Vec<Shape<PartLocal>>,
}

impl PartSketch {
    /// Bundles part-local primitives into a [`PartSketch`].
    pub fn new(shapes: Vec<Shape<PartLocal>>) -> Self {
        Self { shapes }
    }

    /// Returns the part-local primitives making up this sketch.
    pub fn shapes(&self) -> &[Shape<PartLocal>] {
        &self.shapes
    }

    /// Returns `true` when this sketch contains no primitives.
    pub fn is_empty(&self) -> bool {
        self.shapes.is_empty()
    }

    /// Transforms every primitive in this sketch into coordinate space `To`.
    pub fn transform<To>(&self, tf: Transform<PartLocal, To>) -> Vec<Shape<To>> {
        self.shapes
            .iter()
            .map(|shape| shape.transform(tf))
            .collect()
    }
}

/// Deterministic map from kinematic link name to its [`PartSketch`].
#[derive(Clone, Debug, Default, PartialEq)]
pub struct LinkSketches {
    by_link: BTreeMap<String, PartSketch>,
}

impl LinkSketches {
    /// Creates an empty link-to-sketch map.
    pub fn new() -> Self {
        Self::default()
    }

    /// Inserts `sketch` under `link_name`.
    ///
    /// # Errors
    ///
    /// Returns [`BikeError::InvalidInput`] if `link_name` is empty or already present.
    pub fn insert(
        &mut self,
        link_name: impl Into<String>,
        sketch: PartSketch,
    ) -> Result<(), BikeError> {
        let link_name = link_name.into();
        if link_name.is_empty() {
            return Err(BikeError::InvalidInput(
                "sketch link name must not be empty".into(),
            ));
        }
        if self.by_link.contains_key(&link_name) {
            return Err(BikeError::InvalidInput(format!(
                "sketch for link {link_name} is listed twice"
            )));
        }
        self.by_link.insert(link_name, sketch);
        Ok(())
    }

    /// Builds a [`LinkSketches`] map from `(link_name, sketch)` pairs.
    ///
    /// # Errors
    ///
    /// Returns [`BikeError::InvalidInput`] on any empty or duplicate link name.
    pub fn from_entries(
        entries: impl IntoIterator<Item = (String, PartSketch)>,
    ) -> Result<Self, BikeError> {
        let mut map = Self::new();
        for (name, sketch) in entries {
            map.insert(name, sketch)?;
        }
        Ok(map)
    }

    /// Returns the sketch registered for `link_name`, if any.
    pub fn get(&self, link_name: &str) -> Option<&PartSketch> {
        self.by_link.get(link_name)
    }

    /// Iterates over `(link_name, sketch)` pairs in deterministic link-name order.
    pub fn iter(&self) -> impl Iterator<Item = (&str, &PartSketch)> {
        self.by_link
            .iter()
            .map(|(name, sketch)| (name.as_str(), sketch))
    }

    /// Returns the number of registered link sketches.
    pub fn len(&self) -> usize {
        self.by_link.len()
    }

    /// Returns `true` when no link sketches are registered.
    pub fn is_empty(&self) -> bool {
        self.by_link.is_empty()
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::geometry::{Pose, World};

    #[test]
    fn shape_transform_preserves_lengths_radii_and_arc_sweep() {
        let tf = Transform::<PartLocal, World>::from_origin_pose(Pose::new(
            Point::new(Mm::from_const(100.0), Mm::from_const(-50.0)),
            Heading::new(Deg::from_const(90.0)),
        ));

        let seg = Shape::Segment {
            start: Point::origin(),
            end: Point::new(Mm::from_const(40.0), Mm::ZERO),
            role: StyleRole::PrimaryOutline,
        };
        let Shape::Segment { start, end, .. } = seg.transform(tf) else {
            panic!("expected Segment");
        };
        assert!((start.x().value() - 100.0).abs() < 1e-12);
        assert!((start.y().value() - (-50.0)).abs() < 1e-12);
        assert!((end.x().value() - 100.0).abs() < 1e-12);
        assert!((end.y().value() - (-10.0)).abs() < 1e-12);
        assert!((start.distance_to(end).value() - 40.0).abs() < 1e-12);

        let arc = Shape::Arc {
            center: Point::origin(),
            radius: Mm::from_const(12.5),
            start_angle: Deg::from_const(15.0),
            sweep_angle: Deg::from_const(-60.0),
            role: StyleRole::Reference,
        };
        let Shape::Arc {
            center,
            radius,
            start_angle,
            sweep_angle,
            ..
        } = arc.transform(tf)
        else {
            panic!("expected Arc");
        };
        assert_eq!(
            center,
            Point::new(Mm::from_const(100.0), Mm::from_const(-50.0))
        );
        assert_eq!(radius, Mm::from_const(12.5));
        assert!((start_angle.value() - 105.0).abs() < 1e-12);
        assert_eq!(sweep_angle, Deg::from_const(-60.0));

        let poly = Shape::Polyline {
            points: vec![Point::origin(), Point::new(Mm::from_const(10.0), Mm::ZERO)],
            role: StyleRole::SecondaryDetail,
        };
        let Shape::Polyline { points, .. } = poly.transform(tf) else {
            panic!("expected Polyline");
        };
        assert_eq!(points.len(), 2);

        let polygon = Shape::Polygon {
            points: vec![
                Point::origin(),
                Point::new(Mm::from_const(10.0), Mm::ZERO),
                Point::new(Mm::ZERO, Mm::from_const(10.0)),
            ],
            role: StyleRole::PrimaryOutline,
        };
        let Shape::Polygon { points, .. } = polygon.transform(tf) else {
            panic!("expected Polygon");
        };
        assert_eq!(points.len(), 3);

        let circle = Shape::Circle {
            center: Point::new(Mm::from_const(5.0), Mm::ZERO),
            radius: Mm::from_const(8.0),
            role: StyleRole::Tire,
        };
        let Shape::Circle { center, radius, .. } = circle.transform(tf) else {
            panic!("expected Circle");
        };
        assert!((center.x().value() - 100.0).abs() < 1e-12);
        assert!((center.y().value() - (-45.0)).abs() < 1e-12);
        assert_eq!(radius, Mm::from_const(8.0));

        let marker = Shape::Marker {
            point: Point::origin(),
            label: Some("BB".into()),
            role: StyleRole::Landmark,
        };
        let Shape::Marker { point, label, .. } = marker.transform(tf) else {
            panic!("expected Marker");
        };
        assert_eq!(
            point,
            Point::new(Mm::from_const(100.0), Mm::from_const(-50.0))
        );
        assert_eq!(label.as_deref(), Some("BB"));

        let ellipse = Shape::Ellipse {
            center: Point::new(Mm::from_const(10.0), Mm::ZERO),
            semi_major: Mm::from_const(15.0),
            semi_minor: Mm::from_const(10.0),
            major_axis_angle: Deg::from_const(24.0),
            role: StyleRole::Region,
        };
        let Shape::Ellipse {
            center,
            semi_major,
            semi_minor,
            major_axis_angle,
            role,
        } = ellipse.transform(tf)
        else {
            panic!("expected Ellipse");
        };
        assert!((center.x().value() - 100.0).abs() < 1e-12);
        assert!((center.y().value() - (-40.0)).abs() < 1e-12);
        assert_eq!(semi_major, Mm::from_const(15.0));
        assert_eq!(semi_minor, Mm::from_const(10.0));
        assert!((major_axis_angle.value() - 114.0).abs() < 1e-12);
        assert_eq!(role, StyleRole::Region);
    }

    #[test]
    fn layer_style_validates_opacity() {
        assert!(LayerStyle::new(Some(0), 0.0, false).is_err());
        assert!(LayerStyle::new(Some(0), -0.5, false).is_err());
        assert!(LayerStyle::new(Some(0), 1.5, false).is_err());
        assert!(LayerStyle::new(Some(0), f64::NAN, false).is_err());
        assert_eq!(LayerStyle::new(Some(1), 0.5, true).unwrap().opacity(), 0.5);
    }

    #[test]
    fn link_sketches_rejects_empty_and_duplicate_names() {
        let mut map = LinkSketches::new();
        assert!(map.is_empty());
        assert!(matches!(
            map.insert("", PartSketch::default()),
            Err(BikeError::InvalidInput(_))
        ));
        map.insert("frame", PartSketch::default()).unwrap();
        assert_eq!(map.len(), 1);
        assert!(matches!(
            map.insert("frame", PartSketch::default()),
            Err(BikeError::InvalidInput(_))
        ));
    }
}
