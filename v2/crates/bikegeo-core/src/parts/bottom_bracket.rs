//! Bottom bracket: concentric or eccentric insert carrying the crank spindle.
//!
//! The part-local origin is the shell seat (`BbShellSeat`). A concentric insert
//! has its spindle at that origin. An eccentric insert offsets its spindle
//! along the insert's `+X` so adjustment moves it about the shell center.

#![expect(missing_docs, reason = "not yet documented")]

use crate::error::BikeError;
use crate::features::{EccentricRotationLimits, Feature, FeatureKind, FeatureName, Features};
use crate::geometry::Pose;
use crate::units::{Deg, Mm};

/// Parameters of a bottom bracket insert. Only eccentric inserts carry an
/// offset and a range of adjustment.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct BottomBracketSpec {
    eccentric: Option<EccentricInsert>,
}

/// Geometry and adjustment range of an eccentric insert with a positive spindle offset.
#[derive(Copy, Clone, Debug, PartialEq)]
struct EccentricInsert {
    spindle_offset: Mm,
    rotation_limits: EccentricRotationLimits,
}

impl BottomBracketSpec {
    /// Standard concentric bottom bracket (spindle coincides with the shell center).
    pub const fn concentric() -> Self {
        Self { eccentric: None }
    }

    /// Defines an eccentric insert with the given radial offset and angular travel.
    ///
    /// Uses the angle convention of [`EccentricRotationLimits`].
    ///
    /// # Errors
    ///
    /// Rejects a nonpositive offset, inverted limits, or more than a full turn of travel.
    pub fn eccentric(
        spindle_offset: Mm,
        min_rotation: Deg,
        max_rotation: Deg,
    ) -> Result<Self, BikeError> {
        if spindle_offset <= Mm::ZERO {
            return Err(BikeError::InvalidInput(format!(
                "eccentric bottom bracket offset must be positive, got {spindle_offset}"
            )));
        }
        Ok(Self {
            eccentric: Some(EccentricInsert {
                spindle_offset,
                rotation_limits: EccentricRotationLimits::new(min_rotation, max_rotation)?,
            }),
        })
    }

    /// Returns `true` when the insert offsets the spindle and rotates in the shell.
    pub const fn is_eccentric(&self) -> bool {
        self.eccentric.is_some()
    }

    /// Returns the radial offset from shell center to spindle, or `0 mm` when concentric.
    pub const fn spindle_offset(&self) -> Mm {
        match self.eccentric {
            Some(insert) => insert.spindle_offset,
            None => Mm::ZERO,
        }
    }

    /// Returns the allowed rotation range for an eccentric insert, or `None` when concentric.
    pub const fn rotation_limits(&self) -> Option<EccentricRotationLimits> {
        match self.eccentric {
            Some(insert) => Some(insert.rotation_limits),
            None => None,
        }
    }
}

pub fn features(spec: &BottomBracketSpec) -> Features {
    let (spindle_pose, rotation_limits) = match spec.eccentric {
        Some(insert) => (
            Pose::at_origin().advance(insert.spindle_offset),
            Some(insert.rotation_limits),
        ),
        None => (Pose::at_origin(), None),
    };
    Features::new(vec![
        Feature {
            name: FeatureName::BbShellSeat,
            pose: Pose::at_origin(),
            kind: FeatureKind::BbShellSeat { rotation_limits },
        },
        Feature {
            name: FeatureName::BbSpindle,
            pose: spindle_pose,
            kind: FeatureKind::BbSpindle,
        },
    ])
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::geometry::{Heading, Point};

    #[test]
    fn concentric_places_spindle_at_shell_origin() {
        let spec = BottomBracketSpec::concentric();
        assert!(!spec.is_eccentric());
        assert_eq!(spec.spindle_offset(), Mm::ZERO);
        assert_eq!(spec.rotation_limits(), None);

        let f = features(&spec);
        assert_eq!(f.get(FeatureName::BbShellSeat).pose, Pose::at_origin());
        assert_eq!(f.get(FeatureName::BbSpindle).pose, Pose::at_origin());
        assert_eq!(f.get(FeatureName::BbSpindle).kind, FeatureKind::BbSpindle);
    }

    #[test]
    fn eccentric_places_spindle_at_positive_x_offset() {
        let offset = Mm::from_const(8.5);
        let min_rot = Deg::ZERO;
        let max_rot = Deg::from_const(180.0);
        let spec =
            BottomBracketSpec::eccentric(offset, min_rot, max_rot).expect("valid eccentric insert");
        assert!(spec.is_eccentric());
        assert_eq!(spec.spindle_offset(), offset);
        assert_eq!(
            spec.rotation_limits().map(EccentricRotationLimits::bounds),
            Some((min_rot, max_rot))
        );

        let f = features(&spec);
        assert_eq!(f.get(FeatureName::BbShellSeat).pose, Pose::at_origin());
        assert_eq!(
            f.get(FeatureName::BbSpindle).pose,
            Pose::new(Point::new(offset, Mm::ZERO), Heading::new(Deg::ZERO))
        );
    }

    #[test]
    fn rejects_nonpositive_eccentric_offset() {
        for offset in [Mm::from_const(-0.1), Mm::ZERO] {
            assert!(matches!(
                BottomBracketSpec::eccentric(offset, Deg::ZERO, Deg::ZERO),
                Err(BikeError::InvalidInput(_))
            ));
        }
    }

    #[test]
    fn rejects_invalid_rotation_limits() {
        for (min_rotation, max_rotation) in [(90.0, 45.0), (0.0, 361.0)] {
            assert!(matches!(
                BottomBracketSpec::eccentric(
                    Mm::from_const(8.5),
                    Deg::from_const(min_rotation),
                    Deg::from_const(max_rotation),
                ),
                Err(BikeError::InvalidInput(_))
            ));
        }
    }
}
