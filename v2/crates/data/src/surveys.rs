use std::collections::HashSet;
use std::path::Path;

use bike::{
    BikeError, BikeLoad, BottomBracketSpec, Configuration, Connection, Deg, FeatureAttachment,
    FeatureName, FitFrame, FitTarget, ForkSpec, FrameSpec, JointValue, Load, LoadState,
    LowerCupSpec, Mm, PartLink, PlacedPoint, PlacedVector, Point, SagPct, SeatpostSpec, Vector,
    WheelSpec, World, bottom_bracket_features, build_bike_tree, fit_frame, fork_crown_features,
    fork_features, fork_lowers_features, frame_features, lower_cup_features, place_on_ground,
    seatpost_cradle_features, seatpost_features, seatpost_shaft_features, transfer,
    transfer_vector, wheel_features,
};
use serde::{Deserialize, Serialize};

use crate::error::DataError;
#[cfg(test)]
use crate::parse::parse_toml_str;
use crate::parse::{Registry, non_empty_trimmed, optional_note, read_toml};
use crate::sources::{
    AssumedInput, InputProvenance, ProvenanceCollector, Sources, ValueRecord, Vector2dRecord,
};

#[derive(Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct SurveysFile {
    surveys: Vec<SurveyRecord>,
}

#[derive(Clone, Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct SurveyRecord {
    id: String,
    date: String,
    source: Option<String>,
    note: Option<String>,
    parts: SurveyPartsRecord,
    measurements: SurveyMeasurementsRecord,
    trials: Vec<SurveyTrialRecord>,
}

#[derive(Clone, Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct SurveyPartsRecord {
    frame_id: String,
    size: String,
    fork_id: String,
    lower_headset_cup_id: String,
    wheel_id: String,
    seatpost_id: String,
}

#[derive(Clone, Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct SurveyMeasurementsRecord {
    static_brp_mm: Vector2dRecord,
    static_grip_mm: Vector2dRecord,
    static_clamp_to_grip_mm: Vector2dRecord,
    fork_seated_sag_mm: Option<ValueRecord>,
    sigma_mm: SigmaRecord,
}

#[derive(Clone, Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct SigmaRecord {
    brp_x_mm: ValueRecord,
    brp_y_mm: ValueRecord,
    grip_x_mm: ValueRecord,
    grip_y_mm: ValueRecord,
}

#[derive(Clone, Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct SurveyTrialRecord {
    label: String,
    brp_angle_delta_deg: f64,
    verdict: TrialVerdict,
    note: String,
}

/// Ridden assessment recorded on a survey trial landmark.
#[derive(Copy, Clone, Debug, PartialEq, Eq, Hash, Deserialize, Serialize)]
#[serde(rename_all = "snake_case")]
pub enum TrialVerdict {
    /// Confirmed balanced anchor fit during riding evaluation.
    Balanced,
    /// Ridden test configuration evaluated relative to the survey anchor.
    Tested,
}

/// One ridden trial landmark recorded relative to a survey's measured BRP angle.
#[derive(Clone, Debug, PartialEq)]
pub struct SurveyTrial {
    /// Short identifier referenced by scenarios (for example, `"460mm"`).
    pub label: String,
    /// Shift in chart BRP angle from the survey's dynamic BRP posture.
    pub brp_angle_delta: Deg,
    /// Assessment verdict for this trial.
    pub verdict: TrialVerdict,
    /// Context describing what the trial measured.
    pub note: String,
}

/// Workshop 1-sigma repeatability bounds for BRP and grip coordinates.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct FitUncertainty {
    /// 1-sigma horizontal BRP uncertainty.
    pub brp_x: Mm,
    /// 1-sigma vertical BRP uncertainty.
    pub brp_y: Mm,
    /// 1-sigma horizontal hand-grip uncertainty.
    pub grip_x: Mm,
    /// 1-sigma vertical hand-grip uncertainty.
    pub grip_y: Mm,
}

/// Catalog part identifiers measured in a workshop survey session.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct SurveyParts {
    /// Catalog frame identifier.
    pub frame_id: String,
    /// Frame size label.
    pub size: String,
    /// Catalog fork identifier.
    pub fork_id: String,
    /// Catalog lower headset cup identifier.
    pub lower_headset_cup_id: String,
    /// Catalog wheel identifier applied to both axles during survey leveling.
    pub wheel_id: String,
    /// Catalog seatpost identifier.
    pub seatpost_id: String,
}

/// Pure `bike` part specifications passed to resolve a survey session without a module cycle.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct SurveyPartSpecs {
    /// Frame geometry and insertion bounds.
    pub frame: FrameSpec,
    /// Unloaded fork specification.
    pub fork: ForkSpec,
    /// Lower headset cup specification.
    pub lower_cup: LowerCupSpec,
    /// Wheel outside-radius specification.
    pub wheel: WheelSpec,
    /// Seatpost geometry and optional linkage sag specification.
    pub seatpost: SeatpostSpec,
}

/// Reconciled workshop survey session in both static and dynamic poses.
#[derive(Clone, Debug)]
pub struct ResolvedSurvey {
    /// Unique survey identifier (for example, `"fenrir-2026-11-30"`).
    pub id: String,
    /// Survey date string as recorded in `surveys.toml`.
    pub date: String,
    /// Catalog part identifiers used in this survey session.
    pub parts: SurveyParts,
    /// Measured unloaded BRP relative to the static BB shell.
    pub static_brp: PlacedPoint,
    /// Measured unloaded hand-grip point relative to the static BB shell.
    pub static_grip: PlacedPoint,
    /// Transferred seated BRP in the dynamic leveled frame.
    pub dynamic_brp: PlacedPoint,
    /// Transferred seated hand-grip point in the dynamic leveled frame.
    pub dynamic_grip: PlacedPoint,
    /// Transferred bar-clamp-to-grip vector in the dynamic leveled frame.
    pub dynamic_clamp_to_grip: PlacedVector,
    /// Frame pitch change from static to dynamic ground placement.
    pub frame_pitch_delta: Deg,
    /// Recorded 1-sigma landmark measurement uncertainty.
    pub uncertainty: FitUncertainty,
    /// Dynamic spindle datum frame on the surveyed bike.
    pub fit_frame: FitFrame,
    /// Whole-fit target coupling hand position to the surveyed BRP.
    pub coupled_anchor: FitTarget,
    /// Ridden trial landmarks anchored to this survey.
    pub trials: Vec<SurveyTrial>,
    /// Optional explanatory note recorded on the survey.
    pub note: Option<String>,
    /// Leaf provenance entries for every resolved measurement field on this survey.
    pub provenance: Vec<InputProvenance>,
}

impl ResolvedSurvey {
    /// Looks up a trial landmark on this survey by its `label`.
    ///
    /// # Errors
    ///
    /// Returns [`DataError::Schema`] if no trial with `label` exists on this survey.
    pub fn trial(&self, label: &str) -> Result<&SurveyTrial, DataError> {
        self.trials
            .iter()
            .find(|trial| trial.label == label)
            .ok_or_else(|| {
                DataError::Schema(format!("survey {:?}: unknown trial {label:?}", self.id))
            })
    }

    /// Returns a fixed-hands [`FitTarget`] pinning the dynamic grip relative to the spindle.
    ///
    /// # Errors
    ///
    /// Propagates any [`BikeError`] from [`FitTarget::fixed_from_points`].
    pub fn fixed_anchor(&self) -> Result<FitTarget, DataError> {
        Ok(FitTarget::fixed_from_points(
            self.fit_frame,
            self.dynamic_brp,
            self.dynamic_grip,
        )?)
    }

    /// Lists every unverified (`assumed = true`) measurement input on this survey session.
    #[must_use]
    pub fn assumptions(&self) -> Vec<AssumedInput> {
        self.provenance
            .iter()
            .filter_map(InputProvenance::to_assumed)
            .collect()
    }
}

/// Collection of validated and reconciled workshop surveys indexed by survey ID.
#[derive(Clone, Debug)]
pub struct Surveys {
    registry: Registry<ResolvedSurvey>,
}

impl Surveys {
    /// Loads `surveys.toml` from `path`, resolving each survey using `resolve_parts`.
    ///
    /// # Errors
    ///
    /// Fails if reading or parsing `path` fails, any source citation or measurement
    /// field is invalid, any part lookup fails, `fork_seated_sag_mm` mismatches fork kind,
    /// or survey bike assembly/transfer fails.
    pub fn load_with(
        path: &Path,
        sources: &Sources,
        resolve_parts: impl FnMut(&SurveyParts) -> Result<SurveyPartSpecs, DataError>,
    ) -> Result<Self, DataError> {
        let file: SurveysFile = read_toml(path)?;
        Self::from_records_with(file.surveys, sources, resolve_parts)
    }

    #[cfg(test)]
    pub(crate) fn from_toml_str_with(
        text: &str,
        path: &Path,
        sources: &Sources,
        resolve_parts: impl FnMut(&SurveyParts) -> Result<SurveyPartSpecs, DataError>,
    ) -> Result<Self, DataError> {
        let file: SurveysFile = parse_toml_str(text, path)?;
        Self::from_records_with(file.surveys, sources, resolve_parts)
    }

    fn from_records_with(
        records: Vec<SurveyRecord>,
        sources: &Sources,
        mut resolve_parts: impl FnMut(&SurveyParts) -> Result<SurveyPartSpecs, DataError>,
    ) -> Result<Self, DataError> {
        let mut registry = Registry::new();
        for rec in records {
            let resolved = resolve_survey_record(rec, sources, &mut resolve_parts)?;
            let id = resolved.id.clone();
            registry.insert("survey", id, resolved)?;
        }
        Ok(Self { registry })
    }

    /// Returns the survey with `id`, if present.
    #[must_use]
    pub fn get(&self, id: &str) -> Option<&ResolvedSurvey> {
        self.registry.get(id)
    }

    /// Looks up the survey with `id`, failing if unknown.
    ///
    /// # Errors
    ///
    /// Returns [`DataError::Schema`] when `id` does not match a loaded survey.
    pub fn survey(&self, id: &str) -> Result<&ResolvedSurvey, DataError> {
        self.registry.require("survey", id)
    }

    /// All resolved surveys in `surveys.toml` declaration order.
    #[must_use]
    pub fn surveys(&self) -> &[ResolvedSurvey] {
        self.registry.as_slice()
    }

    /// Number of loaded surveys.
    #[must_use]
    pub fn len(&self) -> usize {
        self.registry.len()
    }

    /// Returns `true` when no surveys are loaded.
    #[must_use]
    pub fn is_empty(&self) -> bool {
        self.registry.is_empty()
    }
}

fn resolve_survey_record(
    rec: SurveyRecord,
    sources: &Sources,
    resolve_parts: &mut impl FnMut(&SurveyParts) -> Result<SurveyPartSpecs, DataError>,
) -> Result<ResolvedSurvey, DataError> {
    let id = non_empty_trimmed("surveys.toml", "id", &rec.id)?;
    let what = format!("survey {id}");
    let date = non_empty_trimmed(&what, "date", &rec.date)?;
    let note = optional_note(&what, rec.note)?;

    let parts = SurveyParts {
        frame_id: non_empty_trimmed(&what, "parts.frame_id", &rec.parts.frame_id)?,
        size: non_empty_trimmed(&what, "parts.size", &rec.parts.size)?,
        fork_id: non_empty_trimmed(&what, "parts.fork_id", &rec.parts.fork_id)?,
        lower_headset_cup_id: non_empty_trimmed(
            &what,
            "parts.lower_headset_cup_id",
            &rec.parts.lower_headset_cup_id,
        )?,
        wheel_id: non_empty_trimmed(&what, "parts.wheel_id", &rec.parts.wheel_id)?,
        seatpost_id: non_empty_trimmed(&what, "parts.seatpost_id", &rec.parts.seatpost_id)?,
    };
    let specs = resolve_parts(&parts)?;

    let mut c = ProvenanceCollector::new(sources, what.clone(), rec.source.as_deref())?;
    let m = &rec.measurements;
    let static_brp_x = c.mm("static_brp_mm.x_mm", &m.static_brp_mm.x_mm)?;
    let static_brp_y = c.mm("static_brp_mm.y_mm", &m.static_brp_mm.y_mm)?;
    let static_grip_x = c.mm("static_grip_mm.x_mm", &m.static_grip_mm.x_mm)?;
    let static_grip_y = c.mm("static_grip_mm.y_mm", &m.static_grip_mm.y_mm)?;
    let clamp_dx = c.mm(
        "static_clamp_to_grip_mm.x_mm",
        &m.static_clamp_to_grip_mm.x_mm,
    )?;
    let clamp_dy = c.mm(
        "static_clamp_to_grip_mm.y_mm",
        &m.static_clamp_to_grip_mm.y_mm,
    )?;

    let fork_sag = match (specs.fork.travel(), &m.fork_seated_sag_mm) {
        (Some(travel), Some(sag_rec)) => {
            let sag_mm = c.raw_f64("fork_seated_sag_mm", sag_rec)?;
            Some(SagPct::new(sag_mm / travel.value() * 100.0)?)
        }
        (Some(_), None) => {
            return Err(DataError::Schema(format!(
                "{what}: suspension fork {:?} requires fork_seated_sag_mm",
                parts.fork_id
            )));
        }
        (None, Some(_)) => {
            return Err(DataError::Schema(format!(
                "{what}: rigid fork {:?} must not specify fork_seated_sag_mm",
                parts.fork_id
            )));
        }
        (None, None) => None,
    };

    let uncertainty = FitUncertainty {
        brp_x: c.non_negative_mm("sigma_mm.brp_x_mm", &m.sigma_mm.brp_x_mm)?,
        brp_y: c.non_negative_mm("sigma_mm.brp_y_mm", &m.sigma_mm.brp_y_mm)?,
        grip_x: c.non_negative_mm("sigma_mm.grip_x_mm", &m.sigma_mm.grip_x_mm)?,
        grip_y: c.non_negative_mm("sigma_mm.grip_y_mm", &m.sigma_mm.grip_y_mm)?,
    };

    let mut trials = Vec::with_capacity(rec.trials.len());
    let mut seen_labels = HashSet::new();
    for trial in rec.trials {
        let label = non_empty_trimmed(&what, "trials.label", &trial.label)?;
        if !seen_labels.insert(label.clone()) {
            return Err(DataError::Schema(format!(
                "{what}: duplicate trial label {label:?}"
            )));
        }
        let trial_note = non_empty_trimmed(&format!("{what} trial {label}"), "note", &trial.note)?;
        trials.push(SurveyTrial {
            label,
            brp_angle_delta: Deg::try_new(trial.brp_angle_delta_deg)?,
            verdict: trial.verdict,
            note: trial_note,
        });
    }

    let (
        static_brp,
        static_grip,
        dynamic_brp,
        dynamic_grip,
        dynamic_clamp_to_grip,
        frame_pitch_delta,
        fit_frame,
        coupled_anchor,
    ) = reconcile_survey_pose(
        &specs,
        fork_sag,
        Point::new(static_brp_x, static_brp_y),
        Point::new(static_grip_x, static_grip_y),
        Vector::new(clamp_dx, clamp_dy),
    )?;

    Ok(ResolvedSurvey {
        id,
        date,
        parts,
        static_brp,
        static_grip,
        dynamic_brp,
        dynamic_grip,
        dynamic_clamp_to_grip,
        frame_pitch_delta,
        uncertainty,
        fit_frame,
        coupled_anchor,
        trials,
        note,
        provenance: c.into_entries(),
    })
}

type ReconciledPose = (
    PlacedPoint,
    PlacedPoint,
    PlacedPoint,
    PlacedPoint,
    PlacedVector,
    Deg,
    FitFrame,
    FitTarget,
);

fn reconcile_survey_pose(
    specs: &SurveyPartSpecs,
    fork_sag: Option<SagPct>,
    static_brp_pt: Point<World>,
    static_grip_pt: Point<World>,
    static_clamp_to_grip_vec: Vector<World>,
) -> Result<ReconciledPose, DataError> {
    let wheel_f = wheel_features(&specs.wheel);
    let attach = |link: &str, feature| FeatureAttachment {
        link: link.into(),
        feature,
    };
    let connect = |name: &str, parent, child| Connection::new(name, parent, child);

    let mut links = vec![
        PartLink::new("frame", frame_features(&specs.frame))?,
        PartLink::new(
            "bottom_bracket",
            bottom_bracket_features(&BottomBracketSpec::concentric()),
        )?,
        PartLink::new("lower_cup", lower_cup_features(&specs.lower_cup))?,
        PartLink::new("rear_wheel", wheel_f.clone())?,
        PartLink::new("front_wheel", wheel_f)?,
    ];
    let mut connections = vec![
        connect(
            "bottom_bracket",
            attach("frame", FeatureName::BbShell),
            attach("bottom_bracket", FeatureName::BbShellSeat),
        )?,
        connect(
            "cup_in_head_tube",
            attach("frame", FeatureName::HeadTubeBottom),
            attach("lower_cup", FeatureName::LowerCupHeadTubeSeat),
        )?,
        connect(
            "rear_wheel",
            attach("frame", FeatureName::RearAxle),
            attach("rear_wheel", FeatureName::WheelHub),
        )?,
    ];
    let mut dynamic_load_entries = Vec::new();

    if let Some(fork_sag_dist) = specs.fork.sag_distance(fork_sag)? {
        links.push(PartLink::new(
            "fork_crown",
            fork_crown_features(&specs.fork)?,
        )?);
        links.push(PartLink::new(
            "fork_lowers",
            fork_lowers_features(&specs.fork)?,
        )?);
        connections.push(connect(
            "fork_on_crown_seat",
            attach("lower_cup", FeatureName::LowerCupCrownRaceSeat),
            attach("fork_crown", FeatureName::CrownRace),
        )?);
        connections.push(connect(
            "fork_sag",
            attach("fork_crown", FeatureName::ForkStanchions),
            attach("fork_lowers", FeatureName::ForkLowers),
        )?);
        connections.push(connect(
            "front_wheel",
            attach("fork_lowers", FeatureName::FrontAxle),
            attach("front_wheel", FeatureName::WheelHub),
        )?);
        dynamic_load_entries.push(("fork_sag".into(), JointValue::Distance(fork_sag_dist)));
    } else {
        links.push(PartLink::new("fork", fork_features(&specs.fork))?);
        connections.push(connect(
            "fork_on_crown_seat",
            attach("lower_cup", FeatureName::LowerCupCrownRaceSeat),
            attach("fork", FeatureName::CrownRace),
        )?);
        connections.push(connect(
            "front_wheel",
            attach("fork", FeatureName::FrontAxle),
            attach("front_wheel", FeatureName::WheelHub),
        )?);
    }

    let saddle_link = if let Some(post_sag) = specs.seatpost.sag_distance() {
        links.push(PartLink::new(
            "seatpost_shaft",
            seatpost_shaft_features(&specs.seatpost)?,
        )?);
        links.push(PartLink::new(
            "seatpost_cradle",
            seatpost_cradle_features(&specs.seatpost)?,
        )?);
        connections.push(connect(
            "seat_insertion",
            attach("frame", FeatureName::Collar),
            attach("seatpost_shaft", FeatureName::SeatpostShaftBottom),
        )?);
        connections.push(connect(
            "post_sag",
            attach("seatpost_shaft", FeatureName::SeatpostLinkageBase),
            attach("seatpost_cradle", FeatureName::SeatpostLinkageSlider),
        )?);
        dynamic_load_entries.push(("post_sag".into(), JointValue::Distance(post_sag)));
        "seatpost_cradle"
    } else {
        links.push(PartLink::new(
            "seatpost",
            seatpost_features(&specs.seatpost),
        )?);
        connections.push(connect(
            "seat_insertion",
            attach("frame", FeatureName::Collar),
            attach("seatpost", FeatureName::SeatpostShaftBottom),
        )?);
        "seatpost"
    };

    let tree = build_bike_tree(links, connections)?;
    let (min_insertion, _) = tree.slide_limits("seat_insertion").ok_or_else(|| {
        BikeError::InvalidInput("survey tree missing seat_insertion joint".into())
    })?;
    let configuration = Configuration::new(vec![(
        "seat_insertion".into(),
        JointValue::Distance(min_insertion),
    )])?;
    let dynamic_load = BikeLoad::Dynamic(Load::new(dynamic_load_entries)?);

    let static_placement = place_on_ground(&tree, &configuration, &BikeLoad::Static)?;
    let dynamic_placement = place_on_ground(&tree, &configuration, &dynamic_load)?;

    let static_brp = PlacedPoint::new(static_brp_pt, LoadState::Static);
    let static_grip = PlacedPoint::new(static_grip_pt, LoadState::Static);
    let static_clamp_to_grip = PlacedVector::new(static_clamp_to_grip_vec, LoadState::Static);

    let dynamic_brp = transfer(
        &static_placement,
        &dynamic_placement,
        saddle_link,
        static_brp,
    )?;
    let dynamic_grip = transfer(&static_placement, &dynamic_placement, "frame", static_grip)?;
    // Rotated into the seated pose so the handlebar spec holds its dynamic vector.
    let dynamic_clamp_to_grip = transfer_vector(
        &static_placement,
        &dynamic_placement,
        "frame",
        static_clamp_to_grip,
    )?;
    let static_pitch = static_placement
        .link_in_world("frame")
        .ok_or_else(|| BikeError::InvalidInput("frame missing from static placement".into()))?
        .heading_in_dst()
        .deg();
    let dynamic_pitch = dynamic_placement
        .link_in_world("frame")
        .ok_or_else(|| BikeError::InvalidInput("frame missing from dynamic placement".into()))?
        .heading_in_dst()
        .deg();
    let frame_pitch_delta = dynamic_pitch.checked_sub(static_pitch)?.wrapped();
    let fit_frame = fit_frame(&dynamic_placement)?;
    let coupled_anchor = FitTarget::coupled_from_points(fit_frame, dynamic_brp, dynamic_grip)?;

    Ok((
        static_brp,
        static_grip,
        dynamic_brp,
        dynamic_grip,
        dynamic_clamp_to_grip,
        frame_pitch_delta,
        fit_frame,
        coupled_anchor,
    ))
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::sources::SourceRecord;
    use bike::{
        FrameChart, IncompatibleParts, LowerBore, LowerCupStandard, ReachDimension,
        SeatTubeDimension, Steerer,
    };

    fn test_sources() -> Sources {
        Sources::from_records(vec![SourceRecord {
            id: "survey-src".into(),
            record: "docs/survey.md".into(),
            note: "test survey".into(),
        }])
        .unwrap()
    }

    fn fenrir_frame() -> FrameSpec {
        FrameSpec::new(FrameChart {
            reach: ReachDimension::Reach(Mm::from_const(426.2)),
            stack: Mm::from_const(643.196),
            head_tube_angle: Deg::from_const(67.8395),
            seat_tube_angle: Deg::from_const(74.8395),
            head_tube_length: Mm::from_const(140.0),
            seat_tube: SeatTubeDimension::Length(Mm::from_const(490.0)),
            bb_drop: Mm::from_const(72.0),
            chainstay: Mm::from_const(450.0),
            lower_bore: LowerBore::Pressed44,
            min_post_insertion: Mm::ZERO,
            max_post_insertion: Mm::from_const(290.0),
        })
        .unwrap()
    }

    fn suspension_fork() -> ForkSpec {
        ForkSpec::suspension(
            Mm::from_const(514.5),
            Mm::from_const(44.0),
            Mm::from_const(110.0),
            Steerer::Tapered,
        )
        .unwrap()
    }

    fn rigid_fork() -> ForkSpec {
        ForkSpec::rigid(
            Mm::from_const(490.0),
            Mm::from_const(44.0),
            Steerer::Tapered,
        )
        .unwrap()
    }

    fn linkage_post() -> SeatpostSpec {
        SeatpostSpec::linkage(
            Mm::from_const(357.0),
            Mm::from_const(100.0),
            Mm::from_const(260.0),
            Mm::from_const(37.1),
            Mm::from_const(43.0),
            Mm::from_const(-4.3),
            Mm::from_const(5.5),
        )
        .unwrap()
    }

    fn rigid_post() -> SeatpostSpec {
        SeatpostSpec::rigid(
            Mm::from_const(380.0),
            Mm::from_const(100.0),
            Mm::from_const(280.0),
            Mm::from_const(20.0),
            Mm::from_const(44.0),
        )
        .unwrap()
    }

    fn base_specs(fork: ForkSpec, seatpost: SeatpostSpec) -> SurveyPartSpecs {
        SurveyPartSpecs {
            frame: fenrir_frame(),
            fork,
            lower_cup: LowerCupSpec::new(LowerCupStandard::Ec44, Mm::from_const(12.25)).unwrap(),
            wheel: WheelSpec::new(Mm::from_const(372.0)).unwrap(),
            seatpost,
        }
    }

    fn survey_toml(extra_measurements: &str) -> String {
        format!(
            r#"
[[surveys]]
id = "s1"
date = "2026-11-30"
source = "survey-src"

[surveys.parts]
frame_id = "fenrir"
size = "L"
fork_id = "fork1"
lower_headset_cup_id = "cup1"
wheel_id = "wheel1"
seatpost_id = "post1"

[surveys.measurements]
static_brp_mm = {{ x_mm = -221.39, y_mm = 725.33 }}
static_grip_mm = {{ x_mm = 444.30, y_mm = 748.65 }}
static_clamp_to_grip_mm = {{ x_mm = -58.68, y_mm = 35.99 }}
{extra_measurements}
sigma_mm = {{ brp_x_mm = 2.96, brp_y_mm = 0.76, grip_x_mm = 1.68, grip_y_mm = 1.27 }}

[[surveys.trials]]
label = "460mm"
brp_angle_delta_deg = 0.0
verdict = "balanced"
note = "anchor"
"#
        )
    }

    #[test]
    fn resolve_survey_handles_rigid_and_suspension_combinations() {
        let sources = test_sources();
        let path = Path::new("surveys.toml");

        // 1. Rigid fork + rigid seatpost -> zero pitch delta, unchanged coordinates.
        let all_rigid = Surveys::from_toml_str_with(&survey_toml(""), path, &sources, |_| {
            Ok(base_specs(rigid_fork(), rigid_post()))
        })
        .unwrap();
        let s = all_rigid.survey("s1").unwrap();
        assert!(s.frame_pitch_delta.value().abs() < 1e-12);
        assert_eq!(s.dynamic_brp.load_state(), LoadState::Dynamic);
        assert_eq!(s.dynamic_grip.load_state(), LoadState::Dynamic);
        assert!(
            s.dynamic_brp
                .point()
                .distance_to(s.static_brp.point())
                .value()
                < 1e-9
        );
        assert!(
            s.dynamic_grip
                .point()
                .distance_to(s.static_grip.point())
                .value()
                < 1e-9
        );

        // 2. Rigid fork + linkage seatpost -> zero pitch delta, grip fixed, BRP shifts by post sag.
        let rigid_fork_linkage =
            Surveys::from_toml_str_with(&survey_toml(""), path, &sources, |_| {
                Ok(base_specs(rigid_fork(), linkage_post()))
            })
            .unwrap();
        let s = rigid_fork_linkage.survey("s1").unwrap();
        assert!(s.frame_pitch_delta.value().abs() < 1e-12);
        assert!(
            s.dynamic_grip
                .point()
                .distance_to(s.static_grip.point())
                .value()
                < 1e-9
        );
        let sag_dist = linkage_post().sag_distance().unwrap();
        assert!(
            (s.dynamic_brp
                .point()
                .distance_to(s.static_brp.point())
                .value()
                - sag_dist.value())
            .abs()
                < 1e-9
        );

        // 3. Suspension fork + rigid seatpost -> non-zero pitch delta, rigid rotation about BB.
        let susp_rigid_post = Surveys::from_toml_str_with(
            &survey_toml("fork_seated_sag_mm = 16.0"),
            path,
            &sources,
            |_| Ok(base_specs(suspension_fork(), rigid_post())),
        )
        .unwrap();
        let s = susp_rigid_post.survey("s1").unwrap();
        assert!(s.frame_pitch_delta.value().abs() > 0.1);
        let bb = Point::<World>::origin();
        assert!(
            (bb.distance_to(s.static_brp.point()).value()
                - bb.distance_to(s.dynamic_brp.point()).value())
            .abs()
                < 1e-9
        );
        assert!(
            (bb.distance_to(s.static_grip.point()).value()
                - bb.distance_to(s.dynamic_grip.point()).value())
            .abs()
                < 1e-9
        );
    }

    #[test]
    fn fork_seated_sag_mm_required_iff_suspension_fork() {
        let sources = test_sources();
        let path = Path::new("surveys.toml");

        let missing_sag = Surveys::from_toml_str_with(&survey_toml(""), path, &sources, |_| {
            Ok(base_specs(suspension_fork(), linkage_post()))
        })
        .unwrap_err();
        assert!(
            missing_sag.to_string().contains("fork_seated_sag_mm"),
            "{missing_sag}"
        );

        let extra_sag_on_rigid = Surveys::from_toml_str_with(
            &survey_toml("fork_seated_sag_mm = 16.0"),
            path,
            &sources,
            |_| Ok(base_specs(rigid_fork(), linkage_post())),
        )
        .unwrap_err();
        assert!(
            extra_sag_on_rigid
                .to_string()
                .contains("fork_seated_sag_mm"),
            "{extra_sag_on_rigid}"
        );

        let over_travel = Surveys::from_toml_str_with(
            &survey_toml("fork_seated_sag_mm = 120.0"),
            path,
            &sources,
            |_| Ok(base_specs(suspension_fork(), linkage_post())),
        )
        .unwrap_err();
        assert!(
            matches!(over_travel, DataError::Domain(BikeError::InvalidSag(_))),
            "{over_travel}"
        );

        let negative_sag = Surveys::from_toml_str_with(
            &survey_toml("fork_seated_sag_mm = -2.0"),
            path,
            &sources,
            |_| Ok(base_specs(suspension_fork(), linkage_post())),
        )
        .unwrap_err();
        assert!(
            matches!(negative_sag, DataError::Domain(BikeError::InvalidSag(_))),
            "{negative_sag}"
        );
    }

    #[test]
    fn rejects_unknown_fields_duplicates_and_incompatible_parts() {
        let sources = test_sources();
        let path = Path::new("surveys.toml");

        let with_extra = format!("{}\nextra = 1\n", survey_toml("fork_seated_sag_mm = 16.0"));
        assert!(matches!(
            Surveys::from_toml_str_with(&with_extra, path, &sources, |_| Ok(base_specs(
                suspension_fork(),
                linkage_post()
            )))
            .unwrap_err(),
            DataError::Toml { .. }
        ));

        let dup_survey = format!(
            "{}\n{}",
            survey_toml("fork_seated_sag_mm = 16.0"),
            survey_toml("fork_seated_sag_mm = 16.0")
        );
        let err = Surveys::from_toml_str_with(&dup_survey, path, &sources, |_| {
            Ok(base_specs(suspension_fork(), linkage_post()))
        })
        .unwrap_err();
        assert!(err.to_string().contains("duplicate survey"), "{err}");

        let dup_trial = format!(
            "{}\n[[surveys.trials]]\nlabel = \"460mm\"\nbrp_angle_delta_deg = 0.2\nverdict = \"tested\"\nnote = \"dup\"\n",
            survey_toml("fork_seated_sag_mm = 16.0")
        );
        let err = Surveys::from_toml_str_with(&dup_trial, path, &sources, |_| {
            Ok(base_specs(suspension_fork(), linkage_post()))
        })
        .unwrap_err();
        assert!(err.to_string().contains("duplicate trial"), "{err}");

        let bad_cup = SurveyPartSpecs {
            lower_cup: LowerCupSpec::new(LowerCupStandard::Zs44, Mm::from_const(4.0)).unwrap(),
            ..base_specs(suspension_fork(), linkage_post())
        };
        let err = Surveys::from_toml_str_with(
            &survey_toml("fork_seated_sag_mm = 16.0"),
            path,
            &sources,
            |_| Ok(bad_cup),
        )
        .unwrap_err();
        assert!(
            matches!(
                err,
                DataError::Domain(BikeError::IncompatibleParts(
                    IncompatibleParts::SteererInLowerCup { .. }
                ))
            ),
            "{err}"
        );
    }

    #[test]
    fn rejects_negative_sigma_mm() {
        let sources = test_sources();
        let path = Path::new("surveys.toml");

        for (bad_field, sigma_line) in [
            (
                "sigma_mm.brp_x_mm",
                "sigma_mm = { brp_x_mm = -0.1, brp_y_mm = 0.76, grip_x_mm = 1.68, grip_y_mm = 1.27 }",
            ),
            (
                "sigma_mm.brp_y_mm",
                "sigma_mm = { brp_x_mm = 2.96, brp_y_mm = -0.1, grip_x_mm = 1.68, grip_y_mm = 1.27 }",
            ),
            (
                "sigma_mm.grip_x_mm",
                "sigma_mm = { brp_x_mm = 2.96, brp_y_mm = 0.76, grip_x_mm = -0.1, grip_y_mm = 1.27 }",
            ),
            (
                "sigma_mm.grip_y_mm",
                "sigma_mm = { brp_x_mm = 2.96, brp_y_mm = 0.76, grip_x_mm = 1.68, grip_y_mm = -0.1 }",
            ),
        ] {
            let toml = format!(
                r#"
[[surveys]]
id = "s1"
date = "2026-11-30"
source = "survey-src"

[surveys.parts]
frame_id = "fenrir"
size = "L"
fork_id = "fork1"
lower_headset_cup_id = "cup1"
wheel_id = "wheel1"
seatpost_id = "post1"

[surveys.measurements]
static_brp_mm = {{ x_mm = -221.39, y_mm = 725.33 }}
static_grip_mm = {{ x_mm = 444.30, y_mm = 748.65 }}
static_clamp_to_grip_mm = {{ x_mm = -58.68, y_mm = 35.99 }}
fork_seated_sag_mm = 16.0
{sigma_line}

[[surveys.trials]]
label = "460mm"
brp_angle_delta_deg = 0.0
verdict = "balanced"
note = "anchor"
"#
            );
            let err = Surveys::from_toml_str_with(&toml, path, &sources, |_| {
                Ok(base_specs(suspension_fork(), linkage_post()))
            })
            .unwrap_err();
            assert!(
                matches!(err, DataError::Schema(_)),
                "expected Schema error for {bad_field}, got {err:?}"
            );
            let msg = err.to_string();
            assert!(
                msg.contains(bad_field) && msg.contains("non-negative"),
                "unexpected error for {bad_field}: {msg}"
            );
        }
    }
}
