use std::fmt;
use std::ops::{Add, Neg, Sub};

use crate::error::BikeError;

/// Length or coordinate distance in millimeters.
#[derive(Copy, Clone, Debug, PartialEq, PartialOrd)]
pub struct Mm(pub f64);

impl Mm {
    pub const ZERO: Self = Self(0.0);

    #[inline]
    pub fn is_finite(self) -> bool {
        self.0.is_finite()
    }

    #[inline]
    pub fn abs(self) -> Self {
        Self(self.0.abs())
    }
}

impl Add for Mm {
    type Output = Self;
    #[inline]
    fn add(self, rhs: Self) -> Self {
        Self(self.0 + rhs.0)
    }
}

impl Sub for Mm {
    type Output = Self;
    #[inline]
    fn sub(self, rhs: Self) -> Self {
        Self(self.0 - rhs.0)
    }
}

impl Neg for Mm {
    type Output = Self;
    #[inline]
    fn neg(self) -> Self {
        Self(-self.0)
    }
}

impl fmt::Display for Mm {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(f, "{} mm", self.0)
    }
}

/// Angle in degrees (positive counter-clockwise in standard math orientation,
/// or signed relative turn).
#[derive(Copy, Clone, Debug, PartialEq, PartialOrd)]
pub struct Deg(pub f64);

impl Deg {
    pub const ZERO: Self = Self(0.0);

    #[inline]
    pub fn is_finite(self) -> bool {
        self.0.is_finite()
    }

    #[inline]
    pub fn to_radians(self) -> f64 {
        self.0.to_radians()
    }

    #[inline]
    pub fn from_radians(rad: f64) -> Self {
        Self(rad.to_degrees())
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
        Self(w - 180.0)
    }
}

impl Add for Deg {
    type Output = Self;
    #[inline]
    fn add(self, rhs: Self) -> Self {
        Self(self.0 + rhs.0)
    }
}

impl Sub for Deg {
    type Output = Self;
    #[inline]
    fn sub(self, rhs: Self) -> Self {
        Self(self.0 - rhs.0)
    }
}

impl Neg for Deg {
    type Output = Self;
    #[inline]
    fn neg(self) -> Self {
        Self(-self.0)
    }
}

impl fmt::Display for Deg {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(f, "{}°", self.0)
    }
}

/// Effective BRP seat angle in bicycle geometry-chart convention (`180° - heading`):
/// e.g. `73.33°` corresponds to a `106.67°` CCW heading from `+X`.
/// Smaller (slacker) values sit further rearward; larger (steeper) values sit further forward.
#[derive(Copy, Clone, Debug, PartialEq, PartialOrd)]
pub struct EffectiveSeatAngle(pub f64);

impl EffectiveSeatAngle {
    #[inline]
    pub fn is_finite(self) -> bool {
        self.0.is_finite()
    }

    #[inline]
    pub fn from_ccw_heading(heading_deg: Deg) -> Self {
        Self(180.0 - heading_deg.0)
    }

    #[inline]
    pub fn to_ccw_heading(self) -> Deg {
        Deg(180.0 - self.0)
    }

    #[inline]
    pub fn shift(self, delta: Deg) -> Self {
        Self(self.0 + delta.0)
    }
}

impl fmt::Display for EffectiveSeatAngle {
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
