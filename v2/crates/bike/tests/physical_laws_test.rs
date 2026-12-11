//! Property tests for physical laws a build must obey, such as rigid parts
//! keeping their shape across load states and origin-independent fit coordinates.

#![cfg(not(target_arch = "wasm32"))]

use proptest::prelude::*;

mod common;

use bike::{
    BikeLoad, BikeParts, BottomBracketSpec, BrpAngle, BrpParallelogram, BrpPosture, CockpitReach,
    Configuration, Connection, Deg, Feature, FeatureAttachment, FeatureKind, FeatureName, Features,
    FitGoals, FitOutcome, FitTarget, ForkSpec, FrameChart, FrameSpec, GripOval, HandRelation,
    HandlebarSpec, Heading, JointValue, LoadState, Mm, PartLink, PartLocal, Pose, SagPct,
    SeatpostSpec, Steerer, StemSpec, Tree, UpperHeadsetSpec, Vector, WheelSpec, World,
    assemble_bike, bottom_bracket_features, build_bike_tree, fit, fit_frame, fork_features,
    frame_features, handlebar_features, handling_metrics, lower_cup_features, place_on_ground,
    saddle_features, seatpost_clamp_head_features, seatpost_features, stem_features,
    upper_headset_features, wheel_features,
};

fn make_frame_spec(reach: f64, stack: f64, hta: f64, sta: f64) -> FrameSpec {
    FrameSpec::new(common::test_chart(reach, stack, hta, sta)).unwrap()
}

fn make_handlebar_spec() -> HandlebarSpec {
    HandlebarSpec::new(Vector::<PartLocal>::new(
        Mm::from_const(-58.0),
        Mm::from_const(36.0),
    ))
    .unwrap()
}

fn solve_clamps_cfg(
    tree: &Tree<FeatureKind>,
    load: &BikeLoad,
    ins: Mm,
    rail: Mm,
    spacers: Mm,
    rail_pitch: Deg,
    bb_angle: Option<Deg>,
) -> Configuration {
    let mut entries = vec![
        ("seat_insertion".into(), JointValue::Distance(ins)),
        ("saddle_tilt".into(), JointValue::Angle(Deg::ZERO)),
        ("rail_offset".into(), JointValue::Distance(rail)),
        ("stem_spacers".into(), JointValue::Distance(spacers)),
        ("bar_clamp".into(), JointValue::Angle(Deg::ZERO)),
    ];
    if let Some(a) = bb_angle {
        entries.push(("bottom_bracket".into(), JointValue::Angle(a)));
    }
    let probe = Configuration::new(entries).unwrap();
    let placed = place_on_ground(tree, &probe, load).unwrap();
    let rails_heading = placed
        .feature_pose("saddle", FeatureName::SaddleRails)
        .unwrap()
        .heading();
    let grip_heading = placed
        .feature_pose("handlebar", FeatureName::HandGrip)
        .unwrap()
        .heading();
    let saddle_tilt = (Heading::new(rail_pitch) - rails_heading).wrapped();
    let bar_clamp = (Heading::new(Deg::ZERO) - grip_heading).wrapped();
    let mut final_entries = vec![
        ("seat_insertion".into(), JointValue::Distance(ins)),
        ("saddle_tilt".into(), JointValue::Angle(saddle_tilt)),
        ("rail_offset".into(), JointValue::Distance(rail)),
        ("stem_spacers".into(), JointValue::Distance(spacers)),
        ("bar_clamp".into(), JointValue::Angle(bar_clamp)),
    ];
    if let Some(a) = bb_angle {
        final_entries.push(("bottom_bracket".into(), JointValue::Angle(a)));
    }
    Configuration::new(final_entries).unwrap()
}

fn assemble_with_shifted_frame_features(
    frame: FrameSpec,
    shift: Vector<PartLocal>,
    bb: BottomBracketSpec,
    fork: ForkSpec,
    post: SeatpostSpec,
    stem: StemSpec,
) -> (Tree<FeatureKind>, BikeLoad) {
    use FeatureName as F;
    let shifted_frame = Features::new(
        frame_features(&frame)
            .iter()
            .map(|f| Feature {
                name: f.name,
                pose: Pose::new(f.pose.origin() + shift, f.pose.heading()),
                kind: f.kind,
            })
            .collect(),
    );
    let cup = frame.chart().default_lower_cup;
    let upper_headset = UpperHeadsetSpec::new(Mm::from_const(6.0), Mm::from_const(30.0)).unwrap();
    let wheel = WheelSpec::new(Mm::from_const(372.0)).unwrap();
    let saddle = common::sqlab_saddle().spec();
    let bar = make_handlebar_spec();
    let attach = |link: &str, feature| FeatureAttachment {
        link: link.into(),
        feature,
    };
    let connect = |name: &str, parent, child| Connection::new(name, parent, child).unwrap();

    let tree = build_bike_tree(
        vec![
            PartLink::new("frame", shifted_frame).unwrap(),
            PartLink::new("bottom_bracket", bottom_bracket_features(&bb)).unwrap(),
            PartLink::new("lower_cup", lower_cup_features(&cup)).unwrap(),
            PartLink::new("fork", fork_features(&fork)).unwrap(),
            PartLink::new("rear_wheel", wheel_features(&wheel)).unwrap(),
            PartLink::new("front_wheel", wheel_features(&wheel)).unwrap(),
            PartLink::new("seatpost", seatpost_features(&post)).unwrap(),
            PartLink::new("clamp_head", seatpost_clamp_head_features(&post)).unwrap(),
            PartLink::new("saddle", saddle_features(&saddle)).unwrap(),
            PartLink::new("upper_headset", upper_headset_features(&upper_headset)).unwrap(),
            PartLink::new("stem", stem_features(&stem)).unwrap(),
            PartLink::new("handlebar", handlebar_features(&bar)).unwrap(),
        ],
        vec![
            connect(
                "bottom_bracket",
                attach("frame", F::BbShell),
                attach("bottom_bracket", F::BbShellSeat),
            ),
            connect(
                "cup_in_head_tube",
                attach("frame", F::HeadTubeBottom),
                attach("lower_cup", F::LowerCupHeadTubeSeat),
            ),
            connect(
                "fork_on_crown_seat",
                attach("lower_cup", F::LowerCupCrownRaceSeat),
                attach("fork", F::CrownRace),
            ),
            connect(
                "rear_wheel",
                attach("frame", F::RearAxle),
                attach("rear_wheel", F::WheelHub),
            ),
            connect(
                "front_wheel",
                attach("fork", F::FrontAxle),
                attach("front_wheel", F::WheelHub),
            ),
            connect(
                "seat_insertion",
                attach("frame", F::Collar),
                attach("seatpost", F::SeatpostShaftBottom),
            ),
            connect(
                "saddle_tilt",
                attach("seatpost", F::SeatpostCradle),
                attach("clamp_head", F::SaddleClampHeadPivot),
            ),
            connect(
                "rail_offset",
                attach("clamp_head", F::SaddleRailClamp),
                attach("saddle", F::SaddleRails),
            ),
            connect(
                "upper_headset_on_frame",
                attach("frame", F::HeadTubeTop),
                attach("upper_headset", F::UpperHeadsetHeadTubeSeat),
            ),
            connect(
                "stem_spacers",
                attach("upper_headset", F::UpperHeadsetTop),
                attach("stem", F::SteererClampBottom),
            ),
            connect(
                "bar_clamp",
                attach("stem", F::BarClamp),
                attach("handlebar", F::HandlebarClamp),
            ),
        ],
    )
    .unwrap();
    (tree, BikeLoad::Dynamic(kinematics::Load::default()))
}

proptest! {
    #[test]
    fn rigid_body_preservation_and_leveled_axles_across_load_states(
        reach in 380.0..480.0_f64,
        stack in 590.0..660.0_f64,
        hta in 66.0..71.0_f64,
        sta in 72.0..76.0_f64,
        a2c in 480.0..550.0_f64,
        sag_pct in 0.0..35.0_f64,
        insertion in 105.0..255.0_f64,
        rail_offset in -7.5..7.5_f64,
        spacers in 0.0..30.0_f64,
        stem_len in 40.0..120.0_f64,
        stem_ang in -20.0..20.0_f64,
        sag_along in -8.0..0.0_f64,
        sag_rear in 0.0..10.0_f64,
    ) {
        let frame = make_frame_spec(reach, stack, hta, sta);
        let fork = ForkSpec::suspension(
            Mm::try_new(a2c).unwrap(),
            Mm::from_const(44.0),
            Mm::from_const(110.0),
            Steerer::Tapered,
        ).unwrap();
        let post = SeatpostSpec::linkage(
            Mm::from_const(350.0),
            Mm::from_const(100.0),
            Mm::from_const(260.0),
            Mm::from_const(7.0),
            Mm::from_const(44.0),
            Mm::try_new(sag_along).unwrap(),
            Mm::try_new(sag_rear).unwrap(),
        ).unwrap();
        let stem = StemSpec::new(Mm::from_const(40.0), Mm::try_new(stem_len).unwrap(), Deg::try_new(stem_ang).unwrap()).unwrap();
        let wheel = WheelSpec::new(Mm::from_const(372.0)).unwrap();

        let assembled = assemble_bike(
            &BikeParts {
                frame,
                bottom_bracket: BottomBracketSpec::concentric(),
                lower_cup: frame.chart().default_lower_cup,
                upper_headset: UpperHeadsetSpec::new(Mm::from_const(6.0), Mm::from_const(30.0)).unwrap(),
                fork,
                rear_wheel: wheel,
                front_wheel: wheel,
                seatpost: post,
                saddle: common::sqlab_saddle().spec(),
                stem,
                handlebar: make_handlebar_spec(),
            },
            Some(SagPct::new(sag_pct).unwrap()),
        ).unwrap();
        let cfg = solve_clamps_cfg(
            &assembled.tree,
            &assembled.dynamic_load,
            Mm::try_new(insertion).unwrap(),
            Mm::try_new(rail_offset).unwrap(),
            Mm::try_new(spacers).unwrap(),
            Deg::from_const(5.0),
            None,
        );

        let st = place_on_ground(&assembled.tree, &cfg, &BikeLoad::Static).unwrap();
        let dy = place_on_ground(&assembled.tree, &cfg, &assembled.dynamic_load).unwrap();

        let st_rear_axle = st.feature_point("frame", FeatureName::RearAxle).unwrap().point();
        let st_front_axle = st.feature_point("fork_lowers", FeatureName::FrontAxle).unwrap().point();
        let dy_rear_axle = dy.feature_point("frame", FeatureName::RearAxle).unwrap().point();
        let dy_front_axle = dy.feature_point("fork_lowers", FeatureName::FrontAxle).unwrap().point();

        // Both load states level rear and front axles cleanly.
        prop_assert!((st_rear_axle.y().value() - st_front_axle.y().value()).abs() < 1e-9);
        prop_assert!((dy_rear_axle.y().value() - dy_front_axle.y().value()).abs() < 1e-9);

        // Frame-bolted landmarks preserve rigid pairwise distances across load states.
        let st_frame_pts = [
            st.feature_point("frame", FeatureName::BbShell).unwrap().point(),
            st_rear_axle,
            st.feature_point("frame", FeatureName::Collar).unwrap().point(),
            st.feature_point("frame", FeatureName::HeadTubeTop).unwrap().point(),
            st.feature_point("stem", FeatureName::BarClamp).unwrap().point(),
            st.feature_point("handlebar", FeatureName::HandGrip).unwrap().point(),
        ];
        let dy_frame_pts = [
            dy.feature_point("frame", FeatureName::BbShell).unwrap().point(),
            dy_rear_axle,
            dy.feature_point("frame", FeatureName::Collar).unwrap().point(),
            dy.feature_point("frame", FeatureName::HeadTubeTop).unwrap().point(),
            dy.feature_point("stem", FeatureName::BarClamp).unwrap().point(),
            dy.feature_point("handlebar", FeatureName::HandGrip).unwrap().point(),
        ];
        for i in 0..st_frame_pts.len() {
            for j in (i + 1)..st_frame_pts.len() {
                let d_st = st_frame_pts[i].distance_to(st_frame_pts[j]).value();
                let d_dy = dy_frame_pts[i].distance_to(dy_frame_pts[j]).value();
                prop_assert!((d_st - d_dy).abs() < 1e-6);
            }
        }

        // Saddle-clamped landmarks preserve rigid pairwise distances across load states.
        let st_saddle_pts = [
            st.feature_point("seatpost_cradle", FeatureName::SeatpostCradle).unwrap().point(),
            st.feature_point("saddle", FeatureName::SaddleRails).unwrap().point(),
            st.feature_point("saddle", FeatureName::Brp).unwrap().point(),
            st.feature_point("saddle", FeatureName::SitBones).unwrap().point(),
        ];
        let dy_saddle_pts = [
            dy.feature_point("seatpost_cradle", FeatureName::SeatpostCradle).unwrap().point(),
            dy.feature_point("saddle", FeatureName::SaddleRails).unwrap().point(),
            dy.feature_point("saddle", FeatureName::Brp).unwrap().point(),
            dy.feature_point("saddle", FeatureName::SitBones).unwrap().point(),
        ];
        for i in 0..st_saddle_pts.len() {
            for j in (i + 1)..st_saddle_pts.len() {
                let d_st = st_saddle_pts[i].distance_to(st_saddle_pts[j]).value();
                let d_dy = dy_saddle_pts[i].distance_to(dy_saddle_pts[j]).value();
                prop_assert!((d_st - d_dy).abs() < 1e-6);
            }
        }
    }

    #[test]
    fn longer_fork_slackens_angles_and_moves_brp_rearward(
        a2c_short in 470.0..520.0_f64,
        delta_a2c in 1.0..40.0_f64,
    ) {
        let frame = make_frame_spec(430.0, 630.0, 68.0, 74.0);
        let post = SeatpostSpec::rigid(Mm::from_const(400.0), Mm::from_const(100.0), Mm::from_const(365.0), Mm::ZERO, Mm::from_const(40.0)).unwrap();
        let stem = StemSpec::new(Mm::from_const(40.0), Mm::from_const(70.0), Deg::from_const(6.0)).unwrap();
        let wheel = WheelSpec::new(Mm::from_const(372.0)).unwrap();

        let build_with_a2c = |a2c: f64| {
            let fork = ForkSpec::rigid(Mm::try_new(a2c).unwrap(), Mm::from_const(44.0), Steerer::Tapered).unwrap();
            let assembled = assemble_bike(
                &BikeParts {
                    frame,
                    bottom_bracket: BottomBracketSpec::concentric(),
                    lower_cup: frame.chart().default_lower_cup,
                    upper_headset: UpperHeadsetSpec::new(Mm::from_const(6.0), Mm::from_const(30.0)).unwrap(),
                    fork,
                    rear_wheel: wheel,
                    front_wheel: wheel,
                    seatpost: post,
                    saddle: common::sqlab_saddle().spec(),
                    stem,
                    handlebar: make_handlebar_spec(),
                },
                None,
            ).unwrap();
            let cfg = solve_clamps_cfg(
                &assembled.tree,
                &assembled.dynamic_load,
                Mm::from_const(160.0),
                Mm::ZERO,
                Mm::from_const(15.0),
                Deg::from_const(5.0),
                None,
            );
            let placed = place_on_ground(&assembled.tree, &cfg, &assembled.dynamic_load).unwrap();
            let metrics = handling_metrics(&placed).unwrap();
            let brp = placed.feature_point("saddle", FeatureName::Brp).unwrap().point();
            (metrics, brp)
        };

        let (short_m, short_brp) = build_with_a2c(a2c_short);
        let (long_m, long_brp) = build_with_a2c(a2c_short + delta_a2c);

        prop_assert!(long_m.pitch > short_m.pitch);
        prop_assert!(long_m.leveled_hta < short_m.leveled_hta);
        prop_assert!(long_m.leveled_sta < short_m.leveled_sta);
        prop_assert!(long_brp.x() < short_brp.x());
    }

    #[test]
    fn fit_target_polar_roundtrip_and_hand_relation_laws(
        height in 650.0..850.0_f64,
        brp_angle in 70.0..78.0_f64,
        delta in -2.5..2.5_f64,
        grip_dist in 550.0..750.0_f64,
        grip_elev in -5.0..15.0_f64,
    ) {
        let frame = make_frame_spec(430.0, 635.0, 68.0, 74.0);
        let fork = ForkSpec::rigid(Mm::from_const(490.0), Mm::from_const(44.0), Steerer::Tapered).unwrap();
        let post = SeatpostSpec::rigid(Mm::from_const(380.0), Mm::from_const(100.0), Mm::from_const(280.0), Mm::ZERO, Mm::from_const(42.0)).unwrap();
        let stem = StemSpec::new(Mm::from_const(40.0), Mm::from_const(80.0), Deg::from_const(6.0)).unwrap();
        let wheel = WheelSpec::new(Mm::from_const(372.0)).unwrap();
        let assembled = assemble_bike(
            &BikeParts {
                frame,
                bottom_bracket: BottomBracketSpec::eccentric(Mm::from_const(8.5), Deg::from_const(-180.0), Deg::from_const(180.0)).unwrap(),
                lower_cup: frame.chart().default_lower_cup,
                upper_headset: UpperHeadsetSpec::new(Mm::from_const(6.0), Mm::from_const(30.0)).unwrap(),
                fork,
                rear_wheel: wheel,
                front_wheel: wheel,
                seatpost: post,
                saddle: common::sqlab_saddle().spec(),
                stem,
                handlebar: make_handlebar_spec(),
            },
            None,
        ).unwrap();
        let cfg = solve_clamps_cfg(
            &assembled.tree,
            &assembled.dynamic_load,
            Mm::from_const(160.0),
            Mm::ZERO,
            Mm::ZERO,
            Deg::from_const(5.0),
            Some(Deg::from_const(45.0)),
        );
        let placed = place_on_ground(&assembled.tree, &cfg, &assembled.dynamic_load).unwrap();
        let datum = fit_frame(&placed).unwrap();

        let brp = BrpPosture::new(Mm::try_new(height).unwrap(), BrpAngle::try_new(brp_angle).unwrap()).unwrap();
        let pt_p = brp.in_world(datum);
        let back = BrpPosture::from_point(datum, pt_p).unwrap();
        prop_assert!((back.height.value() - height).abs() < 1e-9);
        prop_assert!((back.brp_angle.value() - brp_angle).abs() < 1e-9);

        let coupled = FitTarget {
            brp,
            hands: HandRelation::CoupledToBrp {
                distance: Mm::try_new(grip_dist).unwrap(),
                elevation_angle: Deg::try_new(grip_elev).unwrap(),
            },
        };
        let coupled_shifted = coupled.shift_brp_angle(Deg::try_new(delta).unwrap());
        let d_before = (coupled.grip_offset() - coupled.brp_offset()).norm().value();
        let d_after = (coupled_shifted.grip_offset() - coupled_shifted.brp_offset()).norm().value();
        prop_assert!((d_before - d_after).abs() < 1e-9);
        let elev_after = (coupled_shifted.grip_offset() - coupled_shifted.brp_offset())
            .heading()
            .unwrap()
            .deg()
            .value();
        prop_assert!((elev_after - grip_elev).abs() < 1e-9);

        let fixed_grip_offset = Vector::<World>::new(Mm::from_const(450.0), Mm::from_const(740.0));
        let fixed = FitTarget {
            brp,
            hands: HandRelation::FixedHands { grip_offset: fixed_grip_offset },
        };
        let fixed_shifted = fixed.shift_brp_angle(Deg::try_new(delta).unwrap());
        prop_assert_eq!(fixed_shifted.grip_offset(), fixed_grip_offset);
        prop_assert!(
            (fixed_shifted.brp.brp_angle.value() - (brp_angle + delta)).abs() < 1e-12
        );
    }

    #[test]
    fn fit_and_reach_are_invariant_under_origin_shift_with_eccentric_bb(
        eccentric_offset in 2.0..15.0_f64,
        bb_angle in -120.0..120.0_f64,
        shift_x in -500.0..500.0_f64,
        shift_y in -500.0..500.0_f64,
        insertion in 130.0..230.0_f64,
        rail_offset in -6.0..6.0_f64,
        spacer_idx in 0_u32..=6_u32,
    ) {
        let frame = FrameSpec::new(FrameChart {
            reach: bike::ReachDimension::Reach(Mm::from_const(430.0)),
            stack: Mm::from_const(635.0),
            head_tube_angle: Deg::from_const(68.0),
            seat_tube_angle: Deg::from_const(74.0),
            head_tube_length: Mm::from_const(120.0),
            seat_tube: bike::SeatTubeDimension::Length(Mm::from_const(490.0)),
            bb_drop: Mm::from_const(70.0),
            chainstay: Mm::from_const(445.0),
            lower_bore: bike::LowerBore::Pressed44,
            default_lower_cup: bike::LowerCupSpec::new(
                bike::LowerCupStandard::Ec44,
                Mm::from_const(12.0),
            ).unwrap(),
            max_post_insertion: Some(Mm::from_const(290.0)),
            min_frame_insertion: Mm::ZERO,
        }).unwrap();
        let ebb = BottomBracketSpec::eccentric(
            Mm::try_new(eccentric_offset).unwrap(),
            Deg::try_new(bb_angle - 60.0).unwrap(),
            Deg::try_new(bb_angle + 60.0).unwrap(),
        ).unwrap();
        let fork = ForkSpec::rigid(Mm::from_const(490.0), Mm::from_const(44.0), Steerer::Tapered).unwrap();
        let post = SeatpostSpec::rigid(
            Mm::from_const(380.0),
            Mm::from_const(100.0),
            Mm::from_const(280.0),
            Mm::ZERO,
            Mm::from_const(42.0),
        ).unwrap();
        let stem = StemSpec::new(Mm::from_const(40.0), Mm::from_const(80.0), Deg::from_const(6.0)).unwrap();

        let (tree_ref, load_ref) = assemble_with_shifted_frame_features(
            frame,
            Vector::new(Mm::ZERO, Mm::ZERO),
            ebb,
            fork,
            post,
            stem,
        );
        let (tree_shifted, load_shifted) = assemble_with_shifted_frame_features(
            frame,
            Vector::new(Mm::try_new(shift_x).unwrap(), Mm::try_new(shift_y).unwrap()),
            ebb,
            fork,
            post,
            stem,
        );

        let bb_deg = Deg::try_new(bb_angle).unwrap();
        let cfg = solve_clamps_cfg(
            &tree_ref,
            &load_ref,
            Mm::try_new(insertion).unwrap(),
            Mm::try_new(rail_offset).unwrap(),
            Mm::try_new(f64::from(spacer_idx * 5)).unwrap(),
            Deg::from_const(5.0),
            Some(bb_deg),
        );
        let placed = place_on_ground(&tree_ref, &cfg, &load_ref).unwrap();
        let datum = fit_frame(&placed).unwrap();
        let brp_pt = placed.feature_point("saddle", FeatureName::Brp).unwrap();
        let grip_pt = placed.feature_point("handlebar", FeatureName::HandGrip).unwrap();
        let target = FitTarget::coupled_from_points(datum, brp_pt, grip_pt).unwrap();

        let oval = GripOval {
            semi_minor: Mm::from_const(12.0),
            semi_major: Mm::from_const(24.0),
            major_axis_heading: Heading::new(Deg::from_const(45.0)),
        };

        // 1. BrpParallelogram & CockpitReach must be identical across the origin shift.
        let para_a = BrpParallelogram::from_tree(&tree_ref, &load_ref, Deg::from_const(5.0), Some(bb_deg)).unwrap();
        let para_b = BrpParallelogram::from_tree(&tree_shifted, &load_shifted, Deg::from_const(5.0), Some(bb_deg)).unwrap();
        for (ca, cb) in para_a.corners().iter().zip(para_b.corners().iter()) {
            prop_assert!((*ca - *cb).norm().value() < 1e-8);
        }

        let cockpit_a = CockpitReach::from_trees(
            std::slice::from_ref(&tree_ref),
            &load_ref,
            Heading::new(Deg::ZERO),
            Some(bb_deg),
            Mm::from_const(5.0),
            oval,
        ).unwrap();
        let cockpit_b = CockpitReach::from_trees(
            std::slice::from_ref(&tree_shifted),
            &load_shifted,
            Heading::new(Deg::ZERO),
            Some(bb_deg),
            Mm::from_const(5.0),
            oval,
        ).unwrap();
        let steps_a = cockpit_a.all_steps(target.grip_offset());
        let steps_b = cockpit_b.all_steps(target.grip_offset());
        prop_assert_eq!(steps_a.len(), steps_b.len());
        for (sa, sb) in steps_a.iter().zip(steps_b.iter()) {
            prop_assert!((sa.grip_oval_r - sb.grip_oval_r).abs() < 1e-9);
            prop_assert!((sa.placed_grip_offset - sb.placed_grip_offset).norm().value() < 1e-8);
        }

        // 2. Full fit() with EBB sweep must produce identical setups across the origin shift,
        //    and every setup must round-trip cleanly through place_on_ground.
        let goals = FitGoals {
            load_state: LoadState::Dynamic,
            target,
            rail_pitch: Deg::from_const(5.0),
            bar_heading: Heading::new(Deg::ZERO),
            grip_oval: oval,
            spacer_step: Mm::from_const(5.0),
            eccentric_bb_step: Some(Deg::from_const(60.0)),
        };
        let out_a = fit(&tree_ref, &load_ref, &goals).unwrap();
        let out_b = fit(&tree_shifted, &load_shifted, &goals).unwrap();
        match (out_a, out_b) {
            (FitOutcome::Reachable { setups: sa }, FitOutcome::Reachable { setups: sb }) => {
                prop_assert_eq!(sa.len(), sb.len());
                prop_assert!(!sa.is_empty());
                for (a, b) in sa.iter().zip(sb.iter()) {
                    prop_assert!((a.measurements.grip_oval_r - b.measurements.grip_oval_r).abs() < 1e-8);
                    prop_assert!(
                        (a.measurements.bb_spindle_height.value()
                            - b.measurements.bb_spindle_height.value())
                        .abs()
                            < 1e-8
                    );
                    prop_assert!(
                        (a.measurements.grip_error - b.measurements.grip_error)
                            .norm()
                            .value()
                            < 1e-8
                    );

                    // Verify physical round-trip on the EBB setup: both BRP and HandGrip goals hold.
                    let rebuilt = place_on_ground(&tree_ref, &a.configuration, &load_ref).unwrap();
                    let rebuilt_datum = fit_frame(&rebuilt).unwrap();
                    let rebuilt_brp = rebuilt.feature_point("saddle", FeatureName::Brp).unwrap();
                    let rebuilt_grip = rebuilt.feature_point("handlebar", FeatureName::HandGrip).unwrap();
                    prop_assert!(
                        rebuilt_brp.point().distance_to(target.brp_in_world(rebuilt_datum).point()).value()
                            < 1e-8
                    );
                    let r_check = oval
                        .normalized_radius_offset(
                            target.grip_offset(),
                            rebuilt_datum.offset_to(rebuilt_grip).unwrap().vector(),
                        )
                        .unwrap();
                    prop_assert!((r_check - a.measurements.grip_oval_r).abs() < 1e-8);
                    prop_assert!(r_check <= 1.0 + bike::FIT_OVAL_TOLERANCE);
                    let spindle_h = rebuilt_datum.spindle().point().y().value()
                        - rebuilt.rear_tire_contact().point().y().value();
                    prop_assert!((spindle_h - a.measurements.bb_spindle_height.value()).abs() < 1e-8);
                }
            }
            (other_a, other_b) => prop_assert!(false, "expected Reachable on both, got {other_a:?} vs {other_b:?}"),
        }
    }
}
