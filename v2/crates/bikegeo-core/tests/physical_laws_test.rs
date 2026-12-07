#![cfg(not(target_arch = "wasm32"))]

use proptest::prelude::*;

use bikegeo_core::bike::{Build, BuildSettings, Frameset};
use bikegeo_core::fit::{BrpPosture, FitTarget, HandRelation};
use bikegeo_core::geometry::{DynamicWorld, Point, Vector};
use bikegeo_core::parts::{
    Fork, Frame, FrameDimensions, Handlebar, LowerBore, LowerCup, LowerCupStandard, Saddle,
    SaddleDimensions, Seatpost, Steerer, Stem,
};
use bikegeo_core::units::{BrpAngle, Deg, Mm, SagPct};

fn make_frame(reach: f64, stack: f64, hta: f64, sta: f64) -> Frame {
    Frame::new(FrameDimensions {
        reach: Mm(reach),
        stack: Mm(stack),
        head_tube_angle: Deg(hta),
        seat_tube_angle: Deg(sta),
        head_tube_length: Mm(120.0),
        seat_tube_length: Mm(490.0),
        bb_drop: Mm(70.0),
        chainstay: Mm(445.0),
        lower_bore: LowerBore::Pressed44,
        default_lower_cup: LowerCup::new(LowerCupStandard::Ec44, Mm(12.0)).unwrap(),
        max_post_insertion: Some(Mm(290.0)),
        min_frame_insertion: Mm(0.0),
    })
    .unwrap()
}

fn make_saddle() -> Saddle {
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

fn make_handlebar() -> Handlebar {
    Handlebar::from_dynamic_vector(Vector::<DynamicWorld>::new(Mm(-58.0), Mm(36.0))).unwrap()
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
            Mm(a2c),
            Mm(44.0),
            Mm(110.0),
            SagPct::new(sag_pct).unwrap(),
            Steerer::Tapered,
        ).unwrap();
        let post = Seatpost::linkage(
            Mm(350.0),
            Mm(100.0),
            Mm(260.0),
            Mm(7.0),
            Mm(44.0),
            Mm(sag_along),
            Mm(sag_rear),
        ).unwrap();
        let saddle = make_saddle();
        let stem = Stem::new(Mm(40.0), Mm(stem_len), Deg(stem_ang)).unwrap();
        let bar = make_handlebar();

        let frameset = Frameset::mate(
            frame,
            frame.default_lower_cup(),
            Mm(6.0),
            Mm(30.0),
            fork,
            Mm(372.0),
        ).unwrap();
        let build = Build::assemble(
            frameset,
            post,
            saddle,
            stem,
            bar,
            BuildSettings {
                insertion: Mm(insertion),
                rail_offset: Mm(rail_offset),
                dynamic_rail_pitch: Deg(5.0),
                spacers: Mm(spacers),
            },
        ).unwrap();

        let st = build.place_static();
        let dy = build.place_dynamic();

        // Both load states level rear and front axles cleanly.
        prop_assert!((st.frameset.rear_axle.origin().y().0 - st.frameset.front_axle.origin().y().0).abs() < 1e-9);
        prop_assert!((dy.frameset.rear_axle.origin().y().0 - dy.frameset.front_axle.origin().y().0).abs() < 1e-9);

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
                let d_st = st_frame_pts[i].distance_to(st_frame_pts[j]).0;
                let d_dy = dy_frame_pts[i].distance_to(dy_frame_pts[j]).0;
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
                let d_st = st_saddle_pts[i].distance_to(st_saddle_pts[j]).0;
                let d_dy = dy_saddle_pts[i].distance_to(dy_saddle_pts[j]).0;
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
        let post = Seatpost::rigid(Mm(400.0), Mm(100.0), Mm(365.0), Mm(0.0), Mm(40.0)).unwrap();
        let saddle = make_saddle();
        let stem = Stem::new(Mm(40.0), Mm(70.0), Deg(6.0)).unwrap();
        let bar = make_handlebar();

        let build_with_a2c = |a2c: f64| {
            let fork = Fork::rigid(Mm(a2c), Mm(44.0), Steerer::Tapered).unwrap();
            let fs = Frameset::mate(frame, frame.default_lower_cup(), Mm(6.0), Mm(30.0), fork, Mm(372.0)).unwrap();
            Build::assemble(
                fs,
                post,
                saddle,
                stem,
                bar,
                BuildSettings {
                    insertion: Mm(160.0),
                    rail_offset: Mm(0.0),
                    dynamic_rail_pitch: Deg(5.0),
                    spacers: Mm(15.0),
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
        let brp = BrpPosture::new(Mm(height), BrpAngle(brp_angle)).unwrap();
        let pt = brp.to_dynamic_point();
        let back = BrpPosture::from_dynamic_point(pt).unwrap();
        prop_assert!((back.height.0 - height).abs() < 1e-9);
        prop_assert!((back.brp_angle.0 - brp_angle).abs() < 1e-9);

        let coupled = FitTarget {
            brp,
            hands: HandRelation::CoupledToBrp {
                distance: Mm(grip_dist),
                elevation_angle: Deg(grip_elev),
            },
        };
        let coupled_shifted = coupled.shift_brp_angle(Deg(delta));
        let d_before = coupled.brp_point().distance_to(coupled.grip_point()).0;
        let d_after = coupled_shifted.brp_point().distance_to(coupled_shifted.grip_point()).0;
        prop_assert!((d_before - d_after).abs() < 1e-9);
        let elev_after = coupled_shifted.brp_point().angle_to(coupled_shifted.grip_point()).deg().0;
        prop_assert!((elev_after - grip_elev).abs() < 1e-9);

        let fixed_grip = Point::<DynamicWorld>::new(Mm(450.0), Mm(740.0));
        let fixed = FitTarget {
            brp,
            hands: HandRelation::FixedHands { grip: fixed_grip },
        };
        let fixed_shifted = fixed.shift_brp_angle(Deg(delta));
        prop_assert_eq!(fixed_shifted.grip_point(), fixed_grip);
        prop_assert!(
            (fixed_shifted.brp.brp_angle.0 - (brp_angle + delta)).abs() < 1e-12
        );
    }
}
