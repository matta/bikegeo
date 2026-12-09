//! Generic 2D scene primitives and view builders for placed bicycles and sub-trees.
//!
//! [`Scene`] and its layers are plain, serialization-friendly world-space
//! drawing values decoupled from any particular chart layout or SVG renderer.

use crate::error::BikeError;
use crate::geometry::{Heading, Point, Vector, World};
use crate::sketch::{Shape, StyleRole};
use crate::units::{Deg, Mm};

/// Visual style hints attached to a [`SceneLayer`].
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

/// Plain, serialization-friendly 2D scene ready for any renderer backend.
#[derive(Clone, Debug, PartialEq)]
pub struct Scene {
    /// Primary diagram title.
    pub title: String,
    /// Secondary subtitle line (load state, units, configuration summary).
    pub subtitle: String,
    /// Ordered layers drawn back-to-front.
    pub layers: Vec<SceneLayer>,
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
                let r = Mm::from_const(radius.value().abs());
                let a0 = start_angle.value();
                let a1 = a0 + sweep_angle.value();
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
    fn layer_style_validates_opacity() {
        assert!(LayerStyle::new(Some(0), 0.0, false).is_err());
        assert!(LayerStyle::new(Some(0), -0.5, false).is_err());
        assert!(LayerStyle::new(Some(0), 1.5, false).is_err());
        assert!(LayerStyle::new(Some(0), f64::NAN, false).is_err());
        assert_eq!(LayerStyle::new(Some(1), 0.5, true).unwrap().opacity(), 0.5);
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
}
