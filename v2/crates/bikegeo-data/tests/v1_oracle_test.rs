use std::path::Path;

use serde::Deserialize;

use bikegeo_core::BikeError;
use bikegeo_core::bike::{Build, BuildPlacement, BuildSettings, Frameset};
use bikegeo_core::fit::BrpPosture;
use bikegeo_core::geometry::WorldSpace;
use bikegeo_core::parts::{Fork, LowerBore, LowerCup, LowerCupStandard, Steerer, Stem, check_shis};
use bikegeo_core::units::{Deg, Mm, SagPct};
use bikegeo_data::{Catalog, RiderFit};

#[derive(Debug, Deserialize)]
struct OracleRoot {
    fenrir_session: OracleFenrirSession,
    forward_builds: Vec<OracleBuild>,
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

fn assert_pt_close<W>(label: &str, got: bikegeo_core::geometry::Point<W>, want: &OraclePt) {
    assert_close(&format!("{label}.x"), got.x().0, want.x);
    assert_close(&format!("{label}.y"), got.y().0, want.y);
}

fn assert_placement_close<W: WorldSpace>(
    label: &str,
    got: &BuildPlacement<W>,
    want: &OraclePlacement,
) {
    assert_close(&format!("{label}.pitch_deg"), got.frameset.pitch().0, want.pitch_deg);
    assert_close(
        &format!("{label}.leveled_hta_deg"),
        got.frameset.leveled_hta().0,
        want.leveled_hta_deg,
    );
    assert_close(
        &format!("{label}.leveled_sta_deg"),
        got.frameset.leveled_sta().0,
        want.leveled_sta_deg,
    );
    assert_close(
        &format!("{label}.wheelbase_mm"),
        got.frameset.wheelbase().0,
        want.wheelbase_mm,
    );
    assert_close(&format!("{label}.trail_mm"), got.frameset.trail().0, want.trail_mm);
    assert_close(
        &format!("{label}.rear_center_mm"),
        got.frameset.rear_center().0,
        want.rear_center_mm,
    );
    assert_close(
        &format!("{label}.leveled_bb_drop_mm"),
        got.frameset.leveled_bb_drop().0,
        want.leveled_bb_drop_mm,
    );
    assert_close(
        &format!("{label}.leveled_reach_mm"),
        got.frameset.leveled_reach().0,
        want.leveled_reach_mm,
    );
    assert_close(
        &format!("{label}.leveled_stack_mm"),
        got.frameset.leveled_stack().0,
        want.leveled_stack_mm,
    );
    assert_close(&format!("{label}.ett_mm"), got.frameset.ett().0, want.ett_mm);
    assert_close(
        &format!("{label}.brp_height_mm"),
        got.brp_height().0,
        want.brp_height_mm,
    );
    assert_close(
        &format!("{label}.brp_to_grip_dist_mm"),
        got.brp_to_grip_dist().0,
        want.brp_to_grip_dist_mm,
    );

    assert_pt_close(&format!("{label}.rear_axle"), got.frameset.rear_axle.origin(), &want.rear_axle);
    assert_pt_close(&format!("{label}.front_axle"), got.frameset.front_axle.origin(), &want.front_axle);
    assert_pt_close(&format!("{label}.seat_tube_top"), got.frameset.seat_tube_top.origin(), &want.seat_tube_top);
    assert_pt_close(&format!("{label}.head_tube_top"), got.frameset.head_tube_top.origin(), &want.head_tube_top);
    assert_pt_close(&format!("{label}.head_tube_bottom"), got.frameset.head_tube_bottom.origin(), &want.head_tube_bottom);
    assert_pt_close(&format!("{label}.lower_cup_bottom"), got.frameset.lower_cup_bottom.origin(), &want.lower_cup_bottom);
    assert_pt_close(&format!("{label}.shaft_top"), got.shaft_top.origin(), &want.shaft_top);
    assert_pt_close(&format!("{label}.rail_pivot"), got.rail_pivot.origin(), &want.rail_pivot);
    assert_pt_close(&format!("{label}.rail_center"), got.rail_center.origin(), &want.rail_center);
    assert_pt_close(&format!("{label}.brp"), got.brp.origin(), &want.brp);
    assert_pt_close(&format!("{label}.sit_bones"), got.sit_bones.origin(), &want.sit_bones);
    assert_pt_close(&format!("{label}.bar_clamp"), got.bar_clamp.origin(), &want.bar_clamp);
    assert_pt_close(&format!("{label}.hand_grip"), got.hand_grip.origin(), &want.hand_grip);
}

#[test]
fn v1_oracle_parity() {
    let workspace_dir = Path::new(env!("CARGO_MANIFEST_DIR")).join("../..");
    let data_dir = workspace_dir.join("data");
    let catalog = Catalog::load_dir(&data_dir).expect("load catalog TOML");
    let rider_fit = RiderFit::load_file(&data_dir.join("rider_fit.toml")).expect("load rider_fit TOML");
    let session = rider_fit
        .resolve_survey_session(&catalog)
        .expect("resolve survey session");

    let oracle_raw =
        std::fs::read_to_string(workspace_dir.join("tests/oracle.json")).expect("read oracle.json");
    let oracle: OracleRoot = serde_json::from_str(&oracle_raw).expect("parse oracle.json");

    // 1. Survey session parity
    let fs = &oracle.fenrir_session;
    assert_pt_close("static_brp", session.static_brp, &fs.static_brp);
    assert_pt_close("static_grip", session.static_grip, &fs.static_grip);
    assert_pt_close("dynamic_brp", session.dynamic_brp, &fs.dynamic_brp);
    assert_pt_close("dynamic_grip", session.dynamic_grip, &fs.dynamic_grip);
    assert_close(
        "dynamic_clamp_to_grip.dx",
        session.dynamic_clamp_to_grip.dx().0,
        fs.dynamic_clamp_to_grip.dx,
    );
    assert_close(
        "dynamic_clamp_to_grip.dy",
        session.dynamic_clamp_to_grip.dy().0,
        fs.dynamic_clamp_to_grip.dy,
    );
    assert_close(
        "frame_pitch_delta_deg",
        session.frame_pitch_delta.0,
        fs.frame_pitch_delta_deg,
    );

    let polar = BrpPosture::from_dynamic_point(session.dynamic_brp).expect("polar");
    assert_close("polar.height_mm", polar.height.0, fs.dynamic_brp_polar.height_mm);
    assert_close(
        "polar.heading_deg",
        polar.seat_angle.to_ccw_heading().0,
        fs.dynamic_brp_polar.heading_deg,
    );
    assert_close(
        "polar.effective_seat_angle_deg",
        polar.seat_angle.0,
        fs.dynamic_brp_polar.effective_seat_angle_deg,
    );

    // Check rounded default target agreement and 455/460 trial landmarks.
    assert_close(
        "default_brp_rounded.x",
        (session.dynamic_brp.x().0 * 10.0).round() / 10.0,
        fs.default_brp_rounded.x,
    );
    assert_close(
        "default_brp_rounded.y",
        (session.dynamic_brp.y().0 * 10.0).round() / 10.0,
        fs.default_brp_rounded.y,
    );
    assert_close(
        "default_grip_rounded.x",
        (session.dynamic_grip.x().0 * 10.0).round() / 10.0,
        fs.default_grip_rounded.x,
    );
    assert_close(
        "default_grip_rounded.y",
        (session.dynamic_grip.y().0 * 10.0).round() / 10.0,
        fs.default_grip_rounded.y,
    );

    let trial_455 = rider_fit.trials.iter().find(|t| t.label == "455mm").unwrap();
    let shifted_455 = session.coupled_anchor.shift_seat_angle(trial_455.seat_angle_delta);
    assert_close(
        "455mm heading",
        shifted_455.brp.seat_angle.to_ccw_heading().0,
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
            Mm(ob.stem_length_mm),
            Deg(ob.stem_angle_deg),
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
                insertion: Mm(ob.insertion_mm),
                rail_offset: Mm(ob.rail_offset_mm),
                dynamic_rail_pitch: catalog.defaults.dynamic_rail_pitch,
                spacers: Mm(ob.spacers_mm),
            },
        )
        .unwrap();

        assert_placement_close(&format!("{}.static", ob.name), &build.place_static(), &ob.static_place);
        assert_placement_close(&format!("{}.dynamic", ob.name), &build.place_dynamic(), &ob.dynamic);
    }
}

#[test]
fn domain_validation_rejects_invalid_combinations() {
    let cup_zs44 = LowerCup::new(LowerCupStandard::Zs44, Mm(4.0)).unwrap();
    let err = check_shis(LowerBore::Pressed44, cup_zs44, Steerer::Tapered).unwrap_err();
    assert!(matches!(err, BikeError::IncompatibleHeadset(_)));

    let sag_err = SagPct::new(120.0).unwrap_err();
    assert!(matches!(sag_err, BikeError::InvalidSag(v) if (v - 120.0).abs() < 1e-12));

    let fork_err = Fork::suspension(Mm(500.0), Mm(44.0), Mm(100.0), SagPct::new(15.0).unwrap(), Steerer::Tapered);
    assert!(fork_err.is_ok());

    // Bounds error check on build assembly
    let data_dir = Path::new(env!("CARGO_MANIFEST_DIR")).join("../../data");
    let catalog = Catalog::load_dir(&data_dir).unwrap();
    let rider_fit = RiderFit::load_file(&data_dir.join("rider_fit.toml")).unwrap();
    let session = rider_fit.resolve_survey_session(&catalog).unwrap();
    let frame = catalog.frame("otso-fenrir-stainless-rear", "L").unwrap();
    let fork = catalog.fork("sid_d1_110_sag15").unwrap();
    let post = catalog.seatpost("redshift_shockstop_pro").unwrap();
    let stem = Stem::new(Mm(40.0), Mm(80.0), Deg(6.0)).unwrap();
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
            insertion: Mm(150.0),
            rail_offset: Mm(25.0), // limit for 60 mm rails / 44 mm clamp is 8 mm
            dynamic_rail_pitch: Deg(5.0),
            spacers: Mm(10.0),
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
