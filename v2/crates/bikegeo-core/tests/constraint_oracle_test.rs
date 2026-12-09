//! Checks the ground mate and dynamic-angle clamps against independent solves
//! of the same constraints.

mod common;

use bikegeo_core::BrpParallelogram;

use bikegeo_core::{Build, BuildSettings, Frameset, FrontAssembly, RearAssembly};
use bikegeo_core::{Deg, Mm, SagPct};
use bikegeo_core::{Fork, Frame, Handlebar, HandlebarSpec, Saddle, Seatpost, Steerer, Stem};
use bikegeo_core::{PartLocal, Vector};

fn sample_frame() -> Frame {
    let mut chart = common::test_chart(426.200, 643.196, 67.8395, 74.8395);
    chart.head_tube_length = Mm::from_const(140.0);
    chart.bb_drop = Mm::from_const(72.0);
    chart.chainstay = Mm::from_const(450.0);
    common::frame(chart)
}

fn sample_suspension_fork() -> Fork {
    Fork::suspension(
        Mm::from_const(514.5),
        Mm::from_const(44.0),
        Mm::from_const(110.0),
        SagPct::new(15.0).unwrap(),
        Steerer::Tapered,
    )
    .unwrap()
}

fn sample_rigid_fork() -> Fork {
    Fork::rigid(
        Mm::from_const(490.0),
        Mm::from_const(44.0),
        Steerer::Tapered,
    )
    .unwrap()
}

fn sample_linkage_post() -> Seatpost {
    Seatpost::linkage(
        Mm::from_const(350.0),
        Mm::from_const(100.0),
        Mm::from_const(270.0),
        Mm::from_const(12.0),
        Mm::from_const(44.0),
        Mm::from_const(-9.5),
        Mm::from_const(9.5),
    )
    .unwrap()
}

fn sample_saddle() -> Saddle {
    common::sqlab_saddle()
}

fn sample_handlebar() -> Handlebar {
    Handlebar::from_spec(
        HandlebarSpec::new(Vector::<PartLocal>::new(
            Mm::from_const(-58.2),
            Mm::from_const(36.7),
        ))
        .unwrap(),
    )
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
        let fs = Frameset::mate(
            frame,
            cup,
            Mm::from_const(16.0),
            Mm::from_const(30.0),
            fork,
            Mm::from_const(372.0),
        )
        .unwrap();

        let st = fs.place_static();
        let front_in_frame_static = st
            .frame_to_world
            .inverse()
            .apply_point(st.front_axle.origin());
        let expected_static_pitch = newton_level_pitch_deg(
            frame.rear_axle().x().value(),
            frame.rear_axle().y().value(),
            front_in_frame_static.x().value(),
            front_in_frame_static.y().value(),
        );
        assert!((st.pitch().value() - expected_static_pitch).abs() < 1e-12);
        assert!(
            (st.rear_tire_contact.origin().y().value()
                - st.front_tire_contact.origin().y().value())
            .abs()
                < 1e-12
        );
        assert!(
            (st.rear_axle
                .origin()
                .distance_to(st.front_axle.origin())
                .value()
                - frame.rear_axle().distance_to(front_in_frame_static).value())
            .abs()
                < 1e-12
        );

        let dy = fs.place_dynamic();
        let front_in_frame_dyn = dy
            .frame_to_world
            .inverse()
            .apply_point(dy.front_axle.origin());
        let expected_dyn_pitch = newton_level_pitch_deg(
            frame.rear_axle().x().value(),
            frame.rear_axle().y().value(),
            front_in_frame_dyn.x().value(),
            front_in_frame_dyn.y().value(),
        );
        assert!((dy.pitch().value() - expected_dyn_pitch).abs() < 1e-12);
        assert!(
            (dy.rear_tire_contact.origin().y().value()
                - dy.front_tire_contact.origin().y().value())
            .abs()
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
        Mm::from_const(16.0),
        Mm::from_const(30.0),
        fork,
        Mm::from_const(372.0),
    )
    .unwrap();
    let stem = Stem::new(
        Mm::from_const(40.0),
        Mm::from_const(80.0),
        Deg::from_const(6.0),
    )
    .unwrap();
    let bar = sample_handlebar();
    let target_rail_pitch = Deg::from_const(5.0);

    let build = Build::assemble(
        fs,
        sample_linkage_post(),
        sample_saddle(),
        stem,
        bar,
        BuildSettings {
            insertion: Mm::from_const(150.0),
            rail_offset: Mm::from_const(3.0),
            dynamic_rail_pitch: target_rail_pitch,
            spacers: Mm::from_const(12.0),
        },
    )
    .unwrap();

    let st = build.place_static();
    let dy = build.place_dynamic();

    // Dynamic world target angle constraints hold strictly.
    assert!((dy.rail_center.heading().deg().value() - target_rail_pitch.value()).abs() < 1e-12);
    let dyn_bar_vec = dy.hand_grip.origin() - dy.bar_clamp.origin();
    assert!((dyn_bar_vec.dx().value() - bar.clamp_to_grip().dx().value()).abs() < 1e-12);
    assert!((dyn_bar_vec.dy().value() - bar.clamp_to_grip().dy().value()).abs() < 1e-12);

    // Rigid bolt angles stay locked between static and dynamic world, so static tilts by frame pitch delta.
    let dyn_rail_bolt = (dy.rail_center.heading() - dy.rail_pivot.heading())
        .wrapped()
        .value();
    let st_rail_bolt = (st.rail_center.heading() - st.rail_pivot.heading())
        .wrapped()
        .value();
    assert!((dyn_rail_bolt - st_rail_bolt).abs() < 1e-12);

    let expected_pitch_delta = dy
        .frameset
        .pitch()
        .checked_sub(st.frameset.pitch())
        .unwrap()
        .value();
    let actual_rail_delta = dy
        .rail_center
        .heading()
        .deg()
        .checked_sub(st.rail_center.heading().deg())
        .unwrap()
        .wrapped()
        .value();
    assert!((actual_rail_delta - expected_pitch_delta).abs() < 1e-12);

    let dyn_bar_heading = dy
        .bar_clamp
        .origin()
        .angle_to(dy.hand_grip.origin())
        .deg()
        .value();
    let st_bar_heading = st
        .bar_clamp
        .origin()
        .angle_to(st.hand_grip.origin())
        .deg()
        .value();
    let dyn_bar_bolt = dyn_bar_heading - dy.bar_clamp.heading().deg().value();
    let st_bar_bolt = st_bar_heading - st.bar_clamp.heading().deg().value();
    assert!(((dyn_bar_bolt - st_bar_bolt + 540.0) % 360.0 - 180.0).abs() < 1e-12);
}

#[test]
fn bounded_slides_match_exact_reach_axes_and_preserve_rigid_bones() {
    let frame = sample_frame();
    let fork = sample_suspension_fork();
    let fs = Frameset::mate(
        frame,
        frame.default_lower_cup(),
        Mm::from_const(16.0),
        Mm::from_const(30.0),
        fork,
        Mm::from_const(372.0),
    )
    .unwrap();
    let dyn_fs = fs.place_dynamic();
    let post = sample_linkage_post();
    let saddle = sample_saddle();
    let rail_pitch = Deg::from_const(5.0);

    let rear = RearAssembly::new(fs, post, saddle, rail_pitch).unwrap();
    let para = BrpParallelogram::new(&fs, post, saddle, rail_pitch).unwrap();
    let [c0, c1, _c2, c3] = para.corners();

    let (min_ins, max_ins) = rear.insertion_slide().range();
    let (min_rail, max_rail) = rear.rail_slide().range();
    let ins_span = max_ins.value() - min_ins.value();
    let rail_span = max_rail.value() - min_rail.value();
    let expected_ins_dir = (c1 - c0).scale(1.0 / ins_span);
    let expected_rail_dir = (c3 - c0).scale(1.0 / rail_span);

    let p_base = rear
        .place(&dyn_fs, Mm::from_const(140.0), Mm::from_const(-2.0))
        .unwrap();
    let p_ins = rear
        .place(&dyn_fs, Mm::from_const(190.0), Mm::from_const(-2.0))
        .unwrap();
    let p_rail = rear
        .place(&dyn_fs, Mm::from_const(140.0), Mm::from_const(6.0))
        .unwrap();

    let d_ins = p_ins.brp.origin() - p_base.brp.origin();
    let d_rail = p_rail.brp.origin() - p_base.brp.origin();
    assert!((d_ins - expected_ins_dir.scale(50.0)).norm().value() < 1e-11);
    assert!((d_rail - expected_rail_dir.scale(8.0)).norm().value() < 1e-11);

    // Saddle rigid bone length rail_center <-> brp stays invariant across slides.
    let bone_base = p_base
        .rail_center
        .origin()
        .distance_to(p_base.brp.origin())
        .value();
    let bone_shifted = p_rail
        .rail_center
        .origin()
        .distance_to(p_rail.brp.origin())
        .value();
    assert!((bone_base - bone_shifted).abs() < 1e-12);

    // Front stem-spacer slide translates grip strictly along spacer_heading.
    let stem = Stem::new(
        Mm::from_const(40.0),
        Mm::from_const(90.0),
        Deg::from_const(10.0),
    )
    .unwrap();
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
            .value()
            < 1e-11
    );
    assert!(
        (top_front
            .bar_clamp
            .origin()
            .distance_to(top_front.hand_grip.origin())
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
    let fs = Frameset::mate(
        frame,
        frame.default_lower_cup(),
        Mm::from_const(16.0),
        Mm::from_const(30.0),
        fork,
        Mm::from_const(372.0),
    )
    .unwrap();
    let dyn_fs = fs.place_dynamic();
    let post = sample_linkage_post();
    let saddle = sample_saddle();
    let rear = RearAssembly::new(fs, post, saddle, Deg::from_const(5.0)).unwrap();

    let (min_ins, max_ins) = rear.insertion_slide().range();
    let (min_rail, max_rail) = rear.rail_slide().range();
    let r_min = rear.place(&dyn_fs, min_ins, min_rail).unwrap();
    let r_max = rear.place(&dyn_fs, max_ins, max_rail).unwrap();
    assert!(
        (r_min.rail_center.heading().deg().value() - r_max.rail_center.heading().deg().value())
            .abs()
            < 1e-12
    );

    let stem = Stem::new(
        Mm::from_const(40.0),
        Mm::from_const(90.0),
        Deg::from_const(10.0),
    )
    .unwrap();
    let bar = sample_handlebar();
    let front = FrontAssembly::new(fs, stem, bar).unwrap();
    let (min_sp, max_sp) = front.spacers_slide().range();
    let f_min = front.place(&dyn_fs, min_sp).unwrap();
    let f_max = front.place(&dyn_fs, max_sp).unwrap();
    assert!(
        (f_min.bar_clamp.heading().deg().value() - f_max.bar_clamp.heading().deg().value()).abs()
            < 1e-12
    );
    assert!(
        (f_min.hand_grip.heading().deg().value() - f_max.hand_grip.heading().deg().value()).abs()
            < 1e-12
    );

    // Unified LoadDeflection captures fork and linkage seatpost sag deltas exactly.
    let fork_sag = fork.axle_deflection().delta();
    assert!((fork_sag.dx().value() - (-110.0 * 0.15)).abs() < 1e-12);
    assert!(fork_sag.dy().value().abs() < 1e-12);

    let post_sag = post.cradle_deflection().delta();
    assert!((post_sag.dx().value() - (-9.5)).abs() < 1e-12);
    assert!((post_sag.dy().value() - 9.5).abs() < 1e-12);
}
