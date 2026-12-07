//! Lower headset cup: pressed into or seated in the head tube's lower bore,
//! holding the fork's crown race below it.
//!
//! `PartLocal` origin is where the cup meets the head tube's bottom face, on
//! the steering axis, with `+Y` up the steering axis and `+X` forward, square
//! to it. The crown race seat sits the cup's stack below the origin. Both
//! features head down the steering axis, as the frame's and fork's do.

use crate::error::BikeError;
use crate::features::{Feature, FeatureKind, FeatureName, Features};
use crate::geometry::{Heading, PartLocal, Point, Pose, Transform};
use crate::mates::RigidMate;
use crate::provenance::Sourced;
use crate::standards::{LowerBore, LowerCupStandard, Steerer};
use crate::units::{Deg, Mm};

/// A lower cup's standard and stack below the head tube.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct LowerCupSpec {
    standard: LowerCupStandard,
    stack: Sourced<Mm>,
}

impl LowerCupSpec {
    pub fn new(standard: LowerCupStandard, stack: Sourced<Mm>) -> Result<Self, BikeError> {
        let mm = stack.value;
        match standard {
            LowerCupStandard::Ec34 | LowerCupStandard::Ec44 if mm <= Mm::ZERO => {
                return Err(BikeError::InvalidInput(format!(
                    "{standard:?} external lower cup must have positive stack, got {mm}"
                )));
            }
            LowerCupStandard::Zs44
            | LowerCupStandard::Zs56
            | LowerCupStandard::Is42
            | LowerCupStandard::Is52
                if mm < Mm::ZERO =>
            {
                return Err(BikeError::InvalidInput(format!(
                    "{standard:?} lower cup must have non-negative stack, got {mm}"
                )));
            }
            _ => {}
        }
        Ok(Self { standard, stack })
    }

    pub const fn standard(&self) -> LowerCupStandard {
        self.standard
    }
    pub const fn stack(&self) -> Sourced<Mm> {
        self.stack
    }
}

/// The cup's seat in the head tube and its crown race seat.
pub fn features(spec: &LowerCupSpec) -> Features {
    let down_axis = Heading::new(Deg::from_const(-90.0));
    Features::new(vec![
        Feature {
            name: FeatureName::LowerCupHeadTubeSeat,
            pose: Pose::new(Point::origin(), down_axis),
            kind: FeatureKind::LowerCupInBore {
                standard: spec.standard,
            },
        },
        Feature {
            name: FeatureName::LowerCupCrownRaceSeat,
            pose: Pose::new(Point::new(Mm::ZERO, -spec.stack.value), down_axis),
            kind: FeatureKind::CrownRaceSeat {
                standard: spec.standard,
            },
        },
    ])
}

/// A lower cup as today's assembly code uses it, built from [`features`].
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct LowerCup {
    spec: LowerCupSpec,
    fork_mate: RigidMate<PartLocal, PartLocal>,
}

impl LowerCup {
    /// `fork_mate` places the crown race seat in the head tube seat's frame,
    /// which the frame's lower headset mate places in the frame.
    pub fn from_spec(spec: LowerCupSpec) -> Self {
        let f = features(&spec);
        let head_tube_seat = Transform::<PartLocal, PartLocal>::from_origin_pose(
            f.get(FeatureName::LowerCupHeadTubeSeat).pose,
        );
        let seat = head_tube_seat
            .inverse()
            .apply_pose(f.get(FeatureName::LowerCupCrownRaceSeat).pose);
        Self {
            spec,
            fork_mate: RigidMate::from_origin_pose(seat),
        }
    }

    /// A cup whose stack is
    /// [`Provenance::Assumed`](crate::provenance::Provenance::Assumed).
    pub fn new(standard: LowerCupStandard, stack: Mm) -> Result<Self, BikeError> {
        Ok(Self::from_spec(LowerCupSpec::new(
            standard,
            Sourced::assumed(stack),
        )?))
    }

    pub const fn spec(self) -> LowerCupSpec {
        self.spec
    }
    pub const fn standard(self) -> LowerCupStandard {
        self.spec.standard
    }
    pub const fn stack(self) -> Mm {
        self.spec.stack.value
    }
    pub const fn fork_mate(self) -> RigidMate<PartLocal, PartLocal> {
        self.fork_mate
    }
}

/// Checks that a lower cup fits the frame's bore and takes the fork's steerer.
pub fn check_shis(bore: LowerBore, cup: LowerCup, steerer: Steerer) -> Result<(), BikeError> {
    check_cup_fits_bore(bore, cup.standard())?;
    check_cup_takes_steerer(cup.standard(), steerer)
}

/// Checks that a lower cup of `standard` presses into, or sits in, a head tube `bore`.
pub fn check_cup_fits_bore(bore: LowerBore, standard: LowerCupStandard) -> Result<(), BikeError> {
    let cup_bore = match standard {
        LowerCupStandard::Ec34 => LowerBore::Pressed34,
        LowerCupStandard::Ec44 | LowerCupStandard::Zs44 => LowerBore::Pressed44,
        LowerCupStandard::Zs56 => LowerBore::Pressed56,
        LowerCupStandard::Is42 => LowerBore::Integrated42,
        LowerCupStandard::Is52 => LowerBore::Integrated52,
    };
    if cup_bore != bore {
        return Err(BikeError::IncompatibleHeadset(format!(
            "{standard:?} lower cup requires {cup_bore:?} bore, got {bore:?}"
        )));
    }
    Ok(())
}

/// Checks that a lower cup of `standard` takes a fork whose steerer is `steerer`.
pub fn check_cup_takes_steerer(
    standard: LowerCupStandard,
    steerer: Steerer,
) -> Result<(), BikeError> {
    if steerer == Steerer::Tapered
        && !matches!(
            standard,
            LowerCupStandard::Ec44 | LowerCupStandard::Zs56 | LowerCupStandard::Is52
        )
    {
        return Err(BikeError::IncompatibleHeadset(format!(
            "{standard:?} lower cup does not accept a tapered steerer"
        )));
    }
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn crown_race_seat_sits_the_stack_down_the_steering_axis() {
        let spec = LowerCupSpec::new(
            LowerCupStandard::Ec44,
            Sourced::assumed(Mm::from_const(12.25)),
        )
        .unwrap();
        let f = features(&spec);
        let seat = f.get(FeatureName::LowerCupCrownRaceSeat).pose;
        assert_eq!(seat.origin(), Point::new(Mm::ZERO, Mm::from_const(-12.25)));
        assert_eq!(
            seat.heading(),
            f.get(FeatureName::LowerCupHeadTubeSeat).pose.heading()
        );
    }

    #[test]
    fn fork_mate_advances_the_stack_down_the_steering_axis() {
        let mate = LowerCup::new(LowerCupStandard::Ec44, Mm::from_const(12.25))
            .unwrap()
            .fork_mate();
        let pose = mate.transform().pose_in_dst();
        assert!((pose.origin().x().value() - 12.25).abs() < 1e-12);
        assert!(pose.origin().y().value().abs() < 1e-12);
        assert!(pose.heading().deg().value().abs() < 1e-12);
    }

    #[test]
    fn invalid_stacks_are_rejected() {
        let a = Sourced::assumed;
        assert!(LowerCupSpec::new(LowerCupStandard::Ec44, a(Mm::from_const(0.0))).is_err());
        assert!(LowerCupSpec::new(LowerCupStandard::Zs44, a(Mm::from_const(-1.0))).is_err());
        assert!(LowerCupSpec::new(LowerCupStandard::Zs44, a(Mm::from_const(0.0))).is_ok());
        assert!(Mm::try_new(f64::NAN).is_err());
    }

    #[test]
    fn shis_rejects_wrong_bore_and_straight_cup_with_tapered_steerer() {
        let ec44 = LowerCup::new(LowerCupStandard::Ec44, Mm::from_const(12.0)).unwrap();
        let zs44 = LowerCup::new(LowerCupStandard::Zs44, Mm::from_const(4.0)).unwrap();
        assert!(check_shis(LowerBore::Pressed44, ec44, Steerer::Tapered).is_ok());
        assert!(check_shis(LowerBore::Pressed56, ec44, Steerer::Tapered).is_err());
        assert!(check_shis(LowerBore::Pressed44, zs44, Steerer::Tapered).is_err());
        assert!(check_shis(LowerBore::Pressed44, zs44, Steerer::Straight118).is_ok());
    }
}
