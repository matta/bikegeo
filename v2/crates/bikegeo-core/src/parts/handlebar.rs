//! Handlebar: a clamp section and a hand grip, as seen from the side.
//!
//! `PartLocal` origin is the bar clamp center, with `+X` horizontal forward and
//! `+Y` up when the bar is mounted with the rider seated (`DynamicWorld`
//! orientation). The grip sits at the clamp-to-grip vector from it.

use crate::error::BikeError;
use crate::features::{Feature, FeatureKind, FeatureName, Features};
use crate::geometry::{DynamicWorld, Heading, PartLocal, Point, Pose, Vector};
use crate::provenance::Sourced;
use crate::units::Deg;

/// A handlebar's side-view `BarClamp -> HandGrip` vector.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct HandlebarSpec {
    clamp_to_grip: Sourced<Vector<PartLocal>>,
}

impl HandlebarSpec {
    pub fn new(clamp_to_grip: Sourced<Vector<PartLocal>>) -> Result<Self, BikeError> {
        if !clamp_to_grip.value.is_finite() {
            return Err(BikeError::InvalidInput(
                "handlebar clamp-to-grip vector must be finite".into(),
            ));
        }
        Ok(Self { clamp_to_grip })
    }

    /// A spec from a clamp-to-grip vector measured in `DynamicWorld`, which
    /// shares `PartLocal`'s orientation.
    pub fn from_dynamic_vector(
        clamp_to_grip: Sourced<Vector<DynamicWorld>>,
    ) -> Result<Self, BikeError> {
        Self::new(clamp_to_grip.map(|v| Vector::new(v.dx(), v.dy())))
    }

    pub const fn clamp_to_grip(&self) -> Sourced<Vector<PartLocal>> {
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
                Point::origin() + spec.clamp_to_grip.value,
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

    /// A handlebar whose vector is
    /// [`Provenance::Assumed`](crate::provenance::Provenance::Assumed).
    pub fn from_dynamic_vector(clamp_to_grip: Vector<DynamicWorld>) -> Result<Self, BikeError> {
        Ok(Self::from_spec(HandlebarSpec::from_dynamic_vector(
            Sourced::assumed(clamp_to_grip),
        )?))
    }

    pub const fn spec(self) -> HandlebarSpec {
        self.spec
    }
    pub const fn clamp_to_grip(self) -> Vector<PartLocal> {
        self.spec.clamp_to_grip.value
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
        let spec = HandlebarSpec::new(Sourced::assumed(Vector::new(Mm(-58.2), Mm(36.7)))).unwrap();
        assert_eq!(
            features(&spec).get(FeatureName::HandGrip).pose.origin(),
            Point::new(Mm(-58.2), Mm(36.7))
        );
    }

    #[test]
    fn non_finite_vector_is_rejected() {
        let v = Vector::new(Mm(f64::NAN), Mm(36.7));
        assert!(HandlebarSpec::new(Sourced::assumed(v)).is_err());
    }
}
