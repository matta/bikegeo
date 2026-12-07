//! Catalog parts keep each spec's published form and per-value provenance.

use std::path::Path;

use bikegeo_core::parts::{ReachDimension, SeatTubeDimension};
use bikegeo_core::provenance::Provenance;
use bikegeo_core::units::{Mm, SagPct};
use bikegeo_data::{Catalog, RiderFit};

#[test]
fn seven_rev2_chart_keeps_published_forms_and_provenance() {
    let data_dir = Path::new(env!("CARGO_MANIFEST_DIR")).join("../../data");
    let catalog = Catalog::load_dir(&data_dir).unwrap();
    let chart = catalog
        .frame("seven-custom-rev2", "Custom")
        .unwrap()
        .spec()
        .chart();
    let source = |id: Option<_>| id.map(|id| catalog.sources.get(id).id.as_str());

    let ReachDimension::EffectiveTopTube(ett) = chart.reach else {
        panic!("reach form {:?}", chart.reach);
    };
    assert_eq!(ett.value, Mm::from_const(639.0));
    assert_eq!(ett.provenance, Provenance::Published);
    assert_eq!(source(ett.source), Some("seven-rev2-spec"));

    let SeatTubeDimension::CenterToCenter {
        center_to_center,
        top_offset,
    } = chart.seat_tube
    else {
        panic!("seat tube form {:?}", chart.seat_tube);
    };
    assert_eq!(center_to_center.value, Mm::from_const(460.0));
    assert_eq!(center_to_center.provenance, Provenance::Published);
    assert_eq!(top_offset.value, Mm::from_const(45.0));
    assert_eq!(
        source(top_offset.source),
        Some("seven-seat-tube-convention")
    );

    assert_eq!(chart.stack.provenance, Provenance::Derived);
    assert_eq!(source(chart.stack.source), Some("seven-rev1-stack"));

    assert_eq!(chart.min_frame_insertion.value, Mm::from_const(0.0));
    assert_eq!(chart.min_frame_insertion.provenance, Provenance::Assumed);
    assert_eq!(chart.min_frame_insertion.source, None);
}

#[test]
fn sid_fork_keeps_measured_a2c_and_assumed_sag() {
    let data_dir = Path::new(env!("CARGO_MANIFEST_DIR")).join("../../data");
    let catalog = Catalog::load_dir(&data_dir).unwrap();
    let spec = catalog.fork("sid_d1_110_sag15").unwrap().spec();
    let source = |id: Option<_>| id.map(|id| catalog.sources.get(id).id.as_str());

    assert_eq!(spec.static_a2c().value, Mm::from_const(514.5));
    assert_eq!(spec.static_a2c().provenance, Provenance::Measured);
    assert_eq!(
        source(spec.static_a2c().source),
        Some("fenrir-survey-2026-11-30")
    );
    assert_eq!(spec.rake().provenance, Provenance::Published);

    let suspension = spec.sag().expect("SID is a suspension fork");
    assert_eq!(suspension.travel.provenance, Provenance::Published);
    assert_eq!(suspension.sag.value, SagPct::new(15.0).unwrap());
    assert_eq!(suspension.sag.provenance, Provenance::Assumed);
    assert_eq!(source(suspension.sag.source), Some("rockshox-sid-d1"));
}

#[test]
fn drop_best_post_keeps_bench_measurements_and_derived_sag() {
    let data_dir = Path::new(env!("CARGO_MANIFEST_DIR")).join("../../data");
    let catalog = Catalog::load_dir(&data_dir).unwrap();
    let spec = catalog
        .seatpost("redshift_shockstop_pro_drop_best")
        .unwrap()
        .spec();
    let source = |id: Option<_>| id.map(|id| catalog.sources.get(id).id.as_str());

    assert_eq!(spec.total_length().value, Mm::from_const(357.0));
    assert_eq!(spec.total_length().provenance, Provenance::Measured);
    assert_eq!(
        source(spec.total_length().source),
        Some("redshift-drop-best-bench")
    );
    assert_eq!(spec.setback().provenance, Provenance::Derived);
    assert_eq!(spec.min_insertion().provenance, Provenance::Derived);
    assert_eq!(spec.max_insertion().provenance, Provenance::Published);

    let sag = spec.sag().expect("ShockStop is a linkage post");
    assert_eq!(sag.along_shaft.value, Mm::from_const(-4.3));
    assert_eq!(sag.along_shaft.provenance, Provenance::Derived);
    assert_eq!(source(sag.rearward.source), Some("redshift-shockstop-pro"));
}

#[test]
fn sqlab_saddle_keeps_owner_measurements_and_assumed_pitch() {
    let data_dir = Path::new(env!("CARGO_MANIFEST_DIR")).join("../../data");
    let catalog = Catalog::load_dir(&data_dir).unwrap();
    let m = catalog.saddle.spec().measurements();
    let source = |id: Option<_>| id.map(|id| catalog.sources.get(id).id.as_str());

    assert_eq!(m.rail_center_to_brp.value, Mm::from_const(20.0));
    assert_eq!(m.rail_center_to_brp.provenance, Provenance::Measured);
    assert_eq!(source(m.rail_center_to_brp.source), Some("sqlab-610-owner"));
    // TODO: docs/SQLAB_SADDLE.md computes this elevation from two bench-height
    // ranges, so it is derived. Change this with the record in v2/data/cockpit.toml.
    assert_eq!(m.sit_bones_elevation.provenance, Provenance::Measured);
    assert_eq!(m.level_rail_pitch.provenance, Provenance::Assumed);
    assert_eq!(source(m.level_rail_pitch.source), Some("sqlab-610-owner"));
}

#[test]
fn survey_handlebar_is_derived_from_the_fenrir_survey() {
    let data_dir = Path::new(env!("CARGO_MANIFEST_DIR")).join("../../data");
    let catalog = Catalog::load_dir(&data_dir).unwrap();
    let rider_fit = RiderFit::load_file(&data_dir.join("rider_fit.toml")).unwrap();
    let session = rider_fit.resolve_survey_session(&catalog).unwrap();
    let v = session.handlebar.spec().clamp_to_grip();

    assert_eq!(v.provenance, Provenance::Derived);
    assert_eq!(
        v.source.map(|id| catalog.sources.get(id).id.as_str()),
        Some("fenrir-survey-2026-11-30")
    );
    // The seated vector is the static one rotated, so its length is unchanged.
    let static_len = (58.68_f64).hypot(35.99);
    assert!((v.value.norm().value() - static_len).abs() < 1e-9);
}

#[test]
fn lower_cups_keep_their_stack_provenance() {
    let data_dir = Path::new(env!("CARGO_MANIFEST_DIR")).join("../../data");
    let catalog = Catalog::load_dir(&data_dir).unwrap();

    let default = catalog
        .frame("seven-custom-rev2", "Custom")
        .unwrap()
        .default_lower_cup()
        .spec()
        .stack();
    assert_eq!(default.value, Mm::from_const(12.0));
    assert_eq!(default.provenance, Provenance::Assumed);
    assert_eq!(default.source, None);

    let rider_fit = RiderFit::load_file(&data_dir.join("rider_fit.toml")).unwrap();
    let survey = rider_fit
        .resolve_survey_session(&catalog)
        .unwrap()
        .lower_cup
        .spec()
        .stack();
    assert_eq!(survey.value, Mm::from_const(12.25));
    assert_eq!(survey.provenance, Provenance::Published);
    assert_eq!(
        survey.source.map(|id| catalog.sources.get(id).id.as_str()),
        Some("wolf-tooth-headset")
    );
}
