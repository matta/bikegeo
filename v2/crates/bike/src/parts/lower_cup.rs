//! Lower headset cup: pressed into or seated in the head tube's lower bore,
//! holding the fork's crown race below it.
//!
//! `PartLocal` origin is where the cup meets the head tube's bottom face, on
//! the steering axis, with `+Y` up the steering axis and `+X` forward, square
//! to it. The crown race seat sits the cup's stack below the origin. Both
//! features head down the steering axis, as the frame's and fork's do.

#![expect(
    missing_docs,
    clippy::missing_errors_doc,
    reason = "not yet documented"
)]

use crate::error::{BikeError, IncompatibleParts};
use crate::features::{Feature, FeatureKind, FeatureName, Features};
use crate::geometry::{Heading, Point, Pose};
use crate::sketch::{PartSketch, Shape, StyleRole};
use crate::standards::{LowerBore, LowerCupStandard, Steerer};
use crate::units::{Deg, Mm};

/// A lower cup's standard and stack below the head tube.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct LowerCupSpec {
    standard: LowerCupStandard,
    stack: Mm,
}

impl LowerCupSpec {
    pub fn new(standard: LowerCupStandard, stack: Mm) -> Result<Self, BikeError> {
        match standard {
            LowerCupStandard::Ec34 | LowerCupStandard::Ec44 if stack <= Mm::ZERO => {
                return Err(BikeError::InvalidInput(format!(
                    "{standard:?} external lower cup must have positive stack, got {stack}"
                )));
            }
            LowerCupStandard::Zs44
            | LowerCupStandard::Zs56
            | LowerCupStandard::Is42
            | LowerCupStandard::Is52
                if stack < Mm::ZERO =>
            {
                return Err(BikeError::InvalidInput(format!(
                    "{standard:?} lower cup must have non-negative stack, got {stack}"
                )));
            }
            _ => {}
        }
        Ok(Self { standard, stack })
    }

    pub const fn standard(&self) -> LowerCupStandard {
        self.standard
    }
    pub const fn stack(&self) -> Mm {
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
            pose: Pose::new(Point::new(Mm::ZERO, -spec.stack), down_axis),
            kind: FeatureKind::CrownRaceSeat {
                standard: spec.standard,
            },
        },
    ])
}

/// Side-view outline of the lower headset cup in `PartLocal` (`+Y` up steering axis).
pub fn sketch(spec: &LowerCupSpec) -> PartSketch {
    let half_width = Mm::from_const(22.0);
    let cup_height = if spec.stack > Mm::ZERO {
        spec.stack
    } else {
        Mm::from_const(3.0)
    };
    PartSketch::new(vec![
        Shape::Polygon {
            points: vec![
                Point::new(-half_width, Mm::ZERO),
                Point::new(half_width, Mm::ZERO),
                Point::new(half_width, -cup_height),
                Point::new(-half_width, -cup_height),
            ],
            role: StyleRole::PrimaryOutline,
        },
        Shape::Segment {
            start: Point::origin(),
            end: Point::new(Mm::ZERO, -spec.stack),
            role: StyleRole::Reference,
        },
    ])
}

/// A lower cup spec wrapper carrying validated standard and stack.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct LowerCup {
    spec: LowerCupSpec,
}

impl LowerCup {
    pub const fn from_spec(spec: LowerCupSpec) -> Self {
        Self { spec }
    }

    pub fn new(standard: LowerCupStandard, stack: Mm) -> Result<Self, BikeError> {
        Ok(Self::from_spec(LowerCupSpec::new(standard, stack)?))
    }

    pub const fn spec(self) -> LowerCupSpec {
        self.spec
    }
    pub const fn standard(self) -> LowerCupStandard {
        self.spec.standard
    }
    pub const fn stack(self) -> Mm {
        self.spec.stack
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
        return Err(BikeError::IncompatibleParts(
            IncompatibleParts::LowerCupInBore {
                bore,
                cup: standard,
                required_bore: cup_bore,
            },
        ));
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
        return Err(BikeError::IncompatibleParts(
            IncompatibleParts::SteererInLowerCup {
                cup: standard,
                steerer,
            },
        ));
    }
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn crown_race_seat_sits_the_stack_down_the_steering_axis() {
        let spec = LowerCupSpec::new(LowerCupStandard::Ec44, Mm::from_const(12.25)).unwrap();
        let f = features(&spec);
        let seat = f.get(FeatureName::LowerCupCrownRaceSeat).pose;
        assert_eq!(seat.origin(), Point::new(Mm::ZERO, Mm::from_const(-12.25)));
        assert_eq!(
            seat.heading(),
            f.get(FeatureName::LowerCupHeadTubeSeat).pose.heading()
        );
    }

    #[test]
    fn invalid_stacks_are_rejected() {
        assert!(LowerCupSpec::new(LowerCupStandard::Ec44, Mm::from_const(0.0)).is_err());
        assert!(LowerCupSpec::new(LowerCupStandard::Zs44, Mm::from_const(-1.0)).is_err());
        assert!(LowerCupSpec::new(LowerCupStandard::Zs44, Mm::from_const(0.0)).is_ok());
        assert!(Mm::try_new(f64::NAN).is_err());
    }

    #[test]
    fn shis_rejects_wrong_bore_and_straight_cup_with_tapered_steerer() {
        let ec44 = LowerCup::new(LowerCupStandard::Ec44, Mm::from_const(12.0)).unwrap();
        let zs44 = LowerCup::new(LowerCupStandard::Zs44, Mm::from_const(4.0)).unwrap();
        assert!(check_shis(LowerBore::Pressed44, ec44, Steerer::Tapered).is_ok());
        assert_eq!(
            check_shis(LowerBore::Pressed56, ec44, Steerer::Tapered).unwrap_err(),
            BikeError::IncompatibleParts(IncompatibleParts::LowerCupInBore {
                bore: LowerBore::Pressed56,
                cup: LowerCupStandard::Ec44,
                required_bore: LowerBore::Pressed44,
            })
        );
        assert_eq!(
            check_shis(LowerBore::Pressed44, zs44, Steerer::Tapered).unwrap_err(),
            BikeError::IncompatibleParts(IncompatibleParts::SteererInLowerCup {
                cup: LowerCupStandard::Zs44,
                steerer: Steerer::Tapered,
            })
        );
        assert!(check_shis(LowerBore::Pressed44, zs44, Steerer::Straight118).is_ok());
    }

    #[test]
    fn sketch_spans_cup_stack() {
        let spec = LowerCupSpec::new(LowerCupStandard::Ec44, Mm::from_const(12.25)).unwrap();
        let sk = sketch(&spec);
        assert!(sk.shapes().iter().any(|s| matches!(
            s,
            Shape::Segment { start, end, .. }
                if *start == Point::origin() && *end == Point::new(Mm::ZERO, Mm::from_const(-12.25))
        )));
    }
}
