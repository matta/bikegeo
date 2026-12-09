//! Checks that v2 reproduces the v1 results recorded in `tests/oracle.json`.

use std::path::Path;

use serde::Deserialize;

use bikegeo_core::BikeError;
use bikegeo_core::{BrpArcReach, FramesetReach};
use bikegeo_core::{BrpPosture, FitOutcome, FitTarget};
use bikegeo_core::{Build, BuildPlacement, BuildSettings, Frameset};
use bikegeo_core::{Deg, Mm, SagPct};
use bikegeo_core::{Fork, LowerBore, LowerCup, LowerCupStandard, Steerer, Stem, check_shis};
use bikegeo_core::{LoadState, Measurement, Point, World};
use bikegeo_data::{Catalog, RiderFit};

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

fn assert_placement_close(label: &str, got: &BuildPlacement, want: &OraclePlacement) {
    assert_close(
        &format!("{label}.pitch_deg"),
        got.frameset.pitch().value(),
        want.pitch_deg,
    );
    assert_close(
        &format!("{label}.leveled_hta_deg"),
        got.frameset.leveled_hta().value(),
        want.leveled_hta_deg,
    );
    assert_close(
        &format!("{label}.leveled_sta_deg"),
        got.frameset.leveled_sta().value(),
        want.leveled_sta_deg,
    );
    assert_close(
        &format!("{label}.wheelbase_mm"),
        got.frameset.wheelbase().value(),
        want.wheelbase_mm,
    );
    assert_close(
        &format!("{label}.trail_mm"),
        got.frameset.trail().value(),
        want.trail_mm,
    );
    assert_close(
        &format!("{label}.rear_center_mm"),
        got.frameset.rear_center().value(),
        want.rear_center_mm,
    );
    assert_close(
        &format!("{label}.leveled_bb_drop_mm"),
        got.frameset.leveled_bb_drop().value(),
        want.leveled_bb_drop_mm,
    );
    assert_close(
        &format!("{label}.leveled_reach_mm"),
        got.frameset.leveled_reach().value(),
        want.leveled_reach_mm,
    );
    assert_close(
        &format!("{label}.leveled_stack_mm"),
        got.frameset.leveled_stack().value(),
        want.leveled_stack_mm,
    );
    assert_close(
        &format!("{label}.ett_mm"),
        got.frameset.ett().value(),
        want.ett_mm,
    );
    assert_close(
        &format!("{label}.brp_height_mm"),
        got.brp_height().value(),
        want.brp_height_mm,
    );
    assert_close(
        &format!("{label}.brp_to_grip_dist_mm"),
        got.brp_to_grip_dist().value(),
        want.brp_to_grip_dist_mm,
    );

    assert_pt_close(
        &format!("{label}.rear_axle"),
        got.frameset.rear_axle.origin(),
        &want.rear_axle,
    );
    assert_pt_close(
        &format!("{label}.front_axle"),
        got.frameset.front_axle.origin(),
        &want.front_axle,
    );
    assert_pt_close(
        &format!("{label}.seat_tube_top"),
        got.frameset.seat_tube_top.origin(),
        &want.seat_tube_top,
    );
    assert_pt_close(
        &format!("{label}.head_tube_top"),
        got.frameset.head_tube_top.origin(),
        &want.head_tube_top,
    );
    assert_pt_close(
        &format!("{label}.head_tube_bottom"),
        got.frameset.head_tube_bottom.origin(),
        &want.head_tube_bottom,
    );
    assert_pt_close(
        &format!("{label}.lower_cup_bottom"),
        got.frameset.lower_cup_bottom.origin(),
        &want.lower_cup_bottom,
    );
    assert_pt_close(
        &format!("{label}.shaft_top"),
        got.shaft_top.origin(),
        &want.shaft_top,
    );
    assert_pt_close(
        &format!("{label}.rail_pivot"),
        got.rail_pivot.origin(),
        &want.rail_pivot,
    );
    assert_pt_close(
        &format!("{label}.rail_center"),
        got.rail_center.origin(),
        &want.rail_center,
    );
    assert_pt_close(&format!("{label}.brp"), got.brp.origin(), &want.brp);
    assert_pt_close(
        &format!("{label}.sit_bones"),
        got.sit_bones.origin(),
        &want.sit_bones,
    );
    assert_pt_close(
        &format!("{label}.bar_clamp"),
        got.bar_clamp.origin(),
        &want.bar_clamp,
    );
    assert_pt_close(
        &format!("{label}.hand_grip"),
        got.hand_grip.origin(),
        &want.hand_grip,
    );
}

#[test]
fn v1_oracle_parity() {
    let workspace_dir = Path::new(env!("CARGO_MANIFEST_DIR")).join("../..");
    let data_dir = workspace_dir.join("data");
    let catalog = Catalog::load_dir(&data_dir).expect("load catalog TOML");
    let rider_fit =
        RiderFit::load_file(&data_dir.join("rider_fit.toml")).expect("load rider_fit TOML");
    let session = rider_fit
        .resolve_survey_session(&catalog)
        .expect("resolve survey session");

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
        FitTarget::coupled_from_measurements(&session.static_brp, &session.dynamic_grip)
            .unwrap_err(),
        BikeError::LoadStateMismatch {
            expected: LoadState::Dynamic,
            actual: LoadState::Static,
        }
    );
    assert_eq!(
        FitTarget::fixed_from_measurements(&session.dynamic_brp, &session.static_grip).unwrap_err(),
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

    let polar = BrpPosture::from_measurement(&session.dynamic_brp).expect("polar");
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

    let trial_455 = rider_fit
        .trials
        .iter()
        .find(|t| t.label == "455mm")
        .unwrap();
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
    for ob in &oracle.forward_builds {
        let frame = catalog.frame(&ob.frame_id, &ob.size).unwrap();
        let fork = catalog.fork(&ob.fork_id).unwrap();
        let post = catalog.seatpost(&ob.post_id).unwrap();
        let stem = Stem::new(
            catalog.defaults.stem_clamp_height,
            Mm::try_new(ob.stem_length_mm).unwrap(),
            Deg::try_new(ob.stem_angle_deg).unwrap(),
        )
        .unwrap();
        let frameset = Frameset::mate(
            frame,
            frame.default_lower_cup(),
            catalog.defaults.upper_stack,
            catalog.defaults.max_spacers,
            fork,
            catalog.defaults.wheel_radius,
        )
        .unwrap();
        let build = Build::assemble(
            frameset,
            post,
            catalog.saddle,
            stem,
            session.handlebar,
            BuildSettings {
                insertion: Mm::try_new(ob.insertion_mm).unwrap(),
                rail_offset: Mm::try_new(ob.rail_offset_mm).unwrap(),
                dynamic_rail_pitch: catalog.defaults.dynamic_rail_pitch,
                spacers: Mm::try_new(ob.spacers_mm).unwrap(),
            },
        )
        .unwrap();

        assert_placement_close(
            &format!("{}.static", ob.name),
            &build.place_static(),
            &ob.static_place,
        );
        assert_placement_close(
            &format!("{}.dynamic", ob.name),
            &build.place_dynamic(),
            &ob.dynamic,
        );
    }

    // 3. v1 coverage_snapshots parity (using rounded default target, matching v1 query.ParseCoverage)
    assert_eq!(oracle.coverage_snapshots.len(), 7);
    let nominal_brp = Measurement::new(
        "saddle",
        Point::<World>::new(
            Mm::try_new(fs.default_brp_rounded.x).unwrap(),
            Mm::try_new(fs.default_brp_rounded.y).unwrap(),
        ),
        LoadState::Dynamic,
    )
    .unwrap();
    let nominal_grip = Measurement::new(
        "handlebar",
        Point::<World>::new(
            Mm::try_new(fs.default_grip_rounded.x).unwrap(),
            Mm::try_new(fs.default_grip_rounded.y).unwrap(),
        ),
        LoadState::Dynamic,
    )
    .unwrap();
    let nominal_target = FitTarget::coupled_from_measurements(&nominal_brp, &nominal_grip).unwrap();
    let (nominal_dist, nominal_elev) = match nominal_target.hands {
        bikegeo_core::HandRelation::CoupledToBrp {
            distance,
            elevation_angle,
        } => (distance, elevation_angle),
        _ => unreachable!(),
    };
    let stock_post = catalog.seatpost("redshift_shockstop_pro").unwrap();

    for row in &oracle.coverage_snapshots {
        let label = format!("{} {} {}", row.frame_id, row.size, row.fork_id);
        let frame = catalog.frame(&row.frame_id, &row.size).unwrap();
        let fork = catalog.fork(&row.fork_id).unwrap();
        let frameset = Frameset::mate(
            frame,
            frame.default_lower_cup(),
            catalog.defaults.upper_stack,
            catalog.defaults.max_spacers,
            fork,
            catalog.defaults.wheel_radius,
        )
        .unwrap();
        let dyn_fs = frameset.place_dynamic();
        assert_close(
            &format!("{label}.trail_mm"),
            dyn_fs.trail().value(),
            row.handling.trail_mm,
        );
        assert_close(
            &format!("{label}.bb_drop_mm"),
            dyn_fs.leveled_bb_drop().value(),
            row.handling.bb_drop_mm,
        );
        assert_close(
            &format!("{label}.rear_center_mm"),
            dyn_fs.rear_center().value(),
            row.handling.rear_center_mm,
        );
        assert_close(
            &format!("{label}.wheelbase_mm"),
            dyn_fs.wheelbase().value(),
            row.handling.wheelbase_mm,
        );

        let fs_reach = FramesetReach::new(
            frameset,
            stock_post,
            catalog.saddle,
            catalog.defaults.dynamic_rail_pitch,
            session.handlebar,
            &catalog.stems,
            catalog.defaults.spacer_step,
            rider_fit.grip_oval,
        )
        .unwrap();

        match fs_reach.brp().intersect_height(nominal_target.brp.height) {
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
                    match fs_reach.evaluate(shifted) {
                        FitOutcome::Reachable { .. } | FitOutcome::HandsOutOfRange { .. } => {
                            assert_close(
                                &format!("{label}.lm({}).miss_deg", lm.angle_delta_deg),
                                0.0,
                                lm.miss_deg,
                            );
                            let passing = fs_reach.count_passing_hands_in_v1_neighborhood(
                                shifted.brp_point(),
                                nominal_dist,
                                nominal_elev,
                            );
                            assert_eq!(
                                passing, lm.hands_passing,
                                "{label} landmark {}: hands_passing mismatch",
                                lm.angle_delta_deg
                            );
                        }
                        FitOutcome::RailLimit { angle_miss, .. } => {
                            assert_close(
                                &format!("{label}.lm({}).abs_miss_deg", lm.angle_delta_deg),
                                angle_miss.value().abs(),
                                lm.miss_deg.abs(),
                            );
                            assert_eq!(lm.hands_passing, 0);
                        }
                        FitOutcome::BrpHeightOutOfRange { .. } => {
                            panic!("{label}: unexpected height miss");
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
    let make_reach = |frame_id: &str, size: &str, fork_id: &str| {
        let frame = catalog.frame(frame_id, size).unwrap();
        let fork = catalog.fork(fork_id).unwrap();
        let frameset = Frameset::mate(
            frame,
            frame.default_lower_cup(),
            catalog.defaults.upper_stack,
            catalog.defaults.max_spacers,
            fork,
            catalog.defaults.wheel_radius,
        )
        .unwrap();
        (
            frameset,
            FramesetReach::new(
                frameset,
                stock_post,
                catalog.saddle,
                catalog.defaults.dynamic_rail_pitch,
                session.handlebar,
                &catalog.stems,
                catalog.defaults.spacer_step,
                rider_fit.grip_oval,
            )
            .unwrap(),
        )
    };

    // (a) Reachable setup: Krampus XL + SID 110 @20% at 460 mm
    let (krampus_fs, krampus_reach) = make_reach("surly-krampus", "XL", "sid_d1_110_sag20");
    match krampus_reach.evaluate(nominal_target) {
        FitOutcome::Reachable {
            insertion,
            rail_offset,
            spacers,
            stem_length,
            stem_angle,
            grip_oval_r,
        } => {
            assert!(grip_oval_r <= 1.0);
            let rebuilt = Build::assemble(
                krampus_fs,
                stock_post,
                catalog.saddle,
                Stem::new(catalog.defaults.stem_clamp_height, stem_length, stem_angle).unwrap(),
                session.handlebar,
                BuildSettings {
                    insertion,
                    rail_offset,
                    dynamic_rail_pitch: catalog.defaults.dynamic_rail_pitch,
                    spacers,
                },
            )
            .unwrap()
            .place_dynamic();
            assert!(
                rebuilt
                    .brp
                    .origin()
                    .distance_to(nominal_target.brp_point())
                    .value()
                    < 1e-9
            );
        }
        other => panic!("expected Krampus XL Reachable at 460 mm, got {other:?}"),
    }

    // (b) Rail-stop miss: Seven Rev 2 + SID 100 @15% at 460 mm
    let (_, rev2_reach) = make_reach("seven-custom-rev2", "Custom", "sid_d1_100_sag15");
    match rev2_reach.evaluate(nominal_target) {
        FitOutcome::RailLimit { angle_miss, .. } => {
            assert_close(
                "rev2 460mm miss",
                angle_miss.value().abs(),
                0.15187631176092964,
            );
        }
        other => panic!("expected Seven Rev 2 RailLimit at 460 mm, got {other:?}"),
    }

    // (c) Reachable saddle with hand miss: Krampus XL with +150 mm longer reach target
    let far_hands_target = nominal_target.with_hands(bikegeo_core::HandRelation::CoupledToBrp {
        distance: nominal_dist.checked_add(Mm::from_const(150.0)).unwrap(),
        elevation_angle: nominal_elev,
    });
    match krampus_reach.evaluate(far_hands_target) {
        FitOutcome::HandsOutOfRange {
            best_grip_oval_r,
            insertion,
            rail_offset,
        } => {
            assert!(best_grip_oval_r > 1.0);
            let rebuilt = Build::assemble(
                krampus_fs,
                stock_post,
                catalog.saddle,
                catalog.stems[0],
                session.handlebar,
                BuildSettings {
                    insertion,
                    rail_offset,
                    dynamic_rail_pitch: catalog.defaults.dynamic_rail_pitch,
                    spacers: Mm::from_const(0.0),
                },
            )
            .unwrap()
            .place_dynamic();
            assert!(
                rebuilt
                    .brp
                    .origin()
                    .distance_to(far_hands_target.brp_point())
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
    assert!(matches!(err, BikeError::IncompatibleHeadset(_)));

    let sag_err = SagPct::new(120.0).unwrap_err();
    assert!(matches!(sag_err, BikeError::InvalidSag(v) if (v - 120.0).abs() < 1e-12));

    let fork_err = Fork::suspension(
        Mm::from_const(500.0),
        Mm::from_const(44.0),
        Mm::from_const(100.0),
        SagPct::new(15.0).unwrap(),
        Steerer::Tapered,
    );
    assert!(fork_err.is_ok());

    // Bounds error check on build assembly
    let data_dir = Path::new(env!("CARGO_MANIFEST_DIR")).join("../../data");
    let catalog = Catalog::load_dir(&data_dir).unwrap();
    let rider_fit = RiderFit::load_file(&data_dir.join("rider_fit.toml")).unwrap();
    let session = rider_fit.resolve_survey_session(&catalog).unwrap();
    let frame = catalog.frame("otso-fenrir-stainless-rear", "L").unwrap();
    let fork = catalog.fork("sid_d1_110_sag15").unwrap();
    let post = catalog.seatpost("redshift_shockstop_pro").unwrap();
    let stem = Stem::new(
        Mm::from_const(40.0),
        Mm::from_const(80.0),
        Deg::from_const(6.0),
    )
    .unwrap();
    let frameset = Frameset::mate(
        frame,
        frame.default_lower_cup(),
        catalog.defaults.upper_stack,
        catalog.defaults.max_spacers,
        fork,
        catalog.defaults.wheel_radius,
    )
    .unwrap();

    let too_far_back = Build::assemble(
        frameset,
        post,
        catalog.saddle,
        stem,
        session.handlebar,
        BuildSettings {
            insertion: Mm::from_const(150.0),
            rail_offset: Mm::from_const(25.0), // limit for 60 mm rails / 44 mm clamp is 8 mm
            dynamic_rail_pitch: Deg::from_const(5.0),
            spacers: Mm::from_const(10.0),
        },
    )
    .unwrap_err();
    assert!(matches!(
        too_far_back,
        BikeError::OutOfBounds {
            field: "saddle_rail_offset",
            ..
        }
    ));
}
