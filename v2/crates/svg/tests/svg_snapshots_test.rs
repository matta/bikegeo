//! Golden-file snapshot tests for the SVG renderers.

use std::path::Path;

use bike::{
    BikeLoad, BikeParts, BrpParallelogram, CockpitReach, ComparisonOverlay,
    DynamicBikeOverlayEntry, ExplodeOptions, FeatureName, FitGoals, FitOutcome, FitTargetOverlay,
    LayerStyle, LoadState, OverlayAlignment, Point, TargetEllipse, Vector, ViewRegion, World,
    assemble_bike, assembled_view, bike_sketches, compare_bikes_view, eccentric_bb_range_overlay,
    exploded_view, fit, static_dynamic_overlay, subtree_view,
};
use bike::{
    BottomBracketSetting, FitEnvelopeOverlay, ForkReference, FrameEnvelope, SagCurve,
    SagSensitivity, TrialLandmark, fit_envelope_overlay_view, sag_sensitivity_plot,
};
use bike::{
    BottomBracketSpec, Heading, Steerer, Stem, UpperHeadsetSpec, WheelSpec,
    bottom_bracket_features, fork_features, frame_features, handlebar_features, lower_cup_features,
    saddle_features, saddle_sketch, seatpost_clamp_head_features, seatpost_clamp_head_sketch,
    seatpost_cradle_features, seatpost_cradle_sketch, seatpost_features, seatpost_shaft_features,
    seatpost_shaft_sketch, stem_features, upper_headset_features, wheel_features,
};
use bike::{Configuration, JointValue, LinkSketches, Load, place};
use bike::{Connection, FeatureAttachment, PartLink, build_bike_tree, place_on_ground};
use bike::{Deg, Mm, SagPct};
use data::{Catalog, RiderFit};
use svg::{
    LayoutTier, render_feature_view_with_layout, render_ground_placement_with_layout,
    render_plot_with_layout, render_scene_with_layout, render_tree_placement_with_layout,
};

fn assert_or_update_snapshot(path: &Path, actual: &str) {
    assert!(actual.starts_with("<svg "), "missing <svg header");
    assert!(
        actual.trim_end().ends_with("</svg>"),
        "missing </svg> footer"
    );
    assert!(!actual.contains("NaN"), "SVG contains NaN");
    assert!(!actual.contains("inf"), "SVG contains inf");

    if std::env::var("UPDATE_SNAPSHOTS").as_deref() == Ok("1") {
        if let Some(parent) = path.parent() {
            std::fs::create_dir_all(parent).unwrap();
        }
        std::fs::write(path, actual).unwrap();
        return;
    }

    let expected = std::fs::read_to_string(path).unwrap_or_else(|e| {
        panic!(
            "missing snapshot {}: {e} (run with UPDATE_SNAPSHOTS=1)",
            path.display()
        )
    });
    assert_eq!(
        actual,
        expected,
        "SVG snapshot mismatch at {} (run with UPDATE_SNAPSHOTS=1 to update)",
        path.display()
    );
}

#[test]
fn golden_svg_snapshots_are_deterministic_and_valid() {
    let workspace_dir = Path::new(env!("CARGO_MANIFEST_DIR")).join("../..");
    let data_dir = workspace_dir.join("data");
    let catalog = Catalog::load_dir(&data_dir).unwrap();
    let rider_fit = RiderFit::load_file(&data_dir.join("rider_fit.toml")).unwrap();
    let session = rider_fit.resolve_survey_session(&catalog).unwrap();
    let stock_post = catalog.seatpost("redshift_shockstop_pro").unwrap();

    let specs = [
        (
            "Otso Fenrir L (rear chip, SID 110 @15%)",
            "otso-fenrir-stainless-rear",
            "L",
            "sid_d1_110_sag15",
            true,
        ),
        (
            "Surly Krampus XL (SID 110 @20%)",
            "surly-krampus",
            "XL",
            "sid_d1_110_sag20",
            false,
        ),
        (
            "Seven Rev 2 Custom (SID 100 @15%)",
            "seven-custom-rev2",
            "Custom",
            "sid_d1_100_sag15",
            false,
        ),
    ];

    let anchor_target = session.coupled_anchor;
    let brp_height = anchor_target.brp.height;
    let upper_headset = UpperHeadsetSpec::new(catalog.defaults.upper_stack).unwrap();
    let wheel = WheelSpec::new(catalog.defaults.wheel_radius).unwrap();

    let mut frame_overlays = Vec::new();
    for (idx, &(label, frame_id, size, fork_id, show_tubes)) in specs.iter().enumerate() {
        let frame = catalog.frame_entry(frame_id, size).unwrap();
        let fork = catalog.fork_entry(fork_id).unwrap();
        let mut trees = Vec::with_capacity(catalog.stems.len());
        let mut dynamic_load = None;
        for stem in &catalog.stems {
            let assembled = assemble_bike(
                &BikeParts {
                    frame: frame.frame.spec(),
                    bottom_bracket: BottomBracketSpec::concentric(),
                    lower_cup: frame.default_lower_cup.spec(),
                    upper_headset,
                    fork: fork.fork.spec(),
                    rear_wheel: wheel,
                    front_wheel: wheel,
                    seatpost: stock_post.spec(),
                    saddle: catalog.saddle.spec(),
                    stem: stem.spec(),
                    handlebar: session.handlebar.spec(),
                },
                fork.sag,
                catalog.defaults.max_spacers,
            )
            .unwrap();
            if dynamic_load.is_none() {
                dynamic_load = Some(assembled.dynamic_load);
            }
            trees.push(assembled.tree);
        }
        let dynamic_load = dynamic_load.unwrap();
        let brp = BrpParallelogram::from_tree(
            &trees[0],
            &dynamic_load,
            catalog.defaults.dynamic_rail_pitch,
            None,
        )
        .unwrap();
        let cockpit = CockpitReach::from_trees(
            &trees,
            &dynamic_load,
            Heading::new(Deg::ZERO),
            None,
            catalog.defaults.spacer_step,
        )
        .unwrap();
        let stem_segments = cockpit
            .stem_segments()
            .into_iter()
            .map(|(_, a, b)| (Point::origin() + a, Point::origin() + b))
            .collect();
        let anchor_tubes = if show_tubes {
            let cfg = Configuration::new(vec![
                (
                    "seat_insertion".into(),
                    JointValue::Distance(trees[0].slide_limits("seat_insertion").unwrap().0),
                ),
                ("saddle_tilt".into(), JointValue::Angle(Deg::ZERO)),
                ("rail_offset".into(), JointValue::Distance(Mm::ZERO)),
                ("stem_spacers".into(), JointValue::Distance(Mm::ZERO)),
                ("bar_clamp".into(), JointValue::Angle(Deg::ZERO)),
            ])
            .unwrap();
            let placed = place_on_ground(&trees[0], &cfg, &dynamic_load).unwrap();
            Some(FrameEnvelope::tubes_from_placement(&placed).unwrap())
        } else {
            None
        };
        frame_overlays.push(FrameEnvelope {
            label: label.to_string(),
            color_index: idx,
            brp_corners: brp.corners().map(|v| Point::origin() + v),
            stem_segments,
            anchor_tubes,
        });
    }

    let t460 = rider_fit
        .trials
        .iter()
        .find(|t| t.label == "460mm")
        .unwrap();
    let t455 = rider_fit
        .trials
        .iter()
        .find(|t| t.label == "455mm")
        .unwrap();
    let p460 = anchor_target.shift_brp_angle(t460.brp_angle_delta);
    let p455 = anchor_target.shift_brp_angle(t455.brp_angle_delta);

    let overlay = FitEnvelopeOverlay {
        title: "BB-Anchored Fit-Envelope Overlay (Redshift ShockStop PRO)".into(),
        load_state: LoadState::Dynamic,
        brp_height,
        frames: frame_overlays,
        landmarks: vec![
            TrialLandmark {
                label: "460mm balanced".into(),
                point: Point::origin() + p460.brp_offset(),
                brp_angle: p460.brp.brp_angle,
            },
            TrialLandmark {
                label: "455mm trial".into(),
                point: Point::origin() + p455.brp_offset(),
                brp_angle: p455.brp.brp_angle,
            },
        ],
        uncertainty_center: Point::origin()
            + session
                .fit_frame
                .offset_to(session.dynamic_brp)
                .unwrap()
                .vector(),
        sigma_brp_x: session.uncertainty.brp_x,
        sigma_brp_y: session.uncertainty.brp_y,
        target_grip: Point::origin() + anchor_target.grip_offset(),
        grip_ellipse: Some(rider_fit.grip_oval),
    };

    let overlay_scene = fit_envelope_overlay_view(&overlay).unwrap();
    let (overlay_svg, overlay_report) = render_scene_with_layout(&overlay_scene);
    assert_eq!(overlay_report.overlap_count, 0);
    assert_eq!(overlay_report.leader_box_overlaps, 0);
    assert_ne!(overlay_report.tier, LayoutTier::DegradedBackstop);
    assert!(overlay_svg.contains("State: Dynamic"));
    assert!(overlay_svg.contains("Target HandGrip = (453.8, 743.0) mm"));
    assert!(overlay_svg.contains("Surly Krampus XL"));
    assert!(overlay_svg.contains("Seven Rev 2 Custom"));
    assert!(overlay_svg.contains("460mm balanced"));
    assert_or_update_snapshot(
        &workspace_dir.join("tests/snapshots/bb_fit_envelope_overlay.svg"),
        &overlay_svg,
    );

    // Fork-A2C / Sag Sensitivity Chart
    let a2c_samples: Vec<Mm> = (475..=515)
        .map(|x| Mm::try_new(x as f64).unwrap())
        .collect();
    let sag_specs = [
        (
            "Otso Fenrir L (rear chip)",
            "otso-fenrir-stainless-rear",
            "L",
        ),
        ("Surly Krampus XL", "surly-krampus", "XL"),
        ("Seven Rev 2 Custom", "seven-custom-rev2", "Custom"),
    ];
    let mut curves = Vec::new();
    for (idx, &(label, frame_id, size)) in sag_specs.iter().enumerate() {
        let frame = catalog.frame_entry(frame_id, size).unwrap();
        curves.push(
            SagCurve::sweep(
                label,
                idx,
                frame.frame.spec(),
                BottomBracketSetting::Concentric,
                frame.default_lower_cup.spec(),
                Mm::from_const(44.0),
                Steerer::Tapered,
                catalog.defaults.wheel_radius,
                stock_post.spec(),
                catalog.saddle.spec(),
                catalog.defaults.dynamic_rail_pitch,
                brp_height,
                &a2c_samples,
            )
            .unwrap(),
        );
    }

    let sag = SagSensitivity {
        title: "Fork Dynamic A2C vs. Reachable BRP Angle".into(),
        load_state: LoadState::Dynamic,
        brp_height,
        a2c_range: (Mm::from_const(475.0), Mm::from_const(515.0)),
        target_band_label: "Target band 460–455 mm".into(),
        target_angle_band: (p460.brp.brp_angle, p455.brp.brp_angle),
        curves,
        fork_markers: vec![
            ForkReference {
                label: "Krampus 483".into(),
                dynamic_a2c: Mm::from_const(483.0),
            },
            ForkReference {
                label: "SID 100 @15% (489.5)".into(),
                dynamic_a2c: Mm::from_const(489.5),
            },
            ForkReference {
                label: "ENVE 492".into(),
                dynamic_a2c: Mm::from_const(492.0),
            },
            ForkReference {
                label: "SID 110 @20% (492.5)".into(),
                dynamic_a2c: Mm::from_const(492.5),
            },
            ForkReference {
                label: "SID 110 @15% (498.0)".into(),
                dynamic_a2c: Mm::from_const(498.0),
            },
        ],
    };

    let sag_plot = sag_sensitivity_plot(&sag).unwrap();
    let (sag_svg, sag_report) = render_plot_with_layout(&sag_plot);
    assert_eq!(sag_report.overlap_count, 0);
    assert_eq!(sag_report.leader_box_overlaps, 0);
    assert_ne!(sag_report.tier, LayoutTier::DegradedBackstop);
    assert!(sag_svg.contains("Target band 460–455 mm"));
    assert!(sag_svg.contains("SID 110 @20%"));
    assert!(sag_svg.contains("BRP Angle"));
    assert!(!sag_svg.contains("Seat Angle"));
    assert_or_update_snapshot(
        &workspace_dir.join("tests/snapshots/fork_a2c_sag_sensitivity.svg"),
        &sag_svg,
    );
}

#[test]
fn stem_feature_view_snapshot() {
    let workspace_dir = Path::new(env!("CARGO_MANIFEST_DIR")).join("../..");
    let catalog = Catalog::load_dir(&workspace_dir.join("data")).unwrap();
    let stem = catalog
        .stems
        .iter()
        .find(|s| s.length() == Mm::from_const(80.0) && s.angle() == Deg::from_const(-6.0))
        .expect("catalog has an 80 mm -6° stem");
    let (svg, report) =
        render_feature_view_with_layout("Stem 80 mm, -6° (catalog)", &stem_features(&stem.spec()));
    assert_eq!(report.overlap_count, 0);
    assert_eq!(report.leader_box_overlaps, 0);
    assert_ne!(report.tier, LayoutTier::DegradedBackstop);
    assert_or_update_snapshot(
        &workspace_dir.join("tests/snapshots/stem_features.svg"),
        &svg,
    );
}

#[test]
fn frame_feature_view_snapshot() {
    let workspace_dir = Path::new(env!("CARGO_MANIFEST_DIR")).join("../..");
    let catalog = Catalog::load_dir(&workspace_dir.join("data")).unwrap();
    let frame = catalog.frame("seven-custom-rev2", "Custom").unwrap();
    let (svg, report) = render_feature_view_with_layout(
        "Seven custom Rev 2 frame (catalog)",
        &frame_features(&frame.spec()),
    );
    assert_eq!(report.overlap_count, 0);
    assert_eq!(report.leader_box_overlaps, 0);
    assert_ne!(report.tier, LayoutTier::DegradedBackstop);
    assert_or_update_snapshot(
        &workspace_dir.join("tests/snapshots/frame_features.svg"),
        &svg,
    );
}

#[test]
fn fork_feature_view_snapshot() {
    let workspace_dir = Path::new(env!("CARGO_MANIFEST_DIR")).join("../..");
    let catalog = Catalog::load_dir(&workspace_dir.join("data")).unwrap();
    let fork = catalog.fork("sid_d1_110_sag15").unwrap();
    let (svg, report) = render_feature_view_with_layout(
        "RockShox SID D1 110 mm fork (catalog)",
        &fork_features(&fork.spec()),
    );
    assert_eq!(report.overlap_count, 0);
    assert_eq!(report.leader_box_overlaps, 0);
    assert_ne!(report.tier, LayoutTier::DegradedBackstop);
    assert_or_update_snapshot(
        &workspace_dir.join("tests/snapshots/fork_features.svg"),
        &svg,
    );
}

#[test]
fn seatpost_feature_view_snapshot() {
    let workspace_dir = Path::new(env!("CARGO_MANIFEST_DIR")).join("../..");
    let catalog = Catalog::load_dir(&workspace_dir.join("data")).unwrap();
    let post = catalog
        .seatpost("redshift_shockstop_pro_drop_best")
        .unwrap();
    let (svg, report) = render_feature_view_with_layout(
        "Redshift ShockStop PRO + FAIR Drop Best seatpost (catalog)",
        &seatpost_features(&post.spec()),
    );
    assert_eq!(report.overlap_count, 0);
    assert_eq!(report.leader_box_overlaps, 0);
    assert_ne!(report.tier, LayoutTier::DegradedBackstop);
    assert_or_update_snapshot(
        &workspace_dir.join("tests/snapshots/seatpost_features.svg"),
        &svg,
    );
}

#[test]
fn saddle_feature_view_snapshot() {
    let workspace_dir = Path::new(env!("CARGO_MANIFEST_DIR")).join("../..");
    let catalog = Catalog::load_dir(&workspace_dir.join("data")).unwrap();
    let (svg, report) = render_feature_view_with_layout(
        "SQlab 610 Ergolux Active 2.1 saddle (catalog)",
        &saddle_features(&catalog.saddle.spec()),
    );
    assert_eq!(report.overlap_count, 0);
    assert_eq!(report.leader_box_overlaps, 0);
    assert_ne!(report.tier, LayoutTier::DegradedBackstop);
    assert_or_update_snapshot(
        &workspace_dir.join("tests/snapshots/saddle_features.svg"),
        &svg,
    );
}

#[test]
fn handlebar_feature_view_snapshot() {
    let workspace_dir = Path::new(env!("CARGO_MANIFEST_DIR")).join("../..");
    let data_dir = workspace_dir.join("data");
    let catalog = Catalog::load_dir(&data_dir).unwrap();
    let session = RiderFit::load_file(&data_dir.join("rider_fit.toml"))
        .unwrap()
        .resolve_survey_session(&catalog)
        .unwrap();
    let (svg, report) = render_feature_view_with_layout(
        "Tumbleweed Persuader 20° handlebar (Fenrir survey)",
        &handlebar_features(&session.handlebar.spec()),
    );
    assert_eq!(report.overlap_count, 0);
    assert_eq!(report.leader_box_overlaps, 0);
    assert_ne!(report.tier, LayoutTier::DegradedBackstop);
    assert_or_update_snapshot(
        &workspace_dir.join("tests/snapshots/handlebar_features.svg"),
        &svg,
    );
}

#[test]
fn lower_cup_feature_view_snapshot() {
    let workspace_dir = Path::new(env!("CARGO_MANIFEST_DIR")).join("../..");
    let data_dir = workspace_dir.join("data");
    let catalog = Catalog::load_dir(&data_dir).unwrap();
    let session = RiderFit::load_file(&data_dir.join("rider_fit.toml"))
        .unwrap()
        .resolve_survey_session(&catalog)
        .unwrap();
    let (svg, report) = render_feature_view_with_layout(
        "EC44 lower cup, 12.25 mm stack (Fenrir survey)",
        &lower_cup_features(&session.lower_cup.spec()),
    );
    assert_eq!(report.overlap_count, 0);
    assert_eq!(report.leader_box_overlaps, 0);
    assert_ne!(report.tier, LayoutTier::DegradedBackstop);
    assert_or_update_snapshot(
        &workspace_dir.join("tests/snapshots/lower_cup_features.svg"),
        &svg,
    );
}

fn front_frameset_parts(catalog: &Catalog) -> (Vec<PartLink>, Vec<Connection>) {
    let frame = catalog.frame_entry("seven-custom-rev2", "Custom").unwrap();
    let cup = frame.default_lower_cup;
    let fork = catalog.fork("sid_d1_110_sag15").unwrap();

    (
        vec![
            PartLink::new("frame", frame_features(&frame.frame.spec())).unwrap(),
            PartLink::new("lower_cup", lower_cup_features(&cup.spec())).unwrap(),
            PartLink::new("fork", fork_features(&fork.spec())).unwrap(),
        ],
        vec![
            Connection::new(
                "cup_in_head_tube",
                FeatureAttachment {
                    link: "frame".into(),
                    feature: FeatureName::HeadTubeBottom,
                },
                FeatureAttachment {
                    link: "lower_cup".into(),
                    feature: FeatureName::LowerCupHeadTubeSeat,
                },
            )
            .unwrap(),
            Connection::new(
                "fork_on_crown_seat",
                FeatureAttachment {
                    link: "lower_cup".into(),
                    feature: FeatureName::LowerCupCrownRaceSeat,
                },
                FeatureAttachment {
                    link: "fork".into(),
                    feature: FeatureName::CrownRace,
                },
            )
            .unwrap(),
        ],
    )
}

#[test]
fn front_frameset_placement_snapshot() {
    let workspace_dir = Path::new(env!("CARGO_MANIFEST_DIR")).join("../..");
    let catalog = Catalog::load_dir(&workspace_dir.join("data")).unwrap();
    let (links, connections) = front_frameset_parts(&catalog);
    let tree = build_bike_tree(links, connections).unwrap();
    let placement = place(&tree, &Configuration::default(), &Load::default()).unwrap();
    let (svg, report) = render_tree_placement_with_layout(
        "Front frameset placement (Seven Rev 2 + lower cup + SID 110)",
        "Base frame: frame (BB shell at origin) · Units: mm · arrows show each frame's +X heading",
        &tree,
        &placement,
    );
    assert_eq!(report.overlap_count, 0);
    assert_eq!(report.leader_box_overlaps, 0);
    assert_ne!(report.tier, LayoutTier::DegradedBackstop);
    assert!(svg.contains("°</text>"));
    assert_or_update_snapshot(
        &workspace_dir.join("tests/snapshots/front_frameset_placement.svg"),
        &svg,
    );
}

#[test]
fn mixed_wheel_ground_placement_snapshot() {
    let workspace_dir = Path::new(env!("CARGO_MANIFEST_DIR")).join("../..");
    let catalog = Catalog::load_dir(&workspace_dir.join("data")).unwrap();
    let (mut links, mut connections) = front_frameset_parts(&catalog);
    let rear_radius = Mm::from_const(350.0);
    let front_radius = Mm::from_const(372.5);
    for (wheel, parent, axle, radius) in [
        ("rear_wheel", "frame", FeatureName::RearAxle, rear_radius),
        ("front_wheel", "fork", FeatureName::FrontAxle, front_radius),
    ] {
        let spec = WheelSpec::new(radius).unwrap();
        links.push(PartLink::new(wheel, wheel_features(&spec)).unwrap());
        connections.push(
            Connection::new(
                wheel,
                FeatureAttachment {
                    link: parent.into(),
                    feature: axle,
                },
                FeatureAttachment {
                    link: wheel.into(),
                    feature: FeatureName::WheelHub,
                },
            )
            .unwrap(),
        );
    }

    let tree = build_bike_tree(links, connections).unwrap();
    let placement = place_on_ground(&tree, &Configuration::default(), &BikeLoad::Static).unwrap();
    let (svg, report) = render_ground_placement_with_layout(
        "Seven Rev 2 frameset on mixed wheels",
        &format!(
            "Static · tire radii {rear_radius} rear / {front_radius} front · BB shell at origin"
        ),
        &placement,
    );
    assert_eq!(report.overlap_count, 0);
    assert_eq!(report.leader_box_overlaps, 0);
    assert_ne!(report.tier, LayoutTier::DegradedBackstop);
    assert!(svg.contains("°</text>"));
    assert_or_update_snapshot(
        &workspace_dir.join("tests/snapshots/mixed_wheel_ground_placement.svg"),
        &svg,
    );
}

#[test]
fn rear_saddle_placement_snapshot() {
    let workspace_dir = Path::new(env!("CARGO_MANIFEST_DIR")).join("../..");
    let catalog = Catalog::load_dir(&workspace_dir.join("data")).unwrap();
    let frame = catalog.frame("seven-custom-rev2", "Custom").unwrap();
    let post = catalog.seatpost("redshift_shockstop_pro").unwrap();
    let saddle = catalog.saddle;

    let tree = build_bike_tree(
        vec![
            PartLink::new("frame", frame_features(&frame.spec())).unwrap(),
            PartLink::new("seatpost", seatpost_features(&post.spec())).unwrap(),
            PartLink::new("clamp_head", seatpost_clamp_head_features(&post.spec())).unwrap(),
            PartLink::new("saddle", saddle_features(&saddle.spec())).unwrap(),
        ],
        vec![
            Connection::new(
                "seat_insertion",
                FeatureAttachment {
                    link: "frame".into(),
                    feature: FeatureName::Collar,
                },
                FeatureAttachment {
                    link: "seatpost".into(),
                    feature: FeatureName::SeatpostShaftBottom,
                },
            )
            .unwrap(),
            Connection::new(
                "saddle_tilt",
                FeatureAttachment {
                    link: "seatpost".into(),
                    feature: FeatureName::SeatpostCradle,
                },
                FeatureAttachment {
                    link: "clamp_head".into(),
                    feature: FeatureName::SaddleClampHeadPivot,
                },
            )
            .unwrap(),
            Connection::new(
                "rail_offset",
                FeatureAttachment {
                    link: "clamp_head".into(),
                    feature: FeatureName::SaddleRailClamp,
                },
                FeatureAttachment {
                    link: "saddle".into(),
                    feature: FeatureName::SaddleRails,
                },
            )
            .unwrap(),
        ],
    )
    .unwrap();
    let config = Configuration::new(vec![
        (
            "seat_insertion".into(),
            JointValue::Distance(Mm::from_const(180.0)),
        ),
        (
            "saddle_tilt".into(),
            JointValue::Angle(Deg::from_const(15.0)),
        ),
        (
            "rail_offset".into(),
            JointValue::Distance(Mm::from_const(8.0)),
        ),
    ])
    .unwrap();
    let placement = place(&tree, &config, &Load::default()).unwrap();
    let (svg, report) = render_tree_placement_with_layout(
        "Rear saddle placement (Seven Rev 2 + ShockStop PRO + SQlab)",
        "Base: frame · insertion = 180 mm · tilt = +15° · rail_offset = +8 mm · dashed lines show slide displacements",
        &tree,
        &placement,
    );
    assert_eq!(report.overlap_count, 0);
    assert_eq!(report.leader_box_overlaps, 0);
    assert_ne!(report.tier, LayoutTier::DegradedBackstop);
    assert!(svg.contains("°</text>"));
    assert_or_update_snapshot(
        &workspace_dir.join("tests/snapshots/rear_saddle_placement.svg"),
        &svg,
    );
}

#[test]
fn front_cockpit_placement_snapshot() {
    let workspace_dir = Path::new(env!("CARGO_MANIFEST_DIR")).join("../..");
    let data_dir = workspace_dir.join("data");
    let catalog = Catalog::load_dir(&data_dir).unwrap();
    let rider_fit = RiderFit::load_file(&data_dir.join("rider_fit.toml")).unwrap();
    let session = rider_fit.resolve_survey_session(&catalog).unwrap();
    let frame = catalog.frame("seven-custom-rev2", "Custom").unwrap();
    let upper_headset = UpperHeadsetSpec::new(catalog.defaults.upper_stack).unwrap();
    let stem = Stem::new(
        catalog.defaults.stem_clamp_height,
        Mm::from_const(70.0),
        Deg::from_const(7.0),
    )
    .unwrap();
    let stem_f = stem_features(&stem.spec());

    let tree = build_bike_tree(
        vec![
            PartLink::new("frame", frame_features(&frame.spec())).unwrap(),
            PartLink::new(
                "upper_headset",
                upper_headset_features(&upper_headset, catalog.defaults.max_spacers).unwrap(),
            )
            .unwrap(),
            PartLink::new("stem", stem_f.clone()).unwrap(),
            PartLink::new("handlebar", handlebar_features(&session.handlebar.spec())).unwrap(),
        ],
        vec![
            Connection::new(
                "upper_headset_on_frame",
                FeatureAttachment {
                    link: "frame".into(),
                    feature: FeatureName::HeadTubeTop,
                },
                FeatureAttachment {
                    link: "upper_headset".into(),
                    feature: FeatureName::UpperHeadsetHeadTubeSeat,
                },
            )
            .unwrap(),
            Connection::new(
                "stem_spacers",
                FeatureAttachment {
                    link: "upper_headset".into(),
                    feature: FeatureName::UpperHeadsetTop,
                },
                FeatureAttachment {
                    link: "stem".into(),
                    feature: FeatureName::SteererClampBottom,
                },
            )
            .unwrap(),
            Connection::new(
                "bar_clamp",
                FeatureAttachment {
                    link: "stem".into(),
                    feature: FeatureName::BarClamp,
                },
                FeatureAttachment {
                    link: "handlebar".into(),
                    feature: FeatureName::HandlebarClamp,
                },
            )
            .unwrap(),
        ],
    )
    .unwrap();

    // Level the handlebar in the frame's base coordinates so HandGrip's +X arrow is horizontal.
    let zero_config = Configuration::new(vec![
        ("stem_spacers".into(), JointValue::Distance(Mm::ZERO)),
        ("bar_clamp".into(), JointValue::Angle(Deg::ZERO)),
    ])
    .unwrap();
    let zero_placement = place(&tree, &zero_config, &Load::default()).unwrap();
    let bar_clamp_in_frame = zero_placement
        .link_in_base("stem")
        .unwrap()
        .apply_pose(stem_f.get(FeatureName::BarClamp).pose);
    let level_bar_angle = Heading::new(Deg::ZERO) - bar_clamp_in_frame.heading();

    let config = Configuration::new(vec![
        (
            "stem_spacers".into(),
            JointValue::Distance(Mm::from_const(20.0)),
        ),
        ("bar_clamp".into(), JointValue::Angle(level_bar_angle)),
    ])
    .unwrap();
    let placement = place(&tree, &config, &Load::default()).unwrap();
    let (svg, report) = render_tree_placement_with_layout(
        "Front cockpit placement (Seven Rev 2 + 6 mm upper headset + 70 mm / +7° stem + handlebar)",
        "Base: frame · spacers = 20 mm · bar leveled to frame horizontal · dashed line shows spacer slide",
        &tree,
        &placement,
    );
    assert_eq!(report.overlap_count, 0);
    assert_eq!(report.leader_box_overlaps, 0);
    assert_ne!(report.tier, LayoutTier::DegradedBackstop);
    assert!(svg.contains("°</text>"));
    assert_or_update_snapshot(
        &workspace_dir.join("tests/snapshots/front_cockpit_placement.svg"),
        &svg,
    );
}

#[test]
fn bottom_bracket_feature_view_snapshot() {
    let workspace_dir = Path::new(env!("CARGO_MANIFEST_DIR")).join("../..");
    let spec = BottomBracketSpec::eccentric(
        Mm::from_const(8.5),
        Deg::from_const(-180.0),
        Deg::from_const(180.0),
    )
    .unwrap();
    let (svg, report) = render_feature_view_with_layout(
        "Eccentric bottom bracket, 8.5 mm offset",
        &bottom_bracket_features(&spec),
    );
    assert_eq!(report.overlap_count, 0);
    assert_eq!(report.leader_box_overlaps, 0);
    assert_ne!(report.tier, LayoutTier::DegradedBackstop);
    assert_or_update_snapshot(
        &workspace_dir.join("tests/snapshots/bottom_bracket_features.svg"),
        &svg,
    );
}

#[test]
fn eccentric_bottom_bracket_placement_snapshot() {
    let workspace_dir = Path::new(env!("CARGO_MANIFEST_DIR")).join("../..");
    let catalog = Catalog::load_dir(&workspace_dir.join("data")).unwrap();
    let frame = catalog.frame("seven-custom-rev2", "Custom").unwrap();
    let bb = BottomBracketSpec::eccentric(
        Mm::from_const(8.5),
        Deg::from_const(-180.0),
        Deg::from_const(180.0),
    )
    .unwrap();
    let tree = build_bike_tree(
        vec![
            PartLink::new("frame", frame_features(&frame.spec())).unwrap(),
            PartLink::new("bottom_bracket", bottom_bracket_features(&bb)).unwrap(),
        ],
        vec![
            Connection::new(
                "bottom_bracket",
                FeatureAttachment {
                    link: "frame".into(),
                    feature: FeatureName::BbShell,
                },
                FeatureAttachment {
                    link: "bottom_bracket".into(),
                    feature: FeatureName::BbShellSeat,
                },
            )
            .unwrap(),
        ],
    )
    .unwrap();
    let config = Configuration::new(vec![(
        "bottom_bracket".into(),
        JointValue::Angle(Deg::from_const(60.0)),
    )])
    .unwrap();
    let placement = place(&tree, &config, &Load::default()).unwrap();
    let (svg, report) = render_tree_placement_with_layout(
        "Eccentric bottom bracket placement (Seven Rev 2 + 8.5 mm insert at +60°)",
        "Base frame: frame (BB shell at origin) · Units: mm · arrows show each frame's +X heading",
        &tree,
        &placement,
    );
    assert_eq!(report.overlap_count, 0);
    assert_eq!(report.leader_box_overlaps, 0);
    assert_ne!(report.tier, LayoutTier::DegradedBackstop);
    assert!(svg.contains("°</text>"));
    assert_or_update_snapshot(
        &workspace_dir.join("tests/snapshots/eccentric_bottom_bracket_placement.svg"),
        &svg,
    );
}

#[test]
fn concentric_bottom_bracket_feature_view_renders_labels() {
    let (svg, report) = render_feature_view_with_layout(
        "Concentric bottom bracket",
        &bottom_bracket_features(&BottomBracketSpec::concentric()),
    );
    assert_eq!(report.overlap_count, 0);
    assert_eq!(report.leader_box_overlaps, 0);
    assert_ne!(report.tier, LayoutTier::DegradedBackstop);
    assert!(svg.starts_with("<svg "), "missing <svg header");
    assert!(svg.trim_end().ends_with("</svg>"), "missing </svg> footer");
    assert!(!svg.contains("NaN"), "SVG contains NaN");
    assert!(!svg.contains("inf"), "SVG contains inf");
    assert!(svg.contains("concentric bottom bracket shell seat"));
    assert!(svg.contains("crank spindle"));
}

fn fenrir_suspension_bike_parts(
    catalog: &Catalog,
    rider_fit: &RiderFit,
) -> (BikeParts, Option<SagPct>) {
    let session = rider_fit.resolve_survey_session(catalog).unwrap();
    let frame = catalog
        .frame_entry("otso-fenrir-stainless-rear", "L")
        .unwrap();
    let fork = catalog.fork_entry("sid_d1_110_sag15").unwrap();
    let post = catalog
        .seatpost("redshift_shockstop_pro_drop_best")
        .unwrap();
    let stem = catalog
        .stems
        .iter()
        .find(|s| s.length() == Mm::from_const(80.0) && s.angle() == Deg::from_const(-6.0))
        .expect("catalog has an 80 mm -6° stem");
    let upper_headset = UpperHeadsetSpec::new(catalog.defaults.upper_stack).unwrap();
    let wheel = WheelSpec::new(catalog.defaults.wheel_radius).unwrap();

    (
        BikeParts {
            frame: frame.frame.spec(),
            bottom_bracket: BottomBracketSpec::concentric(),
            lower_cup: frame.default_lower_cup.spec(),
            upper_headset,
            fork: fork.fork.spec(),
            rear_wheel: wheel,
            front_wheel: wheel,
            seatpost: post.spec(),
            saddle: catalog.saddle.spec(),
            stem: stem.spec(),
            handlebar: session.handlebar.spec(),
        },
        fork.sag,
    )
}

fn ellipse_normalized_radius(ellipse: TargetEllipse, delta: Vector<World>) -> f64 {
    let major_dir = Vector::along(ellipse.major_axis_heading, Mm::from_const(1.0));
    let minor_dir = Vector::along(
        ellipse.major_axis_heading.turn(Deg::from_const(-90.0)),
        Mm::from_const(1.0),
    );
    let minor = delta.dot(minor_dir) / ellipse.semi_minor.value();
    let major = delta.dot(major_dir) / ellipse.semi_major.value();
    minor.hypot(major)
}

fn fitted_fenrir_configuration(
    catalog: &Catalog,
    rider_fit: &RiderFit,
    assembled: &bike::AssembledBike,
) -> Configuration {
    let session = rider_fit.resolve_survey_session(catalog).unwrap();
    let goals = FitGoals {
        load_state: LoadState::Dynamic,
        target: session.coupled_anchor,
        rail_pitch: catalog.defaults.dynamic_rail_pitch,
        bar_heading: Heading::new(Deg::ZERO),
        spacer_step: catalog.defaults.spacer_step,
        eccentric_bb_step: None,
    };
    let FitOutcome::Reachable { setups } =
        fit(&assembled.tree, &assembled.dynamic_load, &goals).unwrap()
    else {
        panic!("expected Fenrir 460mm BRP fit");
    };
    setups
        .iter()
        .find(|s| {
            ellipse_normalized_radius(rider_fit.grip_oval, s.measurements.grip_error) <= 1.0 + 1e-9
        })
        .unwrap_or(&setups[0])
        .configuration
        .clone()
}

#[test]
fn assembled_bike_sketch_snapshot() {
    let workspace_dir = Path::new(env!("CARGO_MANIFEST_DIR")).join("../..");
    let data_dir = workspace_dir.join("data");
    let catalog = Catalog::load_dir(&data_dir).unwrap();
    let rider_fit = RiderFit::load_file(&data_dir.join("rider_fit.toml")).unwrap();
    let (parts, fork_sag) = fenrir_suspension_bike_parts(&catalog, &rider_fit);
    let assembled = assemble_bike(&parts, fork_sag, catalog.defaults.max_spacers).unwrap();
    let sketches = bike_sketches(&parts).unwrap();
    let config = fitted_fenrir_configuration(&catalog, &rider_fit, &assembled);
    let placed = place_on_ground(&assembled.tree, &config, &assembled.dynamic_load).unwrap();

    let scene = assembled_view(
        "Assembled Otso Fenrir L (SID 110 @15% + ShockStop PRO)",
        "Dynamic load · 460mm balanced fit · part-sketch side view",
        &placed,
        &sketches,
    )
    .unwrap();
    let (svg, report) = render_scene_with_layout(&scene);
    assert_eq!(report.overlap_count, 0);
    assert_eq!(report.leader_box_overlaps, 0);
    assert_ne!(report.tier, LayoutTier::DegradedBackstop);
    assert!(svg.contains("rear_wheel"));
    assert!(svg.contains("fork_lowers"));
    assert_or_update_snapshot(
        &workspace_dir.join("tests/snapshots/assembled_bike_sketch.svg"),
        &svg,
    );
}

#[test]
fn subtree_rear_saddle_sketch_snapshot() {
    let workspace_dir = Path::new(env!("CARGO_MANIFEST_DIR")).join("../..");
    let catalog = Catalog::load_dir(&workspace_dir.join("data")).unwrap();
    let post = catalog
        .seatpost("redshift_shockstop_pro_drop_best")
        .unwrap();
    let saddle = catalog.saddle;

    let tree = build_bike_tree(
        vec![
            PartLink::new(
                "seatpost_shaft",
                seatpost_shaft_features(&post.spec()).unwrap(),
            )
            .unwrap(),
            PartLink::new(
                "seatpost_cradle",
                seatpost_cradle_features(&post.spec()).unwrap(),
            )
            .unwrap(),
            PartLink::new("clamp_head", seatpost_clamp_head_features(&post.spec())).unwrap(),
            PartLink::new("saddle", saddle_features(&saddle.spec())).unwrap(),
        ],
        vec![
            Connection::new(
                "post_sag",
                FeatureAttachment {
                    link: "seatpost_shaft".into(),
                    feature: FeatureName::SeatpostLinkageBase,
                },
                FeatureAttachment {
                    link: "seatpost_cradle".into(),
                    feature: FeatureName::SeatpostLinkageSlider,
                },
            )
            .unwrap(),
            Connection::new(
                "saddle_tilt",
                FeatureAttachment {
                    link: "seatpost_cradle".into(),
                    feature: FeatureName::SeatpostCradle,
                },
                FeatureAttachment {
                    link: "clamp_head".into(),
                    feature: FeatureName::SaddleClampHeadPivot,
                },
            )
            .unwrap(),
            Connection::new(
                "rail_offset",
                FeatureAttachment {
                    link: "clamp_head".into(),
                    feature: FeatureName::SaddleRailClamp,
                },
                FeatureAttachment {
                    link: "saddle".into(),
                    feature: FeatureName::SaddleRails,
                },
            )
            .unwrap(),
        ],
    )
    .unwrap();

    let sketches = LinkSketches::from_entries([
        (
            "seatpost_shaft".into(),
            seatpost_shaft_sketch(&post.spec()).unwrap(),
        ),
        (
            "seatpost_cradle".into(),
            seatpost_cradle_sketch(&post.spec()).unwrap(),
        ),
        (
            "clamp_head".into(),
            seatpost_clamp_head_sketch(&post.spec()),
        ),
        ("saddle".into(), saddle_sketch(&saddle.spec())),
    ])
    .unwrap();

    let config = Configuration::new(vec![
        (
            "saddle_tilt".into(),
            JointValue::Angle(Deg::from_const(-10.0)),
        ),
        (
            "rail_offset".into(),
            JointValue::Distance(Mm::from_const(6.0)),
        ),
    ])
    .unwrap();
    let load = Load::new(vec![(
        "post_sag".into(),
        JointValue::Distance(post.spec().sag_distance().unwrap()),
    )])
    .unwrap();
    let placement = place(&tree, &config, &load).unwrap();

    let scene = subtree_view(
        "Rear Saddle Sub-tree (ShockStop PRO + Clamp + SQlab 610)",
        "Base: seatpost_shaft · dynamic sag applied · tilt = -10° · rail_offset = +6 mm",
        &tree,
        &placement,
        &sketches,
    )
    .unwrap();
    let (svg, report) = render_scene_with_layout(&scene);
    assert_eq!(report.overlap_count, 0);
    assert_eq!(report.leader_box_overlaps, 0);
    assert_ne!(report.tier, LayoutTier::DegradedBackstop);
    assert!(svg.contains("post_sag"));
    assert!(svg.contains("rail_offset"));
    assert_or_update_snapshot(
        &workspace_dir.join("tests/snapshots/subtree_rear_saddle_sketch.svg"),
        &svg,
    );
}

#[test]
fn exploded_bike_sketch_snapshot() {
    let workspace_dir = Path::new(env!("CARGO_MANIFEST_DIR")).join("../..");
    let data_dir = workspace_dir.join("data");
    let catalog = Catalog::load_dir(&data_dir).unwrap();
    let rider_fit = RiderFit::load_file(&data_dir.join("rider_fit.toml")).unwrap();
    let (parts, fork_sag) = fenrir_suspension_bike_parts(&catalog, &rider_fit);
    let assembled = assemble_bike(&parts, fork_sag, catalog.defaults.max_spacers).unwrap();
    let sketches = bike_sketches(&parts).unwrap();
    let config = fitted_fenrir_configuration(&catalog, &rider_fit, &assembled);
    let placed = place_on_ground(&assembled.tree, &config, &assembled.dynamic_load).unwrap();

    let scene = exploded_view(
        "Exploded Otso Fenrir L (SID 110 @15% + ShockStop PRO)",
        "Dynamic load · 65 mm per-joint separation along assembly axes",
        &placed,
        &sketches,
        &ExplodeOptions::new(Mm::from_const(65.0)).unwrap(),
    )
    .unwrap();
    let (svg, report) = render_scene_with_layout(&scene);
    assert_eq!(report.overlap_count, 0);
    assert_eq!(report.leader_box_overlaps, 0);
    assert_ne!(report.tier, LayoutTier::DegradedBackstop);
    assert!(svg.contains("seat_insertion"));
    assert!(svg.contains("fork_sag"));
    assert_or_update_snapshot(
        &workspace_dir.join("tests/snapshots/exploded_bike_sketch.svg"),
        &svg,
    );
}

#[test]
fn static_vs_dynamic_overlay_snapshot() {
    let workspace_dir = Path::new(env!("CARGO_MANIFEST_DIR")).join("../..");
    let data_dir = workspace_dir.join("data");
    let catalog = Catalog::load_dir(&data_dir).unwrap();
    let rider_fit = RiderFit::load_file(&data_dir.join("rider_fit.toml")).unwrap();
    let (parts, fork_sag) = fenrir_suspension_bike_parts(&catalog, &rider_fit);
    let assembled = assemble_bike(&parts, fork_sag, catalog.defaults.max_spacers).unwrap();
    let sketches = bike_sketches(&parts).unwrap();
    let config = fitted_fenrir_configuration(&catalog, &rider_fit, &assembled);

    let placed_static = place_on_ground(&assembled.tree, &config, &BikeLoad::Static).unwrap();
    let placed_dynamic =
        place_on_ground(&assembled.tree, &config, &assembled.dynamic_load).unwrap();

    let scene = static_dynamic_overlay(
        "Static vs. Dynamic Placement (Otso Fenrir L, SID 110 @15% + ShockStop PRO)",
        "Dashed blue: Static (unloaded) · Solid orange: Dynamic (seated sag) · Delta markers in red",
        &placed_static,
        &placed_dynamic,
        &sketches,
    )
    .unwrap();
    let (svg, report) = render_scene_with_layout(&scene);
    assert_eq!(report.overlap_count, 0);
    assert_eq!(report.leader_box_overlaps, 0);
    assert_ne!(report.tier, LayoutTier::DegradedBackstop);
    assert!(svg.contains("Static (unloaded)"));
    assert!(svg.contains("Dynamic (seated sag)"));
    assert!(svg.contains("FrontAxle"));
    assert_or_update_snapshot(
        &workspace_dir.join("tests/snapshots/static_vs_dynamic_overlay.svg"),
        &svg,
    );
}

#[test]
fn eccentric_bb_range_overlay_snapshot() {
    let workspace_dir = Path::new(env!("CARGO_MANIFEST_DIR")).join("../..");
    let data_dir = workspace_dir.join("data");
    let catalog = Catalog::load_dir(&data_dir).unwrap();
    let rider_fit = RiderFit::load_file(&data_dir.join("rider_fit.toml")).unwrap();
    let session = rider_fit.resolve_survey_session(&catalog).unwrap();
    let frame = catalog.frame_entry("seven-custom-rev2", "Custom").unwrap();
    let fork = catalog.fork_entry("sid_d1_100_sag15").unwrap();
    let post = catalog.seatpost("redshift_shockstop_pro").unwrap();
    let stem = catalog
        .stems
        .iter()
        .find(|s| s.length() == Mm::from_const(80.0) && s.angle() == Deg::from_const(-6.0))
        .expect("catalog has an 80 mm -6° stem");
    let upper_headset = UpperHeadsetSpec::new(catalog.defaults.upper_stack).unwrap();
    let wheel = WheelSpec::new(catalog.defaults.wheel_radius).unwrap();

    let parts = BikeParts {
        frame: frame.frame.spec(),
        bottom_bracket: BottomBracketSpec::eccentric(
            Mm::from_const(8.5),
            Deg::from_const(-90.0),
            Deg::from_const(90.0),
        )
        .unwrap(),
        lower_cup: frame.default_lower_cup.spec(),
        upper_headset,
        fork: fork.fork.spec(),
        rear_wheel: wheel,
        front_wheel: wheel,
        seatpost: post.spec(),
        saddle: catalog.saddle.spec(),
        stem: stem.spec(),
        handlebar: session.handlebar.spec(),
    };
    let assembled = assemble_bike(&parts, fork.sag, catalog.defaults.max_spacers).unwrap();
    let sketches = bike_sketches(&parts).unwrap();

    let mut config_entries = Vec::new();
    for joint in assembled.tree.joints() {
        if joint.role() != Some(bike::JointRole::Active) {
            continue;
        }
        let val = match joint.name() {
            "seat_insertion" => JointValue::Distance(Mm::from_const(135.0)),
            "saddle_tilt" | "bar_clamp" | "bottom_bracket" => JointValue::Angle(Deg::ZERO),
            "rail_offset" | "stem_spacers" => JointValue::Distance(Mm::ZERO),
            other => panic!("unexpected active joint {other}"),
        };
        config_entries.push((joint.name().to_owned(), val));
    }
    let base_config = Configuration::new(config_entries).unwrap();

    let scene = eccentric_bb_range_overlay(
        "Eccentric Bottom Bracket Range Limits (Seven Rev 2, 8.5 mm offset)",
        "Dynamic load · -90° to +90° adjustment arc around BB shell",
        &assembled.tree,
        &assembled.dynamic_load,
        &base_config,
        &sketches,
    )
    .unwrap();
    let (svg, report) = render_scene_with_layout(&scene);
    assert_eq!(report.overlap_count, 0);
    assert_eq!(report.leader_box_overlaps, 0);
    assert_ne!(report.tier, LayoutTier::DegradedBackstop);
    assert!(svg.contains("EBB min (-90°)"));
    assert!(svg.contains("EBB max (90°)"));
    assert!(svg.contains("Spindle orbit"));
    assert_or_update_snapshot(
        &workspace_dir.join("tests/snapshots/eccentric_bb_range_overlay.svg"),
        &svg,
    );
}

#[test]
fn compare_bikes_view_renders_clean_overlay_without_label_overlaps() {
    let workspace_dir = Path::new(env!("CARGO_MANIFEST_DIR")).join("../..");
    let data_dir = workspace_dir.join("data");
    let catalog = Catalog::load_dir(&data_dir).unwrap();
    let rider_fit = RiderFit::load_file(&data_dir.join("rider_fit.toml")).unwrap();
    let session = rider_fit.resolve_survey_session(&catalog).unwrap();
    let stock_post = catalog.seatpost("redshift_shockstop_pro").unwrap();
    let upper_headset = UpperHeadsetSpec::new(catalog.defaults.upper_stack).unwrap();
    let wheel = WheelSpec::new(catalog.defaults.wheel_radius).unwrap();

    let (fenrir_parts, fenrir_sag) = fenrir_suspension_bike_parts(&catalog, &rider_fit);
    let fenrir_assembled =
        assemble_bike(&fenrir_parts, fenrir_sag, catalog.defaults.max_spacers).unwrap();
    let fenrir_sketches = bike_sketches(&fenrir_parts).unwrap();
    let fenrir_cfg = fitted_fenrir_configuration(&catalog, &rider_fit, &fenrir_assembled);
    let fenrir_placed = place_on_ground(
        &fenrir_assembled.tree,
        &fenrir_cfg,
        &fenrir_assembled.dynamic_load,
    )
    .unwrap();
    let fenrir_brp = BrpParallelogram::from_tree(
        &fenrir_assembled.tree,
        &fenrir_assembled.dynamic_load,
        catalog.defaults.dynamic_rail_pitch,
        None,
    )
    .unwrap();

    let krampus_frame = catalog.frame_entry("surly-krampus", "XL").unwrap();
    let krampus_fork = catalog.fork_entry("sid_d1_110_sag20").unwrap();
    let mut krampus_trees = Vec::with_capacity(catalog.stems.len());
    let mut krampus_load = None;
    for stem in &catalog.stems {
        let assembled = assemble_bike(
            &BikeParts {
                frame: krampus_frame.frame.spec(),
                bottom_bracket: BottomBracketSpec::concentric(),
                lower_cup: krampus_frame.default_lower_cup.spec(),
                upper_headset,
                fork: krampus_fork.fork.spec(),
                rear_wheel: wheel,
                front_wheel: wheel,
                seatpost: stock_post.spec(),
                saddle: catalog.saddle.spec(),
                stem: stem.spec(),
                handlebar: session.handlebar.spec(),
            },
            krampus_fork.sag,
            catalog.defaults.max_spacers,
        )
        .unwrap();
        if krampus_load.is_none() {
            krampus_load = Some(assembled.dynamic_load);
        }
        krampus_trees.push(assembled.tree);
    }
    let krampus_load = krampus_load.unwrap();
    let krampus_brp = BrpParallelogram::from_tree(
        &krampus_trees[0],
        &krampus_load,
        catalog.defaults.dynamic_rail_pitch,
        None,
    )
    .unwrap();
    let krampus_cockpit = CockpitReach::from_trees(
        &krampus_trees,
        &krampus_load,
        Heading::new(Deg::ZERO),
        None,
        catalog.defaults.spacer_step,
    )
    .unwrap();
    let goals = FitGoals {
        load_state: LoadState::Dynamic,
        target: session.coupled_anchor,
        rail_pitch: catalog.defaults.dynamic_rail_pitch,
        bar_heading: Heading::new(Deg::ZERO),
        spacer_step: catalog.defaults.spacer_step,
        eccentric_bb_step: None,
    };
    let (krampus_parts, krampus_assembled, krampus_setup) = catalog
        .stems
        .iter()
        .filter_map(|stem| {
            let parts = BikeParts {
                frame: krampus_frame.frame.spec(),
                bottom_bracket: BottomBracketSpec::concentric(),
                lower_cup: krampus_frame.default_lower_cup.spec(),
                upper_headset,
                fork: krampus_fork.fork.spec(),
                rear_wheel: wheel,
                front_wheel: wheel,
                seatpost: stock_post.spec(),
                saddle: catalog.saddle.spec(),
                stem: stem.spec(),
                handlebar: session.handlebar.spec(),
            };
            let assembled =
                assemble_bike(&parts, krampus_fork.sag, catalog.defaults.max_spacers).unwrap();
            let FitOutcome::Reachable { setups } =
                fit(&assembled.tree, &assembled.dynamic_load, &goals).unwrap()
            else {
                return None;
            };
            let best = setups
                .into_iter()
                .filter(|s| {
                    ellipse_normalized_radius(rider_fit.grip_oval, s.measurements.grip_error)
                        <= 1.0 + 1e-9
                })
                .min_by(|a, b| {
                    ellipse_normalized_radius(rider_fit.grip_oval, a.measurements.grip_error)
                        .total_cmp(&ellipse_normalized_radius(
                            rider_fit.grip_oval,
                            b.measurements.grip_error,
                        ))
                })?;
            Some((parts, assembled, best))
        })
        .min_by(|(_, _, a), (_, _, b)| {
            ellipse_normalized_radius(rider_fit.grip_oval, a.measurements.grip_error).total_cmp(
                &ellipse_normalized_radius(rider_fit.grip_oval, b.measurements.grip_error),
            )
        })
        .expect("expected at least one Krampus stem to reach anchor");
    let krampus_sketches = bike_sketches(&krampus_parts).unwrap();
    let krampus_placed = place_on_ground(
        &krampus_assembled.tree,
        &krampus_setup.configuration,
        &krampus_assembled.dynamic_load,
    )
    .unwrap();

    let target = FitTargetOverlay {
        brp_offset: session.coupled_anchor.brp_offset(),
        grip_offset: session.coupled_anchor.grip_offset(),
        grip_ellipse: Some(rider_fit.grip_oval),
        show_brp_arc: true,
    };

    let scene = compare_bikes_view(
        "Fenrir L vs. Krampus XL",
        "Dynamic · BB spindle aligned",
        OverlayAlignment::BottomBracketSpindle,
        ViewRegion::FullBike,
        ComparisonOverlay::Dynamic {
            entries: &[
                DynamicBikeOverlayEntry {
                    label: "Otso Fenrir L".into(),
                    placement: &fenrir_placed,
                    sketches: &fenrir_sketches,
                    style: LayerStyle::solid(0),
                    brp_reach: Some(&fenrir_brp),
                    cockpit_reach: None,
                },
                DynamicBikeOverlayEntry {
                    label: "Surly Krampus XL".into(),
                    placement: &krampus_placed,
                    sketches: &krampus_sketches,
                    style: LayerStyle::solid(1),
                    brp_reach: Some(&krampus_brp),
                    cockpit_reach: Some(&krampus_cockpit),
                },
            ],
            target: Some(&target),
        },
    )
    .unwrap();

    let (svg, report) = render_scene_with_layout(&scene);
    assert!(svg.starts_with("<svg "));
    assert!(svg.trim_end().ends_with("</svg>"));
    assert_eq!(report.overlap_count, 0);
    assert_eq!(report.leader_box_overlaps, 0);
    assert_ne!(report.tier, LayoutTier::DegradedBackstop);
    assert!(svg.contains("Otso Fenrir L"));
    assert!(svg.contains("Surly Krampus XL"));
    assert!(svg.contains("Target BRP"));
    assert!(svg.contains("Target Grip"));
}
