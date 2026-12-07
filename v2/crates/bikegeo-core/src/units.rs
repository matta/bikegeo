use std::cmp::Ordering;
use std::fmt;
use std::ops::Neg;

use crate::error::BikeError;

#[inline]
const fn normalize_zero(value: f64) -> f64 {
    if value == 0.0 { 0.0 } else { value }
}

/// Finite length or coordinate distance in millimeters.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct Mm(f64);

impl Eq for Mm {}

impl PartialOrd for Mm {
    #[inline]
    fn partial_cmp(&self, other: &Self) -> Option<Ordering> {
        Some(self.cmp(other))
    }
}

impl Ord for Mm {
    #[inline]
    fn cmp(&self, other: &Self) -> Ordering {
        self.0.partial_cmp(&other.0).expect("Mm is always finite")
    }
}

impl Mm {
    pub const ZERO: Self = Self(0.0);

    #[inline]
    pub const fn from_const(value: f64) -> Self {
        assert!(value.is_finite(), "Mm constant must be finite");
        Self(normalize_zero(value))
    }

    #[inline]
    pub fn try_new(value: f64) -> Result<Self, BikeError> {
        if !value.is_finite() {
            return Err(BikeError::InvalidInput(format!(
                "millimeter value must be finite, got {value}"
            )));
        }
        Ok(Self(normalize_zero(value)))
    }

    #[inline]
    pub const fn value(self) -> f64 {
        self.0
    }

    #[inline]
    pub fn abs(self) -> Self {
        Self(self.0.abs())
    }

    #[inline]
    pub fn checked_add(self, rhs: Self) -> Result<Self, BikeError> {
        Self::try_new(self.0 + rhs.0)
    }

    #[inline]
    pub fn checked_sub(self, rhs: Self) -> Result<Self, BikeError> {
        Self::try_new(self.0 - rhs.0)
    }

    #[inline]
    pub fn checked_mul(self, factor: f64) -> Result<Self, BikeError> {
        Self::try_new(self.0 * factor)
    }

    #[inline]
    pub fn checked_div(self, divisor: f64) -> Result<Self, BikeError> {
        Self::try_new(self.0 / divisor)
    }
}

impl TryFrom<f64> for Mm {
    type Error = BikeError;

    #[inline]
    fn try_from(value: f64) -> Result<Self, Self::Error> {
        Self::try_new(value)
    }
}

impl Neg for Mm {
    type Output = Self;
    #[inline]
    fn neg(self) -> Self {
        Self(normalize_zero(-self.0))
    }
}

impl fmt::Display for Mm {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(f, "{} mm", self.0)
    }
}

/// Finite angle in degrees (positive counter-clockwise in standard math orientation,
/// or signed relative turn).
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct Deg(f64);

impl Eq for Deg {}

impl PartialOrd for Deg {
    #[inline]
    fn partial_cmp(&self, other: &Self) -> Option<Ordering> {
        Some(self.cmp(other))
    }
}

impl Ord for Deg {
    #[inline]
    fn cmp(&self, other: &Self) -> Ordering {
        self.0.partial_cmp(&other.0).expect("Deg is always finite")
    }
}

impl Deg {
    pub const ZERO: Self = Self(0.0);

    #[inline]
    pub const fn from_const(value: f64) -> Self {
        assert!(value.is_finite(), "Deg constant must be finite");
        Self(normalize_zero(value))
    }

    #[inline]
    pub fn try_new(value: f64) -> Result<Self, BikeError> {
        if !value.is_finite() {
            return Err(BikeError::InvalidInput(format!(
                "degree value must be finite, got {value}"
            )));
        }
        Ok(Self(normalize_zero(value)))
    }

    #[inline]
    pub const fn value(self) -> f64 {
        self.0
    }

    #[inline]
    pub fn abs(self) -> Self {
        Self(self.0.abs())
    }

    #[inline]
    pub fn to_radians(self) -> f64 {
        self.0.to_radians()
    }

    #[inline]
    pub fn try_from_radians(rad: f64) -> Result<Self, BikeError> {
        Self::try_new(rad.to_degrees())
    }

    #[inline]
    pub fn from_radians(rad: f64) -> Self {
        Self::try_from_radians(rad).expect("Deg::from_radians requires finite input")
    }

    #[inline]
    pub fn sin_cos(self) -> (f64, f64) {
        if self.0 == 0.0 {
            (0.0, 1.0)
        } else {
            self.to_radians().sin_cos()
        }
    }

    #[inline]
    pub fn tan(self) -> f64 {
        self.to_radians().tan()
    }

    /// Equivalent angle modulo 360° in `[-180°, 180°)`.
    pub fn wrapped(self) -> Self {
        let mut w = (self.0 + 180.0) % 360.0;
        if w < 0.0 {
            w += 360.0;
        }
        Self(normalize_zero(w - 180.0))
    }

    #[inline]
    pub fn checked_add(self, rhs: Self) -> Result<Self, BikeError> {
        Self::try_new(self.0 + rhs.0)
    }

    #[inline]
    pub fn checked_sub(self, rhs: Self) -> Result<Self, BikeError> {
        Self::try_new(self.0 - rhs.0)
    }

    #[inline]
    pub fn checked_mul(self, factor: f64) -> Result<Self, BikeError> {
        Self::try_new(self.0 * factor)
    }

    #[inline]
    pub fn checked_div(self, divisor: f64) -> Result<Self, BikeError> {
        Self::try_new(self.0 / divisor)
    }
}

impl TryFrom<f64> for Deg {
    type Error = BikeError;

    #[inline]
    fn try_from(value: f64) -> Result<Self, Self::Error> {
        Self::try_new(value)
    }
}

impl Neg for Deg {
    type Output = Self;
    #[inline]
    fn neg(self) -> Self {
        Self(normalize_zero(-self.0))
    }
}

impl fmt::Display for Deg {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(f, "{}°", self.0)
    }
}

/// Finite BRP angle about BB in bicycle geometry-chart convention (`180° - heading`):
/// e.g. `73.33°` corresponds to a `106.67°` CCW heading from `+X`.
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
        Self::try_new(180.0 - heading_deg.0)
            .expect("BrpAngle::from_ccw_heading overflowed to non-finite")
    }

    #[inline]
    pub fn to_ccw_heading(self) -> Deg {
        Deg::try_new(180.0 - self.0).expect("BrpAngle::to_ccw_heading overflowed to non-finite")
    }

    #[inline]
    pub fn checked_shift(self, delta: Deg) -> Result<Self, BikeError> {
        Self::try_new(self.0 + delta.0)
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
            assert!(Mm::try_new(bad).is_err());
            assert!(Mm::try_from(bad).is_err());
            assert!(Deg::try_new(bad).is_err());
            assert!(Deg::try_from(bad).is_err());
            assert!(BrpAngle::try_new(bad).is_err());
            assert!(BrpAngle::try_from(bad).is_err());
        }
    }

    #[test]
    fn negative_zero_normalizes_to_positive_zero() {
        let neg_zero = Mm::try_new(-0.0).unwrap();
        assert!(neg_zero.value().is_sign_positive());
        assert_eq!(neg_zero, Mm::ZERO);
        assert_eq!(neg_zero.cmp(&Mm::ZERO), Ordering::Equal);
    }

    #[test]
    fn checked_ops_catch_overflow_and_division_by_zero() {
        let huge = Mm::from_const(1e308);
        assert!(huge.checked_add(huge).is_err());
        assert!(huge.checked_sub(-huge).is_err());
        assert!(huge.checked_mul(10.0).is_err());
        assert!(huge.checked_div(0.0).is_err());
        assert_eq!(
            Mm::from_const(10.0).checked_div(2.0).unwrap(),
            Mm::from_const(5.0)
        );

        let deg_huge = Deg::from_const(1e308);
        assert!(deg_huge.checked_add(deg_huge).is_err());
        assert!(BrpAngle::from_const(1e308).checked_shift(deg_huge).is_err());
    }

    #[test]
    fn total_order_matches_numeric_order() {
        let mut vals = [
            Mm::from_const(10.0),
            Mm::from_const(-5.0),
            Mm::ZERO,
            Mm::from_const(2.5),
        ];
        vals.sort();
        assert_eq!(
            vals,
            [
                Mm::from_const(-5.0),
                Mm::ZERO,
                Mm::from_const(2.5),
                Mm::from_const(10.0)
            ]
        );
    }
}
