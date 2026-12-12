//! Self-contained Layer-3 scenario definitions, validation, and TOML loading.
//!
//! Scenarios live on disk as strict TOML files (`v2/data/scenarios/<id>.toml`,
//! where `id` matches the file stem, with no `Sourced<T>` provenance and no
//! `ref`/`inline` registry graph) and are treated as read-only inputs by the
//! CLI and web workbench.
//!
//! Candidate slot filters, numeric `[min, max]` bounds, sort criteria, and
//! grouping policies use closed Rust enums mapping 1-to-1 onto keyed TOML
//! tables (`#[serde(deny_unknown_fields)]`) rather than dynamic filter ASTs or
//! untyped dotted paths. [`Scenario`] carries zero physical or preference
//! defaults in Rust code; standard starting values live as plain data in
//! `v2/data/scenarios/*.toml`.

use std::collections::{BTreeMap, BTreeSet};
use std::fmt;
use std::path::{Path, PathBuf};

use bike::{BrpAngle, BrpPosture, Deg, FitTarget, HandRelation, Heading, Mm, Vector, World};
use data::{Catalog, CatalogFork, MakerKind, Surveys};
use serde::{Deserialize, Deserializer, Serialize, Serializer};

use crate::error::{AnalysisError, from_bike_error};
use crate::grip_oval::{GripOval, MIN_GRIP_OVAL_SEMI_AXIS_MM};

/// Two-dimensional coordinate or offset vector in millimeters.
#[derive(Copy, Clone, Debug, PartialEq, Serialize, Deserialize)]
#[serde(deny_unknown_fields)]
pub struct Vector2dMm {
    /// Horizontal component (`+X` forward) in millimeters.
    pub x_mm: f64,
    /// Vertical component (`+Y` up) in millimeters.
    pub y_mm: f64,
}

impl Vector2dMm {
    /// Converts `self` to a finite [`Vector<World>`], validating both coordinates and norm.
    fn to_world_vector(self, field: &str) -> Result<Vector<World>, AnalysisError> {
        if !self.x_mm.is_finite() || !self.y_mm.is_finite() {
            return Err(AnalysisError::Validation(format!(
                "{field} components must be finite, got ({}, {})",
                self.x_mm, self.y_mm
            )));
        }
        if !self.x_mm.hypot(self.y_mm).is_finite() {
            return Err(AnalysisError::Validation(format!(
                "{field} norm overflows finite millimeters"
            )));
        }
        Ok(Vector::new(
            Mm::try_new(self.x_mm)?,
            Mm::try_new(self.y_mm)?,
        ))
    }
}

/// Hand target relation for survey-anchored fits.
#[derive(Copy, Clone, Debug, PartialEq, Serialize, Deserialize)]
#[serde(tag = "kind", rename_all = "snake_case", deny_unknown_fields)]
pub enum SurveyHandsSpec {
    /// Moves hands rigidly with the survey trial's BRP, plus an optional hand offset shift.
    CoupledToBrp {
        /// Optional displacement applied to the survey's coupled BRP-to-grip vector.
        #[serde(default, skip_serializing_if = "Option::is_none")]
        grip_delta_mm: Option<Vector2dMm>,
    },
    /// Pins hands relative to the dynamic crank spindle from the survey, plus an optional shift.
    FixedHands {
        /// Optional displacement applied to the survey's spindle-relative grip target.
        #[serde(default, skip_serializing_if = "Option::is_none")]
        grip_delta_mm: Option<Vector2dMm>,
    },
}

/// Hand target relation for explicit non-survey fits.
#[derive(Copy, Clone, Debug, PartialEq, Serialize, Deserialize)]
#[serde(tag = "kind", rename_all = "snake_case", deny_unknown_fields)]
pub enum ExplicitHandsSpec {
    /// Locates `HandGrip` relative to each setup's placed BRP.
    CoupledToBrp {
        /// Displacement from placed BRP to target `HandGrip` in millimeters.
        brp_to_grip_delta_mm: Vector2dMm,
    },
    /// Pins `HandGrip` directly relative to the dynamic crank spindle.
    FixedHands {
        /// Target `HandGrip` displacement from the dynamic crank spindle in millimeters.
        grip_mm: Vector2dMm,
    },
}

/// Tagged fit target source so survey-relative hands cannot mix with explicit non-survey BRP.
#[derive(Clone, Debug, PartialEq, Serialize, Deserialize)]
#[serde(tag = "kind", rename_all = "snake_case", deny_unknown_fields)]
pub enum FitTargetSpec {
    /// Anchored to a workshop survey session and one of its recorded trials.
    Survey {
        /// Survey identifier in `surveys.toml`.
        survey: String,
        /// Trial label within the named survey.
        trial: String,
        /// Optional BRP angle shift beyond the trial's own delta (degrees, `+` steeper).
        #[serde(default, skip_serializing_if = "Option::is_none")]
        brp_angle_delta_deg: Option<f64>,
        /// Optional BRP height shift from the survey's measured height (millimeters).
        #[serde(default, skip_serializing_if = "Option::is_none")]
        brp_height_delta_mm: Option<f64>,
        /// Hand relation relative to the referenced survey session.
        hands: SurveyHandsSpec,
    },
    /// Direct biomechanical target without a survey reference.
    Explicit {
        /// Dynamic BB-to-BRP distance in millimeters (must be positive).
        brp_height_mm: f64,
        /// Chart-convention BRP angle about BB in degrees.
        brp_angle_deg: f64,
        /// Explicit coupled or fixed hand target.
        hands: ExplicitHandsSpec,
    },
}

/// Dynamic rider fit target and contact orientation goals.
#[derive(Clone, Debug, PartialEq, Serialize, Deserialize)]
#[serde(deny_unknown_fields)]
pub struct FitSpec {
    /// Dynamic saddle top angle from horizontal in degrees (positive nose-up; `0.0` is level).
    ///
    /// Stated against the saddle top rather than the rails because the rail pitch
    /// that levels a top is a property of each saddle: solving converts this goal
    /// per candidate saddle via its catalog `level_rail_pitch_deg` so a revised or
    /// different saddle never disagrees with the scenario, and any `assumed` level
    /// pitch surfaces automatically in `assumed_inputs`.
    pub saddle_top_pitch_deg: f64,
    /// Dynamic `HandGrip` world heading in degrees (`0.0` points level forward).
    pub bar_heading_deg: f64,
    /// Survey-anchored or explicit BRP and hand position target.
    pub target: FitTargetSpec,
}

/// Elliptical `HandGrip` acceptance region parameters in scenario TOML/JSON.
#[derive(Copy, Clone, Debug, PartialEq, Serialize, Deserialize)]
#[serde(deny_unknown_fields)]
pub struct GripOvalSpec {
    /// Minor semi-axis length in millimeters (must be `>= 1e-6`).
    pub semi_minor_mm: f64,
    /// Major semi-axis length in millimeters (must be `>= 1e-6`).
    pub semi_major_mm: f64,
    /// World heading of the major axis in degrees.
    pub major_axis_heading_deg: f64,
}

impl GripOvalSpec {
    /// Validates oval dimensions and converts to a Layer-3 [`GripOval`].
    ///
    /// # Errors
    ///
    /// Returns [`AnalysisError::Validation`] if either semi-axis is non-finite or below
    /// `1e-6 mm`, or if `major_axis_heading_deg` is non-finite.
    pub fn to_grip_oval(self) -> Result<GripOval, AnalysisError> {
        if !self.semi_minor_mm.is_finite()
            || self.semi_minor_mm < MIN_GRIP_OVAL_SEMI_AXIS_MM
            || !(1.0 / self.semi_minor_mm).is_finite()
        {
            return Err(AnalysisError::Validation(format!(
                "settings.grip_oval.semi_minor_mm must be finite and >= {MIN_GRIP_OVAL_SEMI_AXIS_MM}, got {}",
                self.semi_minor_mm
            )));
        }
        if !self.semi_major_mm.is_finite()
            || self.semi_major_mm < MIN_GRIP_OVAL_SEMI_AXIS_MM
            || !(1.0 / self.semi_major_mm).is_finite()
        {
            return Err(AnalysisError::Validation(format!(
                "settings.grip_oval.semi_major_mm must be finite and >= {MIN_GRIP_OVAL_SEMI_AXIS_MM}, got {}",
                self.semi_major_mm
            )));
        }
        if !self.major_axis_heading_deg.is_finite() {
            return Err(AnalysisError::Validation(format!(
                "settings.grip_oval.major_axis_heading_deg must be finite, got {}",
                self.major_axis_heading_deg
            )));
        }
        let oval = GripOval {
            semi_minor: Mm::try_new(self.semi_minor_mm)?,
            semi_major: Mm::try_new(self.semi_major_mm)?,
            major_axis_heading: Heading::new(Deg::try_new(self.major_axis_heading_deg)?),
        };
        oval.validate().map_err(|err| match err {
            bike::BikeError::InvalidInput(msg) => AnalysisError::Validation(msg),
            other => from_bike_error(other),
        })?;
        Ok(oval)
    }
}

/// Evaluation settings supplied by a [`Scenario`] without hardcoded defaults in code.
///
/// `spacer_step_mm >= 1.0` bounds cockpit search fan-out. `fork_sag_pct` and
/// `eccentric_bb_step_deg` follow clause independence: each is required only
/// when suspension forks or eccentric bottom brackets survive candidate filters,
/// and harmlessly unused otherwise.
#[derive(Copy, Clone, Debug, PartialEq, Serialize, Deserialize)]
#[serde(deny_unknown_fields)]
pub struct ScenarioSettings {
    /// Steerer spacer search step size in millimeters (`>= 1.0`).
    pub spacer_step_mm: f64,
    /// Maximum allowed spacer stack beneath the stem in millimeters (`[0.0, 100.0]`).
    pub max_spacers_mm: f64,
    /// Suspension fork sag percentage in `[0.0, 100.0]`, required when suspension forks match.
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub fork_sag_pct: Option<f64>,
    /// Eccentric BB angular sweep step in degrees (`>= 0.5`), required when eccentric BBs match.
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub eccentric_bb_step_deg: Option<f64>,
    /// Optional hand acceptance oval classifying `Reached` vs. `HandsOutOfRange`.
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub grip_oval: Option<GripOvalSpec>,
}

/// Bicycle component slots available for filtering in `[include]`, `[exclude]`, and `[maker]`.
#[derive(Copy, Clone, Debug, PartialEq, Eq, PartialOrd, Ord, Hash, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub enum PartSlot {
    /// Frame model slot (`frames.toml`).
    Frame,
    /// Bottom bracket slot (`components.toml`).
    BottomBracket,
    /// Lower headset cup slot (`components.toml`).
    LowerHeadsetCup,
    /// Upper headset slot (`components.toml`).
    UpperHeadset,
    /// Fork slot (`forks.toml`).
    Fork,
    /// Rear wheel slot (`components.toml`).
    RearWheel,
    /// Front wheel slot (`components.toml`).
    FrontWheel,
    /// Seatpost slot (`seatposts.toml`).
    Seatpost,
    /// Saddle slot (`components.toml`).
    Saddle,
    /// Stem slot (`components.toml`).
    Stem,
    /// Handlebar slot (`components.toml`).
    Handlebar,
}

impl PartSlot {
    /// Lowercase snake-case slot key matching TOML `[include]`, `[exclude]`, and `[maker]`.
    #[must_use]
    pub const fn as_str(self) -> &'static str {
        match self {
            Self::Frame => "frame",
            Self::BottomBracket => "bottom_bracket",
            Self::LowerHeadsetCup => "lower_headset_cup",
            Self::UpperHeadset => "upper_headset",
            Self::Fork => "fork",
            Self::RearWheel => "rear_wheel",
            Self::FrontWheel => "front_wheel",
            Self::Seatpost => "seatpost",
            Self::Saddle => "saddle",
            Self::Stem => "stem",
            Self::Handlebar => "handlebar",
        }
    }
}

impl fmt::Display for PartSlot {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str(self.as_str())
    }
}

/// Inclusion or exclusion filter over catalog identifiers or frame size labels.
#[derive(Clone, Debug, PartialEq, Eq)]
pub enum SlotFilter {
    /// Keep only items whose identifier or label belongs to this non-empty set.
    IncludeOnly(BTreeSet<String>),
    /// Drop items whose identifier or label belongs to this non-empty set.
    Exclude(BTreeSet<String>),
}

impl SlotFilter {
    /// Returns `true` when `candidate` passes this filter.
    #[must_use]
    pub fn matches(&self, candidate: &str) -> bool {
        match self {
            Self::IncludeOnly(ids) => ids.contains(candidate),
            Self::Exclude(ids) => !ids.contains(candidate),
        }
    }

    /// Borrows the underlying identifier or label set.
    #[must_use]
    pub const fn values(&self) -> &BTreeSet<String> {
        match self {
            Self::IncludeOnly(ids) | Self::Exclude(ids) => ids,
        }
    }
}

/// Fork construction filter (`rigid` or `suspension`).
#[derive(Copy, Clone, Debug, PartialEq, Eq, PartialOrd, Ord, Hash, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub enum ForkKind {
    /// Unsprung rigid fork without suspension travel.
    Rigid,
    /// Telescoping suspension fork with travel and scenario sag.
    Suspension,
}

/// Fit-result classification ordered from passing tier to deepest miss tier.
#[derive(Copy, Clone, Debug, PartialEq, Eq, PartialOrd, Ord, Hash, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub enum RowStatus {
    /// Rear BRP reached and `HandGrip` landed inside the active `grip_oval` (or no oval set).
    Reached,
    /// Rear BRP reached, but `HandGrip` fell outside the active `grip_oval`.
    HandsOutOfRange,
    /// Target BRP height was in range, but seatpost/saddle limits prevented reaching the target angle.
    RearLimit,
    /// Target BRP height fell outside the rear parallelogram at every bottom bracket angle.
    HeightOutOfRange,
}

/// Closed set of numeric quantities available in `[bounds.<axis>]` and `order_by`.
#[derive(Copy, Clone, Debug, PartialEq, Eq, PartialOrd, Ord, Hash, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub enum MetricAxis {
    /// Stem extension length in millimeters.
    StemLengthMm,
    /// Signed stem angle in degrees.
    StemAngleDeg,
    /// Stem spacer stack in millimeters.
    SpacersMm,
    /// Minimum remaining seatpost insertion margin (`min(to_min, to_max)`) in millimeters.
    SeatInsertionMarginMm,
    /// Minimum remaining saddle rail travel margin (`min(to_min, to_max)`) in millimeters.
    RailMarginMm,
    /// Normalized elliptical hand error radius (`<= 1.0` inside `grip_oval`).
    GripOvalR,
    /// Euclidean hand-grip miss distance in millimeters.
    GripMissDistanceMm,
    /// Forward BRP angular room from target/placed BRP to `max_brp_angle` in degrees.
    BrpForwardRoomDeg,
    /// Rearward BRP angular room from `min_brp_angle` to target/placed BRP in degrees.
    BrpRearwardRoomDeg,
    /// Dynamic mechanical trail in millimeters.
    DynamicTrailMm,
    /// Dynamic crank spindle height above ground in millimeters.
    DynamicBbHeightMm,
    /// Dynamic leveled head tube angle in degrees.
    DynamicHeadTubeAngleDeg,
    /// Dynamic horizontal effective top tube in millimeters.
    DynamicEffectiveTopTubeMm,
}

impl MetricAxis {
    /// Returns `true` when this axis exists only on setups and not on `HeightOutOfRange` rows.
    #[must_use]
    pub const fn is_setup_only(self) -> bool {
        !matches!(
            self,
            Self::DynamicTrailMm
                | Self::DynamicBbHeightMm
                | Self::DynamicHeadTubeAngleDeg
                | Self::DynamicEffectiveTopTubeMm
        )
    }
}

/// Inclusive `[min, max]` filter bounds for one [`MetricAxis`].
#[derive(Copy, Clone, Debug, PartialEq, Serialize, Deserialize)]
#[serde(deny_unknown_fields)]
pub struct NumericBounds {
    /// Optional inclusive lower bound.
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub min: Option<f64>,
    /// Optional inclusive upper bound.
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub max: Option<f64>,
}

impl NumericBounds {
    /// Returns `true` when `value` is finite and satisfies every present bound.
    #[must_use]
    pub fn contains(self, value: f64) -> bool {
        value.is_finite()
            && self.min.is_none_or(|min| value >= min)
            && self.max.is_none_or(|max| value <= max)
    }
}

/// Sort direction for one [`OrderKey`].
#[derive(Copy, Clone, Debug, PartialEq, Eq, PartialOrd, Ord, Hash, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub enum SortDirection {
    /// Smallest numeric value first.
    Asc,
    /// Largest numeric value first.
    Desc,
}

/// Single sort criterion pairing a [`MetricAxis`] with a [`SortDirection`].
#[derive(Copy, Clone, Debug, PartialEq, Eq, Serialize, Deserialize)]
#[serde(deny_unknown_fields)]
pub struct OrderKey {
    /// Numeric axis evaluated for sorting within each status tier.
    pub axis: MetricAxis,
    /// Ascending or descending sort direction.
    pub direction: SortDirection,
}

/// Post-filter grouping policy selecting one representative setup per partition.
///
/// Partitioned `PerFrameSize*` policies require a non-empty `order_by` list so
/// picking one representative never falls back to arbitrary alphabetical IDs.
/// Grouping runs after all filters, bounds, and status-tier sorting, ensuring a
/// `Reached` setup always wins over a `HandsOutOfRange` or `RearLimit` miss when
/// one exists.
#[derive(
    Copy, Clone, Debug, Default, PartialEq, Eq, PartialOrd, Ord, Hash, Serialize, Deserialize,
)]
#[serde(rename_all = "snake_case")]
pub enum DistinctPolicy {
    /// Keep every matching setup without partition grouping.
    #[default]
    AllSetups,
    /// Keep the top-ranked matching setup for each `(frame_id, size)` partition.
    PerFrameSize,
    /// Keep the top-ranked matching setup for each `(frame_id, size, fork_id)` partition.
    PerFrameSizeAndFork,
    /// Keep the top-ranked matching setup for each `(frame_id, size, seatpost_id)` partition.
    PerFrameSizeAndSeatpost,
}

/// Hand relation summary carried by [`ResolvedFitTarget`].
#[derive(Copy, Clone, Debug, PartialEq, Serialize, Deserialize)]
#[serde(tag = "kind", rename_all = "snake_case", deny_unknown_fields)]
pub enum ResolvedHandsRelation {
    /// Hand target coupled rigidly to placed BRP.
    CoupledToBrp {
        /// Displacement from BRP to target `HandGrip` in millimeters.
        brp_to_grip_delta_mm: Vector2dMm,
        /// Euclidean BRP-to-grip distance in millimeters.
        distance_mm: f64,
        /// World elevation heading from BRP to target `HandGrip` in degrees.
        elevation_angle_deg: f64,
    },
    /// Hand target pinned relative to the dynamic crank spindle.
    FixedHands,
}

/// Concrete dynamic fit target resolved from a [`Scenario`]'s [`FitSpec`] and [`Surveys`].
#[derive(Copy, Clone, Debug, PartialEq, Serialize, Deserialize)]
#[serde(deny_unknown_fields)]
pub struct ResolvedFitTarget {
    /// Dynamic BB-to-BRP distance in millimeters.
    pub brp_height_mm: f64,
    /// Dynamic chart-convention BRP angle about BB in degrees.
    pub brp_angle_deg: f64,
    /// Dynamic spindle-relative BRP coordinates in millimeters.
    pub brp_mm: Vector2dMm,
    /// Dynamic spindle-relative effective target `HandGrip` coordinates at `brp_mm`.
    pub grip_mm: Vector2dMm,
    /// Whether `HandGrip` couples to placed BRP or stays fixed to the crank spindle.
    pub hands_relation: ResolvedHandsRelation,
    /// Dynamic saddle top pitch goal from horizontal in degrees (positive nose-up).
    pub saddle_top_pitch_deg: f64,
    /// Dynamic `HandGrip` heading goal in degrees.
    pub bar_heading_deg: f64,
}

impl ResolvedFitTarget {
    /// Reconstructs the Layer-2 [`FitTarget`] represented by `self`.
    ///
    /// # Errors
    ///
    /// Returns [`AnalysisError::Validation`] if any stored dimension is non-finite,
    /// out of domain bounds, or overflows effective hand coordinates.
    pub fn to_fit_target(self) -> Result<FitTarget, AnalysisError> {
        check_finite("brp_height_mm", self.brp_height_mm)?;
        if self.brp_height_mm <= 0.0 {
            return Err(AnalysisError::Validation(format!(
                "brp_height_mm must be positive, got {}",
                self.brp_height_mm
            )));
        }
        check_finite("brp_angle_deg", self.brp_angle_deg)?;
        let height = Mm::try_new(self.brp_height_mm)?;
        let angle = BrpAngle::try_new(self.brp_angle_deg)?;
        let brp = BrpPosture::new(height, angle).map_err(|err| match err {
            bike::BikeError::InvalidInput(msg) => AnalysisError::Validation(msg),
            other => from_bike_error(other),
        })?;
        let hands = match self.hands_relation {
            ResolvedHandsRelation::CoupledToBrp {
                distance_mm,
                elevation_angle_deg,
                ..
            } => {
                check_finite("distance_mm", distance_mm)?;
                if distance_mm < 0.0 {
                    return Err(AnalysisError::Validation(format!(
                        "distance_mm must be non-negative, got {distance_mm}"
                    )));
                }
                check_finite("elevation_angle_deg", elevation_angle_deg)?;
                HandRelation::CoupledToBrp {
                    distance: Mm::try_new(distance_mm)?,
                    elevation_angle: Deg::try_new(elevation_angle_deg)?,
                }
            }
            ResolvedHandsRelation::FixedHands => HandRelation::FixedHands {
                grip_offset: self.grip_mm.to_world_vector("grip_mm")?,
            },
        };
        let target = FitTarget { brp, hands };
        ensure_finite_target_sum(&target)?;
        Ok(target)
    }

    /// Returns [`Self::saddle_top_pitch_deg`] as a validated [`Deg`].
    ///
    /// # Errors
    ///
    /// Returns [`AnalysisError::Bike`] if non-finite.
    pub fn saddle_top_pitch(self) -> Result<Deg, AnalysisError> {
        Ok(Deg::try_new(self.saddle_top_pitch_deg)?)
    }

    /// Returns [`Self::bar_heading_deg`] as a validated [`Heading<World>`].
    ///
    /// # Errors
    ///
    /// Returns [`AnalysisError::Bike`] if non-finite.
    pub fn bar_heading(self) -> Result<Heading<World>, AnalysisError> {
        Ok(Heading::new(Deg::try_new(self.bar_heading_deg)?))
    }
}

/// Complete Layer-3 query specification with zero physical or preference defaults in code.
#[derive(Clone, Debug, PartialEq)]
pub struct Scenario {
    /// Dynamic BRP, hand relation, and contact orientation goals.
    pub fit: FitSpec,
    /// Solver discretization, sag, and optional grip acceptance oval.
    pub settings: ScenarioSettings,
    /// Per-slot include/exclude catalog ID filters (`[include]` / `[exclude]`).
    pub slot_filters: BTreeMap<PartSlot, SlotFilter>,
    /// Optional include/exclude filter over frame size labels (`size = [...]`).
    pub frame_sizes: Option<SlotFilter>,
    /// Optional rigid vs. suspension fork filter.
    pub fork_kind: Option<ForkKind>,
    /// Per-slot maker kind filter (`[maker]`).
    pub maker_kinds: BTreeMap<PartSlot, MakerKind>,
    /// Optional multi-value outcome tier filter (`status = [...]`).
    pub status: Option<BTreeSet<RowStatus>>,
    /// Per-axis inclusive numeric filters (`[bounds.<axis>]`).
    pub bounds: BTreeMap<MetricAxis, NumericBounds>,
    /// Ordered sort keys applied within each status tier.
    pub order_by: Vec<OrderKey>,
    /// Optional partition grouping applied after filtering and status-tier sorting.
    pub distinct_by: DistinctPolicy,
    /// Optional row count cap applied after grouping.
    pub limit: Option<usize>,
}

/// Saved scenario file schema wrapping a [`Scenario`] with metadata.
#[derive(Clone, Debug, PartialEq)]
pub struct SavedScenario {
    /// Scenario identifier (must match the `.toml` file stem on disk).
    pub id: String,
    /// Human-readable scenario name.
    pub name: String,
    /// Optional notes explaining what the scenario asks or demonstrates.
    pub notes: Option<String>,
    /// Validated scenario query definition.
    pub scenario: Scenario,
}

/// On-disk scenario file paired with its filesystem path and raw TOML source.
#[derive(Clone, Debug, PartialEq)]
pub struct LoadedScenarioFile {
    /// Filesystem path of the loaded `.toml` file.
    pub path: PathBuf,
    /// Exact raw TOML file contents read from disk.
    pub raw_toml: String,
    /// Parsed and validated saved scenario.
    pub saved: SavedScenario,
}

impl LoadedScenarioFile {
    /// Scenario identifier matching the file stem.
    #[must_use]
    pub fn id(&self) -> &str {
        &self.saved.id
    }

    /// Human-readable scenario name.
    #[must_use]
    pub fn name(&self) -> &str {
        &self.saved.name
    }

    /// Optional scenario notes.
    #[must_use]
    pub fn notes(&self) -> Option<&str> {
        self.saved.notes.as_deref()
    }

    /// Underlying [`Scenario`] specification.
    #[must_use]
    pub const fn scenario(&self) -> &Scenario {
        &self.saved.scenario
    }
}

#[derive(Clone, Debug, Default, PartialEq, Eq, Serialize, Deserialize)]
#[serde(deny_unknown_fields)]
struct RawSlotFilterTable {
    #[serde(default, skip_serializing_if = "Option::is_none")]
    frame: Option<Vec<String>>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    size: Option<Vec<String>>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    bottom_bracket: Option<Vec<String>>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    lower_headset_cup: Option<Vec<String>>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    upper_headset: Option<Vec<String>>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    fork: Option<Vec<String>>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    rear_wheel: Option<Vec<String>>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    front_wheel: Option<Vec<String>>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    seatpost: Option<Vec<String>>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    saddle: Option<Vec<String>>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    stem: Option<Vec<String>>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    handlebar: Option<Vec<String>>,
}

impl RawSlotFilterTable {
    fn is_empty(&self) -> bool {
        self.frame.is_none()
            && self.size.is_none()
            && self.bottom_bracket.is_none()
            && self.lower_headset_cup.is_none()
            && self.upper_headset.is_none()
            && self.fork.is_none()
            && self.rear_wheel.is_none()
            && self.front_wheel.is_none()
            && self.seatpost.is_none()
            && self.saddle.is_none()
            && self.stem.is_none()
            && self.handlebar.is_none()
    }

    fn slot_entries(&self) -> [(PartSlot, &Option<Vec<String>>); 11] {
        [
            (PartSlot::Frame, &self.frame),
            (PartSlot::BottomBracket, &self.bottom_bracket),
            (PartSlot::LowerHeadsetCup, &self.lower_headset_cup),
            (PartSlot::UpperHeadset, &self.upper_headset),
            (PartSlot::Fork, &self.fork),
            (PartSlot::RearWheel, &self.rear_wheel),
            (PartSlot::FrontWheel, &self.front_wheel),
            (PartSlot::Seatpost, &self.seatpost),
            (PartSlot::Saddle, &self.saddle),
            (PartSlot::Stem, &self.stem),
            (PartSlot::Handlebar, &self.handlebar),
        ]
    }

    fn set_slot(&mut self, slot: PartSlot, values: Vec<String>) {
        match slot {
            PartSlot::Frame => self.frame = Some(values),
            PartSlot::BottomBracket => self.bottom_bracket = Some(values),
            PartSlot::LowerHeadsetCup => self.lower_headset_cup = Some(values),
            PartSlot::UpperHeadset => self.upper_headset = Some(values),
            PartSlot::Fork => self.fork = Some(values),
            PartSlot::RearWheel => self.rear_wheel = Some(values),
            PartSlot::FrontWheel => self.front_wheel = Some(values),
            PartSlot::Seatpost => self.seatpost = Some(values),
            PartSlot::Saddle => self.saddle = Some(values),
            PartSlot::Stem => self.stem = Some(values),
            PartSlot::Handlebar => self.handlebar = Some(values),
        }
    }
}

fn is_all_setups(policy: &DistinctPolicy) -> bool {
    *policy == DistinctPolicy::AllSetups
}

// Keep primitive/scalar fields before table fields and `order_by` (array of tables) last so
// `toml::to_string` never triggers `ValueAfterTable`.
#[derive(Clone, Debug, Serialize, Deserialize)]
#[serde(deny_unknown_fields)]
struct RawScenario {
    #[serde(default, skip_serializing_if = "Option::is_none")]
    fork_kind: Option<ForkKind>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    status: Option<BTreeSet<RowStatus>>,
    #[serde(default, skip_serializing_if = "is_all_setups")]
    distinct_by: DistinctPolicy,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    limit: Option<usize>,
    fit: FitSpec,
    settings: ScenarioSettings,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    include: Option<RawSlotFilterTable>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    exclude: Option<RawSlotFilterTable>,
    #[serde(default, skip_serializing_if = "BTreeMap::is_empty")]
    maker: BTreeMap<PartSlot, MakerKind>,
    #[serde(default, skip_serializing_if = "BTreeMap::is_empty")]
    bounds: BTreeMap<MetricAxis, NumericBounds>,
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    order_by: Vec<OrderKey>,
}

#[derive(Clone, Debug, Serialize, Deserialize)]
#[serde(deny_unknown_fields)]
struct RawSavedScenario {
    id: String,
    name: String,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    notes: Option<String>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    fork_kind: Option<ForkKind>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    status: Option<BTreeSet<RowStatus>>,
    #[serde(default, skip_serializing_if = "is_all_setups")]
    distinct_by: DistinctPolicy,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    limit: Option<usize>,
    fit: FitSpec,
    settings: ScenarioSettings,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    include: Option<RawSlotFilterTable>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    exclude: Option<RawSlotFilterTable>,
    #[serde(default, skip_serializing_if = "BTreeMap::is_empty")]
    maker: BTreeMap<PartSlot, MakerKind>,
    #[serde(default, skip_serializing_if = "BTreeMap::is_empty")]
    bounds: BTreeMap<MetricAxis, NumericBounds>,
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    order_by: Vec<OrderKey>,
}

impl RawSavedScenario {
    fn split(self) -> (String, String, Option<String>, RawScenario) {
        let raw_scenario = RawScenario {
            fork_kind: self.fork_kind,
            status: self.status,
            distinct_by: self.distinct_by,
            limit: self.limit,
            fit: self.fit,
            settings: self.settings,
            include: self.include,
            exclude: self.exclude,
            maker: self.maker,
            bounds: self.bounds,
            order_by: self.order_by,
        };
        (self.id, self.name, self.notes, raw_scenario)
    }

    fn from_saved(saved: &SavedScenario) -> Self {
        let raw = RawScenario::from_scenario(&saved.scenario);
        Self {
            id: saved.id.clone(),
            name: saved.name.clone(),
            notes: saved.notes.clone(),
            fork_kind: raw.fork_kind,
            status: raw.status,
            distinct_by: raw.distinct_by,
            limit: raw.limit,
            fit: raw.fit,
            settings: raw.settings,
            include: raw.include,
            exclude: raw.exclude,
            maker: raw.maker,
            bounds: raw.bounds,
            order_by: raw.order_by,
        }
    }
}

impl RawScenario {
    fn from_scenario(scenario: &Scenario) -> Self {
        let mut include = RawSlotFilterTable::default();
        let mut exclude = RawSlotFilterTable::default();
        for (&slot, filter) in &scenario.slot_filters {
            let values: Vec<String> = filter.values().iter().cloned().collect();
            match filter {
                SlotFilter::IncludeOnly(_) => include.set_slot(slot, values),
                SlotFilter::Exclude(_) => exclude.set_slot(slot, values),
            }
        }
        if let Some(size_filter) = &scenario.frame_sizes {
            let values: Vec<String> = size_filter.values().iter().cloned().collect();
            match size_filter {
                SlotFilter::IncludeOnly(_) => include.size = Some(values),
                SlotFilter::Exclude(_) => exclude.size = Some(values),
            }
        }

        Self {
            fork_kind: scenario.fork_kind,
            status: scenario.status.clone(),
            distinct_by: scenario.distinct_by,
            limit: scenario.limit,
            fit: scenario.fit.clone(),
            settings: scenario.settings,
            include: (!include.is_empty()).then_some(include),
            exclude: (!exclude.is_empty()).then_some(exclude),
            maker: scenario.maker_kinds.clone(),
            bounds: scenario.bounds.clone(),
            order_by: scenario.order_by.clone(),
        }
    }

    fn into_scenario(self) -> Result<Scenario, AnalysisError> {
        let mut slot_filters = BTreeMap::new();
        let mut inc_slots = BTreeSet::new();

        if let Some(inc) = &self.include {
            if inc.is_empty() {
                return Err(AnalysisError::Validation(
                    "[include] table cannot be empty when specified".into(),
                ));
            }
            for (slot, list_opt) in inc.slot_entries() {
                if let Some(list) = list_opt {
                    let set = parse_non_empty_filter_list(&format!("include.{slot}"), list)?;
                    inc_slots.insert(slot);
                    slot_filters.insert(slot, SlotFilter::IncludeOnly(set));
                }
            }
        }
        if let Some(exc) = &self.exclude {
            if exc.is_empty() {
                return Err(AnalysisError::Validation(
                    "[exclude] table cannot be empty when specified".into(),
                ));
            }
            for (slot, list_opt) in exc.slot_entries() {
                if let Some(list) = list_opt {
                    if inc_slots.contains(&slot) {
                        return Err(AnalysisError::Validation(format!(
                            "slot {slot:?} cannot appear in both [include] and [exclude]"
                        )));
                    }
                    let set = parse_non_empty_filter_list(&format!("exclude.{slot}"), list)?;
                    slot_filters.insert(slot, SlotFilter::Exclude(set));
                }
            }
        }

        let inc_size = self
            .include
            .as_ref()
            .and_then(|inc| inc.size.as_ref())
            .map(|list| parse_non_empty_filter_list("include.size", list))
            .transpose()?;
        let exc_size = self
            .exclude
            .as_ref()
            .and_then(|exc| exc.size.as_ref())
            .map(|list| parse_non_empty_filter_list("exclude.size", list))
            .transpose()?;

        let frame_sizes = match (inc_size, exc_size) {
            (Some(_), Some(_)) => {
                return Err(AnalysisError::Validation(
                    "\"size\" cannot appear in both [include] and [exclude]".into(),
                ));
            }
            (Some(set), None) => Some(SlotFilter::IncludeOnly(set)),
            (None, Some(set)) => Some(SlotFilter::Exclude(set)),
            (None, None) => None,
        };

        let scenario = Scenario {
            fit: self.fit,
            settings: self.settings,
            slot_filters,
            frame_sizes,
            fork_kind: self.fork_kind,
            maker_kinds: self.maker,
            status: self.status,
            bounds: self.bounds,
            order_by: self.order_by,
            distinct_by: self.distinct_by,
            limit: self.limit,
        };
        scenario.validate_rules()?;
        Ok(scenario)
    }
}

impl Serialize for Scenario {
    fn serialize<S: Serializer>(&self, serializer: S) -> Result<S::Ok, S::Error> {
        RawScenario::from_scenario(self).serialize(serializer)
    }
}

impl<'de> Deserialize<'de> for Scenario {
    fn deserialize<D: Deserializer<'de>>(deserializer: D) -> Result<Self, D::Error> {
        let raw = RawScenario::deserialize(deserializer)?;
        raw.into_scenario().map_err(serde::de::Error::custom)
    }
}

impl Serialize for SavedScenario {
    fn serialize<S: Serializer>(&self, serializer: S) -> Result<S::Ok, S::Error> {
        RawSavedScenario::from_saved(self).serialize(serializer)
    }
}

impl<'de> Deserialize<'de> for SavedScenario {
    fn deserialize<D: Deserializer<'de>>(deserializer: D) -> Result<Self, D::Error> {
        let raw = RawSavedScenario::deserialize(deserializer)?;
        Self::from_raw(raw).map_err(serde::de::Error::custom)
    }
}

fn parse_non_empty_filter_list(
    field: &str,
    values: &[String],
) -> Result<BTreeSet<String>, AnalysisError> {
    if values.is_empty() {
        return Err(AnalysisError::Validation(format!(
            "{field} filter list cannot be empty"
        )));
    }
    let mut set = BTreeSet::new();
    for raw in values {
        let trimmed = raw.trim();
        if trimmed.is_empty() {
            return Err(AnalysisError::Validation(format!(
                "{field} filter cannot contain blank identifiers"
            )));
        }
        set.insert(trimmed.to_owned());
    }
    Ok(set)
}

fn non_empty_trimmed(field: &str, raw: &str) -> Result<String, AnalysisError> {
    let trimmed = raw.trim();
    if trimmed.is_empty() {
        return Err(AnalysisError::Validation(format!(
            "{field} cannot be empty"
        )));
    }
    Ok(trimmed.to_owned())
}

fn validate_scenario_id(raw: &str) -> Result<String, AnalysisError> {
    if raw.is_empty() {
        return Err(AnalysisError::Validation("id cannot be empty".into()));
    }
    if raw != raw.trim() {
        return Err(AnalysisError::Validation(format!(
            "id {raw:?} cannot have leading or trailing whitespace"
        )));
    }
    if !raw
        .bytes()
        .all(|b| b.is_ascii_alphanumeric() || b == b'_' || b == b'-')
    {
        return Err(AnalysisError::Validation(format!(
            "id {raw:?} may only contain ASCII letters, digits, '_', and '-'"
        )));
    }
    Ok(raw.to_owned())
}

fn check_finite(field: &str, value: f64) -> Result<(), AnalysisError> {
    if !value.is_finite() {
        return Err(AnalysisError::Validation(format!(
            "{field} must be finite, got {value}"
        )));
    }
    Ok(())
}

impl Scenario {
    /// Parses and validates a standalone [`Scenario`] from a TOML string.
    ///
    /// # Errors
    ///
    /// Returns [`AnalysisError::Toml`] if TOML parsing fails (including unknown fields), or
    /// [`AnalysisError::Validation`] if filters, bounds, settings, or ordering rules are invalid.
    pub fn from_toml_str(text: &str) -> Result<Self, AnalysisError> {
        let raw: RawScenario = toml::from_str(text).map_err(|source| AnalysisError::Toml {
            path: PathBuf::from("<scenario>"),
            source,
        })?;
        raw.into_scenario()
    }

    /// Validates all self-contained scenario rules without needing `&Catalog` or `&Surveys`.
    ///
    /// # Errors
    ///
    /// Returns [`AnalysisError::Validation`] when numeric settings, fit numbers, bounds,
    /// filters, status selection, `grip_oval` dependencies, `distinct_by` / `order_by` pairing,
    /// or `limit` violate scenario invariants.
    pub fn validate_rules(&self) -> Result<(), AnalysisError> {
        check_finite("fit.saddle_top_pitch_deg", self.fit.saddle_top_pitch_deg)?;
        check_finite("fit.bar_heading_deg", self.fit.bar_heading_deg)?;

        match &self.fit.target {
            FitTargetSpec::Survey {
                survey,
                trial,
                brp_angle_delta_deg,
                brp_height_delta_mm,
                hands,
            } => {
                non_empty_trimmed("fit.target.survey", survey)?;
                non_empty_trimmed("fit.target.trial", trial)?;
                if let Some(delta) = brp_angle_delta_deg {
                    check_finite("fit.target.brp_angle_delta_deg", *delta)?;
                }
                if let Some(delta) = brp_height_delta_mm {
                    check_finite("fit.target.brp_height_delta_mm", *delta)?;
                }
                match hands {
                    SurveyHandsSpec::CoupledToBrp { grip_delta_mm }
                    | SurveyHandsSpec::FixedHands { grip_delta_mm } => {
                        if let Some(vec) = grip_delta_mm {
                            let _ = vec.to_world_vector("fit.target.hands.grip_delta_mm")?;
                        }
                    }
                }
            }
            FitTargetSpec::Explicit {
                brp_height_mm,
                brp_angle_deg,
                hands,
            } => {
                check_finite("fit.target.brp_height_mm", *brp_height_mm)?;
                if *brp_height_mm <= 0.0 {
                    return Err(AnalysisError::Validation(format!(
                        "fit.target.brp_height_mm must be positive, got {brp_height_mm}"
                    )));
                }
                check_finite("fit.target.brp_angle_deg", *brp_angle_deg)?;
                match hands {
                    ExplicitHandsSpec::CoupledToBrp {
                        brp_to_grip_delta_mm,
                    } => {
                        let brp_offset = BrpPosture::new(
                            Mm::try_new(*brp_height_mm)?,
                            BrpAngle::try_new(*brp_angle_deg)?,
                        )
                        .map_err(|err| match err {
                            bike::BikeError::InvalidInput(msg) => AnalysisError::Validation(msg),
                            other => from_bike_error(other),
                        })?
                        .offset();
                        let delta = brp_to_grip_delta_mm
                            .to_world_vector("fit.target.hands.brp_to_grip_delta_mm")?;
                        let _ = add_world_vectors(brp_offset, delta, "effective hand target")?;
                    }
                    ExplicitHandsSpec::FixedHands { grip_mm } => {
                        let _ = grip_mm.to_world_vector("fit.target.hands.grip_mm")?;
                    }
                }
            }
        }

        check_finite("settings.spacer_step_mm", self.settings.spacer_step_mm)?;
        if self.settings.spacer_step_mm < 1.0 {
            return Err(AnalysisError::Validation(format!(
                "settings.spacer_step_mm must be >= 1.0, got {}",
                self.settings.spacer_step_mm
            )));
        }

        check_finite("settings.max_spacers_mm", self.settings.max_spacers_mm)?;
        if !(0.0..=100.0).contains(&self.settings.max_spacers_mm) {
            return Err(AnalysisError::Validation(format!(
                "settings.max_spacers_mm must be in [0.0, 100.0], got {}",
                self.settings.max_spacers_mm
            )));
        }

        if let Some(sag) = self.settings.fork_sag_pct {
            check_finite("settings.fork_sag_pct", sag)?;
            if !(0.0..=100.0).contains(&sag) {
                return Err(AnalysisError::Validation(format!(
                    "settings.fork_sag_pct must be in [0.0, 100.0], got {sag}"
                )));
            }
        }

        if let Some(step) = self.settings.eccentric_bb_step_deg {
            check_finite("settings.eccentric_bb_step_deg", step)?;
            if step < 0.5 {
                return Err(AnalysisError::Validation(format!(
                    "settings.eccentric_bb_step_deg must be >= 0.5, got {step}"
                )));
            }
        }

        if let Some(oval) = self.settings.grip_oval {
            let _ = oval.to_grip_oval()?;
        }

        for (slot, filter) in &self.slot_filters {
            if filter.values().is_empty() {
                return Err(AnalysisError::Validation(format!(
                    "slot filter for {slot} cannot be empty"
                )));
            }
        }
        if let Some(size_filter) = &self.frame_sizes
            && size_filter.values().is_empty()
        {
            return Err(AnalysisError::Validation(
                "frame_sizes filter cannot be empty".into(),
            ));
        }

        if let Some(status_set) = &self.status
            && status_set.is_empty()
        {
            return Err(AnalysisError::Validation(
                "status filter cannot be empty when specified".into(),
            ));
        }

        for (&axis, bounds) in &self.bounds {
            if bounds.min.is_none() && bounds.max.is_none() {
                return Err(AnalysisError::Validation(format!(
                    "bounds.{axis:?} must specify at least one of min or max"
                )));
            }
            if let Some(min) = bounds.min {
                check_finite("bounds.min", min)?;
            }
            if let Some(max) = bounds.max {
                check_finite("bounds.max", max)?;
            }
            if let (Some(min), Some(max)) = (bounds.min, bounds.max)
                && min > max
            {
                return Err(AnalysisError::Validation(format!(
                    "bounds.{axis:?} has min ({min}) > max ({max})"
                )));
            }
        }

        let uses_grip_oval_r = self.bounds.contains_key(&MetricAxis::GripOvalR)
            || self
                .order_by
                .iter()
                .any(|key| key.axis == MetricAxis::GripOvalR);
        if uses_grip_oval_r && self.settings.grip_oval.is_none() {
            return Err(AnalysisError::Validation(
                "grip_oval_r in bounds or order_by requires settings.grip_oval".into(),
            ));
        }

        if self.distinct_by != DistinctPolicy::AllSetups && self.order_by.is_empty() {
            return Err(AnalysisError::Validation(format!(
                "distinct_by {:?} requires a non-empty order_by list",
                self.distinct_by
            )));
        }

        if let Some(limit) = self.limit
            && limit == 0
        {
            return Err(AnalysisError::Validation("limit must be >= 1".into()));
        }

        Ok(())
    }

    /// Validates `self` against `catalog` and `surveys`, including all filter IDs and targets.
    ///
    /// # Errors
    ///
    /// Returns [`AnalysisError::Validation`] if any scenario rule fails, any slot filter or
    /// frame size filter names an unknown catalog entry (listing valid IDs), any matched
    /// suspension fork or eccentric bottom bracket lacks required `settings.fork_sag_pct` or
    /// `settings.eccentric_bb_step_deg`, or the fit target references an unknown survey/trial
    /// or yields invalid target coordinates.
    pub fn validate(&self, catalog: &Catalog, surveys: &Surveys) -> Result<(), AnalysisError> {
        self.validate_rules()?;
        self.validate_catalog_filters(catalog)?;
        self.validate_required_pool_settings(catalog)?;
        let _ = self.resolve_fit_target(surveys)?;
        Ok(())
    }

    /// Returns `true` when an item in `slot` with `id` and `maker_kind` passes slot and maker filters.
    #[must_use]
    pub(crate) fn matches_slot(&self, slot: PartSlot, id: &str, maker_kind: MakerKind) -> bool {
        let filter_ok = self
            .slot_filters
            .get(&slot)
            .is_none_or(|filter| filter.matches(id));
        let maker_ok = self
            .maker_kinds
            .get(&slot)
            .is_none_or(|&kind| kind == maker_kind);
        filter_ok && maker_ok
    }

    /// Returns `true` when `fork` passes `fork_kind`, `slot_filters`, and `maker_kinds`.
    #[must_use]
    pub(crate) fn matches_fork(&self, fork: &CatalogFork) -> bool {
        let kind_ok = match self.fork_kind {
            None => true,
            Some(ForkKind::Rigid) => fork.spec().travel().is_none(),
            Some(ForkKind::Suspension) => fork.spec().travel().is_some(),
        };
        kind_ok && self.matches_slot(PartSlot::Fork, &fork.id, fork.maker.kind())
    }

    fn validate_required_pool_settings(&self, catalog: &Catalog) -> Result<(), AnalysisError> {
        let has_suspension_fork = catalog
            .forks()
            .iter()
            .filter(|fork| self.matches_fork(fork))
            .any(|fork| fork.spec().travel().is_some());
        if has_suspension_fork && self.settings.fork_sag_pct.is_none() {
            return Err(AnalysisError::Validation(
                "settings.fork_sag_pct is required when candidate forks include suspension forks"
                    .into(),
            ));
        }

        let has_eccentric_bb = catalog
            .bottom_brackets()
            .iter()
            .filter(|bb| self.matches_slot(PartSlot::BottomBracket, &bb.id, bb.maker.kind()))
            .any(|bb| bb.spec().is_eccentric());
        if has_eccentric_bb && self.settings.eccentric_bb_step_deg.is_none() {
            return Err(AnalysisError::Validation(
                "settings.eccentric_bb_step_deg is required when candidate bottom brackets include eccentric bottom brackets"
                    .into(),
            ));
        }

        Ok(())
    }

    /// Validates all slot filters and frame size filters against `catalog`.
    ///
    /// # Errors
    ///
    /// Returns [`AnalysisError::Validation`] listing valid identifiers for any unknown ID/label.
    pub fn validate_catalog_filters(&self, catalog: &Catalog) -> Result<(), AnalysisError> {
        for (&slot, filter) in &self.slot_filters {
            let valid_ids = valid_ids_for_slot(catalog, slot);
            for id in filter.values() {
                if !valid_ids.contains(&id.as_str()) {
                    return Err(AnalysisError::Validation(format!(
                        "unknown {slot} id {id:?}; valid IDs: {}",
                        valid_ids.join(", ")
                    )));
                }
            }
        }

        if let Some(size_filter) = &self.frame_sizes {
            let mut valid_labels: BTreeSet<&str> = BTreeSet::new();
            for frame in catalog.frames() {
                for size in frame.sizes() {
                    valid_labels.insert(size.label.as_str());
                }
            }
            for label in size_filter.values() {
                if !valid_labels.contains(label.as_str()) {
                    let valid_list: Vec<&str> = valid_labels.iter().copied().collect();
                    return Err(AnalysisError::Validation(format!(
                        "unknown frame size {label:?}; valid sizes: {}",
                        valid_list.join(", ")
                    )));
                }
            }
        }

        Ok(())
    }

    /// Resolves `self.fit` against `surveys` into a concrete dynamic [`ResolvedFitTarget`].
    ///
    /// # Errors
    ///
    /// Returns [`AnalysisError::Validation`] if the referenced survey or trial is missing,
    /// any coordinate or shift is non-finite, `brp_height <= 0`, or vector math overflows.
    pub fn resolve_fit_target(
        &self,
        surveys: &Surveys,
    ) -> Result<ResolvedFitTarget, AnalysisError> {
        check_finite("fit.saddle_top_pitch_deg", self.fit.saddle_top_pitch_deg)?;
        check_finite("fit.bar_heading_deg", self.fit.bar_heading_deg)?;

        let target = match &self.fit.target {
            FitTargetSpec::Survey {
                survey,
                trial,
                brp_angle_delta_deg,
                brp_height_delta_mm,
                hands,
            } => resolve_survey_target(
                surveys,
                survey,
                trial,
                *brp_angle_delta_deg,
                *brp_height_delta_mm,
                *hands,
            )?,
            FitTargetSpec::Explicit {
                brp_height_mm,
                brp_angle_deg,
                hands,
            } => resolve_explicit_target(*brp_height_mm, *brp_angle_deg, *hands)?,
        };

        let brp_offset = target.brp_offset();
        let grip_offset = target.grip_offset();
        let hands_relation = match target.hands {
            HandRelation::CoupledToBrp {
                distance,
                elevation_angle,
            } => {
                let delta: Vector<World> = Vector::along(Heading::new(elevation_angle), distance);
                ResolvedHandsRelation::CoupledToBrp {
                    brp_to_grip_delta_mm: Vector2dMm {
                        x_mm: delta.dx().value(),
                        y_mm: delta.dy().value(),
                    },
                    distance_mm: distance.value(),
                    elevation_angle_deg: elevation_angle.value(),
                }
            }
            HandRelation::FixedHands { .. } => ResolvedHandsRelation::FixedHands,
        };

        Ok(ResolvedFitTarget {
            brp_height_mm: target.brp.height.value(),
            brp_angle_deg: target.brp.brp_angle.value(),
            brp_mm: Vector2dMm {
                x_mm: brp_offset.dx().value(),
                y_mm: brp_offset.dy().value(),
            },
            grip_mm: Vector2dMm {
                x_mm: grip_offset.dx().value(),
                y_mm: grip_offset.dy().value(),
            },
            hands_relation,
            saddle_top_pitch_deg: self.fit.saddle_top_pitch_deg,
            bar_heading_deg: self.fit.bar_heading_deg,
        })
    }
}

impl SavedScenario {
    /// Parses and validates a [`SavedScenario`] from a TOML string.
    ///
    /// # Errors
    ///
    /// Returns [`AnalysisError::Toml`] if TOML parsing fails (including unknown fields), or
    /// [`AnalysisError::Validation`] if metadata or scenario rules are invalid.
    pub fn from_toml_str(text: &str) -> Result<Self, AnalysisError> {
        let raw: RawSavedScenario = toml::from_str(text).map_err(|source| AnalysisError::Toml {
            path: PathBuf::from("<scenario>"),
            source,
        })?;
        Self::from_raw(raw)
    }

    fn from_raw(raw: RawSavedScenario) -> Result<Self, AnalysisError> {
        let (raw_id, raw_name, raw_notes, raw_scenario) = raw.split();
        let id = validate_scenario_id(&raw_id)?;
        let name = non_empty_trimmed("name", &raw_name)?;
        let notes = raw_notes
            .map(|text| non_empty_trimmed("notes", &text))
            .transpose()?;
        let scenario = raw_scenario.into_scenario()?;
        Ok(Self {
            id,
            name,
            notes,
            scenario,
        })
    }

    /// Validates `self` against `catalog` and `surveys`.
    ///
    /// # Errors
    ///
    /// Returns [`AnalysisError::Validation`] if metadata or any [`Scenario`] validation fails.
    pub fn validate(&self, catalog: &Catalog, surveys: &Surveys) -> Result<(), AnalysisError> {
        let _ = validate_scenario_id(&self.id)?;
        non_empty_trimmed("name", &self.name)?;
        if let Some(notes) = &self.notes {
            non_empty_trimmed("notes", notes)?;
        }
        self.scenario.validate(catalog, surveys)
    }
}

/// Loads and validates one scenario `.toml` file against `catalog` and `surveys`.
///
/// Enforces that `saved.id` matches the filename stem and keeps `raw_toml` and `path`
/// alongside the parsed [`SavedScenario`].
///
/// # Errors
///
/// Returns [`AnalysisError::Io`] if reading `path` fails, [`AnalysisError::Toml`] if TOML
/// decoding fails (including unknown fields), or [`AnalysisError::Validation`] if the file
/// stem mismatches `id` or scenario validation against `catalog` and `surveys` fails.
pub fn load_scenario_file(
    path: &Path,
    catalog: &Catalog,
    surveys: &Surveys,
) -> Result<LoadedScenarioFile, AnalysisError> {
    let raw_toml = std::fs::read_to_string(path).map_err(|source| AnalysisError::Io {
        path: path.to_path_buf(),
        source,
    })?;
    let raw: RawSavedScenario =
        toml::from_str(&raw_toml).map_err(|source| AnalysisError::Toml {
            path: path.to_path_buf(),
            source,
        })?;
    let saved = SavedScenario::from_raw(raw)?;
    let stem = path.file_stem().and_then(|s| s.to_str()).ok_or_else(|| {
        AnalysisError::Validation(format!(
            "scenario path {} has no valid UTF-8 file stem",
            path.display()
        ))
    })?;
    if stem != saved.id {
        return Err(AnalysisError::Validation(format!(
            "scenario id {:?} must match file stem {:?} in {}",
            saved.id,
            stem,
            path.display()
        )));
    }
    saved.validate(catalog, surveys)?;
    Ok(LoadedScenarioFile {
        path: path.to_path_buf(),
        raw_toml,
        saved,
    })
}

/// Loads and validates all `.toml` scenario files in `dir`, sorted deterministically by `id`.
///
/// # Errors
///
/// Returns [`AnalysisError::Io`] if reading `dir` or any `.toml` file fails,
/// [`AnalysisError::Toml`] if any scenario fails strict TOML parsing, or
/// [`AnalysisError::Validation`] if `dir` contains zero `.toml` files, duplicate IDs,
/// filename stem mismatches, or invalid catalog/survey references.
pub fn load_scenarios_dir(
    dir: &Path,
    catalog: &Catalog,
    surveys: &Surveys,
) -> Result<Vec<LoadedScenarioFile>, AnalysisError> {
    let entries = std::fs::read_dir(dir).map_err(|source| AnalysisError::Io {
        path: dir.to_path_buf(),
        source,
    })?;
    let mut paths = Vec::new();
    for entry_res in entries {
        let entry = entry_res.map_err(|source| AnalysisError::Io {
            path: dir.to_path_buf(),
            source,
        })?;
        let path = entry.path();
        if path.extension().and_then(|ext| ext.to_str()) == Some("toml") {
            paths.push(path);
        }
    }
    if paths.is_empty() {
        return Err(AnalysisError::Validation(format!(
            "no scenario .toml files found in {}",
            dir.display()
        )));
    }
    paths.sort();

    let mut loaded = Vec::with_capacity(paths.len());
    let mut seen_ids = BTreeSet::new();
    for path in paths {
        let item = load_scenario_file(&path, catalog, surveys)?;
        if !seen_ids.insert(item.saved.id.clone()) {
            return Err(AnalysisError::Validation(format!(
                "duplicate scenario id {:?} in {}",
                item.saved.id,
                dir.display()
            )));
        }
        loaded.push(item);
    }
    loaded.sort_by(|a, b| a.saved.id.cmp(&b.saved.id));
    Ok(loaded)
}

fn valid_ids_for_slot(catalog: &Catalog, slot: PartSlot) -> Vec<&str> {
    match slot {
        PartSlot::Frame => catalog
            .frames()
            .iter()
            .map(|item| item.id.as_str())
            .collect(),
        PartSlot::BottomBracket => catalog
            .bottom_brackets()
            .iter()
            .map(|item| item.id.as_str())
            .collect(),
        PartSlot::LowerHeadsetCup => catalog
            .lower_cups()
            .iter()
            .map(|item| item.id.as_str())
            .collect(),
        PartSlot::UpperHeadset => catalog
            .upper_headsets()
            .iter()
            .map(|item| item.id.as_str())
            .collect(),
        PartSlot::Fork => catalog
            .forks()
            .iter()
            .map(|item| item.id.as_str())
            .collect(),
        PartSlot::RearWheel | PartSlot::FrontWheel => catalog
            .wheels()
            .iter()
            .map(|item| item.id.as_str())
            .collect(),
        PartSlot::Seatpost => catalog
            .seatposts()
            .iter()
            .map(|item| item.id.as_str())
            .collect(),
        PartSlot::Saddle => catalog
            .saddles()
            .iter()
            .map(|item| item.id.as_str())
            .collect(),
        PartSlot::Stem => catalog
            .stems()
            .iter()
            .map(|item| item.id.as_str())
            .collect(),
        PartSlot::Handlebar => catalog
            .handlebars()
            .iter()
            .map(|item| item.id.as_str())
            .collect(),
    }
}

fn resolve_survey_target(
    surveys: &Surveys,
    survey_id: &str,
    trial_label: &str,
    brp_angle_delta_deg: Option<f64>,
    brp_height_delta_mm: Option<f64>,
    hands: SurveyHandsSpec,
) -> Result<FitTarget, AnalysisError> {
    let resolved_survey = surveys.get(survey_id).ok_or_else(|| {
        let valid: Vec<&str> = surveys.surveys().iter().map(|s| s.id.as_str()).collect();
        AnalysisError::Validation(format!(
            "unknown survey {survey_id:?}; valid surveys: {}",
            valid.join(", ")
        ))
    })?;
    let trial = resolved_survey
        .trials
        .iter()
        .find(|t| t.label == trial_label)
        .ok_or_else(|| {
            let valid: Vec<&str> = resolved_survey
                .trials
                .iter()
                .map(|t| t.label.as_str())
                .collect();
            AnalysisError::Validation(format!(
                "survey {survey_id:?}: unknown trial {trial_label:?}; valid trials: {}",
                valid.join(", ")
            ))
        })?;

    let base_target = match hands {
        SurveyHandsSpec::CoupledToBrp { .. } => resolved_survey.coupled_anchor,
        SurveyHandsSpec::FixedHands { .. } => resolved_survey.fixed_anchor()?,
    };

    let mut angle = base_target
        .brp
        .brp_angle
        .checked_shift(trial.brp_angle_delta)
        .map_err(|err| AnalysisError::Validation(err.to_string()))?;
    if let Some(extra_deg) = brp_angle_delta_deg {
        check_finite("fit.target.brp_angle_delta_deg", extra_deg)?;
        angle = angle
            .checked_shift(Deg::try_new(extra_deg)?)
            .map_err(|err| AnalysisError::Validation(err.to_string()))?;
    }

    let mut height = base_target.brp.height;
    if let Some(delta_mm) = brp_height_delta_mm {
        check_finite("fit.target.brp_height_delta_mm", delta_mm)?;
        height = height
            .checked_add(Mm::try_new(delta_mm)?)
            .map_err(|err| AnalysisError::Validation(err.to_string()))?;
    }
    let brp = BrpPosture::new(height, angle).map_err(|err| match err {
        bike::BikeError::InvalidInput(msg) => AnalysisError::Validation(msg),
        other => from_bike_error(other),
    })?;

    let shifted_hands = match (base_target.hands, hands) {
        (
            HandRelation::CoupledToBrp {
                distance,
                elevation_angle,
            },
            SurveyHandsSpec::CoupledToBrp { grip_delta_mm },
        ) => {
            if let Some(delta) = grip_delta_mm {
                let base_vec = Vector::along(Heading::new(elevation_angle), distance);
                let delta_vec = delta.to_world_vector("fit.target.hands.grip_delta_mm")?;
                let combined = add_world_vectors(base_vec, delta_vec, "coupled hand target")?;
                let new_dist = combined.norm();
                let new_elev = combined
                    .heading()
                    .unwrap_or_else(|| Heading::new(Deg::ZERO))
                    .deg();
                HandRelation::CoupledToBrp {
                    distance: new_dist,
                    elevation_angle: new_elev,
                }
            } else {
                HandRelation::CoupledToBrp {
                    distance,
                    elevation_angle,
                }
            }
        }
        (
            HandRelation::FixedHands { grip_offset },
            SurveyHandsSpec::FixedHands { grip_delta_mm },
        ) => {
            if let Some(delta) = grip_delta_mm {
                let delta_vec = delta.to_world_vector("fit.target.hands.grip_delta_mm")?;
                let combined = add_world_vectors(grip_offset, delta_vec, "fixed hand target")?;
                HandRelation::FixedHands {
                    grip_offset: combined,
                }
            } else {
                HandRelation::FixedHands { grip_offset }
            }
        }
        _ => {
            return Err(AnalysisError::Validation(
                "survey hand target variant mismatch".into(),
            ));
        }
    };

    let target = FitTarget {
        brp,
        hands: shifted_hands,
    };
    ensure_finite_target_sum(&target)?;
    Ok(target)
}

fn resolve_explicit_target(
    brp_height_mm: f64,
    brp_angle_deg: f64,
    hands: ExplicitHandsSpec,
) -> Result<FitTarget, AnalysisError> {
    check_finite("fit.target.brp_height_mm", brp_height_mm)?;
    check_finite("fit.target.brp_angle_deg", brp_angle_deg)?;
    let height = Mm::try_new(brp_height_mm)?;
    let angle = BrpAngle::try_new(brp_angle_deg)?;
    let brp = BrpPosture::new(height, angle).map_err(|err| match err {
        bike::BikeError::InvalidInput(msg) => AnalysisError::Validation(msg),
        other => from_bike_error(other),
    })?;

    let resolved_hands = match hands {
        ExplicitHandsSpec::CoupledToBrp {
            brp_to_grip_delta_mm,
        } => {
            let delta =
                brp_to_grip_delta_mm.to_world_vector("fit.target.hands.brp_to_grip_delta_mm")?;
            let distance = delta.norm();
            let elevation_angle = delta
                .heading()
                .unwrap_or_else(|| Heading::new(Deg::ZERO))
                .deg();
            HandRelation::CoupledToBrp {
                distance,
                elevation_angle,
            }
        }
        ExplicitHandsSpec::FixedHands { grip_mm } => HandRelation::FixedHands {
            grip_offset: grip_mm.to_world_vector("fit.target.hands.grip_mm")?,
        },
    };

    let target = FitTarget {
        brp,
        hands: resolved_hands,
    };
    ensure_finite_target_sum(&target)?;
    Ok(target)
}

fn add_world_vectors(
    a: Vector<World>,
    b: Vector<World>,
    what: &str,
) -> Result<Vector<World>, AnalysisError> {
    let dx = a.dx().checked_add(b.dx()).map_err(|_| {
        AnalysisError::Validation(format!("{what} x coordinate overflows finite millimeters"))
    })?;
    let dy = a.dy().checked_add(b.dy()).map_err(|_| {
        AnalysisError::Validation(format!("{what} y coordinate overflows finite millimeters"))
    })?;
    if !dx.value().hypot(dy.value()).is_finite() {
        return Err(AnalysisError::Validation(format!(
            "{what} magnitude overflows finite millimeters"
        )));
    }
    Ok(Vector::new(dx, dy))
}

fn ensure_finite_target_sum(target: &FitTarget) -> Result<(), AnalysisError> {
    let brp = target.brp_offset();
    if let HandRelation::CoupledToBrp {
        distance,
        elevation_angle,
    } = target.hands
    {
        let delta = Vector::along(Heading::new(elevation_angle), distance);
        let _ = add_world_vectors(brp, delta, "effective hand target")?;
    }
    Ok(())
}

#[cfg(test)]
mod tests {
    use std::sync::atomic::{AtomicU64, Ordering};

    use super::*;
    use data::load_data_dir;

    static NEXT_TEMP_ID: AtomicU64 = AtomicU64::new(0);

    struct TempDir {
        path: PathBuf,
    }

    impl TempDir {
        fn new(prefix: &str) -> Self {
            let id = NEXT_TEMP_ID.fetch_add(1, Ordering::Relaxed);
            let path = std::env::temp_dir().join(format!("{prefix}-{}-{id}", std::process::id()));
            std::fs::create_dir_all(&path).expect("create temp dir");
            Self { path }
        }
    }

    impl Drop for TempDir {
        fn drop(&mut self) {
            let _ = std::fs::remove_dir_all(&self.path);
        }
    }

    fn load_workspace() -> (Catalog, Surveys, PathBuf) {
        let data_dir = Path::new(env!("CARGO_MANIFEST_DIR")).join("../../data");
        let (catalog, surveys) = load_data_dir(&data_dir).expect("load workspace data");
        (catalog, surveys, data_dir)
    }

    fn sample_saved_toml(id: &str) -> String {
        format!(
            r#"
id = "{id}"
name = "Test Scenario"
status = ["reached", "hands_out_of_range"]
distinct_by = "per_frame_size_and_seatpost"
order_by = [{{ axis = "grip_oval_r", direction = "asc" }}]

[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0

[fit.target]
kind = "survey"
survey = "fenrir-2026-11-30"
trial = "460mm"
hands = {{ kind = "coupled_to_brp" }}

[settings]
spacer_step_mm = 1.0
max_spacers_mm = 30.0
fork_sag_pct = 15.0

[settings.grip_oval]
semi_minor_mm = 10.0
semi_major_mm = 20.0
major_axis_heading_deg = 60.0

[maker]
seatpost = "product"
"#
        )
    }

    #[test]
    fn starter_scenarios_load_and_validate_cleanly() {
        let (catalog, surveys, data_dir) = load_workspace();
        let scenarios =
            load_scenarios_dir(&data_dir.join("scenarios"), &catalog, &surveys).unwrap();

        let ids: Vec<&str> = scenarios.iter().map(LoadedScenarioFile::id).collect();
        assert_eq!(
            ids,
            vec!["all-outcomes", "balanced-460", "trial-455-coupled"]
        );

        let all_outcomes = &scenarios[0];
        assert!(all_outcomes.scenario().status.is_none());
        assert_eq!(all_outcomes.scenario().settings.fork_sag_pct, Some(15.0));
        assert_eq!(
            all_outcomes.scenario().maker_kinds.get(&PartSlot::Seatpost),
            Some(&MakerKind::Product)
        );
        assert_eq!(
            all_outcomes.scenario().distinct_by,
            DistinctPolicy::PerFrameSizeAndSeatpost
        );

        let balanced = &scenarios[1];
        assert_eq!(
            balanced.scenario().status,
            Some(BTreeSet::from([
                RowStatus::Reached,
                RowStatus::HandsOutOfRange,
                RowStatus::RearLimit,
            ]))
        );
        assert!(balanced.raw_toml.contains("balanced-460"));
        assert!(balanced.path.ends_with("balanced-460.toml"));

        let trial_455 = &scenarios[2];
        let t460 = balanced.scenario().resolve_fit_target(&surveys).unwrap();
        let t455 = trial_455.scenario().resolve_fit_target(&surveys).unwrap();
        assert!((t455.brp_angle_deg - t460.brp_angle_deg - 0.38).abs() < 1e-12);
        assert!((t455.brp_height_mm - t460.brp_height_mm).abs() < 1e-12);
        // Coupled hands move by the same delta as BRP between 460mm and 455mm.
        let brp_shift_x = t455.brp_mm.x_mm - t460.brp_mm.x_mm;
        let brp_shift_y = t455.brp_mm.y_mm - t460.brp_mm.y_mm;
        let grip_shift_x = t455.grip_mm.x_mm - t460.grip_mm.x_mm;
        let grip_shift_y = t455.grip_mm.y_mm - t460.grip_mm.y_mm;
        assert!((brp_shift_x - grip_shift_x).abs() < 1e-12);
        assert!((brp_shift_y - grip_shift_y).abs() < 1e-12);
    }

    #[test]
    fn scenario_toml_and_json_round_trip_with_all_clauses() {
        let (catalog, surveys, _) = load_workspace();
        let raw = r#"
id = "full-example"
name = "Full Example"
notes = "Exercises include, exclude, bounds, order_by, and explicit fit"
fork_kind = "suspension"
status = ["reached", "rear_limit"]
distinct_by = "per_frame_size_and_fork"
limit = 12

[fit]
saddle_top_pitch_deg = -1.5
bar_heading_deg = 2.0

[fit.target]
kind = "explicit"
brp_height_mm = 755.0
brp_angle_deg = 73.5
hands = { kind = "fixed_hands", grip_mm = { x_mm = 440.0, y_mm = 745.0 } }

[settings]
spacer_step_mm = 2.5
max_spacers_mm = 40.0
fork_sag_pct = 20.0
eccentric_bb_step_deg = 15.0

[settings.grip_oval]
semi_minor_mm = 10.0
semi_major_mm = 20.0
major_axis_heading_deg = 60.0

[include]
frame = ["surly-krampus"]
size = ["L", "XL"]

[exclude]
fork = ["surly_krampus_483"]

[maker]
seatpost = "product"

[bounds.stem_length_mm]
min = 60.0
max = 100.0

[bounds.grip_oval_r]
max = 1.0

[[order_by]]
axis = "grip_oval_r"
direction = "asc"

[[order_by]]
axis = "stem_length_mm"
direction = "asc"
"#;
        let saved = SavedScenario::from_toml_str(raw).unwrap();
        saved.validate(&catalog, &surveys).unwrap();

        let toml_out = toml::to_string_pretty(&saved).unwrap();
        let reparsed_toml = SavedScenario::from_toml_str(&toml_out).unwrap();
        assert_eq!(reparsed_toml, saved);

        let json_out = serde_json::to_string(&saved.scenario).unwrap();
        let reparsed_json: Scenario = serde_json::from_str(&json_out).unwrap();
        assert_eq!(reparsed_json, saved.scenario);

        assert_eq!(
            saved.scenario.slot_filters.get(&PartSlot::Frame),
            Some(&SlotFilter::IncludeOnly(BTreeSet::from([
                "surly-krampus".into()
            ])))
        );
        assert_eq!(
            saved.scenario.frame_sizes,
            Some(SlotFilter::IncludeOnly(BTreeSet::from([
                "L".into(),
                "XL".into()
            ])))
        );
        assert_eq!(
            saved.scenario.slot_filters.get(&PartSlot::Fork),
            Some(&SlotFilter::Exclude(BTreeSet::from([
                "surly_krampus_483".into()
            ])))
        );
        assert_eq!(saved.scenario.fork_kind, Some(ForkKind::Suspension));
        assert_eq!(saved.scenario.limit, Some(12));
    }

    #[test]
    fn unknown_fields_and_stem_mismatch_are_rejected() {
        let (catalog, surveys, _) = load_workspace();
        let dir = TempDir::new("bikegeo-scenario-stem");

        let unknown_path = dir.path.join("unknown-field.toml");
        let mut with_unknown = sample_saved_toml("unknown-field");
        with_unknown.push_str("\nbogus_key = 42\n");
        std::fs::write(&unknown_path, with_unknown).unwrap();
        assert!(matches!(
            load_scenario_file(&unknown_path, &catalog, &surveys).unwrap_err(),
            AnalysisError::Toml { .. }
        ));

        let mismatch_path = dir.path.join("wrong-name.toml");
        std::fs::write(&mismatch_path, sample_saved_toml("different-id")).unwrap();
        assert!(matches!(
            load_scenario_file(&mismatch_path, &catalog, &surveys).unwrap_err(),
            AnalysisError::Validation(msg) if msg.contains("file stem")
        ));

        let empty_dir = TempDir::new("bikegeo-scenario-empty");
        assert!(matches!(
            load_scenarios_dir(&empty_dir.path, &catalog, &surveys).unwrap_err(),
            AnalysisError::Validation(msg) if msg.contains("no scenario .toml files")
        ));
    }

    #[test]
    fn include_exclude_conflicts_and_unknown_catalog_ids_are_rejected() {
        let (catalog, surveys, _) = load_workspace();

        let slot_conflict = format!(
            "{}\n[include]\nframe = [\"surly-krampus\"]\n[exclude]\nframe = [\"seven-custom-rev2\"]\n",
            sample_saved_toml("conflict")
        );
        assert!(matches!(
            SavedScenario::from_toml_str(&slot_conflict).unwrap_err(),
            AnalysisError::Validation(msg) if msg.contains("both [include] and [exclude]")
        ));

        let size_conflict = format!(
            "{}\n[include]\nsize = [\"L\"]\n[exclude]\nsize = [\"XL\"]\n",
            sample_saved_toml("size-conflict")
        );
        assert!(matches!(
            SavedScenario::from_toml_str(&size_conflict).unwrap_err(),
            AnalysisError::Validation(msg) if msg.contains("both [include] and [exclude]")
        ));

        let empty_filter = format!(
            "{}\n[include]\nframe = []\n",
            sample_saved_toml("empty-filter")
        );
        assert!(matches!(
            SavedScenario::from_toml_str(&empty_filter).unwrap_err(),
            AnalysisError::Validation(msg) if msg.contains("cannot be empty")
        ));

        let unknown_frame_toml = format!(
            "{}\n[include]\nframe = [\"mystery-bike\"]\n",
            sample_saved_toml("unknown-frame")
        );
        let unknown_frame = SavedScenario::from_toml_str(&unknown_frame_toml).unwrap();
        let err = unknown_frame.validate(&catalog, &surveys).unwrap_err();
        assert!(
            matches!(
                &err,
                AnalysisError::Validation(msg)
                    if msg.contains("mystery-bike")
                        && msg.contains("surly-krampus")
                        && msg.contains("otso-fenrir-stainless-rear")
            ),
            "unexpected error: {err}"
        );

        let unknown_size_toml = format!(
            "{}\n[include]\nsize = [\"XXL\"]\n",
            sample_saved_toml("unknown-size")
        );
        let unknown_size = SavedScenario::from_toml_str(&unknown_size_toml).unwrap();
        let err = unknown_size.validate(&catalog, &surveys).unwrap_err();
        assert!(
            matches!(
                &err,
                AnalysisError::Validation(msg) if msg.contains("XXL") && msg.contains("XL")
            ),
            "unexpected error: {err}"
        );

        let unknown_fork_toml = format!(
            "{}\n[exclude]\nfork = [\"no-such-fork\"]\n",
            sample_saved_toml("unknown-fork")
        );
        let unknown_fork = SavedScenario::from_toml_str(&unknown_fork_toml).unwrap();
        let err = unknown_fork.validate(&catalog, &surveys).unwrap_err();
        assert!(
            matches!(
                &err,
                AnalysisError::Validation(msg)
                    if msg.contains("no-such-fork") && msg.contains("rockshox-sid-d1-110")
            ),
            "unexpected error: {err}"
        );
    }

    #[test]
    fn semantic_and_out_of_domain_scenario_rules_are_rejected() {
        let (_, surveys, _) = load_workspace();

        // 1. GripOvalR without grip_oval
        let no_oval_in_order = r#"
id = "no-oval"
name = "No Oval"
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
spacer_step_mm = 1.0
max_spacers_mm = 30.0
"#;
        assert!(matches!(
            SavedScenario::from_toml_str(no_oval_in_order).unwrap_err(),
            AnalysisError::Validation(msg) if msg.contains("settings.grip_oval")
        ));

        let no_oval_in_bounds = r#"
id = "no-oval-bounds"
name = "No Oval Bounds"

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
max_spacers_mm = 30.0

[bounds.grip_oval_r]
max = 1.0
"#;
        assert!(matches!(
            SavedScenario::from_toml_str(no_oval_in_bounds).unwrap_err(),
            AnalysisError::Validation(msg) if msg.contains("settings.grip_oval")
        ));

        // 2. PerFrameSize* with empty order_by
        for policy in [
            "per_frame_size",
            "per_frame_size_and_fork",
            "per_frame_size_and_seatpost",
        ] {
            let empty_order = format!(
                r#"
id = "empty-order"
name = "Empty Order"
distinct_by = "{policy}"

[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0

[fit.target]
kind = "survey"
survey = "fenrir-2026-11-30"
trial = "460mm"
hands = {{ kind = "coupled_to_brp" }}

[settings]
spacer_step_mm = 1.0
max_spacers_mm = 30.0
"#
            );
            assert!(
                matches!(
                    SavedScenario::from_toml_str(&empty_order).unwrap_err(),
                    AnalysisError::Validation(msg) if msg.contains("order_by")
                ),
                "expected Validation for {policy}"
            );
        }

        // 3. Out-of-domain settings, bounds, status, and limit
        let bad_cases = [
            (
                "spacer_step_mm < 1.0",
                "spacer_step_mm = 0.5\nmax_spacers_mm = 30.0\n",
                "",
            ),
            (
                "max_spacers_mm > 100.0",
                "spacer_step_mm = 1.0\nmax_spacers_mm = 100.1\n",
                "",
            ),
            (
                "max_spacers_mm < 0.0",
                "spacer_step_mm = 1.0\nmax_spacers_mm = -0.1\n",
                "",
            ),
            (
                "fork_sag_pct > 100.0",
                "spacer_step_mm = 1.0\nmax_spacers_mm = 30.0\nfork_sag_pct = 100.5\n",
                "",
            ),
            (
                "eccentric_bb_step_deg < 0.5",
                "spacer_step_mm = 1.0\nmax_spacers_mm = 30.0\neccentric_bb_step_deg = 0.25\n",
                "",
            ),
            (
                "non-positive grip oval",
                "spacer_step_mm = 1.0\nmax_spacers_mm = 30.0\n[settings.grip_oval]\nsemi_minor_mm = 0.0\nsemi_major_mm = 20.0\nmajor_axis_heading_deg = 60.0\n",
                "",
            ),
            (
                "subnormal semi_minor_mm = 1e-320",
                "spacer_step_mm = 1.0\nmax_spacers_mm = 30.0\n[settings.grip_oval]\nsemi_minor_mm = 1e-320\nsemi_major_mm = 20.0\nmajor_axis_heading_deg = 60.0\n",
                "",
            ),
            (
                "subnormal semi_major_mm = 1e-320",
                "spacer_step_mm = 1.0\nmax_spacers_mm = 30.0\n[settings.grip_oval]\nsemi_minor_mm = 10.0\nsemi_major_mm = 1e-320\nmajor_axis_heading_deg = 60.0\n",
                "",
            ),
            (
                "min > max",
                "spacer_step_mm = 1.0\nmax_spacers_mm = 30.0\n",
                "[bounds.stem_length_mm]\nmin = 100.0\nmax = 80.0\n",
            ),
            (
                "empty bounds table",
                "spacer_step_mm = 1.0\nmax_spacers_mm = 30.0\n",
                "[bounds.stem_length_mm]\n",
            ),
            (
                "empty status array",
                "spacer_step_mm = 1.0\nmax_spacers_mm = 30.0\n",
                "status = []\n",
            ),
            (
                "limit = 0",
                "spacer_step_mm = 1.0\nmax_spacers_mm = 30.0\n",
                "limit = 0\n",
            ),
        ];

        for (label, settings_block, extra_top) in bad_cases {
            let text = format!(
                r#"
id = "bad"
name = "Bad"
{extra_top}

[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0

[fit.target]
kind = "explicit"
brp_height_mm = 750.0
brp_angle_deg = 74.0
hands = {{ kind = "coupled_to_brp", brp_to_grip_delta_mm = {{ x_mm = 650.0, y_mm = 20.0 }} }}

[settings]
{settings_block}
"#
            );
            assert!(
                matches!(
                    SavedScenario::from_toml_str(&text).unwrap_err(),
                    AnalysisError::Validation(_)
                ),
                "expected Validation error for {label}"
            );
        }

        // 4. Unknown survey / trial and negative resulting BRP height
        let bad_survey = SavedScenario::from_toml_str(
            &sample_saved_toml("bad-survey").replace("fenrir-2026-11-30", "no-such-survey"),
        )
        .unwrap();
        assert!(matches!(
            bad_survey.scenario.resolve_fit_target(&surveys).unwrap_err(),
            AnalysisError::Validation(msg) if msg.contains("fenrir-2026-11-30")
        ));

        let bad_trial =
            SavedScenario::from_toml_str(&sample_saved_toml("bad-trial").replace("460mm", "999mm"))
                .unwrap();
        assert!(matches!(
            bad_trial.scenario.resolve_fit_target(&surveys).unwrap_err(),
            AnalysisError::Validation(msg) if msg.contains("460mm")
        ));

        let negative_height_shift = SavedScenario::from_toml_str(
            r#"
id = "neg-h"
name = "Negative Height"

[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0

[fit.target]
kind = "survey"
survey = "fenrir-2026-11-30"
trial = "460mm"
brp_height_delta_mm = -2000.0
hands = { kind = "coupled_to_brp" }

[settings]
spacer_step_mm = 1.0
max_spacers_mm = 30.0
"#,
        )
        .unwrap();
        assert!(matches!(
            negative_height_shift
                .scenario
                .resolve_fit_target(&surveys)
                .unwrap_err(),
            AnalysisError::Validation(_)
        ));
    }

    #[test]
    fn survey_anchored_and_explicit_fit_targets_resolve_accurately() {
        let (_, surveys, _) = load_workspace();
        let fenrir = surveys.survey("fenrir-2026-11-30").unwrap();

        // Survey coupled with brp_angle_delta_deg, brp_height_delta_mm, and grip_delta_mm
        let survey_coupled = Scenario::from_toml_str(
            r#"
[fit]
saddle_top_pitch_deg = 1.0
bar_heading_deg = -2.0

[fit.target]
kind = "survey"
survey = "fenrir-2026-11-30"
trial = "460mm"
brp_angle_delta_deg = 0.5
brp_height_delta_mm = 5.0
hands = { kind = "coupled_to_brp", grip_delta_mm = { x_mm = 10.0, y_mm = -4.0 } }

[settings]
spacer_step_mm = 1.0
max_spacers_mm = 30.0
"#,
        )
        .unwrap();
        let resolved = survey_coupled.resolve_fit_target(&surveys).unwrap();
        let base_coupled = fenrir.coupled_anchor;
        assert!((resolved.brp_height_mm - (base_coupled.brp.height.value() + 5.0)).abs() < 1e-12);
        assert!(
            (resolved.brp_angle_deg - (base_coupled.brp.brp_angle.value() + 0.5)).abs() < 1e-12
        );
        let HandRelation::CoupledToBrp {
            distance,
            elevation_angle,
        } = base_coupled.hands
        else {
            panic!("expected CoupledToBrp");
        };
        let base_delta: Vector<World> = Vector::along(Heading::new(elevation_angle), distance);
        let target_layer2 = resolved.to_fit_target().unwrap();
        let resolved_delta = target_layer2.grip_offset() - target_layer2.brp_offset();
        assert!((resolved_delta.dx().value() - (base_delta.dx().value() + 10.0)).abs() < 1e-12);
        assert!((resolved_delta.dy().value() - (base_delta.dy().value() - 4.0)).abs() < 1e-12);
        assert_eq!(resolved.saddle_top_pitch_deg, 1.0);
        assert_eq!(resolved.bar_heading_deg, -2.0);

        // Survey fixed_hands with grip_delta_mm keeps grip_offset pinned regardless of BRP shift
        let survey_fixed = Scenario::from_toml_str(
            r#"
[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0

[fit.target]
kind = "survey"
survey = "fenrir-2026-11-30"
trial = "455mm"
hands = { kind = "fixed_hands", grip_delta_mm = { x_mm = -5.0, y_mm = 3.0 } }

[settings]
spacer_step_mm = 1.0
max_spacers_mm = 30.0
"#,
        )
        .unwrap();
        let resolved_fixed = survey_fixed.resolve_fit_target(&surveys).unwrap();
        let base_fixed = fenrir.fixed_anchor().unwrap().grip_offset();
        assert!((resolved_fixed.grip_mm.x_mm - (base_fixed.dx().value() - 5.0)).abs() < 1e-12);
        assert!((resolved_fixed.grip_mm.y_mm - (base_fixed.dy().value() + 3.0)).abs() < 1e-12);
        assert!(matches!(
            resolved_fixed.hands_relation,
            ResolvedHandsRelation::FixedHands
        ));

        // Explicit coupled vs fixed
        let explicit_coupled = Scenario::from_toml_str(
            r#"
[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0

[fit.target]
kind = "explicit"
brp_height_mm = 760.0
brp_angle_deg = 74.0
hands = { kind = "coupled_to_brp", brp_to_grip_delta_mm = { x_mm = 650.0, y_mm = 25.0 } }

[settings]
spacer_step_mm = 1.0
max_spacers_mm = 30.0
"#,
        )
        .unwrap();
        let resolved_exp = explicit_coupled.resolve_fit_target(&surveys).unwrap();
        let exp_layer2 = resolved_exp.to_fit_target().unwrap();
        let exp_delta = exp_layer2.grip_offset() - exp_layer2.brp_offset();
        assert!((exp_delta.dx().value() - 650.0).abs() < 1e-12);
        assert!((exp_delta.dy().value() - 25.0).abs() < 1e-12);

        let explicit_fixed = Scenario::from_toml_str(
            r#"
[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0

[fit.target]
kind = "explicit"
brp_height_mm = 760.0
brp_angle_deg = 74.0
hands = { kind = "fixed_hands", grip_mm = { x_mm = 445.0, y_mm = 750.0 } }

[settings]
spacer_step_mm = 1.0
max_spacers_mm = 30.0
"#,
        )
        .unwrap();
        let resolved_exp_fixed = explicit_fixed.resolve_fit_target(&surveys).unwrap();
        assert!((resolved_exp_fixed.grip_mm.x_mm - 445.0).abs() < 1e-12);
        assert!((resolved_exp_fixed.grip_mm.y_mm - 750.0).abs() < 1e-12);
        assert!(matches!(
            resolved_exp_fixed.hands_relation,
            ResolvedHandsRelation::FixedHands
        ));

        // Extreme 1.5e308 coordinates must fail with Validation rather than panicking on norm overflow.
        let huge_vec_toml = r#"
[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0

[fit.target]
kind = "explicit"
brp_height_mm = 760.0
brp_angle_deg = 74.0
hands = { kind = "coupled_to_brp", brp_to_grip_delta_mm = { x_mm = 1.5e308, y_mm = 1.5e308 } }

[settings]
spacer_step_mm = 1.0
max_spacers_mm = 30.0
"#;
        assert!(matches!(
            Scenario::from_toml_str(huge_vec_toml).unwrap_err(),
            AnalysisError::Validation(msg) if msg.contains("overflows")
        ));

        // Mixing survey-only field into explicit target fails strict deserialization.
        let mixed = r#"
[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0

[fit.target]
kind = "explicit"
survey = "fenrir-2026-11-30"
brp_height_mm = 760.0
brp_angle_deg = 74.0
hands = { kind = "coupled_to_brp", brp_to_grip_delta_mm = { x_mm = 650.0, y_mm = 25.0 } }

[settings]
spacer_step_mm = 1.0
max_spacers_mm = 30.0
"#;
        assert!(Scenario::from_toml_str(mixed).is_err());
    }

    #[test]
    fn untrimmed_or_unsafe_scenario_ids_and_empty_filter_tables_are_rejected() {
        for bad_id in [
            " balanced-460",
            "balanced-460 ",
            "balanced\t460",
            "../escape",
            "sub/dir",
            "has space",
            "query?x=1",
            "unicode_é",
        ] {
            let err = SavedScenario::from_toml_str(&sample_saved_toml(bad_id)).unwrap_err();
            assert!(
                matches!(err, AnalysisError::Validation(ref msg) if msg.contains("id")),
                "expected Validation error for bad id {bad_id:?}, got {err}"
            );
        }

        let empty_exclude = format!("{}\n[exclude]\n", sample_saved_toml("empty-exclude"));
        assert!(matches!(
            SavedScenario::from_toml_str(&empty_exclude).unwrap_err(),
            AnalysisError::Validation(msg) if msg.contains("[exclude]")
        ));

        let empty_include_json = serde_json::json!({
            "fit": {
                "saddle_top_pitch_deg": 0.0,
                "bar_heading_deg": 0.0,
                "target": {
                    "kind": "explicit",
                    "brp_height_mm": 750.0,
                    "brp_angle_deg": 74.0,
                    "hands": {
                        "kind": "fixed_hands",
                        "grip_mm": { "x_mm": 445.0, "y_mm": 750.0 }
                    }
                }
            },
            "settings": {
                "spacer_step_mm": 1.0,
                "max_spacers_mm": 30.0
            },
            "include": {}
        })
        .to_string();
        let json_err = serde_json::from_str::<Scenario>(&empty_include_json).unwrap_err();
        assert!(json_err.to_string().contains("[include]"));
    }

    #[test]
    fn target_arithmetic_overflow_and_non_finite_resolved_target_return_validation() {
        let overflow_x = add_world_vectors(
            Vector::new(Mm::from_const(1e308), Mm::ZERO),
            Vector::new(Mm::from_const(1e308), Mm::ZERO),
            "test target",
        )
        .unwrap_err();
        assert!(matches!(
            overflow_x,
            AnalysisError::Validation(msg) if msg.contains("x coordinate overflows")
        ));

        let overflow_y = add_world_vectors(
            Vector::new(Mm::ZERO, Mm::from_const(-1e308)),
            Vector::new(Mm::ZERO, Mm::from_const(-1e308)),
            "test target",
        )
        .unwrap_err();
        assert!(matches!(
            overflow_y,
            AnalysisError::Validation(msg) if msg.contains("y coordinate overflows")
        ));

        let base_coupled = ResolvedFitTarget {
            brp_height_mm: 750.0,
            brp_angle_deg: 74.0,
            brp_mm: Vector2dMm {
                x_mm: -206.7,
                y_mm: 720.9,
            },
            grip_mm: Vector2dMm {
                x_mm: 443.3,
                y_mm: 740.9,
            },
            hands_relation: ResolvedHandsRelation::CoupledToBrp {
                brp_to_grip_delta_mm: Vector2dMm {
                    x_mm: 650.0,
                    y_mm: 20.0,
                },
                distance_mm: 650.307_619_5,
                elevation_angle_deg: 1.762_3,
            },
            saddle_top_pitch_deg: 0.0,
            bar_heading_deg: 0.0,
        };
        assert!(base_coupled.to_fit_target().is_ok());

        for bad in [
            ResolvedFitTarget {
                brp_height_mm: f64::NAN,
                ..base_coupled
            },
            ResolvedFitTarget {
                brp_height_mm: 0.0,
                ..base_coupled
            },
            ResolvedFitTarget {
                brp_height_mm: -10.0,
                ..base_coupled
            },
            ResolvedFitTarget {
                brp_angle_deg: f64::INFINITY,
                ..base_coupled
            },
            ResolvedFitTarget {
                hands_relation: ResolvedHandsRelation::CoupledToBrp {
                    brp_to_grip_delta_mm: Vector2dMm {
                        x_mm: 650.0,
                        y_mm: 20.0,
                    },
                    distance_mm: -0.01,
                    elevation_angle_deg: 0.0,
                },
                ..base_coupled
            },
            ResolvedFitTarget {
                hands_relation: ResolvedHandsRelation::CoupledToBrp {
                    brp_to_grip_delta_mm: Vector2dMm {
                        x_mm: 650.0,
                        y_mm: 20.0,
                    },
                    distance_mm: f64::INFINITY,
                    elevation_angle_deg: 0.0,
                },
                ..base_coupled
            },
            ResolvedFitTarget {
                hands_relation: ResolvedHandsRelation::CoupledToBrp {
                    brp_to_grip_delta_mm: Vector2dMm {
                        x_mm: 650.0,
                        y_mm: 20.0,
                    },
                    distance_mm: 650.0,
                    elevation_angle_deg: f64::NEG_INFINITY,
                },
                ..base_coupled
            },
            ResolvedFitTarget {
                grip_mm: Vector2dMm {
                    x_mm: f64::NAN,
                    y_mm: 740.0,
                },
                hands_relation: ResolvedHandsRelation::FixedHands,
                ..base_coupled
            },
        ] {
            assert!(
                matches!(
                    bad.to_fit_target().unwrap_err(),
                    AnalysisError::Validation(_)
                ),
                "expected Validation error for {bad:?}"
            );
        }

        // Assert specific offending field names on negative distance_mm and non-positive brp_height_mm.
        let neg_dist = ResolvedFitTarget {
            hands_relation: ResolvedHandsRelation::CoupledToBrp {
                brp_to_grip_delta_mm: Vector2dMm {
                    x_mm: 650.0,
                    y_mm: 20.0,
                },
                distance_mm: -5.0,
                elevation_angle_deg: 0.0,
            },
            ..base_coupled
        };
        assert!(matches!(
            neg_dist.to_fit_target().unwrap_err(),
            AnalysisError::Validation(msg) if msg.contains("distance_mm")
        ));

        let non_pos_height = ResolvedFitTarget {
            brp_height_mm: 0.0,
            ..base_coupled
        };
        assert!(matches!(
            non_pos_height.to_fit_target().unwrap_err(),
            AnalysisError::Validation(msg) if msg.contains("brp_height_mm")
        ));
    }

    #[test]
    fn expanded_scenario_negative_validation_cases() {
        // 1. nan / inf / -inf on ScenarioSettings, NumericBounds, GripOvalSpec, and FitSpec.
        for bad_float in ["nan", "inf", "-inf"] {
            let settings_cases = [
                (
                    "settings.spacer_step_mm",
                    format!("spacer_step_mm = {bad_float}\nmax_spacers_mm = 30.0\n"),
                ),
                (
                    "settings.max_spacers_mm",
                    format!("spacer_step_mm = 1.0\nmax_spacers_mm = {bad_float}\n"),
                ),
                (
                    "settings.fork_sag_pct",
                    format!(
                        "spacer_step_mm = 1.0\nmax_spacers_mm = 30.0\nfork_sag_pct = {bad_float}\n"
                    ),
                ),
                (
                    "settings.eccentric_bb_step_deg",
                    format!(
                        "spacer_step_mm = 1.0\nmax_spacers_mm = 30.0\neccentric_bb_step_deg = {bad_float}\n"
                    ),
                ),
                (
                    "settings.grip_oval.semi_minor_mm",
                    format!(
                        "spacer_step_mm = 1.0\nmax_spacers_mm = 30.0\n[settings.grip_oval]\nsemi_minor_mm = {bad_float}\nsemi_major_mm = 20.0\nmajor_axis_heading_deg = 60.0\n"
                    ),
                ),
                (
                    "settings.grip_oval.semi_major_mm",
                    format!(
                        "spacer_step_mm = 1.0\nmax_spacers_mm = 30.0\n[settings.grip_oval]\nsemi_minor_mm = 10.0\nsemi_major_mm = {bad_float}\nmajor_axis_heading_deg = 60.0\n"
                    ),
                ),
                (
                    "settings.grip_oval.major_axis_heading_deg",
                    format!(
                        "spacer_step_mm = 1.0\nmax_spacers_mm = 30.0\n[settings.grip_oval]\nsemi_minor_mm = 10.0\nsemi_major_mm = 20.0\nmajor_axis_heading_deg = {bad_float}\n"
                    ),
                ),
            ];
            for (expected_field, settings_block) in settings_cases {
                let toml_text = format!(
                    r#"
[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0

[fit.target]
kind = "explicit"
brp_height_mm = 750.0
brp_angle_deg = 74.0
hands = {{ kind = "fixed_hands", grip_mm = {{ x_mm = 445.0, y_mm = 750.0 }} }}

[settings]
{settings_block}
"#
                );
                let err = Scenario::from_toml_str(&toml_text).unwrap_err();
                assert!(
                    matches!(err, AnalysisError::Validation(ref msg) if msg.contains(expected_field)),
                    "expected Validation mentioning {expected_field} for {bad_float}, got {err}"
                );
            }

            let bounds_cases = [
                (
                    "bounds.min",
                    format!("[bounds.stem_length_mm]\nmin = {bad_float}\n"),
                ),
                (
                    "bounds.max",
                    format!("[bounds.stem_length_mm]\nmax = {bad_float}\n"),
                ),
            ];
            for (expected_field, bounds_block) in bounds_cases {
                let toml_text = format!(
                    r#"
[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0

[fit.target]
kind = "explicit"
brp_height_mm = 750.0
brp_angle_deg = 74.0
hands = {{ kind = "fixed_hands", grip_mm = {{ x_mm = 445.0, y_mm = 750.0 }} }}

[settings]
spacer_step_mm = 1.0
max_spacers_mm = 30.0

{bounds_block}
"#
                );
                let err = Scenario::from_toml_str(&toml_text).unwrap_err();
                assert!(
                    matches!(err, AnalysisError::Validation(ref msg) if msg.contains(expected_field)),
                    "expected Validation mentioning {expected_field} for {bad_float}, got {err}"
                );
            }

            let fit_cases = [
                (
                    "fit.saddle_top_pitch_deg",
                    format!(
                        r#"
[fit]
saddle_top_pitch_deg = {bad_float}
bar_heading_deg = 0.0
[fit.target]
kind = "explicit"
brp_height_mm = 750.0
brp_angle_deg = 74.0
hands = {{ kind = "fixed_hands", grip_mm = {{ x_mm = 445.0, y_mm = 750.0 }} }}
"#
                    ),
                ),
                (
                    "fit.bar_heading_deg",
                    format!(
                        r#"
[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = {bad_float}
[fit.target]
kind = "explicit"
brp_height_mm = 750.0
brp_angle_deg = 74.0
hands = {{ kind = "fixed_hands", grip_mm = {{ x_mm = 445.0, y_mm = 750.0 }} }}
"#
                    ),
                ),
                (
                    "fit.target.brp_height_mm",
                    format!(
                        r#"
[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0
[fit.target]
kind = "explicit"
brp_height_mm = {bad_float}
brp_angle_deg = 74.0
hands = {{ kind = "fixed_hands", grip_mm = {{ x_mm = 445.0, y_mm = 750.0 }} }}
"#
                    ),
                ),
                (
                    "fit.target.brp_angle_deg",
                    format!(
                        r#"
[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0
[fit.target]
kind = "explicit"
brp_height_mm = 750.0
brp_angle_deg = {bad_float}
hands = {{ kind = "fixed_hands", grip_mm = {{ x_mm = 445.0, y_mm = 750.0 }} }}
"#
                    ),
                ),
                (
                    "fit.target.hands.brp_to_grip_delta_mm",
                    format!(
                        r#"
[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0
[fit.target]
kind = "explicit"
brp_height_mm = 750.0
brp_angle_deg = 74.0
hands = {{ kind = "coupled_to_brp", brp_to_grip_delta_mm = {{ x_mm = 650.0, y_mm = {bad_float} }} }}
"#
                    ),
                ),
                (
                    "fit.target.hands.grip_mm",
                    format!(
                        r#"
[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0
[fit.target]
kind = "explicit"
brp_height_mm = 750.0
brp_angle_deg = 74.0
hands = {{ kind = "fixed_hands", grip_mm = {{ x_mm = {bad_float}, y_mm = 750.0 }} }}
"#
                    ),
                ),
                (
                    "fit.target.brp_angle_delta_deg",
                    format!(
                        r#"
[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0
[fit.target]
kind = "survey"
survey = "fenrir-2026-11-30"
trial = "460mm"
brp_angle_delta_deg = {bad_float}
hands = {{ kind = "coupled_to_brp" }}
"#
                    ),
                ),
                (
                    "fit.target.brp_height_delta_mm",
                    format!(
                        r#"
[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0
[fit.target]
kind = "survey"
survey = "fenrir-2026-11-30"
trial = "460mm"
brp_height_delta_mm = {bad_float}
hands = {{ kind = "coupled_to_brp" }}
"#
                    ),
                ),
                (
                    "fit.target.hands.grip_delta_mm",
                    format!(
                        r#"
[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0
[fit.target]
kind = "survey"
survey = "fenrir-2026-11-30"
trial = "460mm"
hands = {{ kind = "coupled_to_brp", grip_delta_mm = {{ x_mm = {bad_float}, y_mm = 0.0 }} }}
"#
                    ),
                ),
            ];
            for (expected_field, fit_block) in fit_cases {
                let toml_text = format!(
                    r#"
{fit_block}
[settings]
spacer_step_mm = 1.0
max_spacers_mm = 30.0
"#
                );
                let err = Scenario::from_toml_str(&toml_text).unwrap_err();
                assert!(
                    matches!(err, AnalysisError::Validation(ref msg) if msg.contains(expected_field)),
                    "expected Validation mentioning {expected_field} for {bad_float}, got {err}"
                );
            }
        }

        // 2. Domain lower bounds: fork_sag_pct < 0.0, explicit.brp_height_mm <= 0.0, semi_major_mm <= 0.0
        let neg_sag = r#"
[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0
[fit.target]
kind = "explicit"
brp_height_mm = 750.0
brp_angle_deg = 74.0
hands = { kind = "fixed_hands", grip_mm = { x_mm = 445.0, y_mm = 750.0 } }
[settings]
spacer_step_mm = 1.0
max_spacers_mm = 30.0
fork_sag_pct = -0.1
"#;
        assert!(matches!(
            Scenario::from_toml_str(neg_sag).unwrap_err(),
            AnalysisError::Validation(msg) if msg.contains("settings.fork_sag_pct")
        ));

        for bad_h in [0.0, -10.0] {
            let bad_brp_h = format!(
                r#"
[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0
[fit.target]
kind = "explicit"
brp_height_mm = {bad_h}
brp_angle_deg = 74.0
hands = {{ kind = "fixed_hands", grip_mm = {{ x_mm = 445.0, y_mm = 750.0 }} }}
[settings]
spacer_step_mm = 1.0
max_spacers_mm = 30.0
"#
            );
            assert!(matches!(
                Scenario::from_toml_str(&bad_brp_h).unwrap_err(),
                AnalysisError::Validation(msg) if msg.contains("fit.target.brp_height_mm")
            ));
        }

        for bad_major in [0.0, -5.0] {
            let bad_oval = format!(
                r#"
[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0
[fit.target]
kind = "explicit"
brp_height_mm = 750.0
brp_angle_deg = 74.0
hands = {{ kind = "fixed_hands", grip_mm = {{ x_mm = 445.0, y_mm = 750.0 }} }}
[settings]
spacer_step_mm = 1.0
max_spacers_mm = 30.0
[settings.grip_oval]
semi_minor_mm = 10.0
semi_major_mm = {bad_major}
major_axis_heading_deg = 60.0
"#
            );
            assert!(matches!(
                Scenario::from_toml_str(&bad_oval).unwrap_err(),
                AnalysisError::Validation(msg) if msg.contains("settings.grip_oval.semi_major_mm")
            ));
        }

        // 3. Blank filter entries ["  "] and empty [include] table.
        for filter_block in [
            "[include]\nframe = [\"  \"]\n",
            "[exclude]\nfork = [\"  \"]\n",
            "[include]\nsize = [\"  \"]\n",
        ] {
            let toml_text = format!("{}\n{filter_block}", sample_saved_toml("blank-filter"));
            assert!(matches!(
                SavedScenario::from_toml_str(&toml_text).unwrap_err(),
                AnalysisError::Validation(msg) if msg.contains("blank")
            ));
        }

        let empty_include = format!("{}\n[include]\n", sample_saved_toml("empty-include"));
        assert!(matches!(
            SavedScenario::from_toml_str(&empty_include).unwrap_err(),
            AnalysisError::Validation(msg) if msg.contains("[include]")
        ));

        // 4. Blank/whitespace SavedScenario metadata (id, name, notes).
        for bad_id in ["", "   "] {
            let err = SavedScenario::from_toml_str(&sample_saved_toml(bad_id)).unwrap_err();
            assert!(matches!(
                err,
                AnalysisError::Validation(msg) if msg.contains("id")
            ));
        }
        for bad_name in ["", "  \t "] {
            let text = sample_saved_toml("blank-name").replace(
                "name = \"Test Scenario\"",
                &format!("name = \"{bad_name}\""),
            );
            assert!(matches!(
                SavedScenario::from_toml_str(&text).unwrap_err(),
                AnalysisError::Validation(msg) if msg.contains("name")
            ));
        }
        for bad_notes in ["", "   "] {
            let text = sample_saved_toml("blank-notes").replace(
                "name = \"Test Scenario\"",
                &format!("name = \"Test Scenario\"\nnotes = \"{bad_notes}\""),
            );
            assert!(matches!(
                SavedScenario::from_toml_str(&text).unwrap_err(),
                AnalysisError::Validation(msg) if msg.contains("notes")
            ));
        }

        // 5. Explicit CoupledToBrp parse-time overflow (component and magnitude).
        let explicit_component_overflow = r#"
[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0
[fit.target]
kind = "explicit"
brp_height_mm = 1e308
brp_angle_deg = 90.0
hands = { kind = "coupled_to_brp", brp_to_grip_delta_mm = { x_mm = 0.0, y_mm = 1e308 } }
[settings]
spacer_step_mm = 1.0
max_spacers_mm = 30.0
"#;
        assert!(matches!(
            Scenario::from_toml_str(explicit_component_overflow).unwrap_err(),
            AnalysisError::Validation(msg) if msg.contains("overflows")
        ));

        let explicit_norm_overflow = r#"
[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0
[fit.target]
kind = "explicit"
brp_height_mm = 1e308
brp_angle_deg = 0.0
hands = { kind = "coupled_to_brp", brp_to_grip_delta_mm = { x_mm = 0.0, y_mm = 1.5e308 } }
[settings]
spacer_step_mm = 1.0
max_spacers_mm = 30.0
"#;
        assert!(matches!(
            Scenario::from_toml_str(explicit_norm_overflow).unwrap_err(),
            AnalysisError::Validation(msg) if msg.contains("overflows")
        ));
    }

    #[test]
    fn validate_enforces_required_fork_sag_and_eccentric_bb_step_with_clause_independence() {
        let (catalog, surveys, data_dir) = load_workspace();

        // Missing fork_sag_pct fails when suspension forks remain in the candidate pool.
        let missing_sag_toml = r#"
[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0
[fit.target]
kind = "explicit"
brp_height_mm = 750.0
brp_angle_deg = 74.0
hands = { kind = "fixed_hands", grip_mm = { x_mm = 445.0, y_mm = 750.0 } }
[settings]
spacer_step_mm = 5.0
max_spacers_mm = 30.0
"#;
        let missing_sag = Scenario::from_toml_str(missing_sag_toml).unwrap();
        assert!(matches!(
            missing_sag.validate(&catalog, &surveys).unwrap_err(),
            AnalysisError::Validation(msg) if msg.contains("fork_sag_pct")
        ));

        // Rigid-only fork_kind accepts fork_sag_pct: None.
        let mut rigid_only = missing_sag.clone();
        rigid_only.fork_kind = Some(ForkKind::Rigid);
        assert_eq!(rigid_only.settings.fork_sag_pct, None);
        rigid_only.validate(&catalog, &surveys).unwrap();

        // Slot-filtered to rigid fork only also accepts fork_sag_pct: None.
        let mut rigid_include = missing_sag.clone();
        rigid_include.slot_filters.insert(
            PartSlot::Fork,
            SlotFilter::IncludeOnly(BTreeSet::from(["enve_mountain_boost-490x44".into()])),
        );
        rigid_include.validate(&catalog, &surveys).unwrap();

        // Add an eccentric BB to a temporary copy of workspace data.
        let temp = TempDir::new("bikegeo-scenario-ebb");
        for file in [
            "sources.toml",
            "frames.toml",
            "forks.toml",
            "seatposts.toml",
            "components.toml",
            "surveys.toml",
        ] {
            std::fs::copy(data_dir.join(file), temp.path.join(file)).unwrap();
        }
        let mut components = std::fs::read_to_string(temp.path.join("components.toml")).unwrap();
        components.push_str(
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
        std::fs::write(temp.path.join("components.toml"), components).unwrap();
        let (ebb_catalog, ebb_surveys) = load_data_dir(&temp.path).unwrap();

        // Missing eccentric_bb_step_deg fails when the eccentric BB matches.
        assert!(matches!(
            rigid_only.validate(&ebb_catalog, &ebb_surveys).unwrap_err(),
            AnalysisError::Validation(msg) if msg.contains("eccentric_bb_step_deg")
        ));

        // Excluding the eccentric BB (concentric-only) accepts eccentric_bb_step_deg: None.
        let mut concentric_only = rigid_only.clone();
        concentric_only.slot_filters.insert(
            PartSlot::BottomBracket,
            SlotFilter::IncludeOnly(BTreeSet::from(["generic-concentric-bb".into()])),
        );
        concentric_only
            .validate(&ebb_catalog, &ebb_surveys)
            .unwrap();

        // Supplying eccentric_bb_step_deg succeeds when the eccentric BB matches.
        let mut with_ebb_step = rigid_only;
        with_ebb_step.settings.eccentric_bb_step_deg = Some(15.0);
        with_ebb_step.validate(&ebb_catalog, &ebb_surveys).unwrap();
    }
}
