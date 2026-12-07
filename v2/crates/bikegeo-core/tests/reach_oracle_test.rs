#![cfg(not(target_arch = "wasm32"))]

use proptest::prelude::*;

use bikegeo_core::bike::{Build, BuildSettings, Frameset};
use bikegeo_core::fit::{BrpPosture, FitOutcome, FitTarget, GripOval};
use bikegeo_core::geometry::{DynamicWorld, Heading, Point, Vector};
use bikegeo_core::parts::{
    Fork, Frame, FrameDimensions, Handlebar, LowerBore, LowerCup, LowerCupStandard, Saddle,
    SaddleDimensions, Seatpost, Steerer, Stem,
};
use bikegeo_core::reach::{BrpArcReach, BrpParallelogram, CockpitReach, FramesetReach};
use bikegeo_core::units::{Deg, Mm, SagPct};

fn test_frame(reach: f64, stack: f64, hta: f64, sta: f64) -> Frame {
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

fn test_saddle() -> Saddle {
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

fn test_bar() -> Handlebar {
    Handlebar::from_dynamic_vector(Vector::<DynamicWorld>::new(Mm(-58.2), Mm(36.7))).unwrap()
}

fn test_oval() -> GripOval {
    GripOval {
        semi_minor: Mm(10.0),
        semi_major: Mm(20.0),
        major_axis_heading: Heading::new(Deg(60.0)),
    }
}

fn test_stems() -> Vec<Stem> {
    let mut out = Vec::new();
    for len in [50.0, 70.0, 90.0, 110.0] {
        for ang in [-6.0, 0.0, 6.0, 17.0] {
            out.push(Stem::new(Mm(40.0), Mm(len), Deg(ang)).unwrap());
        }
    }
    out
}

#[test]
fn brute_force_forward_oracle_matches_exact_reachability() {
    let frame = test_frame(430.0, 635.0, 68.0, 74.0);
    let fork = Fork::suspension(
        Mm(514.5),
        Mm(44.0),
        Mm(110.0),
        SagPct::new(15.0).unwrap(),
        Steerer::Tapered,
    )
    .unwrap();
    let frameset = Frameset::mate(
        frame,
        frame.default_lower_cup(),
        Mm(6.0),
        Mm(30.0),
        fork,
        Mm(372.0),
    )
    .unwrap();
    let post = Seatpost::linkage(
        Mm(350.0),
        Mm(100.0),
        Mm(260.0),
        Mm(7.0),
        Mm(44.0),
        Mm(-4.3),
        Mm(5.5),
    )
    .unwrap();
    let saddle = test_saddle();
    let bar = test_bar();
    let stems = test_stems();
    let oval = test_oval();

    let brp_para = BrpParallelogram::new(&frameset, post, saddle, Deg(5.0)).unwrap();
    let cockpit = CockpitReach::new(&frameset, bar, &stems, Mm(1.0), oval).unwrap();

    // 1. Brute-force BRP grid check: every legal (insertion, rail_offset) is inside
    // BrpParallelogram, and points beyond bounds are outside.
    let (min_ins, max_ins) = brp_para.insertion_range();
    let (min_rail, max_rail) = brp_para.rail_range();
    for i in 0..=8 {
        let ins = Mm(min_ins.0 + (max_ins.0 - min_ins.0) * (i as f64) / 8.0);
        for j in 0..=6 {
            let rail = Mm(min_rail.0 + (max_rail.0 - min_rail.0) * (j as f64) / 6.0);
            let build = Build::assemble(
                frameset,
                post,
                saddle,
                stems[0],
                bar,
                BuildSettings {
                    insertion: ins,
                    rail_offset: rail,
                    dynamic_rail_pitch: Deg(5.0),
                    spacers: Mm(0.0),
                },
            )
            .unwrap();
            let brp_pt = build.place_dynamic().brp.origin();
            assert!(
                brp_para.contains(brp_pt),
                "legal ({ins}, {rail}) missed parallelogram"
            );
            let (solved_ins, solved_rail) = brp_para.solve_exact(brp_pt).unwrap();
            assert!((solved_ins.0 - ins.0).abs() < 1e-9);
            assert!((solved_rail.0 - rail.0).abs() < 1e-9);
        }
    }
    let corners = brp_para.corners();
    let centroid = Point::<DynamicWorld>::new(
        Mm(corners.iter().map(|c| c.x().0).sum::<f64>() / 4.0),
        Mm(corners.iter().map(|c| c.y().0).sum::<f64>() / 4.0),
    );
    for c in corners {
        let outside = c + (c - centroid).scale(0.05);
        assert!(
            !brp_para.contains(outside),
            "point outside corner passed contains"
        );
    }

    // 2. Arc-intersection endpoints match forward BRP height and bound contains().
    let target_height = Mm(centroid.distance_to(Point::origin()).0);
    let BrpArcReach::InRange {
        min_brp_angle,
        max_brp_angle,
    } = brp_para.intersect_height(target_height)
    else {
        panic!("expected centroid height to be in range");
    };
    for boundary_sa in [min_brp_angle, max_brp_angle] {
        let pt = BrpPosture::new(target_height, boundary_sa)
            .unwrap()
            .to_dynamic_point();
        assert!(
            brp_para.contains(pt),
            "arc boundary {boundary_sa} should be contained"
        );
        assert!((pt.distance_to(Point::origin()).0 - target_height.0).abs() < 1e-9);
    }
    let slacker_outside = BrpPosture::new(target_height, min_brp_angle.shift(Deg(-0.01)))
        .unwrap()
        .to_dynamic_point();
    let steeper_outside = BrpPosture::new(target_height, max_brp_angle.shift(Deg(0.01)))
        .unwrap()
        .to_dynamic_point();
    assert!(!brp_para.contains(slacker_outside));
    assert!(!brp_para.contains(steeper_outside));

    // 3. Brute-force cockpit check: exhaustive stems × 1mm spacers vs CockpitReach::best_setup.
    for target_grip in [
        Point::<DynamicWorld>::new(Mm(450.0), Mm(740.0)),
        Point::<DynamicWorld>::new(Mm(410.0), Mm(710.0)),
        Point::<DynamicWorld>::new(Mm(560.0), Mm(780.0)),
    ] {
        let fast = cockpit.best_setup(target_grip);
        let mut brute_best_r = f64::INFINITY;
        for &stem in &stems {
            for sp in 0..=30 {
                let b = Build::assemble(
                    frameset,
                    post,
                    saddle,
                    stem,
                    bar,
                    BuildSettings {
                        insertion: Mm(160.0),
                        rail_offset: Mm(0.0),
                        dynamic_rail_pitch: Deg(5.0),
                        spacers: Mm(sp as f64),
                    },
                )
                .unwrap();
                let grip = b.place_dynamic().hand_grip.origin();
                let r = oval.normalized_radius(target_grip, grip);
                if r < brute_best_r {
                    brute_best_r = r;
                }
            }
        }
        assert!(
            (fast.grip_oval_r - brute_best_r).abs() < 1e-9,
            "best_setup r={} vs brute {}",
            fast.grip_oval_r,
            brute_best_r
        );
    }
}

#[test]
fn coupled_vs_fixed_hands_produce_distinct_fit_outcomes() {
    let frame = test_frame(440.0, 625.0, 69.0, 73.0);
    let fork = Fork::rigid(Mm(490.0), Mm(47.0), Steerer::Tapered).unwrap();
    let frameset = Frameset::mate(
        frame,
        frame.default_lower_cup(),
        Mm(6.0),
        Mm(30.0),
        fork,
        Mm(372.0),
    )
    .unwrap();
    let post = Seatpost::rigid(Mm(380.0), Mm(100.0), Mm(280.0), Mm(0.0), Mm(42.0)).unwrap();
    let saddle = test_saddle();
    let bar = test_bar();
    let stems = vec![Stem::new(Mm(40.0), Mm(80.0), Deg(0.0)).unwrap()];
    let oval = test_oval();
    let reach =
        FramesetReach::new(frameset, post, saddle, Deg(5.0), bar, &stems, Mm(1.0), oval).unwrap();

    // Place a known reachable build at 160 mm insertion, 0 mm rail, 0 mm spacers.
    // Since spacers >= 0 only move the grip up-and-rearward, putting the target grip
    // +9.5 mm forward puts it near the oval's front edge: FixedHands stays Reachable
    // when BRP shifts forward (+0.4°), while CoupledToBrp pulls the target grip out
    // past the oval's front limit -> HandsOutOfRange.
    let build0 = Build::assemble(
        frameset,
        post,
        saddle,
        stems[0],
        bar,
        BuildSettings {
            insertion: Mm(160.0),
            rail_offset: Mm(0.0),
            dynamic_rail_pitch: Deg(5.0),
            spacers: Mm(0.0),
        },
    )
    .unwrap()
    .place_dynamic();
    let brp0 = build0.brp.origin();
    let grip_edge = build0.hand_grip.origin() + Vector::new(Mm(9.5), Mm(0.0));

    let coupled = FitTarget::coupled_from_points(brp0, grip_edge)
        .unwrap()
        .shift_brp_angle(Deg(0.4));
    let fixed = FitTarget::fixed_from_points(brp0, grip_edge)
        .unwrap()
        .shift_brp_angle(Deg(0.4));

    assert!(matches!(
        reach.evaluate(fixed),
        FitOutcome::Reachable { .. }
    ));
    assert!(matches!(
        reach.evaluate(coupled),
        FitOutcome::HandsOutOfRange { .. }
    ));
}

proptest! {
    #[test]
    fn inverse_forward_roundtrip_on_reachable_builds(
        reach in 400.0..470.0_f64,
        stack in 600.0..650.0_f64,
        hta in 67.0..71.0_f64,
        sta in 72.5..75.5_f64,
        insertion in 105.0..255.0_f64,
        rail_offset in -7.5..7.5_f64,
        spacers in 0_u32..=30_u32,
        stem_idx in 0_usize..16_usize,
    ) {
        let frame = test_frame(reach, stack, hta, sta);
        let fork = Fork::suspension(
            Mm(514.5),
            Mm(44.0),
            Mm(110.0),
            SagPct::new(15.0).unwrap(),
            Steerer::Tapered,
        ).unwrap();
        let frameset = Frameset::mate(
            frame,
            frame.default_lower_cup(),
            Mm(6.0),
            Mm(30.0),
            fork,
            Mm(372.0),
        ).unwrap();
        let post = Seatpost::linkage(
            Mm(350.0),
            Mm(100.0),
            Mm(260.0),
            Mm(7.0),
            Mm(44.0),
            Mm(-4.3),
            Mm(5.5),
        ).unwrap();
        let saddle = test_saddle();
        let bar = test_bar();
        let stems = test_stems();
        let oval = test_oval();

        let source_build = Build::assemble(
            frameset,
            post,
            saddle,
            stems[stem_idx],
            bar,
            BuildSettings {
                insertion: Mm(insertion),
                rail_offset: Mm(rail_offset),
                dynamic_rail_pitch: Deg(5.0),
                spacers: Mm(spacers as f64),
            },
        ).unwrap().place_dynamic();

        let target = FitTarget::coupled_from_points(
            source_build.brp.origin(),
            source_build.hand_grip.origin(),
        ).unwrap();

        let fs_reach = FramesetReach::new(
            frameset,
            post,
            saddle,
            Deg(5.0),
            bar,
            &stems,
            Mm(1.0),
            oval,
        ).unwrap();

        match fs_reach.evaluate(target) {
            FitOutcome::Reachable {
                insertion: solved_ins,
                rail_offset: solved_rail,
                spacers: solved_sp,
                stem_length,
                stem_angle,
                grip_oval_r,
            } => {
                let rebuilt = Build::assemble(
                    frameset,
                    post,
                    saddle,
                    Stem::new(Mm(40.0), stem_length, stem_angle).unwrap(),
                    bar,
                    BuildSettings {
                        insertion: solved_ins,
                        rail_offset: solved_rail,
                        dynamic_rail_pitch: Deg(5.0),
                        spacers: solved_sp,
                    },
                ).unwrap().place_dynamic();
                prop_assert!(rebuilt.brp.origin().distance_to(target.brp_point()).0 < 1e-9);
                let actual_r = oval.normalized_radius(target.grip_point(), rebuilt.hand_grip.origin());
                prop_assert!((actual_r - grip_oval_r).abs() < 1e-9);
                prop_assert!(actual_r <= 1e-9);
            }
            other => prop_assert!(false, "expected Reachable, got {other:?}"),
        }
    }
}
