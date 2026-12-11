//! Catalog parts keep each spec's pure geometry and out-of-band input provenance.

use std::path::Path;

use bike::{Deg, LowerCupStandard, Mm, StemSpec};
use bike::{ReachDimension, SeatTubeDimension};
use data::{
    BuildPartIds, Catalog, FieldOrigin, InputProvenance, MakerKind, Surveys, TrialVerdict,
    load_data_dir,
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
