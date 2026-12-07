//! Frame: a geometry chart as published, and the features it places.
//!
//! `PartLocal` origin is the BB center, with `+X` forward and `+Y` up. Each
//! feature's heading points along the tube or axis it sits on.

use crate::error::BikeError;
use crate::features::{Feature, FeatureKind, FeatureName, Features};
use crate::geometry::{Heading, PartLocal, Point, Pose, deflection_over_span, right_triangle_leg};
use crate::mates::RigidMate;
use crate::parts::lower_cup::{LowerCup, LowerCupSpec, check_shis};
use crate::provenance::Sourced;
pub use crate::standards::{LowerBore, LowerCupStandard, Steerer};
use crate::units::{Deg, Mm};

/// How a chart gives the head tube's horizontal position.
#[derive(Copy, Clone, Debug, PartialEq)]
pub enum ReachDimension {
    Reach(Sourced<Mm>),
    /// Horizontal top tube from the head tube top back to the seat tube axis;
    /// reach follows from it with stack and seat tube angle.
    EffectiveTopTube(Sourced<Mm>),
}

/// How a chart gives the seat tube's length from the BB center.
#[derive(Copy, Clone, Debug, PartialEq)]
pub enum SeatTubeDimension {
    /// Center of the BB to the top of the seat tube.
    Length(Sourced<Mm>),
    /// Center of the BB to the top tube junction, plus the tube above it.
    CenterToCenter {
        center_to_center: Sourced<Mm>,
        top_offset: Sourced<Mm>,
    },
}

/// A frame's geometry chart as published, with the frame's headset and
/// insertion data.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct FrameChart {
    pub reach: ReachDimension,
    pub stack: Sourced<Mm>,
    pub head_tube_angle: Sourced<Deg>,
    pub seat_tube_angle: Sourced<Deg>,
    pub head_tube_length: Sourced<Mm>,
    pub seat_tube: SeatTubeDimension,
    pub bb_drop: Sourced<Mm>,
    pub chainstay: Sourced<Mm>,
    pub lower_bore: LowerBore,
    pub default_lower_cup: LowerCupSpec,
    pub max_post_insertion: Option<Sourced<Mm>>,
    pub min_frame_insertion: Sourced<Mm>,
}

/// Without a published insertion limit, a post may go in to the seat tube's
/// length minus this cushion.
const FRAME_INSERTION_CUSHION: Mm = Mm::from_const(20.0);

/// A validated frame chart.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct FrameSpec {
    chart: FrameChart,
}

impl FrameSpec {
    pub fn new(chart: FrameChart) -> Result<Self, BikeError> {
        let spec = Self { chart };
        let stack = chart.stack.value;
        let hta = chart.head_tube_angle.value;
        let sta = chart.seat_tube_angle.value;
        let htl = chart.head_tube_length.value;
        let bb_drop = chart.bb_drop.value;
        let chainstay = chart.chainstay.value;
        let min_insertion = chart.min_frame_insertion.value;
        if stack <= Mm::ZERO {
            return Err(BikeError::InvalidInput(format!(
                "frame stack must be positive, got {stack}"
            )));
        }
        if hta <= Deg::ZERO || hta >= Deg::from_const(180.0) {
            return Err(BikeError::InvalidInput(format!(
                "head tube angle must be in (0°, 180°), got {hta}"
            )));
        }
        if sta <= Deg::ZERO || sta >= Deg::from_const(180.0) {
            return Err(BikeError::InvalidInput(format!(
                "seat tube angle must be in (0°, 180°), got {sta}"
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
            ReachDimension::Reach(reach) => positive("frame reach", reach.value)?,
            ReachDimension::EffectiveTopTube(ett) => {
                positive("effective top tube", ett.value)?;
                positive("frame reach from effective top tube", spec.try_reach()?)?;
            }
        }
        match chart.seat_tube {
            SeatTubeDimension::Length(length) => positive("seat tube length", length.value)?,
            SeatTubeDimension::CenterToCenter {
                center_to_center,
                top_offset,
            } => {
                positive("seat tube center to center", center_to_center.value)?;
                if top_offset.value < Mm::ZERO {
                    return Err(BikeError::InvalidInput(format!(
                        "seat tube top offset must be non-negative, got {}",
                        top_offset.value
                    )));
                }
                center_to_center.value.checked_add(top_offset.value)?;
            }
        }
        if htl <= Mm::ZERO {
            return Err(BikeError::InvalidInput(format!(
                "head tube length must be positive, got {htl}"
            )));
        }
        if chainstay <= bb_drop.abs() {
            return Err(BikeError::InvalidInput(format!(
                "chainstay ({chainstay}) must exceed |bb_drop| ({bb_drop})"
            )));
        }
        if min_insertion < Mm::ZERO {
            return Err(BikeError::InvalidInput(format!(
                "min_frame_insertion must be non-negative, got {min_insertion}"
            )));
        }
        if let Some(cap) = chart.max_post_insertion
            && cap.value <= Mm::ZERO
        {
            return Err(BikeError::InvalidInput(format!(
                "max_post_insertion must be positive, got {}",
                cap.value
            )));
        }
        let (min, max) = spec.try_allowed_insertion()?;
        if max < min {
            return Err(BikeError::InvalidInput(format!(
                "frame allows no insertion: min {min} > max {max}"
            )));
        }
        // Validate default cup fits frame bore (basis/tapered check).
        check_shis(
            chart.lower_bore,
            LowerCup::from_spec(chart.default_lower_cup),
            Steerer::Straight118,
        )?;
        Ok(spec)
    }

    pub const fn chart(&self) -> FrameChart {
        self.chart
    }

    fn try_reach(&self) -> Result<Mm, BikeError> {
        match self.chart.reach {
            ReachDimension::Reach(reach) => Ok(reach.value),
            ReachDimension::EffectiveTopTube(ett) => {
                let slope = Deg::from_const(90.0).checked_sub(self.chart.seat_tube_angle.value)?;
                ett.value
                    .checked_sub(deflection_over_span(self.chart.stack.value, slope))
            }
        }
    }

    /// Reach as charted, or derived from the effective top tube.
    pub fn reach(&self) -> Mm {
        self.try_reach().expect("validated frame reach is finite")
    }

    fn try_seat_tube_length(&self) -> Result<Mm, BikeError> {
        match self.chart.seat_tube {
            SeatTubeDimension::Length(length) => Ok(length.value),
            SeatTubeDimension::CenterToCenter {
                center_to_center,
                top_offset,
            } => center_to_center.value.checked_add(top_offset.value),
        }
    }

    /// Seat tube length from the BB center, as charted or summed.
    pub fn seat_tube_length(&self) -> Mm {
        self.try_seat_tube_length()
            .expect("validated seat tube length is finite")
    }

    fn try_allowed_insertion(&self) -> Result<(Mm, Mm), BikeError> {
        let cap = match self.chart.max_post_insertion {
            Some(cap) => cap.value,
            None => self
                .try_seat_tube_length()?
                .checked_sub(FRAME_INSERTION_CUSHION)?,
        };
        Ok((self.chart.min_frame_insertion.value, cap))
    }

    /// Post insertion the frame allows, measured from the top of the seat tube.
    pub fn allowed_insertion(&self) -> (Mm, Mm) {
        self.try_allowed_insertion()
            .expect("validated allowed insertion is finite")
    }
}

/// The frame's features in `PartLocal` (`BB` at `(0, 0)`, `+X` forward, `+Y` up).
pub fn features(spec: &FrameSpec) -> Features {
    let c = &spec.chart;
    let rear_axle = Point::new(
        -right_triangle_leg(c.chainstay.value, c.bb_drop.value),
        c.bb_drop.value,
    );
    let head_tube_top = Pose::new(
        Point::new(spec.reach(), c.stack.value),
        Heading::new(
            Deg::from_const(180.0)
                .checked_sub(c.head_tube_angle.value)
                .expect("validated HTA"),
        ),
    );
    let head_tube_bottom = head_tube_top
        .turn(Deg::from_const(180.0))
        .advance(c.head_tube_length.value);
    let seat_tube_axis = Pose::at_origin().turn(
        Deg::from_const(180.0)
            .checked_sub(c.seat_tube_angle.value)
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

/// A frame as today's assembly code uses it, built from [`features`].
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct Frame {
    spec: FrameSpec,
    allowed_insertion: (Mm, Mm),
    rear_axle: Point<PartLocal>,
    seat_axis: Pose<PartLocal>,
    steerer_mate: RigidMate<PartLocal, PartLocal>,
    lower_headset_mate: RigidMate<PartLocal, PartLocal>,
    collar_mate: RigidMate<PartLocal, PartLocal>,
}

impl Frame {
    pub fn from_spec(spec: FrameSpec) -> Self {
        let f = features(&spec);
        Self {
            spec,
            allowed_insertion: spec.allowed_insertion(),
            rear_axle: f.get(FeatureName::RearAxle).pose.origin(),
            seat_axis: f.get(FeatureName::SeatTubeAxis).pose,
            steerer_mate: RigidMate::from_origin_pose(f.get(FeatureName::HeadTubeTop).pose),
            lower_headset_mate: RigidMate::from_origin_pose(
                f.get(FeatureName::HeadTubeBottom).pose,
            ),
            collar_mate: RigidMate::from_origin_pose(f.get(FeatureName::Collar).pose),
        }
    }

    pub const fn spec(&self) -> FrameSpec {
        self.spec
    }
    pub const fn lower_bore(&self) -> LowerBore {
        self.spec.chart.lower_bore
    }
    pub fn default_lower_cup(&self) -> LowerCup {
        LowerCup::from_spec(self.spec.chart.default_lower_cup)
    }
    pub const fn allowed_insertion(&self) -> (Mm, Mm) {
        self.allowed_insertion
    }
    pub const fn rear_axle(&self) -> Point<PartLocal> {
        self.rear_axle
    }
    pub const fn seat_axis(&self) -> Pose<PartLocal> {
        self.seat_axis
    }
    pub fn seat_tube_top(&self) -> Point<PartLocal> {
        self.collar_mate.transform().pose_in_dst().origin()
    }
    pub fn head_tube_top(&self) -> Pose<PartLocal> {
        self.steerer_mate.transform().pose_in_dst()
    }
    pub fn head_tube_bottom(&self) -> Pose<PartLocal> {
        self.lower_headset_mate.transform().pose_in_dst()
    }
    pub const fn steerer_mate(&self) -> RigidMate<PartLocal, PartLocal> {
        self.steerer_mate
    }
    pub const fn lower_headset_mate(&self) -> RigidMate<PartLocal, PartLocal> {
        self.lower_headset_mate
    }
    pub const fn collar_mate(&self) -> RigidMate<PartLocal, PartLocal> {
        self.collar_mate
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn test_chart() -> FrameChart {
        let a = Sourced::assumed;
        FrameChart {
            reach: ReachDimension::Reach(a(Mm::from_const(426.2))),
            stack: a(Mm::from_const(643.2)),
            head_tube_angle: Sourced::assumed(Deg::from_const(67.8)),
            seat_tube_angle: Sourced::assumed(Deg::from_const(74.8)),
            head_tube_length: a(Mm::from_const(140.0)),
            seat_tube: SeatTubeDimension::Length(a(Mm::from_const(490.0))),
            bb_drop: a(Mm::from_const(72.0)),
            chainstay: a(Mm::from_const(450.0)),
            lower_bore: LowerBore::Pressed44,
            default_lower_cup: LowerCupSpec::new(LowerCupStandard::Ec44, a(Mm::from_const(12.0)))
                .unwrap(),
            max_post_insertion: None,
            min_frame_insertion: a(Mm::from_const(0.0)),
        }
    }

    #[test]
    fn effective_top_tube_reach_is_ett_less_seat_tube_setback_at_stack() {
        let mut chart = test_chart();
        let setback = 643.2 / 74.8_f64.to_radians().tan();
        chart.reach = ReachDimension::EffectiveTopTube(Sourced::assumed(
            Mm::try_new(426.2 + setback).unwrap(),
        ));
        let reach = FrameSpec::new(chart).unwrap().reach();
        assert!((reach.value() - 426.2).abs() < 1e-9, "reach {reach}");
    }

    #[test]
    fn center_to_center_seat_tube_adds_top_offset() {
        let mut chart = test_chart();
        chart.seat_tube = SeatTubeDimension::CenterToCenter {
            center_to_center: Sourced::assumed(Mm::from_const(470.0)),
            top_offset: Sourced::assumed(Mm::from_const(20.0)),
        };
        let spec = FrameSpec::new(chart).unwrap();
        assert_eq!(spec.seat_tube_length(), Mm::from_const(490.0));
        assert_eq!(
            spec.allowed_insertion(),
            (
                Mm::from_const(0.0),
                Mm::from_const(490.0)
                    .checked_sub(FRAME_INSERTION_CUSHION)
                    .unwrap()
            )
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
        chart.chainstay = Sourced::assumed(Mm::from_const(60.0));
        assert!(FrameSpec::new(chart).is_err());
        let mut chart = test_chart();
        chart.min_frame_insertion = Sourced::assumed(Mm::from_const(500.0));
        assert!(FrameSpec::new(chart).is_err());
        let mut chart = test_chart();
        chart.reach = ReachDimension::EffectiveTopTube(Sourced::assumed(Mm::from_const(100.0)));
        assert!(FrameSpec::new(chart).is_err());
        let mut chart = test_chart();
        chart.seat_tube = SeatTubeDimension::CenterToCenter {
            center_to_center: Sourced::assumed(Mm::from_const(1e308)),
            top_offset: Sourced::assumed(Mm::from_const(1e308)),
        };
        assert!(FrameSpec::new(chart).is_err());
    }

    #[test]
    fn effective_top_tube_chart_names_the_bad_field() {
        let mut chart = test_chart();
        chart.reach = ReachDimension::EffectiveTopTube(Sourced::assumed(Mm::from_const(600.0)));
        chart.stack = Sourced::assumed(Mm::from_const(-1.0));
        let err = FrameSpec::new(chart).unwrap_err().to_string();
        assert!(err.contains("stack"), "{err}");

        // An obtuse seat tube angle makes the setback negative; a negative
        // effective top tube must still be rejected.
        let mut chart = test_chart();
        chart.seat_tube_angle = Sourced::assumed(Deg::from_const(120.0));
        chart.reach = ReachDimension::EffectiveTopTube(Sourced::assumed(Mm::from_const(-10.0)));
        let err = FrameSpec::new(chart).unwrap_err().to_string();
        assert!(err.contains("effective top tube"), "{err}");
    }

    #[test]
    fn rejects_negative_center_to_center_parts() {
        for (cc, offset) in [(-10.0, 500.0), (510.0, -10.0)] {
            let mut chart = test_chart();
            chart.seat_tube = SeatTubeDimension::CenterToCenter {
                center_to_center: Sourced::assumed(Mm::try_new(cc).unwrap()),
                top_offset: Sourced::assumed(Mm::try_new(offset).unwrap()),
            };
            assert!(FrameSpec::new(chart).is_err(), "cc {cc} offset {offset}");
        }
    }
}
