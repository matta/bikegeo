//! A wheel and tire sized by their outside radius. The hub is the local origin,
//! so the tread is the same distance from it regardless of the wheel's rotation.

#![expect(
    missing_docs,
    clippy::missing_errors_doc,
    reason = "not yet documented"
)]

use crate::error::BikeError;
use crate::features::{Feature, FeatureKind, FeatureName, Features};
use crate::geometry::{Point, Pose};
use crate::sketch::{PartSketch, Shape, StyleRole};
use crate::units::Mm;

/// Outside radius of a wheel with its tire mounted.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct WheelSpec {
    radius: Mm,
}

impl WheelSpec {
    pub fn new(radius: Mm) -> Result<Self, BikeError> {
        if radius <= Mm::ZERO {
            return Err(BikeError::InvalidInput(format!(
                "wheel radius must be positive, got {}",
                radius
            )));
        }
        Ok(Self { radius })
    }

    pub const fn radius(&self) -> Mm {
        self.radius
    }
}

pub fn features(spec: &WheelSpec) -> Features {
    Features::new(vec![Feature {
        name: FeatureName::WheelHub,
        pose: Pose::at_origin(),
        kind: FeatureKind::WheelHub {
            radius: spec.radius(),
        },
    }])
}

/// Side-view outline of the wheel and tire in `PartLocal` (hub at origin).
pub fn sketch(spec: &WheelSpec) -> PartSketch {
    let outer = spec.radius();
    let rim = Mm::try_new((outer.value() - 50.0).max(outer.value() * 0.8)).unwrap_or(outer);
    let hub = Mm::from_const(14.0).min(rim);
    PartSketch::new(vec![
        Shape::Circle {
            center: Point::origin(),
            radius: outer,
            role: StyleRole::Tire,
        },
        Shape::Circle {
            center: Point::origin(),
            radius: rim,
            role: StyleRole::SecondaryDetail,
        },
        Shape::Circle {
            center: Point::origin(),
            radius: hub,
            role: StyleRole::PrimaryOutline,
        },
        Shape::Segment {
            start: Point::new(-rim, Mm::ZERO),
            end: Point::new(rim, Mm::ZERO),
            role: StyleRole::SecondaryDetail,
        },
        Shape::Segment {
            start: Point::new(Mm::ZERO, -rim),
            end: Point::new(Mm::ZERO, rim),
            role: StyleRole::SecondaryDetail,
        },
    ])
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn rejects_nonpositive_tire_radii() {
        for radius in [Mm::ZERO, Mm::from_const(-1.0)] {
            assert!(matches!(
                WheelSpec::new(radius),
                Err(BikeError::InvalidInput(_))
            ));
        }
    }

    #[test]
    fn sketch_outer_circle_matches_tire_radius() {
        let radius = Mm::from_const(372.0);
        let sk = sketch(&WheelSpec::new(radius).unwrap());
        assert!(sk.shapes().iter().any(|s| matches!(
            s,
            Shape::Circle {
                center,
                radius: r,
                role: StyleRole::Tire,
            } if *center == Point::origin() && *r == radius
        )));
    }
}
