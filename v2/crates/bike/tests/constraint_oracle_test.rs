//! Checks ground leveling, dynamic clamp goals, bounded slide axes, and passive
//! sag deflections directly on assembled trees against independent solves.

mod common;

use bike::{
    BikeLoad, BikeParts, BottomBracketSpec, BrpAngle, BrpParallelogram, BrpPosture, CockpitReach,
    Configuration, Deg, FeatureName, FitGoals, FitOutcome, FitTarget, ForkSpec, FrameSpec,
    GripOval, HandRelation, HandlebarSpec, Heading, JointValue, Load, LoadState, Mm, PartLocal,
    SagPct, SeatpostSpec, Steerer, StemSpec, UpperHeadsetSpec, Vector, WheelSpec, assemble_bike,
    fit, fit_frame, handling_metrics, place, place_on_ground,
};

fn sample_frame() -> FrameSpec {
    let mut chart = common::test_chart(426.200, 643.196, 67.8395, 74.8395);
    chart.head_tube_length = Mm::from_const(140.0);
    chart.bb_drop = Mm::from_const(72.0);
    chart.chainstay = Mm::from_const(450.0);
    FrameSpec::new(chart).unwrap()
}

fn sample_suspension_fork() -> ForkSpec {
    ForkSpec::suspension(
        Mm::from_const(514.5),
        Mm::from_const(44.0),
        Mm::from_const(110.0),
        Steerer::Tapered,
    )
    .unwrap()
}

fn sample_suspension_sag() -> SagPct {
    SagPct::new(15.0).unwrap()
}

fn sample_rigid_fork() -> ForkSpec {
    ForkSpec::rigid(
        Mm::from_const(490.0),
        Mm::from_const(44.0),
        Steerer::Tapered,
    )
    .unwrap()
}

fn sample_linkage_post() -> SeatpostSpec {
    SeatpostSpec::linkage(
        Mm::from_const(350.0),
        Mm::from_const(100.0),
        Mm::from_const(270.0),
        Mm::from_const(12.0),
        Mm::from_const(44.0),
        Mm::from_const(-4.3),
        Mm::from_const(9.5),
    )
    .unwrap()
}

fn sample_handlebar() -> HandlebarSpec {
    HandlebarSpec::new(Vector::<PartLocal>::new(
        Mm::from_const(-58.2),
        Mm::from_const(36.7),
    ))
    .unwrap()
}

fn newton_level_pitch_deg(rx: f64, ry: f64, fx: f64, fy: f64) -> f64 {
    let dx = fx - rx;
    let dy = fy - ry;
    let mut theta = 0.0_f64;
    for _ in 0..12 {
        let (s, c) = theta.sin_cos();
        let residual = dx * s + dy * c;
        let deriv = dx * c - dy * s;
        let step = residual / deriv;
        theta -= step;
        if step.abs() < 1e-15 {
            break;
        }
    }
    theta.to_degrees()
}

fn neutral_cfg(ins: Mm, rail: Mm, spacers: Mm, saddle_tilt: Deg, bar_clamp: Deg) -> Configuration {
    Configuration::new(vec![
        ("seat_insertion".into(), JointValue::Distance(ins)),
        ("saddle_tilt".into(), JointValue::Angle(saddle_tilt)),
        ("rail_offset".into(), JointValue::Distance(rail)),
        ("stem_spacers".into(), JointValue::Distance(spacers)),
        ("bar_clamp".into(), JointValue::Angle(bar_clamp)),
    ])
    .unwrap()
}

#[test]
fn ground_mate_matches_independent_newton_solve() {
    let frame = sample_frame();
    let cup = frame.chart().default_lower_cup;
    let wheel = WheelSpec::new(Mm::from_const(372.0)).unwrap();
    let stem = StemSpec::new(
        Mm::from_const(40.0),
        Mm::from_const(80.0),
        Deg::from_const(6.0),
    )
    .unwrap();

    for (fork, fork_sag) in [
        (sample_rigid_fork(), None),
        (sample_suspension_fork(), Some(sample_suspension_sag())),
    ] {
        let is_suspension = fork_sag.is_some();
        let assembled = assemble_bike(
            &BikeParts {
                frame,
                bottom_bracket: BottomBracketSpec::concentric(),
                lower_cup: cup,
                upper_headset: UpperHeadsetSpec::new(Mm::from_const(16.0), Mm::from_const(30.0))
                    .unwrap(),
                fork,
                rear_wheel: wheel,
                front_wheel: wheel,
                seatpost: sample_linkage_post(),
                saddle: common::sqlab_saddle().spec(),
                stem,
                handlebar: sample_handlebar(),
            },
            fork_sag,
        )
        .unwrap();
        let cfg = neutral_cfg(
            Mm::from_const(150.0),
            Mm::ZERO,
            Mm::ZERO,
            Deg::ZERO,
            Deg::ZERO,
        );
        let front_link = if is_suspension { "fork_lowers" } else { "fork" };

        for load in [&BikeLoad::Static, &assembled.dynamic_load] {
            let ground = place_on_ground(&assembled.tree, &cfg, load).unwrap();
            let metrics = handling_metrics(&ground).unwrap();
            let frame_to_world = ground.link_in_world("frame").unwrap();
            let rear_in_frame = frame_to_world.inverse().apply_point(
                ground
                    .feature_point("frame", FeatureName::RearAxle)
                    .unwrap()
                    .point(),
            );
            let front_in_frame = frame_to_world.inverse().apply_point(
                ground
                    .feature_point(front_link, FeatureName::FrontAxle)
                    .unwrap()
                    .point(),
            );
            let expected_pitch = newton_level_pitch_deg(
                rear_in_frame.x().value(),
                rear_in_frame.y().value(),
                front_in_frame.x().value(),
                front_in_frame.y().value(),
            );
            assert!((metrics.pitch.value() - expected_pitch).abs() < 1e-12);
            assert!(
                (ground.rear_tire_contact().point().y().value()
                    - ground.front_tire_contact().point().y().value())
                .abs()
                    < 1e-12
            );
            assert!(
                (metrics.wheelbase.value() - rear_in_frame.distance_to(front_in_frame).value())
                    .abs()
                    < 1e-12
            );
        }
    }
}

#[test]
fn dynamic_angle_clamps_satisfy_world_residuals_and_static_rigidity() {
    let frame = sample_frame();
    let fork = sample_suspension_fork();
    let post = sample_linkage_post();
    let stem = StemSpec::new(
        Mm::from_const(40.0),
        Mm::from_const(80.0),
        Deg::from_const(6.0),
    )
    .unwrap();
    let bar = sample_handlebar();
    let wheel = WheelSpec::new(Mm::from_const(372.0)).unwrap();
    let target_rail_pitch = Deg::from_const(5.0);

    let assembled = assemble_bike(
        &BikeParts {
            frame,
            bottom_bracket: BottomBracketSpec::concentric(),
            lower_cup: frame.chart().default_lower_cup,
            upper_headset: UpperHeadsetSpec::new(Mm::from_const(16.0), Mm::from_const(30.0))
                .unwrap(),
            fork,
            rear_wheel: wheel,
            front_wheel: wheel,
            seatpost: post,
            saddle: common::sqlab_saddle().spec(),
            stem,
            handlebar: bar,
        },
        Some(sample_suspension_sag()),
    )
    .unwrap();

    // Pick a reachable BRP/grip target in the middle of the envelope and solve via fit().
    let para = BrpParallelogram::from_tree(
        &assembled.tree,
        &assembled.dynamic_load,
        target_rail_pitch,
        None,
    )
    .unwrap();
    let c = para.corners();
    let mid_brp = (c[0] + c[1] + c[2] + c[3]).scale(0.25);
    let cockpit = CockpitReach::from_trees(
        std::slice::from_ref(&assembled.tree),
        &assembled.dynamic_load,
        Heading::new(Deg::ZERO),
        None,
        Mm::from_const(1.0),
        GripOval {
            semi_minor: Mm::from_const(10.0),
            semi_major: Mm::from_const(20.0),
            major_axis_heading: Heading::new(Deg::ZERO),
        },
    )
    .unwrap();
    let (_, seg_a, seg_b) = cockpit.stem_segments()[0];
    let mid_grip = (seg_a + seg_b).scale(0.5);
    let target = FitTarget {
        brp: BrpPosture::new(
            mid_brp.norm(),
            BrpAngle::from_ccw_heading(mid_brp.heading().unwrap().deg()),
        )
        .unwrap(),
        hands: HandRelation::FixedHands {
            grip_offset: mid_grip,
        },
    };
    let FitOutcome::Reachable { setups } = fit(
        &assembled.tree,
        &assembled.dynamic_load,
        &FitGoals {
            load_state: LoadState::Dynamic,
            target,
            rail_pitch: target_rail_pitch,
            bar_heading: Heading::new(Deg::ZERO),
            grip_oval: GripOval {
                semi_minor: Mm::from_const(10.0),
                semi_major: Mm::from_const(20.0),
                major_axis_heading: Heading::new(Deg::ZERO),
            },
            spacer_step: Mm::from_const(1.0),
            eccentric_bb_step: None,
        },
    )
    .unwrap() else {
        panic!("expected Reachable");
    };

    let cfg = &setups[0].configuration;
    let st = place_on_ground(&assembled.tree, cfg, &BikeLoad::Static).unwrap();
    let dy = place_on_ground(&assembled.tree, cfg, &assembled.dynamic_load).unwrap();

    // Dynamic world target angle constraints hold strictly.
    let dy_rails = dy.feature_pose("saddle", FeatureName::SaddleRails).unwrap();
    let st_rails = st.feature_pose("saddle", FeatureName::SaddleRails).unwrap();
    assert!((dy_rails.heading().deg().value() - target_rail_pitch.value()).abs() < 1e-12);

    let dy_bar_clamp = dy.feature_pose("stem", FeatureName::BarClamp).unwrap();
    let st_bar_clamp = st.feature_pose("stem", FeatureName::BarClamp).unwrap();
    let dy_grip = dy
        .feature_point("handlebar", FeatureName::HandGrip)
        .unwrap()
        .point();
    let st_grip = st
        .feature_point("handlebar", FeatureName::HandGrip)
        .unwrap()
        .point();
    let dyn_bar_vec = dy_grip - dy_bar_clamp.origin();
    assert!((dyn_bar_vec.dx().value() - bar.clamp_to_grip().dx().value()).abs() < 1e-12);
    assert!((dyn_bar_vec.dy().value() - bar.clamp_to_grip().dy().value()).abs() < 1e-12);

    // Rigid bolt angles stay locked between static and dynamic world, so static tilts by frame pitch delta.
    let dy_cradle = dy
        .feature_pose("seatpost_cradle", FeatureName::SeatpostCradle)
        .unwrap();
    let st_cradle = st
        .feature_pose("seatpost_cradle", FeatureName::SeatpostCradle)
        .unwrap();
    let dyn_rail_bolt = (dy_rails.heading() - dy_cradle.heading()).wrapped().value();
    let st_rail_bolt = (st_rails.heading() - st_cradle.heading()).wrapped().value();
    assert!((dyn_rail_bolt - st_rail_bolt).abs() < 1e-12);

    let expected_pitch_delta = handling_metrics(&dy)
        .unwrap()
        .pitch
        .checked_sub(handling_metrics(&st).unwrap().pitch)
        .unwrap()
        .value();
    let actual_rail_delta = dy_rails
        .heading()
        .deg()
        .checked_sub(st_rails.heading().deg())
        .unwrap()
        .wrapped()
        .value();
    assert!((actual_rail_delta - expected_pitch_delta).abs() < 1e-12);

    let dyn_bar_heading = dy_bar_clamp.origin().angle_to(dy_grip).deg().value();
    let st_bar_heading = st_bar_clamp.origin().angle_to(st_grip).deg().value();
    let dyn_bar_bolt = dyn_bar_heading - dy_bar_clamp.heading().deg().value();
    let st_bar_bolt = st_bar_heading - st_bar_clamp.heading().deg().value();
    assert!(((dyn_bar_bolt - st_bar_bolt + 540.0) % 360.0 - 180.0).abs() < 1e-12);
}

#[test]
fn bounded_slides_match_exact_reach_axes_and_preserve_rigid_bones() {
    let frame = sample_frame();
    let fork = sample_suspension_fork();
    let post = sample_linkage_post();
    let stem = StemSpec::new(
        Mm::from_const(40.0),
        Mm::from_const(90.0),
        Deg::from_const(10.0),
    )
    .unwrap();
    let bar = sample_handlebar();
    let wheel = WheelSpec::new(Mm::from_const(372.0)).unwrap();
    let rail_pitch = Deg::from_const(5.0);

    let assembled = assemble_bike(
        &BikeParts {
            frame,
            bottom_bracket: BottomBracketSpec::concentric(),
            lower_cup: frame.chart().default_lower_cup,
            upper_headset: UpperHeadsetSpec::new(Mm::from_const(16.0), Mm::from_const(30.0))
                .unwrap(),
            fork,
            rear_wheel: wheel,
            front_wheel: wheel,
            seatpost: post,
            saddle: common::sqlab_saddle().spec(),
            stem,
            handlebar: bar,
        },
        Some(sample_suspension_sag()),
    )
    .unwrap();

    let para =
        BrpParallelogram::from_tree(&assembled.tree, &assembled.dynamic_load, rail_pitch, None)
            .unwrap();
    let [c0, c1, _c2, c3] = para.corners();
    let (min_ins, max_ins) = para.insertion_range();
    let (min_rail, max_rail) = para.rail_range();
    let expected_ins_dir = (c1 - c0).scale(1.0 / (max_ins.value() - min_ins.value()));
    let expected_rail_dir = (c3 - c0).scale(1.0 / (max_rail.value() - min_rail.value()));

    let probe = place_on_ground(
        &assembled.tree,
        &neutral_cfg(min_ins, min_rail, Mm::ZERO, Deg::ZERO, Deg::ZERO),
        &assembled.dynamic_load,
    )
    .unwrap();
    let saddle_tilt = (Heading::new(rail_pitch)
        - probe
            .feature_pose("saddle", FeatureName::SaddleRails)
            .unwrap()
            .heading())
    .wrapped();
    let bar_clamp = (Heading::new(Deg::ZERO)
        - probe
            .feature_pose("handlebar", FeatureName::HandGrip)
            .unwrap()
            .heading())
    .wrapped();

    let place_at = |ins: f64, rail: f64, sp: f64| {
        place_on_ground(
            &assembled.tree,
            &neutral_cfg(
                Mm::try_new(ins).unwrap(),
                Mm::try_new(rail).unwrap(),
                Mm::try_new(sp).unwrap(),
                saddle_tilt,
                bar_clamp,
            ),
            &assembled.dynamic_load,
        )
        .unwrap()
    };

    let p_base = place_at(140.0, -2.0, 0.0);
    let p_ins = place_at(190.0, -2.0, 0.0);
    let p_rail = place_at(140.0, 6.0, 0.0);

    let d_ins = p_ins
        .feature_point("saddle", FeatureName::Brp)
        .unwrap()
        .point()
        - p_base
            .feature_point("saddle", FeatureName::Brp)
            .unwrap()
            .point();
    let d_rail = p_rail
        .feature_point("saddle", FeatureName::Brp)
        .unwrap()
        .point()
        - p_base
            .feature_point("saddle", FeatureName::Brp)
            .unwrap()
            .point();
    assert!((d_ins - expected_ins_dir.scale(50.0)).norm().value() < 1e-11);
    assert!((d_rail - expected_rail_dir.scale(8.0)).norm().value() < 1e-11);

    // Saddle rigid bone length rail_center <-> brp stays invariant across slides.
    let bone_base = p_base
        .feature_point("saddle", FeatureName::SaddleRails)
        .unwrap()
        .point()
        .distance_to(
            p_base
                .feature_point("saddle", FeatureName::Brp)
                .unwrap()
                .point(),
        )
        .value();
    let bone_shifted = p_rail
        .feature_point("saddle", FeatureName::SaddleRails)
        .unwrap()
        .point()
        .distance_to(
            p_rail
                .feature_point("saddle", FeatureName::Brp)
                .unwrap()
                .point(),
        )
        .value();
    assert!((bone_base - bone_shifted).abs() < 1e-12);

    // Front stem-spacer slide translates grip strictly along CockpitReach segment.
    let cockpit = CockpitReach::from_trees(
        std::slice::from_ref(&assembled.tree),
        &assembled.dynamic_load,
        Heading::new(Deg::ZERO),
        None,
        Mm::from_const(1.0),
        GripOval {
            semi_minor: Mm::from_const(10.0),
            semi_major: Mm::from_const(20.0),
            major_axis_heading: Heading::new(Deg::ZERO),
        },
    )
    .unwrap();
    let (_, base_grip, expected_top_grip) = cockpit.stem_segments()[0];
    let top_front = place_at(140.0, -2.0, 30.0);
    let top_datum = fit_frame(&top_front).unwrap();
    let top_grip_offset = top_datum
        .offset_to(
            top_front
                .feature_point("handlebar", FeatureName::HandGrip)
                .unwrap(),
        )
        .unwrap()
        .vector();
    assert!((top_grip_offset - expected_top_grip).norm().value() < 1e-11);
    assert!(((expected_top_grip - base_grip).norm().value() - 30.0).abs() < 1e-12);
    assert!(
        (top_front
            .feature_point("stem", FeatureName::BarClamp)
            .unwrap()
            .point()
            .distance_to(
                top_front
                    .feature_point("handlebar", FeatureName::HandGrip)
                    .unwrap()
                    .point()
            )
            .value()
            - bar.clamp_to_grip().norm().value())
        .abs()
            < 1e-12
    );
}

#[test]
fn dynamic_clamp_headings_are_invariant_across_slide_ranges_and_sag_deflections_match() {
    let frame = sample_frame();
    let fork = sample_suspension_fork();
    let post = sample_linkage_post();
    let stem = StemSpec::new(
        Mm::from_const(40.0),
        Mm::from_const(90.0),
        Deg::from_const(10.0),
    )
    .unwrap();
    let wheel = WheelSpec::new(Mm::from_const(372.0)).unwrap();

    let assembled = assemble_bike(
        &BikeParts {
            frame,
            bottom_bracket: BottomBracketSpec::concentric(),
            lower_cup: frame.chart().default_lower_cup,
            upper_headset: UpperHeadsetSpec::new(Mm::from_const(16.0), Mm::from_const(30.0))
                .unwrap(),
            fork,
            rear_wheel: wheel,
            front_wheel: wheel,
            seatpost: post,
            saddle: common::sqlab_saddle().spec(),
            stem,
            handlebar: sample_handlebar(),
        },
        Some(sample_suspension_sag()),
    )
    .unwrap();

    let (min_ins, max_ins) = assembled.tree.slide_limits("seat_insertion").unwrap();
    let (min_rail, max_rail) = assembled.tree.slide_limits("rail_offset").unwrap();
    let (min_sp, max_sp) = assembled.tree.slide_limits("stem_spacers").unwrap();

    let p_min = place_on_ground(
        &assembled.tree,
        &neutral_cfg(
            min_ins,
            min_rail,
            min_sp,
            Deg::from_const(10.0),
            Deg::from_const(-20.0),
        ),
        &assembled.dynamic_load,
    )
    .unwrap();
    let p_max = place_on_ground(
        &assembled.tree,
        &neutral_cfg(
            max_ins,
            max_rail,
            max_sp,
            Deg::from_const(10.0),
            Deg::from_const(-20.0),
        ),
        &assembled.dynamic_load,
    )
    .unwrap();

    assert!(
        (p_min
            .feature_pose("saddle", FeatureName::SaddleRails)
            .unwrap()
            .heading()
            .deg()
            .value()
            - p_max
                .feature_pose("saddle", FeatureName::SaddleRails)
                .unwrap()
                .heading()
                .deg()
                .value())
        .abs()
            < 1e-12
    );
    assert!(
        (p_min
            .feature_pose("stem", FeatureName::BarClamp)
            .unwrap()
            .heading()
            .deg()
            .value()
            - p_max
                .feature_pose("stem", FeatureName::BarClamp)
                .unwrap()
                .heading()
                .deg()
                .value())
        .abs()
            < 1e-12
    );
    assert!(
        (p_min
            .feature_pose("handlebar", FeatureName::HandGrip)
            .unwrap()
            .heading()
            .deg()
            .value()
            - p_max
                .feature_pose("handlebar", FeatureName::HandGrip)
                .unwrap()
                .heading()
                .deg()
                .value())
        .abs()
            < 1e-12
    );

    // Passive sag joints move fork lowers and seatpost cradle by exact spec deflection distances.
    let cfg = neutral_cfg(min_ins, Mm::ZERO, Mm::ZERO, Deg::ZERO, Deg::ZERO);
    let BikeLoad::Dynamic(ref dyn_load) = assembled.dynamic_load else {
        unreachable!();
    };
    let zero_load = Load::new(vec![
        ("fork_sag".into(), JointValue::Distance(Mm::ZERO)),
        ("post_sag".into(), JointValue::Distance(Mm::ZERO)),
    ])
    .unwrap();
    let st_base = place(&assembled.tree, &cfg, &zero_load).unwrap();
    let dy_base = place(&assembled.tree, &cfg, dyn_load).unwrap();

    let fork_crown_inv = st_base.link_in_base("fork_crown").unwrap().inverse();
    let st_lowers_in_crown = st_base
        .link_in_base("fork_lowers")
        .unwrap()
        .compose(fork_crown_inv)
        .pose_in_dst()
        .origin();
    let dy_lowers_in_crown = dy_base
        .link_in_base("fork_lowers")
        .unwrap()
        .compose(fork_crown_inv)
        .pose_in_dst()
        .origin();
    let fork_sag = dy_lowers_in_crown - st_lowers_in_crown;
    assert!((fork_sag.dx().value() + 110.0 * 0.15).abs() < 1e-12);
    assert!(fork_sag.dy().value().abs() < 1e-12);

    let shaft_inv = st_base.link_in_base("seatpost_shaft").unwrap().inverse();
    let st_cradle_in_shaft = st_base
        .link_in_base("seatpost_cradle")
        .unwrap()
        .compose(shaft_inv)
        .pose_in_dst()
        .origin();
    let dy_cradle_in_shaft = dy_base
        .link_in_base("seatpost_cradle")
        .unwrap()
        .compose(shaft_inv)
        .pose_in_dst()
        .origin();
    let post_sag = dy_cradle_in_shaft - st_cradle_in_shaft;
    assert!((post_sag.dx().value() + 9.5).abs() < 1e-12);
    assert!((post_sag.dy().value() + 4.3).abs() < 1e-12);
}
