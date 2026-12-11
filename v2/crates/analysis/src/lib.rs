//! Layer-3 scenario definitions, build round-trip evaluation, rider preference
//! ranking, fit-family aggregation, and neighborhood coverage.
//!
//! Operates strictly above [`bike`] (Layer 2) and [`data`]: validates pure
//! user-authored scenarios without hardcoded physical or preference defaults,
//! collects valid physical setups without hiding choices inside the solver, and
//! provides round-trip workshop build evaluation.

mod build;
mod coverage;
mod error;
mod grip_oval;
mod preference;
mod scenario;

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
pub use scenario::{
    DistinctPolicy, ExplicitHandsSpec, FitSpec, FitTargetSpec, ForkKind, GripOvalSpec,
    LoadedScenarioFile, MetricAxis, NumericBounds, OrderKey, PartSlot, ResolvedFitTarget,
    ResolvedHandsRelation, RowStatus, SavedScenario, Scenario, ScenarioSettings, SlotFilter,
    SortDirection, SurveyHandsSpec, Vector2dMm, load_scenario_file, load_scenarios_dir,
};
