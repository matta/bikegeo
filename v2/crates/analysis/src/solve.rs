//! Rear-before-front scenario solver, deterministic status-tier ranking, and
//! null-free [`ScenarioReport`] assembly.
//!
//! Rear framesets are assembled and solved via [`bike::fit_rear`] before
//! expanding front cockpits via [`bike::sweep_cockpit`], so `HeightOutOfRange`
//! framesets emit a single miss row without multiplying across stems and
//! spacers, and `InRange` framesets solve their rear parallelogram once rather
//! than once per stem. Hard caps ([`MAX_CANDIDATE_FRAMESETS`],
//! [`MAX_CANDIDATE_SETUPS`]) bound memory on pathological scenarios.
//!
//! Rows sort first by [`RowStatus`] tier (`Reached` -> `HandsOutOfRange` ->
//! `RearLimit` -> `HeightOutOfRange`) so a miss never outranks a pass:
//! - Within `Reached` and `HandsOutOfRange`: `order_by`, then the complete
//!   11-part + active-joint identity key.
//! - Within `RearLimit`: `|angle_miss_deg|` ascending, then `order_by`, then
//!   the 11-part + active-joint identity key.
//! - Within `HeightOutOfRange`: `|height_miss_mm|` ascending, then the 8-part
//!   frameset identity key (never evaluating setup-only `order_by` axes).
//!
//! Active joint values are rounded to `1e-6` before identity tie-breaking so
//! solver floating-point noise never scrambles near-ties. Partitioned
//! `distinct_by` rows record `matching_setup_count` within the winning row's
//! own status tier (`1` for `HeightOutOfRange`).

use std::cmp::Ordering;
use std::collections::{BTreeMap, BTreeSet, HashMap};

use bike::{
    BikeError, BikeLoad, BrpAngle, CockpitParts, Deg, HandlingMetrics, IncompatibleParts,
    LoadState, LowerBore, LowerCupStandard, Mm, RearFitGoals, RearFitOutcome, RearFitStep,
    RearFramesetParts, SagPct, Steerer, assemble_rear_frameset, fit_rear, handling_metrics,
    place_on_ground, sweep_cockpit,
};
use data::{
    AssumedInput, BuildPartIds, Catalog, CatalogBottomBracket, CatalogFork, CatalogFrame,
    CatalogFrameSize, CatalogHandlebar, CatalogLowerCup, CatalogSaddle, CatalogSeatpost,
    CatalogStem, CatalogUpperHeadset, CatalogWheel, FieldOrigin, InputProvenance, Surveys,
};
use serde::{Deserialize, Serialize};

use crate::build::{
    Build, BuildSettings, FramesetBuild, FramesetPartIds, bb_spindle_height, frameset_configuration,
};
use crate::error::{AnalysisError, from_data_lookup};
use crate::grip_oval::{FIT_OVAL_TOLERANCE, GripOval};
use crate::scenario::{
    DistinctPolicy, FitTargetSpec, GripOvalSpec, MetricAxis, OrderKey, PartSlot, ResolvedFitTarget,
    RowStatus, Scenario, SortDirection, Vector2dMm,
};

/// Hard safety cap on enumerated candidate rear framesets (`frame x size x bb x cup x fork x wheels x post x saddle`).
pub const MAX_CANDIDATE_FRAMESETS: usize = 10_000;

/// Hard safety cap on enumerated candidate setups across compatible framesets and front cockpits.
pub const MAX_CANDIDATE_SETUPS: usize = 1_500_000;

/// Remaining adjustment margin to either end of a bounded prismatic joint in millimeters.
#[derive(Copy, Clone, Debug, PartialEq, Serialize, Deserialize)]
#[serde(deny_unknown_fields)]
pub struct JointMarginReadout {
    /// Distance remaining to the joint's minimum limit in millimeters.
    pub to_min_mm: f64,
    /// Distance remaining to the joint's maximum limit in millimeters.
    pub to_max_mm: f64,
    /// Minimum of `to_min_mm` and `to_max_mm` in millimeters.
    pub min_mm: f64,
}

/// Reachable dynamic BRP angular span at target height and remaining room from the reference angle.
#[derive(Copy, Clone, Debug, PartialEq, Serialize, Deserialize)]
#[serde(deny_unknown_fields)]
pub struct BrpReachReadout {
    /// Minimum reachable chart-convention BRP angle at target height in degrees.
    pub min_angle_deg: f64,
    /// Maximum reachable chart-convention BRP angle at target height in degrees.
    pub max_angle_deg: f64,
    /// Angular room from the reference angle forward/steeper to `max_angle_deg` in degrees.
    pub forward_room_deg: f64,
    /// Angular room from `min_angle_deg` rearward/slacker to the reference angle in degrees.
    pub rearward_room_deg: f64,
}

/// Dynamic setup coordinates, hand miss, and joint margins for a placed build row.
#[derive(Copy, Clone, Debug, PartialEq, Serialize, Deserialize)]
#[serde(deny_unknown_fields)]
pub struct SetupReadout {
    /// Dynamic spindle-relative placed BRP coordinates in millimeters.
    pub dynamic_brp: Vector2dMm,
    /// Dynamic crank spindle height above ground in millimeters.
    pub dynamic_bb_height_mm: f64,
    /// Dynamic hand-grip miss vector (`placed_grip - effective_target_grip`) in millimeters.
    pub grip_miss_mm: Vector2dMm,
    /// Normalized elliptical grip error radius when `settings.grip_oval` is present.
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub grip_oval_r: Option<f64>,
    /// Seatpost insertion depth margin to `[min_insertion, max_insertion]`.
    pub seat_insertion_margin: JointMarginReadout,
    /// Saddle rail clamp offset margin to hardware rail travel limits.
    pub rail_margin: JointMarginReadout,
    /// Stem spacer stack margin to `[0, max_spacers_mm]`.
    pub stem_spacers_margin: JointMarginReadout,
}

impl SetupReadout {
    /// Euclidean hand-grip miss distance (`hypot(x_mm, y_mm)`) in millimeters.
    #[must_use]
    pub fn grip_miss_distance_mm(&self) -> f64 {
        self.grip_miss_mm.x_mm.hypot(self.grip_miss_mm.y_mm)
    }
}

/// Leveled frameset chart-equivalent and handling geometry in one load state.
#[derive(Copy, Clone, Debug, PartialEq, Serialize, Deserialize)]
#[serde(deny_unknown_fields)]
pub struct HandlingReadout {
    /// Frame pitch relative to the horizontal ground (`+` nose-up) in degrees.
    pub pitch_deg: f64,
    /// Leveled head tube angle in geometry-chart convention in degrees.
    pub leveled_hta_deg: f64,
    /// Leveled seat tube angle in geometry-chart convention in degrees.
    pub leveled_sta_deg: f64,
    /// Horizontal wheelbase between rear and front axles in millimeters.
    pub wheelbase_mm: f64,
    /// Horizontal rear center from rear axle to BB shell in millimeters.
    pub rear_center_mm: f64,
    /// Vertical drop from rear axle down to BB shell center in millimeters.
    pub leveled_bb_drop_mm: f64,
    /// Crank spindle height above ground in millimeters.
    pub bb_height_mm: f64,
    /// Horizontal leveled frame reach from BB shell to head tube top in millimeters.
    pub leveled_reach_mm: f64,
    /// Vertical leveled frame stack from BB shell to head tube top in millimeters.
    pub leveled_stack_mm: f64,
    /// Mechanical steering trail on level ground in millimeters.
    pub trail_mm: f64,
    /// Horizontal effective top tube on level ground in millimeters.
    pub ett_mm: f64,
}

/// Candidate counts across each stage of the rear-before-front scenario solver.
#[derive(Copy, Clone, Debug, Default, PartialEq, Eq, Serialize, Deserialize)]
#[serde(deny_unknown_fields)]
pub struct FunnelCounts {
    /// Total candidate 8-part rear frameset combinations passing slot/maker/fork filters.
    pub candidate_framesets: usize,
    /// Rear framesets passing physical joint compatibility checks.
    pub compatible_framesets: usize,
    /// Setups classified as `Reached` prior to `status`/`bounds` filtering.
    pub reached_setups: usize,
    /// Setups classified as `HandsOutOfRange` prior to `status`/`bounds` filtering.
    pub hands_out_of_range_setups: usize,
    /// Clamped rear setups classified as `RearLimit` prior to `status`/`bounds` filtering.
    pub rear_limit_setups: usize,
    /// Framesets missing target BRP height at all bottom-bracket positions (not expanded over cockpits).
    pub height_out_of_range_framesets: usize,
    /// Total rows surviving `status` and `[bounds.*]` filters before `distinct_by` and `limit`.
    pub after_constraints: usize,
    /// Final rows returned in [`ScenarioReport::rows`] after `distinct_by` and `limit`.
    pub returned_rows: usize,
}

/// Structured details for one incompatible mechanical joint pair.
#[derive(Clone, Debug, PartialEq, Serialize, Deserialize)]
#[serde(tag = "kind", rename_all = "snake_case", deny_unknown_fields)]
pub enum IncompatibleDetails {
    /// Frame head tube lower bore does not accept the lower headset cup standard.
    LowerCupInBore {
        /// Frame's lower head tube bore standard.
        bore: String,
        /// Candidate lower headset cup standard.
        cup: String,
        /// Bore standard required by the candidate cup.
        required_bore: String,
    },
    /// Lower headset cup does not accept the fork steerer standard.
    SteererInLowerCup {
        /// Lower headset cup standard.
        cup: String,
        /// Fork steerer standard.
        steerer: String,
    },
    /// Frame and seatpost insertion intervals do not overlap.
    SeatpostInSeatTube {
        /// Frame minimum seatpost insertion in millimeters.
        frame_min_mm: f64,
        /// Frame maximum seatpost insertion in millimeters.
        frame_max_mm: f64,
        /// Seatpost minimum insertion in millimeters.
        post_min_mm: f64,
        /// Seatpost maximum insertion in millimeters.
        post_max_mm: f64,
    },
    /// Seatpost rail clamp length exceeds usable saddle rail length.
    ClampOnSaddleRails {
        /// Seatpost rail clamp footprint length in millimeters.
        clamp_length_mm: f64,
        /// Saddle usable rail travel span in millimeters.
        rail_length_mm: f64,
    },
}

/// Deduplicated physical mating incompatibility encountered between two candidate catalog items.
#[derive(Clone, Debug, PartialEq, Serialize, Deserialize)]
#[serde(deny_unknown_fields)]
pub struct IncompatiblePair {
    /// Kinematic joint name where mating failed.
    pub joint: String,
    /// Receiving/parent component slot.
    pub host_slot: PartSlot,
    /// Receiving/parent catalog identifier (including size label for per-size insertion bounds).
    pub host_item: String,
    /// Inserted/child component slot.
    pub inserted_slot: PartSlot,
    /// Inserted/child catalog identifier.
    pub inserted_item: String,
    /// Typed geometric or SHIS mismatch parameters.
    pub details: IncompatibleDetails,
}

/// One unverified (`assumed = true`) physical input underlying the active survey or returned rows.
#[derive(Clone, Debug, PartialEq, Serialize, Deserialize)]
#[serde(deny_unknown_fields)]
pub struct AssumedInputReadout {
    /// Enclosing catalog item or survey identifier.
    pub owner: String,
    /// TOML field name or dotted sub-field path within the owner.
    pub field: String,
    /// Assumed numeric value in the field's declared unit.
    pub value: f64,
    /// Explanation recorded on the `assumed = true` TOML value.
    pub note: String,
}

/// Status-tagged solver result row carrying only fields valid for its outcome tier (never JSON `null`).
#[derive(Clone, Debug, PartialEq, Serialize, Deserialize)]
#[serde(tag = "status", rename_all = "snake_case", deny_unknown_fields)]
pub enum ScenarioRow {
    /// Rear BRP reached and `HandGrip` landed inside the active `grip_oval` (or no oval was set).
    Reached {
        /// Deterministic row identifier (`build.build_key`) used for URL selection.
        row_key: String,
        /// Matching setup count within the `Reached` tier in this row's `distinct_by` partition.
        matching_setup_count: usize,
        /// Self-contained 11-part workshop build and static settings.
        build: Build,
        /// Reachable dynamic BRP arc span and rooms measured from target BRP angle.
        brp_reach: BrpReachReadout,
        /// Dynamic BRP, grip miss, oval radius, and joint margins.
        setup: SetupReadout,
        /// Unloaded static frameset handling metrics.
        static_handling: HandlingReadout,
        /// Seated dynamic frameset handling metrics.
        dynamic_handling: HandlingReadout,
    },
    /// Rear BRP reached, but `HandGrip` fell outside the active `grip_oval`.
    HandsOutOfRange {
        /// Deterministic row identifier (`build.build_key`) used for URL selection.
        row_key: String,
        /// Matching setup count within the `HandsOutOfRange` tier in this row's `distinct_by` partition.
        matching_setup_count: usize,
        /// Self-contained 11-part workshop build and static settings.
        build: Build,
        /// Reachable dynamic BRP arc span and rooms measured from target BRP angle.
        brp_reach: BrpReachReadout,
        /// Dynamic BRP, grip miss, oval radius, and joint margins.
        setup: SetupReadout,
        /// Unloaded static frameset handling metrics.
        static_handling: HandlingReadout,
        /// Seated dynamic frameset handling metrics.
        dynamic_handling: HandlingReadout,
    },
    /// Target BRP height was in range, but seatpost/saddle limits clamped the BRP angle.
    RearLimit {
        /// Deterministic row identifier (`build.build_key`) used for URL selection.
        row_key: String,
        /// Matching setup count within the `RearLimit` tier in this row's `distinct_by` partition.
        matching_setup_count: usize,
        /// Signed BRP-angle miss (`target_brp_angle - nearest_brp_angle`) in degrees.
        angle_miss_deg: f64,
        /// Self-contained 11-part clamped workshop build and static settings.
        build: Build,
        /// Reachable dynamic BRP arc span and rooms measured from clamped `placed_brp` angle.
        brp_reach: BrpReachReadout,
        /// Dynamic BRP, grip miss against effective target, optional oval radius, and joint margins.
        setup: SetupReadout,
        /// Unloaded static frameset handling metrics.
        static_handling: HandlingReadout,
        /// Seated dynamic frameset handling metrics.
        dynamic_handling: HandlingReadout,
    },
    /// Target BRP height fell outside the rear parallelogram at every bottom-bracket angle.
    HeightOutOfRange {
        /// Deterministic row identifier (`frameset.frameset_key`) used for URL selection.
        row_key: String,
        /// Always `1` because `HeightOutOfRange` emits once per frameset without cockpit expansion.
        matching_setup_count: usize,
        /// Signed radial BRP height miss nearest zero in millimeters.
        height_miss_mm: f64,
        /// Eight-part rear frameset at the BB angle minimizing `|height_miss_mm|`.
        frameset: FramesetBuild,
        /// Unloaded static frameset handling metrics at neutral configuration.
        static_handling: HandlingReadout,
        /// Seated dynamic frameset handling metrics at neutral configuration.
        dynamic_handling: HandlingReadout,
    },
}

impl ScenarioRow {
    /// Outcome status tier of this row.
    #[must_use]
    pub const fn status(&self) -> RowStatus {
        match self {
            Self::Reached { .. } => RowStatus::Reached,
            Self::HandsOutOfRange { .. } => RowStatus::HandsOutOfRange,
            Self::RearLimit { .. } => RowStatus::RearLimit,
            Self::HeightOutOfRange { .. } => RowStatus::HeightOutOfRange,
        }
    }

    /// Unique URL-safe key identifying this row (`build_key` or `frameset_key`).
    #[must_use]
    pub fn row_key(&self) -> &str {
        match self {
            Self::Reached { row_key, .. }
            | Self::HandsOutOfRange { row_key, .. }
            | Self::RearLimit { row_key, .. }
            | Self::HeightOutOfRange { row_key, .. } => row_key,
        }
    }

    /// Matching setup count within the winning row's own status tier in its partition.
    #[must_use]
    pub const fn matching_setup_count(&self) -> usize {
        match self {
            Self::Reached {
                matching_setup_count,
                ..
            }
            | Self::HandsOutOfRange {
                matching_setup_count,
                ..
            }
            | Self::RearLimit {
                matching_setup_count,
                ..
            }
            | Self::HeightOutOfRange {
                matching_setup_count,
                ..
            } => *matching_setup_count,
        }
    }

    /// Concrete 11-part build when this row is a setup (`Reached`, `HandsOutOfRange`, or `RearLimit`).
    #[must_use]
    pub const fn build(&self) -> Option<&Build> {
        match self {
            Self::Reached { build, .. }
            | Self::HandsOutOfRange { build, .. }
            | Self::RearLimit { build, .. } => Some(build),
            Self::HeightOutOfRange { .. } => None,
        }
    }

    /// Eight-part frameset build when this row is `HeightOutOfRange`.
    #[must_use]
    pub const fn frameset(&self) -> Option<&FramesetBuild> {
        match self {
            Self::HeightOutOfRange { frameset, .. } => Some(frameset),
            Self::Reached { .. } | Self::HandsOutOfRange { .. } | Self::RearLimit { .. } => None,
        }
    }

    /// Dynamic BRP reach readout when this row is a setup.
    #[must_use]
    pub const fn brp_reach(&self) -> Option<&BrpReachReadout> {
        match self {
            Self::Reached { brp_reach, .. }
            | Self::HandsOutOfRange { brp_reach, .. }
            | Self::RearLimit { brp_reach, .. } => Some(brp_reach),
            Self::HeightOutOfRange { .. } => None,
        }
    }

    /// Setup coordinates, grip miss, and joint margins when this row is a setup.
    #[must_use]
    pub const fn setup(&self) -> Option<&SetupReadout> {
        match self {
            Self::Reached { setup, .. }
            | Self::HandsOutOfRange { setup, .. }
            | Self::RearLimit { setup, .. } => Some(setup),
            Self::HeightOutOfRange { .. } => None,
        }
    }

    /// Static leveled frameset handling metrics.
    #[must_use]
    pub const fn static_handling(&self) -> &HandlingReadout {
        match self {
            Self::Reached {
                static_handling, ..
            }
            | Self::HandsOutOfRange {
                static_handling, ..
            }
            | Self::RearLimit {
                static_handling, ..
            }
            | Self::HeightOutOfRange {
                static_handling, ..
            } => static_handling,
        }
    }

    /// Dynamic leveled frameset handling metrics.
    #[must_use]
    pub const fn dynamic_handling(&self) -> &HandlingReadout {
        match self {
            Self::Reached {
                dynamic_handling, ..
            }
            | Self::HandsOutOfRange {
                dynamic_handling, ..
            }
            | Self::RearLimit {
                dynamic_handling, ..
            }
            | Self::HeightOutOfRange {
                dynamic_handling, ..
            } => dynamic_handling,
        }
    }

    /// Frame identifier for this row.
    #[must_use]
    pub fn frame_id(&self) -> &str {
        match self {
            Self::HeightOutOfRange { frameset, .. } => &frameset.frame_id,
            Self::Reached { build, .. }
            | Self::HandsOutOfRange { build, .. }
            | Self::RearLimit { build, .. } => &build.frame_id,
        }
    }

    /// Frame size label for this row.
    #[must_use]
    pub fn size(&self) -> &str {
        match self {
            Self::HeightOutOfRange { frameset, .. } => &frameset.size,
            Self::Reached { build, .. }
            | Self::HandsOutOfRange { build, .. }
            | Self::RearLimit { build, .. } => &build.size,
        }
    }

    /// Fork identifier for this row.
    #[must_use]
    pub fn fork_id(&self) -> &str {
        match self {
            Self::HeightOutOfRange { frameset, .. } => &frameset.fork_id,
            Self::Reached { build, .. }
            | Self::HandsOutOfRange { build, .. }
            | Self::RearLimit { build, .. } => &build.fork_id,
        }
    }

    /// Seatpost identifier for this row.
    #[must_use]
    pub fn seatpost_id(&self) -> &str {
        match self {
            Self::HeightOutOfRange { frameset, .. } => &frameset.seatpost_id,
            Self::Reached { build, .. }
            | Self::HandsOutOfRange { build, .. }
            | Self::RearLimit { build, .. } => &build.seatpost_id,
        }
    }
}

/// Complete JSON-serializable report returned by [`solve`], containing zero `null` fields.
#[derive(Clone, Debug, PartialEq, Serialize, Deserialize)]
#[serde(deny_unknown_fields)]
pub struct ScenarioReport {
    /// Echoed scenario specification that produced this report.
    pub scenario: Scenario,
    /// Resolved dynamic fit target coordinates and posture angles.
    pub fit_target: ResolvedFitTarget,
    /// Candidate enumeration and constraint filtering funnel counts.
    pub funnel: FunnelCounts,
    /// Ranked, optionally grouped and capped result rows.
    pub rows: Vec<ScenarioRow>,
    /// Deduplicated physical mating incompatibilities across candidate parts.
    pub incompatible: Vec<IncompatiblePair>,
    /// Deduplicated `assumed = true` inputs from the active survey and returned rows.
    pub assumed_inputs: Vec<AssumedInputReadout>,
}

/// Solves `scenario` over `catalog` and `surveys` using rear-before-front factoring.
///
/// Candidate slots, sizes, maker kinds, and fork kinds filter the catalog pools first;
/// `settings.fork_sag_pct` and `settings.eccentric_bb_step_deg` are checked only when
/// suspension forks or eccentric bottom brackets survive filtering (clause independence).
/// Rear framesets are assembled and solved via [`bike::fit_rear`] before expanding front
/// cockpits via [`bike::sweep_cockpit`], and `HeightOutOfRange` framesets emit one row
/// without expanding cockpit permutations.
///
/// # Errors
///
/// Returns [`AnalysisError::Validation`] if `scenario` fails validation against `catalog`
/// and `surveys` or lacks required `fork_sag_pct` / `eccentric_bb_step_deg` for matched
/// suspension forks / eccentric BBs; [`AnalysisError::CandidateCapExceeded`] if candidate
/// framesets or setups exceed [`MAX_CANDIDATE_FRAMESETS`] / [`MAX_CANDIDATE_SETUPS`]; or
/// [`AnalysisError::Bike`] / [`AnalysisError::Data`] on unexpected domain failures.
pub fn solve(
    catalog: &Catalog,
    surveys: &Surveys,
    scenario: &Scenario,
) -> Result<ScenarioReport, AnalysisError> {
    scenario.validate(catalog, surveys)?;
    let resolved_fit = scenario.resolve_fit_target(surveys)?;
    let target = resolved_fit.to_fit_target()?;
    let bar_heading = resolved_fit.bar_heading()?;
    let top_pitch = resolved_fit.saddle_top_pitch()?;
    let spacer_step = Mm::try_new(scenario.settings.spacer_step_mm)?;
    let max_spacers = Mm::try_new(scenario.settings.max_spacers_mm)?;
    let grip_oval = scenario
        .settings
        .grip_oval
        .map(GripOvalSpec::to_grip_oval)
        .transpose()?;

    let pools = FilteredPools::from_catalog(catalog, scenario);

    let ebb_step = scenario
        .settings
        .eccentric_bb_step_deg
        .map(Deg::try_new)
        .transpose()?;

    let expected_framesets = pools.frameset_count();
    if expected_framesets.is_none_or(|n| n > MAX_CANDIDATE_FRAMESETS) {
        return Err(AnalysisError::CandidateCapExceeded {
            kind: "framesets",
            count: expected_framesets.unwrap_or(usize::MAX),
            cap: MAX_CANDIDATE_FRAMESETS,
        });
    }

    let mut funnel = FunnelCounts::default();
    let mut incompatible_map: BTreeMap<IncompatKey, IncompatiblePair> = BTreeMap::new();
    let mut total_setups = 0usize;
    let mut steps_arena: Vec<EvaluatedStep> = Vec::new();
    let mut height_misses_arena: Vec<CompactHeightMiss> = Vec::new();
    let mut collector = CandidateCollector::new(scenario.distinct_by);

    for (frame_size_idx, &(frame, frame_size)) in pools.frame_sizes.iter().enumerate() {
        for (bb_idx, &bb) in pools.bottom_brackets.iter().enumerate() {
            for (lower_cup_idx, &lower_cup) in pools.lower_cups.iter().enumerate() {
                for (fork_idx, &fork) in pools.forks.iter().enumerate() {
                    let (fork_sag_pct_val, fork_sag) = match fork.spec().travel() {
                        Some(_) => {
                            let pct = scenario.settings.fork_sag_pct.ok_or_else(|| {
                                AnalysisError::Validation(
                                    "settings.fork_sag_pct is required for suspension fork".into(),
                                )
                            })?;
                            (Some(pct), Some(SagPct::new(pct)?))
                        }
                        None => (None, None),
                    };

                    for (rear_wheel_idx, &rear_wheel) in pools.rear_wheels.iter().enumerate() {
                        for (front_wheel_idx, &front_wheel) in pools.front_wheels.iter().enumerate()
                        {
                            for (seatpost_idx, &seatpost) in pools.seatposts.iter().enumerate() {
                                for (saddle_idx, &saddle) in pools.saddles.iter().enumerate() {
                                    funnel.candidate_framesets += 1;

                                    let rear_parts = RearFramesetParts {
                                        frame: frame_size.spec(),
                                        bottom_bracket: bb.spec(),
                                        lower_cup: lower_cup.spec(),
                                        fork: fork.spec(),
                                        rear_wheel: rear_wheel.spec(),
                                        front_wheel: front_wheel.spec(),
                                        seatpost: seatpost.spec(),
                                        saddle: saddle.spec(),
                                    };
                                    let rear_assembled =
                                        match assemble_rear_frameset(&rear_parts, fork_sag) {
                                            Ok(assembled) => assembled,
                                            Err(bike::BikeError::IncompatibleParts(inc)) => {
                                                record_incompatibility(
                                                    &mut incompatible_map,
                                                    inc,
                                                    &frame.id,
                                                    &frame_size.label,
                                                    &lower_cup.id,
                                                    &fork.id,
                                                    &seatpost.id,
                                                    &saddle.id,
                                                );
                                                continue;
                                            }
                                            Err(other) => return Err(AnalysisError::Bike(other)),
                                        };
                                    funnel.compatible_framesets += 1;

                                    let rear_idx = RearPoolIdx {
                                        frame_size: frame_size_idx,
                                        bb: bb_idx,
                                        lower_cup: lower_cup_idx,
                                        fork: fork_idx,
                                        rear_wheel: rear_wheel_idx,
                                        front_wheel: front_wheel_idx,
                                        seatpost: seatpost_idx,
                                        saddle: saddle_idx,
                                    };

                                    let dyn_rail_pitch =
                                        saddle.spec().rail_pitch_for_top_pitch(top_pitch)?;
                                    let rear_goals = RearFitGoals {
                                        load_state: LoadState::Dynamic,
                                        target_brp: target.brp,
                                        rail_pitch: dyn_rail_pitch,
                                        eccentric_bb_step: if bb.spec().is_eccentric() {
                                            ebb_step
                                        } else {
                                            None
                                        },
                                    };

                                    match fit_rear(
                                        &rear_assembled.tree,
                                        &rear_assembled.dynamic_load,
                                        &rear_goals,
                                    )? {
                                        RearFitOutcome::BrpHeightOutOfRange {
                                            miss,
                                            best_bb_angle,
                                        } => {
                                            funnel.height_out_of_range_framesets += 1;
                                            let (static_handling, dynamic_handling) =
                                                compute_frameset_handling(
                                                    &rear_assembled.tree,
                                                    &rear_assembled.dynamic_load,
                                                    best_bb_angle,
                                                )?;
                                            let miss_entry = CompactHeightMiss {
                                                rear_idx,
                                                fork_sag_pct_val,
                                                best_bb_angle_deg: best_bb_angle.map(Deg::value),
                                                height_miss_mm: normalize_zero(miss.value()),
                                                static_handling,
                                                dynamic_handling,
                                            };
                                            if height_miss_matches_constraints(
                                                &miss_entry,
                                                scenario,
                                            ) {
                                                funnel.after_constraints += 1;
                                                let miss_idx = height_misses_arena.len();
                                                height_misses_arena.push(miss_entry);
                                                let cmp_ctx = CompareCtx {
                                                    pools: &pools,
                                                    steps: &steps_arena,
                                                    height_misses: &height_misses_arena,
                                                    order_by: &scenario.order_by,
                                                };
                                                collector.push(
                                                    CompactCandidate::HeightOutOfRange(miss_idx),
                                                    rear_idx,
                                                    scenario.distinct_by,
                                                    &cmp_ctx,
                                                );
                                            }
                                        }
                                        RearFitOutcome::Reachable { steps } => {
                                            let step_items: Vec<(Option<Deg>, RearFitStep)> =
                                                steps.into_iter().map(|s| (None, s)).collect();
                                            expand_front_cockpit(
                                                &pools,
                                                &rear_assembled,
                                                rear_idx,
                                                fork_sag_pct_val,
                                                dyn_rail_pitch,
                                                &step_items,
                                                CockpitTargets {
                                                    resolved_fit,
                                                    target,
                                                    bar_heading,
                                                    spacer_step,
                                                    max_spacers,
                                                    grip_oval,
                                                },
                                                scenario,
                                                &mut funnel,
                                                &mut total_setups,
                                                &mut steps_arena,
                                                &height_misses_arena,
                                                &mut collector,
                                            )?;
                                        }
                                        RearFitOutcome::RearLimit { clamped_steps, .. } => {
                                            let step_items: Vec<(Option<Deg>, RearFitStep)> =
                                                clamped_steps
                                                    .into_iter()
                                                    .map(|c| (Some(c.angle_miss), c.step))
                                                    .collect();
                                            expand_front_cockpit(
                                                &pools,
                                                &rear_assembled,
                                                rear_idx,
                                                fork_sag_pct_val,
                                                dyn_rail_pitch,
                                                &step_items,
                                                CockpitTargets {
                                                    resolved_fit,
                                                    target,
                                                    bar_heading,
                                                    spacer_step,
                                                    max_spacers,
                                                    grip_oval,
                                                },
                                                scenario,
                                                &mut funnel,
                                                &mut total_setups,
                                                &mut steps_arena,
                                                &height_misses_arena,
                                                &mut collector,
                                            )?;
                                        }
                                    }
                                }
                            }
                        }
                    }
                }
            }
        }
    }

    let cmp_ctx = CompareCtx {
        pools: &pools,
        steps: &steps_arena,
        height_misses: &height_misses_arena,
        order_by: &scenario.order_by,
    };
    let rows = collector.finish(scenario.limit, &cmp_ctx);
    funnel.returned_rows = rows.len();

    let incompatible: Vec<IncompatiblePair> = incompatible_map.into_values().collect();
    let assumed_inputs = collect_assumed_inputs(catalog, surveys, scenario, &rows)?;

    // Ensure consistent row_key invariant across variants.
    for row in &rows {
        let expected_key = match row {
            ScenarioRow::HeightOutOfRange { frameset, .. } => frameset.frameset_key.as_str(),
            ScenarioRow::Reached { build, .. }
            | ScenarioRow::HandsOutOfRange { build, .. }
            | ScenarioRow::RearLimit { build, .. } => build.build_key.as_str(),
        };
        debug_assert_eq!(row.row_key(), expected_key);
    }

    Ok(ScenarioReport {
        scenario: scenario.clone(),
        fit_target: resolved_fit,
        funnel,
        rows,
        incompatible,
        assumed_inputs,
    })
}

#[derive(Copy, Clone, Debug, PartialEq, Eq)]
struct RearPoolIdx {
    frame_size: usize,
    bb: usize,
    lower_cup: usize,
    fork: usize,
    rear_wheel: usize,
    front_wheel: usize,
    seatpost: usize,
    saddle: usize,
}

/// Rear-step invariants shared across every front cockpit setup for one `(frameset, bb_angle)`.
struct EvaluatedStep {
    rear_idx: RearPoolIdx,
    fork_sag_pct_val: Option<f64>,
    angle_miss_deg: Option<f64>,
    bb_angle_deg: Option<f64>,
    seatpost_insertion_mm: f64,
    saddle_rail_offset_mm: f64,
    static_rail_pitch_deg: f64,
    static_bar_heading_deg: f64,
    dynamic_brp: Vector2dMm,
    dynamic_bb_height_mm: f64,
    seat_insertion_margin: JointMarginReadout,
    rail_margin: JointMarginReadout,
    brp_reach: BrpReachReadout,
    static_handling: HandlingReadout,
    dynamic_handling: HandlingReadout,
}

/// Zero-allocation setup candidate retained during ranking before materializing [`Build`].
#[derive(Copy, Clone)]
struct CompactSetup {
    status: RowStatus,
    step_idx: usize,
    upper_headset_idx: usize,
    stem_idx: usize,
    handlebar_idx: usize,
    stem_spacers_mm: f64,
    stem_spacers_margin: JointMarginReadout,
    grip_miss_mm: Vector2dMm,
    grip_oval_r: Option<f64>,
}

impl CompactSetup {
    fn grip_miss_distance_mm(&self) -> f64 {
        self.grip_miss_mm.x_mm.hypot(self.grip_miss_mm.y_mm)
    }
}

/// Zero-allocation `HeightOutOfRange` candidate retained during ranking before materializing [`FramesetBuild`].
#[derive(Copy, Clone)]
struct CompactHeightMiss {
    rear_idx: RearPoolIdx,
    fork_sag_pct_val: Option<f64>,
    best_bb_angle_deg: Option<f64>,
    height_miss_mm: f64,
    static_handling: HandlingReadout,
    dynamic_handling: HandlingReadout,
}

#[derive(Copy, Clone)]
enum CompactCandidate {
    Setup(CompactSetup),
    HeightOutOfRange(usize),
}

impl CompactCandidate {
    const fn status(self) -> RowStatus {
        match self {
            Self::Setup(s) => s.status,
            Self::HeightOutOfRange(_) => RowStatus::HeightOutOfRange,
        }
    }
}

#[derive(Copy, Clone, Debug, PartialEq, Eq, Hash)]
enum PartitionId {
    FrameSize(usize),
    WithFork(usize, usize),
    WithSeatpost(usize, usize),
}

impl PartitionId {
    const fn from_rear(rear: RearPoolIdx, policy: DistinctPolicy) -> Option<Self> {
        match policy {
            DistinctPolicy::AllSetups => None,
            DistinctPolicy::PerFrameSize => Some(Self::FrameSize(rear.frame_size)),
            DistinctPolicy::PerFrameSizeAndFork => Some(Self::WithFork(rear.frame_size, rear.fork)),
            DistinctPolicy::PerFrameSizeAndSeatpost => {
                Some(Self::WithSeatpost(rear.frame_size, rear.seatpost))
            }
        }
    }
}

const fn status_tier_index(status: RowStatus) -> usize {
    match status {
        RowStatus::Reached => 0,
        RowStatus::HandsOutOfRange => 1,
        RowStatus::RearLimit => 2,
        RowStatus::HeightOutOfRange => 3,
    }
}

struct PartitionEntry {
    best: CompactCandidate,
    tier_counts: [usize; 4],
}

enum CandidateCollector {
    All(Vec<CompactCandidate>),
    Grouped(HashMap<PartitionId, PartitionEntry>),
}

impl CandidateCollector {
    fn new(policy: DistinctPolicy) -> Self {
        if policy == DistinctPolicy::AllSetups {
            Self::All(Vec::new())
        } else {
            Self::Grouped(HashMap::new())
        }
    }

    fn push(
        &mut self,
        candidate: CompactCandidate,
        rear_idx: RearPoolIdx,
        policy: DistinctPolicy,
        ctx: &CompareCtx<'_>,
    ) {
        match self {
            Self::All(items) => items.push(candidate),
            Self::Grouped(map) => {
                let Some(part_id) = PartitionId::from_rear(rear_idx, policy) else {
                    return;
                };
                let tier = status_tier_index(candidate.status());
                match map.entry(part_id) {
                    std::collections::hash_map::Entry::Vacant(slot) => {
                        let mut tier_counts = [0usize; 4];
                        tier_counts[tier] = 1;
                        slot.insert(PartitionEntry {
                            best: candidate,
                            tier_counts,
                        });
                    }
                    std::collections::hash_map::Entry::Occupied(mut slot) => {
                        let entry = slot.get_mut();
                        entry.tier_counts[tier] += 1;
                        if compare_compact(candidate, entry.best, ctx) == Ordering::Less {
                            entry.best = candidate;
                        }
                    }
                }
            }
        }
    }

    fn finish(self, limit: Option<usize>, ctx: &CompareCtx<'_>) -> Vec<ScenarioRow> {
        match self {
            Self::All(mut items) => {
                if let Some(max_rows) = limit {
                    if max_rows == 0 {
                        items.clear();
                    } else if max_rows < items.len() {
                        items.select_nth_unstable_by(max_rows, |a, b| compare_compact(*a, *b, ctx));
                        items.truncate(max_rows);
                        items.sort_by(|a, b| compare_compact(*a, *b, ctx));
                    } else {
                        items.sort_by(|a, b| compare_compact(*a, *b, ctx));
                    }
                } else {
                    items.sort_by(|a, b| compare_compact(*a, *b, ctx));
                }
                items
                    .into_iter()
                    .map(|cand| materialize_row(cand, 1, ctx))
                    .collect()
            }
            Self::Grouped(map) => {
                let mut winners: Vec<(CompactCandidate, usize)> = map
                    .into_values()
                    .map(|entry| {
                        let count = if entry.best.status() == RowStatus::HeightOutOfRange {
                            1
                        } else {
                            entry.tier_counts[status_tier_index(entry.best.status())]
                        };
                        (entry.best, count)
                    })
                    .collect();
                winners.sort_by(|a, b| compare_compact(a.0, b.0, ctx));
                if let Some(max_rows) = limit {
                    winners.truncate(max_rows);
                }
                winners
                    .into_iter()
                    .map(|(cand, count)| materialize_row(cand, count, ctx))
                    .collect()
            }
        }
    }
}

struct CompareCtx<'a> {
    pools: &'a FilteredPools<'a>,
    steps: &'a [EvaluatedStep],
    height_misses: &'a [CompactHeightMiss],
    order_by: &'a [OrderKey],
}

struct FilteredPools<'a> {
    frame_sizes: Vec<(&'a CatalogFrame, &'a CatalogFrameSize)>,
    bottom_brackets: Vec<&'a CatalogBottomBracket>,
    lower_cups: Vec<&'a CatalogLowerCup>,
    upper_headsets: Vec<&'a CatalogUpperHeadset>,
    forks: Vec<&'a CatalogFork>,
    rear_wheels: Vec<&'a CatalogWheel>,
    front_wheels: Vec<&'a CatalogWheel>,
    seatposts: Vec<&'a CatalogSeatpost>,
    saddles: Vec<&'a CatalogSaddle>,
    stems: Vec<&'a CatalogStem>,
    handlebars: Vec<&'a CatalogHandlebar>,
}

impl<'a> FilteredPools<'a> {
    fn from_catalog(catalog: &'a Catalog, scenario: &Scenario) -> Self {
        let mut frame_sizes = Vec::new();
        for frame in catalog.frames() {
            if !scenario.matches_slot(PartSlot::Frame, &frame.id, frame.maker.kind()) {
                continue;
            }
            for size in frame.sizes() {
                if scenario
                    .frame_sizes
                    .as_ref()
                    .is_none_or(|filter| filter.matches(&size.label))
                {
                    frame_sizes.push((frame, size));
                }
            }
        }

        let bottom_brackets = catalog
            .bottom_brackets()
            .iter()
            .filter(|bb| scenario.matches_slot(PartSlot::BottomBracket, &bb.id, bb.maker.kind()))
            .collect();
        let lower_cups = catalog
            .lower_cups()
            .iter()
            .filter(|cup| {
                scenario.matches_slot(PartSlot::LowerHeadsetCup, &cup.id, cup.maker.kind())
            })
            .collect();
        let upper_headsets = catalog
            .upper_headsets()
            .iter()
            .filter(|uh| scenario.matches_slot(PartSlot::UpperHeadset, &uh.id, uh.maker.kind()))
            .collect();
        let forks = catalog
            .forks()
            .iter()
            .filter(|fork| scenario.matches_fork(fork))
            .collect();
        let rear_wheels = catalog
            .wheels()
            .iter()
            .filter(|w| scenario.matches_slot(PartSlot::RearWheel, &w.id, w.maker.kind()))
            .collect();
        let front_wheels = catalog
            .wheels()
            .iter()
            .filter(|w| scenario.matches_slot(PartSlot::FrontWheel, &w.id, w.maker.kind()))
            .collect();
        let seatposts = catalog
            .seatposts()
            .iter()
            .filter(|p| scenario.matches_slot(PartSlot::Seatpost, &p.id, p.maker.kind()))
            .collect();
        let saddles = catalog
            .saddles()
            .iter()
            .filter(|s| scenario.matches_slot(PartSlot::Saddle, &s.id, s.maker.kind()))
            .collect();
        let stems = catalog
            .stems()
            .iter()
            .filter(|s| scenario.matches_slot(PartSlot::Stem, &s.id, s.maker.kind()))
            .collect();
        let handlebars = catalog
            .handlebars()
            .iter()
            .filter(|h| scenario.matches_slot(PartSlot::Handlebar, &h.id, h.maker.kind()))
            .collect();

        Self {
            frame_sizes,
            bottom_brackets,
            lower_cups,
            upper_headsets,
            forks,
            rear_wheels,
            front_wheels,
            seatposts,
            saddles,
            stems,
            handlebars,
        }
    }

    fn frameset_count(&self) -> Option<usize> {
        [
            self.frame_sizes.len(),
            self.bottom_brackets.len(),
            self.lower_cups.len(),
            self.forks.len(),
            self.rear_wheels.len(),
            self.front_wheels.len(),
            self.seatposts.len(),
            self.saddles.len(),
        ]
        .into_iter()
        .try_fold(1usize, usize::checked_mul)
    }
}

#[derive(Copy, Clone)]
struct CockpitTargets {
    resolved_fit: ResolvedFitTarget,
    target: bike::FitTarget,
    bar_heading: bike::Heading<bike::World>,
    spacer_step: Mm,
    max_spacers: Mm,
    grip_oval: Option<GripOval>,
}

#[expect(
    clippy::too_many_arguments,
    reason = "internal solver expansion passing precomputed rear frameset state"
)]
fn expand_front_cockpit(
    pools: &FilteredPools<'_>,
    rear_assembled: &bike::AssembledBike,
    rear_idx: RearPoolIdx,
    fork_sag_pct_val: Option<f64>,
    dyn_rail_pitch: Deg,
    steps: &[(Option<Deg>, RearFitStep)],
    targets: CockpitTargets,
    scenario: &Scenario,
    funnel: &mut FunnelCounts,
    total_setups: &mut usize,
    steps_arena: &mut Vec<EvaluatedStep>,
    height_misses_arena: &[CompactHeightMiss],
    collector: &mut CandidateCollector,
) -> Result<(), AnalysisError> {
    // Precompute static & dynamic handling metrics and BRP reach once per rear step (BB angle),
    // because front cockpit choice and saddle/bar clamp angles never alter wheel contact leveling.
    let step_start_idx = steps_arena.len();
    for (angle_miss, step) in steps {
        let (static_handling, dynamic_handling) = compute_frameset_handling(
            &rear_assembled.tree,
            &rear_assembled.dynamic_load,
            step.bb_angle,
        )?;
        let pitch_delta = Deg::try_new(static_handling.pitch_deg - dynamic_handling.pitch_deg)?;
        let static_rail_pitch_deg =
            normalize_zero(dyn_rail_pitch.checked_add(pitch_delta)?.wrapped().value());
        let static_bar_heading_deg = normalize_zero(
            targets
                .bar_heading
                .deg()
                .checked_add(pitch_delta)?
                .wrapped()
                .value(),
        );
        let reference = match angle_miss {
            Some(_) => BrpReferenceAngle::PlacedBrp,
            None => BrpReferenceAngle::Target(targets.resolved_fit.brp_angle_deg),
        };
        let brp_reach = build_brp_reach_readout(step, reference)?;
        steps_arena.push(EvaluatedStep {
            rear_idx,
            fork_sag_pct_val,
            angle_miss_deg: angle_miss.map(|d| normalize_zero(d.value())),
            bb_angle_deg: step.bb_angle.map(Deg::value),
            seatpost_insertion_mm: step.seat_insertion.value(),
            saddle_rail_offset_mm: step.rail_offset.value(),
            static_rail_pitch_deg,
            static_bar_heading_deg,
            dynamic_brp: Vector2dMm {
                x_mm: normalize_zero(step.placed_brp_offset.dx().value()),
                y_mm: normalize_zero(step.placed_brp_offset.dy().value()),
            },
            dynamic_bb_height_mm: normalize_zero(step.bb_spindle_height.value()),
            seat_insertion_margin: margin_readout(step.insertion_margin),
            rail_margin: margin_readout(step.rail_margin),
            brp_reach,
            static_handling,
            dynamic_handling,
        });
    }

    let cmp_ctx = CompareCtx {
        pools,
        steps: steps_arena,
        height_misses: height_misses_arena,
        order_by: &scenario.order_by,
    };

    for (upper_headset_idx, &upper_headset) in pools.upper_headsets.iter().enumerate() {
        for (stem_idx, &stem) in pools.stems.iter().enumerate() {
            let stem_length_mm = stem.spec().length().value();
            let stem_angle_deg = stem.spec().angle().value();
            for (handlebar_idx, &handlebar) in pools.handlebars.iter().enumerate() {
                let cockpit = CockpitParts {
                    upper_headset: upper_headset.spec(),
                    stem: stem.spec(),
                    handlebar: handlebar.spec(),
                };
                for (offset, (angle_miss, rear_step)) in steps.iter().enumerate() {
                    let step_idx = step_start_idx + offset;
                    let eval_step = &steps_arena[step_idx];
                    let sweep = sweep_cockpit(
                        rear_step,
                        &cockpit,
                        targets.max_spacers,
                        targets.target.hands,
                        targets.bar_heading,
                        targets.spacer_step,
                    )?;
                    for spacer_step in sweep.iter() {
                        let grip_oval_r = targets
                            .grip_oval
                            .map(|oval| oval.normalized_error(spacer_step.grip_error))
                            .transpose()?;

                        let status = if angle_miss.is_some() {
                            funnel.rear_limit_setups += 1;
                            RowStatus::RearLimit
                        } else if grip_oval_r.is_none_or(|r| r <= 1.0 + FIT_OVAL_TOLERANCE) {
                            funnel.reached_setups += 1;
                            RowStatus::Reached
                        } else {
                            funnel.hands_out_of_range_setups += 1;
                            RowStatus::HandsOutOfRange
                        };

                        *total_setups += 1;
                        if *total_setups > MAX_CANDIDATE_SETUPS {
                            return Err(AnalysisError::CandidateCapExceeded {
                                kind: "setups",
                                count: *total_setups,
                                cap: MAX_CANDIDATE_SETUPS,
                            });
                        }

                        if scenario
                            .status
                            .as_ref()
                            .is_some_and(|allowed| !allowed.contains(&status))
                        {
                            continue;
                        }

                        let candidate = CompactSetup {
                            status,
                            step_idx,
                            upper_headset_idx,
                            stem_idx,
                            handlebar_idx,
                            stem_spacers_mm: spacer_step.stem_spacers.value(),
                            stem_spacers_margin: margin_readout(spacer_step.spacer_margin),
                            grip_miss_mm: Vector2dMm {
                                x_mm: normalize_zero(spacer_step.grip_error.dx().value()),
                                y_mm: normalize_zero(spacer_step.grip_error.dy().value()),
                            },
                            grip_oval_r: grip_oval_r.map(normalize_zero),
                        };

                        if !scenario.bounds.is_empty()
                            && !bounds_match_compact_setup(
                                &scenario.bounds,
                                &candidate,
                                eval_step,
                                stem_length_mm,
                                stem_angle_deg,
                            )
                        {
                            continue;
                        }

                        funnel.after_constraints += 1;
                        collector.push(
                            CompactCandidate::Setup(candidate),
                            rear_idx,
                            scenario.distinct_by,
                            &cmp_ctx,
                        );
                    }
                }
            }
        }
    }

    Ok(())
}

fn compute_frameset_handling(
    tree: &bike::Tree<bike::FeatureKind>,
    dynamic_load: &BikeLoad,
    bb_angle: Option<Deg>,
) -> Result<(HandlingReadout, HandlingReadout), AnalysisError> {
    let cfg = frameset_configuration(tree, bb_angle)?;
    let static_placed = place_on_ground(tree, &cfg, &BikeLoad::Static)?;
    let dynamic_placed = place_on_ground(tree, &cfg, dynamic_load)?;
    let static_metrics = handling_metrics(&static_placed)?;
    let dynamic_metrics = handling_metrics(&dynamic_placed)?;
    let static_bb_h = bb_spindle_height(&static_placed)?;
    let dynamic_bb_h = bb_spindle_height(&dynamic_placed)?;
    Ok((
        handling_readout(&static_metrics, static_bb_h),
        handling_readout(&dynamic_metrics, dynamic_bb_h),
    ))
}

fn handling_readout(m: &HandlingMetrics, bb_height: Mm) -> HandlingReadout {
    HandlingReadout {
        pitch_deg: normalize_zero(m.pitch.value()),
        leveled_hta_deg: normalize_zero(m.leveled_hta.value()),
        leveled_sta_deg: normalize_zero(m.leveled_sta.value()),
        wheelbase_mm: normalize_zero(m.wheelbase.value()),
        rear_center_mm: normalize_zero(m.rear_center.value()),
        leveled_bb_drop_mm: normalize_zero(m.leveled_bb_drop.value()),
        bb_height_mm: normalize_zero(bb_height.value()),
        leveled_reach_mm: normalize_zero(m.leveled_reach.value()),
        leveled_stack_mm: normalize_zero(m.leveled_stack.value()),
        trail_mm: normalize_zero(m.trail.value()),
        ett_mm: normalize_zero(m.ett.value()),
    }
}

#[derive(Copy, Clone, Debug)]
enum BrpReferenceAngle {
    Target(f64),
    PlacedBrp,
}

fn build_brp_reach_readout(
    step: &RearFitStep,
    reference: BrpReferenceAngle,
) -> Result<BrpReachReadout, AnalysisError> {
    let min_angle_deg = normalize_zero(step.min_brp_angle.value());
    let max_angle_deg = normalize_zero(step.max_brp_angle.value());
    let raw_ref = match reference {
        BrpReferenceAngle::PlacedBrp => {
            let heading = step.placed_brp_offset.heading().ok_or_else(|| {
                AnalysisError::Bike(BikeError::InvalidInput(
                    "placed BRP coincides with crank spindle".into(),
                ))
            })?;
            BrpAngle::from_ccw_heading(heading.deg()).value()
        }
        BrpReferenceAngle::Target(target_brp_angle_deg) => target_brp_angle_deg,
    };
    let mid = (min_angle_deg + max_angle_deg) / 2.0;
    let ref_deg = mid + Deg::try_new(raw_ref - mid)?.wrapped().value();
    Ok(BrpReachReadout {
        min_angle_deg,
        max_angle_deg,
        forward_room_deg: normalize_zero(max_angle_deg - ref_deg),
        rearward_room_deg: normalize_zero(ref_deg - min_angle_deg),
    })
}

fn margin_readout((to_min, to_max): (Mm, Mm)) -> JointMarginReadout {
    let to_min_mm = normalize_zero(to_min.value());
    let to_max_mm = normalize_zero(to_max.value());
    JointMarginReadout {
        to_min_mm,
        to_max_mm,
        min_mm: normalize_zero(to_min_mm.min(to_max_mm)),
    }
}

fn compact_setup_metric_value(
    setup: &CompactSetup,
    step: &EvaluatedStep,
    stem_length_mm: f64,
    stem_angle_deg: f64,
    axis: MetricAxis,
) -> Option<f64> {
    match axis {
        MetricAxis::StemLengthMm => Some(stem_length_mm),
        MetricAxis::StemAngleDeg => Some(stem_angle_deg),
        MetricAxis::SpacersMm => Some(setup.stem_spacers_mm),
        MetricAxis::SeatInsertionMarginMm => Some(step.seat_insertion_margin.min_mm),
        MetricAxis::RailMarginMm => Some(step.rail_margin.min_mm),
        MetricAxis::GripOvalR => setup.grip_oval_r,
        MetricAxis::GripMissDistanceMm => Some(setup.grip_miss_distance_mm()),
        MetricAxis::BrpForwardRoomDeg => Some(step.brp_reach.forward_room_deg),
        MetricAxis::BrpRearwardRoomDeg => Some(step.brp_reach.rearward_room_deg),
        MetricAxis::DynamicTrailMm => Some(step.dynamic_handling.trail_mm),
        MetricAxis::DynamicBbHeightMm => Some(step.dynamic_handling.bb_height_mm),
        MetricAxis::DynamicHeadTubeAngleDeg => Some(step.dynamic_handling.leveled_hta_deg),
        MetricAxis::DynamicEffectiveTopTubeMm => Some(step.dynamic_handling.ett_mm),
    }
}

fn bounds_match_compact_setup(
    bounds: &BTreeMap<MetricAxis, crate::scenario::NumericBounds>,
    setup: &CompactSetup,
    step: &EvaluatedStep,
    stem_length_mm: f64,
    stem_angle_deg: f64,
) -> bool {
    bounds.iter().all(|(&axis, &limit)| {
        compact_setup_metric_value(setup, step, stem_length_mm, stem_angle_deg, axis)
            .is_some_and(|val| limit.contains(val))
    })
}

fn height_miss_metric_value(miss: &CompactHeightMiss, axis: MetricAxis) -> Option<f64> {
    match axis {
        MetricAxis::DynamicTrailMm => Some(miss.dynamic_handling.trail_mm),
        MetricAxis::DynamicBbHeightMm => Some(miss.dynamic_handling.bb_height_mm),
        MetricAxis::DynamicHeadTubeAngleDeg => Some(miss.dynamic_handling.leveled_hta_deg),
        MetricAxis::DynamicEffectiveTopTubeMm => Some(miss.dynamic_handling.ett_mm),
        _ => None,
    }
}

fn height_miss_matches_constraints(miss: &CompactHeightMiss, scenario: &Scenario) -> bool {
    if let Some(allowed) = &scenario.status
        && !allowed.contains(&RowStatus::HeightOutOfRange)
    {
        return false;
    }
    scenario.bounds.iter().all(|(&axis, &limit)| {
        height_miss_metric_value(miss, axis).is_some_and(|val| limit.contains(val))
    })
}

fn compare_compact(a: CompactCandidate, b: CompactCandidate, ctx: &CompareCtx<'_>) -> Ordering {
    let tier_cmp = a.status().cmp(&b.status());
    if tier_cmp != Ordering::Equal {
        return tier_cmp;
    }

    match (a, b) {
        (CompactCandidate::Setup(sa), CompactCandidate::Setup(sb)) => {
            let step_a = &ctx.steps[sa.step_idx];
            let step_b = &ctx.steps[sb.step_idx];
            let angle_cmp = if sa.status == RowStatus::RearLimit {
                let ma = step_a.angle_miss_deg.unwrap_or(0.0);
                let mb = step_b.angle_miss_deg.unwrap_or(0.0);
                ma.abs().total_cmp(&mb.abs())
            } else {
                Ordering::Equal
            };
            angle_cmp
                .then_with(|| compare_compact_order_keys(&sa, step_a, &sb, step_b, ctx))
                .then_with(|| compare_compact_setup_identity(&sa, step_a, &sb, step_b, ctx))
        }
        (CompactCandidate::HeightOutOfRange(ha), CompactCandidate::HeightOutOfRange(hb)) => {
            let ma = &ctx.height_misses[ha];
            let mb = &ctx.height_misses[hb];
            ma.height_miss_mm
                .abs()
                .total_cmp(&mb.height_miss_mm.abs())
                .then_with(|| compare_compact_frameset_identity(ma, mb, ctx))
        }
        _ => Ordering::Equal,
    }
}

fn compare_compact_order_keys(
    sa: &CompactSetup,
    step_a: &EvaluatedStep,
    sb: &CompactSetup,
    step_b: &EvaluatedStep,
    ctx: &CompareCtx<'_>,
) -> Ordering {
    let stem_a = ctx.pools.stems[sa.stem_idx].spec();
    let stem_b = ctx.pools.stems[sb.stem_idx].spec();
    let len_a = stem_a.length().value();
    let ang_a = stem_a.angle().value();
    let len_b = stem_b.length().value();
    let ang_b = stem_b.angle().value();

    for key in ctx.order_by {
        let va = compact_setup_metric_value(sa, step_a, len_a, ang_a, key.axis);
        let vb = compact_setup_metric_value(sb, step_b, len_b, ang_b, key.axis);
        let ord = match (va, vb) {
            (None, None) => Ordering::Equal,
            (None, Some(_)) => Ordering::Greater,
            (Some(_), None) => Ordering::Less,
            (Some(x), Some(y)) => match key.direction {
                SortDirection::Asc => x.total_cmp(&y),
                SortDirection::Desc => y.total_cmp(&x),
            },
        };
        if ord != Ordering::Equal {
            return ord;
        }
    }
    Ordering::Equal
}

// Round active joint values to 1e-6 before tie-break comparison so solver
// floating-point noise never scrambles deterministic near-ties.
fn quantize_1e6(v: f64) -> f64 {
    let rounded = (v * 1e6).round() / 1e6;
    if rounded == 0.0 { 0.0 } else { rounded }
}

fn compare_opt_quantized(a: Option<f64>, b: Option<f64>) -> Ordering {
    match (a, b) {
        (None, None) => Ordering::Equal,
        (None, Some(_)) => Ordering::Less,
        (Some(_), None) => Ordering::Greater,
        (Some(va), Some(vb)) => quantize_1e6(va).total_cmp(&quantize_1e6(vb)),
    }
}

fn compare_compact_setup_identity(
    sa: &CompactSetup,
    step_a: &EvaluatedStep,
    sb: &CompactSetup,
    step_b: &EvaluatedStep,
    ctx: &CompareCtx<'_>,
) -> Ordering {
    let ra = step_a.rear_idx;
    let rb = step_b.rear_idx;
    let (fa, sza) = ctx.pools.frame_sizes[ra.frame_size];
    let (fb, szb) = ctx.pools.frame_sizes[rb.frame_size];
    fa.id
        .cmp(&fb.id)
        .then_with(|| sza.label.cmp(&szb.label))
        .then_with(|| {
            ctx.pools.bottom_brackets[ra.bb]
                .id
                .cmp(&ctx.pools.bottom_brackets[rb.bb].id)
        })
        .then_with(|| {
            ctx.pools.lower_cups[ra.lower_cup]
                .id
                .cmp(&ctx.pools.lower_cups[rb.lower_cup].id)
        })
        .then_with(|| {
            ctx.pools.upper_headsets[sa.upper_headset_idx]
                .id
                .cmp(&ctx.pools.upper_headsets[sb.upper_headset_idx].id)
        })
        .then_with(|| {
            ctx.pools.forks[ra.fork]
                .id
                .cmp(&ctx.pools.forks[rb.fork].id)
        })
        .then_with(|| {
            ctx.pools.rear_wheels[ra.rear_wheel]
                .id
                .cmp(&ctx.pools.rear_wheels[rb.rear_wheel].id)
        })
        .then_with(|| {
            ctx.pools.front_wheels[ra.front_wheel]
                .id
                .cmp(&ctx.pools.front_wheels[rb.front_wheel].id)
        })
        .then_with(|| {
            ctx.pools.seatposts[ra.seatpost]
                .id
                .cmp(&ctx.pools.seatposts[rb.seatpost].id)
        })
        .then_with(|| {
            ctx.pools.saddles[ra.saddle]
                .id
                .cmp(&ctx.pools.saddles[rb.saddle].id)
        })
        .then_with(|| {
            ctx.pools.stems[sa.stem_idx]
                .id
                .cmp(&ctx.pools.stems[sb.stem_idx].id)
        })
        .then_with(|| {
            ctx.pools.handlebars[sa.handlebar_idx]
                .id
                .cmp(&ctx.pools.handlebars[sb.handlebar_idx].id)
        })
        .then_with(|| {
            quantize_1e6(step_a.seatpost_insertion_mm)
                .total_cmp(&quantize_1e6(step_b.seatpost_insertion_mm))
        })
        .then_with(|| {
            quantize_1e6(step_a.saddle_rail_offset_mm)
                .total_cmp(&quantize_1e6(step_b.saddle_rail_offset_mm))
        })
        .then_with(|| {
            quantize_1e6(step_a.static_rail_pitch_deg)
                .total_cmp(&quantize_1e6(step_b.static_rail_pitch_deg))
        })
        .then_with(|| quantize_1e6(sa.stem_spacers_mm).total_cmp(&quantize_1e6(sb.stem_spacers_mm)))
        .then_with(|| {
            quantize_1e6(step_a.static_bar_heading_deg)
                .total_cmp(&quantize_1e6(step_b.static_bar_heading_deg))
        })
        .then_with(|| compare_opt_quantized(step_a.fork_sag_pct_val, step_b.fork_sag_pct_val))
        .then_with(|| compare_opt_quantized(step_a.bb_angle_deg, step_b.bb_angle_deg))
        .then_with(|| {
            materialize_build(sa, step_a, ctx.pools)
                .build_key
                .cmp(&materialize_build(sb, step_b, ctx.pools).build_key)
        })
}

fn compare_compact_frameset_identity(
    ma: &CompactHeightMiss,
    mb: &CompactHeightMiss,
    ctx: &CompareCtx<'_>,
) -> Ordering {
    let ra = ma.rear_idx;
    let rb = mb.rear_idx;
    let (fa, sza) = ctx.pools.frame_sizes[ra.frame_size];
    let (fb, szb) = ctx.pools.frame_sizes[rb.frame_size];
    fa.id
        .cmp(&fb.id)
        .then_with(|| sza.label.cmp(&szb.label))
        .then_with(|| {
            ctx.pools.bottom_brackets[ra.bb]
                .id
                .cmp(&ctx.pools.bottom_brackets[rb.bb].id)
        })
        .then_with(|| {
            ctx.pools.lower_cups[ra.lower_cup]
                .id
                .cmp(&ctx.pools.lower_cups[rb.lower_cup].id)
        })
        .then_with(|| {
            ctx.pools.forks[ra.fork]
                .id
                .cmp(&ctx.pools.forks[rb.fork].id)
        })
        .then_with(|| {
            ctx.pools.rear_wheels[ra.rear_wheel]
                .id
                .cmp(&ctx.pools.rear_wheels[rb.rear_wheel].id)
        })
        .then_with(|| {
            ctx.pools.front_wheels[ra.front_wheel]
                .id
                .cmp(&ctx.pools.front_wheels[rb.front_wheel].id)
        })
        .then_with(|| {
            ctx.pools.seatposts[ra.seatpost]
                .id
                .cmp(&ctx.pools.seatposts[rb.seatpost].id)
        })
        .then_with(|| {
            ctx.pools.saddles[ra.saddle]
                .id
                .cmp(&ctx.pools.saddles[rb.saddle].id)
        })
        .then_with(|| compare_opt_quantized(ma.fork_sag_pct_val, mb.fork_sag_pct_val))
        .then_with(|| compare_opt_quantized(ma.best_bb_angle_deg, mb.best_bb_angle_deg))
        .then_with(|| {
            materialize_frameset_build(ma, ctx.pools)
                .frameset_key
                .cmp(&materialize_frameset_build(mb, ctx.pools).frameset_key)
        })
}

fn materialize_build(
    setup: &CompactSetup,
    step: &EvaluatedStep,
    pools: &FilteredPools<'_>,
) -> Build {
    let rear = step.rear_idx;
    let (frame, frame_size) = pools.frame_sizes[rear.frame_size];
    Build::new(
        BuildPartIds {
            frame_id: &frame.id,
            size: &frame_size.label,
            bottom_bracket_id: &pools.bottom_brackets[rear.bb].id,
            lower_headset_cup_id: &pools.lower_cups[rear.lower_cup].id,
            upper_headset_id: &pools.upper_headsets[setup.upper_headset_idx].id,
            fork_id: &pools.forks[rear.fork].id,
            rear_wheel_id: &pools.rear_wheels[rear.rear_wheel].id,
            front_wheel_id: &pools.front_wheels[rear.front_wheel].id,
            seatpost_id: &pools.seatposts[rear.seatpost].id,
            saddle_id: &pools.saddles[rear.saddle].id,
            stem_id: &pools.stems[setup.stem_idx].id,
            handlebar_id: &pools.handlebars[setup.handlebar_idx].id,
        },
        BuildSettings {
            seatpost_insertion_mm: step.seatpost_insertion_mm,
            saddle_rail_offset_mm: step.saddle_rail_offset_mm,
            saddle_rail_pitch_deg: step.static_rail_pitch_deg,
            stem_spacers_mm: setup.stem_spacers_mm,
            handlebar_heading_deg: step.static_bar_heading_deg,
            fork_sag_pct: step.fork_sag_pct_val,
            bb_rotation_deg: step.bb_angle_deg,
        },
    )
}

fn materialize_frameset_build(
    miss: &CompactHeightMiss,
    pools: &FilteredPools<'_>,
) -> FramesetBuild {
    let rear = miss.rear_idx;
    let (frame, frame_size) = pools.frame_sizes[rear.frame_size];
    FramesetBuild::new(
        FramesetPartIds {
            frame_id: &frame.id,
            size: &frame_size.label,
            bottom_bracket_id: &pools.bottom_brackets[rear.bb].id,
            lower_headset_cup_id: &pools.lower_cups[rear.lower_cup].id,
            fork_id: &pools.forks[rear.fork].id,
            rear_wheel_id: &pools.rear_wheels[rear.rear_wheel].id,
            front_wheel_id: &pools.front_wheels[rear.front_wheel].id,
            seatpost_id: &pools.seatposts[rear.seatpost].id,
            saddle_id: &pools.saddles[rear.saddle].id,
        },
        miss.fork_sag_pct_val,
        miss.best_bb_angle_deg,
    )
}

fn materialize_row(
    candidate: CompactCandidate,
    matching_setup_count: usize,
    ctx: &CompareCtx<'_>,
) -> ScenarioRow {
    match candidate {
        CompactCandidate::HeightOutOfRange(miss_idx) => {
            let miss = &ctx.height_misses[miss_idx];
            let frameset = materialize_frameset_build(miss, ctx.pools);
            ScenarioRow::HeightOutOfRange {
                row_key: frameset.frameset_key.clone(),
                matching_setup_count: 1,
                height_miss_mm: miss.height_miss_mm,
                frameset,
                static_handling: miss.static_handling,
                dynamic_handling: miss.dynamic_handling,
            }
        }
        CompactCandidate::Setup(setup) => {
            let step = &ctx.steps[setup.step_idx];
            let build = materialize_build(&setup, step, ctx.pools);
            let row_key = build.build_key.clone();
            let setup_readout = SetupReadout {
                dynamic_brp: step.dynamic_brp,
                dynamic_bb_height_mm: step.dynamic_bb_height_mm,
                grip_miss_mm: setup.grip_miss_mm,
                grip_oval_r: setup.grip_oval_r,
                seat_insertion_margin: step.seat_insertion_margin,
                rail_margin: step.rail_margin,
                stem_spacers_margin: setup.stem_spacers_margin,
            };
            match setup.status {
                RowStatus::Reached => ScenarioRow::Reached {
                    row_key,
                    matching_setup_count,
                    build,
                    brp_reach: step.brp_reach,
                    setup: setup_readout,
                    static_handling: step.static_handling,
                    dynamic_handling: step.dynamic_handling,
                },
                RowStatus::HandsOutOfRange => ScenarioRow::HandsOutOfRange {
                    row_key,
                    matching_setup_count,
                    build,
                    brp_reach: step.brp_reach,
                    setup: setup_readout,
                    static_handling: step.static_handling,
                    dynamic_handling: step.dynamic_handling,
                },
                RowStatus::RearLimit => ScenarioRow::RearLimit {
                    row_key,
                    matching_setup_count,
                    angle_miss_deg: step.angle_miss_deg.unwrap_or(0.0),
                    build,
                    brp_reach: step.brp_reach,
                    setup: setup_readout,
                    static_handling: step.static_handling,
                    dynamic_handling: step.dynamic_handling,
                },
                RowStatus::HeightOutOfRange => {
                    unreachable!("CompactSetup never carries RowStatus::HeightOutOfRange")
                }
            }
        }
    }
}

type IncompatKey = (String, PartSlot, String, PartSlot, String);

#[expect(
    clippy::too_many_arguments,
    reason = "maps four bike::IncompatibleParts variants onto their specific slot/item pairs"
)]
fn record_incompatibility(
    map: &mut BTreeMap<IncompatKey, IncompatiblePair>,
    inc: IncompatibleParts,
    frame_id: &str,
    size_label: &str,
    lower_cup_id: &str,
    fork_id: &str,
    seatpost_id: &str,
    saddle_id: &str,
) {
    let pair = match inc {
        IncompatibleParts::LowerCupInBore {
            bore,
            cup,
            required_bore,
        } => IncompatiblePair {
            joint: "cup_in_head_tube".into(),
            host_slot: PartSlot::Frame,
            host_item: frame_id.to_owned(),
            inserted_slot: PartSlot::LowerHeadsetCup,
            inserted_item: lower_cup_id.to_owned(),
            details: IncompatibleDetails::LowerCupInBore {
                bore: bore_str(bore).into(),
                cup: cup_str(cup).into(),
                required_bore: bore_str(required_bore).into(),
            },
        },
        IncompatibleParts::SteererInLowerCup { cup, steerer } => IncompatiblePair {
            joint: "fork_on_crown_seat".into(),
            host_slot: PartSlot::LowerHeadsetCup,
            host_item: lower_cup_id.to_owned(),
            inserted_slot: PartSlot::Fork,
            inserted_item: fork_id.to_owned(),
            details: IncompatibleDetails::SteererInLowerCup {
                cup: cup_str(cup).into(),
                steerer: steerer_str(steerer).into(),
            },
        },
        IncompatibleParts::SeatpostInSeatTube {
            frame_min,
            frame_max,
            post_min,
            post_max,
        } => IncompatiblePair {
            joint: "seat_insertion".into(),
            host_slot: PartSlot::Frame,
            host_item: format!("{frame_id} {size_label}"),
            inserted_slot: PartSlot::Seatpost,
            inserted_item: seatpost_id.to_owned(),
            details: IncompatibleDetails::SeatpostInSeatTube {
                frame_min_mm: normalize_zero(frame_min.value()),
                frame_max_mm: normalize_zero(frame_max.value()),
                post_min_mm: normalize_zero(post_min.value()),
                post_max_mm: normalize_zero(post_max.value()),
            },
        },
        IncompatibleParts::ClampOnSaddleRails {
            clamp_length,
            rail_length,
        } => IncompatiblePair {
            joint: "rail_offset".into(),
            host_slot: PartSlot::Seatpost,
            host_item: seatpost_id.to_owned(),
            inserted_slot: PartSlot::Saddle,
            inserted_item: saddle_id.to_owned(),
            details: IncompatibleDetails::ClampOnSaddleRails {
                clamp_length_mm: normalize_zero(clamp_length.value()),
                rail_length_mm: normalize_zero(rail_length.value()),
            },
        },
    };
    let key = (
        pair.joint.clone(),
        pair.host_slot,
        pair.host_item.clone(),
        pair.inserted_slot,
        pair.inserted_item.clone(),
    );
    map.entry(key).or_insert(pair);
}

fn collect_assumed_inputs(
    catalog: &Catalog,
    surveys: &Surveys,
    scenario: &Scenario,
    rows: &[ScenarioRow],
) -> Result<Vec<AssumedInputReadout>, AnalysisError> {
    let mut seen = BTreeSet::new();
    let mut out = Vec::new();

    if let FitTargetSpec::Survey { survey, .. } = &scenario.fit.target {
        let session = surveys.survey(survey).map_err(from_data_lookup)?;
        for item in catalog
            .survey_assumptions(session)
            .map_err(from_data_lookup)?
        {
            push_assumed_input(&item, &mut seen, &mut out);
        }
    }

    for row in rows {
        match row {
            ScenarioRow::Reached { build, .. }
            | ScenarioRow::HandsOutOfRange { build, .. }
            | ScenarioRow::RearLimit { build, .. } => {
                for item in catalog
                    .build_assumptions(build.part_ids())
                    .map_err(from_data_lookup)?
                {
                    push_assumed_input(&item, &mut seen, &mut out);
                }
            }
            ScenarioRow::HeightOutOfRange { frameset, .. } => {
                let ids = frameset.part_ids();
                let (_, frame_size) = catalog
                    .frame_size(ids.frame_id, ids.size)
                    .map_err(from_data_lookup)?;
                let bb = catalog
                    .bottom_bracket(ids.bottom_bracket_id)
                    .map_err(from_data_lookup)?;
                let lower_cup = catalog
                    .lower_cup(ids.lower_headset_cup_id)
                    .map_err(from_data_lookup)?;
                let fork = catalog.fork(ids.fork_id).map_err(from_data_lookup)?;
                let rear_wheel = catalog.wheel(ids.rear_wheel_id).map_err(from_data_lookup)?;
                let front_wheel = catalog
                    .wheel(ids.front_wheel_id)
                    .map_err(from_data_lookup)?;
                let seatpost = catalog
                    .seatpost(ids.seatpost_id)
                    .map_err(from_data_lookup)?;
                let saddle = catalog.saddle(ids.saddle_id).map_err(from_data_lookup)?;

                for group in [
                    frame_size.provenance.as_slice(),
                    bb.provenance.as_slice(),
                    lower_cup.provenance.as_slice(),
                    fork.provenance.as_slice(),
                    rear_wheel.provenance.as_slice(),
                    front_wheel.provenance.as_slice(),
                    seatpost.provenance.as_slice(),
                    saddle.provenance.as_slice(),
                ] {
                    collect_provenance_assumed(group, &mut seen, &mut out);
                }
            }
        }
    }

    Ok(out)
}

fn push_assumed_input(
    item: &AssumedInput,
    seen: &mut BTreeSet<(String, String)>,
    out: &mut Vec<AssumedInputReadout>,
) {
    if seen.insert((item.owner.clone(), item.field.clone())) {
        out.push(AssumedInputReadout {
            owner: item.owner.clone(),
            field: item.field.clone(),
            value: normalize_zero(item.value),
            note: item.note.clone(),
        });
    }
}

fn collect_provenance_assumed(
    provenance: &[InputProvenance],
    seen: &mut BTreeSet<(String, String)>,
    out: &mut Vec<AssumedInputReadout>,
) {
    for entry in provenance {
        if let FieldOrigin::Assumed { note } = &entry.origin
            && seen.insert((entry.owner.clone(), entry.field.clone()))
        {
            out.push(AssumedInputReadout {
                owner: entry.owner.clone(),
                field: entry.field.clone(),
                value: normalize_zero(entry.value),
                note: note.clone(),
            });
        }
    }
}

const fn normalize_zero(v: f64) -> f64 {
    if v == 0.0 { 0.0 } else { v }
}

const fn bore_str(bore: LowerBore) -> &'static str {
    match bore {
        LowerBore::Pressed34 => "34_pressed",
        LowerBore::Pressed44 => "44_pressed",
        LowerBore::Pressed56 => "56_pressed",
        LowerBore::Integrated42 => "42_integrated",
        LowerBore::Integrated52 => "52_integrated",
    }
}

const fn cup_str(cup: LowerCupStandard) -> &'static str {
    match cup {
        LowerCupStandard::Ec34 => "ec34",
        LowerCupStandard::Ec44 => "ec44",
        LowerCupStandard::Zs44 => "zs44",
        LowerCupStandard::Zs56 => "zs56",
        LowerCupStandard::Is42 => "is42",
        LowerCupStandard::Is52 => "is52",
    }
}

const fn steerer_str(steerer: Steerer) -> &'static str {
    match steerer {
        Steerer::Straight118 => "straight_118",
        Steerer::Tapered => "tapered",
    }
}

#[cfg(test)]
mod tests {
    use std::cmp::Ordering as CmpOrdering;
    use std::fmt::Write as _;
    use std::path::{Path, PathBuf};
    use std::sync::atomic::{AtomicU64, Ordering};

    use bike::{BrpArcReach, BrpParallelogram, Vector, World, assemble_bike};
    use data::load_data_dir;

    use super::*;
    use crate::build::{
        evaluate_build, evaluate_frameset, resolve_build_parts, resolve_frameset_parts,
    };
    use crate::scenario::load_scenarios_dir;

    fn row_metric_value(
        row: &ScenarioRow,
        stem_dims: Option<(f64, f64)>,
        axis: MetricAxis,
    ) -> Option<f64> {
        match row {
            ScenarioRow::HeightOutOfRange {
                dynamic_handling, ..
            } => match axis {
                MetricAxis::DynamicTrailMm => Some(dynamic_handling.trail_mm),
                MetricAxis::DynamicBbHeightMm => Some(dynamic_handling.bb_height_mm),
                MetricAxis::DynamicHeadTubeAngleDeg => Some(dynamic_handling.leveled_hta_deg),
                MetricAxis::DynamicEffectiveTopTubeMm => Some(dynamic_handling.ett_mm),
                _ => None,
            },
            ScenarioRow::Reached {
                build,
                brp_reach,
                setup,
                dynamic_handling,
                ..
            }
            | ScenarioRow::HandsOutOfRange {
                build,
                brp_reach,
                setup,
                dynamic_handling,
                ..
            }
            | ScenarioRow::RearLimit {
                build,
                brp_reach,
                setup,
                dynamic_handling,
                ..
            } => {
                let (stem_length_mm, stem_angle_deg) = stem_dims?;
                match axis {
                    MetricAxis::StemLengthMm => Some(stem_length_mm),
                    MetricAxis::StemAngleDeg => Some(stem_angle_deg),
                    MetricAxis::SpacersMm => Some(build.stem_spacers_mm),
                    MetricAxis::SeatInsertionMarginMm => Some(setup.seat_insertion_margin.min_mm),
                    MetricAxis::RailMarginMm => Some(setup.rail_margin.min_mm),
                    MetricAxis::GripOvalR => setup.grip_oval_r,
                    MetricAxis::GripMissDistanceMm => Some(setup.grip_miss_distance_mm()),
                    MetricAxis::BrpForwardRoomDeg => Some(brp_reach.forward_room_deg),
                    MetricAxis::BrpRearwardRoomDeg => Some(brp_reach.rearward_room_deg),
                    MetricAxis::DynamicTrailMm => Some(dynamic_handling.trail_mm),
                    MetricAxis::DynamicBbHeightMm => Some(dynamic_handling.bb_height_mm),
                    MetricAxis::DynamicHeadTubeAngleDeg => Some(dynamic_handling.leveled_hta_deg),
                    MetricAxis::DynamicEffectiveTopTubeMm => Some(dynamic_handling.ett_mm),
                }
            }
        }
    }

    static NEXT_TEMP_ID: AtomicU64 = AtomicU64::new(0);

    struct TempDataDir {
        path: PathBuf,
    }

    impl TempDataDir {
        fn copy_from_workspace() -> Self {
            let src = Path::new(env!("CARGO_MANIFEST_DIR")).join("../../data");
            let id = NEXT_TEMP_ID.fetch_add(1, Ordering::Relaxed);
            let path = std::env::temp_dir()
                .join(format!("bikegeo-solve-test-{}-{id}", std::process::id()));
            std::fs::create_dir_all(&path).expect("create temp data dir");
            for file in [
                "sources.toml",
                "frames.toml",
                "forks.toml",
                "seatposts.toml",
                "components.toml",
                "surveys.toml",
            ] {
                std::fs::copy(src.join(file), path.join(file)).expect("copy fixture TOML");
            }
            Self { path }
        }

        fn append_file(&self, filename: &str, extra: &str) {
            let file_path = self.path.join(filename);
            let mut content = std::fs::read_to_string(&file_path).expect("read fixture TOML");
            content.push('\n');
            content.push_str(extra);
            std::fs::write(file_path, content).expect("write fixture TOML");
        }
    }

    impl Drop for TempDataDir {
        fn drop(&mut self) {
            let _ = std::fs::remove_dir_all(&self.path);
        }
    }

    fn load_workspace() -> (Catalog, Surveys, PathBuf) {
        let data_dir = Path::new(env!("CARGO_MANIFEST_DIR")).join("../../data");
        let (catalog, surveys) = load_data_dir(&data_dir).expect("load workspace data");
        (catalog, surveys, data_dir)
    }

    fn assert_no_json_nulls(value: &serde_json::Value) {
        match value {
            serde_json::Value::Null => panic!("unexpected JSON null"),
            serde_json::Value::Array(items) => {
                for item in items {
                    assert_no_json_nulls(item);
                }
            }
            serde_json::Value::Object(map) => {
                for v in map.values() {
                    assert_no_json_nulls(v);
                }
            }
            serde_json::Value::Bool(_)
            | serde_json::Value::Number(_)
            | serde_json::Value::String(_) => {}
        }
    }

    fn assert_close(label: &str, got: f64, want: f64) {
        let diff = (got - want).abs();
        assert!(diff < 1e-9, "{label}: got {got}, want {want} (diff {diff})");
    }

    fn assert_handling_matches(
        label: &str,
        got: &HandlingReadout,
        want_m: &HandlingMetrics,
        want_bb_h: f64,
    ) {
        assert_close(
            &format!("{label}.pitch_deg"),
            got.pitch_deg,
            want_m.pitch.value(),
        );
        assert_close(
            &format!("{label}.leveled_hta_deg"),
            got.leveled_hta_deg,
            want_m.leveled_hta.value(),
        );
        assert_close(
            &format!("{label}.leveled_sta_deg"),
            got.leveled_sta_deg,
            want_m.leveled_sta.value(),
        );
        assert_close(
            &format!("{label}.wheelbase_mm"),
            got.wheelbase_mm,
            want_m.wheelbase.value(),
        );
        assert_close(
            &format!("{label}.rear_center_mm"),
            got.rear_center_mm,
            want_m.rear_center.value(),
        );
        assert_close(
            &format!("{label}.leveled_bb_drop_mm"),
            got.leveled_bb_drop_mm,
            want_m.leveled_bb_drop.value(),
        );
        assert_close(
            &format!("{label}.bb_height_mm"),
            got.bb_height_mm,
            want_bb_h,
        );
        assert_close(
            &format!("{label}.leveled_reach_mm"),
            got.leveled_reach_mm,
            want_m.leveled_reach.value(),
        );
        assert_close(
            &format!("{label}.leveled_stack_mm"),
            got.leveled_stack_mm,
            want_m.leveled_stack.value(),
        );
        assert_close(
            &format!("{label}.trail_mm"),
            got.trail_mm,
            want_m.trail.value(),
        );
        assert_close(&format!("{label}.ett_mm"), got.ett_mm, want_m.ett.value());
    }

    fn assert_margin_matches(
        label: &str,
        got: &JointMarginReadout,
        value_mm: f64,
        (min_mm, max_mm): (Mm, Mm),
    ) {
        let want_to_min = value_mm - min_mm.value();
        let want_to_max = max_mm.value() - value_mm;
        assert_close(&format!("{label}.to_min_mm"), got.to_min_mm, want_to_min);
        assert_close(&format!("{label}.to_max_mm"), got.to_max_mm, want_to_max);
        assert_close(
            &format!("{label}.min_mm"),
            got.min_mm,
            want_to_min.min(want_to_max),
        );
    }

    fn verify_row_round_trip(catalog: &Catalog, report: &ScenarioReport, row: &ScenarioRow) {
        match row {
            ScenarioRow::HeightOutOfRange {
                height_miss_mm,
                frameset,
                static_handling,
                dynamic_handling,
                matching_setup_count,
                ..
            } => {
                assert_eq!(*matching_setup_count, 1);
                let eval = evaluate_frameset(catalog, frameset).unwrap();
                assert_handling_matches(
                    "frameset.static",
                    static_handling,
                    &eval.static_handling,
                    eval.static_bb_spindle_height.value(),
                );
                assert_handling_matches(
                    "frameset.dynamic",
                    dynamic_handling,
                    &eval.dynamic_handling,
                    eval.dynamic_bb_spindle_height.value(),
                );

                let (parts, fork_sag, bb_rotation) =
                    resolve_frameset_parts(catalog, frameset).unwrap();
                let rear = assemble_rear_frameset(&parts, fork_sag).unwrap();
                let dyn_rail_pitch = parts
                    .saddle
                    .rail_pitch_for_top_pitch(report.fit_target.saddle_top_pitch().unwrap())
                    .unwrap();
                let para = BrpParallelogram::from_tree(
                    &rear.tree,
                    &rear.dynamic_load,
                    dyn_rail_pitch,
                    bb_rotation,
                )
                .unwrap();
                let target_h = Mm::try_new(report.fit_target.brp_height_mm).unwrap();
                let BrpArcReach::HeightOutOfRange { miss } = para.intersect_height(target_h) else {
                    panic!(
                        "expected HeightOutOfRange on frameset {}",
                        frameset.frameset_key
                    );
                };
                assert_close("height_miss_mm", *height_miss_mm, miss.value());
                assert_ne!(*height_miss_mm, 0.0);
            }
            ScenarioRow::Reached {
                build,
                brp_reach,
                setup,
                static_handling,
                dynamic_handling,
                ..
            }
            | ScenarioRow::HandsOutOfRange {
                build,
                brp_reach,
                setup,
                static_handling,
                dynamic_handling,
                ..
            }
            | ScenarioRow::RearLimit {
                build,
                brp_reach,
                setup,
                static_handling,
                dynamic_handling,
                ..
            } => {
                let eval = evaluate_build(catalog, build).unwrap();
                assert_handling_matches(
                    "build.static",
                    static_handling,
                    &eval.static_handling,
                    eval.static_bb_spindle_height.value(),
                );
                assert_handling_matches(
                    "build.dynamic",
                    dynamic_handling,
                    &eval.dynamic_handling,
                    eval.dynamic_bb_spindle_height.value(),
                );
                assert_close(
                    "setup.dynamic_bb_height_mm",
                    setup.dynamic_bb_height_mm,
                    eval.dynamic_bb_spindle_height.value(),
                );
                assert_close(
                    "setup.dynamic_brp.x",
                    setup.dynamic_brp.x_mm,
                    eval.brp_offset.dx().value(),
                );
                assert_close(
                    "setup.dynamic_brp.y",
                    setup.dynamic_brp.y_mm,
                    eval.brp_offset.dy().value(),
                );

                // Verify effective grip target vs evaluated spindle-relative grip offset.
                let effective_target_grip = match report.fit_target.hands_relation {
                    crate::scenario::ResolvedHandsRelation::CoupledToBrp {
                        brp_to_grip_delta_mm,
                        ..
                    } => {
                        let brp_to_grip = Vector::<World>::new(
                            Mm::try_new(brp_to_grip_delta_mm.x_mm).unwrap(),
                            Mm::try_new(brp_to_grip_delta_mm.y_mm).unwrap(),
                        );
                        eval.brp_offset + brp_to_grip
                    }
                    crate::scenario::ResolvedHandsRelation::FixedHands => Vector::<World>::new(
                        Mm::try_new(report.fit_target.grip_mm.x_mm).unwrap(),
                        Mm::try_new(report.fit_target.grip_mm.y_mm).unwrap(),
                    ),
                };
                let expected_miss = eval.grip_offset - effective_target_grip;
                assert_close(
                    "setup.grip_miss.x",
                    setup.grip_miss_mm.x_mm,
                    expected_miss.dx().value(),
                );
                assert_close(
                    "setup.grip_miss.y",
                    setup.grip_miss_mm.y_mm,
                    expected_miss.dy().value(),
                );
                match report.scenario.settings.grip_oval {
                    Some(oval_spec) => {
                        let want_r = oval_spec
                            .to_grip_oval()
                            .unwrap()
                            .normalized_error(expected_miss)
                            .unwrap();
                        assert_close("setup.grip_oval_r", setup.grip_oval_r.unwrap(), want_r);
                        match row.status() {
                            RowStatus::Reached => assert!(want_r <= 1.0 + FIT_OVAL_TOLERANCE),
                            RowStatus::HandsOutOfRange => {
                                assert!(want_r > 1.0 + FIT_OVAL_TOLERANCE);
                            }
                            RowStatus::RearLimit | RowStatus::HeightOutOfRange => {}
                        }
                    }
                    None => assert_eq!(setup.grip_oval_r, None),
                }
                assert_close(
                    "dynamic_bar_heading",
                    eval.dynamic_bar_heading.deg().wrapped().value(),
                    Deg::try_new(report.fit_target.bar_heading_deg)
                        .unwrap()
                        .wrapped()
                        .value(),
                );
                let saddle_spec = catalog.saddle(&build.saddle_id).unwrap().spec();
                let expected_dyn_rail_pitch = saddle_spec
                    .rail_pitch_for_top_pitch(report.fit_target.saddle_top_pitch().unwrap())
                    .unwrap()
                    .wrapped()
                    .value();
                assert_close(
                    "dynamic_rail_pitch",
                    eval.dynamic_rail_pitch.wrapped().value(),
                    expected_dyn_rail_pitch,
                );

                // Verify joint margins against assembled tree slide limits.
                let (parts, fork_sag, bb_rotation) = resolve_build_parts(catalog, build).unwrap();
                let max_spacers = Mm::try_new(report.scenario.settings.max_spacers_mm).unwrap();
                let assembled = assemble_bike(&parts, fork_sag, max_spacers).unwrap();
                assert_margin_matches(
                    "setup.seat_insertion_margin",
                    &setup.seat_insertion_margin,
                    build.seatpost_insertion_mm,
                    assembled.tree.slide_limits("seat_insertion").unwrap(),
                );
                assert_margin_matches(
                    "setup.rail_margin",
                    &setup.rail_margin,
                    build.saddle_rail_offset_mm,
                    assembled.tree.slide_limits("rail_offset").unwrap(),
                );
                assert_margin_matches(
                    "setup.stem_spacers_margin",
                    &setup.stem_spacers_margin,
                    build.stem_spacers_mm,
                    assembled.tree.slide_limits("stem_spacers").unwrap(),
                );

                // Verify brp_reach and signed angle_miss_deg (for RearLimit).
                let para = BrpParallelogram::from_tree(
                    &assembled.tree,
                    &assembled.dynamic_load,
                    eval.dynamic_rail_pitch,
                    bb_rotation,
                )
                .unwrap();
                let target_h = Mm::try_new(report.fit_target.brp_height_mm).unwrap();
                let BrpArcReach::InRange {
                    min_brp_angle,
                    max_brp_angle,
                } = para.intersect_height(target_h)
                else {
                    panic!("expected InRange on setup {}", build.build_key);
                };
                assert_close(
                    "brp_reach.min_angle_deg",
                    brp_reach.min_angle_deg,
                    min_brp_angle.value(),
                );
                assert_close(
                    "brp_reach.max_angle_deg",
                    brp_reach.max_angle_deg,
                    max_brp_angle.value(),
                );
                let mid = (min_brp_angle.value() + max_brp_angle.value()) / 2.0;
                let raw_ref = if row.status() == RowStatus::RearLimit {
                    BrpAngle::from_ccw_heading(eval.brp_offset.heading().unwrap().deg()).value()
                } else {
                    report.fit_target.brp_angle_deg
                };
                let ref_deg = mid + Deg::try_new(raw_ref - mid).unwrap().wrapped().value();
                assert_close(
                    "brp_reach.forward_room_deg",
                    brp_reach.forward_room_deg,
                    max_brp_angle.value() - ref_deg,
                );
                assert_close(
                    "brp_reach.rearward_room_deg",
                    brp_reach.rearward_room_deg,
                    ref_deg - min_brp_angle.value(),
                );

                if let ScenarioRow::RearLimit { angle_miss_deg, .. } = row {
                    let wrapped_target = mid
                        + Deg::try_new(report.fit_target.brp_angle_deg - mid)
                            .unwrap()
                            .wrapped()
                            .value();
                    let want_miss = if wrapped_target < min_brp_angle.value() {
                        wrapped_target - min_brp_angle.value()
                    } else if wrapped_target > max_brp_angle.value() {
                        wrapped_target - max_brp_angle.value()
                    } else {
                        0.0
                    };
                    assert_close("angle_miss_deg", *angle_miss_deg, want_miss);
                    assert_ne!(*angle_miss_deg, 0.0);
                }
            }
        }
    }

    #[test]
    fn starter_scenarios_solve_round_trip_and_serialize_without_nulls() {
        let (catalog, surveys, data_dir) = load_workspace();
        let scenarios =
            load_scenarios_dir(&data_dir.join("scenarios"), &catalog, &surveys).unwrap();
        assert_eq!(scenarios.len(), 3);

        for file in &scenarios {
            let report = solve(&catalog, &surveys, file.scenario()).unwrap();
            assert_eq!(report.funnel.returned_rows, report.rows.len());
            assert!(
                !report.rows.is_empty(),
                "starter {} returned 0 rows",
                file.id()
            );

            // Verify zero JSON nulls and JSON round-trip.
            let json = serde_json::to_string_pretty(&report).unwrap();
            assert!(
                !json.contains("null"),
                "starter {} JSON contained null:\n{json}",
                file.id()
            );
            let value: serde_json::Value = serde_json::from_str(&json).unwrap();
            assert_no_json_nulls(&value);
            let reparsed: ScenarioReport = serde_json::from_str(&json).unwrap();
            assert_eq!(reparsed.funnel, report.funnel);
            assert_eq!(reparsed.incompatible, report.incompatible);
            assert_eq!(reparsed.assumed_inputs, report.assumed_inputs);
            assert_eq!(reparsed.rows.len(), report.rows.len());
            for (got, want) in reparsed.rows.iter().zip(&report.rows) {
                assert_eq!(got.status(), want.status());
                assert_eq!(got.row_key(), want.row_key());
                assert_eq!(got.matching_setup_count(), want.matching_setup_count());
                verify_row_round_trip(&catalog, &reparsed, got);
            }

            // Verify status tier monotonicity.
            assert!(
                report
                    .rows
                    .windows(2)
                    .all(|w| w[0].status() <= w[1].status()),
                "starter {} status tiers out of order",
                file.id()
            );

            // Round-trip every returned Build / FramesetBuild through evaluate_build / evaluate_frameset.
            for row in &report.rows {
                verify_row_round_trip(&catalog, &report, row);
            }

            // Survey assumptions and row assumptions must be deduplicated.
            let mut seen_assumed = BTreeSet::new();
            for item in &report.assumed_inputs {
                assert!(
                    seen_assumed.insert((item.owner.clone(), item.field.clone())),
                    "duplicate assumed_input: {item:?}"
                );
            }
            assert!(!report.assumed_inputs.is_empty());
        }

        let all_outcomes = &scenarios[0];
        assert_eq!(all_outcomes.id(), "all-outcomes");
        let all_report = solve(&catalog, &surveys, all_outcomes.scenario()).unwrap();
        assert!(all_report.funnel.height_out_of_range_framesets > 0);
        assert!(
            all_report
                .rows
                .iter()
                .any(|r| r.status() == RowStatus::Reached)
        );
        assert!(
            all_report
                .rows
                .iter()
                .any(|r| r.status() == RowStatus::RearLimit)
        );
        assert!(
            all_report
                .rows
                .iter()
                .any(|r| r.status() == RowStatus::HeightOutOfRange)
        );

        let balanced = &scenarios[1];
        assert_eq!(balanced.id(), "balanced-460");
        let bal_report = solve(&catalog, &surveys, balanced.scenario()).unwrap();
        assert!(
            !bal_report
                .rows
                .iter()
                .any(|r| r.status() == RowStatus::HeightOutOfRange)
        );
        // Fenrir + Drop Best must reach 460 mm with < 1e-9 mm BRP miss.
        let fenrir_drop_best = bal_report
            .rows
            .iter()
            .find(|r| {
                r.frame_id() == "otso-fenrir-stainless-rear"
                    && r.seatpost_id() == "redshift_shockstop_pro_drop_best"
                    && r.fork_id() == "rockshox-sid-d1-110"
            })
            .expect("Fenrir L + Drop Best + SID 110 in balanced-460");
        assert_eq!(fenrir_drop_best.status(), RowStatus::Reached);

        let trial_455 = &scenarios[2];
        assert_eq!(trial_455.id(), "trial-455-coupled");
        let t455_report = solve(&catalog, &surveys, trial_455.scenario()).unwrap();
        assert!(!t455_report.rows.is_empty());
        assert_ne!(
            t455_report.fit_target.brp_angle_deg,
            bal_report.fit_target.brp_angle_deg
        );
    }

    #[test]
    fn clause_independence_and_grip_oval_none_vs_some() {
        let (catalog, surveys, _) = load_workspace();

        // 1. Rigid fork only: fork_sag_pct omitted succeeds, and Build.fork_sag_pct is None.
        let rigid_no_sag = Scenario::from_toml_str(
            r#"
fork_kind = "rigid"
distinct_by = "per_frame_size"
order_by = [{ axis = "grip_miss_distance_mm", direction = "asc" }]

[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0

[fit.target]
kind = "survey"
survey = "fenrir-2026-11-30"
trial = "460mm"
hands = { kind = "coupled_to_brp" }

[settings]
spacer_step_mm = 5.0
max_spacers_mm = 30.0
"#,
        )
        .unwrap();
        let report_no_oval = solve(&catalog, &surveys, &rigid_no_sag).unwrap();
        assert!(!report_no_oval.rows.is_empty());
        assert_eq!(report_no_oval.funnel.hands_out_of_range_setups, 0);
        assert!(report_no_oval.funnel.reached_setups > 0);
        for row in &report_no_oval.rows {
            if let Some(setup) = row.setup() {
                assert_eq!(setup.grip_oval_r, None);
            }
            if let Some(build) = row.build() {
                assert_eq!(build.fork_sag_pct, None);
            }
            if let Some(fs) = row.frameset() {
                assert_eq!(fs.fork_sag_pct, None);
            }
        }
        let json = serde_json::to_string(&report_no_oval).unwrap();
        assert!(!json.contains("null"));
        assert!(!json.contains("grip_oval_r"));

        // 2. Rigid fork only with fork_sag_pct provided: harmlessly unused.
        let rigid_with_unused_sag = Scenario::from_toml_str(
            r#"
fork_kind = "rigid"
[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0
[fit.target]
kind = "survey"
survey = "fenrir-2026-11-30"
trial = "460mm"
hands = { kind = "coupled_to_brp" }
[settings]
spacer_step_mm = 10.0
max_spacers_mm = 30.0
fork_sag_pct = 20.0
[include]
frame = ["surly-krampus"]
size = ["XL"]
seatpost = ["redshift_shockstop_pro"]
stem = ["stem-market/80x+0"]
"#,
        )
        .unwrap();
        let report_unused = solve(&catalog, &surveys, &rigid_with_unused_sag).unwrap();
        assert!(!report_unused.rows.is_empty());
        assert_eq!(report_unused.rows[0].build().unwrap().fork_sag_pct, None);

        // 3. Suspension fork matched without fork_sag_pct fails Validation.
        let susp_missing_sag = Scenario::from_toml_str(
            r#"
[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0
[fit.target]
kind = "survey"
survey = "fenrir-2026-11-30"
trial = "460mm"
hands = { kind = "coupled_to_brp" }
[settings]
spacer_step_mm = 10.0
max_spacers_mm = 30.0
[include]
fork = ["rockshox-sid-d1-110"]
"#,
        )
        .unwrap();
        assert!(matches!(
            solve(&catalog, &surveys, &susp_missing_sag).unwrap_err(),
            AnalysisError::Validation(msg) if msg.contains("fork_sag_pct")
        ));

        // 4. Same rigid pool with tight grip_oval splits Reached vs HandsOutOfRange.
        let with_tight_oval = Scenario::from_toml_str(
            r#"
fork_kind = "rigid"
[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0
[fit.target]
kind = "survey"
survey = "fenrir-2026-11-30"
trial = "460mm"
hands = { kind = "coupled_to_brp" }
[settings]
spacer_step_mm = 10.0
max_spacers_mm = 30.0
[settings.grip_oval]
semi_minor_mm = 5.0
semi_major_mm = 10.0
major_axis_heading_deg = 60.0
[include]
frame = ["surly-krampus"]
size = ["XL"]
seatpost = ["redshift_shockstop_pro"]
"#,
        )
        .unwrap();
        let report_oval = solve(&catalog, &surveys, &with_tight_oval).unwrap();
        assert!(report_oval.funnel.reached_setups > 0);
        assert!(report_oval.funnel.hands_out_of_range_setups > 0);
        for row in &report_oval.rows {
            if let Some(setup) = row.setup() {
                assert!(setup.grip_oval_r.is_some());
            }
        }
    }

    #[test]
    fn ordering_tier_misses_distinct_counts_and_bounds_funnel_behave_exactly() {
        let (catalog, surveys, _) = load_workspace();

        // Include Reached, HandsOutOfRange, RearLimit, HeightOutOfRange on one scenario without distinct_by.
        let ungrouped = Scenario::from_toml_str(
            r#"
order_by = [{ axis = "grip_oval_r", direction = "asc" }]

[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0

[fit.target]
kind = "survey"
survey = "fenrir-2026-11-30"
trial = "460mm"
hands = { kind = "coupled_to_brp" }

[settings]
spacer_step_mm = 15.0
max_spacers_mm = 30.0
fork_sag_pct = 15.0

[settings.grip_oval]
semi_minor_mm = 10.0
semi_major_mm = 20.0
major_axis_heading_deg = 60.0

[include]
lower_headset_cup = ["generic-ec44-12"]
fork = ["rockshox-sid-d1-110", "rockshox-sid-d1-100"]
seatpost = ["redshift_shockstop_pro", "redshift_shockstop_pro_drop_best"]
stem = ["stem-market/70x+0", "stem-market/90x+6"]
"#,
        )
        .unwrap();
        let full = solve(&catalog, &surveys, &ungrouped).unwrap();
        assert_eq!(
            full.funnel.after_constraints,
            full.funnel.reached_setups
                + full.funnel.hands_out_of_range_setups
                + full.funnel.rear_limit_setups
                + full.funnel.height_out_of_range_framesets
        );
        assert_eq!(full.funnel.returned_rows, full.funnel.after_constraints);

        // Verify RearLimit rows sort by |angle_miss_deg| ascending, then order_by.
        let rear_limit_rows: Vec<&ScenarioRow> = full
            .rows
            .iter()
            .filter(|r| r.status() == RowStatus::RearLimit)
            .collect();
        assert!(rear_limit_rows.len() >= 2);
        for w in rear_limit_rows.windows(2) {
            let (
                ScenarioRow::RearLimit {
                    angle_miss_deg: ma,
                    setup: sa,
                    ..
                },
                ScenarioRow::RearLimit {
                    angle_miss_deg: mb,
                    setup: sb,
                    ..
                },
            ) = (w[0], w[1])
            else {
                unreachable!()
            };
            let abs_cmp = ma.abs().total_cmp(&mb.abs());
            assert!(abs_cmp != CmpOrdering::Greater);
            if abs_cmp == CmpOrdering::Equal {
                assert!(sa.grip_oval_r.unwrap() <= sb.grip_oval_r.unwrap());
            }
        }

        // Verify HeightOutOfRange rows sort by |height_miss_mm| ascending (never touching setup-only grip_oval_r).
        let height_rows: Vec<&ScenarioRow> = full
            .rows
            .iter()
            .filter(|r| r.status() == RowStatus::HeightOutOfRange)
            .collect();
        assert!(height_rows.len() >= 2);
        for w in height_rows.windows(2) {
            let (
                ScenarioRow::HeightOutOfRange {
                    height_miss_mm: ma, ..
                },
                ScenarioRow::HeightOutOfRange {
                    height_miss_mm: mb, ..
                },
            ) = (w[0], w[1])
            else {
                unreachable!()
            };
            assert!(ma.abs() <= mb.abs());
        }

        // Now apply distinct_by = per_frame_size and verify matching_setup_count counts ONLY within
        // the winning row's own status tier in each (frame_id, size) partition!
        let mut grouped = ungrouped.clone();
        grouped.distinct_by = DistinctPolicy::PerFrameSize;
        let grouped_report = solve(&catalog, &surveys, &grouped).unwrap();
        assert_eq!(
            grouped_report.funnel.reached_setups,
            full.funnel.reached_setups
        );
        assert_eq!(
            grouped_report.funnel.hands_out_of_range_setups,
            full.funnel.hands_out_of_range_setups
        );
        assert_eq!(
            grouped_report.funnel.rear_limit_setups,
            full.funnel.rear_limit_setups
        );
        assert_eq!(
            grouped_report.funnel.height_out_of_range_framesets,
            full.funnel.height_out_of_range_framesets
        );

        for win in &grouped_report.rows {
            let expected_count = if win.status() == RowStatus::HeightOutOfRange {
                1
            } else {
                full.rows
                    .iter()
                    .filter(|r| {
                        r.frame_id() == win.frame_id()
                            && r.size() == win.size()
                            && r.status() == win.status()
                    })
                    .count()
            };
            assert_eq!(
                win.matching_setup_count(),
                expected_count,
                "partition ({}, {}) status {:?} count mismatch",
                win.frame_id(),
                win.size(),
                win.status()
            );
        }

        // Verify funnel counts BEFORE vs AFTER status/bounds filtering:
        // setup-only [bounds.stem_length_mm] drops HeightOutOfRange rows while keeping funnel counts intact.
        let mut bounded = ungrouped;
        bounded.bounds.insert(
            MetricAxis::StemLengthMm,
            crate::scenario::NumericBounds {
                min: Some(85.0),
                max: Some(95.0),
            },
        );
        bounded.limit = Some(2);
        let bounded_report = solve(&catalog, &surveys, &bounded).unwrap();
        assert_eq!(
            bounded_report.funnel.reached_setups,
            full.funnel.reached_setups
        );
        assert_eq!(
            bounded_report.funnel.hands_out_of_range_setups,
            full.funnel.hands_out_of_range_setups
        );
        assert_eq!(
            bounded_report.funnel.rear_limit_setups,
            full.funnel.rear_limit_setups
        );
        assert_eq!(
            bounded_report.funnel.height_out_of_range_framesets,
            full.funnel.height_out_of_range_framesets
        );
        assert!(
            !bounded_report
                .rows
                .iter()
                .any(|r| r.status() == RowStatus::HeightOutOfRange)
        );
        assert!(bounded_report.funnel.after_constraints < full.funnel.after_constraints);
        assert_eq!(bounded_report.funnel.returned_rows, 2);
        assert_eq!(bounded_report.rows.len(), 2);
    }

    #[test]
    fn eccentric_bb_clause_independence_and_round_trip() {
        let temp = TempDataDir::copy_from_workspace();
        temp.append_file(
            "components.toml",
            r#"
[[bottom_brackets]]
id = "test-eccentric-bb"
maker = { kind = "generic" }
kind = "eccentric"
spindle_offset_mm = { value = 8.5, assumed = true, note = "test eccentric BB" }
min_rotation_deg = { value = -180.0, assumed = true, note = "test eccentric BB" }
max_rotation_deg = { value = 180.0, assumed = true, note = "test eccentric BB" }
"#,
        );
        let (catalog, surveys) = load_data_dir(&temp.path).unwrap();

        // Missing eccentric_bb_step_deg fails when eccentric BB matches.
        let missing_step = Scenario::from_toml_str(
            r#"
fork_kind = "rigid"
[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0
[fit.target]
kind = "survey"
survey = "fenrir-2026-11-30"
trial = "460mm"
hands = { kind = "coupled_to_brp" }
[settings]
spacer_step_mm = 15.0
max_spacers_mm = 30.0
[include]
frame = ["surly-krampus"]
size = ["S", "XL"]
bottom_bracket = ["test-eccentric-bb"]
fork = ["enve_mountain_boost-490x44"]
seatpost = ["redshift_shockstop_pro"]
stem = ["stem-market/80x+0"]
"#,
        )
        .unwrap();
        assert!(matches!(
            solve(&catalog, &surveys, &missing_step).unwrap_err(),
            AnalysisError::Validation(msg) if msg.contains("eccentric_bb_step_deg")
        ));

        // Concentric BB only with eccentric_bb_step_deg present succeeds harmlessly.
        let mut unused_ebb = missing_step.clone();
        unused_ebb.slot_filters.insert(
            PartSlot::BottomBracket,
            crate::scenario::SlotFilter::IncludeOnly(BTreeSet::from([
                "generic-concentric-bb".into()
            ])),
        );
        unused_ebb.settings.eccentric_bb_step_deg = Some(90.0);
        let conc_report = solve(&catalog, &surveys, &unused_ebb).unwrap();
        assert!(!conc_report.rows.is_empty());
        for row in &conc_report.rows {
            if let Some(b) = row.build() {
                assert_eq!(b.bb_rotation_deg, None);
            }
            if let Some(fs) = row.frameset() {
                assert_eq!(fs.bb_rotation_deg, None);
            }
        }

        // Eccentric BB solve returns Reached (XL) and HeightOutOfRange (S) and round-trips < 1e-9 mm.
        let mut ecc = missing_step;
        ecc.settings.eccentric_bb_step_deg = Some(90.0);
        let ecc_report = solve(&catalog, &surveys, &ecc).unwrap();
        assert!(
            ecc_report
                .rows
                .iter()
                .any(|r| r.status() == RowStatus::Reached)
        );
        assert!(
            ecc_report
                .rows
                .iter()
                .any(|r| r.status() == RowStatus::HeightOutOfRange)
        );
        for row in &ecc_report.rows {
            if let Some(b) = row.build() {
                assert!(b.bb_rotation_deg.is_some());
            }
            if let Some(fs) = row.frameset() {
                assert!(fs.bb_rotation_deg.is_some());
            }
            verify_row_round_trip(&catalog, &ecc_report, row);
        }
    }

    #[test]
    fn incompatible_pairs_are_deduplicated_and_sorted_deterministically() {
        let temp = TempDataDir::copy_from_workspace();
        temp.append_file(
            "components.toml",
            r#"
[[lower_headset_cups]]
id = "test-zs56-cup"
maker = { kind = "generic" }
standard = "zs56"
stack_mm = { value = 4.0, assumed = true, note = "test zs56 cup" }

[[lower_headset_cups]]
id = "test-zs44-cup"
maker = { kind = "generic" }
standard = "zs44"
stack_mm = { value = 4.0, assumed = true, note = "test zs44 cup" }

[[saddles]]
id = "test-short-rail-saddle"
maker = { kind = "generic" }
rail_center_to_brp_mm = { value = 10.0, assumed = true, note = "test saddle" }
rail_center_to_sit_bones_mm = { value = -40.0, assumed = true, note = "test saddle" }
rail_to_brp_height_mm = { value = 35.0, assumed = true, note = "test saddle" }
sit_bones_elevation_mm = { value = 12.0, assumed = true, note = "test saddle" }
rail_length_mm = { value = 30.0, assumed = true, note = "short 30mm rails" }
nose_x_mm = { value = 140.0, assumed = true, note = "test saddle" }
tail_x_mm = { value = -120.0, assumed = true, note = "test saddle" }
level_rail_pitch_deg = { value = 0.0, assumed = true, note = "test saddle" }
"#,
        );
        temp.append_file(
            "seatposts.toml",
            r#"
[[seatposts]]
id = "test-tall-min-post"
maker = { kind = "generic" }
total_length_mm = { value = 420.0, assumed = true, note = "test post" }
min_insertion_mm = { value = 360.0, assumed = true, note = "exceeds Krampus S max 348" }
max_insertion_mm = { value = 400.0, assumed = true, note = "test post" }
setback_mm = { value = 0.0, assumed = true, note = "test post" }
rail_clamp_length_mm = { value = 40.0, assumed = true, note = "test post" }
"#,
        );
        let (catalog, surveys) = load_data_dir(&temp.path).unwrap();

        let scenario = Scenario::from_toml_str(
            r#"
fork_kind = "rigid"
[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0
[fit.target]
kind = "survey"
survey = "fenrir-2026-11-30"
trial = "460mm"
hands = { kind = "coupled_to_brp" }
[settings]
spacer_step_mm = 30.0
max_spacers_mm = 30.0
[include]
frame = ["surly-krampus"]
size = ["S", "XL"]
lower_headset_cup = ["generic-ec44-12", "test-zs44-cup", "test-zs56-cup"]
fork = ["enve_mountain_boost-490x44", "surly_krampus_483"]
seatpost = ["setback_0", "test-tall-min-post"]
saddle = ["sqlab_610", "test-short-rail-saddle"]
stem = ["stem-market/80x+0"]
"#,
        )
        .unwrap();
        let report = solve(&catalog, &surveys, &scenario).unwrap();

        // All four incompatibility variants must be present, deduplicated, and sorted.
        assert!(report.incompatible.iter().any(|p| matches!(
            (&p.details, p.host_item.as_str(), p.inserted_item.as_str()),
            (
                IncompatibleDetails::LowerCupInBore { .. },
                "surly-krampus",
                "test-zs56-cup"
            )
        )));
        assert!(report.incompatible.iter().any(|p| matches!(
            (&p.details, p.host_item.as_str(), p.inserted_item.as_str()),
            (
                IncompatibleDetails::SteererInLowerCup { .. },
                "test-zs44-cup",
                "enve_mountain_boost-490x44"
            )
        )));
        assert!(report.incompatible.iter().any(|p| matches!(
            (&p.details, p.host_item.as_str(), p.inserted_item.as_str()),
            (
                IncompatibleDetails::SeatpostInSeatTube { .. },
                "surly-krampus S",
                "test-tall-min-post"
            )
        )));
        assert!(report.incompatible.iter().any(|p| matches!(
            (&p.details, p.host_item.as_str(), p.inserted_item.as_str()),
            (
                IncompatibleDetails::ClampOnSaddleRails { .. },
                "setback_0",
                "test-short-rail-saddle"
            )
        )));

        // Deduplicated by (joint, host_slot, host_item, inserted_slot, inserted_item) and sorted.
        let keys: Vec<_> = report
            .incompatible
            .iter()
            .map(|p| {
                (
                    p.joint.clone(),
                    p.host_slot,
                    p.host_item.clone(),
                    p.inserted_slot,
                    p.inserted_item.clone(),
                )
            })
            .collect();
        let mut sorted_unique = keys.clone();
        sorted_unique.sort();
        sorted_unique.dedup();
        assert_eq!(keys, sorted_unique);
    }

    #[test]
    fn safety_caps_fail_cleanly_with_candidate_cap_exceeded() {
        // 1. Frameset cap exceeded (> MAX_CANDIDATE_FRAMESETS)
        let temp_fs = TempDataDir::copy_from_workspace();
        let mut extra_forks = String::new();
        for idx in 0..25 {
            writeln!(
                extra_forks,
                r#"
[[forks]]
id = "extra-fork-{idx}"
maker = {{ kind = "generic" }}
axle_to_crown_mm = {{ value = 490.0, assumed = true, note = "cap test" }}
offset_mm = {{ value = 44.0, assumed = true, note = "cap test" }}
steerer = "tapered"
"#
            )
            .unwrap();
        }
        temp_fs.append_file("forks.toml", &extra_forks);

        let mut extra_posts = String::new();
        for idx in 0..25 {
            writeln!(
                extra_posts,
                r#"
[[seatposts]]
id = "extra-post-{idx}"
maker = {{ kind = "generic" }}
total_length_mm = {{ value = 400.0, assumed = true, note = "cap test" }}
min_insertion_mm = {{ value = 100.0, assumed = true, note = "cap test" }}
max_insertion_mm = {{ value = 365.0, assumed = true, note = "cap test" }}
setback_mm = {{ value = 0.0, assumed = true, note = "cap test" }}
rail_clamp_length_mm = {{ value = 40.0, assumed = true, note = "cap test" }}
"#
            )
            .unwrap();
        }
        temp_fs.append_file("seatposts.toml", &extra_posts);

        let mut extra_cups = String::new();
        for idx in 0..10 {
            writeln!(
                extra_cups,
                r#"
[[lower_headset_cups]]
id = "extra-cup-{idx}"
maker = {{ kind = "generic" }}
standard = "ec44"
stack_mm = {{ value = 12.0, assumed = true, note = "cap test" }}
"#
            )
            .unwrap();
        }
        temp_fs.append_file("components.toml", &extra_cups);

        let (catalog_fs, surveys_fs) = load_data_dir(&temp_fs.path).unwrap();
        let cap_fs_scenario = Scenario::from_toml_str(
            r#"
fork_kind = "rigid"
[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0
[fit.target]
kind = "survey"
survey = "fenrir-2026-11-30"
trial = "460mm"
hands = { kind = "coupled_to_brp" }
[settings]
spacer_step_mm = 30.0
max_spacers_mm = 30.0
"#,
        )
        .unwrap();
        // 6 frame_sizes * 12 cups * 28 rigid forks * 30 posts = 60,480 > 10,000
        assert!(matches!(
            solve(&catalog_fs, &surveys_fs, &cap_fs_scenario).unwrap_err(),
            AnalysisError::CandidateCapExceeded {
                kind: "framesets",
                cap: MAX_CANDIDATE_FRAMESETS,
                ..
            }
        ));

        // 2. Setup cap exceeded (> MAX_CANDIDATE_SETUPS)
        let temp_setups = TempDataDir::copy_from_workspace();
        let mut extra_bars = String::new();
        for idx in 0..150 {
            writeln!(
                extra_bars,
                r#"
[[handlebars]]
id = "extra-bar-{idx}"
maker = {{ kind = "generic" }}
clamp_to_grip_mm = {{ x_mm = {{ value = -58.0, assumed = true, note = "cap test" }}, y_mm = {{ value = 36.0, assumed = true, note = "cap test" }} }}
"#
            )
            .unwrap();
        }
        temp_setups.append_file("components.toml", &extra_bars);
        let (catalog_setups, surveys_setups) = load_data_dir(&temp_setups.path).unwrap();
        // 1 frameset * 106 stems * 151 bars * 101 spacers = 1,616,606 > 1,500,000
        let cap_setups_scenario = Scenario::from_toml_str(
            r#"
fork_kind = "rigid"
[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0
[fit.target]
kind = "survey"
survey = "fenrir-2026-11-30"
trial = "460mm"
hands = { kind = "coupled_to_brp" }
[settings]
spacer_step_mm = 1.0
max_spacers_mm = 100.0
[include]
frame = ["surly-krampus"]
size = ["XL"]
lower_headset_cup = ["generic-ec44-12"]
fork = ["enve_mountain_boost-490x44"]
seatpost = ["redshift_shockstop_pro"]
"#,
        )
        .unwrap();
        assert!(matches!(
            solve(&catalog_setups, &surveys_setups, &cap_setups_scenario).unwrap_err(),
            AnalysisError::CandidateCapExceeded {
                kind: "setups",
                cap: MAX_CANDIDATE_SETUPS,
                ..
            }
        ));
    }

    #[test]
    fn explicit_fixed_hands_empty_order_by_and_zero_row_funnel_work() {
        let (catalog, surveys, _) = load_workspace();

        // Explicit target with fixed_hands and empty order_by, plus non-setup-only bound keeping
        // HeightOutOfRange rows whose dynamic_trail_mm matches.
        let explicit = Scenario::from_toml_str(
            r#"
fork_kind = "rigid"
[fit]
saddle_top_pitch_deg = -1.0
bar_heading_deg = 2.0
[fit.target]
kind = "explicit"
brp_height_mm = 754.0
brp_angle_deg = 73.3
hands = { kind = "fixed_hands", grip_mm = { x_mm = 454.0, y_mm = 743.0 } }
[settings]
spacer_step_mm = 15.0
max_spacers_mm = 30.0
[include]
frame = ["surly-krampus"]
size = ["M", "XL"]
fork = ["enve_mountain_boost-490x44"]
seatpost = ["redshift_shockstop_pro"]
stem = ["stem-market/80x+0", "stem-market/90x+0"]
[bounds.dynamic_trail_mm]
min = 80.0
max = 120.0
"#,
        )
        .unwrap();
        let report = solve(&catalog, &surveys, &explicit).unwrap();
        assert!(report.rows.iter().any(|r| r.status() == RowStatus::Reached));
        assert!(
            report
                .rows
                .iter()
                .any(|r| r.status() == RowStatus::HeightOutOfRange)
        );
        for row in &report.rows {
            verify_row_round_trip(&catalog, &report, row);
        }
        // Survey-less scenario has no survey assumptions, only returned row part assumptions.
        assert!(
            !report
                .assumed_inputs
                .iter()
                .any(|a| a.owner.starts_with("survey "))
        );

        // Tight unreachable bounds drop all rows while preserving pre-constraint funnel counts.
        let mut zero_rows = explicit;
        zero_rows.bounds.insert(
            MetricAxis::DynamicTrailMm,
            crate::scenario::NumericBounds {
                min: Some(500.0),
                max: Some(600.0),
            },
        );
        let zero_report = solve(&catalog, &surveys, &zero_rows).unwrap();
        assert_eq!(
            zero_report.funnel.reached_setups,
            report.funnel.reached_setups
        );
        assert_eq!(
            zero_report.funnel.height_out_of_range_framesets,
            report.funnel.height_out_of_range_framesets
        );
        assert_eq!(zero_report.funnel.after_constraints, 0);
        assert_eq!(zero_report.funnel.returned_rows, 0);
        assert!(zero_report.rows.is_empty());
        // Zero-row explicit scenario has zero assumed_inputs.
        assert!(zero_report.assumed_inputs.is_empty());
    }

    #[test]
    fn ordering_desc_and_multi_key_tie_breaking_across_metric_axes() {
        let (catalog, surveys, _) = load_workspace();

        let base = Scenario::from_toml_str(
            r#"
status = ["reached"]

[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0

[fit.target]
kind = "survey"
survey = "fenrir-2026-11-30"
trial = "460mm"
hands = { kind = "coupled_to_brp" }

[settings]
spacer_step_mm = 15.0
max_spacers_mm = 30.0
fork_sag_pct = 15.0

[include]
frame = ["otso-fenrir-stainless-rear", "surly-krampus"]
size = ["L", "XL"]
lower_headset_cup = ["generic-ec44-12"]
fork = ["rockshox-sid-d1-100", "rockshox-sid-d1-110"]
seatpost = ["redshift_shockstop_pro", "redshift_shockstop_pro_drop_best"]
stem = ["stem-market/70x-17", "stem-market/70x+6", "stem-market/70x+17", "stem-market/90x+6"]
"#,
        )
        .unwrap();

        let axes = [
            MetricAxis::StemAngleDeg,
            MetricAxis::SpacersMm,
            MetricAxis::SeatInsertionMarginMm,
            MetricAxis::RailMarginMm,
            MetricAxis::BrpForwardRoomDeg,
            MetricAxis::BrpRearwardRoomDeg,
            MetricAxis::DynamicBbHeightMm,
            MetricAxis::DynamicHeadTubeAngleDeg,
            MetricAxis::DynamicEffectiveTopTubeMm,
        ];

        for axis in axes {
            let mut asc_sc = base.clone();
            asc_sc.order_by = vec![OrderKey {
                axis,
                direction: SortDirection::Asc,
            }];
            let asc_report = solve(&catalog, &surveys, &asc_sc).unwrap();

            let mut desc_sc = base.clone();
            desc_sc.order_by = vec![OrderKey {
                axis,
                direction: SortDirection::Desc,
            }];
            let desc_report = solve(&catalog, &surveys, &desc_sc).unwrap();

            let stem_dims = |row: &ScenarioRow| {
                let stem = catalog.stem(&row.build().unwrap().stem_id).unwrap().spec();
                Some((stem.length().value(), stem.angle().value()))
            };
            let asc_vals: Vec<f64> = asc_report
                .rows
                .iter()
                .map(|r| row_metric_value(r, stem_dims(r), axis).unwrap())
                .collect();
            let desc_vals: Vec<f64> = desc_report
                .rows
                .iter()
                .map(|r| row_metric_value(r, stem_dims(r), axis).unwrap())
                .collect();

            assert!(asc_vals.len() >= 2, "{axis:?} produced < 2 rows");
            assert!(
                asc_vals.first().unwrap() < asc_vals.last().unwrap(),
                "{axis:?} had no spread in Asc"
            );
            assert!(
                asc_vals
                    .windows(2)
                    .all(|w| w[0].total_cmp(&w[1]) != CmpOrdering::Greater),
                "{axis:?} Asc out of order"
            );
            assert!(
                desc_vals.first().unwrap() > desc_vals.last().unwrap(),
                "{axis:?} had no spread in Desc"
            );
            assert!(
                desc_vals
                    .windows(2)
                    .all(|w| w[0].total_cmp(&w[1]) != CmpOrdering::Less),
                "{axis:?} Desc out of order"
            );
        }

        // Multi-key tie-breaking: StemLengthMm Asc, then StemAngleDeg Desc, then SpacersMm Desc.
        let mut multi = base;
        multi.order_by = vec![
            OrderKey {
                axis: MetricAxis::StemLengthMm,
                direction: SortDirection::Asc,
            },
            OrderKey {
                axis: MetricAxis::StemAngleDeg,
                direction: SortDirection::Desc,
            },
            OrderKey {
                axis: MetricAxis::SpacersMm,
                direction: SortDirection::Desc,
            },
        ];
        let report = solve(&catalog, &surveys, &multi).unwrap();
        let keys: Vec<(f64, f64, f64)> = report
            .rows
            .iter()
            .map(|r| {
                let b = r.build().unwrap();
                let stem = catalog.stem(&b.stem_id).unwrap().spec();
                (
                    stem.length().value(),
                    stem.angle().value(),
                    b.stem_spacers_mm,
                )
            })
            .collect();
        assert!(keys.windows(2).all(|w| {
            w[0].0.total_cmp(&w[1].0) == CmpOrdering::Less
                || (w[0].0 == w[1].0
                    && (w[0].1.total_cmp(&w[1].1) == CmpOrdering::Greater
                        || (w[0].1 == w[1].1 && w[0].2.total_cmp(&w[1].2) != CmpOrdering::Less)))
        }));
        // Confirm tie-breaking actually exercised multiple angles at 70mm and multiple spacers.
        assert!(
            keys.iter().any(|k| k.0 == 70.0 && k.1 == 17.0)
                && keys.iter().any(|k| k.0 == 70.0 && k.1 == -17.0)
        );
        assert!(
            keys.iter()
                .any(|k| k.0 == 70.0 && k.1 == 17.0 && k.2 == 30.0)
                && keys
                    .iter()
                    .any(|k| k.0 == 70.0 && k.1 == 17.0 && k.2 == 0.0)
        );
    }

    #[test]
    fn distinct_per_frame_size_and_fork_groups_and_counts_accurately() {
        let (catalog, surveys, _) = load_workspace();
        let all = Scenario::from_toml_str(
            r#"
fork_kind = "rigid"
distinct_by = "all_setups"
order_by = [{ axis = "grip_miss_distance_mm", direction = "asc" }]

[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0

[fit.target]
kind = "survey"
survey = "fenrir-2026-11-30"
trial = "460mm"
hands = { kind = "coupled_to_brp" }

[settings]
spacer_step_mm = 15.0
max_spacers_mm = 30.0

[include]
frame = ["surly-krampus"]
size = ["S", "XL"]
fork = ["enve_mountain_boost-490x44", "surly_krampus_483"]
seatpost = ["redshift_shockstop_pro"]
stem = ["stem-market/70x+0", "stem-market/90x+6"]
"#,
        )
        .unwrap();
        let full = solve(&catalog, &surveys, &all).unwrap();

        let mut grouped = all;
        grouped.distinct_by = DistinctPolicy::PerFrameSizeAndFork;
        let report = solve(&catalog, &surveys, &grouped).unwrap();

        assert_eq!(report.funnel.reached_setups, full.funnel.reached_setups);
        assert_eq!(
            report.funnel.height_out_of_range_framesets,
            full.funnel.height_out_of_range_framesets
        );

        let partition_key = |r: &ScenarioRow| {
            (
                r.frame_id().to_owned(),
                r.size().to_owned(),
                r.fork_id().to_owned(),
            )
        };
        let full_partitions: BTreeSet<_> = full.rows.iter().map(partition_key).collect();
        let grouped_partitions: Vec<_> = report.rows.iter().map(partition_key).collect();
        let unique_grouped: BTreeSet<_> = grouped_partitions.iter().cloned().collect();
        assert_eq!(grouped_partitions.len(), unique_grouped.len());
        assert_eq!(unique_grouped, full_partitions);
        assert!(unique_grouped.len() >= 4);

        for win in &report.rows {
            let expected_winner = full
                .rows
                .iter()
                .find(|r| partition_key(r) == partition_key(win))
                .unwrap();
            assert_eq!(win.row_key(), expected_winner.row_key());
            let expected_count = if win.status() == RowStatus::HeightOutOfRange {
                1
            } else {
                full.rows
                    .iter()
                    .filter(|r| {
                        partition_key(r) == partition_key(win) && r.status() == win.status()
                    })
                    .count()
            };
            assert_eq!(win.matching_setup_count(), expected_count);
        }
    }

    #[test]
    fn multi_saddle_top_pitch_converts_distinct_level_rail_pitches() {
        let temp = TempDataDir::copy_from_workspace();
        temp.append_file(
            "components.toml",
            r#"
[[saddles]]
id = "test-tilted-saddle"
maker = { kind = "generic" }
rail_center_to_brp_mm = { value = 20.0, assumed = true, note = "test saddle" }
rail_center_to_sit_bones_mm = { value = -47.0, assumed = true, note = "test saddle" }
rail_to_brp_height_mm = { value = 37.25, assumed = true, note = "test saddle" }
sit_bones_elevation_mm = { value = 12.75, assumed = true, note = "test saddle" }
rail_length_mm = { value = 60.0, assumed = true, note = "test saddle" }
nose_x_mm = { value = 148.0, assumed = true, note = "test saddle" }
tail_x_mm = { value = -127.0, assumed = true, note = "test saddle" }
level_rail_pitch_deg = { value = -2.0, assumed = true, note = "distinct level_rail_pitch_deg" }
"#,
        );
        let (catalog, surveys) = load_data_dir(&temp.path).unwrap();

        let top_pitch_deg = -1.5;
        let scenario = Scenario::from_toml_str(&format!(
            r#"
[fit]
saddle_top_pitch_deg = {top_pitch_deg}
bar_heading_deg = 0.0
[fit.target]
kind = "survey"
survey = "fenrir-2026-11-30"
trial = "460mm"
hands = {{ kind = "coupled_to_brp" }}
[settings]
spacer_step_mm = 30.0
max_spacers_mm = 30.0
fork_sag_pct = 15.0
[include]
frame = ["otso-fenrir-stainless-rear"]
size = ["L"]
lower_headset_cup = ["wolf-tooth-ec44-12.25"]
fork = ["rockshox-sid-d1-110"]
seatpost = ["redshift_shockstop_pro_drop_best"]
saddle = ["sqlab_610", "test-tilted-saddle"]
stem = ["stem-market/80x+0"]
"#,
        ))
        .unwrap();

        let report = solve(&catalog, &surveys, &scenario).unwrap();
        let cases = [("sqlab_610", 5.0), ("test-tilted-saddle", -2.0)];
        for (saddle_id, level_rail_pitch_deg) in cases {
            let row = report
                .rows
                .iter()
                .find(|r| r.build().is_some_and(|b| b.saddle_id == saddle_id))
                .unwrap();
            assert_eq!(row.status(), RowStatus::Reached);
            verify_row_round_trip(&catalog, &report, row);

            let eval = evaluate_build(&catalog, row.build().unwrap()).unwrap();
            assert_close(
                &format!("{saddle_id}.dynamic_rail_pitch"),
                eval.dynamic_rail_pitch.wrapped().value(),
                level_rail_pitch_deg + top_pitch_deg,
            );
        }
    }

    #[test]
    fn signed_angle_miss_and_height_miss_signs_and_round_trip() {
        let (catalog, surveys, _) = load_workspace();
        let cases = [
            ("steeper_rear_limit", 754.0, 80.0, RowStatus::RearLimit, 1.0),
            (
                "slacker_rear_limit",
                754.0,
                65.0,
                RowStatus::RearLimit,
                -1.0,
            ),
            (
                "too_high_height",
                920.0,
                73.0,
                RowStatus::HeightOutOfRange,
                1.0,
            ),
            (
                "too_low_height",
                520.0,
                73.0,
                RowStatus::HeightOutOfRange,
                -1.0,
            ),
        ];

        for (label, brp_height_mm, brp_angle_deg, want_status, want_sign) in cases {
            let scenario = Scenario::from_toml_str(&format!(
                r#"
fork_kind = "rigid"
[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0
[fit.target]
kind = "explicit"
brp_height_mm = {brp_height_mm}
brp_angle_deg = {brp_angle_deg}
hands = {{ kind = "coupled_to_brp", brp_to_grip_delta_mm = {{ x_mm = 665.0, y_mm = 25.0 }} }}
[settings]
spacer_step_mm = 30.0
max_spacers_mm = 30.0
[include]
frame = ["surly-krampus"]
size = ["XL"]
fork = ["enve_mountain_boost-490x44"]
seatpost = ["redshift_shockstop_pro"]
stem = ["stem-market/80x+0"]
"#,
            ))
            .unwrap();
            let report = solve(&catalog, &surveys, &scenario).unwrap();
            assert!(!report.rows.is_empty(), "{label} returned no rows");
            for row in &report.rows {
                assert_eq!(row.status(), want_status, "{label} status mismatch");
                verify_row_round_trip(&catalog, &report, row);
                match row {
                    ScenarioRow::RearLimit { angle_miss_deg, .. } => {
                        assert!(
                            angle_miss_deg * want_sign > 0.0,
                            "{label}: {angle_miss_deg}"
                        );
                    }
                    ScenarioRow::HeightOutOfRange { height_miss_mm, .. } => {
                        assert!(
                            height_miss_mm * want_sign > 0.0,
                            "{label}: {height_miss_mm}"
                        );
                    }
                    _ => panic!("{label} unexpected row variant"),
                }
            }
        }
    }
}
