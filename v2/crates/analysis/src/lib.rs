//! Layer-3 rider preference ranking, fit-family aggregation, and neighborhood coverage.
//!
//! Operates strictly above [`bike`] (Layer 2): collects all valid physical
//! setups without hiding choices inside the solver, then applies explicit rider
//! preferences to rank or select among candidates.

mod coverage;
mod grip_oval;
mod preference;

pub use coverage::count_passing_hands_in_v1_neighborhood;
pub use grip_oval::{FIT_OVAL_TOLERANCE, GripOval};
pub use preference::{
    ClampedCockpitCandidate, CockpitCandidate, CockpitFitFamily, CockpitOption, Preference,
    evaluate_cockpit_options, pick_preferred, rank_candidates,
};
