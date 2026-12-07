//! Pure, zero-I/O bicycle geometry, parts, fit-target, and kinematics core.
//!
//! Internal dependency order (bottom to top):
//! `error` -> `units` -> `geometry` -> `parts` -> `fit` -> `bike`.

pub mod bike;
pub mod error;
pub mod fit;
pub mod geometry;
pub mod parts;
pub mod units;

pub use error::BikeError;
