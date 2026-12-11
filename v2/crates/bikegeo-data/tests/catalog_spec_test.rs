//! Catalog parts keep each spec's pure geometry and out-of-band input provenance.

use std::path::Path;

use bikegeo_core::{Deg, Mm, SagPct, StemSpec};
use bikegeo_core::{ReachDimension, SeatTubeDimension};
use bikegeo_data::{Catalog, FieldOrigin, InputProvenance, RiderFit};

fn load_catalog() -> Catalog {
    let data_dir = Path::new(env!("CARGO_MANIFEST_DIR")).join("../../data");
    Catalog::load_dir(&data_dir).unwrap()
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
fn seven_rev2_chart_keeps_published_forms_and_citations() {
    let catalog = load_catalog();
    let entry = &catalog.frames[&("seven-custom-rev2".into(), "Custom".into())];
    let chart = entry.frame.spec().chart();

    let ReachDimension::EffectiveTopTube(ett) = chart.reach else {
        panic!("reach form {:?}", chart.reach);
    };
    assert_eq!(ett, Mm::from_const(639.0));
    assert_eq!(
        origin_of(&entry.provenance, "effective_top_tube_mm"),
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
        origin_of(&entry.provenance, "seat_tube_top_offset_mm"),
        &FieldOrigin::Cited {
            sources: vec!["seven-seat-tube-convention".into()],
            note: None,
        }
    );

    assert!(matches!(
        origin_of(&entry.provenance, "stack_mm"),
        FieldOrigin::Cited { sources, note: Some(_) }
            if sources == &["seven-rev2-spec", "seven-rev1-stack"]
    ));

    // Omitting min_frame_insertion_mm defaults to 0 mm without fabricating an assumed entry.
    assert_eq!(chart.min_frame_insertion, Mm::ZERO);
    assert!(
        entry
            .provenance
            .iter()
            .all(|p| p.field != "min_frame_insertion_mm")
    );
}

#[test]
fn fenrir_rear_chip_keeps_published_endpoints_and_dual_source_reconstruction() {
    let catalog = load_catalog();
    let entry = &catalog.frames[&("otso-fenrir-stainless-rear".into(), "L".into())];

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
fn sid_forks_keep_survey_a2c_citations_and_treat_sag_as_setting() {
    let catalog = load_catalog();
    let sid_110 = &catalog.forks["sid_d1_110_sag15"];
    let spec = sid_110.fork.spec();

    assert_eq!(spec.static_a2c(), Mm::from_const(514.5));
    assert_eq!(
        spec.sag().expect("SID is a suspension fork").sag,
        SagPct::new(15.0).unwrap()
    );
    assert_eq!(
        origin_of(&sid_110.provenance, "static_a2c_mm"),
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
    assert!(sid_110.provenance.iter().all(|p| p.field != "sag_pct"));

    let sid_100 = &catalog.forks["sid_d1_100_sag15"];
    assert!(matches!(
        origin_of(&sid_100.provenance, "static_a2c_mm"),
        FieldOrigin::Cited { sources, note: Some(_) }
            if sources == &["fenrir-survey-2026-11-30", "rockshox-sid-d1"]
    ));
}

#[test]
fn drop_best_post_and_sqlab_saddle_cite_sources_cleanly() {
    let catalog = load_catalog();
    let post = &catalog.seatposts["redshift_shockstop_pro_drop_best"];
    assert_eq!(post.seatpost.spec().total_length(), Mm::from_const(357.0));
    assert_eq!(
        origin_of(&post.provenance, "total_length_mm"),
        &FieldOrigin::Cited {
            sources: vec!["redshift-drop-best-bench".into()],
            note: None,
        }
    );
    assert_eq!(
        origin_of(&post.provenance, "sag_along_shaft_mm"),
        &FieldOrigin::Cited {
            sources: vec!["redshift-shockstop-pro".into()],
            note: None,
        }
    );

    let m = catalog.saddle.spec().measurements();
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
            origin_of(&catalog.saddle_provenance, field),
            &FieldOrigin::Cited {
                sources: vec!["sqlab-610-owner".into()],
                note: None,
            },
            "{field}"
        );
    }
    assert!(matches!(
        origin_of(&catalog.saddle_provenance, "level_rail_pitch_deg"),
        FieldOrigin::Assumed { .. }
    ));
}

#[test]
fn survey_session_keeps_leaf_provenance_without_lossy_merging() {
    let data_dir = Path::new(env!("CARGO_MANIFEST_DIR")).join("../../data");
    let catalog = Catalog::load_dir(&data_dir).unwrap();
    let rider_fit = RiderFit::load_file(&data_dir.join("rider_fit.toml")).unwrap();
    let session = rider_fit.resolve_survey_session(&catalog).unwrap();

    // The seated handlebar vector is rotated from the static survey readings, preserving norm.
    let v = session.handlebar.spec().clamp_to_grip();
    let static_len = (58.68_f64).hypot(35.99);
    assert!((v.norm().value() - static_len).abs() < 1e-9);

    assert_eq!(
        origin_of(&session.provenance, "lower_cup.stack_mm"),
        &FieldOrigin::Cited {
            sources: vec!["wolf-tooth-headset".into()],
            note: None,
        }
    );
    assert_eq!(
        origin_of(&session.provenance, "fork.travel_mm"),
        &FieldOrigin::Cited {
            sources: vec!["rockshox-sid-d1".into()],
            note: None,
        }
    );
    for survey_field in [
        "fork.static_a2c_mm",
        "fork.seated_sag_mm",
        "static_clamp_to_grip_dx_mm",
        "static_clamp_to_grip_dy_mm",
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

    let assumed = session.assumptions();
    assert_eq!(assumed.len(), 1);
    assert_eq!(assumed[0].field, "wheel_radius_mm");
}

#[test]
fn build_assumptions_lists_active_build_estimates_and_excludes_settings_and_other_parts() {
    let catalog = load_catalog();
    let assumed = catalog
        .build_assumptions(
            "surly-krampus",
            "XL",
            "sid_d1_110_sag15",
            "redshift_shockstop_pro",
        )
        .unwrap();

    let pairs: Vec<(&str, &str)> = assumed
        .iter()
        .map(|a| (a.owner.as_str(), a.field.as_str()))
        .collect();
    assert_eq!(
        pairs,
        vec![
            ("frame surly-krampus XL", "default_lower_cup.stack_mm"),
            ("cockpit defaults", "upper_stack_mm"),
            ("cockpit defaults", "stem_clamp_height_mm"),
            ("cockpit defaults", "wheel_radius_mm"),
            ("saddle sqlab_610", "level_rail_pitch_deg"),
        ]
    );
}

#[test]
fn generic_setback_seatposts_load_dimensions_and_assumptions() {
    let catalog = load_catalog();
    for (id, expected_setback) in [
        ("setback_0", 0.0),
        ("setback_15", 15.0),
        ("setback_25", 25.0),
    ] {
        let entry = &catalog.seatposts[id];
        let spec = entry.seatpost.spec();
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
