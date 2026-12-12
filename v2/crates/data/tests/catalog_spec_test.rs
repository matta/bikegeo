//! Catalog parts keep each spec's pure geometry and out-of-band input provenance.

use std::collections::HashSet;
use std::fs;
use std::path::{Path, PathBuf};
use std::sync::atomic::{AtomicU64, Ordering};

use bike::{Deg, LowerCupStandard, Mm, StemSpec};
use bike::{ReachDimension, SeatTubeDimension};
use data::{
    BuildPartIds, Catalog, DataError, FieldOrigin, InputProvenance, MakerKind, Surveys,
    TrialVerdict, load_data_dir,
};

fn load_data() -> (Catalog, Surveys) {
    let data_dir = Path::new(env!("CARGO_MANIFEST_DIR")).join("../../data");
    load_data_dir(&data_dir).unwrap()
}

fn origin_of<'a>(entries: &'a [InputProvenance], field: &str) -> &'a FieldOrigin {
    &entries
        .iter()
        .find(|p| p.field == field)
        .unwrap_or_else(|| panic!("missing provenance for {field}"))
        .origin
}

#[test]
fn core_specs_compare_by_geometry_alone() {
    let a = StemSpec::new(
        Mm::from_const(40.0),
        Mm::from_const(80.0),
        Deg::from_const(6.0),
    )
    .unwrap();
    let b = StemSpec::new(
        Mm::from_const(40.0),
        Mm::from_const(80.0),
        Deg::from_const(6.0),
    )
    .unwrap();
    assert_eq!(a, b);
}

#[test]
fn seven_rev2_chart_keeps_published_forms_citations_and_explicit_insertion_assumptions() {
    let (catalog, _) = load_data();
    let (frame, size) = catalog.frame_size("seven-custom-rev2", "Custom").unwrap();
    assert_eq!(frame.maker.kind(), MakerKind::Product);
    let chart = size.spec().chart();

    let ReachDimension::EffectiveTopTube(ett) = chart.reach else {
        panic!("reach form {:?}", chart.reach);
    };
    assert_eq!(ett, Mm::from_const(639.0));
    assert_eq!(
        origin_of(&size.provenance, "effective_top_tube_mm"),
        &FieldOrigin::Cited {
            sources: vec!["seven-rev2-spec".into()],
            note: None,
        }
    );

    let SeatTubeDimension::CenterToCenter {
        center_to_center,
        top_offset,
    } = chart.seat_tube
    else {
        panic!("seat tube form {:?}", chart.seat_tube);
    };
    assert_eq!(center_to_center, Mm::from_const(460.0));
    assert_eq!(top_offset, Mm::from_const(45.0));
    assert_eq!(
        origin_of(&size.provenance, "seat_tube_top_offset_mm"),
        &FieldOrigin::Cited {
            sources: vec!["seven-seat-tube-convention".into()],
            note: None,
        }
    );

    assert!(matches!(
        origin_of(&size.provenance, "stack_mm"),
        FieldOrigin::Cited { sources, note: Some(_) }
            if sources == &["seven-rev2-spec", "seven-rev1-stack"]
    ));

    // Unpublished frame insertion limits must be flagged explicitly as assumptions.
    assert_eq!(chart.min_post_insertion, Mm::ZERO);
    assert_eq!(chart.max_post_insertion, Mm::from_const(485.0));
    assert!(matches!(
        origin_of(&size.provenance, "min_post_insertion_mm"),
        FieldOrigin::Assumed { .. }
    ));
    assert!(matches!(
        origin_of(&size.provenance, "max_post_insertion_mm"),
        FieldOrigin::Assumed { .. }
    ));
}

#[test]
fn surly_krampus_loads_all_four_published_sizes() {
    let (catalog, _) = load_data();
    let krampus = catalog.frame("surly-krampus").unwrap();
    let labels: Vec<&str> = krampus.sizes().iter().map(|s| s.label.as_str()).collect();
    assert_eq!(labels, vec!["S", "M", "L", "XL"]);

    let expected = [
        ("S", 404.0, 593.0, 90.0, 368.0, 348.0),
        ("M", 426.0, 602.0, 100.0, 419.0, 399.0),
        ("L", 448.0, 612.0, 110.0, 470.0, 450.0),
        ("XL", 470.0, 621.0, 120.0, 521.0, 501.0),
    ];
    for (label, reach, stack, htl, stl, max_ins) in expected {
        let size = krampus.size(label).unwrap();
        let spec = size.spec();
        assert_eq!(spec.reach(), Mm::from_const(reach), "{label} reach");
        assert_eq!(spec.chart().stack, Mm::from_const(stack), "{label} stack");
        assert_eq!(
            spec.chart().head_tube_length,
            Mm::from_const(htl),
            "{label} htl"
        );
        assert_eq!(spec.seat_tube_length(), Mm::from_const(stl), "{label} stl");
        assert_eq!(
            spec.allowed_insertion(),
            (Mm::ZERO, Mm::from_const(max_ins)),
            "{label} insertion"
        );
        assert!(matches!(
            origin_of(&size.provenance, "max_post_insertion_mm"),
            FieldOrigin::Assumed { .. }
        ));
    }
}

#[test]
fn fenrir_rear_chip_keeps_published_endpoints_and_dual_source_reconstruction() {
    let (catalog, _) = load_data();
    let (_, entry) = catalog
        .frame_size("otso-fenrir-stainless-rear", "L")
        .unwrap();

    assert_eq!(
        origin_of(&entry.provenance, "max_post_insertion_mm"),
        &FieldOrigin::Cited {
            sources: vec!["otso-fenrir-chart".into()],
            note: None,
        }
    );
    for published_field in ["bb_drop_mm", "chainstay_mm", "head_tube_length_mm"] {
        assert_eq!(
            origin_of(&entry.provenance, published_field),
            &FieldOrigin::Cited {
                sources: vec!["otso-fenrir-chart".into()],
                note: None,
            },
            "{published_field}"
        );
    }
    for reconstructed_field in [
        "reach_mm",
        "stack_mm",
        "head_tube_angle_deg",
        "seat_tube_angle_deg",
    ] {
        assert_eq!(
            origin_of(&entry.provenance, reconstructed_field),
            &FieldOrigin::Cited {
                sources: vec!["otso-fenrir-chart".into(), "otso-fenrir-rear-chip".into()],
                note: None,
            },
            "{reconstructed_field}"
        );
    }
}

#[test]
fn sid_forks_are_unloaded_physical_entries_with_survey_a2c_citations() {
    let (catalog, _) = load_data();
    assert_eq!(catalog.forks().len(), 5);
    let sid_110 = catalog.fork("rockshox-sid-d1-110").unwrap();
    let spec = sid_110.spec();

    assert_eq!(spec.axle_to_crown(), Mm::from_const(514.5));
    assert_eq!(spec.offset(), Mm::from_const(44.0));
    assert_eq!(spec.travel(), Some(Mm::from_const(110.0)));
    assert_eq!(
        origin_of(&sid_110.provenance, "axle_to_crown_mm"),
        &FieldOrigin::Cited {
            sources: vec!["fenrir-survey-2026-11-30".into()],
            note: None,
        }
    );
    assert_eq!(
        origin_of(&sid_110.provenance, "travel_mm"),
        &FieldOrigin::Cited {
            sources: vec!["rockshox-sid-d1".into()],
            note: None,
        }
    );

    let sid_100 = catalog.fork("rockshox-sid-d1-100").unwrap();
    assert_eq!(sid_100.spec().axle_to_crown(), Mm::from_const(504.5));
    assert_eq!(sid_100.spec().travel(), Some(Mm::from_const(100.0)));
    assert!(matches!(
        origin_of(&sid_100.provenance, "axle_to_crown_mm"),
        FieldOrigin::Cited { sources, note: Some(_) }
            if sources == &["fenrir-survey-2026-11-30", "rockshox-sid-d1"]
    ));
}

#[test]
fn drop_best_post_and_sqlab_saddle_cite_sources_cleanly() {
    let (catalog, _) = load_data();
    let post = catalog
        .seatpost("redshift_shockstop_pro_drop_best")
        .unwrap();
    assert_eq!(post.maker.kind(), MakerKind::Product);
    assert_eq!(post.spec().total_length(), Mm::from_const(357.0));
    assert_eq!(
        origin_of(&post.provenance, "total_length_mm"),
        &FieldOrigin::Cited {
            sources: vec!["redshift-drop-best-bench".into()],
            note: None,
        }
    );
    assert_eq!(
        origin_of(
            &post.provenance,
            "suspension.cradle_displacement_along_shaft_mm"
        ),
        &FieldOrigin::Cited {
            sources: vec!["redshift-shockstop-pro".into()],
            note: None,
        }
    );

    let saddle = catalog.saddle("sqlab_610").unwrap();
    let m = saddle.spec().measurements();
    assert_eq!(m.rail_center_to_brp, Mm::from_const(20.0));
    assert_eq!(m.sit_bones_elevation, Mm::from_const(12.75));
    for field in [
        "rail_center_to_brp_mm",
        "rail_center_to_sit_bones_mm",
        "sit_bones_elevation_mm",
        "nose_x_mm",
        "tail_x_mm",
    ] {
        assert_eq!(
            origin_of(&saddle.provenance, field),
            &FieldOrigin::Cited {
                sources: vec!["sqlab-610-owner".into()],
                note: None,
            },
            "{field}"
        );
    }
    assert!(matches!(
        origin_of(&saddle.provenance, "level_rail_pitch_deg"),
        FieldOrigin::Assumed { .. }
    ));
}

#[test]
fn components_load_stems_cups_upper_headset_wheel_bb_and_survey_handlebar() {
    let (catalog, surveys) = load_data();
    let survey = surveys.survey("fenrir-2026-11-30").unwrap();
    assert_eq!(survey.date, "2026-11-30");
    assert_eq!(
        survey.trial("460mm").unwrap().verdict,
        TrialVerdict::Balanced
    );
    assert_eq!(survey.trial("455mm").unwrap().verdict, TrialVerdict::Tested);

    // Persuader handlebar is derived directly from the Fenrir survey dynamic vector.
    let persuader = catalog.handlebar("persuader").unwrap();
    assert_eq!(persuader.from_survey.as_deref(), Some("fenrir-2026-11-30"));
    assert_eq!(persuader.maker.kind(), MakerKind::Product);
    let dyn_vec = survey.dynamic_clamp_to_grip.vector();
    assert!((persuader.spec().clamp_to_grip().dx().value() - dyn_vec.dx().value()).abs() < 1e-12);
    assert!((persuader.spec().clamp_to_grip().dy().value() - dyn_vec.dy().value()).abs() < 1e-12);

    // Stem-market expands with deterministic signed angle IDs.
    assert_eq!(catalog.stems().len(), 106);
    let stem_neg = catalog.stem("stem-market/90x-6").unwrap();
    assert_eq!(stem_neg.spec().length(), Mm::from_const(90.0));
    assert_eq!(stem_neg.spec().angle(), Deg::from_const(-6.0));
    let stem_zero = catalog.stem("stem-market/90x+0").unwrap();
    assert_eq!(stem_zero.spec().angle(), Deg::ZERO);
    let stem_pos = catalog.stem("stem-market/90x+6").unwrap();
    assert_eq!(stem_pos.spec().angle(), Deg::from_const(6.0));

    // Lower cups, upper headset, wheel, and concentric BB.
    let wt_cup = catalog.lower_cup("wolf-tooth-ec44-12.25").unwrap();
    assert_eq!(wt_cup.maker.kind(), MakerKind::Product);
    assert_eq!(wt_cup.spec().standard(), LowerCupStandard::Ec44);
    assert_eq!(wt_cup.spec().stack(), Mm::from_const(12.25));

    let gen_cup = catalog.lower_cup("generic-ec44-12").unwrap();
    assert_eq!(gen_cup.maker.kind(), MakerKind::Generic);
    assert_eq!(gen_cup.spec().stack(), Mm::from_const(12.0));

    let upper = catalog.upper_headset("generic-upper-6").unwrap();
    assert_eq!(upper.spec().stack(), Mm::from_const(6.0));

    let wheel = catalog.wheel("generic-29-372").unwrap();
    assert_eq!(wheel.spec().radius(), Mm::from_const(372.0));

    let bb = catalog.bottom_bracket("generic-concentric-bb").unwrap();
    assert!(!bb.spec().is_eccentric());
}

#[test]
fn survey_session_keeps_leaf_provenance_without_lossy_merging() {
    let (catalog, surveys) = load_data();
    let session = surveys.survey("fenrir-2026-11-30").unwrap();

    for survey_field in [
        "static_brp_mm.x_mm",
        "static_brp_mm.y_mm",
        "static_grip_mm.x_mm",
        "static_grip_mm.y_mm",
        "static_clamp_to_grip_mm.x_mm",
        "static_clamp_to_grip_mm.y_mm",
        "fork_seated_sag_mm",
        "sigma_mm.brp_x_mm",
    ] {
        assert_eq!(
            origin_of(&session.provenance, survey_field),
            &FieldOrigin::Cited {
                sources: vec!["fenrir-survey-2026-11-30".into()],
                note: None,
            },
            "{survey_field}"
        );
    }

    // Survey measurement fields are all cited; part assumptions come from frame min insertion and generic wheel.
    assert!(session.assumptions().is_empty());
    let survey_assumed = catalog.survey_assumptions(session).unwrap();
    let pairs: Vec<(&str, &str)> = survey_assumed
        .iter()
        .map(|a| (a.owner.as_str(), a.field.as_str()))
        .collect();
    assert_eq!(
        pairs,
        vec![
            (
                "frame otso-fenrir-stainless-rear L",
                "min_post_insertion_mm"
            ),
            ("wheel generic-29-372", "radius_mm"),
        ]
    );
}

#[test]
fn build_assumptions_lists_active_build_estimates_and_excludes_settings_and_other_parts() {
    let (catalog, _) = load_data();
    let assumed = catalog
        .build_assumptions(BuildPartIds {
            frame_id: "surly-krampus",
            size: "XL",
            bottom_bracket_id: "generic-concentric-bb",
            lower_headset_cup_id: "generic-ec44-12",
            upper_headset_id: "generic-upper-6",
            fork_id: "rockshox-sid-d1-110",
            rear_wheel_id: "generic-29-372",
            front_wheel_id: "generic-29-372",
            seatpost_id: "redshift_shockstop_pro",
            saddle_id: "sqlab_610",
            stem_id: "stem-market/80x-6",
            handlebar_id: "persuader",
        })
        .unwrap();

    let pairs: Vec<(&str, &str)> = assumed
        .iter()
        .map(|a| (a.owner.as_str(), a.field.as_str()))
        .collect();
    assert_eq!(
        pairs,
        vec![
            ("frame surly-krampus XL", "min_post_insertion_mm"),
            ("frame surly-krampus XL", "max_post_insertion_mm"),
            ("lower_cup generic-ec44-12", "stack_mm"),
            ("upper_headset generic-upper-6", "stack_mm"),
            ("wheel generic-29-372", "radius_mm"),
            ("saddle sqlab_610", "level_rail_pitch_deg"),
            ("stem stem-market/80x-6", "clamp_height_mm"),
        ]
    );
}

#[test]
fn generic_setback_seatposts_load_dimensions_and_assumptions() {
    let (catalog, _) = load_data();
    for (id, expected_setback) in [
        ("setback_0", 0.0),
        ("setback_15", 15.0),
        ("setback_25", 25.0),
    ] {
        let entry = catalog.seatpost(id).unwrap();
        assert_eq!(entry.maker.kind(), MakerKind::Generic);
        let spec = entry.spec();
        assert_eq!(spec.total_length(), Mm::from_const(400.0), "{id}");
        assert_eq!(spec.min_insertion(), Mm::from_const(100.0), "{id}");
        assert_eq!(spec.max_insertion(), Mm::from_const(365.0), "{id}");
        assert_eq!(spec.setback(), Mm::from_const(expected_setback), "{id}");
        assert_eq!(spec.rail_clamp_length(), Mm::from_const(40.0), "{id}");
        assert!(spec.sag().is_none(), "{id} should be rigid");

        for cited_field in ["total_length_mm", "min_insertion_mm", "setback_mm"] {
            assert_eq!(
                origin_of(&entry.provenance, cited_field),
                &FieldOrigin::Cited {
                    sources: vec!["generic-setback-seatpost".into()],
                    note: None,
                },
                "{id}.{cited_field}"
            );
        }
        for assumed_field in ["max_insertion_mm", "rail_clamp_length_mm"] {
            assert!(
                matches!(
                    origin_of(&entry.provenance, assumed_field),
                    FieldOrigin::Assumed { .. }
                ),
                "{id}.{assumed_field} should be Assumed"
            );
        }
    }
}

struct TempDataDir {
    path: PathBuf,
}

impl TempDataDir {
    fn new(prefix: &str) -> Self {
        static NEXT_ID: AtomicU64 = AtomicU64::new(0);
        let seq = NEXT_ID.fetch_add(1, Ordering::Relaxed);
        let path = std::env::temp_dir().join(format!(
            "bikegeo-data-test-{prefix}-{}-{seq}",
            std::process::id()
        ));
        fs::create_dir_all(&path).unwrap();
        Self { path }
    }

    fn write(&self, name: &str, contents: &str) {
        fs::write(self.path.join(name), contents).unwrap();
    }
}

impl Drop for TempDataDir {
    fn drop(&mut self) {
        let _ = fs::remove_dir_all(&self.path);
    }
}

fn write_minimal_catalog_files(dir: &TempDataDir) {
    dir.write(
        "sources.toml",
        r#"
[[sources]]
id = "src"
record = "docs/example.md"
note = "test source"
"#,
    );
    dir.write(
        "frames.toml",
        r#"
[[frames]]
id = "f1"
maker = { kind = "generic" }
lower_bore = "44_pressed"
source = "src"

[[frames.sizes]]
label = "L"
min_post_insertion_mm = { value = 0.0, assumed = true, note = "min insertion" }
max_post_insertion_mm = { value = 290.0, assumed = true, note = "max insertion" }

[frames.sizes.chart]
reach_mm = 426.2
stack_mm = 643.196
head_tube_angle_deg = 67.8395
seat_tube_angle_deg = 74.8395
head_tube_length_mm = 140.0
seat_tube_length_mm = 490.0
bb_drop_mm = 72.0
chainstay_mm = 450.0
"#,
    );
    dir.write(
        "forks.toml",
        r#"
[[forks]]
id = "fork1"
maker = { kind = "generic" }
source = "src"
axle_to_crown_mm = 514.5
offset_mm = 44.0
steerer = "tapered"
travel_mm = 110.0
"#,
    );
    dir.write(
        "seatposts.toml",
        r#"
[[seatposts]]
id = "post1"
maker = { kind = "generic" }
source = "src"
total_length_mm = 380.0
min_insertion_mm = 100.0
max_insertion_mm = 280.0
setback_mm = 20.0
rail_clamp_length_mm = 44.0
"#,
    );
    dir.write(
        "components.toml",
        r#"
[[saddles]]
id = "saddle1"
maker = { kind = "generic" }
source = "src"
rail_center_to_brp_mm = 20.0
rail_center_to_sit_bones_mm = 10.0
rail_to_brp_height_mm = 40.0
sit_bones_elevation_mm = 12.75
rail_length_mm = 70.0
nose_x_mm = 135.0
tail_x_mm = -140.0
level_rail_pitch_deg = 5.0

[[stems]]
id = "stem1"
maker = { kind = "generic" }
source = "src"
clamp_height_mm = 40.0
length_mm = 80.0
angle_deg = 6.0

[[handlebars]]
id = "survey-bar"
maker = { kind = "generic" }
from_survey = "s1"

[[lower_headset_cups]]
id = "cited-cup"
maker = { kind = "generic" }
source = "src"
standard = "ec44"
stack_mm = 12.25

[[lower_headset_cups]]
id = "assumed-cup"
maker = { kind = "generic" }
standard = "ec44"
stack_mm = { value = 12.0, assumed = true, note = "estimated lower cup stack" }

[[upper_headsets]]
id = "upper1"
maker = { kind = "generic" }
source = "src"
stack_mm = 6.0

[[wheels]]
id = "wheel1"
maker = { kind = "generic" }
source = "src"
radius_mm = 372.0

[[bottom_brackets]]
id = "bb1"
maker = { kind = "generic" }
kind = "concentric"
"#,
    );
}

#[test]
fn persuader_provenance_includes_survey_pitch_and_excludes_post_insertion() {
    let (catalog, _) = load_data();
    let persuader = catalog.handlebar("persuader").unwrap();

    let keys: Vec<(&str, &str)> = persuader
        .provenance
        .iter()
        .map(|entry| (entry.owner.as_str(), entry.field.as_str()))
        .collect();
    let unique: HashSet<(&str, &str)> = keys.iter().copied().collect();
    assert_eq!(
        keys.len(),
        unique.len(),
        "persuader provenance should be deduplicated"
    );

    for expected in [
        ("survey fenrir-2026-11-30", "static_clamp_to_grip_mm.x_mm"),
        ("survey fenrir-2026-11-30", "static_clamp_to_grip_mm.y_mm"),
        ("survey fenrir-2026-11-30", "fork_seated_sag_mm"),
        ("frame otso-fenrir-stainless-rear L", "reach_mm"),
        ("frame otso-fenrir-stainless-rear L", "stack_mm"),
        ("frame otso-fenrir-stainless-rear L", "head_tube_angle_deg"),
        ("frame otso-fenrir-stainless-rear L", "seat_tube_angle_deg"),
        ("frame otso-fenrir-stainless-rear L", "head_tube_length_mm"),
        ("frame otso-fenrir-stainless-rear L", "seat_tube_length_mm"),
        ("frame otso-fenrir-stainless-rear L", "bb_drop_mm"),
        ("frame otso-fenrir-stainless-rear L", "chainstay_mm"),
        ("fork rockshox-sid-d1-110", "axle_to_crown_mm"),
        ("fork rockshox-sid-d1-110", "offset_mm"),
        ("fork rockshox-sid-d1-110", "travel_mm"),
        ("lower_cup wolf-tooth-ec44-12.25", "stack_mm"),
    ] {
        assert!(
            unique.contains(&expected),
            "missing expected provenance {expected:?} in {unique:?}"
        );
    }

    assert!(
        !unique.contains(&(
            "frame otso-fenrir-stainless-rear L",
            "min_post_insertion_mm"
        )),
        "min_post_insertion_mm does not affect ground pitch"
    );
    assert!(
        !unique.contains(&(
            "frame otso-fenrir-stainless-rear L",
            "max_post_insertion_mm"
        )),
        "max_post_insertion_mm does not affect ground pitch"
    );
}

#[test]
fn survey_lower_cup_assumption_propagates_to_from_survey_handlebar_build_assumptions() {
    let dir = TempDataDir::new("survey-bar-cup-assumption");
    write_minimal_catalog_files(&dir);
    dir.write(
        "surveys.toml",
        r#"
[[surveys]]
id = "s1"
date = "2026-11-30"
source = "src"

[surveys.parts]
frame_id = "f1"
size = "L"
fork_id = "fork1"
lower_headset_cup_id = "assumed-cup"
wheel_id = "wheel1"
seatpost_id = "post1"

[surveys.measurements]
static_brp_mm = { x_mm = -221.39, y_mm = 725.33 }
static_grip_mm = { x_mm = 444.30, y_mm = 748.65 }
static_clamp_to_grip_mm = { x_mm = -58.68, y_mm = 35.99 }
fork_seated_sag_mm = 16.0
sigma_mm = { brp_x_mm = 2.96, brp_y_mm = 0.76, grip_x_mm = 1.68, grip_y_mm = 1.27 }

[[surveys.trials]]
label = "460mm"
brp_angle_delta_deg = 0.0
verdict = "balanced"
note = "anchor"
"#,
    );

    let (catalog, _) = load_data_dir(&dir.path).unwrap();
    let bar = catalog.handlebar("survey-bar").unwrap();
    assert!(
        bar.provenance
            .iter()
            .any(|p| p.owner == "lower_cup assumed-cup" && p.field == "stack_mm")
    );
    assert!(
        !bar.provenance
            .iter()
            .any(|p| p.field == "min_post_insertion_mm" || p.field == "max_post_insertion_mm")
    );

    // Even when the build swaps in a fully cited lower cup, the survey's assumed lower cup
    // entered the survey-derived handlebar's pitch transfer and stays in build_assumptions.
    let assumed_with_cited_cup = catalog
        .build_assumptions(BuildPartIds {
            frame_id: "f1",
            size: "L",
            bottom_bracket_id: "bb1",
            lower_headset_cup_id: "cited-cup",
            upper_headset_id: "upper1",
            fork_id: "fork1",
            rear_wheel_id: "wheel1",
            front_wheel_id: "wheel1",
            seatpost_id: "post1",
            saddle_id: "saddle1",
            stem_id: "stem1",
            handlebar_id: "survey-bar",
        })
        .unwrap();
    let pairs: Vec<(&str, &str)> = assumed_with_cited_cup
        .iter()
        .map(|a| (a.owner.as_str(), a.field.as_str()))
        .collect();
    assert_eq!(
        pairs,
        vec![
            ("frame f1 L", "min_post_insertion_mm"),
            ("frame f1 L", "max_post_insertion_mm"),
            ("lower_cup assumed-cup", "stack_mm"),
        ]
    );

    // Using the same assumed lower cup on the build deduplicates the entry rather than listing it twice.
    let assumed_with_same_cup = catalog
        .build_assumptions(BuildPartIds {
            frame_id: "f1",
            size: "L",
            bottom_bracket_id: "bb1",
            lower_headset_cup_id: "assumed-cup",
            upper_headset_id: "upper1",
            fork_id: "fork1",
            rear_wheel_id: "wheel1",
            front_wheel_id: "wheel1",
            seatpost_id: "post1",
            saddle_id: "saddle1",
            stem_id: "stem1",
            handlebar_id: "survey-bar",
        })
        .unwrap();
    let same_pairs: Vec<(&str, &str)> = assumed_with_same_cup
        .iter()
        .map(|a| (a.owner.as_str(), a.field.as_str()))
        .collect();
    assert_eq!(same_pairs, pairs);
}

#[test]
fn load_data_dir_rejects_unknown_survey_part_references() {
    for (case, parts_block, expected_msg) in [
        (
            "unknown frame_id",
            r#"
frame_id = "missing-frame"
size = "L"
fork_id = "fork1"
lower_headset_cup_id = "cited-cup"
wheel_id = "wheel1"
seatpost_id = "post1"
"#,
            "unknown frame",
        ),
        (
            "unknown size",
            r#"
frame_id = "f1"
size = "XXL"
fork_id = "fork1"
lower_headset_cup_id = "cited-cup"
wheel_id = "wheel1"
seatpost_id = "post1"
"#,
            "unknown size",
        ),
        (
            "unknown fork_id",
            r#"
frame_id = "f1"
size = "L"
fork_id = "missing-fork"
lower_headset_cup_id = "cited-cup"
wheel_id = "wheel1"
seatpost_id = "post1"
"#,
            "unknown fork",
        ),
        (
            "unknown lower_headset_cup_id",
            r#"
frame_id = "f1"
size = "L"
fork_id = "fork1"
lower_headset_cup_id = "missing-cup"
wheel_id = "wheel1"
seatpost_id = "post1"
"#,
            "unknown lower_headset_cup",
        ),
        (
            "unknown wheel_id",
            r#"
frame_id = "f1"
size = "L"
fork_id = "fork1"
lower_headset_cup_id = "cited-cup"
wheel_id = "missing-wheel"
seatpost_id = "post1"
"#,
            "unknown wheel",
        ),
        (
            "unknown seatpost_id",
            r#"
frame_id = "f1"
size = "L"
fork_id = "fork1"
lower_headset_cup_id = "cited-cup"
wheel_id = "wheel1"
seatpost_id = "missing-post"
"#,
            "unknown seatpost",
        ),
    ] {
        let dir = TempDataDir::new("unknown-survey-part");
        write_minimal_catalog_files(&dir);
        dir.write(
            "surveys.toml",
            &format!(
                r#"
[[surveys]]
id = "s1"
date = "2026-11-30"
source = "src"

[surveys.parts]
{parts_block}

[surveys.measurements]
static_brp_mm = {{ x_mm = -221.39, y_mm = 725.33 }}
static_grip_mm = {{ x_mm = 444.30, y_mm = 748.65 }}
static_clamp_to_grip_mm = {{ x_mm = -58.68, y_mm = 35.99 }}
fork_seated_sag_mm = 16.0
sigma_mm = {{ brp_x_mm = 2.96, brp_y_mm = 0.76, grip_x_mm = 1.68, grip_y_mm = 1.27 }}

[[surveys.trials]]
label = "460mm"
brp_angle_delta_deg = 0.0
verdict = "balanced"
note = "anchor"
"#
            ),
        );

        let err = load_data_dir(&dir.path).unwrap_err();
        assert!(
            matches!(err, DataError::Schema(_)),
            "{case}: expected DataError::Schema, got {err:?}"
        );
        assert!(
            err.to_string().contains(expected_msg),
            "{case}: expected {expected_msg:?} in {err}"
        );
    }
}
