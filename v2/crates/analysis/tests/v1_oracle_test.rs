//! Checks that v2 reproduces the v1 results recorded in `tests/oracle.json`.

use std::path::Path;

use serde::Deserialize;

use analysis::{FIT_OVAL_TOLERANCE, GripOval, count_passing_hands_in_v1_neighborhood};
use bike::{
    BikeError, BikeLoad, BikeParts, BottomBracketSpec, BrpArcReach, BrpParallelogram, BrpPosture,
    CockpitReach, Configuration, Deg, FeatureKind, FeatureName, FitGoals, FitOutcome, FitSetup,
    FitTarget, Fork, GroundPlacement, HandRelation, Heading, IncompatibleParts, JointValue,
    KinematicsError, LoadState, LowerBore, LowerCup, LowerCupStandard, Mm, PlacedPoint, Point,
    SagPct, Steerer, StemSpec, Tree, World, assemble_bike, check_shis, fit, fit_frame,
    handling_metrics, place_on_ground,
};
use data::{Catalog, load_data_dir};

#[derive(Debug, Deserialize)]
struct OracleRoot {
    fenrir_session: OracleFenrirSession,
    forward_builds: Vec<OracleBuild>,
    coverage_snapshots: Vec<OracleCoverageRow>,
}

#[derive(Debug, Deserialize)]
struct OracleCoverageRow {
    frame_id: String,
    size: String,
    fork_id: String,
    brp_reach: OracleBrpReach,
    landmarks: Vec<OracleLandmark>,
    handling: OracleHandling,
}

#[derive(Debug, Deserialize)]
struct OracleBrpReach {
    in_range: bool,
    min_effective_seat_angle_deg: f64,
    max_effective_seat_angle_deg: f64,
    brp_height_miss_mm: f64,
}

#[derive(Debug, Deserialize)]
struct OracleLandmark {
    angle_delta_deg: f64,
    miss_deg: f64,
    hands_passing: usize,
}

#[derive(Debug, Deserialize)]
struct OracleHandling {
    trail_mm: f64,
    bb_drop_mm: f64,
    rear_center_mm: f64,
    wheelbase_mm: f64,
}

#[derive(Debug, Deserialize)]
struct OraclePt {
    x: f64,
    y: f64,
}

#[derive(Debug, Deserialize)]
struct OracleVec {
    dx: f64,
    dy: f64,
}

#[derive(Debug, Deserialize)]
struct OraclePolar {
    height_mm: f64,
    heading_deg: f64,
    effective_seat_angle_deg: f64,
}

#[derive(Debug, Deserialize)]
struct OracleFenrirSession {
    static_brp: OraclePt,
    static_grip: OraclePt,
    dynamic_brp: OraclePt,
    dynamic_grip: OraclePt,
    dynamic_brp_polar: OraclePolar,
    dynamic_clamp_to_grip: OracleVec,
    frame_pitch_delta_deg: f64,
    default_brp_rounded: OraclePt,
    default_grip_rounded: OraclePt,
}

#[derive(Debug, Deserialize)]
struct OracleBuild {
    name: String,
    frame_id: String,
    size: String,
    fork_id: String,
    post_id: String,
    insertion_mm: f64,
    rail_offset_mm: f64,
    spacers_mm: f64,
    stem_length_mm: f64,
    stem_angle_deg: f64,
    #[serde(rename = "static")]
    static_place: OraclePlacement,
    dynamic: OraclePlacement,
}

#[derive(Debug, Deserialize)]
struct OraclePlacement {
    pitch_deg: f64,
    leveled_hta_deg: f64,
    leveled_sta_deg: f64,
    wheelbase_mm: f64,
    trail_mm: f64,
    rear_center_mm: f64,
    leveled_bb_drop_mm: f64,
    leveled_reach_mm: f64,
    leveled_stack_mm: f64,
    ett_mm: f64,
    brp_height_mm: f64,
    brp_to_grip_dist_mm: f64,
    rear_axle: OraclePt,
    front_axle: OraclePt,
    seat_tube_top: OraclePt,
    head_tube_top: OraclePt,
    head_tube_bottom: OraclePt,
    lower_cup_bottom: OraclePt,
    shaft_top: OraclePt,
    rail_pivot: OraclePt,
    rail_center: OraclePt,
    brp: OraclePt,
    sit_bones: OraclePt,
    bar_clamp: OraclePt,
    hand_grip: OraclePt,
}

fn assert_close(label: &str, got: f64, want: f64) {
    let diff = (got - want).abs();
    assert!(
        diff <= 1e-5,
        "{label}: got {got}, want {want} (diff {diff})"
    );
}

fn assert_pt_close(label: &str, got: Point<World>, want: &OraclePt) {
    assert_close(&format!("{label}.x"), got.x().value(), want.x);
    assert_close(&format!("{label}.y"), got.y().value(), want.y);
}

fn assert_placement_close(
    label: &str,
    placed: &GroundPlacement,
    post_total_length: Mm,
    is_linkage_post: bool,
    is_suspension_fork: bool,
    want: &OraclePlacement,
) {
    let metrics = handling_metrics(placed).unwrap();
    let fork_link = if is_suspension_fork {
        "fork_lowers"
    } else {
        "fork"
    };
    let shaft_link = if is_linkage_post {
        "seatpost_shaft"
    } else {
        "seatpost"
    };
    let cradle_link = if is_linkage_post {
        "seatpost_cradle"
    } else {
        "seatpost"
    };

    let bb = placed
        .feature_point("frame", FeatureName::BbShell)
        .unwrap()
        .point();
    let rear_axle = placed
        .feature_point("frame", FeatureName::RearAxle)
        .unwrap()
        .point();
    let front_axle = placed
        .feature_point(fork_link, FeatureName::FrontAxle)
        .unwrap()
        .point();
    let seat_tube_top = placed
        .feature_point("frame", FeatureName::Collar)
        .unwrap()
        .point();
    let head_tube_top = placed
        .feature_point("frame", FeatureName::HeadTubeTop)
        .unwrap()
        .point();
    let head_tube_bottom = placed
        .feature_point("frame", FeatureName::HeadTubeBottom)
        .unwrap()
        .point();
    let lower_cup_bottom = placed
        .feature_point("lower_cup", FeatureName::LowerCupCrownRaceSeat)
        .unwrap()
        .point();
    let shaft_top = placed
        .link_in_world(shaft_link)
        .unwrap()
        .apply_point(Point::new(Mm::ZERO, post_total_length));
    let rail_pivot = placed
        .feature_point(cradle_link, FeatureName::SeatpostCradle)
        .unwrap()
        .point();
    let rail_center = placed
        .feature_point("saddle", FeatureName::SaddleRails)
        .unwrap()
        .point();
    let brp = placed
        .feature_point("saddle", FeatureName::Brp)
        .unwrap()
        .point();
    let sit_bones = placed
        .feature_point("saddle", FeatureName::SitBones)
        .unwrap()
        .point();
    let bar_clamp = placed
        .feature_point("stem", FeatureName::BarClamp)
        .unwrap()
        .point();
    let hand_grip = placed
        .feature_point("handlebar", FeatureName::HandGrip)
        .unwrap()
        .point();

    assert_close(
        &format!("{label}.pitch_deg"),
        metrics.pitch.value(),
        want.pitch_deg,
    );
    assert_close(
        &format!("{label}.leveled_hta_deg"),
        metrics.leveled_hta.value(),
        want.leveled_hta_deg,
    );
    assert_close(
        &format!("{label}.leveled_sta_deg"),
        metrics.leveled_sta.value(),
        want.leveled_sta_deg,
    );
    assert_close(
        &format!("{label}.wheelbase_mm"),
        metrics.wheelbase.value(),
        want.wheelbase_mm,
    );
    assert_close(
        &format!("{label}.trail_mm"),
        metrics.trail.value(),
        want.trail_mm,
    );
    assert_close(
        &format!("{label}.rear_center_mm"),
        metrics.rear_center.value(),
        want.rear_center_mm,
    );
    assert_close(
        &format!("{label}.leveled_bb_drop_mm"),
        metrics.leveled_bb_drop.value(),
        want.leveled_bb_drop_mm,
    );
    assert_close(
        &format!("{label}.leveled_reach_mm"),
        metrics.leveled_reach.value(),
        want.leveled_reach_mm,
    );
    assert_close(
        &format!("{label}.leveled_stack_mm"),
        metrics.leveled_stack.value(),
        want.leveled_stack_mm,
    );
    assert_close(&format!("{label}.ett_mm"), metrics.ett.value(), want.ett_mm);
    assert_close(
        &format!("{label}.brp_height_mm"),
        bb.distance_to(brp).value(),
        want.brp_height_mm,
    );
    assert_close(
        &format!("{label}.brp_to_grip_dist_mm"),
        brp.distance_to(hand_grip).value(),
        want.brp_to_grip_dist_mm,
    );

    assert_pt_close(&format!("{label}.rear_axle"), rear_axle, &want.rear_axle);
    assert_pt_close(&format!("{label}.front_axle"), front_axle, &want.front_axle);
    assert_pt_close(
        &format!("{label}.seat_tube_top"),
        seat_tube_top,
        &want.seat_tube_top,
    );
    assert_pt_close(
        &format!("{label}.head_tube_top"),
        head_tube_top,
        &want.head_tube_top,
    );
    assert_pt_close(
        &format!("{label}.head_tube_bottom"),
        head_tube_bottom,
        &want.head_tube_bottom,
    );
    assert_pt_close(
        &format!("{label}.lower_cup_bottom"),
        lower_cup_bottom,
        &want.lower_cup_bottom,
    );
    assert_pt_close(&format!("{label}.shaft_top"), shaft_top, &want.shaft_top);
    assert_pt_close(&format!("{label}.rail_pivot"), rail_pivot, &want.rail_pivot);
    assert_pt_close(
        &format!("{label}.rail_center"),
        rail_center,
        &want.rail_center,
    );
    assert_pt_close(&format!("{label}.brp"), brp, &want.brp);
    assert_pt_close(&format!("{label}.sit_bones"), sit_bones, &want.sit_bones);
    assert_pt_close(&format!("{label}.bar_clamp"), bar_clamp, &want.bar_clamp);
    assert_pt_close(&format!("{label}.hand_grip"), hand_grip, &want.hand_grip);
}

fn solve_clamped_configuration(
    tree: &Tree<FeatureKind>,
    dynamic_load: &BikeLoad,
    insertion: Mm,
    rail_offset: Mm,
    spacers: Mm,
    rail_pitch: Deg,
) -> Configuration {
    let zero_cfg = Configuration::new(vec![
        ("seat_insertion".into(), JointValue::Distance(insertion)),
        ("saddle_tilt".into(), JointValue::Angle(Deg::ZERO)),
        ("rail_offset".into(), JointValue::Distance(rail_offset)),
        ("stem_spacers".into(), JointValue::Distance(spacers)),
        ("bar_clamp".into(), JointValue::Angle(Deg::ZERO)),
    ])
    .unwrap();
    let zero_dyn = place_on_ground(tree, &zero_cfg, dynamic_load).unwrap();
    let zero_rails = zero_dyn
        .feature_pose("saddle", FeatureName::SaddleRails)
        .unwrap();
    let zero_grip = zero_dyn
        .feature_pose("handlebar", FeatureName::HandGrip)
        .unwrap();
    let saddle_tilt = (Heading::new(rail_pitch) - zero_rails.heading()).wrapped();
    let bar_clamp = (Heading::new(Deg::ZERO) - zero_grip.heading()).wrapped();
    Configuration::new(vec![
        ("seat_insertion".into(), JointValue::Distance(insertion)),
        ("saddle_tilt".into(), JointValue::Angle(saddle_tilt)),
        ("rail_offset".into(), JointValue::Distance(rail_offset)),
        ("stem_spacers".into(), JointValue::Distance(spacers)),
        ("bar_clamp".into(), JointValue::Angle(bar_clamp)),
    ])
    .unwrap()
}

fn legacy_oracle_fork(legacy_id: &str) -> (&str, Option<SagPct>) {
    match legacy_id {
        "sid_d1_110_sag15" => ("rockshox-sid-d1-110", Some(SagPct::new(15.0).unwrap())),
        "sid_d1_110_sag20" => ("rockshox-sid-d1-110", Some(SagPct::new(20.0).unwrap())),
        "sid_d1_100_sag15" => ("rockshox-sid-d1-100", Some(SagPct::new(15.0).unwrap())),
        other => (other, None),
    }
}

#[derive(Clone, Debug)]
struct CockpitOption {
    stem: StemSpec,
    tree: Tree<FeatureKind>,
    dynamic_load: BikeLoad,
}

impl CockpitOption {
    fn assemble(
        parts: &BikeParts,
        fork_sag: Option<SagPct>,
        max_spacers: Mm,
    ) -> Result<Self, BikeError> {
        let assembled = assemble_bike(parts, fork_sag, max_spacers)?;
        Ok(Self {
            stem: parts.stem,
            tree: assembled.tree,
            dynamic_load: assembled.dynamic_load,
        })
    }

    const fn stem(&self) -> StemSpec {
        self.stem
    }

    const fn tree(&self) -> &Tree<FeatureKind> {
        &self.tree
    }

    const fn dynamic_load(&self) -> &BikeLoad {
        &self.dynamic_load
    }
}

#[derive(Clone, Debug)]
struct CockpitCandidate {
    stem: StemSpec,
    grip_oval_r: f64,
    setup: FitSetup,
}

#[derive(Clone, Debug)]
enum CockpitFitFamily {
    Reachable { candidates: Vec<CockpitCandidate> },
    BrpHeightOutOfRange { miss: Mm },
    RearLimit { angle_miss: Deg },
    HandsOutOfRange { candidates: Vec<CockpitCandidate> },
}

fn evaluate_cockpit_options(
    options: &[CockpitOption],
    goals: &FitGoals,
    grip_oval: &GripOval,
) -> Result<CockpitFitFamily, BikeError> {
    let mut reachable = Vec::new();
    let mut hands_out = Vec::new();
    let mut best_angle_miss: Option<Deg> = None;
    let mut best_height_miss: Option<Mm> = None;

    for option in options {
        match fit(option.tree(), option.dynamic_load(), goals)? {
            FitOutcome::Reachable { setups } => {
                for setup in setups {
                    let grip_oval_r = grip_oval.normalized_error(setup.measurements.grip_error)?;
                    let candidate = CockpitCandidate {
                        stem: option.stem(),
                        grip_oval_r,
                        setup,
                    };
                    if grip_oval_r <= 1.0 + FIT_OVAL_TOLERANCE {
                        reachable.push(candidate);
                    } else {
                        hands_out.push(candidate);
                    }
                }
            }
            FitOutcome::RearLimit { angle_miss, .. } => {
                if best_angle_miss.is_none_or(|b| angle_miss.value().abs() < b.value().abs()) {
                    best_angle_miss = Some(angle_miss);
                }
            }
            FitOutcome::BrpHeightOutOfRange { miss, .. } => {
                if best_height_miss.is_none_or(|b| miss.value().abs() < b.value().abs()) {
                    best_height_miss = Some(miss);
                }
            }
        }
    }

    if !reachable.is_empty() {
        return Ok(CockpitFitFamily::Reachable {
            candidates: reachable,
        });
    }
    if !hands_out.is_empty() {
        return Ok(CockpitFitFamily::HandsOutOfRange {
            candidates: hands_out,
        });
    }
    if let Some(angle_miss) = best_angle_miss {
        return Ok(CockpitFitFamily::RearLimit { angle_miss });
    }
    Ok(CockpitFitFamily::BrpHeightOutOfRange {
        miss: best_height_miss.expect("at least one cockpit option"),
    })
}

fn pick_closest_grip(candidates: &[CockpitCandidate]) -> Option<&CockpitCandidate> {
    candidates
        .iter()
        .min_by(|a, b| a.grip_oval_r.total_cmp(&b.grip_oval_r))
}

fn build_cockpit_options(
    catalog: &Catalog,
    frame_id: &str,
    size: &str,
    fork_id: &str,
    fork_sag: Option<SagPct>,
    post: bike::Seatpost,
    handlebar: bike::Handlebar,
) -> Vec<CockpitOption> {
    let (_, frame_size) = catalog.frame_size(frame_id, size).unwrap();
    let lower_cup = catalog.lower_cup("generic-ec44-12").unwrap().spec();
    let upper_headset = catalog.upper_headset("generic-upper-6").unwrap().spec();
    let max_spacers = Mm::from_const(30.0);
    let wheel = catalog.wheel("generic-29-372").unwrap().spec();
    let fork = catalog.fork(fork_id).unwrap();
    let saddle = catalog.saddle("sqlab_610").unwrap();

    catalog
        .stems()
        .iter()
        .map(|stem| {
            CockpitOption::assemble(
                &BikeParts {
                    frame: frame_size.spec(),
                    bottom_bracket: BottomBracketSpec::concentric(),
                    lower_cup,
                    upper_headset,
                    fork: fork.spec(),
                    rear_wheel: wheel,
                    front_wheel: wheel,
                    seatpost: post.spec(),
                    saddle: saddle.spec(),
                    stem: stem.spec(),
                    handlebar: handlebar.spec(),
                },
                fork_sag,
                max_spacers,
            )
            .unwrap()
        })
        .collect()
}

#[test]
fn v1_oracle_parity() {
    let workspace_dir = Path::new(env!("CARGO_MANIFEST_DIR")).join("../..");
    let data_dir = workspace_dir.join("data");
    let (catalog, surveys) = load_data_dir(&data_dir).expect("load catalog and surveys TOML");
    let session = surveys
        .survey("fenrir-2026-11-30")
        .expect("lookup fenrir survey");
    let handlebar = catalog.handlebar("persuader").unwrap().handlebar;
    let saddle = catalog.saddle("sqlab_610").unwrap().saddle;
    let dynamic_rail_pitch = saddle.spec().rail_pitch_for_top_pitch(Deg::ZERO).unwrap();
    let spacer_step = Mm::from_const(1.0);
    let max_spacers = Mm::from_const(30.0);
    let stem_clamp_height = Mm::from_const(40.0);

    let oracle_raw =
        std::fs::read_to_string(workspace_dir.join("tests/oracle.json")).expect("read oracle.json");
    let oracle: OracleRoot = serde_json::from_str(&oracle_raw).expect("parse oracle.json");

    // 1. Survey session parity
    let fs = &oracle.fenrir_session;
    assert_eq!(session.static_brp.load_state(), LoadState::Static);
    assert_eq!(session.static_grip.load_state(), LoadState::Static);
    assert_eq!(session.dynamic_brp.load_state(), LoadState::Dynamic);
    assert_eq!(session.dynamic_grip.load_state(), LoadState::Dynamic);
    assert_eq!(
        session.dynamic_clamp_to_grip.load_state(),
        LoadState::Dynamic
    );
    assert_eq!(
        FitTarget::coupled_from_points(session.fit_frame, session.static_brp, session.dynamic_grip)
            .unwrap_err(),
        BikeError::LoadStateMismatch {
            expected: LoadState::Dynamic,
            actual: LoadState::Static,
        }
    );
    assert_eq!(
        FitTarget::fixed_from_points(session.fit_frame, session.dynamic_brp, session.static_grip)
            .unwrap_err(),
        BikeError::LoadStateMismatch {
            expected: LoadState::Dynamic,
            actual: LoadState::Static,
        }
    );

    assert_pt_close("static_brp", session.static_brp.point(), &fs.static_brp);
    assert_pt_close("static_grip", session.static_grip.point(), &fs.static_grip);
    assert_pt_close("dynamic_brp", session.dynamic_brp.point(), &fs.dynamic_brp);
    assert_pt_close(
        "dynamic_grip",
        session.dynamic_grip.point(),
        &fs.dynamic_grip,
    );
    assert_close(
        "dynamic_clamp_to_grip.dx",
        session.dynamic_clamp_to_grip.vector().dx().value(),
        fs.dynamic_clamp_to_grip.dx,
    );
    assert_close(
        "dynamic_clamp_to_grip.dy",
        session.dynamic_clamp_to_grip.vector().dy().value(),
        fs.dynamic_clamp_to_grip.dy,
    );
    assert_close(
        "frame_pitch_delta_deg",
        session.frame_pitch_delta.value(),
        fs.frame_pitch_delta_deg,
    );

    let polar = BrpPosture::from_point(session.fit_frame, session.dynamic_brp).expect("polar");
    assert_close(
        "polar.height_mm",
        polar.height.value(),
        fs.dynamic_brp_polar.height_mm,
    );
    assert_close(
        "polar.heading_deg",
        polar.brp_angle.to_ccw_heading().value(),
        fs.dynamic_brp_polar.heading_deg,
    );
    assert_close(
        "polar.effective_seat_angle_deg",
        polar.brp_angle.value(),
        fs.dynamic_brp_polar.effective_seat_angle_deg,
    );

    // Check rounded default target agreement and 455/460 trial landmarks.
    assert_close(
        "default_brp_rounded.x",
        (session.dynamic_brp.point().x().value() * 10.0).round() / 10.0,
        fs.default_brp_rounded.x,
    );
    assert_close(
        "default_brp_rounded.y",
        (session.dynamic_brp.point().y().value() * 10.0).round() / 10.0,
        fs.default_brp_rounded.y,
    );
    assert_close(
        "default_grip_rounded.x",
        (session.dynamic_grip.point().x().value() * 10.0).round() / 10.0,
        fs.default_grip_rounded.x,
    );
    assert_close(
        "default_grip_rounded.y",
        (session.dynamic_grip.point().y().value() * 10.0).round() / 10.0,
        fs.default_grip_rounded.y,
    );

    let trial_455 = session.trial("455mm").unwrap();
    let shifted_455 = session
        .coupled_anchor
        .shift_brp_angle(trial_455.brp_angle_delta);
    assert_close(
        "455mm heading",
        shifted_455.brp.brp_angle.to_ccw_heading().value(),
        fs.dynamic_brp_polar.heading_deg - 0.38,
    );

    // 2. Forward placement parity across all 4 builds (Static & Dynamic)
    assert_eq!(oracle.forward_builds.len(), 4);
    let lower_cup = catalog.lower_cup("generic-ec44-12").unwrap().spec();
    let upper_headset = catalog.upper_headset("generic-upper-6").unwrap().spec();
    let wheel = catalog.wheel("generic-29-372").unwrap().spec();
    for ob in &oracle.forward_builds {
        let (_, frame_size) = catalog.frame_size(&ob.frame_id, &ob.size).unwrap();
        let (fork_id, fork_sag) = legacy_oracle_fork(&ob.fork_id);
        let fork = catalog.fork(fork_id).unwrap().fork;
        let post = catalog.seatpost(&ob.post_id).unwrap().seatpost;
        let stem = StemSpec::new(
            stem_clamp_height,
            Mm::try_new(ob.stem_length_mm).unwrap(),
            Deg::try_new(ob.stem_angle_deg).unwrap(),
        )
        .unwrap();
        let assembled = assemble_bike(
            &BikeParts {
                frame: frame_size.spec(),
                bottom_bracket: BottomBracketSpec::concentric(),
                lower_cup,
                upper_headset,
                fork: fork.spec(),
                rear_wheel: wheel,
                front_wheel: wheel,
                seatpost: post.spec(),
                saddle: saddle.spec(),
                stem,
                handlebar: handlebar.spec(),
            },
            fork_sag,
            max_spacers,
        )
        .unwrap();
        // v1 measured rail_offset positive-rearward; v2 measures it positive-forward along +X.
        let cfg = solve_clamped_configuration(
            &assembled.tree,
            &assembled.dynamic_load,
            Mm::try_new(ob.insertion_mm).unwrap(),
            Mm::try_new(-ob.rail_offset_mm).unwrap(),
            Mm::try_new(ob.spacers_mm).unwrap(),
            dynamic_rail_pitch,
        );
        let static_placed = place_on_ground(&assembled.tree, &cfg, &BikeLoad::Static).unwrap();
        let dynamic_placed =
            place_on_ground(&assembled.tree, &cfg, &assembled.dynamic_load).unwrap();

        assert_placement_close(
            &format!("{}.static", ob.name),
            &static_placed,
            post.total_length(),
            post.spec().sag_distance().is_some(),
            fork.spec().travel().is_some(),
            &ob.static_place,
        );
        assert_placement_close(
            &format!("{}.dynamic", ob.name),
            &dynamic_placed,
            post.total_length(),
            post.spec().sag_distance().is_some(),
            fork.spec().travel().is_some(),
            &ob.dynamic,
        );
    }

    // 3. v1 coverage_snapshots parity (using rounded default target, matching v1 query.ParseCoverage)
    assert_eq!(oracle.coverage_snapshots.len(), 7);
    let nominal_brp = PlacedPoint::new(
        Point::<World>::new(
            Mm::try_new(fs.default_brp_rounded.x).unwrap(),
            Mm::try_new(fs.default_brp_rounded.y).unwrap(),
        ),
        LoadState::Dynamic,
    );
    let nominal_grip = PlacedPoint::new(
        Point::<World>::new(
            Mm::try_new(fs.default_grip_rounded.x).unwrap(),
            Mm::try_new(fs.default_grip_rounded.y).unwrap(),
        ),
        LoadState::Dynamic,
    );
    let nominal_target =
        FitTarget::coupled_from_points(session.fit_frame, nominal_brp, nominal_grip).unwrap();
    let (nominal_dist, nominal_elev) = match nominal_target.hands {
        HandRelation::CoupledToBrp {
            distance,
            elevation_angle,
        } => (distance, elevation_angle),
        _ => unreachable!(),
    };
    let stock_post = catalog.seatpost("redshift_shockstop_pro").unwrap().seatpost;
    let grip_oval = GripOval {
        semi_minor: Mm::from_const(10.0),
        semi_major: Mm::from_const(20.0),
        major_axis_heading: Heading::new(Deg::from_const(60.0)),
    };

    for row in &oracle.coverage_snapshots {
        let label = format!("{} {} {}", row.frame_id, row.size, row.fork_id);
        let (fork_id, fork_sag) = legacy_oracle_fork(&row.fork_id);
        let options = build_cockpit_options(
            &catalog,
            &row.frame_id,
            &row.size,
            fork_id,
            fork_sag,
            stock_post,
            handlebar,
        );
        let dynamic_load = options[0].dynamic_load();
        let trees: Vec<Tree<FeatureKind>> = options.iter().map(|opt| opt.tree().clone()).collect();
        let first_cfg = solve_clamped_configuration(
            &trees[0],
            dynamic_load,
            trees[0].slide_limits("seat_insertion").unwrap().0,
            Mm::ZERO,
            Mm::ZERO,
            dynamic_rail_pitch,
        );
        let dyn_placed = place_on_ground(&trees[0], &first_cfg, dynamic_load).unwrap();
        let metrics = handling_metrics(&dyn_placed).unwrap();
        assert_close(
            &format!("{label}.trail_mm"),
            metrics.trail.value(),
            row.handling.trail_mm,
        );
        assert_close(
            &format!("{label}.bb_drop_mm"),
            metrics.leveled_bb_drop.value(),
            row.handling.bb_drop_mm,
        );
        assert_close(
            &format!("{label}.rear_center_mm"),
            metrics.rear_center.value(),
            row.handling.rear_center_mm,
        );
        assert_close(
            &format!("{label}.wheelbase_mm"),
            metrics.wheelbase.value(),
            row.handling.wheelbase_mm,
        );

        let brp_para =
            BrpParallelogram::from_tree(&trees[0], dynamic_load, dynamic_rail_pitch, None).unwrap();
        let cockpit = CockpitReach::from_trees(
            &trees,
            dynamic_load,
            Heading::new(Deg::ZERO),
            None,
            spacer_step,
        )
        .unwrap();

        match brp_para.intersect_height(nominal_target.brp.height) {
            BrpArcReach::InRange {
                min_brp_angle,
                max_brp_angle,
            } => {
                assert!(row.brp_reach.in_range, "{label}: expected height in range");
                assert_close(
                    &format!("{label}.min_effective_seat_angle_deg"),
                    min_brp_angle.value(),
                    row.brp_reach.min_effective_seat_angle_deg,
                );
                assert_close(
                    &format!("{label}.max_effective_seat_angle_deg"),
                    max_brp_angle.value(),
                    row.brp_reach.max_effective_seat_angle_deg,
                );
                assert_close(
                    &format!("{label}.brp_height_miss_mm"),
                    0.0,
                    row.brp_reach.brp_height_miss_mm,
                );

                for lm in &row.landmarks {
                    // v1 landmark delta is CCW heading delta; BrpAngle delta has opposite sign.
                    let shifted =
                        nominal_target.shift_brp_angle(Deg::try_new(-lm.angle_delta_deg).unwrap());
                    let goals = FitGoals {
                        load_state: LoadState::Dynamic,
                        target: shifted,
                        rail_pitch: dynamic_rail_pitch,
                        bar_heading: Heading::new(Deg::ZERO),
                        spacer_step,
                        eccentric_bb_step: None,
                    };
                    match evaluate_cockpit_options(&options, &goals, &grip_oval).unwrap() {
                        CockpitFitFamily::Reachable { .. }
                        | CockpitFitFamily::HandsOutOfRange { .. } => {
                            assert_close(
                                &format!("{label}.lm({}).miss_deg", lm.angle_delta_deg),
                                0.0,
                                lm.miss_deg,
                            );
                            let passing = count_passing_hands_in_v1_neighborhood(
                                &cockpit,
                                &grip_oval,
                                shifted.brp_offset(),
                                nominal_dist,
                                nominal_elev,
                            )
                            .unwrap();
                            assert_eq!(
                                passing, lm.hands_passing,
                                "{label} landmark {}: hands_passing mismatch",
                                lm.angle_delta_deg
                            );
                        }
                        CockpitFitFamily::RearLimit { angle_miss } => {
                            assert_close(
                                &format!("{label}.lm({}).abs_miss_deg", lm.angle_delta_deg),
                                angle_miss.value().abs(),
                                lm.miss_deg.abs(),
                            );
                            assert_eq!(lm.hands_passing, 0);
                        }
                        CockpitFitFamily::BrpHeightOutOfRange { miss } => {
                            panic!("{label}: unexpected height miss ({miss})");
                        }
                    }
                }
            }
            BrpArcReach::HeightOutOfRange { miss } => {
                assert!(!row.brp_reach.in_range);
                assert_close(
                    &format!("{label}.brp_height_miss_mm"),
                    miss.value(),
                    row.brp_reach.brp_height_miss_mm,
                );
            }
        }
    }

    // 4. Three charter FitOutcome cases on the 460 mm anchor
    let make_goals = |target: FitTarget| FitGoals {
        load_state: LoadState::Dynamic,
        target,
        rail_pitch: dynamic_rail_pitch,
        bar_heading: Heading::new(Deg::ZERO),
        spacer_step,
        eccentric_bb_step: None,
    };

    // (a) Reachable setup: Krampus XL + SID 110 @20% at 460 mm
    let krampus_opts = build_cockpit_options(
        &catalog,
        "surly-krampus",
        "XL",
        "rockshox-sid-d1-110",
        Some(SagPct::new(20.0).unwrap()),
        stock_post,
        handlebar,
    );
    match evaluate_cockpit_options(&krampus_opts, &make_goals(nominal_target), &grip_oval).unwrap()
    {
        CockpitFitFamily::Reachable { candidates } => {
            let best = pick_closest_grip(&candidates).unwrap();
            assert!(best.grip_oval_r <= 1.0);
            let opt = krampus_opts
                .iter()
                .find(|opt| opt.stem() == best.stem)
                .unwrap();
            let rebuilt =
                place_on_ground(opt.tree(), &best.setup.configuration, opt.dynamic_load()).unwrap();
            let datum = fit_frame(&rebuilt).unwrap();
            let brp_pt = rebuilt
                .feature_point("saddle", FeatureName::Brp)
                .unwrap()
                .point();
            assert!(
                brp_pt
                    .distance_to(nominal_target.brp_in_world(datum).point())
                    .value()
                    < 1e-9
            );
        }
        other => panic!("expected Krampus XL Reachable at 460 mm, got {other:?}"),
    }

    // (b) Rail-stop miss: Seven Rev 2 + SID 100 @15% at 460 mm
    let rev2_opts = build_cockpit_options(
        &catalog,
        "seven-custom-rev2",
        "Custom",
        "rockshox-sid-d1-100",
        Some(SagPct::new(15.0).unwrap()),
        stock_post,
        handlebar,
    );
    match evaluate_cockpit_options(&rev2_opts, &make_goals(nominal_target), &grip_oval).unwrap() {
        CockpitFitFamily::RearLimit { angle_miss, .. } => {
            assert_close(
                "rev2 460mm miss",
                angle_miss.value().abs(),
                0.15187631176092964,
            );
        }
        other => panic!("expected Seven Rev 2 RearLimit at 460 mm, got {other:?}"),
    }

    // (c) Reachable saddle with hand miss: Krampus XL with +150 mm longer reach target
    let far_hands_target = nominal_target.with_hands(HandRelation::CoupledToBrp {
        distance: nominal_dist.checked_add(Mm::from_const(150.0)).unwrap(),
        elevation_angle: nominal_elev,
    });
    match evaluate_cockpit_options(&krampus_opts, &make_goals(far_hands_target), &grip_oval)
        .unwrap()
    {
        CockpitFitFamily::HandsOutOfRange { candidates } => {
            let best = pick_closest_grip(&candidates).unwrap();
            assert!(best.grip_oval_r > 1.0);
            let opt = krampus_opts
                .iter()
                .find(|opt| opt.stem() == best.stem)
                .unwrap();
            let rebuilt =
                place_on_ground(opt.tree(), &best.setup.configuration, opt.dynamic_load()).unwrap();
            let datum = fit_frame(&rebuilt).unwrap();
            let brp_pt = rebuilt
                .feature_point("saddle", FeatureName::Brp)
                .unwrap()
                .point();
            assert!(
                brp_pt
                    .distance_to(far_hands_target.brp_in_world(datum).point())
                    .value()
                    < 1e-9
            );
        }
        other => panic!("expected HandsOutOfRange, got {other:?}"),
    }
}

#[test]
fn domain_validation_rejects_invalid_combinations() {
    let cup_zs44 = LowerCup::new(LowerCupStandard::Zs44, Mm::from_const(4.0)).unwrap();
    let err = check_shis(LowerBore::Pressed44, cup_zs44, Steerer::Tapered).unwrap_err();
    assert_eq!(
        err,
        BikeError::IncompatibleParts(IncompatibleParts::SteererInLowerCup {
            cup: LowerCupStandard::Zs44,
            steerer: Steerer::Tapered,
        })
    );

    let sag_err = SagPct::new(120.0).unwrap_err();
    assert!(matches!(sag_err, BikeError::InvalidSag(v) if (v - 120.0).abs() < 1e-12));

    let fork_err = Fork::suspension(
        Mm::from_const(500.0),
        Mm::from_const(44.0),
        Mm::from_const(100.0),
        Steerer::Tapered,
    );
    assert!(fork_err.is_ok());

    // Bounds error check on tree placement
    let data_dir = Path::new(env!("CARGO_MANIFEST_DIR")).join("../../data");
    let catalog = Catalog::load_dir(&data_dir).unwrap();
    let (_, frame_size) = catalog
        .frame_size("otso-fenrir-stainless-rear", "L")
        .unwrap();
    let fork = catalog.fork("rockshox-sid-d1-110").unwrap();
    let post = catalog.seatpost("redshift_shockstop_pro").unwrap();
    let stem = StemSpec::new(
        Mm::from_const(40.0),
        Mm::from_const(80.0),
        Deg::from_const(6.0),
    )
    .unwrap();
    let assembled = assemble_bike(
        &BikeParts {
            frame: frame_size.spec(),
            bottom_bracket: BottomBracketSpec::concentric(),
            lower_cup: catalog.lower_cup("generic-ec44-12").unwrap().spec(),
            upper_headset: catalog.upper_headset("generic-upper-6").unwrap().spec(),
            fork: fork.spec(),
            rear_wheel: catalog.wheel("generic-29-372").unwrap().spec(),
            front_wheel: catalog.wheel("generic-29-372").unwrap().spec(),
            seatpost: post.spec(),
            saddle: catalog.saddle("sqlab_610").unwrap().spec(),
            stem,
            handlebar: catalog.handlebar("persuader").unwrap().spec(),
        },
        Some(SagPct::new(15.0).unwrap()),
        Mm::from_const(30.0),
    )
    .unwrap();

    let too_far_back_cfg = Configuration::new(vec![
        (
            "seat_insertion".into(),
            JointValue::Distance(Mm::from_const(150.0)),
        ),
        ("saddle_tilt".into(), JointValue::Angle(Deg::ZERO)),
        (
            "rail_offset".into(),
            JointValue::Distance(Mm::from_const(25.0)), // limit for 60 mm rails / 44 mm clamp is 8 mm
        ),
        (
            "stem_spacers".into(),
            JointValue::Distance(Mm::from_const(10.0)),
        ),
        ("bar_clamp".into(), JointValue::Angle(Deg::ZERO)),
    ])
    .unwrap();
    let too_far_back =
        place_on_ground(&assembled.tree, &too_far_back_cfg, &assembled.dynamic_load).unwrap_err();
    assert!(matches!(
        too_far_back,
        BikeError::Kinematics(KinematicsError::InvalidInput(_))
    ));
    assert!(
        too_far_back.to_string().contains("rail_offset"),
        "{too_far_back}"
    );
}
