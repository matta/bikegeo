#![expect(
    missing_docs,
    clippy::missing_errors_doc,
    reason = "not yet documented"
)]

use std::path::Path;

use bike::{
    BikeError, BikeLoad, BottomBracketSpec, Configuration, Connection, FeatureAttachment,
    FeatureName, FitFrame, JointValue, Load, PartLink, PlacedPoint, PlacedVector, WheelSpec,
    bottom_bracket_features, build_bike_tree, fit_frame, fork_crown_features, fork_features,
    fork_lowers_features, frame_features, lower_cup_features, place_on_ground,
    seatpost_cradle_features, seatpost_features, seatpost_shaft_features, transfer,
    transfer_vector, wheel_features,
};
use bike::{Deg, LoadState, Mm, SagPct};
use bike::{FitTarget, TargetEllipse};
use bike::{ForkSpec, Handlebar, HandlebarSpec, LowerCup, LowerCupSpec};
use bike::{Heading, Point, Vector, World};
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
    pub grip_oval: TargetEllipse,
    pub trials: Vec<RiderTrial>,
}

#[derive(Clone, Debug)]
pub struct ResolvedSurveySession {
    pub date: String,
    pub static_brp: PlacedPoint,
    pub static_grip: PlacedPoint,
    pub dynamic_brp: PlacedPoint,
    pub dynamic_grip: PlacedPoint,
    pub dynamic_clamp_to_grip: PlacedVector,
    pub handlebar_id: String,
    pub handlebar_name: String,
    pub handlebar: Handlebar,
    pub lower_cup: LowerCup,
    pub frame_pitch_delta: Deg,
    pub uncertainty: FitUncertainty,
    pub fit_frame: FitFrame,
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
        let grip_oval = TargetEllipse {
            semi_minor: Mm::try_new(parsed.grip_oval.semi_minor_mm)?,
            semi_major: Mm::try_new(parsed.grip_oval.semi_major_mm)?,
            major_axis_heading: Heading::new(Deg::try_new(
                parsed.grip_oval.major_axis_heading_deg,
            )?),
        };
        grip_oval.validate()?;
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
        let (fork_spec, fork_sag) = match &s.fork {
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
                (
                    ForkSpec::rigid(
                        Mm::try_new(resolve("fork.static_a2c_mm", fork_src, static_a2c_mm)?)?,
                        Mm::try_new(resolve("fork.rake_mm", fork_src, rake_mm)?)?,
                        parse_steerer(steerer)?,
                    )?,
                    None,
                )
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
                (
                    ForkSpec::suspension(
                        Mm::try_new(static_a2c)?,
                        Mm::try_new(rake)?,
                        Mm::try_new(travel)?,
                        parse_steerer(steerer)?,
                    )?,
                    Some(SagPct::new(pct)?),
                )
            }
        };
        let wheel_radius =
            Mm::try_new(resolve("wheel_radius_mm", default_src, &s.wheel_radius_mm)?)?;
        let wheel_f = wheel_features(&WheelSpec::new(wheel_radius)?);

        let attach = |link: &str, feature| FeatureAttachment {
            link: link.into(),
            feature,
        };
        let connect = |name: &str, parent, child| Connection::new(name, parent, child);

        let mut links = vec![
            PartLink::new("frame", frame_features(&frame.spec()))?,
            PartLink::new(
                "bottom_bracket",
                bottom_bracket_features(&BottomBracketSpec::concentric()),
            )?,
            PartLink::new("lower_cup", lower_cup_features(&cup.spec()))?,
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

        if let Some(fork_sag) = fork_spec.sag_distance(fork_sag)? {
            links.push(PartLink::new(
                "fork_crown",
                fork_crown_features(&fork_spec)?,
            )?);
            links.push(PartLink::new(
                "fork_lowers",
                fork_lowers_features(&fork_spec)?,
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
            dynamic_load_entries.push(("fork_sag".into(), JointValue::Distance(fork_sag)));
        } else {
            links.push(PartLink::new("fork", fork_features(&fork_spec))?);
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

        let saddle_link = if let Some(post_sag) = seatpost.spec().sag_distance() {
            links.push(PartLink::new(
                "seatpost_shaft",
                seatpost_shaft_features(&seatpost.spec())?,
            )?);
            links.push(PartLink::new(
                "seatpost_cradle",
                seatpost_cradle_features(&seatpost.spec())?,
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
                seatpost_features(&seatpost.spec()),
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

        let static_brp = PlacedPoint::new(
            Point::<World>::new(
                Mm::try_new(s.static_brp_mm[0])?,
                Mm::try_new(s.static_brp_mm[1])?,
            ),
            LoadState::Static,
        );
        let static_grip = PlacedPoint::new(
            Point::<World>::new(
                Mm::try_new(s.static_grip_mm[0])?,
                Mm::try_new(s.static_grip_mm[1])?,
            ),
            LoadState::Static,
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
        let static_clamp_to_grip = PlacedVector::new(
            Vector::<World>::new(Mm::try_new(dx)?, Mm::try_new(dy)?),
            LoadState::Static,
        );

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
        let frame_pitch_delta = dynamic_pitch.checked_sub(static_pitch)?;
        let handlebar =
            Handlebar::from_spec(HandlebarSpec::from_placed_vector(dynamic_clamp_to_grip)?);
        let fit_frame = fit_frame(&dynamic_placement)?;
        let coupled_anchor = FitTarget::coupled_from_points(fit_frame, dynamic_brp, dynamic_grip)?;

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
            frame_pitch_delta,
            uncertainty: FitUncertainty {
                brp_x: Mm::try_new(s.sigma_mm.brp_x)?,
                brp_y: Mm::try_new(s.sigma_mm.brp_y)?,
                grip_x: Mm::try_new(s.sigma_mm.grip_x)?,
                grip_y: Mm::try_new(s.sigma_mm.grip_y)?,
            },
            fit_frame,
            coupled_anchor,
            provenance,
        })
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::catalog::CatalogSeatpost;
    use bike::Seatpost;

    fn test_data_dir() -> std::path::PathBuf {
        Path::new(env!("CARGO_MANIFEST_DIR")).join("../../data")
    }

    fn rigid_fork_record(base: &SurveyForkRecord) -> SurveyForkRecord {
        match base {
            SurveyForkRecord::Suspension {
                source,
                static_a2c_mm,
                rake_mm,
                steerer,
                ..
            }
            | SurveyForkRecord::Rigid {
                source,
                static_a2c_mm,
                rake_mm,
                steerer,
            } => SurveyForkRecord::Rigid {
                source: source.clone(),
                static_a2c_mm: static_a2c_mm.clone(),
                rake_mm: rake_mm.clone(),
                steerer: steerer.clone(),
            },
        }
    }

    #[test]
    fn resolve_survey_session_handles_rigid_fork_and_rigid_seatpost_branches() {
        let data_dir = test_data_dir();
        let mut catalog = Catalog::load_dir(&data_dir).unwrap();
        let base_fit = RiderFit::load_file(&data_dir.join("rider_fit.toml")).unwrap();

        let rigid_post = Seatpost::rigid(
            Mm::from_const(380.0),
            Mm::from_const(100.0),
            Mm::from_const(280.0),
            Mm::from_const(20.0),
            Mm::from_const(44.0),
        )
        .unwrap();
        catalog.seatposts.insert(
            "rigid_test_post".into(),
            CatalogSeatpost {
                id: "rigid_test_post".into(),
                name: "Rigid test seatpost".into(),
                seatpost: rigid_post,
                provenance: Vec::new(),
            },
        );

        let rigid_fork = rigid_fork_record(&base_fit.survey.fork);

        // 1. Rigid fork + rigid seatpost: zero passive joints -> zero pitch delta and unchanged coords.
        let mut all_rigid_fit = base_fit.clone();
        all_rigid_fit.survey.fork = rigid_fork.clone();
        all_rigid_fit.survey.seatpost_id = "rigid_test_post".into();
        let all_rigid = all_rigid_fit.resolve_survey_session(&catalog).unwrap();
        assert!(all_rigid.frame_pitch_delta.value().abs() < 1e-12);
        assert_eq!(all_rigid.dynamic_brp.load_state(), LoadState::Dynamic);
        assert_eq!(all_rigid.dynamic_grip.load_state(), LoadState::Dynamic);
        assert_eq!(
            all_rigid.dynamic_clamp_to_grip.load_state(),
            LoadState::Dynamic
        );
        assert!(
            all_rigid
                .dynamic_brp
                .point()
                .distance_to(all_rigid.static_brp.point())
                .value()
                < 1e-9
        );
        assert!(
            all_rigid
                .dynamic_grip
                .point()
                .distance_to(all_rigid.static_grip.point())
                .value()
                < 1e-9
        );

        // 2. Rigid fork + linkage seatpost: zero pitch delta, grip stays fixed, BRP moves by post sag.
        let mut rigid_fork_fit = base_fit.clone();
        rigid_fork_fit.survey.fork = rigid_fork;
        let rigid_fork_session = rigid_fork_fit.resolve_survey_session(&catalog).unwrap();
        assert!(rigid_fork_session.frame_pitch_delta.value().abs() < 1e-12);
        assert!(
            rigid_fork_session
                .dynamic_grip
                .point()
                .distance_to(rigid_fork_session.static_grip.point())
                .value()
                < 1e-9
        );
        let linkage_sag = catalog
            .seatpost(&base_fit.survey.seatpost_id)
            .unwrap()
            .spec()
            .sag_distance()
            .unwrap();
        let brp_shift = rigid_fork_session
            .dynamic_brp
            .point()
            .distance_to(rigid_fork_session.static_brp.point());
        assert!((brp_shift.value() - linkage_sag.value()).abs() < 1e-9);

        // 3. Suspension fork + rigid seatpost: non-zero pitch delta, both landmarks rotate rigidly with frame about BB.
        let mut rigid_post_fit = base_fit;
        rigid_post_fit.survey.seatpost_id = "rigid_test_post".into();
        let rigid_post_session = rigid_post_fit.resolve_survey_session(&catalog).unwrap();
        assert!(rigid_post_session.frame_pitch_delta.value().abs() > 0.1);
        let bb = Point::<World>::origin();
        let static_brp_r = bb.distance_to(rigid_post_session.static_brp.point());
        let dyn_brp_r = bb.distance_to(rigid_post_session.dynamic_brp.point());
        assert!((static_brp_r.value() - dyn_brp_r.value()).abs() < 1e-9);
        let static_grip_r = bb.distance_to(rigid_post_session.static_grip.point());
        let dyn_grip_r = bb.distance_to(rigid_post_session.dynamic_grip.point());
        assert!((static_grip_r.value() - dyn_grip_r.value()).abs() < 1e-9);
        let static_span = rigid_post_session
            .static_brp
            .point()
            .distance_to(rigid_post_session.static_grip.point());
        let dyn_span = rigid_post_session
            .dynamic_brp
            .point()
            .distance_to(rigid_post_session.dynamic_grip.point());
        assert!((static_span.value() - dyn_span.value()).abs() < 1e-9);
    }
}
