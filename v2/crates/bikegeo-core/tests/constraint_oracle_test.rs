use bikegeo_core::bike::{Build, BuildSettings, Frameset, FrontAssembly, RearAssembly};
use bikegeo_core::geometry::{DynamicWorld, Vector};
use bikegeo_core::parts::{
    Fork, Frame, FrameDimensions, Handlebar, LowerBore, LowerCup, LowerCupStandard, Saddle,
    SaddleDimensions, Seatpost, Steerer, Stem,
};
use bikegeo_core::reach::BrpParallelogram;
use bikegeo_core::units::{Deg, Mm, SagPct};

fn sample_frame() -> Frame {
    Frame::new(FrameDimensions {
        reach: Mm(426.200),
        stack: Mm(643.196),
        head_tube_angle: Deg(67.8395),
        seat_tube_angle: Deg(74.8395),
        head_tube_length: Mm(140.0),
        seat_tube_length: Mm(490.0),
        bb_drop: Mm(72.0),
        chainstay: Mm(450.0),
        lower_bore: LowerBore::Pressed44,
        default_lower_cup: LowerCup::new(LowerCupStandard::Ec44, Mm(12.0)).unwrap(),
        max_post_insertion: Some(Mm(290.0)),
        min_frame_insertion: Mm(0.0),
    })
    .unwrap()
}

fn sample_suspension_fork() -> Fork {
    Fork::suspension(
        Mm(514.5),
        Mm(44.0),
        Mm(110.0),
        SagPct::new(15.0).unwrap(),
        Steerer::Tapered,
    )
    .unwrap()
}

fn sample_rigid_fork() -> Fork {
    Fork::rigid(Mm(490.0), Mm(44.0), Steerer::Tapered).unwrap()
}

fn sample_linkage_post() -> Seatpost {
    Seatpost::linkage(
        Mm(350.0),
        Mm(100.0),
        Mm(270.0),
        Mm(12.0),
        Mm(44.0),
        Mm(-9.5),
        Mm(9.5),
    )
    .unwrap()
}

fn sample_saddle() -> Saddle {
    Saddle::new(SaddleDimensions {
        rail_center_to_brp: Mm(20.0),
        rail_center_to_sit_bones: Mm(-47.0),
        rail_to_brp_height: Mm(37.25),
        sit_bones_elevation: Mm(12.75),
        rail_length: Mm(60.0),
        nose_x: Mm(148.0),
        tail_x: Mm(-127.0),
        level_rail_pitch: Deg(5.0),
    })
    .unwrap()
}

fn sample_handlebar() -> Handlebar {
    Handlebar::from_dynamic_vector(Vector::<DynamicWorld>::new(Mm(-58.2), Mm(36.7))).unwrap()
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

#[test]
fn ground_mate_matches_independent_newton_solve() {
    let frame = sample_frame();
    let cup = frame.default_lower_cup();
    for fork in [sample_rigid_fork(), sample_suspension_fork()] {
        let fs = Frameset::mate(frame, cup, Mm(16.0), Mm(30.0), fork, Mm(372.0)).unwrap();

        let st = fs.place_static();
        let front_in_frame_static = st
            .frame_to_world
            .inverse()
            .apply_point(st.front_axle.origin());
        let expected_static_pitch = newton_level_pitch_deg(
            frame.rear_axle().x().0,
            frame.rear_axle().y().0,
            front_in_frame_static.x().0,
            front_in_frame_static.y().0,
        );
        assert!((st.pitch().0 - expected_static_pitch).abs() < 1e-12);
        assert!(
            (st.rear_tire_contact.origin().y().0 - st.front_tire_contact.origin().y().0).abs()
                < 1e-12
        );
        assert!(
            (st.rear_axle.origin().distance_to(st.front_axle.origin()).0
                - frame.rear_axle().distance_to(front_in_frame_static).0)
                .abs()
                < 1e-12
        );

        let dy = fs.place_dynamic();
        let front_in_frame_dyn = dy
            .frame_to_world
            .inverse()
            .apply_point(dy.front_axle.origin());
        let expected_dyn_pitch = newton_level_pitch_deg(
            frame.rear_axle().x().0,
            frame.rear_axle().y().0,
            front_in_frame_dyn.x().0,
            front_in_frame_dyn.y().0,
        );
        assert!((dy.pitch().0 - expected_dyn_pitch).abs() < 1e-12);
        assert!(
            (dy.rear_tire_contact.origin().y().0 - dy.front_tire_contact.origin().y().0).abs()
                < 1e-12
        );
    }
}

#[test]
fn dynamic_angle_clamps_satisfy_world_residuals_and_static_rigidity() {
    let frame = sample_frame();
    let fork = sample_suspension_fork();
    let fs = Frameset::mate(
        frame,
        frame.default_lower_cup(),
        Mm(16.0),
        Mm(30.0),
        fork,
        Mm(372.0),
    )
    .unwrap();
    let stem = Stem::new(Mm(40.0), Mm(80.0), Deg(6.0)).unwrap();
    let bar = sample_handlebar();
    let target_rail_pitch = Deg(5.0);

    let build = Build::assemble(
        fs,
        sample_linkage_post(),
        sample_saddle(),
        stem,
        bar,
        BuildSettings {
            insertion: Mm(150.0),
            rail_offset: Mm(3.0),
            dynamic_rail_pitch: target_rail_pitch,
            spacers: Mm(12.0),
        },
    )
    .unwrap();

    let st = build.place_static();
    let dy = build.place_dynamic();

    // Dynamic world target angle constraints hold strictly.
    assert!((dy.rail_center.heading().deg().0 - target_rail_pitch.0).abs() < 1e-12);
    let dyn_bar_vec = dy.hand_grip.origin() - dy.bar_clamp.origin();
    assert!((dyn_bar_vec.dx().0 - bar.clamp_to_grip().dx().0).abs() < 1e-12);
    assert!((dyn_bar_vec.dy().0 - bar.clamp_to_grip().dy().0).abs() < 1e-12);

    // Rigid bolt angles stay locked between static and dynamic world, so static tilts by frame pitch delta.
    let dyn_rail_bolt = (dy.rail_center.heading() - dy.rail_pivot.heading())
        .wrapped()
        .0;
    let st_rail_bolt = (st.rail_center.heading() - st.rail_pivot.heading())
        .wrapped()
        .0;
    assert!((dyn_rail_bolt - st_rail_bolt).abs() < 1e-12);

    let expected_pitch_delta = (dy.frameset.pitch() - st.frameset.pitch()).0;
    let actual_rail_delta = (dy.rail_center.heading().deg() - st.rail_center.heading().deg())
        .wrapped()
        .0;
    assert!((actual_rail_delta - expected_pitch_delta).abs() < 1e-12);

    let dyn_bar_heading = dy
        .bar_clamp
        .origin()
        .angle_to(dy.hand_grip.origin())
        .deg()
        .0;
    let st_bar_heading = st
        .bar_clamp
        .origin()
        .angle_to(st.hand_grip.origin())
        .deg()
        .0;
    let dyn_bar_bolt = dyn_bar_heading - dy.bar_clamp.heading().deg().0;
    let st_bar_bolt = st_bar_heading - st.bar_clamp.heading().deg().0;
    assert!(((dyn_bar_bolt - st_bar_bolt + 540.0) % 360.0 - 180.0).abs() < 1e-12);
}

#[test]
fn bounded_slides_match_exact_reach_axes_and_preserve_rigid_bones() {
    let frame = sample_frame();
    let fork = sample_suspension_fork();
    let fs = Frameset::mate(
        frame,
        frame.default_lower_cup(),
        Mm(16.0),
        Mm(30.0),
        fork,
        Mm(372.0),
    )
    .unwrap();
    let dyn_fs = fs.place_dynamic();
    let post = sample_linkage_post();
    let saddle = sample_saddle();
    let rail_pitch = Deg(5.0);

    let rear = RearAssembly::new(fs, post, saddle, rail_pitch).unwrap();
    let para = BrpParallelogram::new(&fs, post, saddle, rail_pitch).unwrap();
    let [c0, c1, _c2, c3] = para.corners();

    let (min_ins, max_ins) = rear.insertion_slide().range();
    let (min_rail, max_rail) = rear.rail_slide().range();
    let ins_span = max_ins.0 - min_ins.0;
    let rail_span = max_rail.0 - min_rail.0;
    let expected_ins_dir = (c1 - c0).scale(1.0 / ins_span);
    let expected_rail_dir = (c3 - c0).scale(1.0 / rail_span);

    let p_base = rear.place(&dyn_fs, Mm(140.0), Mm(-2.0)).unwrap();
    let p_ins = rear.place(&dyn_fs, Mm(190.0), Mm(-2.0)).unwrap();
    let p_rail = rear.place(&dyn_fs, Mm(140.0), Mm(6.0)).unwrap();

    let d_ins = p_ins.brp.origin() - p_base.brp.origin();
    let d_rail = p_rail.brp.origin() - p_base.brp.origin();
    assert!((d_ins - expected_ins_dir.scale(50.0)).norm().0 < 1e-11);
    assert!((d_rail - expected_rail_dir.scale(8.0)).norm().0 < 1e-11);

    // Saddle rigid bone length rail_center <-> brp stays invariant across slides.
    let bone_base = p_base
        .rail_center
        .origin()
        .distance_to(p_base.brp.origin())
        .0;
    let bone_shifted = p_rail
        .rail_center
        .origin()
        .distance_to(p_rail.brp.origin())
        .0;
    assert!((bone_base - bone_shifted).abs() < 1e-12);

    // Front stem-spacer slide translates grip strictly along spacer_heading.
    let stem = Stem::new(Mm(40.0), Mm(90.0), Deg(10.0)).unwrap();
    let bar = sample_handlebar();
    let front = FrontAssembly::new(fs, stem, bar).unwrap();
    let (base_grip, spacer_heading, (_, max_sp)) = front.grip_segment();
    let top_front = front.place(&dyn_fs, max_sp).unwrap();
    let expected_top_grip = base_grip + Vector::along(spacer_heading, max_sp);
    assert!(
        top_front
            .hand_grip
            .origin()
            .distance_to(expected_top_grip)
            .0
            < 1e-11
    );
    assert!(
        (top_front
            .bar_clamp
            .origin()
            .distance_to(top_front.hand_grip.origin())
            .0
            - bar.clamp_to_grip().norm().0)
            .abs()
            < 1e-12
    );
}

#[test]
fn dynamic_clamp_headings_are_invariant_across_slide_ranges_and_sag_deflections_match() {
    let frame = sample_frame();
    let fork = sample_suspension_fork();
    let fs = Frameset::mate(
        frame,
        frame.default_lower_cup(),
        Mm(16.0),
        Mm(30.0),
        fork,
        Mm(372.0),
    )
    .unwrap();
    let dyn_fs = fs.place_dynamic();
    let post = sample_linkage_post();
    let saddle = sample_saddle();
    let rear = RearAssembly::new(fs, post, saddle, Deg(5.0)).unwrap();

    let (min_ins, max_ins) = rear.insertion_slide().range();
    let (min_rail, max_rail) = rear.rail_slide().range();
    let r_min = rear.place(&dyn_fs, min_ins, min_rail).unwrap();
    let r_max = rear.place(&dyn_fs, max_ins, max_rail).unwrap();
    assert!(
        (r_min.rail_center.heading().deg().0 - r_max.rail_center.heading().deg().0).abs() < 1e-12
    );

    let stem = Stem::new(Mm(40.0), Mm(90.0), Deg(10.0)).unwrap();
    let bar = sample_handlebar();
    let front = FrontAssembly::new(fs, stem, bar).unwrap();
    let (min_sp, max_sp) = front.spacers_slide().range();
    let f_min = front.place(&dyn_fs, min_sp).unwrap();
    let f_max = front.place(&dyn_fs, max_sp).unwrap();
    assert!((f_min.bar_clamp.heading().deg().0 - f_max.bar_clamp.heading().deg().0).abs() < 1e-12);
    assert!((f_min.hand_grip.heading().deg().0 - f_max.hand_grip.heading().deg().0).abs() < 1e-12);

    // Unified LoadDeflection captures fork and linkage seatpost sag deltas exactly.
    let fork_sag = fork.axle_deflection().delta();
    assert!((fork_sag.dx().0 - (-110.0 * 0.15)).abs() < 1e-12);
    assert!(fork_sag.dy().0.abs() < 1e-12);

    let post_sag = post.cradle_deflection().delta();
    assert!((post_sag.dx().0 - (-9.5)).abs() < 1e-12);
    assert!((post_sag.dy().0 - 9.5).abs() < 1e-12);
}
