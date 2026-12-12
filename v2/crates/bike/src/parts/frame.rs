//! Frame: a geometry chart as published, and the features it places.
//!
//! `PartLocal` origin is the BB shell center, with `+X` forward and `+Y` up. Each
//! feature's heading points along the tube or axis it sits on.

#![expect(
    missing_docs,
    clippy::missing_errors_doc,
    clippy::missing_panics_doc,
    reason = "not yet documented"
)]

use crate::error::BikeError;
use crate::features::{Feature, FeatureKind, FeatureName, Features};
use crate::geometry::{Heading, Point, Pose, deflection_over_span, right_triangle_leg};
use crate::sketch::{PartSketch, Shape, StyleRole};
pub use crate::standards::LowerBore;
use crate::units::{Deg, Mm};

/// How a chart gives the head tube's horizontal position.
#[derive(Copy, Clone, Debug, PartialEq)]
pub enum ReachDimension {
    Reach(Mm),
    /// Horizontal top tube from the head tube top back to the seat tube axis;
    /// reach follows from it with stack and seat tube angle.
    EffectiveTopTube(Mm),
}

/// How a chart gives the seat tube's length from the BB center.
#[derive(Copy, Clone, Debug, PartialEq)]
pub enum SeatTubeDimension {
    /// Center of the BB to the top of the seat tube.
    Length(Mm),
    /// Center of the BB to the top tube junction, plus the tube above it.
    CenterToCenter {
        center_to_center: Mm,
        top_offset: Mm,
    },
}

/// A frame's geometry chart as published, with the frame's lower bore and
/// explicit seatpost insertion limits.
///
/// Both `min_post_insertion` and `max_post_insertion` are required explicit
/// bounds with no implicit cushion or fallback (unpublished limits enter as
/// `assumed` entries in `frames.toml`). Lower headset cups are separate parts
/// rather than per-frame defaults.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct FrameChart {
    pub reach: ReachDimension,
    pub stack: Mm,
    pub head_tube_angle: Deg,
    pub seat_tube_angle: Deg,
    pub head_tube_length: Mm,
    pub seat_tube: SeatTubeDimension,
    pub bb_drop: Mm,
    pub chainstay: Mm,
    pub lower_bore: LowerBore,
    pub min_post_insertion: Mm,
    pub max_post_insertion: Mm,
}

/// A validated frame chart.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct FrameSpec {
    chart: FrameChart,
}

impl FrameSpec {
    pub fn new(chart: FrameChart) -> Result<Self, BikeError> {
        let spec = Self { chart };
        if chart.stack <= Mm::ZERO {
            return Err(BikeError::InvalidInput(format!(
                "frame stack must be positive, got {}",
                chart.stack
            )));
        }
        if chart.head_tube_angle <= Deg::ZERO || chart.head_tube_angle >= Deg::from_const(180.0) {
            return Err(BikeError::InvalidInput(format!(
                "head tube angle must be in (0°, 180°), got {}",
                chart.head_tube_angle
            )));
        }
        if chart.seat_tube_angle <= Deg::ZERO || chart.seat_tube_angle >= Deg::from_const(180.0) {
            return Err(BikeError::InvalidInput(format!(
                "seat tube angle must be in (0°, 180°), got {}",
                chart.seat_tube_angle
            )));
        }
        // Reach and seat tube length derive from stack and seat tube angle, so
        // they are checked after them.
        let positive = |what: &str, v: Mm| {
            if v > Mm::ZERO {
                Ok(())
            } else {
                Err(BikeError::InvalidInput(format!(
                    "{what} must be positive, got {v}"
                )))
            }
        };
        match chart.reach {
            ReachDimension::Reach(reach) => {
                positive("frame reach", reach)?;
                positive(
                    "effective top tube from frame reach",
                    spec.try_effective_top_tube()?,
                )?;
            }
            ReachDimension::EffectiveTopTube(ett) => {
                positive("effective top tube", ett)?;
                positive("frame reach from effective top tube", spec.try_reach()?)?;
            }
        }
        let seat_tube_length = match chart.seat_tube {
            SeatTubeDimension::Length(length) => {
                positive("seat tube length", length)?;
                length
            }
            SeatTubeDimension::CenterToCenter {
                center_to_center,
                top_offset,
            } => {
                positive("seat tube center to center", center_to_center)?;
                if top_offset < Mm::ZERO {
                    return Err(BikeError::InvalidInput(format!(
                        "seat tube top offset must be non-negative, got {}",
                        top_offset
                    )));
                }
                center_to_center.checked_add(top_offset)?
            }
        };
        if chart.head_tube_length <= Mm::ZERO {
            return Err(BikeError::InvalidInput(format!(
                "head tube length must be positive, got {}",
                chart.head_tube_length
            )));
        }
        if chart.chainstay <= chart.bb_drop.abs() {
            return Err(BikeError::InvalidInput(format!(
                "chainstay ({}) must exceed |bb_drop| ({})",
                chart.chainstay, chart.bb_drop
            )));
        }
        if chart.min_post_insertion < Mm::ZERO {
            return Err(BikeError::InvalidInput(format!(
                "min_post_insertion must be non-negative, got {}",
                chart.min_post_insertion
            )));
        }
        if chart.max_post_insertion <= Mm::ZERO {
            return Err(BikeError::InvalidInput(format!(
                "max_post_insertion must be positive, got {}",
                chart.max_post_insertion
            )));
        }
        if chart.min_post_insertion > chart.max_post_insertion {
            return Err(BikeError::InvalidInput(format!(
                "frame allows no insertion: min_post_insertion {} > max_post_insertion {}",
                chart.min_post_insertion, chart.max_post_insertion
            )));
        }
        if chart.max_post_insertion > seat_tube_length {
            return Err(BikeError::InvalidInput(format!(
                "max_post_insertion ({}) exceeds seat_tube_length ({seat_tube_length})",
                chart.max_post_insertion
            )));
        }
        Ok(spec)
    }

    pub const fn chart(&self) -> FrameChart {
        self.chart
    }

    fn try_reach(&self) -> Result<Mm, BikeError> {
        match self.chart.reach {
            ReachDimension::Reach(reach) => Ok(reach),
            ReachDimension::EffectiveTopTube(ett) => {
                let slope = Deg::from_const(90.0).checked_sub(self.chart.seat_tube_angle)?;
                Ok(ett.checked_sub(deflection_over_span(self.chart.stack, slope))?)
            }
        }
    }

    /// Reach as charted, or derived from the effective top tube.
    pub fn reach(&self) -> Mm {
        self.try_reach().expect("validated frame reach is finite")
    }

    fn try_effective_top_tube(&self) -> Result<Mm, BikeError> {
        match self.chart.reach {
            ReachDimension::EffectiveTopTube(ett) => Ok(ett),
            ReachDimension::Reach(reach) => {
                let slope = Deg::from_const(90.0).checked_sub(self.chart.seat_tube_angle)?;
                Ok(reach.checked_add(deflection_over_span(self.chart.stack, slope))?)
            }
        }
    }

    /// Effective top tube as charted, or derived from reach, stack, and seat tube angle.
    pub fn effective_top_tube(&self) -> Mm {
        self.try_effective_top_tube()
            .expect("validated frame effective top tube is finite")
    }

    fn try_seat_tube_length(&self) -> Result<Mm, BikeError> {
        match self.chart.seat_tube {
            SeatTubeDimension::Length(length) => Ok(length),
            SeatTubeDimension::CenterToCenter {
                center_to_center,
                top_offset,
            } => Ok(center_to_center.checked_add(top_offset)?),
        }
    }

    /// Seat tube length from the BB center, as charted or summed.
    pub fn seat_tube_length(&self) -> Mm {
        self.try_seat_tube_length()
            .expect("validated seat tube length is finite")
    }

    /// Post insertion the frame allows, measured from the top of the seat tube.
    pub const fn allowed_insertion(&self) -> (Mm, Mm) {
        (self.chart.min_post_insertion, self.chart.max_post_insertion)
    }
}

/// The frame's features in `PartLocal` (`BB` at `(0, 0)`, `+X` forward, `+Y` up).
pub fn features(spec: &FrameSpec) -> Features {
    let c = &spec.chart;
    let rear_axle = Point::new(-right_triangle_leg(c.chainstay, c.bb_drop), c.bb_drop);
    let head_tube_top = Pose::new(
        Point::new(spec.reach(), c.stack),
        Heading::new(
            Deg::from_const(180.0)
                .checked_sub(c.head_tube_angle)
                .expect("validated HTA"),
        ),
    );
    let head_tube_bottom = head_tube_top
        .turn(Deg::from_const(180.0))
        .advance(c.head_tube_length);
    let seat_tube_axis = Pose::at_origin().turn(
        Deg::from_const(180.0)
            .checked_sub(c.seat_tube_angle)
            .expect("validated STA"),
    );
    let collar = seat_tube_axis.advance(spec.seat_tube_length());
    let (min, max) = spec.allowed_insertion();
    Features::new(vec![
        Feature {
            name: FeatureName::RearAxle,
            pose: Pose::new(rear_axle, Heading::new(Deg::ZERO)),
            kind: FeatureKind::Axle,
        },
        Feature {
            name: FeatureName::BbShell,
            pose: Pose::at_origin(),
            kind: FeatureKind::BbShell,
        },
        Feature {
            name: FeatureName::SeatTubeAxis,
            pose: seat_tube_axis,
            kind: FeatureKind::Landmark,
        },
        Feature {
            name: FeatureName::Collar,
            pose: collar,
            kind: FeatureKind::SeatTubeBore {
                min_insertion: min,
                max_insertion: max,
            },
        },
        Feature {
            name: FeatureName::HeadTubeTop,
            pose: head_tube_top,
            kind: FeatureKind::UpperHeadset,
        },
        Feature {
            name: FeatureName::HeadTubeBottom,
            pose: head_tube_bottom,
            kind: FeatureKind::LowerHeadsetBore { bore: c.lower_bore },
        },
    ])
}

/// Side-view outline of the frame in `PartLocal` (`BB` at `(0, 0)`, `+X` forward, `+Y` up).
pub fn sketch(spec: &FrameSpec) -> PartSketch {
    let f = features(spec);
    let rear_axle = f.get(FeatureName::RearAxle).pose.origin();
    let bb_shell = f.get(FeatureName::BbShell).pose.origin();
    let seat_tube_axis = f.get(FeatureName::SeatTubeAxis).pose;
    let collar = f.get(FeatureName::Collar).pose.origin();
    let head_tube_top = f.get(FeatureName::HeadTubeTop).pose;
    let head_tube_bottom = f.get(FeatureName::HeadTubeBottom).pose;

    let junction_dist = match spec.chart.seat_tube {
        SeatTubeDimension::CenterToCenter {
            center_to_center, ..
        } => center_to_center,
        SeatTubeDimension::Length(len) => {
            Mm::try_new((len.value() - 40.0).max(len.value() * 0.75)).unwrap_or(len)
        }
    };
    let st_junction = seat_tube_axis.advance(junction_dist).origin();
    let ht_offset =
        Mm::try_new((spec.chart.head_tube_length.value() * 0.25).min(20.0)).unwrap_or(Mm::ZERO);
    let ht_upper = head_tube_top
        .turn(Deg::from_const(180.0))
        .advance(ht_offset)
        .origin();
    let ht_lower = head_tube_bottom
        .turn(Deg::from_const(180.0))
        .advance(ht_offset)
        .origin();

    PartSketch::new(vec![
        Shape::Segment {
            start: rear_axle,
            end: bb_shell,
            role: StyleRole::PrimaryOutline,
        },
        Shape::Segment {
            start: rear_axle,
            end: st_junction,
            role: StyleRole::PrimaryOutline,
        },
        Shape::Segment {
            start: bb_shell,
            end: collar,
            role: StyleRole::PrimaryOutline,
        },
        Shape::Segment {
            start: head_tube_bottom.origin(),
            end: head_tube_top.origin(),
            role: StyleRole::PrimaryOutline,
        },
        Shape::Segment {
            start: st_junction,
            end: ht_upper,
            role: StyleRole::PrimaryOutline,
        },
        Shape::Segment {
            start: bb_shell,
            end: ht_lower,
            role: StyleRole::PrimaryOutline,
        },
        Shape::Circle {
            center: bb_shell,
            radius: Mm::from_const(20.0),
            role: StyleRole::SecondaryDetail,
        },
        Shape::Marker {
            point: rear_axle,
            label: None,
            role: StyleRole::Landmark,
        },
        Shape::Marker {
            point: bb_shell,
            label: None,
            role: StyleRole::Landmark,
        },
        Shape::Marker {
            point: collar,
            label: None,
            role: StyleRole::Landmark,
        },
    ])
}

/// A frame spec wrapper carrying validated chart dimensions.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct Frame {
    spec: FrameSpec,
}

impl Frame {
    pub fn from_spec(spec: FrameSpec) -> Self {
        Self { spec }
    }

    pub const fn spec(&self) -> FrameSpec {
        self.spec
    }
    pub const fn lower_bore(&self) -> LowerBore {
        self.spec.chart.lower_bore
    }
    pub const fn allowed_insertion(&self) -> (Mm, Mm) {
        self.spec.allowed_insertion()
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::geometry::PartLocal;

    fn test_chart() -> FrameChart {
        FrameChart {
            reach: ReachDimension::Reach(Mm::from_const(426.2)),
            stack: Mm::from_const(643.2),
            head_tube_angle: Deg::from_const(67.8),
            seat_tube_angle: Deg::from_const(74.8),
            head_tube_length: Mm::from_const(140.0),
            seat_tube: SeatTubeDimension::Length(Mm::from_const(490.0)),
            bb_drop: Mm::from_const(72.0),
            chainstay: Mm::from_const(450.0),
            lower_bore: LowerBore::Pressed44,
            min_post_insertion: Mm::from_const(0.0),
            max_post_insertion: Mm::from_const(470.0),
        }
    }

    #[test]
    fn effective_top_tube_reach_is_ett_less_seat_tube_setback_at_stack() {
        let mut chart = test_chart();
        let setback = 643.2 / 74.8_f64.to_radians().tan();
        let expected_ett = Mm::try_new(426.2 + setback).unwrap();
        let reach_spec = FrameSpec::new(chart).unwrap();
        assert!((reach_spec.effective_top_tube().value() - expected_ett.value()).abs() < 1e-9);

        chart.reach = ReachDimension::EffectiveTopTube(expected_ett);
        let ett_spec = FrameSpec::new(chart).unwrap();
        let reach = ett_spec.reach();
        assert!((reach.value() - 426.2).abs() < 1e-9, "reach {reach}");
        assert_eq!(ett_spec.effective_top_tube(), expected_ett);
    }

    #[test]
    fn center_to_center_seat_tube_adds_top_offset() {
        let mut chart = test_chart();
        chart.seat_tube = SeatTubeDimension::CenterToCenter {
            center_to_center: Mm::from_const(470.0),
            top_offset: Mm::from_const(20.0),
        };
        let spec = FrameSpec::new(chart).unwrap();
        assert_eq!(spec.seat_tube_length(), Mm::from_const(490.0));
        assert_eq!(
            spec.allowed_insertion(),
            (Mm::from_const(0.0), Mm::from_const(470.0))
        );
    }

    #[test]
    fn collar_sits_seat_tube_length_up_the_seat_tube_axis() {
        let f = features(&FrameSpec::new(test_chart()).unwrap());
        let axis = f.get(FeatureName::SeatTubeAxis).pose;
        let collar = f.get(FeatureName::Collar).pose;
        let p = collar.origin();
        let (s, c) = axis.heading().deg().sin_cos();
        assert!((p.x().value() - 490.0 * c).abs() < 1e-9);
        assert!((p.y().value() - 490.0 * s).abs() < 1e-9);
        assert_eq!(collar.heading(), axis.heading());
    }

    #[test]
    fn rejects_invalid_charts() {
        let mut chart = test_chart();
        chart.chainstay = Mm::from_const(60.0);
        assert!(FrameSpec::new(chart).is_err());
        let mut chart = test_chart();
        chart.reach = ReachDimension::EffectiveTopTube(Mm::from_const(100.0));
        assert!(FrameSpec::new(chart).is_err());
        let mut chart = test_chart();
        chart.seat_tube = SeatTubeDimension::CenterToCenter {
            center_to_center: Mm::from_const(1e308),
            top_offset: Mm::from_const(1e308),
        };
        assert!(FrameSpec::new(chart).is_err());
    }

    #[test]
    fn rejects_invalid_insertion_bounds() {
        let mut chart = test_chart();
        chart.min_post_insertion = Mm::from_const(-1.0);
        assert!(matches!(
            FrameSpec::new(chart).unwrap_err(),
            BikeError::InvalidInput(msg) if msg.contains("min_post_insertion")
        ));

        for bad_max in [0.0, -5.0] {
            let mut chart = test_chart();
            chart.max_post_insertion = Mm::try_new(bad_max).unwrap();
            assert!(matches!(
                FrameSpec::new(chart).unwrap_err(),
                BikeError::InvalidInput(msg) if msg.contains("max_post_insertion")
            ));
        }

        let mut chart = test_chart();
        chart.min_post_insertion = Mm::from_const(300.0);
        chart.max_post_insertion = Mm::from_const(250.0);
        assert!(matches!(
            FrameSpec::new(chart).unwrap_err(),
            BikeError::InvalidInput(msg) if msg.contains("min_post_insertion")
        ));

        let mut chart = test_chart();
        chart.max_post_insertion = Mm::from_const(491.0);
        assert!(matches!(
            FrameSpec::new(chart).unwrap_err(),
            BikeError::InvalidInput(msg) if msg.contains("seat_tube_length")
        ));

        let mut cc_chart = test_chart();
        cc_chart.seat_tube = SeatTubeDimension::CenterToCenter {
            center_to_center: Mm::from_const(450.0),
            top_offset: Mm::from_const(30.0),
        };
        cc_chart.max_post_insertion = Mm::from_const(481.0);
        assert!(matches!(
            FrameSpec::new(cc_chart).unwrap_err(),
            BikeError::InvalidInput(msg) if msg.contains("seat_tube_length")
        ));
    }

    #[test]
    fn effective_top_tube_chart_names_the_bad_field() {
        let mut chart = test_chart();
        chart.reach = ReachDimension::EffectiveTopTube(Mm::from_const(600.0));
        chart.stack = Mm::from_const(-1.0);
        let err = FrameSpec::new(chart).unwrap_err().to_string();
        assert!(err.contains("stack"), "{err}");

        // An obtuse seat tube angle makes the setback negative; a negative
        // effective top tube must still be rejected.
        let mut chart = test_chart();
        chart.seat_tube_angle = Deg::from_const(120.0);
        chart.reach = ReachDimension::EffectiveTopTube(Mm::from_const(-10.0));
        let err = FrameSpec::new(chart).unwrap_err().to_string();
        assert!(err.contains("effective top tube"), "{err}");
    }

    #[test]
    fn obtuse_seat_tube_angle_with_reach_rejects_non_positive_effective_top_tube() {
        let mut chart = test_chart();
        chart.seat_tube_angle = Deg::from_const(120.0);
        chart.reach = ReachDimension::Reach(Mm::from_const(350.0));
        assert!(matches!(
            FrameSpec::new(chart).unwrap_err(),
            BikeError::InvalidInput(msg) if msg.contains("effective top tube")
        ));
    }

    #[test]
    fn rejects_negative_center_to_center_parts() {
        for (cc, offset) in [(-10.0, 500.0), (510.0, -10.0)] {
            let mut chart = test_chart();
            chart.seat_tube = SeatTubeDimension::CenterToCenter {
                center_to_center: Mm::try_new(cc).unwrap(),
                top_offset: Mm::try_new(offset).unwrap(),
            };
            assert!(FrameSpec::new(chart).is_err(), "cc {cc} offset {offset}");
        }
    }

    #[test]
    fn sketch_connects_frame_landmarks() {
        let spec = FrameSpec::new(test_chart()).unwrap();
        let f = features(&spec);
        let sk = sketch(&spec);
        assert!(!sk.is_empty());
        let has_endpoint = |target: Point<PartLocal>| {
            sk.shapes().iter().any(|s| match s {
                Shape::Segment { start, end, .. } => {
                    start.distance_to(target).value() < 1e-9
                        || end.distance_to(target).value() < 1e-9
                }
                _ => false,
            })
        };
        for name in [
            FeatureName::RearAxle,
            FeatureName::BbShell,
            FeatureName::Collar,
            FeatureName::HeadTubeTop,
            FeatureName::HeadTubeBottom,
        ] {
            assert!(
                has_endpoint(f.get(name).pose.origin()),
                "sketch missing tube endpoint at {name:?}"
            );
        }
    }
}
