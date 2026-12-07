//! Pure, zero-I/O bicycle geometry, parts, fit-target, and kinematics core.
//!
//! Internal dependency order (bottom to top):
//! `error` -> `units` -> `geometry` -> `mates` -> `parts` -> `fit` -> `bike` -> `reach` -> `scene`.
//!
//! The planned next-phase architecture (parts with features, assemblies, placements) is in
//! `docs/V2_CHARTER.md` section 6.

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
