//! Pure, zero-I/O bicycle geometry, parts, fit-target, and kinematics core.
//!
//! Internal dependency order (bottom to top):
//! `error` -> `units` -> `geometry` -> `parts` -> `fit` -> `mates` -> `bike` -> `reach` -> `scene`.

pub mod bike;
pub mod error;
pub mod fit;
pub mod geometry;
pub mod mates;
pub mod parts;
pub mod reach;
pub mod scene;
pub mod units;

pub use error::BikeError;
