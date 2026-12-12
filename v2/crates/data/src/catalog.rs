use std::collections::HashSet;
use std::path::Path;

use bike::{
    BottomBracketSpec, Fork, ForkSpec, Frame, FrameChart, FrameSpec, Handlebar, HandlebarSpec,
    LowerBore, LowerCup, LowerCupSpec, PartLocal, ReachDimension, Saddle, SaddleMeasurements,
    SaddleSpec, SeatTubeDimension, Seatpost, SeatpostSpec, Stem, StemSpec, UpperHeadsetSpec,
    Vector, WheelSpec,
};
use serde::Deserialize;

use crate::error::DataError;
use crate::parse::{
    Maker, Registry, non_empty_trimmed, optional_note, parse_cup_standard, parse_lower_bore,
    parse_steerer, read_toml,
};
use crate::sources::{
    AssumedInput, InputProvenance, ProvenanceCollector, Sources, ValueRecord, Vector2dRecord,
};
use crate::surveys::{ResolvedSurvey, SurveyPartSpecs, Surveys};

#[derive(Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct FramesFile {
    frames: Vec<FrameRecord>,
}

#[derive(Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct FrameRecord {
    id: String,
    maker: Maker,
    lower_bore: String,
    source: Option<String>,
    note: Option<String>,
    sizes: Vec<FrameSizeRecord>,
}

#[derive(Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct FrameSizeRecord {
    label: String,
    min_post_insertion_mm: ValueRecord,
    max_post_insertion_mm: ValueRecord,
    chart: FrameChartRecord,
}

#[derive(Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct FrameChartRecord {
    reach_mm: Option<ValueRecord>,
    effective_top_tube_mm: Option<ValueRecord>,
    stack_mm: ValueRecord,
    head_tube_angle_deg: ValueRecord,
    seat_tube_angle_deg: ValueRecord,
    head_tube_length_mm: ValueRecord,
    seat_tube_length_mm: Option<ValueRecord>,
    seat_tube_cc_mm: Option<ValueRecord>,
    seat_tube_top_offset_mm: Option<ValueRecord>,
    bb_drop_mm: ValueRecord,
    chainstay_mm: ValueRecord,
}

#[derive(Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct ForksFile {
    forks: Vec<ForkRecord>,
}

#[derive(Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct ForkRecord {
    id: String,
    maker: Maker,
    source: Option<String>,
    axle_to_crown_mm: ValueRecord,
    offset_mm: ValueRecord,
    steerer: String,
    travel_mm: Option<ValueRecord>,
    note: Option<String>,
}

#[derive(Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct SeatpostsFile {
    seatposts: Vec<SeatpostRecord>,
}

#[derive(Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct SeatpostRecord {
    id: String,
    maker: Maker,
    source: Option<String>,
    total_length_mm: ValueRecord,
    min_insertion_mm: ValueRecord,
    max_insertion_mm: ValueRecord,
    setback_mm: ValueRecord,
    rail_clamp_length_mm: ValueRecord,
    suspension: Option<SeatpostSuspensionRecord>,
    note: Option<String>,
}

#[derive(Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct SeatpostSuspensionRecord {
    cradle_displacement_along_shaft_mm: ValueRecord,
    cradle_displacement_rearward_mm: ValueRecord,
}

#[derive(Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct ComponentsFile {
    saddles: Vec<SaddleRecord>,
    #[serde(default)]
    stems: Vec<StemRecord>,
    #[serde(default)]
    stem_families: Vec<StemFamilyRecord>,
    handlebars: Vec<HandlebarRecord>,
    lower_headset_cups: Vec<LowerCupRecord>,
    upper_headsets: Vec<UpperHeadsetRecord>,
    wheels: Vec<WheelRecord>,
    bottom_brackets: Vec<BottomBracketRecord>,
}

#[derive(Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct SaddleRecord {
    id: String,
    maker: Maker,
    source: Option<String>,
    rail_center_to_brp_mm: ValueRecord,
    rail_center_to_sit_bones_mm: ValueRecord,
    rail_to_brp_height_mm: ValueRecord,
    sit_bones_elevation_mm: ValueRecord,
    rail_length_mm: ValueRecord,
    nose_x_mm: ValueRecord,
    tail_x_mm: ValueRecord,
    level_rail_pitch_deg: ValueRecord,
    note: Option<String>,
}

#[derive(Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct StemRecord {
    id: String,
    maker: Maker,
    source: Option<String>,
    clamp_height_mm: ValueRecord,
    length_mm: ValueRecord,
    angle_deg: ValueRecord,
    note: Option<String>,
}

#[derive(Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct StemFamilyRecord {
    id: String,
    maker: Maker,
    source: Option<String>,
    clamp_height_mm: ValueRecord,
    groups: Vec<StemGroupRecord>,
    note: Option<String>,
}

#[derive(Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct StemGroupRecord {
    source: Option<String>,
    length_mm: ValueRecord,
    angles_deg: Vec<ValueRecord>,
}

#[derive(Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct HandlebarRecord {
    id: String,
    maker: Maker,
    source: Option<String>,
    clamp_to_grip_mm: Option<Vector2dRecord>,
    from_survey: Option<String>,
    note: Option<String>,
}

#[derive(Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct LowerCupRecord {
    id: String,
    maker: Maker,
    source: Option<String>,
    standard: String,
    stack_mm: ValueRecord,
    note: Option<String>,
}

#[derive(Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct UpperHeadsetRecord {
    id: String,
    maker: Maker,
    source: Option<String>,
    stack_mm: ValueRecord,
    note: Option<String>,
}

#[derive(Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct WheelRecord {
    id: String,
    maker: Maker,
    source: Option<String>,
    radius_mm: ValueRecord,
    note: Option<String>,
}

#[derive(Debug, Deserialize)]
#[serde(tag = "kind", rename_all = "snake_case", deny_unknown_fields)]
enum BottomBracketRecord {
    Concentric {
        id: String,
        maker: Maker,
        source: Option<String>,
        note: Option<String>,
    },
    Eccentric {
        id: String,
        maker: Maker,
        source: Option<String>,
        spindle_offset_mm: ValueRecord,
        min_rotation_deg: ValueRecord,
        max_rotation_deg: ValueRecord,
        note: Option<String>,
    },
}

/// One size of a [`CatalogFrame`], carrying its validated geometry and leaf provenance.
#[derive(Clone, Debug)]
pub struct CatalogFrameSize {
    /// Published size label (for example, `"L"` or `"Custom"`).
    pub label: String,
    /// Validated frame geometry and insertion range.
    pub frame: Frame,
    /// Leaf provenance entries for every physical value on this size.
    pub provenance: Vec<InputProvenance>,
}

impl CatalogFrameSize {
    /// Underlying [`FrameSpec`] for this size.
    #[must_use]
    pub const fn spec(&self) -> FrameSpec {
        self.frame.spec()
    }

    /// Lists every unverified (`assumed = true`) input on this frame size.
    #[must_use]
    pub fn assumptions(&self) -> Vec<AssumedInput> {
        self.provenance
            .iter()
            .filter_map(InputProvenance::to_assumed)
            .collect()
    }
}

/// A frame model and all of its catalog sizes from `frames.toml`.
#[derive(Clone, Debug)]
pub struct CatalogFrame {
    /// Unique catalog identifier for this frame model.
    pub id: String,
    /// Product or generic origin metadata.
    pub maker: Maker,
    /// Head tube lower bore standard shared across sizes of this model.
    pub lower_bore: LowerBore,
    /// Optional explanatory note from `frames.toml`.
    pub note: Option<String>,
    sizes: Vec<CatalogFrameSize>,
}

impl CatalogFrame {
    /// All sizes defined for this frame model in `frames.toml` order.
    #[must_use]
    pub fn sizes(&self) -> &[CatalogFrameSize] {
        &self.sizes
    }

    /// Looks up a size of this frame model by `label`.
    ///
    /// # Errors
    ///
    /// Returns [`DataError::Schema`] when `label` does not match any size on this frame.
    pub fn size(&self, label: &str) -> Result<&CatalogFrameSize, DataError> {
        self.sizes.iter().find(|s| s.label == label).ok_or_else(|| {
            DataError::Schema(format!("unknown size {label:?} on frame {:?}", self.id))
        })
    }
}

/// A physical unloaded fork from `forks.toml`.
#[derive(Clone, Debug)]
pub struct CatalogFork {
    /// Unique catalog identifier for this fork.
    pub id: String,
    /// Product or generic origin metadata.
    pub maker: Maker,
    /// Validated unloaded fork geometry (rigid or suspension).
    pub fork: Fork,
    /// Optional explanatory note from `forks.toml`.
    pub note: Option<String>,
    /// Leaf provenance entries for every physical value on this fork.
    pub provenance: Vec<InputProvenance>,
}

impl CatalogFork {
    /// Underlying unloaded [`ForkSpec`].
    #[must_use]
    pub const fn spec(&self) -> ForkSpec {
        self.fork.spec()
    }
}

/// A rigid or suspension seatpost from `seatposts.toml`.
#[derive(Clone, Debug)]
pub struct CatalogSeatpost {
    /// Unique catalog identifier for this seatpost.
    pub id: String,
    /// Product or generic origin metadata.
    pub maker: Maker,
    /// Validated seatpost geometry and optional linkage sag vector.
    pub seatpost: Seatpost,
    /// Optional explanatory note from `seatposts.toml`.
    pub note: Option<String>,
    /// Leaf provenance entries for every physical value on this seatpost.
    pub provenance: Vec<InputProvenance>,
}

impl CatalogSeatpost {
    /// Underlying [`SeatpostSpec`].
    #[must_use]
    pub const fn spec(&self) -> SeatpostSpec {
        self.seatpost.spec()
    }
}

/// A saddle from `components.toml`.
#[derive(Clone, Debug)]
pub struct CatalogSaddle {
    /// Unique catalog identifier for this saddle.
    pub id: String,
    /// Product or generic origin metadata.
    pub maker: Maker,
    /// Validated saddle dimensions and level rail pitch.
    pub saddle: Saddle,
    /// Optional explanatory note from `components.toml`.
    pub note: Option<String>,
    /// Leaf provenance entries for every physical value on this saddle.
    pub provenance: Vec<InputProvenance>,
}

impl CatalogSaddle {
    /// Underlying [`SaddleSpec`].
    #[must_use]
    pub const fn spec(&self) -> SaddleSpec {
        self.saddle.spec()
    }
}

/// A concrete stem (listed directly or expanded from a stem family) from `components.toml`.
#[derive(Clone, Debug)]
pub struct CatalogStem {
    /// Unique catalog identifier (for example, `"stem-market/90x-6"`).
    pub id: String,
    /// Product or generic origin metadata.
    pub maker: Maker,
    /// Validated stem clamp height, length, and angle.
    pub stem: Stem,
    /// Optional explanatory note from `components.toml`.
    pub note: Option<String>,
    /// Leaf provenance entries for every physical value on this stem.
    pub provenance: Vec<InputProvenance>,
}

impl CatalogStem {
    /// Underlying [`StemSpec`].
    #[must_use]
    pub const fn spec(&self) -> StemSpec {
        self.stem.spec()
    }
}

/// A handlebar from `components.toml`, defined directly or derived from a survey session.
#[derive(Clone, Debug)]
pub struct CatalogHandlebar {
    /// Unique catalog identifier for this handlebar.
    pub id: String,
    /// Product or generic origin metadata.
    pub maker: Maker,
    /// Validated side-view bar-clamp-to-grip vector.
    pub handlebar: Handlebar,
    /// Survey ID when derived via `from_survey`, or `None` when directly specified.
    pub from_survey: Option<String>,
    /// Optional explanatory note from `components.toml`.
    pub note: Option<String>,
    /// Leaf provenance entries for the handlebar vector (direct or survey-derived).
    pub provenance: Vec<InputProvenance>,
}

impl CatalogHandlebar {
    /// Underlying [`HandlebarSpec`].
    #[must_use]
    pub const fn spec(&self) -> HandlebarSpec {
        self.handlebar.spec()
    }
}

/// A lower headset cup from `components.toml`.
#[derive(Clone, Debug)]
pub struct CatalogLowerCup {
    /// Unique catalog identifier for this lower cup.
    pub id: String,
    /// Product or generic origin metadata.
    pub maker: Maker,
    /// Validated cup SHIS standard and stack height.
    pub lower_cup: LowerCup,
    /// Optional explanatory note from `components.toml`.
    pub note: Option<String>,
    /// Leaf provenance entries for every physical value on this lower cup.
    pub provenance: Vec<InputProvenance>,
}

impl CatalogLowerCup {
    /// Underlying [`LowerCupSpec`].
    #[must_use]
    pub const fn spec(&self) -> LowerCupSpec {
        self.lower_cup.spec()
    }
}

/// An upper headset assembly from `components.toml`.
#[derive(Clone, Debug)]
pub struct CatalogUpperHeadset {
    /// Unique catalog identifier for this upper headset.
    pub id: String,
    /// Product or generic origin metadata.
    pub maker: Maker,
    /// Validated physical upper headset stack.
    pub spec: UpperHeadsetSpec,
    /// Optional explanatory note from `components.toml`.
    pub note: Option<String>,
    /// Leaf provenance entries for every physical value on this upper headset.
    pub provenance: Vec<InputProvenance>,
}

impl CatalogUpperHeadset {
    /// Underlying [`UpperHeadsetSpec`].
    #[must_use]
    pub const fn spec(&self) -> UpperHeadsetSpec {
        self.spec
    }
}

/// A mounted wheel and tire outside radius from `components.toml`.
#[derive(Clone, Debug)]
pub struct CatalogWheel {
    /// Unique catalog identifier for this wheel/tire option.
    pub id: String,
    /// Product or generic origin metadata.
    pub maker: Maker,
    /// Validated outside wheel radius.
    pub spec: WheelSpec,
    /// Optional explanatory note from `components.toml`.
    pub note: Option<String>,
    /// Leaf provenance entries for every physical value on this wheel.
    pub provenance: Vec<InputProvenance>,
}

impl CatalogWheel {
    /// Underlying [`WheelSpec`].
    #[must_use]
    pub const fn spec(&self) -> WheelSpec {
        self.spec
    }
}

/// A concentric or eccentric bottom bracket from `components.toml`.
#[derive(Clone, Debug)]
pub struct CatalogBottomBracket {
    /// Unique catalog identifier for this bottom bracket.
    pub id: String,
    /// Product or generic origin metadata.
    pub maker: Maker,
    /// Validated concentric or eccentric bottom bracket specification.
    pub spec: BottomBracketSpec,
    /// Optional explanatory note from `components.toml`.
    pub note: Option<String>,
    /// Leaf provenance entries for every physical value on this bottom bracket.
    pub provenance: Vec<InputProvenance>,
}

impl CatalogBottomBracket {
    /// Underlying [`BottomBracketSpec`].
    #[must_use]
    pub const fn spec(&self) -> BottomBracketSpec {
        self.spec
    }
}

/// Catalog identifiers for the 11 parts entering a complete build.
#[derive(Copy, Clone, Debug, PartialEq, Eq)]
pub struct BuildPartIds<'a> {
    /// Catalog frame identifier.
    pub frame_id: &'a str,
    /// Frame size label.
    pub size: &'a str,
    /// Catalog bottom bracket identifier.
    pub bottom_bracket_id: &'a str,
    /// Catalog lower headset cup identifier.
    pub lower_headset_cup_id: &'a str,
    /// Catalog upper headset identifier.
    pub upper_headset_id: &'a str,
    /// Catalog fork identifier.
    pub fork_id: &'a str,
    /// Catalog rear wheel identifier.
    pub rear_wheel_id: &'a str,
    /// Catalog front wheel identifier.
    pub front_wheel_id: &'a str,
    /// Catalog seatpost identifier.
    pub seatpost_id: &'a str,
    /// Catalog saddle identifier.
    pub saddle_id: &'a str,
    /// Catalog stem identifier.
    pub stem_id: &'a str,
    /// Catalog handlebar identifier.
    pub handlebar_id: &'a str,
}

/// Complete validated catalog of frames, forks, seatposts, and cockpit/chassis components.
#[derive(Clone, Debug)]
pub struct Catalog {
    sources: Sources,
    frames: Registry<CatalogFrame>,
    forks: Registry<CatalogFork>,
    seatposts: Registry<CatalogSeatpost>,
    saddles: Registry<CatalogSaddle>,
    stems: Registry<CatalogStem>,
    handlebars: Registry<CatalogHandlebar>,
    lower_cups: Registry<CatalogLowerCup>,
    upper_headsets: Registry<CatalogUpperHeadset>,
    wheels: Registry<CatalogWheel>,
    bottom_brackets: Registry<CatalogBottomBracket>,
}

/// Loads `sources.toml`, all catalog TOML files, and `surveys.toml` from `dir`.
///
/// Resolves survey sessions from catalog part specs and derives `from_survey`
/// handlebars in a single acyclic load pass.
///
/// # Errors
///
/// Fails if any TOML file is missing, fails strict deserialization (`deny_unknown_fields`),
/// has broken source citations, duplicate IDs, invalid domain geometry, incompatible survey
/// parts, missing or mismatched `fork_seated_sag_mm`, or unknown cross-file part/survey IDs.
pub fn load_data_dir(dir: &Path) -> Result<(Catalog, Surveys), DataError> {
    let sources = Sources::load_file(&dir.join("sources.toml"))?;
    let frames_file: FramesFile = read_toml(&dir.join("frames.toml"))?;
    let forks_file: ForksFile = read_toml(&dir.join("forks.toml"))?;
    let seatposts_file: SeatpostsFile = read_toml(&dir.join("seatposts.toml"))?;
    let components_file: ComponentsFile = read_toml(&dir.join("components.toml"))?;

    let frames = load_frames(&sources, frames_file)?;
    let forks = load_forks(&sources, forks_file)?;
    let seatposts = load_seatposts(&sources, seatposts_file)?;
    let saddles = load_saddles(&sources, components_file.saddles)?;
    let stems = load_stems(
        &sources,
        components_file.stems,
        components_file.stem_families,
    )?;
    let lower_cups = load_lower_cups(&sources, components_file.lower_headset_cups)?;
    let upper_headsets = load_upper_headsets(&sources, components_file.upper_headsets)?;
    let wheels = load_wheels(&sources, components_file.wheels)?;
    let bottom_brackets = load_bottom_brackets(&sources, components_file.bottom_brackets)?;

    let surveys = Surveys::load_with(&dir.join("surveys.toml"), &sources, |parts| {
        let frame = frames
            .get(&parts.frame_id)
            .ok_or_else(|| {
                DataError::Schema(format!(
                    "survey references unknown frame {:?}",
                    parts.frame_id
                ))
            })?
            .size(&parts.size)?;
        let fork = forks.get(&parts.fork_id).ok_or_else(|| {
            DataError::Schema(format!(
                "survey references unknown fork {:?}",
                parts.fork_id
            ))
        })?;
        let lower_cup = lower_cups.get(&parts.lower_headset_cup_id).ok_or_else(|| {
            DataError::Schema(format!(
                "survey references unknown lower_headset_cup {:?}",
                parts.lower_headset_cup_id
            ))
        })?;
        let wheel = wheels.get(&parts.wheel_id).ok_or_else(|| {
            DataError::Schema(format!(
                "survey references unknown wheel {:?}",
                parts.wheel_id
            ))
        })?;
        let seatpost = seatposts.get(&parts.seatpost_id).ok_or_else(|| {
            DataError::Schema(format!(
                "survey references unknown seatpost {:?}",
                parts.seatpost_id
            ))
        })?;
        Ok(SurveyPartSpecs {
            frame: frame.spec(),
            fork: fork.spec(),
            lower_cup: lower_cup.spec(),
            wheel: wheel.spec(),
            seatpost: seatpost.spec(),
        })
    })?;

    let handlebars = load_handlebars(
        &sources,
        &surveys,
        &frames,
        &forks,
        &lower_cups,
        components_file.handlebars,
    )?;

    let catalog = Catalog {
        sources,
        frames,
        forks,
        seatposts,
        saddles,
        stems,
        handlebars,
        lower_cups,
        upper_headsets,
        wheels,
        bottom_brackets,
    };
    Ok((catalog, surveys))
}

impl Catalog {
    /// Loads the catalog (including `from_survey` handlebars) from `dir`.
    ///
    /// Use [`load_data_dir`] when callers also need the resolved [`Surveys`].
    ///
    /// # Errors
    ///
    /// Propagates any [`DataError`] from [`load_data_dir`].
    pub fn load_dir(dir: &Path) -> Result<Self, DataError> {
        load_data_dir(dir).map(|(catalog, _)| catalog)
    }

    /// Source citation registry loaded from `sources.toml`.
    #[must_use]
    pub const fn sources(&self) -> &Sources {
        &self.sources
    }

    /// All loaded frame models in `frames.toml` declaration order.
    #[must_use]
    pub fn frames(&self) -> &[CatalogFrame] {
        self.frames.as_slice()
    }

    /// All loaded forks in `forks.toml` declaration order.
    #[must_use]
    pub fn forks(&self) -> &[CatalogFork] {
        self.forks.as_slice()
    }

    /// All loaded seatposts in `seatposts.toml` declaration order.
    #[must_use]
    pub fn seatposts(&self) -> &[CatalogSeatpost] {
        self.seatposts.as_slice()
    }

    /// All loaded saddles in `components.toml` declaration order.
    #[must_use]
    pub fn saddles(&self) -> &[CatalogSaddle] {
        self.saddles.as_slice()
    }

    /// All loaded stems (including expanded stem-family items) in declaration order.
    #[must_use]
    pub fn stems(&self) -> &[CatalogStem] {
        self.stems.as_slice()
    }

    /// All loaded handlebars in `components.toml` declaration order.
    #[must_use]
    pub fn handlebars(&self) -> &[CatalogHandlebar] {
        self.handlebars.as_slice()
    }

    /// All loaded lower headset cups in `components.toml` declaration order.
    #[must_use]
    pub fn lower_cups(&self) -> &[CatalogLowerCup] {
        self.lower_cups.as_slice()
    }

    /// All loaded upper headsets in `components.toml` declaration order.
    #[must_use]
    pub fn upper_headsets(&self) -> &[CatalogUpperHeadset] {
        self.upper_headsets.as_slice()
    }

    /// All loaded wheels in `components.toml` declaration order.
    #[must_use]
    pub fn wheels(&self) -> &[CatalogWheel] {
        self.wheels.as_slice()
    }

    /// All loaded bottom brackets in `components.toml` declaration order.
    #[must_use]
    pub fn bottom_brackets(&self) -> &[CatalogBottomBracket] {
        self.bottom_brackets.as_slice()
    }

    /// Looks up a frame model by `id`.
    ///
    /// # Errors
    ///
    /// Returns [`DataError::Schema`] if `id` is unknown.
    pub fn frame(&self, id: &str) -> Result<&CatalogFrame, DataError> {
        self.frames.require("frame", id)
    }

    /// Looks up a frame model and specific `size` label.
    ///
    /// # Errors
    ///
    /// Returns [`DataError::Schema`] if `id` or `size` is unknown.
    pub fn frame_size(
        &self,
        id: &str,
        size: &str,
    ) -> Result<(&CatalogFrame, &CatalogFrameSize), DataError> {
        let frame = self.frame(id)?;
        let frame_size = frame.size(size)?;
        Ok((frame, frame_size))
    }

    /// Looks up a fork by `id`.
    ///
    /// # Errors
    ///
    /// Returns [`DataError::Schema`] if `id` is unknown.
    pub fn fork(&self, id: &str) -> Result<&CatalogFork, DataError> {
        self.forks.require("fork", id)
    }

    /// Looks up a seatpost by `id`.
    ///
    /// # Errors
    ///
    /// Returns [`DataError::Schema`] if `id` is unknown.
    pub fn seatpost(&self, id: &str) -> Result<&CatalogSeatpost, DataError> {
        self.seatposts.require("seatpost", id)
    }

    /// Looks up a saddle by `id`.
    ///
    /// # Errors
    ///
    /// Returns [`DataError::Schema`] if `id` is unknown.
    pub fn saddle(&self, id: &str) -> Result<&CatalogSaddle, DataError> {
        self.saddles.require("saddle", id)
    }

    /// Looks up a stem by `id`.
    ///
    /// # Errors
    ///
    /// Returns [`DataError::Schema`] if `id` is unknown.
    pub fn stem(&self, id: &str) -> Result<&CatalogStem, DataError> {
        self.stems.require("stem", id)
    }

    /// Looks up a handlebar by `id`.
    ///
    /// # Errors
    ///
    /// Returns [`DataError::Schema`] if `id` is unknown.
    pub fn handlebar(&self, id: &str) -> Result<&CatalogHandlebar, DataError> {
        self.handlebars.require("handlebar", id)
    }

    /// Looks up a lower headset cup by `id`.
    ///
    /// # Errors
    ///
    /// Returns [`DataError::Schema`] if `id` is unknown.
    pub fn lower_cup(&self, id: &str) -> Result<&CatalogLowerCup, DataError> {
        self.lower_cups.require("lower_headset_cup", id)
    }

    /// Looks up an upper headset by `id`.
    ///
    /// # Errors
    ///
    /// Returns [`DataError::Schema`] if `id` is unknown.
    pub fn upper_headset(&self, id: &str) -> Result<&CatalogUpperHeadset, DataError> {
        self.upper_headsets.require("upper_headset", id)
    }

    /// Looks up a wheel by `id`.
    ///
    /// # Errors
    ///
    /// Returns [`DataError::Schema`] if `id` is unknown.
    pub fn wheel(&self, id: &str) -> Result<&CatalogWheel, DataError> {
        self.wheels.require("wheel", id)
    }

    /// Looks up a bottom bracket by `id`.
    ///
    /// # Errors
    ///
    /// Returns [`DataError::Schema`] if `id` is unknown.
    pub fn bottom_bracket(&self, id: &str) -> Result<&CatalogBottomBracket, DataError> {
        self.bottom_brackets.require("bottom_bracket", id)
    }

    /// Lists every deduplicated `assumed = true` input entering a complete build.
    ///
    /// Excludes scenario settings and catalog parts outside `parts`.
    ///
    /// # Errors
    ///
    /// Returns [`DataError::Schema`] if any part identifier or frame size in `parts` is unknown.
    pub fn build_assumptions(
        &self,
        parts: BuildPartIds<'_>,
    ) -> Result<Vec<AssumedInput>, DataError> {
        let (_, frame_size) = self.frame_size(parts.frame_id, parts.size)?;
        let bottom_bracket = self.bottom_bracket(parts.bottom_bracket_id)?;
        let lower_cup = self.lower_cup(parts.lower_headset_cup_id)?;
        let upper_headset = self.upper_headset(parts.upper_headset_id)?;
        let fork = self.fork(parts.fork_id)?;
        let rear_wheel = self.wheel(parts.rear_wheel_id)?;
        let front_wheel = self.wheel(parts.front_wheel_id)?;
        let seatpost = self.seatpost(parts.seatpost_id)?;
        let saddle = self.saddle(parts.saddle_id)?;
        let stem = self.stem(parts.stem_id)?;
        let handlebar = self.handlebar(parts.handlebar_id)?;

        Ok(dedup_assumed([
            frame_size.provenance.as_slice(),
            bottom_bracket.provenance.as_slice(),
            lower_cup.provenance.as_slice(),
            upper_headset.provenance.as_slice(),
            fork.provenance.as_slice(),
            rear_wheel.provenance.as_slice(),
            front_wheel.provenance.as_slice(),
            seatpost.provenance.as_slice(),
            saddle.provenance.as_slice(),
            stem.provenance.as_slice(),
            handlebar.provenance.as_slice(),
        ]))
    }

    /// Lists every deduplicated `assumed = true` input behind `survey` and its measured parts.
    ///
    /// # Errors
    ///
    /// Returns [`DataError::Schema`] if any part referenced by `survey.parts` is missing
    /// from this catalog.
    pub fn survey_assumptions(
        &self,
        survey: &ResolvedSurvey,
    ) -> Result<Vec<AssumedInput>, DataError> {
        let p = &survey.parts;
        let (_, frame_size) = self.frame_size(&p.frame_id, &p.size)?;
        let fork = self.fork(&p.fork_id)?;
        let lower_cup = self.lower_cup(&p.lower_headset_cup_id)?;
        let wheel = self.wheel(&p.wheel_id)?;
        let seatpost = self.seatpost(&p.seatpost_id)?;

        Ok(dedup_assumed([
            survey.provenance.as_slice(),
            frame_size.provenance.as_slice(),
            fork.provenance.as_slice(),
            lower_cup.provenance.as_slice(),
            wheel.provenance.as_slice(),
            seatpost.provenance.as_slice(),
        ]))
    }
}

fn dedup_assumed<'a>(groups: impl IntoIterator<Item = &'a [InputProvenance]>) -> Vec<AssumedInput> {
    let mut seen = HashSet::new();
    let mut out = Vec::new();
    for group in groups {
        for assumed in group.iter().filter_map(InputProvenance::to_assumed) {
            if seen.insert((assumed.owner.clone(), assumed.field.clone())) {
                out.push(assumed);
            }
        }
    }
    out
}

// Expand stem families at load time into first-class `CatalogStem` items with
// deterministic `<family_id>/<length>x<+/-angle>` IDs (normalizing `-0.0` to `+0`)
// so stem flips need no separate joint boolean and every emitted ID round-trips uniformly.
fn format_stem_id(family_id: &str, length_mm: f64, angle_deg: f64) -> String {
    let clean_length = if length_mm == 0.0 { 0.0 } else { length_mm };
    let clean_angle = if angle_deg == 0.0 { 0.0 } else { angle_deg };
    let angle_str = if clean_angle >= 0.0 {
        format!("+{clean_angle}")
    } else {
        format!("{clean_angle}")
    };
    format!("{family_id}/{clean_length}x{angle_str}")
}

fn load_frames(sources: &Sources, file: FramesFile) -> Result<Registry<CatalogFrame>, DataError> {
    let mut frames = Registry::new();
    for rec in file.frames {
        let id = non_empty_trimmed("frames.toml", "id", &rec.id)?;
        let frame_what = format!("frame {id}");
        if let Some(src) = &rec.source {
            sources.check_source(&frame_what, src)?;
        }
        let maker = rec.maker.validated(&frame_what)?;
        let lower_bore = parse_lower_bore(&rec.lower_bore)?;
        let note = optional_note(&frame_what, rec.note)?;
        if rec.sizes.is_empty() {
            return Err(DataError::Schema(format!(
                "{frame_what}: must define at least one size"
            )));
        }

        let mut sizes = Vec::with_capacity(rec.sizes.len());
        let mut seen_labels = HashSet::new();
        for size_rec in rec.sizes {
            let label = non_empty_trimmed(&frame_what, "sizes.label", &size_rec.label)?;
            if !seen_labels.insert(label.clone()) {
                return Err(DataError::Schema(format!(
                    "{frame_what}: duplicate size label {label:?}"
                )));
            }
            let what = format!("frame {id} {label}");
            let mut c = ProvenanceCollector::new(sources, what.clone(), rec.source.as_deref())?;
            let g = &size_rec.chart;

            let reach = match (
                c.opt_mm("reach_mm", &g.reach_mm)?,
                c.opt_mm("effective_top_tube_mm", &g.effective_top_tube_mm)?,
            ) {
                (Some(r), None) => ReachDimension::Reach(r),
                (None, Some(ett)) => ReachDimension::EffectiveTopTube(ett),
                _ => {
                    return Err(DataError::Schema(format!(
                        "{what}: must specify exactly one of reach_mm or effective_top_tube_mm"
                    )));
                }
            };
            let seat_tube = match (
                c.opt_mm("seat_tube_length_mm", &g.seat_tube_length_mm)?,
                c.opt_mm("seat_tube_cc_mm", &g.seat_tube_cc_mm)?,
                c.opt_mm("seat_tube_top_offset_mm", &g.seat_tube_top_offset_mm)?,
            ) {
                (Some(stl), None, None) => SeatTubeDimension::Length(stl),
                (None, Some(cc), Some(off)) => SeatTubeDimension::CenterToCenter {
                    center_to_center: cc,
                    top_offset: off,
                },
                _ => {
                    return Err(DataError::Schema(format!(
                        "{what}: must specify seat_tube_length_mm or (seat_tube_cc_mm + seat_tube_top_offset_mm)"
                    )));
                }
            };

            let min_post_insertion =
                c.mm("min_post_insertion_mm", &size_rec.min_post_insertion_mm)?;
            let max_post_insertion =
                c.mm("max_post_insertion_mm", &size_rec.max_post_insertion_mm)?;
            let frame = Frame::from_spec(FrameSpec::new(FrameChart {
                reach,
                stack: c.mm("stack_mm", &g.stack_mm)?,
                head_tube_angle: c.deg("head_tube_angle_deg", &g.head_tube_angle_deg)?,
                seat_tube_angle: c.deg("seat_tube_angle_deg", &g.seat_tube_angle_deg)?,
                head_tube_length: c.mm("head_tube_length_mm", &g.head_tube_length_mm)?,
                seat_tube,
                bb_drop: c.mm("bb_drop_mm", &g.bb_drop_mm)?,
                chainstay: c.mm("chainstay_mm", &g.chainstay_mm)?,
                lower_bore,
                min_post_insertion,
                max_post_insertion,
            })?);
            sizes.push(CatalogFrameSize {
                label,
                frame,
                provenance: c.into_entries(),
            });
        }

        frames.insert(
            "frame",
            id.clone(),
            CatalogFrame {
                id,
                maker,
                lower_bore,
                note,
                sizes,
            },
        )?;
    }
    Ok(frames)
}

fn load_forks(sources: &Sources, file: ForksFile) -> Result<Registry<CatalogFork>, DataError> {
    let mut forks = Registry::new();
    for rec in file.forks {
        let id = non_empty_trimmed("forks.toml", "id", &rec.id)?;
        let what = format!("fork {id}");
        let maker = rec.maker.validated(&what)?;
        let note = optional_note(&what, rec.note)?;
        let mut c = ProvenanceCollector::new(sources, what, rec.source.as_deref())?;
        let axle_to_crown = c.mm("axle_to_crown_mm", &rec.axle_to_crown_mm)?;
        let offset = c.mm("offset_mm", &rec.offset_mm)?;
        let steerer = parse_steerer(&rec.steerer)?;
        let spec = match &rec.travel_mm {
            Some(travel_rec) => {
                let travel = c.mm("travel_mm", travel_rec)?;
                ForkSpec::suspension(axle_to_crown, offset, travel, steerer)?
            }
            None => ForkSpec::rigid(axle_to_crown, offset, steerer)?,
        };
        forks.insert(
            "fork",
            id.clone(),
            CatalogFork {
                id,
                maker,
                fork: Fork::from_spec(spec),
                note,
                provenance: c.into_entries(),
            },
        )?;
    }
    Ok(forks)
}

fn load_seatposts(
    sources: &Sources,
    file: SeatpostsFile,
) -> Result<Registry<CatalogSeatpost>, DataError> {
    let mut seatposts = Registry::new();
    for rec in file.seatposts {
        let id = non_empty_trimmed("seatposts.toml", "id", &rec.id)?;
        let what = format!("seatpost {id}");
        let maker = rec.maker.validated(&what)?;
        let note = optional_note(&what, rec.note)?;
        let mut c = ProvenanceCollector::new(sources, what, rec.source.as_deref())?;
        let total_length = c.mm("total_length_mm", &rec.total_length_mm)?;
        let min_insertion = c.mm("min_insertion_mm", &rec.min_insertion_mm)?;
        let max_insertion = c.mm("max_insertion_mm", &rec.max_insertion_mm)?;
        let setback = c.mm("setback_mm", &rec.setback_mm)?;
        let rail_clamp_length = c.mm("rail_clamp_length_mm", &rec.rail_clamp_length_mm)?;
        let spec = match &rec.suspension {
            Some(sus) => {
                let along = c.mm(
                    "suspension.cradle_displacement_along_shaft_mm",
                    &sus.cradle_displacement_along_shaft_mm,
                )?;
                let rearward = c.mm(
                    "suspension.cradle_displacement_rearward_mm",
                    &sus.cradle_displacement_rearward_mm,
                )?;
                SeatpostSpec::linkage(
                    total_length,
                    min_insertion,
                    max_insertion,
                    setback,
                    rail_clamp_length,
                    along,
                    rearward,
                )?
            }
            None => SeatpostSpec::rigid(
                total_length,
                min_insertion,
                max_insertion,
                setback,
                rail_clamp_length,
            )?,
        };
        seatposts.insert(
            "seatpost",
            id.clone(),
            CatalogSeatpost {
                id,
                maker,
                seatpost: Seatpost::from_spec(spec),
                note,
                provenance: c.into_entries(),
            },
        )?;
    }
    Ok(seatposts)
}

fn load_saddles(
    sources: &Sources,
    records: Vec<SaddleRecord>,
) -> Result<Registry<CatalogSaddle>, DataError> {
    let mut saddles = Registry::new();
    for rec in records {
        let id = non_empty_trimmed("components.toml", "saddles.id", &rec.id)?;
        let what = format!("saddle {id}");
        let maker = rec.maker.validated(&what)?;
        let note = optional_note(&what, rec.note)?;
        let mut c = ProvenanceCollector::new(sources, what, rec.source.as_deref())?;
        let saddle = Saddle::from_spec(SaddleSpec::new(SaddleMeasurements {
            rail_center_to_brp: c.mm("rail_center_to_brp_mm", &rec.rail_center_to_brp_mm)?,
            rail_center_to_sit_bones: c.mm(
                "rail_center_to_sit_bones_mm",
                &rec.rail_center_to_sit_bones_mm,
            )?,
            rail_to_brp_height: c.mm("rail_to_brp_height_mm", &rec.rail_to_brp_height_mm)?,
            sit_bones_elevation: c.mm("sit_bones_elevation_mm", &rec.sit_bones_elevation_mm)?,
            rail_length: c.mm("rail_length_mm", &rec.rail_length_mm)?,
            nose_x: c.mm("nose_x_mm", &rec.nose_x_mm)?,
            tail_x: c.mm("tail_x_mm", &rec.tail_x_mm)?,
            level_rail_pitch: c.deg("level_rail_pitch_deg", &rec.level_rail_pitch_deg)?,
        })?);
        saddles.insert(
            "saddle",
            id.clone(),
            CatalogSaddle {
                id,
                maker,
                saddle,
                note,
                provenance: c.into_entries(),
            },
        )?;
    }
    Ok(saddles)
}

fn load_stems(
    sources: &Sources,
    stem_records: Vec<StemRecord>,
    family_records: Vec<StemFamilyRecord>,
) -> Result<Registry<CatalogStem>, DataError> {
    let mut stems = Registry::new();
    for rec in stem_records {
        let id = non_empty_trimmed("components.toml", "stems.id", &rec.id)?;
        let what = format!("stem {id}");
        let maker = rec.maker.validated(&what)?;
        let note = optional_note(&what, rec.note)?;
        let mut c = ProvenanceCollector::new(sources, what, rec.source.as_deref())?;
        let stem = Stem::new(
            c.mm("clamp_height_mm", &rec.clamp_height_mm)?,
            c.mm("length_mm", &rec.length_mm)?,
            c.deg("angle_deg", &rec.angle_deg)?,
        )?;
        stems.insert(
            "stem",
            id.clone(),
            CatalogStem {
                id,
                maker,
                stem,
                note,
                provenance: c.into_entries(),
            },
        )?;
    }

    let mut seen_families = HashSet::new();
    for fam in family_records {
        let family_id = non_empty_trimmed("components.toml", "stem_families.id", &fam.id)?;
        if !seen_families.insert(family_id.clone()) {
            return Err(DataError::Schema(format!(
                "duplicate stem_family id {family_id:?}"
            )));
        }
        let family_what = format!("stem_family {family_id}");
        let maker = fam.maker.validated(&family_what)?;
        let note = optional_note(&family_what, fam.note)?;
        if let Some(src) = &fam.source {
            sources.check_source(&family_what, src)?;
        }
        if fam.groups.is_empty() {
            return Err(DataError::Schema(format!(
                "{family_what}: must define at least one stem group"
            )));
        }

        for group in &fam.groups {
            let group_default = group.source.as_deref().or(fam.source.as_deref());
            if let Some(src) = &group.source {
                sources.check_source(&family_what, src)?;
            }
            if group.angles_deg.is_empty() {
                return Err(DataError::Schema(format!(
                    "{family_what}: stem group angles_deg cannot be empty"
                )));
            }
            let (raw_len, _) =
                sources.resolve(&family_what, "length_mm", group_default, &group.length_mm)?;

            for angle_rec in &group.angles_deg {
                let (raw_angle, _) =
                    sources.resolve(&family_what, "angle_deg", group_default, angle_rec)?;
                let derived_id = format_stem_id(&family_id, raw_len, raw_angle);
                let stem_what = format!("stem {derived_id}");
                let mut c = ProvenanceCollector::new(sources, stem_what, fam.source.as_deref())?;
                let clamp_height = c.mm("clamp_height_mm", &fam.clamp_height_mm)?;
                let length = c.mm_with_default("length_mm", group_default, &group.length_mm)?;
                let angle = c.deg_with_default("angle_deg", group_default, angle_rec)?;
                let stem = Stem::new(clamp_height, length, angle)?;
                stems.insert(
                    "stem",
                    derived_id.clone(),
                    CatalogStem {
                        id: derived_id,
                        maker: maker.clone(),
                        stem,
                        note: note.clone(),
                        provenance: c.into_entries(),
                    },
                )?;
            }
        }
    }

    Ok(stems)
}

fn load_handlebars(
    sources: &Sources,
    surveys: &Surveys,
    frames: &Registry<CatalogFrame>,
    forks: &Registry<CatalogFork>,
    lower_cups: &Registry<CatalogLowerCup>,
    records: Vec<HandlebarRecord>,
) -> Result<Registry<CatalogHandlebar>, DataError> {
    let mut handlebars = Registry::new();
    for rec in records {
        let id = non_empty_trimmed("components.toml", "handlebars.id", &rec.id)?;
        let what = format!("handlebar {id}");
        let maker = rec.maker.validated(&what)?;
        let note = optional_note(&what, rec.note)?;

        let (handlebar, from_survey, provenance) = match (rec.clamp_to_grip_mm, rec.from_survey) {
            (Some(vec), None) => {
                let mut c = ProvenanceCollector::new(sources, what, rec.source.as_deref())?;
                let dx = c.mm("clamp_to_grip_mm.x_mm", &vec.x_mm)?;
                let dy = c.mm("clamp_to_grip_mm.y_mm", &vec.y_mm)?;
                let spec = HandlebarSpec::new(Vector::<PartLocal>::new(dx, dy))?;
                (Handlebar::from_spec(spec), None, c.into_entries())
            }
            (None, Some(survey_id)) => {
                // Derive `from_survey` bar-local coordinates once at load time from the survey's
                // dynamic pose so the workshop reading has one home and cannot disagree across files.
                if rec.source.is_some() {
                    return Err(DataError::Schema(format!(
                        "{what}: from_survey handlebar cannot also specify source"
                    )));
                }
                let survey_id = non_empty_trimmed(&what, "from_survey", &survey_id)?;
                let survey = surveys.survey(&survey_id)?;
                let frame_size = frames
                    .require("frame", &survey.parts.frame_id)?
                    .size(&survey.parts.size)?;
                let fork = forks.require("fork", &survey.parts.fork_id)?;
                let lower_cup =
                    lower_cups.require("lower_headset_cup", &survey.parts.lower_headset_cup_id)?;
                let handlebar = Handlebar::from_placed_vector(survey.dynamic_clamp_to_grip)?;
                let provenance =
                    handlebar_provenance_from_survey(survey, frame_size, fork, lower_cup);
                (handlebar, Some(survey_id), provenance)
            }
            (Some(_), Some(_)) | (None, None) => {
                return Err(DataError::Schema(format!(
                    "{what}: must specify exactly one of clamp_to_grip_mm or from_survey"
                )));
            }
        };

        handlebars.insert(
            "handlebar",
            id.clone(),
            CatalogHandlebar {
                id,
                maker,
                handlebar,
                from_survey,
                note,
                provenance,
            },
        )?;
    }
    Ok(handlebars)
}

fn handlebar_provenance_from_survey(
    survey: &ResolvedSurvey,
    frame_size: &CatalogFrameSize,
    fork: &CatalogFork,
    lower_cup: &CatalogLowerCup,
) -> Vec<InputProvenance> {
    let mut seen = HashSet::new();
    let mut out = Vec::new();
    let mut push_unique = |entry: &InputProvenance| {
        if seen.insert((entry.owner.clone(), entry.field.clone())) {
            out.push(entry.clone());
        }
    };

    for entry in &survey.provenance {
        if entry.field.starts_with("static_clamp_to_grip_mm.")
            || entry.field == "fork_seated_sag_mm"
        {
            push_unique(entry);
        }
    }
    for entry in &frame_size.provenance {
        if entry.field != "min_post_insertion_mm" && entry.field != "max_post_insertion_mm" {
            push_unique(entry);
        }
    }
    for entry in &fork.provenance {
        push_unique(entry);
    }
    for entry in &lower_cup.provenance {
        push_unique(entry);
    }
    out
}

fn load_lower_cups(
    sources: &Sources,
    records: Vec<LowerCupRecord>,
) -> Result<Registry<CatalogLowerCup>, DataError> {
    let mut cups = Registry::new();
    for rec in records {
        let id = non_empty_trimmed("components.toml", "lower_headset_cups.id", &rec.id)?;
        let what = format!("lower_cup {id}");
        let maker = rec.maker.validated(&what)?;
        let note = optional_note(&what, rec.note)?;
        let standard = parse_cup_standard(&rec.standard)?;
        let mut c = ProvenanceCollector::new(sources, what, rec.source.as_deref())?;
        let stack = c.mm("stack_mm", &rec.stack_mm)?;
        let lower_cup = LowerCup::new(standard, stack)?;
        cups.insert(
            "lower_headset_cup",
            id.clone(),
            CatalogLowerCup {
                id,
                maker,
                lower_cup,
                note,
                provenance: c.into_entries(),
            },
        )?;
    }
    Ok(cups)
}

fn load_upper_headsets(
    sources: &Sources,
    records: Vec<UpperHeadsetRecord>,
) -> Result<Registry<CatalogUpperHeadset>, DataError> {
    let mut upper_headsets = Registry::new();
    for rec in records {
        let id = non_empty_trimmed("components.toml", "upper_headsets.id", &rec.id)?;
        let what = format!("upper_headset {id}");
        let maker = rec.maker.validated(&what)?;
        let note = optional_note(&what, rec.note)?;
        let mut c = ProvenanceCollector::new(sources, what, rec.source.as_deref())?;
        let spec = UpperHeadsetSpec::new(c.mm("stack_mm", &rec.stack_mm)?)?;
        upper_headsets.insert(
            "upper_headset",
            id.clone(),
            CatalogUpperHeadset {
                id,
                maker,
                spec,
                note,
                provenance: c.into_entries(),
            },
        )?;
    }
    Ok(upper_headsets)
}

fn load_wheels(
    sources: &Sources,
    records: Vec<WheelRecord>,
) -> Result<Registry<CatalogWheel>, DataError> {
    let mut wheels = Registry::new();
    for rec in records {
        let id = non_empty_trimmed("components.toml", "wheels.id", &rec.id)?;
        let what = format!("wheel {id}");
        let maker = rec.maker.validated(&what)?;
        let note = optional_note(&what, rec.note)?;
        let mut c = ProvenanceCollector::new(sources, what, rec.source.as_deref())?;
        let spec = WheelSpec::new(c.mm("radius_mm", &rec.radius_mm)?)?;
        wheels.insert(
            "wheel",
            id.clone(),
            CatalogWheel {
                id,
                maker,
                spec,
                note,
                provenance: c.into_entries(),
            },
        )?;
    }
    Ok(wheels)
}

fn load_bottom_brackets(
    sources: &Sources,
    records: Vec<BottomBracketRecord>,
) -> Result<Registry<CatalogBottomBracket>, DataError> {
    let mut bbs = Registry::new();
    for rec in records {
        let (id, maker, spec, note, provenance) = match rec {
            BottomBracketRecord::Concentric {
                id,
                maker,
                source,
                note,
            } => {
                let id = non_empty_trimmed("components.toml", "bottom_brackets.id", &id)?;
                let what = format!("bottom_bracket {id}");
                let maker = maker.validated(&what)?;
                let note = optional_note(&what, note)?;
                let c = ProvenanceCollector::new(sources, what, source.as_deref())?;
                (
                    id,
                    maker,
                    BottomBracketSpec::concentric(),
                    note,
                    c.into_entries(),
                )
            }
            BottomBracketRecord::Eccentric {
                id,
                maker,
                source,
                spindle_offset_mm,
                min_rotation_deg,
                max_rotation_deg,
                note,
            } => {
                let id = non_empty_trimmed("components.toml", "bottom_brackets.id", &id)?;
                let what = format!("bottom_bracket {id}");
                let maker = maker.validated(&what)?;
                let note = optional_note(&what, note)?;
                let mut c = ProvenanceCollector::new(sources, what, source.as_deref())?;
                let spec = BottomBracketSpec::eccentric(
                    c.mm("spindle_offset_mm", &spindle_offset_mm)?,
                    c.deg("min_rotation_deg", &min_rotation_deg)?,
                    c.deg("max_rotation_deg", &max_rotation_deg)?,
                )?;
                (id, maker, spec, note, c.into_entries())
            }
        };
        bbs.insert(
            "bottom_bracket",
            id.clone(),
            CatalogBottomBracket {
                id,
                maker,
                spec,
                note,
                provenance,
            },
        )?;
    }
    Ok(bbs)
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::parse::parse_toml_str;
    use crate::sources::SourceRecord;
    use bike::{Deg, Mm};

    fn sources() -> Sources {
        let rec = |id: &str| SourceRecord {
            id: id.into(),
            record: "docs/example.md".into(),
            note: "example".into(),
        };
        Sources::from_records(vec![rec("chart"), rec("stem-src"), rec("bar-src")]).unwrap()
    }

    fn parse_components(text: &str) -> ComponentsFile {
        parse_toml_str(text, Path::new("components.toml")).unwrap()
    }

    #[test]
    fn stem_family_expansion_formats_signed_angles_and_normalizes_negative_zero() {
        let sources = sources();
        let file = parse_components(
            r#"
saddles = []
handlebars = []
lower_headset_cups = []
upper_headsets = []
wheels = []
bottom_brackets = []

[[stems]]
id = "custom-stem"
maker = { kind = "product", brand = "Custom", model = "Direct" }
source = "stem-src"
clamp_height_mm = 42.0
length_mm = 75.0
angle_deg = 8.0

[[stem_families]]
id = "stem-market"
maker = { kind = "generic" }
source = "stem-src"
clamp_height_mm = { value = 40.0, assumed = true, note = "typical clamp height" }
groups = [
  { length_mm = 90.0, angles_deg = [-6.0, -0.0, 6.0] },
  { length_mm = 85.5, angles_deg = [-17.5, 5.5] },
]
"#,
        );
        let stems = load_stems(&sources, file.stems, file.stem_families).unwrap();
        assert_eq!(stems.len(), 6);
        assert!(stems.contains("custom-stem"));
        assert!(stems.contains("stem-market/90x-6"));
        assert!(stems.contains("stem-market/90x+0"));
        assert!(!stems.contains("stem-market/90x-0"));
        assert!(stems.contains("stem-market/90x+6"));
        assert!(stems.contains("stem-market/85.5x-17.5"));
        assert!(stems.contains("stem-market/85.5x+5.5"));

        let s0 = stems.get("stem-market/90x+0").unwrap();
        assert_eq!(s0.spec().length(), Mm::from_const(90.0));
        assert_eq!(s0.spec().angle(), Deg::ZERO);
        assert_eq!(s0.spec().clamp_height(), Mm::from_const(40.0));
        assert_eq!(s0.maker.kind(), crate::parse::MakerKind::Generic);

        // Duplicate after -0.0 -> +0 normalization must fail closed.
        let dup_zero = parse_components(
            r#"
saddles = []
handlebars = []
lower_headset_cups = []
upper_headsets = []
wheels = []
bottom_brackets = []

[[stem_families]]
id = "stem-market"
maker = { kind = "generic" }
source = "stem-src"
clamp_height_mm = 40.0
groups = [
  { length_mm = 90.0, angles_deg = [-0.0, 0.0] },
]
"#,
        );
        let err = load_stems(&sources, dup_zero.stems, dup_zero.stem_families).unwrap_err();
        assert!(err.to_string().contains("stem-market/90x+0"), "{err}");

        // Collision between discrete stem and stem family must fail closed.
        let collide = parse_components(
            r#"
saddles = []
handlebars = []
lower_headset_cups = []
upper_headsets = []
wheels = []
bottom_brackets = []

[[stems]]
id = "stem-market/90x+6"
maker = { kind = "generic" }
source = "stem-src"
clamp_height_mm = 40.0
length_mm = 90.0
angle_deg = 6.0

[[stem_families]]
id = "stem-market"
maker = { kind = "generic" }
source = "stem-src"
clamp_height_mm = 40.0
groups = [
  { length_mm = 90.0, angles_deg = [6.0] },
]
"#,
        );
        let err = load_stems(&sources, collide.stems, collide.stem_families).unwrap_err();
        assert!(err.to_string().contains("duplicate stem id"), "{err}");
    }

    #[test]
    fn handlebar_validation_handles_direct_and_rejects_ambiguous_or_missing_survey() {
        let sources = sources();
        let empty_surveys = Surveys::from_toml_str_with(
            "surveys = []",
            Path::new("surveys.toml"),
            &sources,
            |_| unreachable!(),
        )
        .unwrap();

        let direct = parse_components(
            r#"
saddles = []
lower_headset_cups = []
upper_headsets = []
wheels = []
bottom_brackets = []

[[handlebars]]
id = "flat-bar"
maker = { kind = "generic" }
source = "bar-src"
clamp_to_grip_mm = { x_mm = -20.0, y_mm = 15.0 }
"#,
        );
        let empty_frames = Registry::new();
        let empty_forks = Registry::new();
        let empty_cups = Registry::new();
        let loaded = load_handlebars(
            &sources,
            &empty_surveys,
            &empty_frames,
            &empty_forks,
            &empty_cups,
            direct.handlebars,
        )
        .unwrap();
        let flat = loaded.get("flat-bar").unwrap();
        assert_eq!(
            flat.spec().clamp_to_grip(),
            Vector::<PartLocal>::new(Mm::from_const(-20.0), Mm::from_const(15.0))
        );
        assert_eq!(flat.from_survey, None);

        for (bad_toml, expected) in [
            (
                r#"
saddles = []
lower_headset_cups = []
upper_headsets = []
wheels = []
bottom_brackets = []
[[handlebars]]
id = "both"
maker = { kind = "generic" }
source = "bar-src"
clamp_to_grip_mm = { x_mm = -20.0, y_mm = 15.0 }
from_survey = "missing"
"#,
                "exactly one",
            ),
            (
                r#"
saddles = []
lower_headset_cups = []
upper_headsets = []
wheels = []
bottom_brackets = []
[[handlebars]]
id = "neither"
maker = { kind = "generic" }
"#,
                "exactly one",
            ),
            (
                r#"
saddles = []
lower_headset_cups = []
upper_headsets = []
wheels = []
bottom_brackets = []
[[handlebars]]
id = "survey-with-source"
maker = { kind = "generic" }
source = "bar-src"
from_survey = "missing"
"#,
                "cannot also specify source",
            ),
            (
                r#"
saddles = []
lower_headset_cups = []
upper_headsets = []
wheels = []
bottom_brackets = []
[[handlebars]]
id = "missing-survey"
maker = { kind = "generic" }
from_survey = "no-such-survey"
"#,
                "unknown survey",
            ),
        ] {
            let parsed = parse_components(bad_toml);
            let err = load_handlebars(
                &sources,
                &empty_surveys,
                &empty_frames,
                &empty_forks,
                &empty_cups,
                parsed.handlebars,
            )
            .unwrap_err();
            assert!(err.to_string().contains(expected), "{err}");
        }
    }

    #[test]
    fn frame_schema_rejects_missing_or_conflicting_dimensions_and_duplicates() {
        let sources = sources();
        let valid_size = r#"
[[frames.sizes]]
label = "M"
min_post_insertion_mm = { value = 0.0, assumed = true, note = "none" }
max_post_insertion_mm = { value = 400.0, assumed = true, note = "est" }
[frames.sizes.chart]
reach_mm = 420.0
stack_mm = 600.0
head_tube_angle_deg = 69.0
seat_tube_angle_deg = 74.0
head_tube_length_mm = 110.0
seat_tube_length_mm = 420.0
bb_drop_mm = 65.0
chainstay_mm = 435.0
"#;

        // Duplicate size label within one frame.
        let dup_size = format!(
            "[[frames]]\nid = \"f1\"\nmaker = {{ kind = \"generic\" }}\nlower_bore = \"44_pressed\"\nsource = \"chart\"\n{valid_size}\n{valid_size}"
        );
        let parsed: FramesFile = parse_toml_str(&dup_size, Path::new("frames.toml")).unwrap();
        let err = load_frames(&sources, parsed).unwrap_err();
        assert!(err.to_string().contains("duplicate size"), "{err}");

        // Duplicate frame id.
        let dup_frame = format!(
            "[[frames]]\nid = \"f1\"\nmaker = {{ kind = \"generic\" }}\nlower_bore = \"44_pressed\"\nsource = \"chart\"\n{valid_size}\n[[frames]]\nid = \"f1\"\nmaker = {{ kind = \"generic\" }}\nlower_bore = \"44_pressed\"\nsource = \"chart\"\n{valid_size}"
        );
        let parsed: FramesFile = parse_toml_str(&dup_frame, Path::new("frames.toml")).unwrap();
        let err = load_frames(&sources, parsed).unwrap_err();
        assert!(err.to_string().contains("duplicate frame id"), "{err}");

        // Both reach_mm and effective_top_tube_mm.
        let both_reach = r#"
[[frames]]
id = "f1"
maker = { kind = "generic" }
lower_bore = "44_pressed"
source = "chart"
[[frames.sizes]]
label = "M"
min_post_insertion_mm = 0.0
max_post_insertion_mm = 400.0
[frames.sizes.chart]
reach_mm = 420.0
effective_top_tube_mm = 600.0
stack_mm = 600.0
head_tube_angle_deg = 69.0
seat_tube_angle_deg = 74.0
head_tube_length_mm = 110.0
seat_tube_length_mm = 420.0
bb_drop_mm = 65.0
chainstay_mm = 435.0
"#;
        let parsed: FramesFile = parse_toml_str(both_reach, Path::new("frames.toml")).unwrap();
        let err = load_frames(&sources, parsed).unwrap_err();
        assert!(err.to_string().contains("reach_mm"), "{err}");

        // Unknown TOML field rejected.
        let unknown_field = format!(
            "[[frames]]\nid = \"f1\"\nmaker = {{ kind = \"generic\" }}\nlower_bore = \"44_pressed\"\nsource = \"chart\"\nextra_key = 1\n{valid_size}"
        );
        assert!(matches!(
            parse_toml_str::<FramesFile>(&unknown_field, Path::new("frames.toml")).unwrap_err(),
            DataError::Toml { .. }
        ));
    }

    #[test]
    fn eccentric_bottom_bracket_loads_and_rejects_invalid_limits() {
        let sources = sources();
        let ok = parse_components(
            r#"
saddles = []
handlebars = []
lower_headset_cups = []
upper_headsets = []
wheels = []

[[bottom_brackets]]
id = "ebb-8.5"
maker = { kind = "generic" }
source = "chart"
kind = "eccentric"
spindle_offset_mm = 8.5
min_rotation_deg = -180.0
max_rotation_deg = 180.0
"#,
        );
        let bbs = load_bottom_brackets(&sources, ok.bottom_brackets).unwrap();
        let ebb = bbs.get("ebb-8.5").unwrap();
        assert!(ebb.spec().is_eccentric());
        assert_eq!(ebb.spec().spindle_offset(), Mm::from_const(8.5));

        let bad = parse_components(
            r#"
saddles = []
handlebars = []
lower_headset_cups = []
upper_headsets = []
wheels = []

[[bottom_brackets]]
id = "ebb-bad"
maker = { kind = "generic" }
source = "chart"
kind = "eccentric"
spindle_offset_mm = 0.0
min_rotation_deg = -180.0
max_rotation_deg = 180.0
"#,
        );
        assert!(matches!(
            load_bottom_brackets(&sources, bad.bottom_brackets).unwrap_err(),
            DataError::Domain(_)
        ));
    }

    #[test]
    fn stem_family_schema_rejects_duplicates_empty_lists_and_unknown_sources() {
        let sources = sources();
        for (case, body, expected) in [
            (
                "duplicate stem_families.id",
                r#"
[[stem_families]]
id = "fam-a"
maker = { kind = "generic" }
source = "stem-src"
clamp_height_mm = 40.0
groups = [{ length_mm = 80.0, angles_deg = [6.0] }]

[[stem_families]]
id = "fam-a"
maker = { kind = "generic" }
source = "stem-src"
clamp_height_mm = 40.0
groups = [{ length_mm = 90.0, angles_deg = [6.0] }]
"#,
                "duplicate stem_family id",
            ),
            (
                "empty groups",
                r#"
[[stem_families]]
id = "fam-empty-groups"
maker = { kind = "generic" }
source = "stem-src"
clamp_height_mm = 40.0
groups = []
"#,
                "at least one stem group",
            ),
            (
                "empty angles_deg",
                r#"
[[stem_families]]
id = "fam-empty-angles"
maker = { kind = "generic" }
source = "stem-src"
clamp_height_mm = 40.0
groups = [{ length_mm = 80.0, angles_deg = [] }]
"#,
                "angles_deg cannot be empty",
            ),
            (
                "unknown family source",
                r#"
[[stem_families]]
id = "fam-bad-src"
maker = { kind = "generic" }
source = "no-such-source"
clamp_height_mm = 40.0
groups = [{ length_mm = 80.0, angles_deg = [6.0] }]
"#,
                "unknown source",
            ),
            (
                "unknown group source",
                r#"
[[stem_families]]
id = "fam-bad-group-src"
maker = { kind = "generic" }
source = "stem-src"
clamp_height_mm = 40.0
groups = [{ source = "no-such-source", length_mm = 80.0, angles_deg = [6.0] }]
"#,
                "unknown source",
            ),
        ] {
            let full = format!(
                "saddles = []\nhandlebars = []\nlower_headset_cups = []\nupper_headsets = []\nwheels = []\nbottom_brackets = []\n{body}"
            );
            let parsed = parse_components(&full);
            let err = load_stems(&sources, parsed.stems, parsed.stem_families).unwrap_err();
            assert!(
                matches!(err, DataError::Schema(_)),
                "{case}: expected DataError::Schema, got {err:?}"
            );
            assert!(
                err.to_string().contains(expected),
                "{case}: expected {expected:?} in {err}"
            );
        }
    }

    #[test]
    fn frame_schema_rejects_empty_sizes_unknown_source_missing_reach_and_invalid_seat_tube() {
        let sources = sources();

        // Empty frames.sizes.
        let empty_sizes = r#"
[[frames]]
id = "f-empty"
maker = { kind = "generic" }
lower_bore = "44_pressed"
source = "chart"
sizes = []
"#;
        let parsed: FramesFile = parse_toml_str(empty_sizes, Path::new("frames.toml")).unwrap();
        let err = load_frames(&sources, parsed).unwrap_err();
        assert!(matches!(err, DataError::Schema(_)), "{err:?}");
        assert!(err.to_string().contains("at least one size"), "{err}");

        // Unknown frame source.
        let bad_source = r#"
[[frames]]
id = "f-bad-src"
maker = { kind = "generic" }
lower_bore = "44_pressed"
source = "missing-source"
[[frames.sizes]]
label = "M"
min_post_insertion_mm = 0.0
max_post_insertion_mm = 400.0
[frames.sizes.chart]
reach_mm = 420.0
stack_mm = 600.0
head_tube_angle_deg = 69.0
seat_tube_angle_deg = 74.0
head_tube_length_mm = 110.0
seat_tube_length_mm = 420.0
bb_drop_mm = 65.0
chainstay_mm = 435.0
"#;
        let parsed: FramesFile = parse_toml_str(bad_source, Path::new("frames.toml")).unwrap();
        let err = load_frames(&sources, parsed).unwrap_err();
        assert!(matches!(err, DataError::Schema(_)), "{err:?}");
        assert!(err.to_string().contains("unknown source"), "{err}");

        // Missing both reach_mm and effective_top_tube_mm.
        let missing_reach = r#"
[[frames]]
id = "f-no-reach"
maker = { kind = "generic" }
lower_bore = "44_pressed"
source = "chart"
[[frames.sizes]]
label = "M"
min_post_insertion_mm = 0.0
max_post_insertion_mm = 400.0
[frames.sizes.chart]
stack_mm = 600.0
head_tube_angle_deg = 69.0
seat_tube_angle_deg = 74.0
head_tube_length_mm = 110.0
seat_tube_length_mm = 420.0
bb_drop_mm = 65.0
chainstay_mm = 435.0
"#;
        let parsed: FramesFile = parse_toml_str(missing_reach, Path::new("frames.toml")).unwrap();
        let err = load_frames(&sources, parsed).unwrap_err();
        assert!(matches!(err, DataError::Schema(_)), "{err:?}");
        assert!(
            err.to_string().contains("reach_mm")
                && err.to_string().contains("effective_top_tube_mm"),
            "{err}"
        );

        // Invalid seat_tube_* field combinations.
        for (case, seat_tube_fields) in [
            ("none set", ""),
            ("cc without top_offset", "seat_tube_cc_mm = 400.0"),
            ("top_offset without cc", "seat_tube_top_offset_mm = 20.0"),
            (
                "length with cc",
                "seat_tube_length_mm = 420.0\nseat_tube_cc_mm = 400.0",
            ),
            (
                "length with top_offset",
                "seat_tube_length_mm = 420.0\nseat_tube_top_offset_mm = 20.0",
            ),
            (
                "all three set",
                "seat_tube_length_mm = 420.0\nseat_tube_cc_mm = 400.0\nseat_tube_top_offset_mm = 20.0",
            ),
        ] {
            let bad_st = format!(
                r#"
[[frames]]
id = "f-bad-st"
maker = {{ kind = "generic" }}
lower_bore = "44_pressed"
source = "chart"
[[frames.sizes]]
label = "M"
min_post_insertion_mm = 0.0
max_post_insertion_mm = 400.0
[frames.sizes.chart]
reach_mm = 420.0
stack_mm = 600.0
head_tube_angle_deg = 69.0
seat_tube_angle_deg = 74.0
head_tube_length_mm = 110.0
{seat_tube_fields}
bb_drop_mm = 65.0
chainstay_mm = 435.0
"#
            );
            let parsed: FramesFile = parse_toml_str(&bad_st, Path::new("frames.toml")).unwrap();
            let err = load_frames(&sources, parsed).unwrap_err();
            assert!(
                matches!(err, DataError::Schema(_)),
                "{case}: expected DataError::Schema, got {err:?}"
            );
            assert!(
                err.to_string().contains("seat_tube_length_mm"),
                "{case}: unexpected error {err}"
            );
        }
    }
}
