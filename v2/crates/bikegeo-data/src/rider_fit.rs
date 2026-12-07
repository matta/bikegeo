use std::path::Path;

use bikegeo_core::bike::{Frameset, StaticTransfer};
use bikegeo_core::fit::{FitTarget, GripOval};
use bikegeo_core::geometry::{DynamicWorld, Heading, Point, StaticWorld, Vector};
use bikegeo_core::parts::{Fork, ForkSpec, Handlebar, HandlebarSpec, LowerCup, LowerCupSpec};
use bikegeo_core::provenance::{Provenance, Sourced};
use bikegeo_core::units::{Deg, Mm, SagPct};
use serde::Deserialize;

use crate::catalog::Catalog;
use crate::error::DataError;
use crate::parse::{LowerCupRecord, parse_cup_standard, parse_steerer, read_toml};
use crate::sources::SourcedRecord;

#[derive(Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct RiderFitFile {
    survey_session: SurveySessionRecord,
    grip_oval: GripOvalRecord,
    trials: Vec<TrialRecord>,
}

#[derive(Clone, Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct SurveySessionRecord {
    date: String,
    frame_id: String,
    size: String,
    seatpost_id: String,
    wheel_radius_mm: SourcedRecord,
    static_brp_mm: [f64; 2],
    static_grip_mm: [f64; 2],
    static_clamp_to_grip_dx_mm: SourcedRecord,
    static_clamp_to_grip_dy_mm: SourcedRecord,
    handlebar_id: String,
    handlebar_name: String,
    lower_cup: LowerCupRecord,
    fork: SurveyForkRecord,
    sigma_mm: SigmaRecord,
    #[allow(dead_code)]
    provenance: String,
}

#[derive(Clone, Debug, Deserialize)]
#[serde(tag = "kind", rename_all = "snake_case", deny_unknown_fields)]
enum SurveyForkRecord {
    Rigid {
        static_a2c_mm: SourcedRecord,
        rake_mm: SourcedRecord,
        steerer: String,
    },
    Suspension {
        static_a2c_mm: SourcedRecord,
        rake_mm: SourcedRecord,
        travel_mm: SourcedRecord,
        seated_sag_mm: Option<SourcedRecord>,
        sag_pct: Option<SourcedRecord>,
        steerer: String,
    },
}

#[derive(Clone, Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct SigmaRecord {
    brp_x: f64,
    brp_y: f64,
    grip_x: f64,
    grip_y: f64,
}

#[derive(Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct GripOvalRecord {
    semi_minor_mm: f64,
    semi_major_mm: f64,
    major_axis_heading_deg: f64,
    #[allow(dead_code)]
    provenance: String,
}

#[derive(Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct TrialRecord {
    label: String,
    brp_angle_delta_deg: f64,
    status: String,
    notes: String,
    #[allow(dead_code)]
    provenance: String,
}

#[derive(Clone, Debug)]
pub struct RiderTrial {
    pub label: String,
    pub brp_angle_delta: Deg,
    pub status: String,
    pub notes: String,
}

#[derive(Copy, Clone, Debug)]
pub struct FitUncertainty {
    pub brp_x: Mm,
    pub brp_y: Mm,
    pub grip_x: Mm,
    pub grip_y: Mm,
}

#[derive(Clone, Debug)]
pub struct RiderFit {
    survey: SurveySessionRecord,
    pub grip_oval: GripOval,
    pub trials: Vec<RiderTrial>,
}

#[derive(Clone, Debug)]
pub struct ResolvedSurveySession {
    pub date: String,
    pub static_brp: Point<StaticWorld>,
    pub static_grip: Point<StaticWorld>,
    pub dynamic_brp: Point<DynamicWorld>,
    pub dynamic_grip: Point<DynamicWorld>,
    pub dynamic_clamp_to_grip: Vector<DynamicWorld>,
    pub handlebar_id: String,
    pub handlebar_name: String,
    pub handlebar: Handlebar,
    pub lower_cup: LowerCup,
    pub frame_pitch_delta: Deg,
    pub uncertainty: FitUncertainty,
    pub coupled_anchor: FitTarget,
}

impl RiderFit {
    pub fn load_file(path: &Path) -> Result<Self, DataError> {
        let parsed: RiderFitFile = read_toml(path)?;
        let grip_oval = GripOval {
            semi_minor: Mm::try_new(parsed.grip_oval.semi_minor_mm)?,
            semi_major: Mm::try_new(parsed.grip_oval.semi_major_mm)?,
            major_axis_heading: Heading::new(Deg::try_new(
                parsed.grip_oval.major_axis_heading_deg,
            )?),
        };
        let trials = parsed
            .trials
            .into_iter()
            .map(|t| {
                Ok(RiderTrial {
                    label: t.label,
                    brp_angle_delta: Deg::try_new(t.brp_angle_delta_deg)?,
                    status: t.status,
                    notes: t.notes,
                })
            })
            .collect::<Result<Vec<_>, DataError>>()?;
        Ok(Self {
            survey: parsed.survey_session,
            grip_oval,
            trials,
        })
    }

    pub fn resolve_survey_session(
        &self,
        catalog: &Catalog,
    ) -> Result<ResolvedSurveySession, DataError> {
        let s = &self.survey;
        let frame = catalog.frame(&s.frame_id, &s.size)?;
        let seatpost = catalog.seatpost(&s.seatpost_id)?;
        let v = |field: &str, r: &SourcedRecord| -> Result<f64, DataError> {
            Ok(catalog
                .sources
                .resolve(&format!("survey session {} {field}", s.date), r)?
                .value)
        };
        let sourced = |field: &str, r: &SourcedRecord| {
            catalog
                .sources
                .resolve(&format!("survey session {} {field}", s.date), r)
        };
        let cup = LowerCup::from_spec(LowerCupSpec::new(
            parse_cup_standard(&s.lower_cup.standard)?,
            sourced("lower_cup stack_mm", &s.lower_cup.stack_mm)?.try_map(Mm::try_new)?,
        )?);
        let fork_spec = match &s.fork {
            SurveyForkRecord::Rigid {
                static_a2c_mm,
                rake_mm,
                steerer,
                ..
            } => ForkSpec::rigid(
                sourced("fork static_a2c_mm", static_a2c_mm)?.try_map(Mm::try_new)?,
                sourced("fork rake_mm", rake_mm)?.try_map(Mm::try_new)?,
                parse_steerer(steerer)?,
            )?,
            SurveyForkRecord::Suspension {
                static_a2c_mm,
                rake_mm,
                travel_mm,
                seated_sag_mm,
                sag_pct,
                steerer,
                ..
            } => {
                let travel = sourced("fork travel_mm", travel_mm)?;
                let pct = match (seated_sag_mm, sag_pct) {
                    // TODO: this percentage depends on both the sag reading and the
                    // travel, but `map` keeps only the reading's provenance and source,
                    // so a measured sag over published travel is labelled measured and
                    // cites the reading alone. Decide how a value computed from two
                    // inputs records its sources in the provenance review
                    // (docs/V2_CHARTER.md, section 6J).
                    (Some(mm), None) => {
                        sourced("fork seated_sag_mm", mm)?.map(|mm| mm / travel.value * 100.0)
                    }
                    (None, Some(pct)) => sourced("fork sag_pct", pct)?,
                    _ => {
                        return Err(DataError::Schema(
                            "survey fork must specify either seated_sag_mm or sag_pct".into(),
                        ));
                    }
                };
                ForkSpec::suspension(
                    sourced("fork static_a2c_mm", static_a2c_mm)?.try_map(Mm::try_new)?,
                    sourced("fork rake_mm", rake_mm)?.try_map(Mm::try_new)?,
                    travel.try_map(Mm::try_new)?,
                    pct.try_map(SagPct::new)?,
                    parse_steerer(steerer)?,
                )?
            }
        };
        let fork = Fork::from_spec(fork_spec);

        let frameset = Frameset::mate(
            frame,
            cup,
            catalog.defaults.upper_stack,
            catalog.defaults.max_spacers,
            fork,
            Mm::try_new(v("wheel_radius_mm", &s.wheel_radius_mm)?)?,
        )?;
        let transfer = StaticTransfer::new(&frameset, seatpost);

        let static_brp = Point::<StaticWorld>::new(
            Mm::try_new(s.static_brp_mm[0])?,
            Mm::try_new(s.static_brp_mm[1])?,
        );
        let static_grip = Point::<StaticWorld>::new(
            Mm::try_new(s.static_grip_mm[0])?,
            Mm::try_new(s.static_grip_mm[1])?,
        );
        let dx = sourced("static_clamp_to_grip_dx_mm", &s.static_clamp_to_grip_dx_mm)?;
        let dy = sourced("static_clamp_to_grip_dy_mm", &s.static_clamp_to_grip_dy_mm)?;
        let static_clamp_to_grip =
            Vector::<StaticWorld>::new(Mm::try_new(dx.value)?, Mm::try_new(dy.value)?);

        let dynamic_brp = transfer.saddle_point(static_brp);
        let dynamic_grip = transfer.frame_point(static_grip);
        let dynamic_clamp_to_grip = transfer.frame_vector(static_clamp_to_grip);
        // Rotated into the seated pose, so derived, citing the survey.
        // TODO: the schema gives dx and dy their own provenance and source, but only
        // dx's source is kept, so a cited dy is lost when dx is uncited. Decide how a
        // value computed from two inputs records its sources in the provenance
        // review (docs/V2_CHARTER.md, section 6J).
        let handlebar = Handlebar::from_spec(HandlebarSpec::from_dynamic_vector(Sourced::new(
            dynamic_clamp_to_grip,
            Provenance::Derived,
            dx.source,
        ))?);
        let coupled_anchor = FitTarget::coupled_from_points(dynamic_brp, dynamic_grip)?;

        Ok(ResolvedSurveySession {
            date: s.date.clone(),
            static_brp,
            static_grip,
            dynamic_brp,
            dynamic_grip,
            dynamic_clamp_to_grip,
            handlebar_id: s.handlebar_id.clone(),
            handlebar_name: s.handlebar_name.clone(),
            handlebar,
            lower_cup: cup,
            frame_pitch_delta: transfer.frame_pitch_delta(),
            uncertainty: FitUncertainty {
                brp_x: Mm::try_new(s.sigma_mm.brp_x)?,
                brp_y: Mm::try_new(s.sigma_mm.brp_y)?,
                grip_x: Mm::try_new(s.sigma_mm.grip_x)?,
                grip_y: Mm::try_new(s.sigma_mm.grip_y)?,
            },
            coupled_anchor,
        })
    }
}
