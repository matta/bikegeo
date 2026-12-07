//! Catalog frames keep each chart's published form and per-value provenance.

use std::path::Path;

use bikegeo_core::parts::{ReachDimension, SeatTubeDimension};
use bikegeo_core::provenance::Provenance;
use bikegeo_core::units::Mm;
use bikegeo_data::Catalog;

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
    assert_eq!(ett.value, Mm(639.0));
    assert_eq!(ett.provenance, Provenance::Published);
    assert_eq!(source(ett.source), Some("seven-rev2-spec"));

    let SeatTubeDimension::CenterToCenter {
        center_to_center,
        top_offset,
    } = chart.seat_tube
    else {
        panic!("seat tube form {:?}", chart.seat_tube);
    };
    assert_eq!(center_to_center.value, Mm(460.0));
    assert_eq!(center_to_center.provenance, Provenance::Published);
    assert_eq!(top_offset.value, Mm(45.0));
    assert_eq!(
        source(top_offset.source),
        Some("seven-seat-tube-convention")
    );

    assert_eq!(chart.stack.provenance, Provenance::Derived);
    assert_eq!(source(chart.stack.source), Some("seven-rev1-stack"));

    assert_eq!(chart.min_frame_insertion.value, Mm(0.0));
    assert_eq!(chart.min_frame_insertion.provenance, Provenance::Assumed);
    assert_eq!(chart.min_frame_insertion.source, None);
}
