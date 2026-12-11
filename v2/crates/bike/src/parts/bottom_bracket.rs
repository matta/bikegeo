//! Bottom bracket: concentric or eccentric insert carrying the crank spindle.
//!
//! The part-local origin is the shell seat (`BbShellSeat`). A concentric insert
//! has its spindle at that origin. An eccentric insert offsets its spindle
//! along the insert's `+X` so adjustment moves it about the shell center.

#![expect(missing_docs, reason = "not yet documented")]

use crate::error::BikeError;
use crate::features::{EccentricRotationLimits, Feature, FeatureKind, FeatureName, Features};
use crate::geometry::{Point, Pose};
use crate::sketch::{PartSketch, Shape, StyleRole};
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

/// Side-view outline of the bottom bracket insert in `PartLocal` (`BbShellSeat` at `(0, 0)`).
pub fn sketch(spec: &BottomBracketSpec) -> PartSketch {
    let spindle = features(spec).get(FeatureName::BbSpindle).pose.origin();
    let shell_radius = if spec.is_eccentric() {
        Mm::from_const(22.0)
    } else {
        Mm::from_const(18.0)
    };
    let mut shapes = vec![Shape::Circle {
        center: Point::origin(),
        radius: shell_radius,
        role: StyleRole::SecondaryDetail,
    }];
    if spec.is_eccentric() {
        shapes.push(Shape::Circle {
            center: Point::origin(),
            radius: spec.spindle_offset(),
            role: StyleRole::Reference,
        });
        shapes.push(Shape::Segment {
            start: Point::origin(),
            end: spindle,
            role: StyleRole::PrimaryOutline,
        });
    }
    shapes.push(Shape::Circle {
        center: spindle,
        radius: Mm::from_const(10.0),
        role: StyleRole::PrimaryOutline,
    });
    PartSketch::new(shapes)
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

    #[test]
    fn sketch_reflects_concentric_and_eccentric_spindle() {
        let conc = sketch(&BottomBracketSpec::concentric());
        assert_eq!(conc.shapes().len(), 2);

        let ecc_spec =
            BottomBracketSpec::eccentric(Mm::from_const(8.5), Deg::ZERO, Deg::from_const(180.0))
                .unwrap();
        let ecc = sketch(&ecc_spec);
        assert!(ecc.shapes().iter().any(|s| matches!(
            s,
            Shape::Circle {
                radius,
                role: StyleRole::Reference,
                ..
            } if *radius == Mm::from_const(8.5)
        )));
        assert!(ecc.shapes().iter().any(|s| matches!(
            s,
            Shape::Circle {
                center,
                role: StyleRole::PrimaryOutline,
                ..
            } if *center == Point::new(Mm::from_const(8.5), Mm::ZERO)
        )));
    }
}
