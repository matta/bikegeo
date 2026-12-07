//! Pure, zero-I/O bicycle geometry, parts, fit-target, and kinematics core.
//!
//! Internal dependency order: each module uses only modules earlier in this list.
//!
//! 1. `error`
//! 2. `units`
//! 3. `provenance`
//! 4. `geometry`
//! 5. `features`
//! 6. `mates`
//! 7. `parts`
//! 8. `fit`
//! 9. `bike`
//! 10. `reach`
//! 11. `scene`
//!
//! The planned next-phase architecture (parts with features, assemblies, placements) is in
//! `docs/V2_CHARTER.md` section 6.

pub mod bike;
pub mod error;
pub mod features;
pub mod fit;
pub mod geometry;
pub mod mates;
pub mod parts;
pub mod provenance;
pub mod reach;
pub mod scene;
pub mod units;

pub use error::BikeError;
