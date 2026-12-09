//! Handlebar: a clamp section and a hand grip, as seen from the side.
//!
//! `PartLocal` origin is the bar clamp center, with `+X` horizontal forward and
//! `+Y` up when the bar is mounted with the rider seated (`DynamicWorld`
//! orientation). The grip sits at the clamp-to-grip vector from it.

#![expect(
    missing_docs,
    clippy::missing_errors_doc,
    reason = "not yet documented"
)]

use crate::error::BikeError;
use crate::features::{Feature, FeatureKind, FeatureName, Features};
use crate::geometry::{DynamicWorld, Heading, PartLocal, Point, Pose, Vector};
use crate::units::Deg;

/// A handlebar's side-view `BarClamp -> HandGrip` vector.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct HandlebarSpec {
    clamp_to_grip: Vector<PartLocal>,
}

impl HandlebarSpec {
    pub fn new(clamp_to_grip: Vector<PartLocal>) -> Result<Self, BikeError> {
        Ok(Self { clamp_to_grip })
    }

    /// A spec from a clamp-to-grip vector measured in `DynamicWorld`, which
    /// shares `PartLocal`'s orientation.
    pub fn from_dynamic_vector(clamp_to_grip: Vector<DynamicWorld>) -> Result<Self, BikeError> {
        Self::new(Vector::new(clamp_to_grip.dx(), clamp_to_grip.dy()))
    }

    pub const fn clamp_to_grip(&self) -> Vector<PartLocal> {
        self.clamp_to_grip
    }
}

/// The handlebar's clamp section and hand grip.
pub fn features(spec: &HandlebarSpec) -> Features {
    Features::new(vec![
        Feature {
            name: FeatureName::HandlebarClamp,
            pose: Pose::at_origin(),
            kind: FeatureKind::ClampedBar,
        },
        Feature {
            name: FeatureName::HandGrip,
            pose: Pose::new(
                Point::origin() + spec.clamp_to_grip,
                Heading::new(Deg::ZERO),
            ),
            kind: FeatureKind::Landmark,
        },
    ])
}

/// A handlebar as today's assembly code uses it, built from [`features`].
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct Handlebar {
    spec: HandlebarSpec,
    grip: Point<PartLocal>,
}

impl Handlebar {
    pub fn from_spec(spec: HandlebarSpec) -> Self {
        let grip = features(&spec).get(FeatureName::HandGrip).pose.origin();
        Self { spec, grip }
    }

    pub fn from_dynamic_vector(clamp_to_grip: Vector<DynamicWorld>) -> Result<Self, BikeError> {
        Ok(Self::from_spec(HandlebarSpec::from_dynamic_vector(
            clamp_to_grip,
        )?))
    }

    pub const fn spec(self) -> HandlebarSpec {
        self.spec
    }
    pub const fn clamp_to_grip(self) -> Vector<PartLocal> {
        self.spec.clamp_to_grip
    }
    pub const fn grip_in_bar(self) -> Point<PartLocal> {
        self.grip
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::units::Mm;

    #[test]
    fn grip_sits_at_the_clamp_to_grip_vector() {
        let spec =
            HandlebarSpec::new(Vector::new(Mm::from_const(-58.2), Mm::from_const(36.7))).unwrap();
        assert_eq!(
            features(&spec).get(FeatureName::HandGrip).pose.origin(),
            Point::new(Mm::from_const(-58.2), Mm::from_const(36.7))
        );
    }

    #[test]
    fn non_finite_vector_is_rejected() {
        assert!(Mm::try_new(f64::NAN).is_err());
    }
}
