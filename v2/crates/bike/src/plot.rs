//! Generic independent-axis 2D XY plot primitives.
//!
//! Unlike [`Scene`](crate::Scene), whose coordinates live in isotropic `Mm`
//! physical world space, [`Plot`] represents data charts where X and Y have
//! independent units and aspect ratios (for example, fork axle-to-crown in
//! millimeters vs. BRP angle in degrees). This module has no bicycle-domain
//! dependencies.

use crate::error::BikeError;
use crate::sketch::{LayerStyle, StyleRole};

/// Finite 2D coordinate pair in an XY plot's own axis units.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct PlotPoint {
    x: f64,
    y: f64,
}

impl PlotPoint {
    /// Builds a validated [`PlotPoint`] from finite `x` and `y` axis values.
    ///
    /// # Errors
    ///
    /// Returns [`BikeError::InvalidInput`] if either `x` or `y` is non-finite.
    pub fn new(x: f64, y: f64) -> Result<Self, BikeError> {
        if !x.is_finite() || !y.is_finite() {
            return Err(BikeError::InvalidInput(format!(
                "plot point coordinates must be finite, got ({x}, {y})"
            )));
        }
        Ok(Self {
            x: if x == 0.0 { 0.0 } else { x },
            y: if y == 0.0 { 0.0 } else { y },
        })
    }

    /// Returns the horizontal axis coordinate.
    pub const fn x(self) -> f64 {
        self.x
    }

    /// Returns the vertical axis coordinate.
    pub const fn y(self) -> f64 {
        self.y
    }
}

/// Configuration for one axis of a [`Plot`], guaranteeing valid finite `bounds`
/// (`min < max`) and positive finite `tick_step` when set.
#[derive(Clone, Debug, PartialEq)]
pub struct PlotAxisSpec {
    /// Axis title displayed alongside the plot.
    pub label: String,
    /// Unit suffix appended to rendered tick labels (such as `"°"` or `""`).
    pub unit_suffix: String,
    bounds: Option<(f64, f64)>,
    tick_step: Option<f64>,
}

impl PlotAxisSpec {
    /// Builds a validated [`PlotAxisSpec`] with optional explicit `(min, max)` bounds
    /// (`min < max`, both finite) and positive finite `tick_step`.
    ///
    /// # Errors
    ///
    /// Returns [`BikeError::InvalidInput`] if `bounds` or `tick_step` violate their invariants.
    pub fn new(
        label: impl Into<String>,
        unit_suffix: impl Into<String>,
        bounds: Option<(f64, f64)>,
        tick_step: Option<f64>,
    ) -> Result<Self, BikeError> {
        if let Some((lo, hi)) = bounds
            && (!lo.is_finite() || !hi.is_finite() || lo >= hi)
        {
            return Err(BikeError::InvalidInput(format!(
                "plot axis bounds must satisfy finite min < max, got ({lo}, {hi})"
            )));
        }
        if let Some(step) = tick_step
            && (!step.is_finite() || step <= 0.0)
        {
            return Err(BikeError::InvalidInput(format!(
                "plot axis tick_step must be positive and finite, got {step}"
            )));
        }
        Ok(Self {
            label: label.into(),
            unit_suffix: unit_suffix.into(),
            bounds,
            tick_step,
        })
    }

    /// Creates a [`PlotAxisSpec`] with data-inferred bounds and automatic tick spacing.
    pub fn auto(label: impl Into<String>, unit_suffix: impl Into<String>) -> Self {
        Self {
            label: label.into(),
            unit_suffix: unit_suffix.into(),
            bounds: None,
            tick_step: None,
        }
    }

    /// Optional explicit `(min, max)` bounds; inferred from data when `None`.
    pub const fn bounds(&self) -> Option<(f64, f64)> {
        self.bounds
    }

    /// Optional explicit grid and tick interval; chosen automatically when `None`.
    pub const fn tick_step(&self) -> Option<f64> {
        self.tick_step
    }
}

/// One 2D primitive inside an independent-axis [`PlotLayer`].
#[derive(Clone, Debug, PartialEq)]
pub enum PlotShape {
    /// Straight line segment between `start` and `end`.
    Segment {
        /// Segment start point in plot coordinates.
        start: PlotPoint,
        /// Segment end point in plot coordinates.
        end: PlotPoint,
        /// Semantic style role.
        role: StyleRole,
    },
    /// Open sequence of connected segments.
    Polyline {
        /// Ordered vertices along the polyline.
        points: Vec<PlotPoint>,
        /// Semantic style role.
        role: StyleRole,
    },
    /// Closed polygon defined by its boundary vertices.
    Polygon {
        /// Ordered vertices around the polygon perimeter.
        points: Vec<PlotPoint>,
        /// Semantic style role.
        role: StyleRole,
    },
    /// Point marker with an optional short text label.
    Marker {
        /// Marker coordinate in plot space.
        point: PlotPoint,
        /// Optional short label placed near the marker.
        label: Option<String>,
        /// Semantic style role.
        role: StyleRole,
    },
}

/// Data-space text annotation placed in a [`PlotLayer`].
#[derive(Clone, Debug, PartialEq)]
pub struct PlotLabel {
    /// Anchor position in plot coordinates.
    pub point: PlotPoint,
    /// Annotation text to display near `point`.
    pub text: String,
    /// Semantic role governing text color.
    pub role: StyleRole,
}

/// Named group of [`PlotShape`]s and [`PlotLabel`]s sharing a [`LayerStyle`].
#[derive(Clone, Debug, PartialEq)]
pub struct PlotLayer {
    /// Machine-readable layer identifier.
    pub name: String,
    /// Optional human-readable label included in the legend when present.
    pub legend_label: Option<String>,
    /// Style hints applied across this layer's primitives.
    pub style: LayerStyle,
    /// Data-space geometry primitives in draw order.
    pub shapes: Vec<PlotShape>,
    /// Data-space text labels attached to this layer.
    pub labels: Vec<PlotLabel>,
}

/// Plain, serialization-friendly independent-axis XY chart ready for any renderer backend.
#[derive(Clone, Debug, PartialEq)]
pub struct Plot {
    /// Primary chart title.
    pub title: String,
    /// Secondary subtitle line (load state, units, fixed parameters).
    pub subtitle: String,
    /// Horizontal axis specification.
    pub x_axis: PlotAxisSpec,
    /// Vertical axis specification.
    pub y_axis: PlotAxisSpec,
    /// Ordered layers drawn back-to-front.
    pub layers: Vec<PlotLayer>,
}

impl Plot {
    /// Creates a [`Plot`] from validated [`PlotAxisSpec`] axes and layers.
    pub fn new(
        title: impl Into<String>,
        subtitle: impl Into<String>,
        x_axis: PlotAxisSpec,
        y_axis: PlotAxisSpec,
        layers: Vec<PlotLayer>,
    ) -> Self {
        Self {
            title: title.into(),
            subtitle: subtitle.into(),
            x_axis,
            y_axis,
            layers,
        }
    }

    /// Returns the tight axis-aligned data bounds `(min, max)` across all shapes and labels,
    /// or `None` if the plot has no points.
    pub fn data_bounds(&self) -> Option<(PlotPoint, PlotPoint)> {
        let mut bounds: Option<(f64, f64, f64, f64)> = None;
        let mut include = |pt: PlotPoint| {
            let (x, y) = (pt.x(), pt.y());
            bounds = Some(match bounds {
                None => (x, x, y, y),
                Some((min_x, max_x, min_y, max_y)) => {
                    (min_x.min(x), max_x.max(x), min_y.min(y), max_y.max(y))
                }
            });
        };
        for layer in &self.layers {
            for shape in &layer.shapes {
                match shape {
                    PlotShape::Segment { start, end, .. } => {
                        include(*start);
                        include(*end);
                    }
                    PlotShape::Polyline { points, .. } | PlotShape::Polygon { points, .. } => {
                        for &pt in points {
                            include(pt);
                        }
                    }
                    PlotShape::Marker { point, .. } => include(*point),
                }
            }
            for label in &layer.labels {
                include(label.point);
            }
        }
        let (min_x, max_x, min_y, max_y) = bounds?;
        Some((
            PlotPoint::new(min_x, min_y).ok()?,
            PlotPoint::new(max_x, max_y).ok()?,
        ))
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn plot_point_rejects_non_finite_coordinates() {
        for bad in [f64::NAN, f64::INFINITY, f64::NEG_INFINITY] {
            assert!(matches!(
                PlotPoint::new(bad, 1.0),
                Err(BikeError::InvalidInput(_))
            ));
            assert!(matches!(
                PlotPoint::new(1.0, bad),
                Err(BikeError::InvalidInput(_))
            ));
        }
        let pt = PlotPoint::new(-0.0, 42.5).unwrap();
        assert_eq!(pt.x(), 0.0);
        assert!(pt.x().is_sign_positive());
        assert_eq!(pt.y(), 42.5);
    }

    #[test]
    fn plot_axis_spec_validates_bounds_and_tick_step() {
        let valid = PlotAxisSpec::new("A2C", " mm", Some((475.0, 515.0)), Some(5.0)).unwrap();
        assert_eq!(valid.bounds(), Some((475.0, 515.0)));
        assert_eq!(valid.tick_step(), Some(5.0));

        let auto = PlotAxisSpec::auto("Auto", "");
        assert_eq!(auto.bounds(), None);
        assert_eq!(auto.tick_step(), None);

        for bad_bounds in [
            Some((500.0, 500.0)),
            Some((515.0, 475.0)),
            Some((f64::NAN, 500.0)),
            Some((475.0, f64::INFINITY)),
        ] {
            assert!(matches!(
                PlotAxisSpec::new("Bad", "", bad_bounds, Some(5.0)),
                Err(BikeError::InvalidInput(_))
            ));
        }

        for bad_step in [Some(0.0), Some(-1.0), Some(f64::NAN), Some(f64::INFINITY)] {
            assert!(matches!(
                PlotAxisSpec::new("Bad", "", Some((475.0, 515.0)), bad_step),
                Err(BikeError::InvalidInput(_))
            ));
        }
    }

    #[test]
    fn plot_data_bounds_covers_empty_and_all_primitives() {
        let x_axis = PlotAxisSpec::auto("X", "");
        let y_axis = PlotAxisSpec::auto("Y", "°");
        let empty = Plot::new("Empty", "none", x_axis.clone(), y_axis.clone(), Vec::new());
        assert_eq!(empty.data_bounds(), None);

        let plot = Plot::new(
            "Data",
            "shapes + labels",
            x_axis,
            y_axis,
            vec![PlotLayer {
                name: "series".into(),
                legend_label: Some("Series".into()),
                style: LayerStyle::solid(0),
                shapes: vec![
                    PlotShape::Segment {
                        start: PlotPoint::new(475.0, 72.0).unwrap(),
                        end: PlotPoint::new(500.0, 74.0).unwrap(),
                        role: StyleRole::Reference,
                    },
                    PlotShape::Polyline {
                        points: vec![
                            PlotPoint::new(480.0, 71.5).unwrap(),
                            PlotPoint::new(515.0, 76.0).unwrap(),
                        ],
                        role: StyleRole::PrimaryOutline,
                    },
                    PlotShape::Polygon {
                        points: vec![
                            PlotPoint::new(476.0, 72.5).unwrap(),
                            PlotPoint::new(490.0, 72.5).unwrap(),
                            PlotPoint::new(490.0, 77.2).unwrap(),
                        ],
                        role: StyleRole::Region,
                    },
                    PlotShape::Marker {
                        point: PlotPoint::new(470.0, 73.0).unwrap(),
                        label: Some("M".into()),
                        role: StyleRole::Landmark,
                    },
                ],
                labels: vec![PlotLabel {
                    point: PlotPoint::new(510.0, 78.5).unwrap(),
                    text: "Peak".into(),
                    role: StyleRole::Landmark,
                }],
            }],
        );

        let (min_pt, max_pt) = plot.data_bounds().unwrap();
        assert_eq!(min_pt, PlotPoint::new(470.0, 71.5).unwrap());
        assert_eq!(max_pt, PlotPoint::new(515.0, 78.5).unwrap());
    }
}
