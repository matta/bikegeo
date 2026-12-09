//! Handlebar: a clamp section and a hand grip, as seen from the side.
//!
//! `PartLocal` origin is the bar clamp center, with `+X` horizontal forward and
//! `+Y` up when the bar is mounted with the rider seated (dynamic world
//! orientation). The grip sits at the clamp-to-grip vector from it.

#![expect(
    missing_docs,
    clippy::missing_errors_doc,
    reason = "not yet documented"
)]

use crate::error::BikeError;
use crate::features::{Feature, FeatureKind, FeatureName, Features};
use crate::geometry::{Heading, PartLocal, Point, Pose, Vector};
use crate::load_state::LoadState;
use crate::measurement::VectorMeasurement;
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

    /// A spec from a dynamic clamp-to-grip [`VectorMeasurement`], whose
    /// leveled world shares `PartLocal`'s orientation when the bar is mounted level.
    ///
    /// # Errors
    ///
    /// Returns [`BikeError::LoadStateMismatch`] when `clamp_to_grip` is not dynamic.
    pub fn from_measurement(clamp_to_grip: &VectorMeasurement) -> Result<Self, BikeError> {
        if clamp_to_grip.load_state() != LoadState::Dynamic {
            return Err(BikeError::LoadStateMismatch {
                expected: LoadState::Dynamic,
                actual: clamp_to_grip.load_state(),
            });
        }
        let v = clamp_to_grip.vector();
        Self::new(Vector::new(v.dx(), v.dy()))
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

    pub fn from_measurement(clamp_to_grip: &VectorMeasurement) -> Result<Self, BikeError> {
        Ok(Self::from_spec(HandlebarSpec::from_measurement(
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

    #[test]
    fn from_measurement_requires_dynamic_load_state() {
        let vec = Vector::new(Mm::from_const(-58.2), Mm::from_const(36.7));
        let static_m = VectorMeasurement::new("frame", vec, LoadState::Static).unwrap();
        assert_eq!(
            HandlebarSpec::from_measurement(&static_m),
            Err(BikeError::LoadStateMismatch {
                expected: LoadState::Dynamic,
                actual: LoadState::Static,
            })
        );
        assert_eq!(
            Handlebar::from_measurement(&static_m),
            Err(BikeError::LoadStateMismatch {
                expected: LoadState::Dynamic,
                actual: LoadState::Static,
            })
        );

        let dyn_m = VectorMeasurement::new("frame", vec, LoadState::Dynamic).unwrap();
        let bar = Handlebar::from_measurement(&dyn_m).unwrap();
        assert_eq!(bar.clamp_to_grip(), Vector::new(vec.dx(), vec.dy()));
    }
}
