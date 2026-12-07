//! Stem: a steerer clamp and a handlebar clamp joined by an extension.
//!
//! `PartLocal` origin is the bottom of the steerer clamp on the steerer axis,
//! with `+X` up the steerer. The bar clamp sits half the clamp height up the
//! steerer, then `length` along a direction turned `angle - 90°` from `+X`:
//! a 0° stem points straight forward, square to the steerer, and a positive
//! angle rises.

use crate::error::BikeError;
use crate::features::{Feature, FeatureKind, FeatureName, Features};
use crate::geometry::{PartLocal, Pose};
use crate::mates::RigidMate;
use crate::provenance::Sourced;
use crate::units::{Deg, Mm};

/// A stem's parameters as published or assumed.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct StemSpec {
    clamp_height: Sourced<Mm>,
    length: Sourced<Mm>,
    angle: Sourced<Deg>,
}

impl StemSpec {
    pub fn new(
        clamp_height: Sourced<Mm>,
        length: Sourced<Mm>,
        angle: Sourced<Deg>,
    ) -> Result<Self, BikeError> {
        if !clamp_height.value.is_finite() || clamp_height.value.0 <= 0.0 {
            return Err(BikeError::InvalidInput(format!(
                "stem clamp height must be positive, got {}",
                clamp_height.value
            )));
        }
        if !length.value.is_finite() || length.value.0 <= 0.0 {
            return Err(BikeError::InvalidInput(format!(
                "stem length must be positive, got {}",
                length.value
            )));
        }
        if !angle.value.is_finite() {
            return Err(BikeError::InvalidInput(format!(
                "stem angle must be finite, got {}",
                angle.value
            )));
        }
        Ok(Self {
            clamp_height,
            length,
            angle,
        })
    }

    pub const fn clamp_height(&self) -> Sourced<Mm> {
        self.clamp_height
    }
    pub const fn length(&self) -> Sourced<Mm> {
        self.length
    }
    pub const fn angle(&self) -> Sourced<Deg> {
        self.angle
    }
}

/// The stem's steerer clamp and bar clamp.
pub fn features(spec: &StemSpec) -> Features {
    let clamp_height = spec.clamp_height.value;
    let bar_clamp = Pose::<PartLocal>::at_origin()
        .advance(Mm(clamp_height.0 / 2.0))
        .turn(Deg(-90.0) + spec.angle.value)
        .advance(spec.length.value);
    Features::new(vec![
        Feature {
            name: FeatureName::SteererClamp,
            pose: Pose::at_origin(),
            kind: FeatureKind::SteererClamp { clamp_height },
        },
        Feature {
            name: FeatureName::BarClamp,
            pose: bar_clamp,
            kind: FeatureKind::BarClamp,
        },
    ])
}

/// A stem as today's assembly code uses it, built from [`features`].
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct Stem {
    spec: StemSpec,
    extension_mate: RigidMate<PartLocal, PartLocal>,
}

impl Stem {
    pub fn from_spec(spec: StemSpec) -> Self {
        let bar_clamp = features(&spec).get(FeatureName::BarClamp).pose;
        Self {
            spec,
            extension_mate: RigidMate::from_origin_pose(bar_clamp),
        }
    }

    /// A stem whose values are all [`Provenance::Assumed`](crate::provenance::Provenance::Assumed).
    pub fn new(clamp_height: Mm, length: Mm, angle: Deg) -> Result<Self, BikeError> {
        Ok(Self::from_spec(StemSpec::new(
            Sourced::assumed(clamp_height),
            Sourced::assumed(length),
            Sourced::assumed(angle),
        )?))
    }

    pub const fn spec(self) -> StemSpec {
        self.spec
    }
    pub const fn clamp_height(self) -> Mm {
        self.spec.clamp_height.value
    }
    pub const fn length(self) -> Mm {
        self.spec.length.value
    }
    pub const fn angle(self) -> Deg {
        self.spec.angle.value
    }

    pub const fn extension_mate(self) -> RigidMate<PartLocal, PartLocal> {
        self.extension_mate
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn spec(length: f64, angle: f64) -> StemSpec {
        StemSpec::new(
            Sourced::assumed(Mm(40.0)),
            Sourced::assumed(Mm(length)),
            Sourced::assumed(Deg(angle)),
        )
        .unwrap()
    }

    #[test]
    fn zero_degree_stem_points_square_to_the_steerer() {
        let bar = features(&spec(80.0, 0.0)).get(FeatureName::BarClamp).pose;
        assert!((bar.origin().x().0 - 20.0).abs() < 1e-12);
        assert!((bar.origin().y().0 + 80.0).abs() < 1e-12);
        assert!((bar.heading().deg().0 + 90.0).abs() < 1e-12);
    }

    #[test]
    fn steerer_clamp_carries_its_clamp_height() {
        let f = features(&spec(80.0, 6.0));
        let clamp = f.get(FeatureName::SteererClamp);
        assert_eq!(clamp.pose, Pose::at_origin());
        assert_eq!(
            clamp.kind,
            FeatureKind::SteererClamp {
                clamp_height: Mm(40.0)
            }
        );
    }

    #[test]
    fn invalid_values_are_rejected() {
        let ok = Sourced::assumed(Mm(40.0));
        let angle = Sourced::assumed(Deg(0.0));
        assert!(StemSpec::new(Sourced::assumed(Mm(0.0)), ok, angle).is_err());
        assert!(StemSpec::new(ok, Sourced::assumed(Mm(-1.0)), angle).is_err());
        assert!(StemSpec::new(ok, ok, Sourced::assumed(Deg(f64::NAN))).is_err());
    }
}
