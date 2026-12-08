//! Pure, zero-I/O bicycle geometry, parts, fit-target, and kinematics core.
//!
//! Internal dependency order: each module uses only modules earlier in this list.
//!
//! 1. `error`
//! 2. `units`
//! 3. `provenance`
//! 4. `standards`
//! 5. `geometry`
//! 6. `tree` (generic kinematic tree; uses only `error`, `units`, `geometry`)
//! 7. `features`
//! 8. `mates`
//! 9. `parts`
//! 10. `assembly` (bike mating and assembly rules on top of `tree`)
//! 11. `fit`
//! 12. `bike`
//! 13. `reach`
//! 14. `scene`
//!
//! The planned next-phase architecture (parts with features, assemblies, placements) is in
//! `docs/V2_CHARTER.md` section 6.

pub mod assembly;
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
