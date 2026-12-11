//! Layer-3 rider preference ranking, build evaluation, fit-family aggregation,
//! and neighborhood coverage.
//!
//! Operates strictly above [`bike`] (Layer 2) and [`data`]: collects all valid
//! physical setups without hiding choices inside the solver, then applies
//! explicit rider preferences or workshop round-trip checks.

mod build;
mod coverage;
mod error;
mod grip_oval;
mod preference;

pub use build::{
    Build, BuildSettings, EvaluatedBuild, EvaluatedFrameset, FramesetBuild, FramesetPartIds,
    evaluate_build, evaluate_frameset,
};
pub use coverage::count_passing_hands_in_v1_neighborhood;
pub use error::AnalysisError;
pub use grip_oval::{FIT_OVAL_TOLERANCE, GripOval};
pub use preference::{
    ClampedCockpitCandidate, CockpitCandidate, CockpitFitFamily, CockpitOption, Preference,
    evaluate_cockpit_options, pick_preferred, rank_candidates,
};
