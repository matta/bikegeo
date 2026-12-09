//! Property tests for physical laws a build must obey, such as rigid parts
//! keeping their shape across load states.

#![cfg(not(target_arch = "wasm32"))]

use proptest::prelude::*;

mod common;

use bikegeo_core::{BrpAngle, Deg, Mm, SagPct};
use bikegeo_core::{BrpPosture, FitTarget, HandRelation};
use bikegeo_core::{Build, BuildSettings, Frameset};
use bikegeo_core::{Fork, Frame, Handlebar, HandlebarSpec, Saddle, Seatpost, Steerer, Stem};
use bikegeo_core::{LoadState, PartLocal, PlacedPoint, Point, Vector, World};

fn make_frame(reach: f64, stack: f64, hta: f64, sta: f64) -> Frame {
    common::frame(common::test_chart(reach, stack, hta, sta))
}

fn make_saddle() -> Saddle {
    common::sqlab_saddle()
}

fn make_handlebar() -> Handlebar {
    Handlebar::from_spec(
        HandlebarSpec::new(Vector::<PartLocal>::new(
            Mm::from_const(-58.0),
            Mm::from_const(36.0),
        ))
        .unwrap(),
    )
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
        let frame = make_frame(reach, stack, hta, sta);
        let fork = Fork::suspension(
            Mm::try_new(a2c).unwrap(),
            Mm::from_const(44.0),
            Mm::from_const(110.0),
            SagPct::new(sag_pct).unwrap(),
            Steerer::Tapered,
        ).unwrap();
        let post = Seatpost::linkage(
            Mm::from_const(350.0),
            Mm::from_const(100.0),
            Mm::from_const(260.0),
            Mm::from_const(7.0),
            Mm::from_const(44.0),
            Mm::try_new(sag_along).unwrap(),
            Mm::try_new(sag_rear).unwrap(),
        ).unwrap();
        let saddle = make_saddle();
        let stem = Stem::new(Mm::from_const(40.0), Mm::try_new(stem_len).unwrap(), Deg::try_new(stem_ang).unwrap()).unwrap();
        let bar = make_handlebar();

        let frameset = Frameset::mate(
            frame,
            frame.default_lower_cup(),
            Mm::from_const(6.0),
            Mm::from_const(30.0),
            fork,
            Mm::from_const(372.0),
        ).unwrap();
        let build = Build::assemble(
            frameset,
            post,
            saddle,
            stem,
            bar,
            BuildSettings {
                insertion: Mm::try_new(insertion).unwrap(),
                rail_offset: Mm::try_new(rail_offset).unwrap(),
                dynamic_rail_pitch: Deg::from_const(5.0),
                spacers: Mm::try_new(spacers).unwrap(),
            },
        ).unwrap();

        let st = build.place_static();
        let dy = build.place_dynamic();

        // Both load states level rear and front axles cleanly.
        prop_assert!((st.frameset.rear_axle.origin().y().value() - st.frameset.front_axle.origin().y().value()).abs() < 1e-9);
        prop_assert!((dy.frameset.rear_axle.origin().y().value() - dy.frameset.front_axle.origin().y().value()).abs() < 1e-9);

        // Frame-bolted landmarks preserve rigid pairwise distances across load states.
        let st_frame_pts = [
            st.frameset.bb.origin(),
            st.frameset.rear_axle.origin(),
            st.frameset.seat_tube_top.origin(),
            st.frameset.head_tube_top.origin(),
            st.bar_clamp.origin(),
            st.hand_grip.origin(),
        ];
        let dy_frame_pts = [
            dy.frameset.bb.origin(),
            dy.frameset.rear_axle.origin(),
            dy.frameset.seat_tube_top.origin(),
            dy.frameset.head_tube_top.origin(),
            dy.bar_clamp.origin(),
            dy.hand_grip.origin(),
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
            st.rail_pivot.origin(),
            st.rail_center.origin(),
            st.brp.origin(),
            st.sit_bones.origin(),
        ];
        let dy_saddle_pts = [
            dy.rail_pivot.origin(),
            dy.rail_center.origin(),
            dy.brp.origin(),
            dy.sit_bones.origin(),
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
        let frame = make_frame(430.0, 630.0, 68.0, 74.0);
        let post = Seatpost::rigid(Mm::from_const(400.0), Mm::from_const(100.0), Mm::from_const(365.0), Mm::from_const(0.0), Mm::from_const(40.0)).unwrap();
        let saddle = make_saddle();
        let stem = Stem::new(Mm::from_const(40.0), Mm::from_const(70.0), Deg::from_const(6.0)).unwrap();
        let bar = make_handlebar();

        let build_with_a2c = |a2c: f64| {
            let fork = Fork::rigid(Mm::try_new(a2c).unwrap(), Mm::from_const(44.0), Steerer::Tapered).unwrap();
            let fs = Frameset::mate(frame, frame.default_lower_cup(), Mm::from_const(6.0), Mm::from_const(30.0), fork, Mm::from_const(372.0)).unwrap();
            Build::assemble(
                fs,
                post,
                saddle,
                stem,
                bar,
                BuildSettings {
                    insertion: Mm::from_const(160.0),
                    rail_offset: Mm::from_const(0.0),
                    dynamic_rail_pitch: Deg::from_const(5.0),
                    spacers: Mm::from_const(15.0),
                },
            ).unwrap().place_dynamic()
        };

        let short = build_with_a2c(a2c_short);
        let long = build_with_a2c(a2c_short + delta_a2c);

        prop_assert!(long.frameset.pitch() > short.frameset.pitch());
        prop_assert!(long.frameset.leveled_hta() < short.frameset.leveled_hta());
        prop_assert!(long.frameset.leveled_sta() < short.frameset.leveled_sta());
        prop_assert!(long.brp.origin().x() < short.brp.origin().x());
    }

    #[test]
    fn fit_target_polar_roundtrip_and_hand_relation_laws(
        height in 650.0..850.0_f64,
        brp_angle in 70.0..78.0_f64,
        delta in -2.5..2.5_f64,
        grip_dist in 550.0..750.0_f64,
        grip_elev in -5.0..15.0_f64,
    ) {
        let brp = BrpPosture::new(Mm::try_new(height).unwrap(), BrpAngle::try_new(brp_angle).unwrap()).unwrap();
        let pt = brp.to_dynamic_point();
        let back = BrpPosture::from_point(pt).unwrap();
        prop_assert!((back.height.value() - height).abs() < 1e-9);
        prop_assert!((back.brp_angle.value() - brp_angle).abs() < 1e-9);

        let coupled = FitTarget::new(
            brp,
            HandRelation::CoupledToBrp {
                distance: Mm::try_new(grip_dist).unwrap(),
                elevation_angle: Deg::try_new(grip_elev).unwrap(),
            },
        )
        .unwrap();
        let coupled_shifted = coupled.shift_brp_angle(Deg::try_new(delta).unwrap());
        let d_before = coupled
            .brp_point()
            .point()
            .distance_to(coupled.grip_point().point())
            .value();
        let d_after = coupled_shifted
            .brp_point()
            .point()
            .distance_to(coupled_shifted.grip_point().point())
            .value();
        prop_assert!((d_before - d_after).abs() < 1e-9);
        let elev_after = coupled_shifted
            .brp_point()
            .point()
            .angle_to(coupled_shifted.grip_point().point())
            .deg()
            .value();
        prop_assert!((elev_after - grip_elev).abs() < 1e-9);

        let fixed_grip = PlacedPoint::new(
            Point::<World>::new(Mm::from_const(450.0), Mm::from_const(740.0)),
            LoadState::Dynamic,
        );
        let fixed = FitTarget::new(brp, HandRelation::FixedHands { grip: fixed_grip }).unwrap();
        let fixed_shifted = fixed.shift_brp_angle(Deg::try_new(delta).unwrap());
        prop_assert_eq!(fixed_shifted.grip_point(), fixed_grip);
        prop_assert!(
            (fixed_shifted.brp().brp_angle.value() - (brp_angle + delta)).abs() < 1e-12
        );
    }
}
