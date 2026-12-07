//! Where each part parameter's number comes from.
//!
//! Every value in a part's spec carries a [`Provenance`] and optionally a
//! [`SourceId`]. Provenance is per value rather than per part because one frame
//! chart mixes published and derived numbers. Per-value provenance lets results
//! that depend on a [`Provenance::Hypothesis`] value be found and excluded, keeps
//! chart rounding distinct from measurement uncertainty, and lets drawings mark
//! assumed values.
//!
//! Source details, such as a chart URL or a workshop session, live in
//! `bikegeo-data` keyed by the id, so specs stay numeric and `Copy`.

/// How a value was obtained.
#[derive(Copy, Clone, Debug, PartialEq, Eq, Hash)]
pub enum Provenance {
    /// Printed by the manufacturer, on a geometry chart or spec sheet.
    Published,
    /// Measured on the physical part or bike.
    Measured,
    /// Computed from other values; its source records how.
    Derived,
    /// Chosen without a source, such as a typical lower cup stack.
    Assumed,
    /// A candidate value under test, such as the fork length a chart may be drawn at.
    Hypothesis,
}

/// Opaque id of a source record held by `bikegeo-data`.
#[derive(Copy, Clone, Debug, PartialEq, Eq, Hash)]
pub struct SourceId(u32);

impl SourceId {
    pub const fn new(index: u32) -> Self {
        Self(index)
    }

    pub const fn index(self) -> u32 {
        self.0
    }
}

/// A value with its provenance and optional source.
///
/// ```
/// use bikegeo_core::provenance::{Provenance, Sourced};
/// use bikegeo_core::units::Mm;
///
/// let stack = Sourced::assumed(Mm::from_const(12.0));
/// assert_eq!(stack.value, Mm::from_const(12.0));
/// assert_eq!(stack.provenance, Provenance::Assumed);
/// assert_eq!(stack.source, None);
/// ```
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct Sourced<T> {
    pub value: T,
    pub provenance: Provenance,
    pub source: Option<SourceId>,
}

impl<T> Sourced<T> {
    pub const fn new(value: T, provenance: Provenance, source: Option<SourceId>) -> Self {
        Self {
            value,
            provenance,
            source,
        }
    }

    /// A [`Provenance::Assumed`] value with no source.
    pub const fn assumed(value: T) -> Self {
        Self::new(value, Provenance::Assumed, None)
    }

    /// The same provenance and source on a converted value, such as `f64` to `Mm`.
    pub fn map<U>(self, f: impl FnOnce(T) -> U) -> Sourced<U> {
        Sourced::new(f(self.value), self.provenance, self.source)
    }

    /// [`Sourced::map`] with a conversion that can fail, such as a validating constructor.
    pub fn try_map<U, E>(self, f: impl FnOnce(T) -> Result<U, E>) -> Result<Sourced<U>, E> {
        Ok(Sourced::new(f(self.value)?, self.provenance, self.source))
    }
}
