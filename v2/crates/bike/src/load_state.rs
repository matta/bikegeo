//! Physical load state tags for placements, fit frames, and placed world coordinates.

use std::fmt;

/// Physical load state of the bicycle.
#[derive(Copy, Clone, Debug, PartialEq, Eq)]
pub enum LoadState {
    /// Unloaded bicycle (zero suspension sag and zero linkage deflection).
    Static,
    /// Seated rider load (with suspension and linkage sag applied).
    Dynamic,
}

impl LoadState {
    /// Human-readable capitalized label used in diagram headers.
    pub const fn label(self) -> &'static str {
        match self {
            Self::Static => "Static",
            Self::Dynamic => "Dynamic",
        }
    }
}

impl fmt::Display for LoadState {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            Self::Static => f.write_str("static"),
            Self::Dynamic => f.write_str("dynamic"),
        }
    }
}
