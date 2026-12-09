//! A wheel and tire sized by their outside radius. The hub is the local origin,
//! so the tread is the same distance from it regardless of the wheel's rotation.

#![expect(
    missing_docs,
    clippy::missing_errors_doc,
    reason = "not yet documented"
)]

use crate::error::BikeError;
use crate::features::{Feature, FeatureKind, FeatureName, Features};
use crate::geometry::Pose;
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
}
