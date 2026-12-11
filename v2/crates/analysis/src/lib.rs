//! Layer-3 scenario definitions, build round-trip evaluation, rear-before-front
//! scenario solving, neighborhood coverage, and diagram scene assembly.
//!
//! Operates strictly above [`bike`] (Layer 2) and [`data`] with an acyclic
//! internal dependency layout (`error -> {grip_oval, coverage, build, scenario} -> solve -> view`):
//! validates pure user-authored scenarios without hardcoded physical or preference
//! defaults, evaluates rear framesets before expanding front cockpits into
//! [`ScenarioReport`], and prepares 1:1 [`bike::Scene`] views without depending
//! on `svg`.

mod build;
mod coverage;
mod error;
mod grip_oval;
mod scenario;
mod solve;
mod view;

pub use build::{
    Build, BuildSettings, EvaluatedBuild, EvaluatedFrameset, FramesetBuild, FramesetPartIds,
    evaluate_build, evaluate_frameset,
};
pub use coverage::count_passing_hands_in_v1_neighborhood;
pub use error::AnalysisError;
pub use grip_oval::{FIT_OVAL_TOLERANCE, GripOval};
pub use scenario::{
    DistinctPolicy, ExplicitHandsSpec, FitSpec, FitTargetSpec, ForkKind, GripOvalSpec,
    LoadedScenarioFile, MetricAxis, NumericBounds, OrderKey, PartSlot, ResolvedFitTarget,
    ResolvedHandsRelation, RowStatus, SavedScenario, Scenario, ScenarioSettings, SlotFilter,
    SortDirection, SurveyHandsSpec, Vector2dMm, load_scenario_file, load_scenarios_dir,
};
pub use solve::{
    AssumedInputReadout, BrpReachReadout, FunnelCounts, HandlingReadout, IncompatibleDetails,
    IncompatiblePair, JointMarginReadout, MAX_CANDIDATE_FRAMESETS, MAX_CANDIDATE_SETUPS,
    ScenarioReport, ScenarioRow, SetupReadout, solve,
};
pub use view::{ScenarioSceneOptions, StageAnchor, scenario_scene};
