//! Checks reach and fitting against a brute-force forward oracle,
//! inverse-then-forward round trips, and runtime boundary rejections.

#![cfg(not(target_arch = "wasm32"))]

use proptest::prelude::*;

mod common;

use bike::{
    BikeError, BikeLoad, BikeParts, BottomBracketSpec, BrpAngle, BrpArcReach, BrpParallelogram,
    BrpPosture, CockpitReach, Configuration, Deg, FeatureKind, FeatureName, FitGoals, FitOutcome,
    FitTarget, ForkSpec, Frame, FrameSpec, GripOval, HandRelation, HandlebarSpec, Heading,
    JointValue, Load, LoadState, Mm, PartLocal, PlacedPoint, SagPct, SeatpostSpec, Steerer,
    StemSpec, Tree, UpperHeadsetSpec, Vector, WheelSpec, World, assemble_bike, build_bike_tree,
    fit, fit_frame, place_on_ground,
};

fn test_frame_spec(reach: f64, stack: f64, hta: f64, sta: f64) -> FrameSpec {
    FrameSpec::new(common::test_chart(reach, stack, hta, sta)).unwrap()
}

fn test_frame(reach: f64, stack: f64, hta: f64, sta: f64) -> Frame {
    Frame::from_spec(test_frame_spec(reach, stack, hta, sta))
}

fn test_bar_spec() -> HandlebarSpec {
    HandlebarSpec::new(Vector::<PartLocal>::new(
        Mm::from_const(-58.2),
        Mm::from_const(36.7),
    ))
    .unwrap()
}

fn test_oval() -> GripOval {
    GripOval {
        semi_minor: Mm::from_const(10.0),
        semi_major: Mm::from_const(20.0),
        major_axis_heading: Heading::new(Deg::from_const(60.0)),
    }
}

fn test_stems() -> Vec<StemSpec> {
    let mut out = Vec::new();
    for len in [50.0, 70.0, 90.0, 110.0] {
        for ang in [-6.0, 0.0, 6.0, 17.0] {
            out.push(
                StemSpec::new(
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

fn build_trees_for_stems(
    frame: FrameSpec,
    fork: ForkSpec,
    fork_sag: Option<SagPct>,
    post: SeatpostSpec,
    stems: &[StemSpec],
) -> (Vec<Tree<FeatureKind>>, BikeLoad) {
    let saddle = common::sqlab_saddle().spec();
    let bar = test_bar_spec();
    let upper_headset = UpperHeadsetSpec::new(Mm::from_const(6.0), Mm::from_const(30.0)).unwrap();
    let wheel = WheelSpec::new(Mm::from_const(372.0)).unwrap();
    let mut trees = Vec::with_capacity(stems.len());
    let mut load = None;
    for &stem in stems {
        let assembled = assemble_bike(
            &BikeParts {
                frame,
                bottom_bracket: BottomBracketSpec::concentric(),
                lower_cup: frame.chart().default_lower_cup,
                upper_headset,
                fork,
                rear_wheel: wheel,
                front_wheel: wheel,
                seatpost: post,
                saddle,
                stem,
                handlebar: bar,
            },
            fork_sag,
        )
        .unwrap();
        if load.is_none() {
            load = Some(assembled.dynamic_load);
        }
        trees.push(assembled.tree);
    }
    (trees, load.unwrap())
}

fn solve_clamps_cfg(
    tree: &Tree<FeatureKind>,
    load: &BikeLoad,
    ins: Mm,
    rail: Mm,
    spacers: Mm,
    rail_pitch: Deg,
) -> Configuration {
    let probe = Configuration::new(vec![
        ("seat_insertion".into(), JointValue::Distance(ins)),
        ("saddle_tilt".into(), JointValue::Angle(Deg::ZERO)),
        ("rail_offset".into(), JointValue::Distance(rail)),
        ("stem_spacers".into(), JointValue::Distance(spacers)),
        ("bar_clamp".into(), JointValue::Angle(Deg::ZERO)),
    ])
    .unwrap();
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
fn brute_force_forward_oracle_matches_exact_reachability() {
    let frame = test_frame_spec(430.0, 635.0, 68.0, 74.0);
    let fork = ForkSpec::suspension(
        Mm::from_const(514.5),
        Mm::from_const(44.0),
        Mm::from_const(110.0),
        Steerer::Tapered,
    )
    .unwrap();
    let post = SeatpostSpec::linkage(
        Mm::from_const(350.0),
        Mm::from_const(100.0),
        Mm::from_const(260.0),
        Mm::from_const(7.0),
        Mm::from_const(44.0),
        Mm::from_const(-4.3),
        Mm::from_const(5.5),
    )
    .unwrap();
    let stems = test_stems();
    let oval = test_oval();
    let (trees, load) =
        build_trees_for_stems(frame, fork, Some(SagPct::new(15.0).unwrap()), post, &stems);

    let brp_para =
        BrpParallelogram::from_tree(&trees[0], &load, Deg::from_const(5.0), None).unwrap();
    let cockpit = CockpitReach::from_trees(
        &trees,
        &load,
        Heading::new(Deg::ZERO),
        None,
        Mm::from_const(1.0),
        oval,
    )
    .unwrap();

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
            let cfg = solve_clamps_cfg(&trees[0], &load, ins, rail, Mm::ZERO, Deg::from_const(5.0));
            let placed = place_on_ground(&trees[0], &cfg, &load).unwrap();
            let datum = fit_frame(&placed).unwrap();
            let brp_pt = placed.feature_point("saddle", FeatureName::Brp).unwrap();
            let brp_offset = datum.offset_to(brp_pt).unwrap().vector();
            assert!(
                brp_para.contains(brp_offset),
                "legal ({ins}, {rail}) missed parallelogram"
            );
            let (solved_ins, solved_rail) = brp_para.solve_exact(brp_offset).unwrap();
            assert!((solved_ins.value() - ins.value()).abs() < 1e-9);
            assert!((solved_rail.value() - rail.value()).abs() < 1e-9);
        }
    }
    let corners = brp_para.corners();
    let centroid = (corners[0] + corners[1] + corners[2] + corners[3]).scale(0.25);
    for c in corners {
        let outside = c + (c - centroid).scale(0.05);
        assert!(
            !brp_para.contains(outside),
            "point outside corner passed contains"
        );
    }

    // 2. Arc-intersection endpoints match forward BRP height and bound contains().
    let target_height = centroid.norm();
    let BrpArcReach::InRange {
        min_brp_angle,
        max_brp_angle,
    } = brp_para.intersect_height(target_height)
    else {
        panic!("expected centroid height to be in range");
    };
    for boundary_sa in [min_brp_angle, max_brp_angle] {
        let offset = BrpPosture::new(target_height, boundary_sa)
            .unwrap()
            .offset();
        assert!(
            brp_para.contains(offset),
            "arc boundary {boundary_sa} should be contained"
        );
        assert!((offset.norm().value() - target_height.value()).abs() < 1e-9);
    }
    let slacker_outside =
        BrpPosture::new(target_height, min_brp_angle.shift(Deg::from_const(-0.01)))
            .unwrap()
            .offset();
    let steeper_outside =
        BrpPosture::new(target_height, max_brp_angle.shift(Deg::from_const(0.01)))
            .unwrap()
            .offset();
    assert!(!brp_para.contains(slacker_outside));
    assert!(!brp_para.contains(steeper_outside));

    // 3. Brute-force cockpit check: exhaustive stems × 1mm spacers vs CockpitReach::passing_steps / all_steps.
    for target_grip_offset in [
        Vector::<World>::new(Mm::from_const(450.0), Mm::from_const(740.0)),
        Vector::<World>::new(Mm::from_const(410.0), Mm::from_const(710.0)),
        Vector::<World>::new(Mm::from_const(560.0), Mm::from_const(780.0)),
    ] {
        let all_steps = cockpit.all_steps(target_grip_offset);
        let passing_steps = cockpit.passing_steps(target_grip_offset);
        let mut brute_passing: Vec<(usize, i32, f64)> = Vec::new();
        for (tree_idx, tree) in trees.iter().enumerate() {
            for sp in 0..=30 {
                let cfg = solve_clamps_cfg(
                    tree,
                    &load,
                    Mm::from_const(160.0),
                    Mm::ZERO,
                    Mm::try_new(sp as f64).unwrap(),
                    Deg::from_const(5.0),
                );
                let placed = place_on_ground(tree, &cfg, &load).unwrap();
                let datum = fit_frame(&placed).unwrap();
                let grip_pt = placed
                    .feature_point("handlebar", FeatureName::HandGrip)
                    .unwrap();
                let grip_offset = datum.offset_to(grip_pt).unwrap().vector();
                let r = oval
                    .normalized_radius_offset(target_grip_offset, grip_offset)
                    .unwrap();
                let step = all_steps
                    .iter()
                    .find(|s| {
                        s.tree_index == tree_idx && (s.spacers.value() - sp as f64).abs() < 1e-9
                    })
                    .unwrap();
                assert!(
                    (step.grip_oval_r - r).abs() < 1e-9,
                    "step ({tree_idx}, {sp}) r={} vs brute {r}",
                    step.grip_oval_r
                );
                if r <= 1.0 + bike::FIT_OVAL_TOLERANCE {
                    brute_passing.push((tree_idx, sp, r));
                }
            }
        }
        assert_eq!(passing_steps.len(), brute_passing.len());
        assert_eq!(
            cockpit.hand_reachable(target_grip_offset),
            !brute_passing.is_empty()
        );
    }
}

#[test]
fn coupled_vs_fixed_hands_produce_distinct_fit_outcomes() {
    let frame = test_frame_spec(440.0, 625.0, 69.0, 73.0);
    let fork = ForkSpec::rigid(
        Mm::from_const(490.0),
        Mm::from_const(47.0),
        Steerer::Tapered,
    )
    .unwrap();
    let post = SeatpostSpec::rigid(
        Mm::from_const(380.0),
        Mm::from_const(100.0),
        Mm::from_const(280.0),
        Mm::ZERO,
        Mm::from_const(42.0),
    )
    .unwrap();
    let stem = StemSpec::new(Mm::from_const(40.0), Mm::from_const(80.0), Deg::ZERO).unwrap();
    let oval = test_oval();
    let (trees, load) = build_trees_for_stems(frame, fork, None, post, &[stem]);
    let tree = &trees[0];

    // Place a known reachable build at 160 mm insertion, 0 mm rail, 0 mm spacers.
    let cfg0 = solve_clamps_cfg(
        tree,
        &load,
        Mm::from_const(160.0),
        Mm::ZERO,
        Mm::ZERO,
        Deg::from_const(5.0),
    );
    let placed0 = place_on_ground(tree, &cfg0, &load).unwrap();
    let datum0 = fit_frame(&placed0).unwrap();
    let brp0 = placed0.feature_point("saddle", FeatureName::Brp).unwrap();
    let grip0 = placed0
        .feature_point("handlebar", FeatureName::HandGrip)
        .unwrap();
    let grip_edge = PlacedPoint::new(
        grip0.point() + Vector::new(Mm::from_const(9.5), Mm::ZERO),
        LoadState::Dynamic,
    );

    let coupled = FitTarget::coupled_from_points(datum0, brp0, grip_edge)
        .unwrap()
        .shift_brp_angle(Deg::from_const(0.4));
    let fixed = FitTarget::fixed_from_points(datum0, brp0, grip_edge)
        .unwrap()
        .shift_brp_angle(Deg::from_const(0.4));

    let make_goals = |target| FitGoals {
        load_state: LoadState::Dynamic,
        target,
        rail_pitch: Deg::from_const(5.0),
        bar_heading: Heading::new(Deg::ZERO),
        grip_oval: oval,
        spacer_step: Mm::from_const(1.0),
        eccentric_bb_step: None,
    };

    assert!(matches!(
        fit(tree, &load, &make_goals(fixed)).unwrap(),
        FitOutcome::Reachable { .. }
    ));
    assert!(matches!(
        fit(tree, &load, &make_goals(coupled)).unwrap(),
        FitOutcome::HandsOutOfRange { .. }
    ));
}

#[test]
fn runtime_boundaries_reject_invalid_trees_loads_and_goals() {
    let frame = test_frame(430.0, 635.0, 68.0, 74.0);
    let fork = ForkSpec::rigid(
        Mm::from_const(490.0),
        Mm::from_const(44.0),
        Steerer::Tapered,
    )
    .unwrap();
    let post = SeatpostSpec::rigid(
        Mm::from_const(380.0),
        Mm::from_const(100.0),
        Mm::from_const(280.0),
        Mm::ZERO,
        Mm::from_const(42.0),
    )
    .unwrap();
    let stem = StemSpec::new(
        Mm::from_const(40.0),
        Mm::from_const(80.0),
        Deg::from_const(6.0),
    )
    .unwrap();
    let (trees, dyn_load) = build_trees_for_stems(frame.spec(), fork, None, post, &[stem]);
    let tree = &trees[0];

    let target = FitTarget {
        brp: BrpPosture::new(Mm::from_const(750.0), BrpAngle::try_new(74.0).unwrap()).unwrap(),
        hands: HandRelation::CoupledToBrp {
            distance: Mm::from_const(650.0),
            elevation_angle: Deg::from_const(2.0),
        },
    };
    let valid_goals = FitGoals {
        load_state: LoadState::Dynamic,
        target,
        rail_pitch: Deg::from_const(5.0),
        bar_heading: Heading::new(Deg::ZERO),
        grip_oval: test_oval(),
        spacer_step: Mm::from_const(1.0),
        eccentric_bb_step: None,
    };

    // LoadStateMismatch on fit, BrpParallelogram::from_tree, CockpitReach::from_trees
    assert!(matches!(
        fit(tree, &BikeLoad::Static, &valid_goals).unwrap_err(),
        BikeError::LoadStateMismatch { .. }
    ));
    let static_goals = FitGoals {
        load_state: LoadState::Static,
        ..valid_goals
    };
    assert!(matches!(
        fit(tree, &dyn_load, &static_goals).unwrap_err(),
        BikeError::LoadStateMismatch { .. }
    ));
    assert!(matches!(
        BrpParallelogram::from_tree(tree, &BikeLoad::Static, Deg::from_const(5.0), None)
            .unwrap_err(),
        BikeError::LoadStateMismatch { .. }
    ));
    assert!(matches!(
        CockpitReach::from_trees(
            &trees,
            &BikeLoad::Static,
            Heading::new(Deg::ZERO),
            None,
            Mm::from_const(1.0),
            test_oval(),
        )
        .unwrap_err(),
        BikeError::LoadStateMismatch { .. }
    ));

    // Sub-1 mm spacer_step (0, sub-mm, subnormal) & non-positive GripOval semi-axes
    for bad_mm in [0.0, 0.5, 0.999, 1e-308] {
        let step = Mm::try_new(bad_mm).unwrap();
        let bad_step = FitGoals {
            spacer_step: step,
            ..valid_goals
        };
        assert!(
            matches!(
                fit(tree, &dyn_load, &bad_step).unwrap_err(),
                BikeError::InvalidInput(_)
            ),
            "expected fit() to reject spacer_step {bad_mm}"
        );
        assert!(
            matches!(
                CockpitReach::from_trees(
                    &trees,
                    &dyn_load,
                    Heading::new(Deg::ZERO),
                    None,
                    step,
                    test_oval(),
                )
                .unwrap_err(),
                BikeError::InvalidInput(_)
            ),
            "expected CockpitReach::from_trees() to reject spacer_step {bad_mm}"
        );
    }
    let bad_oval = GripOval {
        semi_minor: Mm::ZERO,
        ..test_oval()
    };
    assert!(matches!(
        fit(
            tree,
            &dyn_load,
            &FitGoals {
                grip_oval: bad_oval,
                ..valid_goals
            }
        )
        .unwrap_err(),
        BikeError::InvalidInput(_)
    ));

    // Invalid FitTarget dimensions & non-positive eccentric_bb_step on concentric trees rejected
    assert!(matches!(
        fit(
            tree,
            &dyn_load,
            &FitGoals {
                target: FitTarget {
                    brp: BrpPosture {
                        height: Mm::ZERO,
                        brp_angle: valid_goals.target.brp.brp_angle,
                    },
                    ..valid_goals.target
                },
                ..valid_goals
            }
        )
        .unwrap_err(),
        BikeError::InvalidInput(_)
    ));
    assert!(matches!(
        fit(
            tree,
            &dyn_load,
            &FitGoals {
                target: valid_goals.target.with_hands(HandRelation::CoupledToBrp {
                    distance: Mm::from_const(-1.0),
                    elevation_angle: Deg::ZERO,
                }),
                ..valid_goals
            }
        )
        .unwrap_err(),
        BikeError::InvalidInput(_)
    ));
    assert!(matches!(
        fit(
            tree,
            &dyn_load,
            &FitGoals {
                eccentric_bb_step: Some(Deg::ZERO),
                ..valid_goals
            }
        )
        .unwrap_err(),
        BikeError::InvalidInput(_)
    ));
    assert!(matches!(
        CockpitReach::from_trees(
            &[],
            &dyn_load,
            Heading::new(Deg::ZERO),
            None,
            Mm::from_const(1.0),
            test_oval(),
        )
        .unwrap_err(),
        BikeError::InvalidInput(_)
    ));

    // Parallel seat axis and rail pitch rejected cleanly
    let probe_cfg = solve_clamps_cfg(
        tree,
        &dyn_load,
        Mm::from_const(150.0),
        Mm::ZERO,
        Mm::ZERO,
        Deg::from_const(5.0),
    );
    let probe_placed = place_on_ground(tree, &probe_cfg, &dyn_load).unwrap();
    let parallel_rail_pitch = Deg::from_const(180.0)
        .checked_sub(bike::handling_metrics(&probe_placed).unwrap().leveled_sta)
        .unwrap();
    assert!(matches!(
        BrpParallelogram::from_tree(tree, &dyn_load, parallel_rail_pitch, None).unwrap_err(),
        BikeError::InvalidInput(_)
    ));

    // Missing or extra active joints on eccentric/partial trees
    let ebb_assembled = assemble_bike(
        &BikeParts {
            frame: frame.spec(),
            bottom_bracket: BottomBracketSpec::eccentric(
                Mm::from_const(8.5),
                Deg::from_const(-30.0),
                Deg::from_const(30.0),
            )
            .unwrap(),
            lower_cup: frame.default_lower_cup().spec(),
            upper_headset: UpperHeadsetSpec::new(Mm::from_const(6.0), Mm::from_const(30.0))
                .unwrap(),
            fork,
            rear_wheel: WheelSpec::new(Mm::from_const(372.0)).unwrap(),
            front_wheel: WheelSpec::new(Mm::from_const(372.0)).unwrap(),
            seatpost: post,
            saddle: common::sqlab_saddle().spec(),
            stem,
            handlebar: test_bar_spec(),
        },
        None,
    )
    .unwrap();
    // EBB tree missing eccentric_bb_step
    assert!(matches!(
        fit(
            &ebb_assembled.tree,
            &ebb_assembled.dynamic_load,
            &valid_goals
        )
        .unwrap_err(),
        BikeError::InvalidInput(_)
    ));
    // EBB tree with non-positive eccentric_bb_step
    assert!(matches!(
        fit(
            &ebb_assembled.tree,
            &ebb_assembled.dynamic_load,
            &FitGoals {
                eccentric_bb_step: Some(Deg::ZERO),
                ..valid_goals
            }
        )
        .unwrap_err(),
        BikeError::InvalidInput(_)
    ));
    // EBB BrpParallelogram without bb_angle / concentric with bb_angle
    assert!(matches!(
        BrpParallelogram::from_tree(
            &ebb_assembled.tree,
            &ebb_assembled.dynamic_load,
            Deg::from_const(5.0),
            None,
        )
        .unwrap_err(),
        BikeError::InvalidInput(_)
    ));
    assert!(matches!(
        BrpParallelogram::from_tree(tree, &dyn_load, Deg::from_const(5.0), Some(Deg::ZERO))
            .unwrap_err(),
        BikeError::InvalidInput(_)
    ));

    // Tree missing cockpit joints rejected by fit() and CockpitReach::from_trees()
    let rear_only = bike::assemble_rear_frameset(
        &bike::RearFramesetParts {
            frame: frame.spec(),
            bottom_bracket: BottomBracketSpec::concentric(),
            lower_cup: frame.default_lower_cup().spec(),
            fork,
            rear_wheel: WheelSpec::new(Mm::from_const(372.0)).unwrap(),
            front_wheel: WheelSpec::new(Mm::from_const(372.0)).unwrap(),
            seatpost: post,
            saddle: common::sqlab_saddle().spec(),
        },
        None,
    )
    .unwrap();
    assert!(matches!(
        fit(&rear_only.tree, &rear_only.dynamic_load, &valid_goals).unwrap_err(),
        BikeError::InvalidInput(_)
    ));
    assert!(matches!(
        CockpitReach::from_trees(
            &[rear_only.tree],
            &rear_only.dynamic_load,
            Heading::new(Deg::ZERO),
            None,
            Mm::from_const(1.0),
            test_oval(),
        )
        .unwrap_err(),
        BikeError::InvalidInput(_)
    ));

    // Minimal incomplete tree rejected
    let tiny = build_bike_tree(
        vec![bike::PartLink::new("frame", bike::frame_features(&frame.spec())).unwrap()],
        vec![],
    )
    .unwrap();
    assert!(matches!(
        fit(&tiny, &BikeLoad::Dynamic(Load::default()), &valid_goals).unwrap_err(),
        BikeError::InvalidInput(_)
    ));
}

#[test]
fn bounded_revolute_clamp_joints_excluding_zero_solve_and_roundtrip() {
    let frame = test_frame_spec(430.0, 635.0, 68.0, 74.0);
    let fork = ForkSpec::rigid(
        Mm::from_const(490.0),
        Mm::from_const(44.0),
        Steerer::Tapered,
    )
    .unwrap();
    let post = SeatpostSpec::rigid(
        Mm::from_const(380.0),
        Mm::from_const(100.0),
        Mm::from_const(280.0),
        Mm::ZERO,
        Mm::from_const(42.0),
    )
    .unwrap();
    let stem = StemSpec::new(
        Mm::from_const(40.0),
        Mm::from_const(80.0),
        Deg::from_const(6.0),
    )
    .unwrap();
    let saddle = common::sqlab_saddle().spec();
    let wheel = WheelSpec::new(Mm::from_const(372.0)).unwrap();
    let base = assemble_bike(
        &BikeParts {
            frame,
            bottom_bracket: BottomBracketSpec::concentric(),
            lower_cup: frame.chart().default_lower_cup,
            upper_headset: UpperHeadsetSpec::new(Mm::from_const(6.0), Mm::from_const(30.0))
                .unwrap(),
            fork,
            rear_wheel: wheel,
            front_wheel: wheel,
            seatpost: post,
            saddle,
            stem,
            handlebar: test_bar_spec(),
        },
        None,
    )
    .unwrap();

    // Find the exact unbounded dynamic clamp angles on a reference placement so we can wrap
    // narrow revolute bounds around them that strictly exclude 0 deg.
    let ref_cfg = solve_clamps_cfg(
        &base.tree,
        &base.dynamic_load,
        Mm::from_const(150.0),
        Mm::ZERO,
        Mm::from_const(10.0),
        Deg::from_const(5.0),
    );
    let JointValue::Angle(expected_tilt) = ref_cfg.get("saddle_tilt").unwrap() else {
        panic!("missing saddle_tilt");
    };
    let JointValue::Angle(expected_bar) = ref_cfg.get("bar_clamp").unwrap() else {
        panic!("missing bar_clamp");
    };
    assert!(expected_tilt.value() < -5.0 && expected_bar.value() < -5.0);

    let bounded_joints: Vec<bike::Joint> = base
        .tree
        .joints()
        .iter()
        .map(|joint| {
            let motion = match joint.name() {
                "saddle_tilt" => bike::JointMotion::Revolute {
                    limits: Some((
                        Deg::try_new(expected_tilt.value() - 2.0).unwrap(),
                        Deg::try_new(expected_tilt.value() + 2.0).unwrap(),
                    )),
                },
                "bar_clamp" => bike::JointMotion::Revolute {
                    limits: Some((
                        Deg::try_new(expected_bar.value() - 2.0).unwrap(),
                        Deg::try_new(expected_bar.value() + 2.0).unwrap(),
                    )),
                },
                _ => joint.motion(),
            };
            match joint.role() {
                Some(bike::JointRole::Passive) => bike::Joint::passive(
                    joint.name(),
                    joint.parent().clone(),
                    joint.child().clone(),
                    motion,
                )
                .unwrap(),
                _ => bike::Joint::new(
                    joint.name(),
                    joint.parent().clone(),
                    joint.child().clone(),
                    motion,
                )
                .unwrap(),
            }
        })
        .collect();
    let bounded_tree = bike::build_tree(base.tree.links().to_vec(), bounded_joints).unwrap();

    // Verify all reach/fit entry points succeed even though 0 deg is outside both clamp limits.
    let para = BrpParallelogram::from_tree(
        &bounded_tree,
        &base.dynamic_load,
        Deg::from_const(5.0),
        None,
    )
    .unwrap();
    assert_eq!(para.insertion_range().0, Mm::from_const(100.0));

    let ref_placed = place_on_ground(&base.tree, &ref_cfg, &base.dynamic_load).unwrap();
    let ref_datum = fit_frame(&ref_placed).unwrap();
    let ref_brp = ref_placed
        .feature_point("saddle", FeatureName::Brp)
        .unwrap();
    let ref_grip = ref_placed
        .feature_point("handlebar", FeatureName::HandGrip)
        .unwrap();
    let target = FitTarget::coupled_from_points(ref_datum, ref_brp, ref_grip).unwrap();

    let cockpit = CockpitReach::from_trees(
        std::slice::from_ref(&bounded_tree),
        &base.dynamic_load,
        Heading::new(Deg::ZERO),
        None,
        Mm::from_const(1.0),
        test_oval(),
    )
    .unwrap();
    assert!(cockpit.hand_reachable(target.grip_offset()));

    let goals = FitGoals {
        load_state: LoadState::Dynamic,
        target,
        rail_pitch: Deg::from_const(5.0),
        bar_heading: Heading::new(Deg::ZERO),
        grip_oval: test_oval(),
        spacer_step: Mm::from_const(5.0),
        eccentric_bb_step: None,
    };
    let FitOutcome::Reachable { setups } = fit(&bounded_tree, &base.dynamic_load, &goals).unwrap()
    else {
        panic!("expected Reachable on bounded clamp tree");
    };
    let setup = &setups[0];
    let rebuilt = place_on_ground(&bounded_tree, &setup.configuration, &base.dynamic_load).unwrap();
    let rebuilt_brp = rebuilt.feature_point("saddle", FeatureName::Brp).unwrap();
    let rebuilt_datum = fit_frame(&rebuilt).unwrap();
    assert!(
        rebuilt_brp
            .point()
            .distance_to(target.brp_in_world(rebuilt_datum).point())
            .value()
            < 1e-9
    );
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
        let frame = test_frame_spec(reach, stack, hta, sta);
        let fork = ForkSpec::suspension(
            Mm::from_const(514.5),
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
            Mm::from_const(-4.3),
            Mm::from_const(5.5),
        ).unwrap();
        let stems = test_stems();
        let oval = test_oval();
        let (trees, load) = build_trees_for_stems(
            frame,
            fork,
            Some(SagPct::new(15.0).unwrap()),
            post,
            &[stems[stem_idx]],
        );
        let tree = &trees[0];

        let cfg = solve_clamps_cfg(
            tree,
            &load,
            Mm::try_new(insertion).unwrap(),
            Mm::try_new(rail_offset).unwrap(),
            Mm::try_new(spacers as f64).unwrap(),
            Deg::from_const(5.0),
        );
        let source_placed = place_on_ground(tree, &cfg, &load).unwrap();
        let source_datum = fit_frame(&source_placed).unwrap();
        let source_brp = source_placed.feature_point("saddle", FeatureName::Brp).unwrap();
        let source_grip = source_placed
            .feature_point("handlebar", FeatureName::HandGrip)
            .unwrap();
        let target = FitTarget::coupled_from_points(source_datum, source_brp, source_grip).unwrap();

        let goals = FitGoals {
            load_state: LoadState::Dynamic,
            target,
            rail_pitch: Deg::from_const(5.0),
            bar_heading: Heading::new(Deg::ZERO),
            grip_oval: oval,
            spacer_step: Mm::from_const(1.0),
            eccentric_bb_step: None,
        };

        match fit(tree, &load, &goals).unwrap() {
            FitOutcome::Reachable { setups } => {
                prop_assert!(!setups.is_empty());
                let mut hit_exact_zero = false;
                for setup in &setups {
                    let rebuilt = place_on_ground(tree, &setup.configuration, &load).unwrap();
                    let rebuilt_datum = fit_frame(&rebuilt).unwrap();
                    let rebuilt_brp = rebuilt.feature_point("saddle", FeatureName::Brp).unwrap();
                    let rebuilt_grip = rebuilt
                        .feature_point("handlebar", FeatureName::HandGrip)
                        .unwrap();

                    prop_assert!(
                        rebuilt_brp
                            .point()
                            .distance_to(target.brp_in_world(rebuilt_datum).point())
                            .value()
                            < 1e-9
                    );
                    prop_assert!(
                        rebuilt_brp
                            .point()
                            .distance_to(setup.measurements.placed_brp.point())
                            .value()
                            < 1e-9
                    );
                    prop_assert!(
                        rebuilt_grip
                            .point()
                            .distance_to(setup.measurements.placed_grip.point())
                            .value()
                            < 1e-9
                    );

                    let actual_r = oval
                        .normalized_radius_offset(
                            target.grip_offset(),
                            rebuilt_datum.offset_to(rebuilt_grip).unwrap().vector(),
                        )
                        .unwrap();
                    prop_assert!((actual_r - setup.measurements.grip_oval_r).abs() < 1e-9);
                    prop_assert!(actual_r <= 1.0 + bike::FIT_OVAL_TOLERANCE);
                    if actual_r <= 1e-9 {
                        hit_exact_zero = true;
                    }
                }
                prop_assert!(hit_exact_zero, "expected exact source spacer step to hit r <= 1e-9");
            }
            other => prop_assert!(false, "expected Reachable, got {other:?}"),
        }
    }
}
