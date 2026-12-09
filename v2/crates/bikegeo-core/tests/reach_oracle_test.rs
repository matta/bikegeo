//! Checks reach and fitting against a brute-force forward oracle and
//! inverse-then-forward round trips.

#![cfg(not(target_arch = "wasm32"))]

use proptest::prelude::*;

mod common;

use bikegeo_core::{BrpArcReach, BrpParallelogram, CockpitReach, FramesetReach};
use bikegeo_core::{BrpPosture, FitOutcome, FitTarget, GripOval};
use bikegeo_core::{Build, BuildSettings, Frameset};
use bikegeo_core::{Deg, Mm, SagPct};
use bikegeo_core::{Fork, Frame, Handlebar, HandlebarSpec, Saddle, Seatpost, Steerer, Stem};
use bikegeo_core::{Heading, LoadState, PartLocal, PlacedPoint, Point, Vector, World};

fn test_frame(reach: f64, stack: f64, hta: f64, sta: f64) -> Frame {
    common::frame(common::test_chart(reach, stack, hta, sta))
}

fn test_saddle() -> Saddle {
    common::sqlab_saddle()
}

fn test_bar() -> Handlebar {
    Handlebar::from_spec(
        HandlebarSpec::new(Vector::<PartLocal>::new(
            Mm::from_const(-58.2),
            Mm::from_const(36.7),
        ))
        .unwrap(),
    )
}

fn test_oval() -> GripOval {
    GripOval {
        semi_minor: Mm::from_const(10.0),
        semi_major: Mm::from_const(20.0),
        major_axis_heading: Heading::new(Deg::from_const(60.0)),
    }
}

fn test_stems() -> Vec<Stem> {
    let mut out = Vec::new();
    for len in [50.0, 70.0, 90.0, 110.0] {
        for ang in [-6.0, 0.0, 6.0, 17.0] {
            out.push(
                Stem::new(
                    Mm::from_const(40.0),
                    Mm::try_new(len).unwrap(),
                    Deg::try_new(ang).unwrap(),
                )
                .unwrap(),
            );
        }
    }
    out
}

#[test]
fn brute_force_forward_oracle_matches_exact_reachability() {
    let frame = test_frame(430.0, 635.0, 68.0, 74.0);
    let fork = Fork::suspension(
        Mm::from_const(514.5),
        Mm::from_const(44.0),
        Mm::from_const(110.0),
        SagPct::new(15.0).unwrap(),
        Steerer::Tapered,
    )
    .unwrap();
    let frameset = Frameset::mate(
        frame,
        frame.default_lower_cup(),
        Mm::from_const(6.0),
        Mm::from_const(30.0),
        fork,
        Mm::from_const(372.0),
    )
    .unwrap();
    let post = Seatpost::linkage(
        Mm::from_const(350.0),
        Mm::from_const(100.0),
        Mm::from_const(260.0),
        Mm::from_const(7.0),
        Mm::from_const(44.0),
        Mm::from_const(-4.3),
        Mm::from_const(5.5),
    )
    .unwrap();
    let saddle = test_saddle();
    let bar = test_bar();
    let stems = test_stems();
    let oval = test_oval();

    let brp_para = BrpParallelogram::new(&frameset, post, saddle, Deg::from_const(5.0)).unwrap();
    let cockpit = CockpitReach::new(&frameset, bar, &stems, Mm::from_const(1.0), oval).unwrap();

    // 1. Brute-force BRP grid check: every legal (insertion, rail_offset) is inside
    // BrpParallelogram, and points beyond bounds are outside.
    let (min_ins, max_ins) = brp_para.insertion_range();
    let (min_rail, max_rail) = brp_para.rail_range();
    for i in 0..=8 {
        let ins =
            Mm::try_new(min_ins.value() + (max_ins.value() - min_ins.value()) * (i as f64) / 8.0)
                .unwrap();
        for j in 0..=6 {
            let rail = Mm::try_new(
                min_rail.value() + (max_rail.value() - min_rail.value()) * (j as f64) / 6.0,
            )
            .unwrap();
            let build = Build::assemble(
                frameset,
                post,
                saddle,
                stems[0],
                bar,
                BuildSettings {
                    insertion: ins,
                    rail_offset: rail,
                    dynamic_rail_pitch: Deg::from_const(5.0),
                    spacers: Mm::from_const(0.0),
                },
            )
            .unwrap();
            let brp_pt = build.place_dynamic().brp.origin();
            assert!(
                brp_para.contains(brp_pt),
                "legal ({ins}, {rail}) missed parallelogram"
            );
            let (solved_ins, solved_rail) = brp_para.solve_exact(brp_pt).unwrap();
            assert!((solved_ins.value() - ins.value()).abs() < 1e-9);
            assert!((solved_rail.value() - rail.value()).abs() < 1e-9);
        }
    }
    let corners = brp_para.corners();
    let centroid = Point::<World>::new(
        Mm::try_new(corners.iter().map(|c| c.x().value()).sum::<f64>() / 4.0).unwrap(),
        Mm::try_new(corners.iter().map(|c| c.y().value()).sum::<f64>() / 4.0).unwrap(),
    );
    for c in corners {
        let outside = c + (c - centroid).scale(0.05);
        assert!(
            !brp_para.contains(outside),
            "point outside corner passed contains"
        );
    }

    // 2. Arc-intersection endpoints match forward BRP height and bound contains().
    let target_height = centroid.distance_to(Point::origin());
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
            .to_dynamic_point()
            .point();
        assert!(
            brp_para.contains(pt),
            "arc boundary {boundary_sa} should be contained"
        );
        assert!((pt.distance_to(Point::origin()).value() - target_height.value()).abs() < 1e-9);
    }
    let slacker_outside =
        BrpPosture::new(target_height, min_brp_angle.shift(Deg::from_const(-0.01)))
            .unwrap()
            .to_dynamic_point()
            .point();
    let steeper_outside =
        BrpPosture::new(target_height, max_brp_angle.shift(Deg::from_const(0.01)))
            .unwrap()
            .to_dynamic_point()
            .point();
    assert!(!brp_para.contains(slacker_outside));
    assert!(!brp_para.contains(steeper_outside));

    // 3. Brute-force cockpit check: exhaustive stems × 1mm spacers vs CockpitReach::best_setup.
    for target_grip in [
        Point::<World>::new(Mm::from_const(450.0), Mm::from_const(740.0)),
        Point::<World>::new(Mm::from_const(410.0), Mm::from_const(710.0)),
        Point::<World>::new(Mm::from_const(560.0), Mm::from_const(780.0)),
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
                        insertion: Mm::from_const(160.0),
                        rail_offset: Mm::from_const(0.0),
                        dynamic_rail_pitch: Deg::from_const(5.0),
                        spacers: Mm::try_new(sp as f64).unwrap(),
                    },
                )
                .unwrap();
                let grip = b.place_dynamic().hand_grip_point();
                let r = oval
                    .normalized_radius(PlacedPoint::new(target_grip, LoadState::Dynamic), grip)
                    .unwrap();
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
    let fork = Fork::rigid(
        Mm::from_const(490.0),
        Mm::from_const(47.0),
        Steerer::Tapered,
    )
    .unwrap();
    let frameset = Frameset::mate(
        frame,
        frame.default_lower_cup(),
        Mm::from_const(6.0),
        Mm::from_const(30.0),
        fork,
        Mm::from_const(372.0),
    )
    .unwrap();
    let post = Seatpost::rigid(
        Mm::from_const(380.0),
        Mm::from_const(100.0),
        Mm::from_const(280.0),
        Mm::from_const(0.0),
        Mm::from_const(42.0),
    )
    .unwrap();
    let saddle = test_saddle();
    let bar = test_bar();
    let stems = vec![
        Stem::new(
            Mm::from_const(40.0),
            Mm::from_const(80.0),
            Deg::from_const(0.0),
        )
        .unwrap(),
    ];
    let oval = test_oval();
    let reach = FramesetReach::new(
        frameset,
        post,
        saddle,
        Deg::from_const(5.0),
        bar,
        &stems,
        Mm::from_const(1.0),
        oval,
    )
    .unwrap();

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
            insertion: Mm::from_const(160.0),
            rail_offset: Mm::from_const(0.0),
            dynamic_rail_pitch: Deg::from_const(5.0),
            spacers: Mm::from_const(0.0),
        },
    )
    .unwrap()
    .place_dynamic();
    let brp0 = build0.brp_point();
    let grip_edge = PlacedPoint::new(
        build0.hand_grip.origin() + Vector::new(Mm::from_const(9.5), Mm::from_const(0.0)),
        LoadState::Dynamic,
    );

    let coupled = FitTarget::coupled_from_points(brp0, grip_edge)
        .unwrap()
        .shift_brp_angle(Deg::from_const(0.4));
    let fixed = FitTarget::fixed_from_points(brp0, grip_edge)
        .unwrap()
        .shift_brp_angle(Deg::from_const(0.4));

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
            Mm::from_const(514.5),
            Mm::from_const(44.0),
            Mm::from_const(110.0),
            SagPct::new(15.0).unwrap(),
            Steerer::Tapered,
        ).unwrap();
        let frameset = Frameset::mate(
            frame,
            frame.default_lower_cup(),
            Mm::from_const(6.0),
            Mm::from_const(30.0),
            fork,
            Mm::from_const(372.0),
        ).unwrap();
        let post = Seatpost::linkage(
            Mm::from_const(350.0),
            Mm::from_const(100.0),
            Mm::from_const(260.0),
            Mm::from_const(7.0),
            Mm::from_const(44.0),
            Mm::from_const(-4.3),
            Mm::from_const(5.5),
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
                insertion: Mm::try_new(insertion).unwrap(),
                rail_offset: Mm::try_new(rail_offset).unwrap(),
                dynamic_rail_pitch: Deg::from_const(5.0),
                spacers: Mm::try_new(spacers as f64).unwrap(),
            },
        ).unwrap().place_dynamic();

        let target = FitTarget::coupled_from_points(
            source_build.brp_point(),
            source_build.hand_grip_point(),
        )
        .unwrap();

        let fs_reach = FramesetReach::new(
            frameset,
            post,
            saddle,
            Deg::from_const(5.0),
            bar,
            &stems,
            Mm::from_const(1.0),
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
                    Stem::new(Mm::from_const(40.0), stem_length, stem_angle).unwrap(),
                    bar,
                    BuildSettings {
                        insertion: solved_ins,
                        rail_offset: solved_rail,
                        dynamic_rail_pitch: Deg::from_const(5.0),
                        spacers: solved_sp,
                    },
                ).unwrap().place_dynamic();
                prop_assert!(
                    rebuilt
                        .brp
                        .origin()
                        .distance_to(target.brp_point().point())
                        .value()
                        < 1e-9
                );
                let actual_r = oval
                    .normalized_radius(target.grip_point(), rebuilt.hand_grip_point())
                    .unwrap();
                prop_assert!((actual_r - grip_oval_r).abs() < 1e-9);
                prop_assert!(actual_r <= 1e-9);
            }
            other => prop_assert!(false, "expected Reachable, got {other:?}"),
        }
    }
}
