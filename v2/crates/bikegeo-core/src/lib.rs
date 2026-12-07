//! Pure, zero-I/O bicycle geometry, parts, fit-target, and kinematics core.
//!
//! Internal dependency order: each module uses only modules earlier in this list.
//!
//! 1. `error`
//! 2. `units`
//! 3. `provenance`
//! 4. `standards`
//! 5. `geometry`
//! 6. `features`
//! 7. `mates`
//! 8. `parts`
//! 9. `fit`
//! 10. `bike`
//! 11. `reach`
//! 12. `scene`
//! 13. `tree` (kinematic tree; uses `error`, `units`, `standards`, `geometry`, `features`, `parts`)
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
pub mod standards;
pub mod tree;
pub mod units;

pub use error::BikeError;
