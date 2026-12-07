//! Frame: a geometry chart as published, and the features it places.
//!
//! `PartLocal` origin is the BB center, with `+X` forward and `+Y` up. Each
//! feature's heading points along the tube or axis it sits on.

use crate::error::BikeError;
use crate::features::{Feature, FeatureKind, FeatureName, Features};
use crate::geometry::{Heading, PartLocal, Point, Pose, deflection_over_span, right_triangle_leg};
use crate::mates::RigidMate;
use crate::provenance::Sourced;
pub use crate::standards::{LowerBore, LowerCupStandard, Steerer};
use crate::units::{Deg, Mm};

#[derive(Copy, Clone, Debug, PartialEq)]
pub struct LowerCup {
    pub standard: LowerCupStandard,
    pub stack: Mm,
}

impl LowerCup {
    pub fn new(standard: LowerCupStandard, stack: Mm) -> Result<Self, BikeError> {
        if !stack.is_finite() {
            return Err(BikeError::InvalidInput(format!(
                "lower cup stack must be finite, got {stack}"
            )));
        }
        match standard {
            LowerCupStandard::Ec34 | LowerCupStandard::Ec44 if stack.0 <= 0.0 => {
                return Err(BikeError::InvalidInput(format!(
                    "{standard:?} external lower cup must have positive stack, got {stack}"
                )));
            }
            LowerCupStandard::Zs44
            | LowerCupStandard::Zs56
            | LowerCupStandard::Is42
            | LowerCupStandard::Is52
                if stack.0 < 0.0 =>
            {
                return Err(BikeError::InvalidInput(format!(
                    "{standard:?} lower cup must have non-negative stack, got {stack}"
                )));
            }
            _ => {}
        }
        Ok(Self { standard, stack })
    }

    pub fn fork_mate(self) -> RigidMate<PartLocal, PartLocal> {
        RigidMate::advance_along_x(self.stack)
    }
}

pub fn check_shis(bore: LowerBore, cup: LowerCup, steerer: Steerer) -> Result<(), BikeError> {
    LowerCup::new(cup.standard, cup.stack)?;
    let cup_bore = match cup.standard {
        LowerCupStandard::Ec34 => LowerBore::Pressed34,
        LowerCupStandard::Ec44 | LowerCupStandard::Zs44 => LowerBore::Pressed44,
        LowerCupStandard::Zs56 => LowerBore::Pressed56,
        LowerCupStandard::Is42 => LowerBore::Integrated42,
        LowerCupStandard::Is52 => LowerBore::Integrated52,
    };
    if cup_bore != bore {
        return Err(BikeError::IncompatibleHeadset(format!(
            "{:?} lower cup requires {:?} bore, got {:?}",
            cup.standard, cup_bore, bore
        )));
    }
    if steerer == Steerer::Tapered
        && !matches!(
            cup.standard,
            LowerCupStandard::Ec44 | LowerCupStandard::Zs56 | LowerCupStandard::Is52
        )
    {
        return Err(BikeError::IncompatibleHeadset(format!(
            "{:?} lower cup does not accept a tapered steerer",
            cup.standard
        )));
    }
    Ok(())
}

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
    pub default_lower_cup: LowerCup,
    pub max_post_insertion: Option<Sourced<Mm>>,
    pub min_frame_insertion: Sourced<Mm>,
}

/// Normalized frame dimensions (reach and full seat tube length), every value
/// [`Provenance::Assumed`](crate::provenance::Provenance::Assumed). Shorthand
/// for tests and hand-built frames; catalog frames use [`FrameChart`].
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct FrameDimensions {
    pub reach: Mm,
    pub stack: Mm,
    pub head_tube_angle: Deg,
    pub seat_tube_angle: Deg,
    pub head_tube_length: Mm,
    pub seat_tube_length: Mm,
    pub bb_drop: Mm,
    pub chainstay: Mm,
    pub lower_bore: LowerBore,
    pub default_lower_cup: LowerCup,
    pub max_post_insertion: Option<Mm>,
    pub min_frame_insertion: Mm,
}

impl FrameDimensions {
    pub fn chart(self) -> FrameChart {
        FrameChart {
            reach: ReachDimension::Reach(Sourced::assumed(self.reach)),
            stack: Sourced::assumed(self.stack),
            head_tube_angle: Sourced::assumed(self.head_tube_angle),
            seat_tube_angle: Sourced::assumed(self.seat_tube_angle),
            head_tube_length: Sourced::assumed(self.head_tube_length),
            seat_tube: SeatTubeDimension::Length(Sourced::assumed(self.seat_tube_length)),
            bb_drop: Sourced::assumed(self.bb_drop),
            chainstay: Sourced::assumed(self.chainstay),
            lower_bore: self.lower_bore,
            default_lower_cup: self.default_lower_cup,
            max_post_insertion: self.max_post_insertion.map(Sourced::assumed),
            min_frame_insertion: Sourced::assumed(self.min_frame_insertion),
        }
    }
}

/// Without a published insertion limit, a post may go in to the seat tube's
/// length minus this cushion.
const FRAME_INSERTION_CUSHION: Mm = Mm(20.0);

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
        if !stack.is_finite() || stack.0 <= 0.0 {
            return Err(BikeError::InvalidInput(format!(
                "frame stack must be positive, got {stack}"
            )));
        }
        if !hta.is_finite() || hta.0 <= 0.0 || hta.0 >= 180.0 {
            return Err(BikeError::InvalidInput(format!(
                "head tube angle must be in (0°, 180°), got {hta}"
            )));
        }
        if !sta.is_finite() || sta.0 <= 0.0 || sta.0 >= 180.0 {
            return Err(BikeError::InvalidInput(format!(
                "seat tube angle must be in (0°, 180°), got {sta}"
            )));
        }
        // Reach and seat tube length derive from stack and seat tube angle, so
        // they are checked after them.
        let positive = |what: &str, v: Mm| {
            if v.is_finite() && v.0 > 0.0 {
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
                positive("frame reach from effective top tube", spec.reach())?;
            }
        }
        match chart.seat_tube {
            SeatTubeDimension::Length(length) => positive("seat tube length", length.value)?,
            SeatTubeDimension::CenterToCenter {
                center_to_center,
                top_offset,
            } => {
                positive("seat tube center to center", center_to_center.value)?;
                if !top_offset.value.is_finite() || top_offset.value.0 < 0.0 {
                    return Err(BikeError::InvalidInput(format!(
                        "seat tube top offset must be non-negative, got {}",
                        top_offset.value
                    )));
                }
            }
        }
        if !htl.is_finite() || htl.0 <= 0.0 {
            return Err(BikeError::InvalidInput(format!(
                "head tube length must be positive, got {htl}"
            )));
        }
        if !bb_drop.is_finite() || !chainstay.is_finite() || chainstay.0 <= bb_drop.0.abs() {
            return Err(BikeError::InvalidInput(format!(
                "chainstay ({chainstay}) must exceed |bb_drop| ({bb_drop})"
            )));
        }
        if !min_insertion.is_finite() || min_insertion.0 < 0.0 {
            return Err(BikeError::InvalidInput(format!(
                "min_frame_insertion must be non-negative, got {min_insertion}"
            )));
        }
        if let Some(cap) = chart.max_post_insertion
            && (!cap.value.is_finite() || cap.value.0 <= 0.0)
        {
            return Err(BikeError::InvalidInput(format!(
                "max_post_insertion must be positive, got {}",
                cap.value
            )));
        }
        let (min, max) = spec.allowed_insertion();
        if max.0 < min.0 {
            return Err(BikeError::InvalidInput(format!(
                "frame allows no insertion: min {min} > max {max}"
            )));
        }
        // Validate default cup fits frame bore (basis/tapered check).
        check_shis(
            chart.lower_bore,
            chart.default_lower_cup,
            Steerer::Straight118,
        )?;
        Ok(spec)
    }

    pub const fn chart(&self) -> FrameChart {
        self.chart
    }

    /// Reach as charted, or derived from the effective top tube.
    pub fn reach(&self) -> Mm {
        match self.chart.reach {
            ReachDimension::Reach(reach) => reach.value,
            ReachDimension::EffectiveTopTube(ett) => {
                ett.value
                    - deflection_over_span(
                        self.chart.stack.value,
                        Deg(90.0 - self.chart.seat_tube_angle.value.0),
                    )
            }
        }
    }

    /// Seat tube length from the BB center, as charted or summed.
    pub fn seat_tube_length(&self) -> Mm {
        match self.chart.seat_tube {
            SeatTubeDimension::Length(length) => length.value,
            SeatTubeDimension::CenterToCenter {
                center_to_center,
                top_offset,
            } => Mm(center_to_center.value.0 + top_offset.value.0),
        }
    }

    /// Post insertion the frame allows, measured from the top of the seat tube.
    pub fn allowed_insertion(&self) -> (Mm, Mm) {
        let cap = match self.chart.max_post_insertion {
            Some(cap) => cap.value,
            None => self.seat_tube_length() - FRAME_INSERTION_CUSHION,
        };
        (self.chart.min_frame_insertion.value, cap)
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
        Heading::new(Deg(180.0) - c.head_tube_angle.value),
    );
    let head_tube_bottom = head_tube_top
        .turn(Deg(180.0))
        .advance(c.head_tube_length.value);
    let seat_tube_axis = Pose::at_origin().turn(Deg(180.0) - c.seat_tube_angle.value);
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

    /// A frame from normalized dimensions, every value assumed.
    pub fn new(dims: FrameDimensions) -> Result<Self, BikeError> {
        Ok(Self::from_spec(FrameSpec::new(dims.chart())?))
    }

    pub const fn spec(&self) -> FrameSpec {
        self.spec
    }
    pub const fn lower_bore(&self) -> LowerBore {
        self.spec.chart.lower_bore
    }
    pub const fn default_lower_cup(&self) -> LowerCup {
        self.spec.chart.default_lower_cup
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

    fn dims() -> FrameDimensions {
        FrameDimensions {
            reach: Mm(426.2),
            stack: Mm(643.2),
            head_tube_angle: Deg(67.8),
            seat_tube_angle: Deg(74.8),
            head_tube_length: Mm(140.0),
            seat_tube_length: Mm(490.0),
            bb_drop: Mm(72.0),
            chainstay: Mm(450.0),
            lower_bore: LowerBore::Pressed44,
            default_lower_cup: LowerCup::new(LowerCupStandard::Ec44, Mm(12.0)).unwrap(),
            max_post_insertion: None,
            min_frame_insertion: Mm(0.0),
        }
    }

    #[test]
    fn effective_top_tube_reach_is_ett_less_seat_tube_setback_at_stack() {
        let mut chart = dims().chart();
        let setback = 643.2 / 74.8_f64.to_radians().tan();
        chart.reach = ReachDimension::EffectiveTopTube(Sourced::assumed(Mm(426.2 + setback)));
        let reach = FrameSpec::new(chart).unwrap().reach();
        assert!((reach.0 - 426.2).abs() < 1e-9, "reach {reach}");
    }

    #[test]
    fn center_to_center_seat_tube_adds_top_offset() {
        let mut chart = dims().chart();
        chart.seat_tube = SeatTubeDimension::CenterToCenter {
            center_to_center: Sourced::assumed(Mm(470.0)),
            top_offset: Sourced::assumed(Mm(20.0)),
        };
        let spec = FrameSpec::new(chart).unwrap();
        assert_eq!(spec.seat_tube_length(), Mm(490.0));
        assert_eq!(
            spec.allowed_insertion(),
            (Mm(0.0), Mm(490.0) - FRAME_INSERTION_CUSHION)
        );
    }

    #[test]
    fn collar_sits_seat_tube_length_up_the_seat_tube_axis() {
        let f = features(&FrameSpec::new(dims().chart()).unwrap());
        let axis = f.get(FeatureName::SeatTubeAxis).pose;
        let collar = f.get(FeatureName::Collar).pose;
        let p = collar.origin();
        let (s, c) = axis.heading().deg().sin_cos();
        assert!((p.x().0 - 490.0 * c).abs() < 1e-9);
        assert!((p.y().0 - 490.0 * s).abs() < 1e-9);
        assert_eq!(collar.heading(), axis.heading());
    }

    #[test]
    fn rejects_invalid_charts() {
        let mut chart = dims().chart();
        chart.chainstay = Sourced::assumed(Mm(60.0));
        assert!(FrameSpec::new(chart).is_err());
        let mut chart = dims().chart();
        chart.min_frame_insertion = Sourced::assumed(Mm(500.0));
        assert!(FrameSpec::new(chart).is_err());
        let mut chart = dims().chart();
        chart.reach = ReachDimension::EffectiveTopTube(Sourced::assumed(Mm(100.0)));
        assert!(FrameSpec::new(chart).is_err());
    }

    #[test]
    fn effective_top_tube_chart_names_the_bad_field() {
        let mut chart = dims().chart();
        chart.reach = ReachDimension::EffectiveTopTube(Sourced::assumed(Mm(600.0)));
        chart.stack = Sourced::assumed(Mm(f64::NAN));
        let err = FrameSpec::new(chart).unwrap_err().to_string();
        assert!(err.contains("stack"), "{err}");

        // An obtuse seat tube angle makes the setback negative; a negative
        // effective top tube must still be rejected.
        let mut chart = dims().chart();
        chart.seat_tube_angle = Sourced::assumed(Deg(120.0));
        chart.reach = ReachDimension::EffectiveTopTube(Sourced::assumed(Mm(-10.0)));
        let err = FrameSpec::new(chart).unwrap_err().to_string();
        assert!(err.contains("effective top tube"), "{err}");
    }

    #[test]
    fn rejects_negative_center_to_center_parts() {
        for (cc, offset) in [(-10.0, 500.0), (510.0, -10.0)] {
            let mut chart = dims().chart();
            chart.seat_tube = SeatTubeDimension::CenterToCenter {
                center_to_center: Sourced::assumed(Mm(cc)),
                top_offset: Sourced::assumed(Mm(offset)),
            };
            assert!(FrameSpec::new(chart).is_err(), "cc {cc} offset {offset}");
        }
    }
}
