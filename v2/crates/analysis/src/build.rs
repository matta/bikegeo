use bike::{
    BikeError, BikeLoad, BikeParts, Configuration, Deg, FeatureKind, FeatureName, GroundPlacement,
    HandlingMetrics, Heading, JointRole, JointValue, Mm, PlacedPoint, RearFramesetParts, SagPct,
    Tree, Vector, World, assemble_bike, assemble_rear_frameset, fit_frame, handling_metrics,
    neutral_configuration, place_on_ground,
};
use data::{BuildPartIds, Catalog};
use serde::{Deserialize, Serialize};

use crate::error::{AnalysisError, from_bike_error, from_data_lookup};

/// Static workshop adjustment settings on level ground for constructing a [`Build`].
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct BuildSettings {
    /// Seatpost insertion depth into the seat tube in millimeters.
    pub seatpost_insertion_mm: f64,
    /// Saddle rail clamp offset along `+X` (forward positive) in millimeters.
    pub saddle_rail_offset_mm: f64,
    /// Static rail pitch relative to level ground in degrees (positive nose-up).
    pub saddle_rail_pitch_deg: f64,
    /// Spacer stack beneath the stem in millimeters (must be non-negative).
    pub stem_spacers_mm: f64,
    /// Static handlebar grip heading relative to level ground in degrees.
    pub handlebar_heading_deg: f64,
    /// Suspension fork sag percentage in `[0.0, 100.0]`, or `None` for rigid forks.
    pub fork_sag_pct: Option<f64>,
    /// Eccentric bottom bracket rotation angle in degrees, or `None` for concentric BBs.
    pub bb_rotation_deg: Option<f64>,
}

/// Complete self-contained 11-part bicycle build and static workshop settings on level ground.
///
/// Passing any solver row's [`Build`] to [`evaluate_build`] reproduces its
/// static and dynamic handling and contact coordinates to `< 1e-9 mm`.
#[derive(Clone, Debug, PartialEq, Serialize, Deserialize)]
#[serde(deny_unknown_fields)]
pub struct Build {
    /// Catalog frame identifier.
    pub frame_id: String,
    /// Frame size label.
    pub size: String,
    /// Catalog bottom bracket identifier.
    pub bottom_bracket_id: String,
    /// Catalog lower headset cup identifier.
    pub lower_headset_cup_id: String,
    /// Catalog upper headset identifier.
    pub upper_headset_id: String,
    /// Catalog fork identifier.
    pub fork_id: String,
    /// Catalog rear wheel identifier.
    pub rear_wheel_id: String,
    /// Catalog front wheel identifier.
    pub front_wheel_id: String,
    /// Catalog seatpost identifier.
    pub seatpost_id: String,
    /// Catalog saddle identifier.
    pub saddle_id: String,
    /// Catalog stem identifier.
    pub stem_id: String,
    /// Catalog handlebar identifier.
    pub handlebar_id: String,
    /// Seatpost insertion depth into the seat tube in millimeters.
    pub seatpost_insertion_mm: f64,
    /// Saddle rail clamp offset along `+X` (forward positive) in millimeters.
    pub saddle_rail_offset_mm: f64,
    /// Static rail pitch relative to level ground in degrees (positive nose-up).
    pub saddle_rail_pitch_deg: f64,
    /// Spacer stack beneath the stem in millimeters (must be non-negative).
    pub stem_spacers_mm: f64,
    /// Static handlebar grip heading relative to level ground in degrees.
    pub handlebar_heading_deg: f64,
    /// Suspension fork sag percentage in `[0.0, 100.0]`, or `None` for rigid forks.
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub fork_sag_pct: Option<f64>,
    /// Eccentric bottom bracket rotation angle in degrees, or `None` for concentric BBs.
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub bb_rotation_deg: Option<f64>,
    /// Deterministic URL-safe identifier derived from all parts and settings.
    pub build_key: String,
}

impl Build {
    /// Constructs a [`Build`] from `parts` and `settings`, populating [`Self::build_key`].
    #[must_use]
    pub fn new(parts: BuildPartIds<'_>, settings: BuildSettings) -> Self {
        let mut build = Self {
            frame_id: parts.frame_id.to_owned(),
            size: parts.size.to_owned(),
            bottom_bracket_id: parts.bottom_bracket_id.to_owned(),
            lower_headset_cup_id: parts.lower_headset_cup_id.to_owned(),
            upper_headset_id: parts.upper_headset_id.to_owned(),
            fork_id: parts.fork_id.to_owned(),
            rear_wheel_id: parts.rear_wheel_id.to_owned(),
            front_wheel_id: parts.front_wheel_id.to_owned(),
            seatpost_id: parts.seatpost_id.to_owned(),
            saddle_id: parts.saddle_id.to_owned(),
            stem_id: parts.stem_id.to_owned(),
            handlebar_id: parts.handlebar_id.to_owned(),
            seatpost_insertion_mm: settings.seatpost_insertion_mm,
            saddle_rail_offset_mm: settings.saddle_rail_offset_mm,
            saddle_rail_pitch_deg: settings.saddle_rail_pitch_deg,
            stem_spacers_mm: settings.stem_spacers_mm,
            handlebar_heading_deg: settings.handlebar_heading_deg,
            fork_sag_pct: settings.fork_sag_pct,
            bb_rotation_deg: settings.bb_rotation_deg,
            build_key: String::new(),
        };
        build.build_key = build.compute_key();
        build
    }

    /// Computes the deterministic URL-safe key identifying all parts and settings of `self`.
    #[must_use]
    pub fn compute_key(&self) -> String {
        let mut hasher = Fnv1a128::new(b"build");
        for field in [
            &self.frame_id,
            &self.size,
            &self.bottom_bracket_id,
            &self.lower_headset_cup_id,
            &self.upper_headset_id,
            &self.fork_id,
            &self.rear_wheel_id,
            &self.front_wheel_id,
            &self.seatpost_id,
            &self.saddle_id,
            &self.stem_id,
            &self.handlebar_id,
        ] {
            hasher.write_str(field);
        }
        hasher.write_f64(self.seatpost_insertion_mm);
        hasher.write_f64(self.saddle_rail_offset_mm);
        hasher.write_f64(self.saddle_rail_pitch_deg);
        hasher.write_f64(self.stem_spacers_mm);
        hasher.write_f64(self.handlebar_heading_deg);
        hasher.write_opt_f64(self.fork_sag_pct);
        hasher.write_opt_f64(self.bb_rotation_deg);
        let digest = hasher.finish_hex_64();

        join_slug_segments([
            &self.frame_id,
            &self.size,
            &self.fork_id,
            &self.stem_id,
            &digest,
        ])
    }

    /// Recomputes and updates [`Self::build_key`], returning `self`.
    #[must_use]
    pub fn with_computed_key(mut self) -> Self {
        self.build_key = self.compute_key();
        self
    }

    /// Borrows the 11 catalog part IDs and frame size for provenance queries.
    #[must_use]
    pub fn part_ids(&self) -> BuildPartIds<'_> {
        BuildPartIds {
            frame_id: &self.frame_id,
            size: &self.size,
            bottom_bracket_id: &self.bottom_bracket_id,
            lower_headset_cup_id: &self.lower_headset_cup_id,
            upper_headset_id: &self.upper_headset_id,
            fork_id: &self.fork_id,
            rear_wheel_id: &self.rear_wheel_id,
            front_wheel_id: &self.front_wheel_id,
            seatpost_id: &self.seatpost_id,
            saddle_id: &self.saddle_id,
            stem_id: &self.stem_id,
            handlebar_id: &self.handlebar_id,
        }
    }
}

/// Catalog identifiers for the 8 rear frameset parts entering a [`FramesetBuild`].
#[derive(Copy, Clone, Debug, PartialEq, Eq)]
pub struct FramesetPartIds<'a> {
    /// Catalog frame identifier.
    pub frame_id: &'a str,
    /// Frame size label.
    pub size: &'a str,
    /// Catalog bottom bracket identifier.
    pub bottom_bracket_id: &'a str,
    /// Catalog lower headset cup identifier.
    pub lower_headset_cup_id: &'a str,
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
}

/// Eight-part rear frameset build without cockpit parts, used for `HeightOutOfRange` rows.
///
/// Omits cockpit parts and clamped saddle settings rather than fabricating
/// values for a frameset that cannot reach the target BRP height.
#[derive(Clone, Debug, PartialEq, Serialize, Deserialize)]
#[serde(deny_unknown_fields)]
pub struct FramesetBuild {
    /// Catalog frame identifier.
    pub frame_id: String,
    /// Frame size label.
    pub size: String,
    /// Catalog bottom bracket identifier.
    pub bottom_bracket_id: String,
    /// Catalog lower headset cup identifier.
    pub lower_headset_cup_id: String,
    /// Catalog fork identifier.
    pub fork_id: String,
    /// Catalog rear wheel identifier.
    pub rear_wheel_id: String,
    /// Catalog front wheel identifier.
    pub front_wheel_id: String,
    /// Catalog seatpost identifier.
    pub seatpost_id: String,
    /// Catalog saddle identifier.
    pub saddle_id: String,
    /// Suspension fork sag percentage in `[0.0, 100.0]`, or `None` for rigid forks.
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub fork_sag_pct: Option<f64>,
    /// Eccentric bottom bracket rotation angle minimizing height miss, or `None` when concentric.
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub bb_rotation_deg: Option<f64>,
    /// Deterministic URL-safe identifier derived from all frameset parts and settings.
    pub frameset_key: String,
}

impl FramesetBuild {
    /// Constructs a [`FramesetBuild`] and populates [`Self::frameset_key`].
    #[must_use]
    pub fn new(
        parts: FramesetPartIds<'_>,
        fork_sag_pct: Option<f64>,
        bb_rotation_deg: Option<f64>,
    ) -> Self {
        let mut frameset = Self {
            frame_id: parts.frame_id.to_owned(),
            size: parts.size.to_owned(),
            bottom_bracket_id: parts.bottom_bracket_id.to_owned(),
            lower_headset_cup_id: parts.lower_headset_cup_id.to_owned(),
            fork_id: parts.fork_id.to_owned(),
            rear_wheel_id: parts.rear_wheel_id.to_owned(),
            front_wheel_id: parts.front_wheel_id.to_owned(),
            seatpost_id: parts.seatpost_id.to_owned(),
            saddle_id: parts.saddle_id.to_owned(),
            fork_sag_pct,
            bb_rotation_deg,
            frameset_key: String::new(),
        };
        frameset.frameset_key = frameset.compute_key();
        frameset
    }

    /// Computes the deterministic URL-safe key identifying all frameset parts and settings.
    #[must_use]
    pub fn compute_key(&self) -> String {
        let mut hasher = Fnv1a128::new(b"frameset");
        for field in [
            &self.frame_id,
            &self.size,
            &self.bottom_bracket_id,
            &self.lower_headset_cup_id,
            &self.fork_id,
            &self.rear_wheel_id,
            &self.front_wheel_id,
            &self.seatpost_id,
            &self.saddle_id,
        ] {
            hasher.write_str(field);
        }
        hasher.write_opt_f64(self.fork_sag_pct);
        hasher.write_opt_f64(self.bb_rotation_deg);
        let digest = hasher.finish_hex_64();

        join_slug_segments([&self.frame_id, &self.size, &self.fork_id, &digest])
    }

    /// Recomputes and updates [`Self::frameset_key`], returning `self`.
    #[must_use]
    pub fn with_computed_key(mut self) -> Self {
        self.frameset_key = self.compute_key();
        self
    }

    /// Borrows the 8 catalog part IDs and frame size for provenance or lookup queries.
    #[must_use]
    pub fn part_ids(&self) -> FramesetPartIds<'_> {
        FramesetPartIds {
            frame_id: &self.frame_id,
            size: &self.size,
            bottom_bracket_id: &self.bottom_bracket_id,
            lower_headset_cup_id: &self.lower_headset_cup_id,
            fork_id: &self.fork_id,
            rear_wheel_id: &self.rear_wheel_id,
            front_wheel_id: &self.front_wheel_id,
            seatpost_id: &self.seatpost_id,
            saddle_id: &self.saddle_id,
        }
    }
}

/// Complete static and dynamic evaluation of a [`Build`].
#[derive(Clone, Debug)]
pub struct EvaluatedBuild {
    /// Leveled static placement on level ground with solved clamp angles.
    pub static_placement: GroundPlacement,
    /// Leveled dynamic placement with seated suspension/seatpost loads.
    pub dynamic_placement: GroundPlacement,
    /// Static chart-equivalent and handling geometry.
    pub static_handling: HandlingMetrics,
    /// Dynamic chart-equivalent and handling geometry.
    pub dynamic_handling: HandlingMetrics,
    /// Static crank spindle height above ground.
    pub static_bb_spindle_height: Mm,
    /// Dynamic crank spindle height above ground.
    pub dynamic_bb_spindle_height: Mm,
    /// Static BRP position in world coordinates.
    pub static_brp: PlacedPoint,
    /// Static hand-grip position in world coordinates.
    pub static_grip: PlacedPoint,
    /// Dynamic BRP position in world coordinates.
    pub dynamic_brp: PlacedPoint,
    /// Dynamic hand-grip position in world coordinates.
    pub dynamic_grip: PlacedPoint,
    /// Dynamic displacement from the crank spindle to BRP.
    pub brp_offset: Vector<World>,
    /// Dynamic displacement from the crank spindle to HandGrip.
    pub grip_offset: Vector<World>,
    /// Dynamic saddle rail pitch on level ground.
    pub dynamic_rail_pitch: Deg,
    /// Dynamic handlebar grip heading on level ground.
    pub dynamic_bar_heading: Heading<World>,
    /// Resolved active joint configuration shared by static and dynamic placements.
    pub configuration: Configuration,
    /// Dynamic passive-joint load applied for `dynamic_placement`.
    pub dynamic_load: BikeLoad,
}

/// Static and dynamic evaluation of an 8-part [`FramesetBuild`] at neutral configuration.
#[derive(Clone, Debug)]
pub struct EvaluatedFrameset {
    /// Leveled static frameset placement at neutral rear joints.
    pub static_placement: GroundPlacement,
    /// Leveled dynamic frameset placement with seated suspension/seatpost loads.
    pub dynamic_placement: GroundPlacement,
    /// Static frameset handling metrics.
    pub static_handling: HandlingMetrics,
    /// Dynamic frameset handling metrics.
    pub dynamic_handling: HandlingMetrics,
    /// Static crank spindle height above ground.
    pub static_bb_spindle_height: Mm,
    /// Dynamic crank spindle height above ground.
    pub dynamic_bb_spindle_height: Mm,
    /// Active joint configuration applied (neutral rear joints plus optional BB rotation).
    pub configuration: Configuration,
    /// Dynamic passive-joint load applied for `dynamic_placement`.
    pub dynamic_load: BikeLoad,
}

/// Evaluates a concrete 11-part [`Build`] in both static and dynamic ground placements.
///
/// Solves `saddle_tilt` and `bar_clamp` on the static placement so `SaddleRails` sits at
/// `build.saddle_rail_pitch_deg` and `HandGrip` sits at `build.handlebar_heading_deg` on
/// level ground, then places both `Static` and `Dynamic` with that fixed configuration.
///
/// # Errors
///
/// Returns [`AnalysisError::Validation`] if any part ID or frame size is missing from
/// `catalog`, `build_key` mismatches, `fork_sag_pct` mismatches fork kind or lies outside
/// `[0.0, 100.0]`, `bb_rotation_deg` mismatches bottom bracket kind, `stem_spacers_mm` is
/// negative, or any numeric field is non-finite. Returns [`AnalysisError::IncompatibleBuild`]
/// if parts fail physical mating checks, or [`AnalysisError::Bike`] if joint values exceed
/// mechanical limits.
pub fn evaluate_build(catalog: &Catalog, build: &Build) -> Result<EvaluatedBuild, AnalysisError> {
    let seat_insertion = finite_mm("seatpost_insertion_mm", build.seatpost_insertion_mm)?;
    let rail_offset = finite_mm("saddle_rail_offset_mm", build.saddle_rail_offset_mm)?;
    let static_rail_pitch = finite_deg("saddle_rail_pitch_deg", build.saddle_rail_pitch_deg)?;
    if !build.stem_spacers_mm.is_finite() || build.stem_spacers_mm < 0.0 {
        return Err(AnalysisError::Validation(format!(
            "stem_spacers_mm must be finite and non-negative, got {}",
            build.stem_spacers_mm
        )));
    }
    let stem_spacers = Mm::try_new(build.stem_spacers_mm).map_err(BikeError::from)?;
    let static_bar_heading = Heading::new(finite_deg(
        "handlebar_heading_deg",
        build.handlebar_heading_deg,
    )?);
    if let Some(sag) = build.fork_sag_pct
        && !sag.is_finite()
    {
        return Err(AnalysisError::Validation(format!(
            "fork_sag_pct must be finite, got {sag}"
        )));
    }
    if let Some(rot) = build.bb_rotation_deg
        && !rot.is_finite()
    {
        return Err(AnalysisError::Validation(format!(
            "bb_rotation_deg must be finite, got {rot}"
        )));
    }

    let expected_key = build.compute_key();
    if build.build_key != expected_key {
        return Err(AnalysisError::Validation(format!(
            "build_key {:?} does not match build contents (expected {expected_key:?})",
            build.build_key
        )));
    }

    let (parts, fork_sag, bb_rotation) = resolve_build_parts(catalog, build)?;
    let assembled = assemble_bike(&parts, fork_sag, stem_spacers).map_err(from_bike_error)?;

    let probe_cfg = build_configuration(
        seat_insertion,
        Deg::ZERO,
        rail_offset,
        stem_spacers,
        Deg::ZERO,
        bb_rotation,
    )?;
    let probe_static =
        place_on_ground(&assembled.tree, &probe_cfg, &BikeLoad::Static).map_err(from_bike_error)?;
    let probe_rails = probe_static
        .feature_pose("saddle", FeatureName::SaddleRails)
        .map_err(from_bike_error)?;
    let probe_grip = probe_static
        .feature_pose("handlebar", FeatureName::HandGrip)
        .map_err(from_bike_error)?;

    let saddle_tilt = (Heading::new(static_rail_pitch) - probe_rails.heading()).wrapped();
    let bar_clamp = (static_bar_heading - probe_grip.heading()).wrapped();

    let configuration = build_configuration(
        seat_insertion,
        saddle_tilt,
        rail_offset,
        stem_spacers,
        bar_clamp,
        bb_rotation,
    )?;
    let static_placement = place_on_ground(&assembled.tree, &configuration, &BikeLoad::Static)
        .map_err(from_bike_error)?;
    let dynamic_placement =
        place_on_ground(&assembled.tree, &configuration, &assembled.dynamic_load)
            .map_err(from_bike_error)?;

    let static_handling = handling_metrics(&static_placement).map_err(from_bike_error)?;
    let dynamic_handling = handling_metrics(&dynamic_placement).map_err(from_bike_error)?;
    let static_bb_spindle_height = bb_spindle_height(&static_placement)?;
    let dynamic_bb_spindle_height = bb_spindle_height(&dynamic_placement)?;

    let static_brp = static_placement
        .feature_point("saddle", FeatureName::Brp)
        .map_err(from_bike_error)?;
    let static_grip = static_placement
        .feature_point("handlebar", FeatureName::HandGrip)
        .map_err(from_bike_error)?;
    let dynamic_brp = dynamic_placement
        .feature_point("saddle", FeatureName::Brp)
        .map_err(from_bike_error)?;
    let dynamic_grip = dynamic_placement
        .feature_point("handlebar", FeatureName::HandGrip)
        .map_err(from_bike_error)?;

    let dyn_fit_frame = fit_frame(&dynamic_placement).map_err(from_bike_error)?;
    let brp_offset = dyn_fit_frame
        .offset_to(dynamic_brp)
        .map_err(from_bike_error)?
        .vector();
    let grip_offset = dyn_fit_frame
        .offset_to(dynamic_grip)
        .map_err(from_bike_error)?
        .vector();

    let dynamic_rail_pitch = dynamic_placement
        .feature_pose("saddle", FeatureName::SaddleRails)
        .map_err(from_bike_error)?
        .heading()
        .deg()
        .wrapped();
    let dynamic_bar_heading = dynamic_placement
        .feature_pose("handlebar", FeatureName::HandGrip)
        .map_err(from_bike_error)?
        .heading();

    Ok(EvaluatedBuild {
        static_placement,
        dynamic_placement,
        static_handling,
        dynamic_handling,
        static_bb_spindle_height,
        dynamic_bb_spindle_height,
        static_brp,
        static_grip,
        dynamic_brp,
        dynamic_grip,
        brp_offset,
        grip_offset,
        dynamic_rail_pitch,
        dynamic_bar_heading,
        configuration,
        dynamic_load: assembled.dynamic_load,
    })
}

/// Evaluates an 8-part [`FramesetBuild`] at neutral rear joint settings (plus `bb_rotation_deg`
/// when eccentric) in both static and dynamic ground placements.
///
/// # Errors
///
/// Returns [`AnalysisError::Validation`] if any part ID or frame size is missing from
/// `catalog`, `frameset_key` mismatches, `fork_sag_pct` mismatches fork kind or lies outside
/// `[0.0, 100.0]`, `bb_rotation_deg` mismatches bottom bracket kind, or any numeric field is
/// non-finite. Returns [`AnalysisError::IncompatibleBuild`] if parts fail mating checks, or
/// [`AnalysisError::Bike`] if `bb_rotation_deg` lies outside the eccentric BB's limits.
pub fn evaluate_frameset(
    catalog: &Catalog,
    frameset: &FramesetBuild,
) -> Result<EvaluatedFrameset, AnalysisError> {
    if let Some(sag) = frameset.fork_sag_pct
        && !sag.is_finite()
    {
        return Err(AnalysisError::Validation(format!(
            "fork_sag_pct must be finite, got {sag}"
        )));
    }
    if let Some(rot) = frameset.bb_rotation_deg
        && !rot.is_finite()
    {
        return Err(AnalysisError::Validation(format!(
            "bb_rotation_deg must be finite, got {rot}"
        )));
    }

    let expected_key = frameset.compute_key();
    if frameset.frameset_key != expected_key {
        return Err(AnalysisError::Validation(format!(
            "frameset_key {:?} does not match frameset contents (expected {expected_key:?})",
            frameset.frameset_key
        )));
    }

    let (parts, fork_sag, bb_rotation) = resolve_frameset_parts(catalog, frameset)?;
    let assembled = assemble_rear_frameset(&parts, fork_sag).map_err(from_bike_error)?;
    let configuration = frameset_configuration(&assembled.tree, bb_rotation)?;

    let static_placement = place_on_ground(&assembled.tree, &configuration, &BikeLoad::Static)
        .map_err(from_bike_error)?;
    let dynamic_placement =
        place_on_ground(&assembled.tree, &configuration, &assembled.dynamic_load)
            .map_err(from_bike_error)?;
    let static_handling = handling_metrics(&static_placement).map_err(from_bike_error)?;
    let dynamic_handling = handling_metrics(&dynamic_placement).map_err(from_bike_error)?;
    let static_bb_spindle_height = bb_spindle_height(&static_placement)?;
    let dynamic_bb_spindle_height = bb_spindle_height(&dynamic_placement)?;

    Ok(EvaluatedFrameset {
        static_placement,
        dynamic_placement,
        static_handling,
        dynamic_handling,
        static_bb_spindle_height,
        dynamic_bb_spindle_height,
        configuration,
        dynamic_load: assembled.dynamic_load,
    })
}

fn finite_mm(field: &str, value: f64) -> Result<Mm, AnalysisError> {
    if !value.is_finite() {
        return Err(AnalysisError::Validation(format!(
            "{field} must be finite, got {value}"
        )));
    }
    Ok(Mm::try_new(value).map_err(BikeError::from)?)
}

fn finite_deg(field: &str, value: f64) -> Result<Deg, AnalysisError> {
    if !value.is_finite() {
        return Err(AnalysisError::Validation(format!(
            "{field} must be finite, got {value}"
        )));
    }
    Ok(Deg::try_new(value).map_err(BikeError::from)?)
}

fn resolve_fork_sag(
    fork: &data::CatalogFork,
    fork_sag_pct: Option<f64>,
) -> Result<Option<SagPct>, AnalysisError> {
    match (fork.spec().travel(), fork_sag_pct) {
        (None, None) => Ok(None),
        (None, Some(pct)) => Err(AnalysisError::Validation(format!(
            "rigid fork {:?} does not accept fork_sag_pct ({pct})",
            fork.id
        ))),
        (Some(_), None) => Err(AnalysisError::Validation(format!(
            "suspension fork {:?} requires fork_sag_pct",
            fork.id
        ))),
        (Some(_), Some(pct)) => {
            if !pct.is_finite() || !(0.0..=100.0).contains(&pct) {
                return Err(AnalysisError::Validation(format!(
                    "fork_sag_pct must be in [0.0, 100.0], got {pct}"
                )));
            }
            Ok(Some(SagPct::new(pct)?))
        }
    }
}

fn resolve_bb_rotation(
    bb: &data::CatalogBottomBracket,
    bb_rotation_deg: Option<f64>,
) -> Result<Option<Deg>, AnalysisError> {
    match (bb.spec().is_eccentric(), bb_rotation_deg) {
        (false, None) => Ok(None),
        (false, Some(deg)) => Err(AnalysisError::Validation(format!(
            "concentric bottom bracket {:?} does not accept bb_rotation_deg ({deg})",
            bb.id
        ))),
        (true, None) => Err(AnalysisError::Validation(format!(
            "eccentric bottom bracket {:?} requires bb_rotation_deg",
            bb.id
        ))),
        (true, Some(deg)) => Ok(Some(finite_deg("bb_rotation_deg", deg)?)),
    }
}

fn build_configuration(
    seat_insertion: Mm,
    saddle_tilt: Deg,
    rail_offset: Mm,
    stem_spacers: Mm,
    bar_clamp: Deg,
    bb_rotation: Option<Deg>,
) -> Result<Configuration, AnalysisError> {
    let mut entries = vec![
        (
            "seat_insertion".to_owned(),
            JointValue::Distance(seat_insertion),
        ),
        ("saddle_tilt".to_owned(), JointValue::Angle(saddle_tilt)),
        ("rail_offset".to_owned(), JointValue::Distance(rail_offset)),
        (
            "stem_spacers".to_owned(),
            JointValue::Distance(stem_spacers),
        ),
        ("bar_clamp".to_owned(), JointValue::Angle(bar_clamp)),
    ];
    if let Some(bb_deg) = bb_rotation {
        entries.push(("bottom_bracket".to_owned(), JointValue::Angle(bb_deg)));
    }
    Ok(Configuration::new(entries).map_err(BikeError::from)?)
}

pub(crate) fn resolve_build_parts(
    catalog: &Catalog,
    build: &Build,
) -> Result<(BikeParts, Option<SagPct>, Option<Deg>), AnalysisError> {
    let (_, frame_size) = catalog
        .frame_size(&build.frame_id, &build.size)
        .map_err(from_data_lookup)?;
    let bottom_bracket = catalog
        .bottom_bracket(&build.bottom_bracket_id)
        .map_err(from_data_lookup)?;
    let lower_cup = catalog
        .lower_cup(&build.lower_headset_cup_id)
        .map_err(from_data_lookup)?;
    let upper_headset = catalog
        .upper_headset(&build.upper_headset_id)
        .map_err(from_data_lookup)?;
    let fork = catalog.fork(&build.fork_id).map_err(from_data_lookup)?;
    let rear_wheel = catalog
        .wheel(&build.rear_wheel_id)
        .map_err(from_data_lookup)?;
    let front_wheel = catalog
        .wheel(&build.front_wheel_id)
        .map_err(from_data_lookup)?;
    let seatpost = catalog
        .seatpost(&build.seatpost_id)
        .map_err(from_data_lookup)?;
    let saddle = catalog.saddle(&build.saddle_id).map_err(from_data_lookup)?;
    let stem = catalog.stem(&build.stem_id).map_err(from_data_lookup)?;
    let handlebar = catalog
        .handlebar(&build.handlebar_id)
        .map_err(from_data_lookup)?;

    let fork_sag = resolve_fork_sag(fork, build.fork_sag_pct)?;
    let bb_rotation = resolve_bb_rotation(bottom_bracket, build.bb_rotation_deg)?;

    let parts = BikeParts {
        frame: frame_size.spec(),
        bottom_bracket: bottom_bracket.spec(),
        lower_cup: lower_cup.spec(),
        upper_headset: upper_headset.spec(),
        fork: fork.spec(),
        rear_wheel: rear_wheel.spec(),
        front_wheel: front_wheel.spec(),
        seatpost: seatpost.spec(),
        saddle: saddle.spec(),
        stem: stem.spec(),
        handlebar: handlebar.spec(),
    };
    Ok((parts, fork_sag, bb_rotation))
}

pub(crate) fn resolve_frameset_parts(
    catalog: &Catalog,
    frameset: &FramesetBuild,
) -> Result<(RearFramesetParts, Option<SagPct>, Option<Deg>), AnalysisError> {
    let (_, frame_size) = catalog
        .frame_size(&frameset.frame_id, &frameset.size)
        .map_err(from_data_lookup)?;
    let bottom_bracket = catalog
        .bottom_bracket(&frameset.bottom_bracket_id)
        .map_err(from_data_lookup)?;
    let lower_cup = catalog
        .lower_cup(&frameset.lower_headset_cup_id)
        .map_err(from_data_lookup)?;
    let fork = catalog.fork(&frameset.fork_id).map_err(from_data_lookup)?;
    let rear_wheel = catalog
        .wheel(&frameset.rear_wheel_id)
        .map_err(from_data_lookup)?;
    let front_wheel = catalog
        .wheel(&frameset.front_wheel_id)
        .map_err(from_data_lookup)?;
    let seatpost = catalog
        .seatpost(&frameset.seatpost_id)
        .map_err(from_data_lookup)?;
    let saddle = catalog
        .saddle(&frameset.saddle_id)
        .map_err(from_data_lookup)?;

    let fork_sag = resolve_fork_sag(fork, frameset.fork_sag_pct)?;
    let bb_rotation = resolve_bb_rotation(bottom_bracket, frameset.bb_rotation_deg)?;

    let parts = RearFramesetParts {
        frame: frame_size.spec(),
        bottom_bracket: bottom_bracket.spec(),
        lower_cup: lower_cup.spec(),
        fork: fork.spec(),
        rear_wheel: rear_wheel.spec(),
        front_wheel: front_wheel.spec(),
        seatpost: seatpost.spec(),
        saddle: saddle.spec(),
    };
    Ok((parts, fork_sag, bb_rotation))
}

pub(crate) fn frameset_configuration(
    tree: &Tree<FeatureKind>,
    bb_rotation: Option<Deg>,
) -> Result<Configuration, AnalysisError> {
    let neutral = neutral_configuration(tree).map_err(from_bike_error)?;
    if let Some(bb_deg) = bb_rotation {
        let mut entries = Vec::new();
        for joint in tree.joints() {
            if joint.role() != Some(JointRole::Active) {
                continue;
            }
            let value = if joint.name() == "bottom_bracket" {
                JointValue::Angle(bb_deg)
            } else {
                neutral.get(joint.name()).ok_or_else(|| {
                    BikeError::InvalidInput(format!(
                        "neutral configuration missing joint {}",
                        joint.name()
                    ))
                })?
            };
            entries.push((joint.name().to_owned(), value));
        }
        Ok(Configuration::new(entries).map_err(BikeError::from)?)
    } else {
        Ok(neutral)
    }
}

pub(crate) fn bb_spindle_height(placement: &GroundPlacement) -> Result<Mm, AnalysisError> {
    let spindle = placement
        .feature_point("bottom_bracket", FeatureName::BbSpindle)
        .map_err(from_bike_error)?;
    let ground_y = placement.rear_tire_contact().point().y();
    Ok(spindle
        .point()
        .y()
        .checked_sub(ground_y)
        .map_err(BikeError::from)?)
}

fn join_slug_segments<const N: usize>(parts: [&str; N]) -> String {
    let mut out = String::new();
    for part in parts {
        let mut prev_dash = true;
        let mut segment = String::new();
        for ch in part.chars() {
            if ch.is_ascii_alphanumeric() {
                segment.push(ch.to_ascii_lowercase());
                prev_dash = false;
            } else if !prev_dash {
                segment.push('-');
                prev_dash = true;
            }
        }
        let trimmed = segment.trim_end_matches('-');
        if trimmed.is_empty() {
            continue;
        }
        if !out.is_empty() {
            out.push('-');
        }
        out.push_str(trimmed);
    }
    out
}

struct Fnv1a128 {
    state: u128,
}

impl Fnv1a128 {
    const OFFSET_BASIS: u128 = 0x6c62_272e_07bb_0142_62b8_2175_6295_c58d;
    const PRIME: u128 = 0x0000_0000_0100_0000_0000_0000_0000_013b;

    fn new(domain: &[u8]) -> Self {
        let mut h = Self {
            state: Self::OFFSET_BASIS,
        };
        h.write_bytes(domain);
        h
    }

    fn write_bytes(&mut self, bytes: &[u8]) {
        for &b in bytes {
            self.state ^= u128::from(b);
            self.state = self.state.wrapping_mul(Self::PRIME);
        }
    }

    fn write_str(&mut self, s: &str) {
        self.write_bytes(&(s.len() as u64).to_le_bytes());
        self.write_bytes(s.as_bytes());
    }

    fn write_f64(&mut self, value: f64) {
        let canonical = if value == 0.0 { 0.0 } else { value };
        if canonical.is_finite() && canonical.abs() < 1e6 {
            // Quantize to 1e-9 so decimal TOML/JSON round-trips do not shift keys on 1-ULP noise.
            let rounded = (canonical * 1e9).round() / 1e9;
            let clean = if rounded == 0.0 { 0.0 } else { rounded };
            let text = format!("{clean:.9}");
            self.write_bytes(&[0]);
            self.write_str(&text);
        } else {
            self.write_bytes(&[1]);
            self.write_bytes(&canonical.to_bits().to_le_bytes());
        }
    }

    fn write_opt_f64(&mut self, value: Option<f64>) {
        match value {
            None => self.write_bytes(&[0]),
            Some(v) => {
                self.write_bytes(&[1]);
                self.write_f64(v);
            }
        }
    }

    fn finish_hex_64(self) -> String {
        let folded = (self.state as u64) ^ ((self.state >> 64) as u64);
        format!("{folded:016x}")
    }
}

#[cfg(test)]
mod tests {
    use std::path::{Path, PathBuf};
    use std::sync::atomic::{AtomicU64, Ordering};

    use super::*;
    use bike::{
        BrpParallelogram, BrpPosture, FitGoals, FitOutcome, FitTarget, HandRelation,
        IncompatibleParts, KinematicsError, LoadState, LowerBore, LowerCupStandard, Steerer,
    };
    use data::load_data_dir;

    static NEXT_TEMP_ID: AtomicU64 = AtomicU64::new(0);

    struct TempDataDir {
        path: PathBuf,
    }

    impl TempDataDir {
        fn copy_from_workspace() -> Self {
            let src = Path::new(env!("CARGO_MANIFEST_DIR")).join("../../data");
            let id = NEXT_TEMP_ID.fetch_add(1, Ordering::Relaxed);
            let path = std::env::temp_dir()
                .join(format!("bikegeo-build-test-{}-{id}", std::process::id()));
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

        fn append_components(&self, extra: &str) {
            self.append_file("components.toml", extra);
        }

        fn append_file(&self, file: &str, extra: &str) {
            let path = self.path.join(file);
            let mut content = std::fs::read_to_string(&path).expect("read fixture TOML");
            content.push('\n');
            content.push_str(extra);
            std::fs::write(path, content).expect("write fixture TOML");
        }
    }

    impl Drop for TempDataDir {
        fn drop(&mut self) {
            let _ = std::fs::remove_dir_all(&self.path);
        }
    }

    fn validation_test_catalog() -> (TempDataDir, Catalog) {
        let temp = TempDataDir::copy_from_workspace();
        temp.append_components(
            r#"
[[bottom_brackets]]
id = "test-eccentric-bb"
maker = { kind = "generic" }
kind = "eccentric"
spindle_offset_mm = { value = 8.5, assumed = true, note = "test eccentric BB" }
min_rotation_deg = { value = -180.0, assumed = true, note = "test eccentric BB" }
max_rotation_deg = { value = 180.0, assumed = true, note = "test eccentric BB" }

[[lower_headset_cups]]
id = "test-zs44-cup"
maker = { kind = "generic" }
standard = "zs44"
stack_mm = { value = 4.0, assumed = true, note = "test cup" }

[[lower_headset_cups]]
id = "test-zs56-cup"
maker = { kind = "generic" }
standard = "zs56"
stack_mm = { value = 4.0, assumed = true, note = "test cup" }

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
        let (catalog, _) = load_data_dir(&temp.path).unwrap();
        (temp, catalog)
    }

    fn assert_close(label: &str, got: f64, want: f64) {
        let diff = (got - want).abs();
        assert!(diff < 1e-9, "{label}: got {got}, want {want} (diff {diff})");
    }

    fn assert_point_close(label: &str, got: bike::Point<World>, want: bike::Point<World>) {
        let dist = got.distance_to(want).value();
        assert!(
            dist < 1e-9,
            "{label}: got ({}, {}), want ({}, {}), dist {dist} mm",
            got.x().value(),
            got.y().value(),
            want.x().value(),
            want.y().value()
        );
    }

    fn assert_handling_close(label: &str, got: &HandlingMetrics, want: &HandlingMetrics) {
        assert_eq!(got.load_state, want.load_state, "{label}.load_state");
        assert_close(
            &format!("{label}.pitch"),
            got.pitch.value(),
            want.pitch.value(),
        );
        assert_close(
            &format!("{label}.leveled_hta"),
            got.leveled_hta.value(),
            want.leveled_hta.value(),
        );
        assert_close(
            &format!("{label}.leveled_sta"),
            got.leveled_sta.value(),
            want.leveled_sta.value(),
        );
        assert_close(
            &format!("{label}.wheelbase"),
            got.wheelbase.value(),
            want.wheelbase.value(),
        );
        assert_close(
            &format!("{label}.rear_center"),
            got.rear_center.value(),
            want.rear_center.value(),
        );
        assert_close(
            &format!("{label}.leveled_bb_drop"),
            got.leveled_bb_drop.value(),
            want.leveled_bb_drop.value(),
        );
        assert_close(
            &format!("{label}.leveled_reach"),
            got.leveled_reach.value(),
            want.leveled_reach.value(),
        );
        assert_close(
            &format!("{label}.leveled_stack"),
            got.leveled_stack.value(),
            want.leveled_stack.value(),
        );
        assert_close(
            &format!("{label}.trail"),
            got.trail.value(),
            want.trail.value(),
        );
        assert_close(&format!("{label}.ett"), got.ett.value(), want.ett.value());
    }

    fn verify_build_round_trip(
        catalog: &Catalog,
        parts: BuildPartIds<'_>,
        fork_sag_pct: Option<f64>,
        bb_rotation_deg: Option<f64>,
    ) {
        let (_, frame_size) = catalog.frame_size(parts.frame_id, parts.size).unwrap();
        let bottom_bracket = catalog.bottom_bracket(parts.bottom_bracket_id).unwrap();
        let lower_cup = catalog.lower_cup(parts.lower_headset_cup_id).unwrap();
        let upper_headset = catalog.upper_headset(parts.upper_headset_id).unwrap();
        let fork = catalog.fork(parts.fork_id).unwrap();
        let rear_wheel = catalog.wheel(parts.rear_wheel_id).unwrap();
        let front_wheel = catalog.wheel(parts.front_wheel_id).unwrap();
        let seatpost = catalog.seatpost(parts.seatpost_id).unwrap();
        let saddle = catalog.saddle(parts.saddle_id).unwrap();
        let stem = catalog.stem(parts.stem_id).unwrap();
        let handlebar = catalog.handlebar(parts.handlebar_id).unwrap();

        let sag = fork_sag_pct.map(|p| SagPct::new(p).unwrap());
        let max_spacers = Mm::from_const(35.0);
        let assembled = assemble_bike(
            &BikeParts {
                frame: frame_size.spec(),
                bottom_bracket: bottom_bracket.spec(),
                lower_cup: lower_cup.spec(),
                upper_headset: upper_headset.spec(),
                fork: fork.spec(),
                rear_wheel: rear_wheel.spec(),
                front_wheel: front_wheel.spec(),
                seatpost: seatpost.spec(),
                saddle: saddle.spec(),
                stem: stem.spec(),
                handlebar: handlebar.spec(),
            },
            sag,
            max_spacers,
        )
        .unwrap();

        let dyn_rail_pitch = saddle.spec().rail_pitch_for_top_pitch(Deg::ZERO).unwrap();
        let para = BrpParallelogram::from_tree(
            &assembled.tree,
            &assembled.dynamic_load,
            dyn_rail_pitch,
            bb_rotation_deg.map(|d| Deg::try_new(d).unwrap()),
        )
        .unwrap();
        let corners = para.corners();
        let mid_brp = (corners[0] + corners[1] + corners[2] + corners[3]).scale(0.25);
        let brp_posture = BrpPosture::new(
            mid_brp.norm(),
            bike::BrpAngle::from_ccw_heading(mid_brp.heading().unwrap().deg()),
        )
        .unwrap();
        let goals = FitGoals {
            load_state: LoadState::Dynamic,
            target: FitTarget {
                brp: brp_posture,
                hands: HandRelation::CoupledToBrp {
                    distance: Mm::from_const(650.0),
                    elevation_angle: Deg::from_const(2.0),
                },
            },
            rail_pitch: dyn_rail_pitch,
            bar_heading: Heading::new(Deg::ZERO),
            spacer_step: Mm::from_const(5.0),
            eccentric_bb_step: bb_rotation_deg.map(|_| Deg::from_const(45.0)),
        };

        let FitOutcome::Reachable { setups } =
            bike::fit(&assembled.tree, &assembled.dynamic_load, &goals).unwrap()
        else {
            panic!("expected Reachable setup at parallelogram midpoint");
        };
        let setup = if let Some(target_bb) = bb_rotation_deg {
            setups
                .iter()
                .find(|s| {
                    let Some(JointValue::Angle(bb)) = s.configuration.get("bottom_bracket") else {
                        return false;
                    };
                    (bb.value() - target_bb).abs() < 1e-6
                })
                .expect("setup matching target bb_rotation_deg")
                .clone()
        } else {
            setups[setups.len() / 2].clone()
        };

        let expected_static =
            place_on_ground(&assembled.tree, &setup.configuration, &BikeLoad::Static).unwrap();
        let expected_dynamic = place_on_ground(
            &assembled.tree,
            &setup.configuration,
            &assembled.dynamic_load,
        )
        .unwrap();

        let static_rail_pitch_deg = expected_static
            .feature_pose("saddle", FeatureName::SaddleRails)
            .unwrap()
            .heading()
            .deg()
            .wrapped()
            .value();
        let static_bar_heading_deg = expected_static
            .feature_pose("handlebar", FeatureName::HandGrip)
            .unwrap()
            .heading()
            .deg()
            .wrapped()
            .value();

        let build = Build::new(
            parts,
            BuildSettings {
                seatpost_insertion_mm: setup.measurements.seat_insertion.value(),
                saddle_rail_offset_mm: setup.measurements.rail_offset.value(),
                saddle_rail_pitch_deg: static_rail_pitch_deg,
                stem_spacers_mm: setup.measurements.stem_spacers.value(),
                handlebar_heading_deg: static_bar_heading_deg,
                fork_sag_pct,
                bb_rotation_deg,
            },
        );

        let json = serde_json::to_string(&build).unwrap();
        let from_json: Build = serde_json::from_str(&json).unwrap();
        assert_eq!(from_json.build_key, build.build_key);
        assert_eq!(from_json.compute_key(), build.build_key);

        let toml_text = toml::to_string(&build).unwrap();
        let from_toml: Build = toml::from_str(&toml_text).unwrap();
        assert_eq!(from_toml.build_key, build.build_key);
        assert_eq!(from_toml.compute_key(), build.build_key);

        let evaluated = evaluate_build(catalog, &from_json).unwrap();

        let expected_static_handling = handling_metrics(&expected_static).unwrap();
        let expected_dynamic_handling = handling_metrics(&expected_dynamic).unwrap();
        assert_handling_close(
            "static_handling",
            &evaluated.static_handling,
            &expected_static_handling,
        );
        assert_handling_close(
            "dynamic_handling",
            &evaluated.dynamic_handling,
            &expected_dynamic_handling,
        );

        let expected_static_spindle_h = expected_static
            .feature_point("bottom_bracket", FeatureName::BbSpindle)
            .unwrap()
            .point()
            .y()
            .value()
            - expected_static.rear_tire_contact().point().y().value();
        let expected_dynamic_spindle_h = expected_dynamic
            .feature_point("bottom_bracket", FeatureName::BbSpindle)
            .unwrap()
            .point()
            .y()
            .value()
            - expected_dynamic.rear_tire_contact().point().y().value();
        assert_close(
            "static_bb_spindle_height",
            evaluated.static_bb_spindle_height.value(),
            expected_static_spindle_h,
        );
        assert_close(
            "dynamic_bb_spindle_height",
            evaluated.dynamic_bb_spindle_height.value(),
            expected_dynamic_spindle_h,
        );

        assert_point_close(
            "static.rear_tire_contact",
            evaluated.static_placement.rear_tire_contact().point(),
            expected_static.rear_tire_contact().point(),
        );
        assert_point_close(
            "static.front_tire_contact",
            evaluated.static_placement.front_tire_contact().point(),
            expected_static.front_tire_contact().point(),
        );
        assert_point_close(
            "dynamic.rear_tire_contact",
            evaluated.dynamic_placement.rear_tire_contact().point(),
            expected_dynamic.rear_tire_contact().point(),
        );
        assert_point_close(
            "dynamic.front_tire_contact",
            evaluated.dynamic_placement.front_tire_contact().point(),
            expected_dynamic.front_tire_contact().point(),
        );
        assert_point_close(
            "static.brp",
            evaluated.static_brp.point(),
            expected_static
                .feature_point("saddle", FeatureName::Brp)
                .unwrap()
                .point(),
        );
        assert_point_close(
            "static.grip",
            evaluated.static_grip.point(),
            expected_static
                .feature_point("handlebar", FeatureName::HandGrip)
                .unwrap()
                .point(),
        );
        assert_point_close(
            "dynamic.brp",
            evaluated.dynamic_brp.point(),
            setup.measurements.placed_brp.point(),
        );
        assert_point_close(
            "dynamic.grip",
            evaluated.dynamic_grip.point(),
            setup.measurements.placed_grip.point(),
        );

        let dyn_spindle = expected_dynamic
            .feature_point("bottom_bracket", FeatureName::BbSpindle)
            .unwrap()
            .point();
        let expected_brp_offset = setup.measurements.placed_brp.point() - dyn_spindle;
        let expected_grip_offset = setup.measurements.placed_grip.point() - dyn_spindle;
        assert_close(
            "brp_offset.dx",
            evaluated.brp_offset.dx().value(),
            expected_brp_offset.dx().value(),
        );
        assert_close(
            "brp_offset.dy",
            evaluated.brp_offset.dy().value(),
            expected_brp_offset.dy().value(),
        );
        assert_close(
            "grip_offset.dx",
            evaluated.grip_offset.dx().value(),
            expected_grip_offset.dx().value(),
        );
        assert_close(
            "grip_offset.dy",
            evaluated.grip_offset.dy().value(),
            expected_grip_offset.dy().value(),
        );

        let eval_static_rails = evaluated
            .static_placement
            .feature_pose("saddle", FeatureName::SaddleRails)
            .unwrap()
            .heading()
            .deg()
            .wrapped()
            .value();
        let eval_static_grip = evaluated
            .static_placement
            .feature_pose("handlebar", FeatureName::HandGrip)
            .unwrap()
            .heading()
            .deg()
            .wrapped()
            .value();
        assert_close(
            "static.saddle_rails_heading",
            eval_static_rails,
            static_rail_pitch_deg,
        );
        assert_close(
            "static.hand_grip_heading",
            eval_static_grip,
            static_bar_heading_deg,
        );
        assert_close(
            "dynamic.rail_pitch",
            evaluated.dynamic_rail_pitch.value(),
            dyn_rail_pitch.value(),
        );
        assert_close(
            "dynamic.bar_heading",
            evaluated.dynamic_bar_heading.deg().value(),
            0.0,
        );
    }

    #[test]
    fn evaluate_build_round_trips_rigid_suspension_linkage_and_eccentric_bb_builds() {
        let temp = TempDataDir::copy_from_workspace();
        temp.append_components(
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
        let (catalog, _) = load_data_dir(&temp.path).unwrap();

        // 1. Rigid fork + rigid seatpost + concentric BB
        verify_build_round_trip(
            &catalog,
            BuildPartIds {
                frame_id: "surly-krampus",
                size: "L",
                bottom_bracket_id: "generic-concentric-bb",
                lower_headset_cup_id: "generic-ec44-12",
                upper_headset_id: "generic-upper-6",
                fork_id: "enve_mountain_boost-490x44",
                rear_wheel_id: "generic-29-372",
                front_wheel_id: "generic-29-372",
                seatpost_id: "setback_15",
                saddle_id: "sqlab_610",
                stem_id: "stem-market/80x-6",
                handlebar_id: "persuader",
            },
            None,
            None,
        );

        // 2. Suspension fork + rigid seatpost + concentric BB
        verify_build_round_trip(
            &catalog,
            BuildPartIds {
                frame_id: "surly-krampus",
                size: "XL",
                bottom_bracket_id: "generic-concentric-bb",
                lower_headset_cup_id: "generic-ec44-12",
                upper_headset_id: "generic-upper-6",
                fork_id: "rockshox-sid-d1-110",
                rear_wheel_id: "generic-29-372",
                front_wheel_id: "generic-29-372",
                seatpost_id: "setback_0",
                saddle_id: "sqlab_610",
                stem_id: "stem-market/90x+6",
                handlebar_id: "persuader",
            },
            Some(20.0),
            None,
        );

        // 3. Suspension fork + linkage seatpost + concentric BB
        verify_build_round_trip(
            &catalog,
            BuildPartIds {
                frame_id: "otso-fenrir-stainless-rear",
                size: "L",
                bottom_bracket_id: "generic-concentric-bb",
                lower_headset_cup_id: "wolf-tooth-ec44-12.25",
                upper_headset_id: "generic-upper-6",
                fork_id: "rockshox-sid-d1-110",
                rear_wheel_id: "generic-29-372",
                front_wheel_id: "generic-29-372",
                seatpost_id: "redshift_shockstop_pro_drop_best",
                saddle_id: "sqlab_610",
                stem_id: "stem-market/70x+0",
                handlebar_id: "persuader",
            },
            Some(15.0),
            None,
        );

        // 4. Suspension fork + linkage seatpost + eccentric BB
        verify_build_round_trip(
            &catalog,
            BuildPartIds {
                frame_id: "surly-krampus",
                size: "L",
                bottom_bracket_id: "test-eccentric-bb",
                lower_headset_cup_id: "generic-ec44-12",
                upper_headset_id: "generic-upper-6",
                fork_id: "rockshox-sid-d1-100",
                rear_wheel_id: "generic-29-372",
                front_wheel_id: "generic-29-372",
                seatpost_id: "redshift_shockstop_pro",
                saddle_id: "sqlab_610",
                stem_id: "stem-market/80x-6",
                handlebar_id: "persuader",
            },
            Some(15.0),
            Some(-45.0),
        );
    }

    #[test]
    fn evaluate_frameset_places_neutral_rear_frameset_and_eccentric_bb() {
        let temp = TempDataDir::copy_from_workspace();
        temp.append_components(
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
        let (catalog, _) = load_data_dir(&temp.path).unwrap();

        let frameset = FramesetBuild::new(
            FramesetPartIds {
                frame_id: "surly-krampus",
                size: "S",
                bottom_bracket_id: "test-eccentric-bb",
                lower_headset_cup_id: "generic-ec44-12",
                fork_id: "rockshox-sid-d1-110",
                rear_wheel_id: "generic-29-372",
                front_wheel_id: "generic-29-372",
                seatpost_id: "redshift_shockstop_pro",
                saddle_id: "sqlab_610",
            },
            Some(15.0),
            Some(90.0),
        );
        let json = serde_json::to_string(&frameset).unwrap();
        let decoded: FramesetBuild = serde_json::from_str(&json).unwrap();
        assert_eq!(decoded, frameset);

        let evaluated = evaluate_frameset(&catalog, &decoded).unwrap();
        assert_eq!(
            evaluated.configuration.get("bottom_bracket"),
            Some(JointValue::Angle(Deg::from_const(90.0)))
        );
        assert_eq!(
            evaluated.configuration.get("seat_insertion"),
            Some(JointValue::Distance(Mm::from_const(100.0)))
        );
        // At +90 deg eccentric BB rotation, spindle sits 8.5 mm along frame +Y from BbShell.
        let bb_shell = evaluated
            .dynamic_placement
            .feature_point("frame", FeatureName::BbShell)
            .unwrap()
            .point();
        let bb_spindle = evaluated
            .dynamic_placement
            .feature_point("bottom_bracket", FeatureName::BbSpindle)
            .unwrap()
            .point();
        let offset_vec = bb_spindle - bb_shell;
        assert_close("eccentric_bb_offset_norm", offset_vec.norm().value(), 8.5);
        let expected_rise = 8.5
            * (evaluated.dynamic_handling.pitch.value() + 90.0)
                .to_radians()
                .sin();
        assert_close(
            "eccentric_bb_90_spindle_rise",
            evaluated.dynamic_bb_spindle_height.value() - bb_shell.y().value()
                + evaluated
                    .dynamic_placement
                    .rear_tire_contact()
                    .point()
                    .y()
                    .value(),
            expected_rise,
        );
        assert!(
            evaluated.dynamic_handling.leveled_hta.value()
                > evaluated.static_handling.leveled_hta.value()
        );
    }

    fn valid_rigid_build() -> Build {
        Build::new(
            BuildPartIds {
                frame_id: "surly-krampus",
                size: "L",
                bottom_bracket_id: "generic-concentric-bb",
                lower_headset_cup_id: "generic-ec44-12",
                upper_headset_id: "generic-upper-6",
                fork_id: "enve_mountain_boost-490x44",
                rear_wheel_id: "generic-29-372",
                front_wheel_id: "generic-29-372",
                seatpost_id: "setback_15",
                saddle_id: "sqlab_610",
                stem_id: "stem-market/80x-6",
                handlebar_id: "persuader",
            },
            BuildSettings {
                seatpost_insertion_mm: 150.0,
                saddle_rail_offset_mm: 0.0,
                saddle_rail_pitch_deg: 5.0,
                stem_spacers_mm: 15.0,
                handlebar_heading_deg: 0.0,
                fork_sag_pct: None,
                bb_rotation_deg: None,
            },
        )
    }

    #[test]
    fn evaluate_build_validation_rejects_mismatched_settings_unknown_ids_and_incompatibilities() {
        let (_temp, catalog) = validation_test_catalog();

        // 1. Sag on rigid fork
        let mut sag_on_rigid = valid_rigid_build();
        sag_on_rigid.fork_sag_pct = Some(15.0);
        sag_on_rigid = sag_on_rigid.with_computed_key();
        assert!(matches!(
            evaluate_build(&catalog, &sag_on_rigid).unwrap_err(),
            AnalysisError::Validation(msg) if msg.contains("rigid fork")
        ));

        // 2. Missing sag on suspension fork
        let mut missing_sag = valid_rigid_build();
        missing_sag.fork_id = "rockshox-sid-d1-110".into();
        missing_sag.fork_sag_pct = None;
        missing_sag = missing_sag.with_computed_key();
        assert!(matches!(
            evaluate_build(&catalog, &missing_sag).unwrap_err(),
            AnalysisError::Validation(msg) if msg.contains("suspension fork")
        ));

        // 3. Out-of-bounds sag on suspension fork (both < 0.0 and > 100.0)
        for bad_sag_val in [-0.1, 105.0] {
            let mut bad_sag = valid_rigid_build();
            bad_sag.fork_id = "rockshox-sid-d1-110".into();
            bad_sag.fork_sag_pct = Some(bad_sag_val);
            bad_sag = bad_sag.with_computed_key();
            assert!(matches!(
                evaluate_build(&catalog, &bad_sag).unwrap_err(),
                AnalysisError::Validation(msg) if msg.contains("fork_sag_pct")
            ));
        }

        // 4. BB rotation on concentric BB
        let mut rot_on_conc = valid_rigid_build();
        rot_on_conc.bb_rotation_deg = Some(0.0);
        rot_on_conc = rot_on_conc.with_computed_key();
        assert!(matches!(
            evaluate_build(&catalog, &rot_on_conc).unwrap_err(),
            AnalysisError::Validation(msg) if msg.contains("concentric bottom bracket")
        ));

        // 5. Missing BB rotation on eccentric BB
        let mut missing_rot = valid_rigid_build();
        missing_rot.bottom_bracket_id = "test-eccentric-bb".into();
        missing_rot.bb_rotation_deg = None;
        missing_rot = missing_rot.with_computed_key();
        assert!(matches!(
            evaluate_build(&catalog, &missing_rot).unwrap_err(),
            AnalysisError::Validation(msg) if msg.contains("eccentric bottom bracket")
        ));

        // 6. Negative spacers and non-finite numeric fields
        let mut neg_spacers = valid_rigid_build();
        neg_spacers.stem_spacers_mm = -1.0;
        neg_spacers = neg_spacers.with_computed_key();
        assert!(matches!(
            evaluate_build(&catalog, &neg_spacers).unwrap_err(),
            AnalysisError::Validation(msg) if msg.contains("stem_spacers_mm")
        ));

        type BuildFloatMutator = fn(&mut Build, f64);
        let non_finite_fields: [(&str, BuildFloatMutator); 7] = [
            ("seatpost_insertion_mm", |b, v| b.seatpost_insertion_mm = v),
            ("saddle_rail_offset_mm", |b, v| b.saddle_rail_offset_mm = v),
            ("saddle_rail_pitch_deg", |b, v| b.saddle_rail_pitch_deg = v),
            ("stem_spacers_mm", |b, v| b.stem_spacers_mm = v),
            ("handlebar_heading_deg", |b, v| b.handlebar_heading_deg = v),
            ("fork_sag_pct", |b, v| {
                b.fork_id = "rockshox-sid-d1-110".into();
                b.fork_sag_pct = Some(v);
            }),
            ("bb_rotation_deg", |b, v| {
                b.bottom_bracket_id = "test-eccentric-bb".into();
                b.bb_rotation_deg = Some(v);
            }),
        ];
        for (field, mutate) in non_finite_fields {
            for bad_val in [f64::NAN, f64::INFINITY, f64::NEG_INFINITY] {
                let mut b = valid_rigid_build();
                mutate(&mut b, bad_val);
                b = b.with_computed_key();
                assert!(matches!(
                    evaluate_build(&catalog, &b).unwrap_err(),
                    AnalysisError::Validation(msg) if msg.contains(field) && msg.contains("finite")
                ));
            }
        }

        // 7. Out-of-limits joint settings on Build
        for bad_rot in [-181.0, 181.0] {
            let mut out_of_limits_bb = valid_rigid_build();
            out_of_limits_bb.bottom_bracket_id = "test-eccentric-bb".into();
            out_of_limits_bb.bb_rotation_deg = Some(bad_rot);
            out_of_limits_bb = out_of_limits_bb.with_computed_key();
            assert!(matches!(
                evaluate_build(&catalog, &out_of_limits_bb).unwrap_err(),
                AnalysisError::Bike(BikeError::Kinematics(KinematicsError::InvalidInput(msg)))
                    if msg.contains("bottom_bracket") && msg.contains("limits")
            ));
        }

        for bad_ins in [50.0, 500.0] {
            let mut out_of_limits_ins = valid_rigid_build();
            out_of_limits_ins.seatpost_insertion_mm = bad_ins;
            out_of_limits_ins = out_of_limits_ins.with_computed_key();
            assert!(matches!(
                evaluate_build(&catalog, &out_of_limits_ins).unwrap_err(),
                AnalysisError::Bike(BikeError::Kinematics(KinematicsError::InvalidInput(msg)))
                    if msg.contains("seat_insertion") && msg.contains("limits")
            ));
        }

        for bad_rail in [-20.0, 20.0] {
            let mut out_of_limits_rail = valid_rigid_build();
            out_of_limits_rail.saddle_rail_offset_mm = bad_rail;
            out_of_limits_rail = out_of_limits_rail.with_computed_key();
            assert!(matches!(
                evaluate_build(&catalog, &out_of_limits_rail).unwrap_err(),
                AnalysisError::Bike(BikeError::Kinematics(KinematicsError::InvalidInput(msg)))
                    if msg.contains("rail_offset") && msg.contains("limits")
            ));
        }

        // 8. Unknown part IDs across slots (asserting offending ID)
        type BuildMutator = fn(&mut Build);
        let unknown_cases: [(&str, &str, BuildMutator); 12] = [
            ("unknown frame", "no-such-frame", |b| {
                b.frame_id = "no-such-frame".into();
            }),
            ("unknown size", "XXXL", |b| b.size = "XXXL".into()),
            ("unknown bottom_bracket", "no-such-bb", |b| {
                b.bottom_bracket_id = "no-such-bb".into();
            }),
            ("unknown lower_headset_cup", "no-such-cup", |b| {
                b.lower_headset_cup_id = "no-such-cup".into();
            }),
            ("unknown upper_headset", "no-such-upper", |b| {
                b.upper_headset_id = "no-such-upper".into();
            }),
            ("unknown fork", "no-such-fork", |b| {
                b.fork_id = "no-such-fork".into();
            }),
            ("unknown rear_wheel", "no-such-wheel", |b| {
                b.rear_wheel_id = "no-such-wheel".into();
            }),
            ("unknown front_wheel", "no-such-wheel", |b| {
                b.front_wheel_id = "no-such-wheel".into();
            }),
            ("unknown seatpost", "no-such-post", |b| {
                b.seatpost_id = "no-such-post".into();
            }),
            ("unknown saddle", "no-such-saddle", |b| {
                b.saddle_id = "no-such-saddle".into();
            }),
            ("unknown stem", "no-such-stem", |b| {
                b.stem_id = "no-such-stem".into();
            }),
            ("unknown handlebar", "no-such-bar", |b| {
                b.handlebar_id = "no-such-bar".into();
            }),
        ];
        for (label, expected_id, mutate) in unknown_cases {
            let mut b = valid_rigid_build();
            mutate(&mut b);
            b = b.with_computed_key();
            assert!(
                matches!(
                    evaluate_build(&catalog, &b).unwrap_err(),
                    AnalysisError::Validation(msg) if msg.contains(expected_id)
                ),
                "expected Validation error mentioning {expected_id} for {label}"
            );
        }

        // 9. Mismatched build_key
        let mut tampered_key = valid_rigid_build();
        tampered_key.build_key = "wrong-key".into();
        assert!(matches!(
            evaluate_build(&catalog, &tampered_key).unwrap_err(),
            AnalysisError::Validation(msg) if msg.contains("build_key")
        ));

        // 10. Unknown TOML fields rejected on Build
        let mut unknown_toml = toml::to_string(&valid_rigid_build()).unwrap();
        unknown_toml.push_str("\nextra_field = 123\n");
        assert!(toml::from_str::<Build>(&unknown_toml).is_err());

        // 11. Incompatible parts map cleanly to AnalysisError::IncompatibleBuild
        let mut bad_bore = valid_rigid_build();
        bad_bore.lower_headset_cup_id = "test-zs56-cup".into();
        bad_bore = bad_bore.with_computed_key();
        assert!(matches!(
            evaluate_build(&catalog, &bad_bore).unwrap_err(),
            AnalysisError::IncompatibleBuild(IncompatibleParts::LowerCupInBore {
                bore: LowerBore::Pressed44,
                cup: LowerCupStandard::Zs56,
                ..
            })
        ));

        let mut bad_steerer = valid_rigid_build();
        bad_steerer.lower_headset_cup_id = "test-zs44-cup".into();
        bad_steerer = bad_steerer.with_computed_key();
        assert!(matches!(
            evaluate_build(&catalog, &bad_steerer).unwrap_err(),
            AnalysisError::IncompatibleBuild(IncompatibleParts::SteererInLowerCup {
                cup: LowerCupStandard::Zs44,
                steerer: Steerer::Tapered,
            })
        ));

        let mut bad_insertion = valid_rigid_build();
        bad_insertion.size = "S".into();
        bad_insertion.seatpost_id = "test-tall-min-post".into();
        bad_insertion = bad_insertion.with_computed_key();
        assert!(matches!(
            evaluate_build(&catalog, &bad_insertion).unwrap_err(),
            AnalysisError::IncompatibleBuild(IncompatibleParts::SeatpostInSeatTube {
                frame_max,
                post_min,
                ..
            }) if frame_max == Mm::from_const(348.0) && post_min == Mm::from_const(360.0)
        ));

        let mut bad_rails = valid_rigid_build();
        bad_rails.saddle_id = "test-short-rail-saddle".into();
        bad_rails = bad_rails.with_computed_key();
        assert!(matches!(
            evaluate_build(&catalog, &bad_rails).unwrap_err(),
            AnalysisError::IncompatibleBuild(IncompatibleParts::ClampOnSaddleRails {
                clamp_length,
                rail_length,
            }) if clamp_length == Mm::from_const(40.0) && rail_length == Mm::from_const(30.0)
        ));
    }

    #[test]
    fn evaluate_frameset_validation_rejects_mismatched_settings_and_unknown_ids() {
        let (_temp, catalog) = validation_test_catalog();
        let valid_fs = FramesetBuild::new(
            FramesetPartIds {
                frame_id: "surly-krampus",
                size: "L",
                bottom_bracket_id: "generic-concentric-bb",
                lower_headset_cup_id: "generic-ec44-12",
                fork_id: "enve_mountain_boost-490x44",
                rear_wheel_id: "generic-29-372",
                front_wheel_id: "generic-29-372",
                seatpost_id: "setback_15",
                saddle_id: "sqlab_610",
            },
            None,
            None,
        );
        assert!(evaluate_frameset(&catalog, &valid_fs).is_ok());

        // 1. Sag / BB rotation mismatches and bounds
        let sag_on_rigid = FramesetBuild::new(valid_fs_ids(&valid_fs), Some(15.0), None);
        assert!(matches!(
            evaluate_frameset(&catalog, &sag_on_rigid).unwrap_err(),
            AnalysisError::Validation(msg) if msg.contains("rigid fork")
        ));

        let rot_on_conc = FramesetBuild::new(valid_fs_ids(&valid_fs), None, Some(10.0));
        assert!(matches!(
            evaluate_frameset(&catalog, &rot_on_conc).unwrap_err(),
            AnalysisError::Validation(msg) if msg.contains("concentric bottom bracket")
        ));

        let mut missing_sag = valid_fs.clone();
        missing_sag.fork_id = "rockshox-sid-d1-110".into();
        missing_sag = missing_sag.with_computed_key();
        assert!(matches!(
            evaluate_frameset(&catalog, &missing_sag).unwrap_err(),
            AnalysisError::Validation(msg) if msg.contains("suspension fork")
        ));

        for bad_sag_val in [-1.0, 105.0] {
            let mut bad_sag = valid_fs.clone();
            bad_sag.fork_id = "rockshox-sid-d1-110".into();
            bad_sag.fork_sag_pct = Some(bad_sag_val);
            bad_sag = bad_sag.with_computed_key();
            assert!(matches!(
                evaluate_frameset(&catalog, &bad_sag).unwrap_err(),
                AnalysisError::Validation(msg) if msg.contains("fork_sag_pct")
            ));
        }

        let mut missing_rot = valid_fs.clone();
        missing_rot.bottom_bracket_id = "test-eccentric-bb".into();
        missing_rot.bb_rotation_deg = None;
        missing_rot = missing_rot.with_computed_key();
        assert!(matches!(
            evaluate_frameset(&catalog, &missing_rot).unwrap_err(),
            AnalysisError::Validation(msg) if msg.contains("eccentric bottom bracket")
        ));

        for bad_rot in [-181.0, 181.0] {
            let mut out_of_limits_bb = valid_fs.clone();
            out_of_limits_bb.bottom_bracket_id = "test-eccentric-bb".into();
            out_of_limits_bb.bb_rotation_deg = Some(bad_rot);
            out_of_limits_bb = out_of_limits_bb.with_computed_key();
            assert!(matches!(
                evaluate_frameset(&catalog, &out_of_limits_bb).unwrap_err(),
                AnalysisError::Bike(BikeError::Kinematics(KinematicsError::InvalidInput(msg)))
                    if msg.contains("bottom_bracket") && msg.contains("limits")
            ));
        }

        // 2. Non-finite fork_sag_pct / bb_rotation_deg on FramesetBuild
        for bad_val in [f64::NAN, f64::INFINITY, f64::NEG_INFINITY] {
            let mut bad_sag_fs = valid_fs.clone();
            bad_sag_fs.fork_id = "rockshox-sid-d1-110".into();
            bad_sag_fs.fork_sag_pct = Some(bad_val);
            bad_sag_fs = bad_sag_fs.with_computed_key();
            assert!(matches!(
                evaluate_frameset(&catalog, &bad_sag_fs).unwrap_err(),
                AnalysisError::Validation(msg) if msg.contains("fork_sag_pct") && msg.contains("finite")
            ));

            let mut bad_rot_fs = valid_fs.clone();
            bad_rot_fs.bottom_bracket_id = "test-eccentric-bb".into();
            bad_rot_fs.bb_rotation_deg = Some(bad_val);
            bad_rot_fs = bad_rot_fs.with_computed_key();
            assert!(matches!(
                evaluate_frameset(&catalog, &bad_rot_fs).unwrap_err(),
                AnalysisError::Validation(msg) if msg.contains("bb_rotation_deg") && msg.contains("finite")
            ));
        }

        // 3. Unknown IDs across FramesetBuild slots
        type FsMutator = fn(&mut FramesetBuild);
        let unknown_cases: [(&str, &str, FsMutator); 9] = [
            ("unknown frame", "missing-frame", |fs| {
                fs.frame_id = "missing-frame".into();
            }),
            ("unknown size", "XXXL", |fs| fs.size = "XXXL".into()),
            ("unknown bottom_bracket", "missing-bb", |fs| {
                fs.bottom_bracket_id = "missing-bb".into();
            }),
            ("unknown lower_headset_cup", "missing-cup", |fs| {
                fs.lower_headset_cup_id = "missing-cup".into();
            }),
            ("unknown fork", "missing-fork", |fs| {
                fs.fork_id = "missing-fork".into();
            }),
            ("unknown rear_wheel", "missing-wheel", |fs| {
                fs.rear_wheel_id = "missing-wheel".into();
            }),
            ("unknown front_wheel", "missing-wheel", |fs| {
                fs.front_wheel_id = "missing-wheel".into();
            }),
            ("unknown seatpost", "missing-post", |fs| {
                fs.seatpost_id = "missing-post".into();
            }),
            ("unknown saddle", "missing-saddle", |fs| {
                fs.saddle_id = "missing-saddle".into();
            }),
        ];
        for (label, expected_id, mutate) in unknown_cases {
            let mut fs = valid_fs.clone();
            mutate(&mut fs);
            fs = fs.with_computed_key();
            assert!(
                matches!(
                    evaluate_frameset(&catalog, &fs).unwrap_err(),
                    AnalysisError::Validation(msg) if msg.contains(expected_id)
                ),
                "expected Validation error mentioning {expected_id} for {label}"
            );
        }

        // 4. Mismatched frameset_key and unknown TOML fields
        let mut bad_key = valid_fs.clone();
        bad_key.frameset_key = "wrong-frameset-key".into();
        assert!(matches!(
            evaluate_frameset(&catalog, &bad_key).unwrap_err(),
            AnalysisError::Validation(msg) if msg.contains("frameset_key")
        ));

        let mut unknown_toml = toml::to_string(&valid_fs).unwrap();
        unknown_toml.push_str("\nextra_field = 123\n");
        assert!(toml::from_str::<FramesetBuild>(&unknown_toml).is_err());

        // 5. Incompatible parts map cleanly to AnalysisError::IncompatibleBuild
        let mut bad_bore = valid_fs.clone();
        bad_bore.lower_headset_cup_id = "test-zs56-cup".into();
        bad_bore = bad_bore.with_computed_key();
        assert!(matches!(
            evaluate_frameset(&catalog, &bad_bore).unwrap_err(),
            AnalysisError::IncompatibleBuild(IncompatibleParts::LowerCupInBore {
                bore: LowerBore::Pressed44,
                cup: LowerCupStandard::Zs56,
                ..
            })
        ));

        let mut bad_steerer = valid_fs.clone();
        bad_steerer.lower_headset_cup_id = "test-zs44-cup".into();
        bad_steerer = bad_steerer.with_computed_key();
        assert!(matches!(
            evaluate_frameset(&catalog, &bad_steerer).unwrap_err(),
            AnalysisError::IncompatibleBuild(IncompatibleParts::SteererInLowerCup {
                cup: LowerCupStandard::Zs44,
                steerer: Steerer::Tapered,
            })
        ));

        let mut bad_insertion = valid_fs.clone();
        bad_insertion.size = "S".into();
        bad_insertion.seatpost_id = "test-tall-min-post".into();
        bad_insertion = bad_insertion.with_computed_key();
        assert!(matches!(
            evaluate_frameset(&catalog, &bad_insertion).unwrap_err(),
            AnalysisError::IncompatibleBuild(IncompatibleParts::SeatpostInSeatTube {
                frame_max,
                post_min,
                ..
            }) if frame_max == Mm::from_const(348.0) && post_min == Mm::from_const(360.0)
        ));

        let mut bad_rails = valid_fs.clone();
        bad_rails.saddle_id = "test-short-rail-saddle".into();
        bad_rails = bad_rails.with_computed_key();
        assert!(matches!(
            evaluate_frameset(&catalog, &bad_rails).unwrap_err(),
            AnalysisError::IncompatibleBuild(IncompatibleParts::ClampOnSaddleRails {
                clamp_length,
                rail_length,
            }) if clamp_length == Mm::from_const(40.0) && rail_length == Mm::from_const(30.0)
        ));
    }

    fn valid_fs_ids(fs: &FramesetBuild) -> FramesetPartIds<'_> {
        FramesetPartIds {
            frame_id: &fs.frame_id,
            size: &fs.size,
            bottom_bracket_id: &fs.bottom_bracket_id,
            lower_headset_cup_id: &fs.lower_headset_cup_id,
            fork_id: &fs.fork_id,
            rear_wheel_id: &fs.rear_wheel_id,
            front_wheel_id: &fs.front_wheel_id,
            seatpost_id: &fs.seatpost_id,
            saddle_id: &fs.saddle_id,
        }
    }
}
