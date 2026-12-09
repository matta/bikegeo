//! Bicycle-specific units and load-state tags, alongside re-exported planar units.

#![expect(
    missing_docs,
    clippy::missing_errors_doc,
    clippy::missing_panics_doc,
    reason = "not yet documented"
)]

use std::cmp::Ordering;
use std::fmt;

pub use kinematics::{Deg, Mm};

use crate::error::BikeError;

#[inline]
const fn normalize_zero(value: f64) -> f64 {
    if value == 0.0 { 0.0 } else { value }
}

/// Finite BRP angle about BB in bicycle geometry-chart convention (`180° - heading`).
///
/// For example, `73.33°` corresponds to a `106.67°` CCW heading from `+X`.
/// Smaller (slacker) values sit further rearward; larger (steeper) values sit further forward.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct BrpAngle(f64);

impl Eq for BrpAngle {}

impl PartialOrd for BrpAngle {
    #[inline]
    fn partial_cmp(&self, other: &Self) -> Option<Ordering> {
        Some(self.cmp(other))
    }
}

impl Ord for BrpAngle {
    #[inline]
    fn cmp(&self, other: &Self) -> Ordering {
        self.0
            .partial_cmp(&other.0)
            .expect("BrpAngle is always finite")
    }
}

impl BrpAngle {
    #[inline]
    pub const fn from_const(value: f64) -> Self {
        assert!(value.is_finite(), "BrpAngle constant must be finite");
        Self(normalize_zero(value))
    }

    #[inline]
    pub fn try_new(value: f64) -> Result<Self, BikeError> {
        if !value.is_finite() {
            return Err(BikeError::InvalidInput(format!(
                "BRP angle must be finite, got {value}"
            )));
        }
        Ok(Self(normalize_zero(value)))
    }

    #[inline]
    pub const fn value(self) -> f64 {
        self.0
    }

    #[inline]
    pub fn from_ccw_heading(heading_deg: Deg) -> Self {
        Self::try_new(180.0 - heading_deg.value())
            .expect("BrpAngle::from_ccw_heading overflowed to non-finite")
    }

    #[inline]
    pub fn to_ccw_heading(self) -> Deg {
        Deg::try_new(180.0 - self.0).expect("BrpAngle::to_ccw_heading overflowed to non-finite")
    }

    #[inline]
    pub fn checked_shift(self, delta: Deg) -> Result<Self, BikeError> {
        Self::try_new(self.0 + delta.value())
    }

    #[inline]
    pub fn shift(self, delta: Deg) -> Self {
        self.checked_shift(delta)
            .expect("BrpAngle::shift overflowed to non-finite")
    }
}

impl TryFrom<f64> for BrpAngle {
    type Error = BikeError;

    #[inline]
    fn try_from(value: f64) -> Result<Self, Self::Error> {
        Self::try_new(value)
    }
}

impl fmt::Display for BrpAngle {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(f, "{}°", self.0)
    }
}

/// Validated fork suspension sag percentage in `[0.0, 100.0]`.
#[derive(Copy, Clone, Debug, PartialEq, PartialOrd)]
pub struct SagPct(f64);

impl SagPct {
    pub fn new(pct: f64) -> Result<Self, BikeError> {
        if !pct.is_finite() || !(0.0..=100.0).contains(&pct) {
            return Err(BikeError::InvalidSag(pct));
        }
        Ok(Self(pct))
    }

    #[inline]
    pub fn value(self) -> f64 {
        self.0
    }

    #[inline]
    pub fn fraction(self) -> f64 {
        self.0 / 100.0
    }
}

impl fmt::Display for SagPct {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(f, "{}%", self.0)
    }
}

/// Physical load state of the bicycle.
#[derive(Copy, Clone, Debug, PartialEq, Eq)]
pub enum LoadState {
    Static,
    Dynamic,
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn sealed_types_reject_non_finite_values() {
        for bad in [f64::NAN, f64::INFINITY, f64::NEG_INFINITY] {
            assert!(BrpAngle::try_new(bad).is_err());
            assert!(BrpAngle::try_from(bad).is_err());
        }
    }

    #[test]
    fn checked_shift_catches_overflow() {
        let deg_huge = Deg::from_const(1e308);
        assert!(BrpAngle::from_const(1e308).checked_shift(deg_huge).is_err());
    }
}
