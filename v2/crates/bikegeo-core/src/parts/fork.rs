//! Fork: a steerer and crown race above a front axle, rigid or suspended.
//!
//! `PartLocal` origin is the crown race on the steering axis, with `+X` down
//! the steering axis toward the axle and `+Y` forward. The front axle sits the
//! static axle-to-crown down the axis and the rake forward of it.

use crate::error::BikeError;
use crate::features::{Feature, FeatureKind, FeatureName, Features};
use crate::geometry::{Heading, PartLocal, Point, Pose};
use crate::mates::LoadDeflection;
use crate::provenance::Sourced;
use crate::standards::Steerer;
use crate::units::{Deg, Mm, SagPct};

/// A suspension fork's travel and the seated sag to load it with.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct ForkSag {
    pub travel: Sourced<Mm>,
    pub sag: Sourced<SagPct>,
}

/// A fork as published or measured. `sag` is `None` for a rigid fork.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct ForkSpec {
    static_a2c: Sourced<Mm>,
    rake: Sourced<Mm>,
    steerer: Steerer,
    sag: Option<ForkSag>,
}

impl ForkSpec {
    pub fn rigid(
        static_a2c: Sourced<Mm>,
        rake: Sourced<Mm>,
        steerer: Steerer,
    ) -> Result<Self, BikeError> {
        Self::new(static_a2c, rake, steerer, None)
    }

    pub fn suspension(
        static_a2c: Sourced<Mm>,
        rake: Sourced<Mm>,
        travel: Sourced<Mm>,
        sag: Sourced<SagPct>,
        steerer: Steerer,
    ) -> Result<Self, BikeError> {
        Self::new(static_a2c, rake, steerer, Some(ForkSag { travel, sag }))
    }

    fn new(
        static_a2c: Sourced<Mm>,
        rake: Sourced<Mm>,
        steerer: Steerer,
        sag: Option<ForkSag>,
    ) -> Result<Self, BikeError> {
        let a2c = static_a2c.value;
        if a2c <= Mm::ZERO {
            return Err(BikeError::InvalidInput(format!(
                "fork static A2C must be positive, got {a2c}"
            )));
        }
        if let Some(s) = sag {
            let travel = s.travel.value;
            if travel <= Mm::ZERO {
                return Err(BikeError::InvalidInput(format!(
                    "suspension fork travel must be positive, got {travel}"
                )));
            }
        }
        let spec = Self {
            static_a2c,
            rake,
            steerer,
            sag,
        };
        let dyn_a2c = spec.try_dynamic_a2c()?;
        if dyn_a2c <= Mm::ZERO {
            return Err(BikeError::InvalidInput(format!(
                "fork dynamic A2C must be positive, got {dyn_a2c}"
            )));
        }
        Ok(spec)
    }

    pub const fn static_a2c(&self) -> Sourced<Mm> {
        self.static_a2c
    }
    pub const fn rake(&self) -> Sourced<Mm> {
        self.rake
    }
    pub const fn steerer(&self) -> Steerer {
        self.steerer
    }
    /// Travel and sag, or `None` for a rigid fork.
    pub const fn sag(&self) -> Option<ForkSag> {
        self.sag
    }

    fn try_dynamic_a2c(&self) -> Result<Mm, BikeError> {
        match self.sag {
            None => Ok(self.static_a2c.value),
            Some(s) => {
                let sagged = s.travel.value.checked_mul(s.sag.value.fraction())?;
                self.static_a2c.value.checked_sub(sagged)
            }
        }
    }

    /// Axle-to-crown with the rider seated: static less the sagged travel.
    pub fn dynamic_a2c(&self) -> Mm {
        self.try_dynamic_a2c()
            .expect("validated fork dynamic A2C is finite")
    }
}

/// The fork's crown race and unloaded front axle.
pub fn features(spec: &ForkSpec) -> Features {
    Features::new(vec![
        Feature {
            name: FeatureName::CrownRace,
            pose: Pose::at_origin(),
            kind: FeatureKind::CrownRace {
                steerer: spec.steerer,
            },
        },
        Feature {
            name: FeatureName::FrontAxle,
            pose: Pose::new(
                Point::new(spec.static_a2c.value, spec.rake.value),
                Heading::new(Deg::ZERO),
            ),
            kind: FeatureKind::Axle,
        },
    ])
}

/// A fork as today's assembly code uses it, built from [`features`].
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct Fork {
    spec: ForkSpec,
    axle_deflection: LoadDeflection<PartLocal, PartLocal>,
}

impl Fork {
    pub fn from_spec(spec: ForkSpec) -> Self {
        let axle = features(&spec).get(FeatureName::FrontAxle).pose.origin();
        let axle_deflection = match spec.sag {
            None => LoadDeflection::rigid(axle),
            Some(_) => LoadDeflection::translate(axle, Point::new(spec.dynamic_a2c(), axle.y())),
        };
        Self {
            spec,
            axle_deflection,
        }
    }

    /// A rigid fork whose values are all
    /// [`Provenance::Assumed`](crate::provenance::Provenance::Assumed).
    pub fn rigid(static_a2c: Mm, rake: Mm, steerer: Steerer) -> Result<Self, BikeError> {
        Ok(Self::from_spec(ForkSpec::rigid(
            Sourced::assumed(static_a2c),
            Sourced::assumed(rake),
            steerer,
        )?))
    }

    /// A suspension fork whose values are all
    /// [`Provenance::Assumed`](crate::provenance::Provenance::Assumed).
    pub fn suspension(
        static_a2c: Mm,
        rake: Mm,
        travel: Mm,
        sag: SagPct,
        steerer: Steerer,
    ) -> Result<Self, BikeError> {
        Ok(Self::from_spec(ForkSpec::suspension(
            Sourced::assumed(static_a2c),
            Sourced::assumed(rake),
            Sourced::assumed(travel),
            Sourced::assumed(sag),
            steerer,
        )?))
    }

    pub const fn spec(self) -> ForkSpec {
        self.spec
    }
    pub const fn steerer(self) -> Steerer {
        self.spec.steerer
    }
    pub const fn rake(self) -> Mm {
        self.spec.rake.value
    }
    pub const fn static_a2c(self) -> Mm {
        self.spec.static_a2c.value
    }
    pub fn dynamic_a2c(self) -> Mm {
        self.spec.dynamic_a2c()
    }
    pub const fn axle_deflection(self) -> LoadDeflection<PartLocal, PartLocal> {
        self.axle_deflection
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::units::LoadState;

    fn sid(sag: f64) -> ForkSpec {
        ForkSpec::suspension(
            Sourced::assumed(Mm::from_const(514.5)),
            Sourced::assumed(Mm::from_const(44.0)),
            Sourced::assumed(Mm::from_const(110.0)),
            Sourced::assumed(SagPct::new(sag).unwrap()),
            Steerer::Tapered,
        )
        .unwrap()
    }

    #[test]
    fn front_axle_sits_static_a2c_down_and_rake_forward() {
        let axle = features(&sid(15.0))
            .get(FeatureName::FrontAxle)
            .pose
            .origin();
        assert_eq!(
            axle,
            Point::new(Mm::from_const(514.5), Mm::from_const(44.0))
        );
    }

    #[test]
    fn features_ignore_sag() {
        assert_eq!(features(&sid(15.0)), features(&sid(30.0)));
    }

    #[test]
    fn seated_axle_rises_by_sagged_travel() {
        let fork = Fork::from_spec(sid(20.0));
        let seated = fork.axle_deflection().origin(LoadState::Dynamic);
        assert_eq!(
            seated,
            Point::new(Mm::from_const(514.5 - 22.0), Mm::from_const(44.0))
        );
        let rigid = Fork::rigid(
            Mm::from_const(490.0),
            Mm::from_const(44.0),
            Steerer::Tapered,
        )
        .unwrap();
        assert_eq!(
            rigid.axle_deflection().origin(LoadState::Dynamic),
            rigid.axle_deflection().origin(LoadState::Static)
        );
    }

    #[test]
    fn invalid_values_are_rejected() {
        let a = Sourced::assumed;
        assert!(
            ForkSpec::rigid(
                a(Mm::from_const(0.0)),
                a(Mm::from_const(44.0)),
                Steerer::Tapered
            )
            .is_err()
        );
        assert!(Mm::try_new(f64::NAN).is_err());
        let full_sag = Sourced::assumed(SagPct::new(100.0).unwrap());
        assert!(
            ForkSpec::suspension(
                a(Mm::from_const(100.0)),
                a(Mm::from_const(44.0)),
                a(Mm::from_const(110.0)),
                full_sag,
                Steerer::Tapered
            )
            .is_err()
        );
        let sag = Sourced::assumed(SagPct::new(15.0).unwrap());
        assert!(
            ForkSpec::suspension(
                a(Mm::from_const(500.0)),
                a(Mm::from_const(44.0)),
                a(Mm::from_const(0.0)),
                sag,
                Steerer::Tapered
            )
            .is_err()
        );
    }
}
