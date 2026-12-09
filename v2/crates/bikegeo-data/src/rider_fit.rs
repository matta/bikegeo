#![expect(
    missing_docs,
    clippy::missing_errors_doc,
    reason = "not yet documented"
)]

use std::path::Path;

use bikegeo_core::{Deg, Mm, SagPct};
use bikegeo_core::{DynamicWorld, Heading, Point, StaticWorld, Vector};
use bikegeo_core::{FitTarget, GripOval};
use bikegeo_core::{Fork, ForkSpec, Handlebar, HandlebarSpec, LowerCup, LowerCupSpec};
use bikegeo_core::{Frameset, StaticTransfer};
use serde::Deserialize;

use crate::catalog::Catalog;
use crate::error::DataError;
use crate::parse::{LowerCupRecord, parse_cup_standard, parse_steerer, read_toml};
use crate::sources::{AssumedInput, InputProvenance, ValueRecord};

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
    source: Option<String>,
    wheel_radius_mm: ValueRecord,
    static_brp_mm: [f64; 2],
    static_grip_mm: [f64; 2],
    static_clamp_to_grip_dx_mm: ValueRecord,
    static_clamp_to_grip_dy_mm: ValueRecord,
    handlebar_id: String,
    handlebar_name: String,
    lower_cup: LowerCupRecord,
    fork: SurveyForkRecord,
    sigma_mm: SigmaRecord,
}

#[derive(Clone, Debug, Deserialize)]
#[serde(tag = "kind", rename_all = "snake_case", deny_unknown_fields)]
enum SurveyForkRecord {
    Rigid {
        source: Option<String>,
        static_a2c_mm: ValueRecord,
        rake_mm: ValueRecord,
        steerer: String,
    },
    Suspension {
        source: Option<String>,
        static_a2c_mm: ValueRecord,
        rake_mm: ValueRecord,
        travel_mm: ValueRecord,
        seated_sag_mm: Option<ValueRecord>,
        sag_pct: Option<f64>,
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
}

#[derive(Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct TrialRecord {
    label: String,
    brp_angle_delta_deg: f64,
    status: String,
    notes: String,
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
    pub provenance: Vec<InputProvenance>,
}

impl ResolvedSurveySession {
    /// Lists every unverified (`assumed = true`) physical input in the survey session.
    pub fn assumptions(&self) -> Vec<AssumedInput> {
        self.provenance
            .iter()
            .filter_map(InputProvenance::to_assumed)
            .collect()
    }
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
        let owner = format!("survey session {}", s.date);
        if let Some(src) = &s.source {
            catalog.sources.check_source(&owner, src)?;
        }
        let default_src = s.source.as_deref();
        let frame = catalog.frame(&s.frame_id, &s.size)?;
        let seatpost = catalog.seatpost(&s.seatpost_id)?;

        let mut provenance = Vec::new();
        let mut resolve =
            |field: &str, src: Option<&str>, r: &ValueRecord| -> Result<f64, DataError> {
                let (val, prov) = catalog.sources.resolve(&owner, field, src, r)?;
                provenance.push(prov);
                Ok(val)
            };

        let cup = LowerCup::from_spec(LowerCupSpec::new(
            parse_cup_standard(&s.lower_cup.standard)?,
            Mm::try_new(resolve(
                "lower_cup.stack_mm",
                default_src,
                &s.lower_cup.stack_mm,
            )?)?,
        )?);
        let fork_spec = match &s.fork {
            SurveyForkRecord::Rigid {
                source,
                static_a2c_mm,
                rake_mm,
                steerer,
            } => {
                if let Some(src) = source {
                    catalog
                        .sources
                        .check_source(&format!("{owner} fork"), src)?;
                }
                let fork_src = source.as_deref().or(default_src);
                ForkSpec::rigid(
                    Mm::try_new(resolve("fork.static_a2c_mm", fork_src, static_a2c_mm)?)?,
                    Mm::try_new(resolve("fork.rake_mm", fork_src, rake_mm)?)?,
                    parse_steerer(steerer)?,
                )?
            }
            SurveyForkRecord::Suspension {
                source,
                static_a2c_mm,
                rake_mm,
                travel_mm,
                seated_sag_mm,
                sag_pct,
                steerer,
            } => {
                if let Some(src) = source {
                    catalog
                        .sources
                        .check_source(&format!("{owner} fork"), src)?;
                }
                let fork_src = source.as_deref().or(default_src);
                let static_a2c = resolve("fork.static_a2c_mm", fork_src, static_a2c_mm)?;
                let rake = resolve("fork.rake_mm", fork_src, rake_mm)?;
                let travel = resolve("fork.travel_mm", fork_src, travel_mm)?;
                let pct = match (seated_sag_mm, sag_pct) {
                    (Some(mm), None) => {
                        resolve("fork.seated_sag_mm", fork_src, mm)? / travel * 100.0
                    }
                    (None, Some(pct)) => *pct,
                    _ => {
                        return Err(DataError::Schema(
                            "survey fork must specify either seated_sag_mm or sag_pct".into(),
                        ));
                    }
                };
                ForkSpec::suspension(
                    Mm::try_new(static_a2c)?,
                    Mm::try_new(rake)?,
                    Mm::try_new(travel)?,
                    SagPct::new(pct)?,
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
            Mm::try_new(resolve("wheel_radius_mm", default_src, &s.wheel_radius_mm)?)?,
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
        let dx = resolve(
            "static_clamp_to_grip_dx_mm",
            default_src,
            &s.static_clamp_to_grip_dx_mm,
        )?;
        let dy = resolve(
            "static_clamp_to_grip_dy_mm",
            default_src,
            &s.static_clamp_to_grip_dy_mm,
        )?;
        let static_clamp_to_grip = Vector::<StaticWorld>::new(Mm::try_new(dx)?, Mm::try_new(dy)?);

        let dynamic_brp = transfer.saddle_point(static_brp);
        let dynamic_grip = transfer.frame_point(static_grip);
        // Rotated into the seated pose so the handlebar spec holds its dynamic vector.
        let dynamic_clamp_to_grip = transfer.frame_vector(static_clamp_to_grip);
        let handlebar =
            Handlebar::from_spec(HandlebarSpec::from_dynamic_vector(dynamic_clamp_to_grip)?);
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
            provenance,
        })
    }
}
