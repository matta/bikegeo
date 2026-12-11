use std::cmp::Ordering;

use bike::{
    BikeError, BikeLoad, BikeParts, Deg, FeatureKind, FitGoals, FitOutcome, FitSetup, Mm, SagPct,
    StemSpec, Tree, assemble_bike, fit,
};

use crate::grip_oval::{FIT_OVAL_TOLERANCE, GripOval};

// TODO(docs/V2_CHARTER.md): Provisional Layer-3 sketch seeded from the charter's preference
// examples (only `ClosestGrip` has non-test callers today). Revise or replace once Layer-3
// preference ranking and trade-off exploration are designed.
/// Rider-chosen criterion used to rank or select among feasible setups.
#[derive(Copy, Clone, Debug, Eq, PartialEq)]
pub enum Preference {
    /// Minimizes normalized grip error (`grip_oval_r`) around the hand target.
    ClosestGrip,
    /// Minimizes stem extension length, breaking ties by closest grip.
    ShortestStem,
    /// Maximizes remaining rail adjustment margin to either rail stop.
    MostRailMargin,
    /// Minimizes crank spindle height above the ground.
    LowestBottomBracket,
}

/// One discrete setup paired with the stem specification whose tree produced it
/// and its Layer-3 normalized grip-oval radius.
#[derive(Clone, Debug, PartialEq)]
pub struct CockpitCandidate {
    /// Stem specification used to build the tree for this candidate.
    pub stem: StemSpec,
    /// Normalized elliptical distance from the target grip under the active [`GripOval`].
    pub grip_oval_r: f64,
    /// Complete kinematic configuration and physical measurements from Layer 2.
    pub setup: FitSetup,
}

/// One clamped candidate paired with its own signed BRP-angle miss.
#[derive(Clone, Debug, PartialEq)]
pub struct ClampedCockpitCandidate {
    /// Signed BRP-angle miss at this candidate's configuration.
    pub angle_miss: Deg,
    /// Stem specification and clamped kinematic setup.
    pub candidate: CockpitCandidate,
}

/// Aggregated fit outcomes across a family of discrete cockpit options.
#[derive(Clone, Debug, PartialEq)]
pub enum CockpitFitFamily {
    /// At least one cockpit option hits both BRP and the hand acceptance oval.
    Reachable {
        /// Every passing `(stem, eccentric BB step, spacer step)` candidate.
        candidates: Vec<CockpitCandidate>,
    },
    /// Every option missed the requested BRP height at all bottom-bracket positions.
    BrpHeightOutOfRange {
        /// Signed height miss closest to zero.
        miss: Mm,
    },
    /// At least one option reached the BRP height, but none hit the BRP angle.
    RearLimit {
        /// Signed BRP-angle miss closest to zero.
        angle_miss: Deg,
        /// Clamped rear candidates across evaluated options, each with its own miss.
        clamped_candidates: Vec<ClampedCockpitCandidate>,
    },
    /// At least one option reached the BRP exactly, but no stem/spacer reached the hand oval.
    HandsOutOfRange {
        /// All evaluated rear-reachable setups across the cockpit options.
        candidates: Vec<CockpitCandidate>,
    },
}

/// One discrete cockpit build option tying its [`StemSpec`] to the exact kinematic tree
/// assembled with that stem so stem metadata and geometry cannot disagree.
#[derive(Clone, Debug)]
pub struct CockpitOption {
    stem: StemSpec,
    tree: Tree<FeatureKind>,
    dynamic_load: BikeLoad,
}

impl CockpitOption {
    /// Assembles a complete bike tree for `parts`, sealing `parts.stem` with its tree.
    ///
    /// # Errors
    ///
    /// Propagates any [`BikeError`] from [`assemble_bike`].
    pub fn assemble(
        parts: &BikeParts,
        fork_sag: Option<SagPct>,
        max_spacers: Mm,
    ) -> Result<Self, BikeError> {
        let assembled = assemble_bike(parts, fork_sag, max_spacers)?;
        Ok(Self {
            stem: parts.stem,
            tree: assembled.tree,
            dynamic_load: assembled.dynamic_load,
        })
    }

    /// Stem specification used to assemble [`Self::tree`].
    #[must_use]
    pub const fn stem(&self) -> StemSpec {
        self.stem
    }

    /// Kinematic tree assembled with [`Self::stem`].
    #[must_use]
    pub const fn tree(&self) -> &Tree<FeatureKind> {
        &self.tree
    }

    /// Dynamic load associated with [`Self::tree`].
    #[must_use]
    pub const fn dynamic_load(&self) -> &BikeLoad {
        &self.dynamic_load
    }
}

/// Evaluates every cockpit option against `goals` and `grip_oval` using each option's
/// own dynamic load, without ranking.
///
/// # Errors
///
/// Rejects an empty `options` slice, an invalid `grip_oval`, or propagates any
/// [`BikeError`] from [`fit`].
pub fn evaluate_cockpit_options(
    options: &[CockpitOption],
    goals: &FitGoals,
    grip_oval: &GripOval,
) -> Result<CockpitFitFamily, BikeError> {
    if options.is_empty() {
        return Err(BikeError::InvalidInput(
            "evaluate_cockpit_options requires at least one cockpit option".into(),
        ));
    }
    grip_oval.validate()?;

    let mut reachable = Vec::new();
    let mut hands_out = Vec::new();
    let mut best_angle_miss: Option<Deg> = None;
    let mut clamped_candidates = Vec::new();
    let mut best_height_miss: Option<Mm> = None;

    for option in options {
        let stem = option.stem();
        match fit(option.tree(), option.dynamic_load(), goals)? {
            FitOutcome::Reachable { setups } => {
                for setup in setups {
                    let grip_oval_r = grip_oval.normalized_error(setup.measurements.grip_error)?;
                    let candidate = CockpitCandidate {
                        stem,
                        grip_oval_r,
                        setup,
                    };
                    if grip_oval_r <= 1.0 + FIT_OVAL_TOLERANCE {
                        reachable.push(candidate);
                    } else {
                        hands_out.push(candidate);
                    }
                }
            }
            FitOutcome::RearLimit {
                angle_miss,
                clamped_setups,
            } => {
                if best_angle_miss.is_none_or(|b| angle_miss.value().abs() < b.value().abs()) {
                    best_angle_miss = Some(angle_miss);
                }
                for clamped in clamped_setups {
                    let grip_oval_r =
                        grip_oval.normalized_error(clamped.setup.measurements.grip_error)?;
                    clamped_candidates.push(ClampedCockpitCandidate {
                        angle_miss: clamped.angle_miss,
                        candidate: CockpitCandidate {
                            stem,
                            grip_oval_r,
                            setup: clamped.setup,
                        },
                    });
                }
            }
            FitOutcome::BrpHeightOutOfRange { miss, .. } => {
                if best_height_miss.is_none_or(|b| miss.value().abs() < b.value().abs()) {
                    best_height_miss = Some(miss);
                }
            }
        }
    }

    if !reachable.is_empty() {
        return Ok(CockpitFitFamily::Reachable {
            candidates: reachable,
        });
    }
    if !hands_out.is_empty() {
        return Ok(CockpitFitFamily::HandsOutOfRange {
            candidates: hands_out,
        });
    }
    if let Some(angle_miss) = best_angle_miss {
        return Ok(CockpitFitFamily::RearLimit {
            angle_miss,
            clamped_candidates,
        });
    }
    let Some(miss) = best_height_miss else {
        return Err(BikeError::InvalidInput(
            "evaluate_cockpit_options requires at least one cockpit option".into(),
        ));
    };
    Ok(CockpitFitFamily::BrpHeightOutOfRange { miss })
}

fn spacers_mm(candidate: &CockpitCandidate) -> f64 {
    candidate.setup.measurements.stem_spacers.value()
}

fn min_rail_margin_mm(candidate: &CockpitCandidate) -> f64 {
    let (to_min, to_max) = candidate.setup.measurements.rail_margin;
    to_min.value().min(to_max.value())
}

fn compare_tie_break(a: &CockpitCandidate, b: &CockpitCandidate) -> Ordering {
    a.grip_oval_r
        .total_cmp(&b.grip_oval_r)
        .then_with(|| spacers_mm(a).total_cmp(&spacers_mm(b)))
        .then_with(|| a.stem.length().value().total_cmp(&b.stem.length().value()))
        .then_with(|| a.stem.angle().value().total_cmp(&b.stem.angle().value()))
        .then_with(|| {
            a.setup
                .measurements
                .bb_spindle_height
                .value()
                .total_cmp(&b.setup.measurements.bb_spindle_height.value())
        })
}

fn compare_by_preference(
    a: &CockpitCandidate,
    b: &CockpitCandidate,
    preference: Preference,
) -> Ordering {
    match preference {
        Preference::ClosestGrip => compare_tie_break(a, b),
        Preference::ShortestStem => a
            .stem
            .length()
            .value()
            .total_cmp(&b.stem.length().value())
            .then_with(|| compare_tie_break(a, b)),
        Preference::MostRailMargin => min_rail_margin_mm(b)
            .total_cmp(&min_rail_margin_mm(a))
            .then_with(|| compare_tie_break(a, b)),
        Preference::LowestBottomBracket => a
            .setup
            .measurements
            .bb_spindle_height
            .value()
            .total_cmp(&b.setup.measurements.bb_spindle_height.value())
            .then_with(|| compare_tie_break(a, b)),
    }
}

/// Returns references to `candidates` sorted from most to least preferred under `preference`.
#[must_use]
pub fn rank_candidates(
    candidates: &[CockpitCandidate],
    preference: Preference,
) -> Vec<&CockpitCandidate> {
    let mut ranked: Vec<&CockpitCandidate> = candidates.iter().collect();
    ranked.sort_by(|a, b| compare_by_preference(a, b, preference));
    ranked
}

/// Selects the single most preferred candidate under `preference`, if `candidates` is non-empty.
#[must_use]
pub fn pick_preferred(
    candidates: &[CockpitCandidate],
    preference: Preference,
) -> Option<&CockpitCandidate> {
    candidates
        .iter()
        .min_by(|a, b| compare_by_preference(a, b, preference))
}

#[cfg(test)]
mod tests {
    use super::*;
    use bike::{
        BikeParts, BottomBracketSpec, BrpAngle, BrpPosture, FitTarget, ForkSpec, FrameChart,
        FrameSpec, HandRelation, HandlebarSpec, Heading, LoadState, LowerBore, LowerCupSpec,
        LowerCupStandard, PartLocal, ReachDimension, SaddleMeasurements, SaddleSpec, SagPct,
        SeatTubeDimension, SeatpostSpec, Steerer, UpperHeadsetSpec, Vector, WheelSpec,
        place_on_ground,
    };

    fn sample_frame() -> FrameSpec {
        FrameSpec::new(FrameChart {
            reach: ReachDimension::Reach(Mm::from_const(430.0)),
            stack: Mm::from_const(635.0),
            head_tube_angle: Deg::from_const(68.0),
            seat_tube_angle: Deg::from_const(74.0),
            head_tube_length: Mm::from_const(120.0),
            seat_tube: SeatTubeDimension::Length(Mm::from_const(490.0)),
            bb_drop: Mm::from_const(70.0),
            chainstay: Mm::from_const(445.0),
            lower_bore: LowerBore::Pressed44,
            min_post_insertion: Mm::ZERO,
            max_post_insertion: Mm::from_const(290.0),
        })
        .unwrap()
    }

    fn test_lower_cup() -> LowerCupSpec {
        LowerCupSpec::new(LowerCupStandard::Ec44, Mm::from_const(12.0)).unwrap()
    }

    fn sample_saddle() -> SaddleSpec {
        SaddleSpec::new(SaddleMeasurements {
            rail_center_to_brp: Mm::from_const(20.0),
            rail_center_to_sit_bones: Mm::from_const(-47.0),
            rail_to_brp_height: Mm::from_const(37.25),
            sit_bones_elevation: Mm::from_const(12.75),
            rail_length: Mm::from_const(60.0),
            nose_x: Mm::from_const(148.0),
            tail_x: Mm::from_const(-127.0),
            level_rail_pitch: Deg::from_const(5.0),
        })
        .unwrap()
    }

    fn build_options(bb: BottomBracketSpec, stems: &[StemSpec]) -> Vec<CockpitOption> {
        let frame = sample_frame();
        let fork = ForkSpec::suspension(
            Mm::from_const(514.5),
            Mm::from_const(44.0),
            Mm::from_const(110.0),
            Steerer::Tapered,
        )
        .unwrap();
        let fork_sag = Some(SagPct::new(15.0).unwrap());
        let post = SeatpostSpec::rigid(
            Mm::from_const(380.0),
            Mm::from_const(100.0),
            Mm::from_const(280.0),
            Mm::ZERO,
            Mm::from_const(42.0),
        )
        .unwrap();
        let wheel = WheelSpec::new(Mm::from_const(372.0)).unwrap();
        let handlebar = HandlebarSpec::new(Vector::<PartLocal>::new(
            Mm::from_const(-58.2),
            Mm::from_const(36.7),
        ))
        .unwrap();

        stems
            .iter()
            .map(|&stem| {
                CockpitOption::assemble(
                    &BikeParts {
                        frame,
                        bottom_bracket: bb,
                        lower_cup: test_lower_cup(),
                        upper_headset: UpperHeadsetSpec::new(Mm::from_const(6.0)).unwrap(),
                        fork,
                        rear_wheel: wheel,
                        front_wheel: wheel,
                        seatpost: post,
                        saddle: sample_saddle(),
                        stem,
                        handlebar,
                    },
                    fork_sag,
                    Mm::from_const(30.0),
                )
                .unwrap()
            })
            .collect()
    }

    #[test]
    fn empty_options_are_rejected() {
        let target = FitTarget {
            brp: BrpPosture::new(Mm::from_const(750.0), BrpAngle::try_new(74.0).unwrap()).unwrap(),
            hands: HandRelation::CoupledToBrp {
                distance: Mm::from_const(650.0),
                elevation_angle: Deg::from_const(2.0),
            },
        };
        let goals = FitGoals {
            load_state: LoadState::Dynamic,
            target,
            rail_pitch: Deg::from_const(5.0),
            bar_heading: Heading::new(Deg::ZERO),
            spacer_step: Mm::from_const(1.0),
            eccentric_bb_step: None,
        };
        let oval = GripOval {
            semi_minor: Mm::from_const(10.0),
            semi_major: Mm::from_const(20.0),
            major_axis_heading: Heading::new(Deg::from_const(60.0)),
        };
        let err = evaluate_cockpit_options(&[], &goals, &oval).unwrap_err();
        assert!(matches!(err, BikeError::InvalidInput(_)));

        let stems = [StemSpec::new(Mm::from_const(40.0), Mm::from_const(60.0), Deg::ZERO).unwrap()];
        let options = build_options(BottomBracketSpec::concentric(), &stems);
        let bad_oval = GripOval {
            semi_minor: Mm::ZERO,
            ..oval
        };
        assert!(matches!(
            evaluate_cockpit_options(&options, &goals, &bad_oval).unwrap_err(),
            BikeError::InvalidInput(_)
        ));
    }

    #[test]
    fn preferences_select_distinct_candidates_when_multiple_pass() {
        let stems = [
            StemSpec::new(
                Mm::from_const(40.0),
                Mm::from_const(60.0),
                Deg::from_const(6.0),
            )
            .unwrap(),
            StemSpec::new(
                Mm::from_const(40.0),
                Mm::from_const(90.0),
                Deg::from_const(6.0),
            )
            .unwrap(),
        ];
        let ebb = BottomBracketSpec::eccentric(
            Mm::from_const(8.5),
            Deg::from_const(-180.0),
            Deg::from_const(180.0),
        )
        .unwrap();
        let options = build_options(ebb, &stems);

        // Place the 90 mm stem build at the midpoint of its BRP parallelogram (with solved
        // dynamic clamp angles) so multiple EBB angles reach the BRP and both stems pass.
        let tree_90 = options[1].tree();
        let load_90 = options[1].dynamic_load();
        let para = bike::BrpParallelogram::from_tree(
            tree_90,
            load_90,
            Deg::from_const(5.0),
            Some(Deg::ZERO),
        )
        .unwrap();
        let corners = para.corners();
        let brp_offset = (corners[0] + corners[1] + corners[2] + corners[3]).scale(0.25);
        let cockpit_90 = bike::CockpitReach::from_trees(
            std::slice::from_ref(tree_90),
            load_90,
            Heading::new(Deg::ZERO),
            Some(Deg::ZERO),
            Mm::from_const(5.0),
        )
        .unwrap();
        let (_, grip_base, grip_top) = cockpit_90.stem_segments()[0];
        let grip_offset = (grip_base + grip_top).scale(0.5);
        let brp_heading = brp_offset.heading().unwrap().deg();
        let delta = grip_offset - brp_offset;
        let target = FitTarget {
            brp: BrpPosture::new(brp_offset.norm(), BrpAngle::from_ccw_heading(brp_heading))
                .unwrap(),
            hands: HandRelation::CoupledToBrp {
                distance: delta.norm(),
                elevation_angle: delta.heading().unwrap().deg(),
            },
        };

        let goals = FitGoals {
            load_state: LoadState::Dynamic,
            target,
            rail_pitch: Deg::from_const(5.0),
            bar_heading: Heading::new(Deg::ZERO),
            spacer_step: Mm::from_const(5.0),
            eccentric_bb_step: Some(Deg::from_const(30.0)),
        };
        let grip_oval = GripOval {
            semi_minor: Mm::from_const(40.0),
            semi_major: Mm::from_const(50.0),
            major_axis_heading: Heading::new(Deg::from_const(20.0)),
        };

        let result = evaluate_cockpit_options(&options, &goals, &grip_oval).unwrap();
        let CockpitFitFamily::Reachable { candidates } = result else {
            panic!("expected Reachable fit family, got {result:?}");
        };
        assert!(candidates.len() > 4);

        let closest = pick_preferred(&candidates, Preference::ClosestGrip).unwrap();
        let shortest = pick_preferred(&candidates, Preference::ShortestStem).unwrap();
        let lowest_bb = pick_preferred(&candidates, Preference::LowestBottomBracket).unwrap();
        let most_rail = pick_preferred(&candidates, Preference::MostRailMargin).unwrap();

        assert_eq!(shortest.stem.length(), Mm::from_const(60.0));
        assert_eq!(closest.stem.length(), Mm::from_const(90.0));
        assert!(closest.grip_oval_r < shortest.grip_oval_r);
        assert!(
            lowest_bb.setup.measurements.bb_spindle_height
                <= closest.setup.measurements.bb_spindle_height
        );

        let min_rail = |c: &CockpitCandidate| {
            let (a, b) = c.setup.measurements.distance_margin("rail_offset").unwrap();
            a.min(b)
        };
        assert!(min_rail(most_rail) >= min_rail(lowest_bb));
        assert!(
            lowest_bb.setup.measurements.bb_spindle_height
                < most_rail.setup.measurements.bb_spindle_height
                || min_rail(most_rail) > min_rail(closest)
        );

        let ranked_closest = rank_candidates(&candidates, Preference::ClosestGrip);
        assert_eq!(ranked_closest.len(), candidates.len());
        assert_eq!(ranked_closest[0], closest);
        assert!(
            ranked_closest
                .windows(2)
                .all(|w| w[0].grip_oval_r <= w[1].grip_oval_r)
        );

        let ranked_shortest = rank_candidates(&candidates, Preference::ShortestStem);
        assert_eq!(ranked_shortest[0], shortest);
        assert!(
            ranked_shortest
                .windows(2)
                .all(|w| w[0].stem.length() <= w[1].stem.length())
        );

        let ranked_rail = rank_candidates(&candidates, Preference::MostRailMargin);
        assert_eq!(ranked_rail[0], most_rail);
        assert!(
            ranked_rail
                .windows(2)
                .all(|w| min_rail(w[0]) >= min_rail(w[1]))
        );

        let ranked_bb = rank_candidates(&candidates, Preference::LowestBottomBracket);
        assert_eq!(ranked_bb[0], lowest_bb);
        assert!(ranked_bb.windows(2).all(|w| {
            w[0].setup.measurements.bb_spindle_height <= w[1].setup.measurements.bb_spindle_height
        }));
    }

    #[test]
    fn evaluate_cockpit_options_aggregates_height_miss_and_rear_limit() {
        let stems = [
            StemSpec::new(
                Mm::from_const(40.0),
                Mm::from_const(60.0),
                Deg::from_const(6.0),
            )
            .unwrap(),
            StemSpec::new(
                Mm::from_const(40.0),
                Mm::from_const(90.0),
                Deg::from_const(6.0),
            )
            .unwrap(),
        ];
        let ebb = BottomBracketSpec::eccentric(
            Mm::from_const(8.5),
            Deg::from_const(0.0),
            Deg::from_const(180.0),
        )
        .unwrap();
        let options = build_options(ebb, &stems);

        let high_goals = FitGoals {
            load_state: LoadState::Dynamic,
            target: FitTarget {
                brp: BrpPosture::new(Mm::from_const(950.0), BrpAngle::try_new(74.0).unwrap())
                    .unwrap(),
                hands: HandRelation::CoupledToBrp {
                    distance: Mm::from_const(640.0),
                    elevation_angle: Deg::ZERO,
                },
            },
            rail_pitch: Deg::from_const(5.0),
            bar_heading: Heading::new(Deg::ZERO),
            spacer_step: Mm::from_const(10.0),
            eccentric_bb_step: Some(Deg::from_const(180.0)),
        };
        let grip_oval = GripOval {
            semi_minor: Mm::from_const(15.0),
            semi_major: Mm::from_const(25.0),
            major_axis_heading: Heading::new(Deg::ZERO),
        };
        assert!(matches!(
            evaluate_cockpit_options(&options, &high_goals, &grip_oval).unwrap(),
            CockpitFitFamily::BrpHeightOutOfRange { miss } if miss.value() > 100.0
        ));

        let rear_limit_goals = FitGoals {
            target: FitTarget {
                brp: BrpPosture::new(Mm::from_const(740.0), BrpAngle::try_new(82.0).unwrap())
                    .unwrap(),
                hands: high_goals.target.hands,
            },
            ..high_goals
        };
        let CockpitFitFamily::RearLimit {
            angle_miss,
            clamped_candidates,
        } = evaluate_cockpit_options(&options, &rear_limit_goals, &grip_oval).unwrap()
        else {
            panic!("expected RearLimit family");
        };
        assert!(!clamped_candidates.is_empty());
        let min_abs_miss = clamped_candidates
            .iter()
            .map(|c| c.angle_miss.value().abs())
            .fold(f64::INFINITY, f64::min);
        assert!((angle_miss.value().abs() - min_abs_miss).abs() < 1e-12);
    }

    #[test]
    fn evaluate_cockpit_options_uses_each_options_own_dynamic_load() {
        let frame = sample_frame();
        let wheel = WheelSpec::new(Mm::from_const(372.0)).unwrap();
        let post = SeatpostSpec::rigid(
            Mm::from_const(380.0),
            Mm::from_const(100.0),
            Mm::from_const(280.0),
            Mm::ZERO,
            Mm::from_const(42.0),
        )
        .unwrap();
        let handlebar = HandlebarSpec::new(Vector::<PartLocal>::new(
            Mm::from_const(-58.2),
            Mm::from_const(36.7),
        ))
        .unwrap();
        let stem_15 = StemSpec::new(
            Mm::from_const(40.0),
            Mm::from_const(60.0),
            Deg::from_const(6.0),
        )
        .unwrap();
        let stem_25 = StemSpec::new(
            Mm::from_const(40.0),
            Mm::from_const(90.0),
            Deg::from_const(6.0),
        )
        .unwrap();
        let fork = ForkSpec::suspension(
            Mm::from_const(514.5),
            Mm::from_const(44.0),
            Mm::from_const(110.0),
            Steerer::Tapered,
        )
        .unwrap();

        let opt_15 = CockpitOption::assemble(
            &BikeParts {
                frame,
                bottom_bracket: BottomBracketSpec::concentric(),
                lower_cup: test_lower_cup(),
                upper_headset: UpperHeadsetSpec::new(Mm::from_const(6.0)).unwrap(),
                fork,
                rear_wheel: wheel,
                front_wheel: wheel,
                seatpost: post,
                saddle: sample_saddle(),
                stem: stem_15,
                handlebar,
            },
            Some(SagPct::new(15.0).unwrap()),
            Mm::from_const(30.0),
        )
        .unwrap();
        let opt_25 = CockpitOption::assemble(
            &BikeParts {
                frame,
                bottom_bracket: BottomBracketSpec::concentric(),
                lower_cup: test_lower_cup(),
                upper_headset: UpperHeadsetSpec::new(Mm::from_const(6.0)).unwrap(),
                fork,
                rear_wheel: wheel,
                front_wheel: wheel,
                seatpost: post,
                saddle: sample_saddle(),
                stem: stem_25,
                handlebar,
            },
            Some(SagPct::new(25.0).unwrap()),
            Mm::from_const(30.0),
        )
        .unwrap();

        let para = bike::BrpParallelogram::from_tree(
            opt_15.tree(),
            opt_15.dynamic_load(),
            Deg::from_const(5.0),
            None,
        )
        .unwrap();
        let c = para.corners();
        let brp_offset = (c[0] + c[1] + c[2] + c[3]).scale(0.25);
        let target = FitTarget {
            brp: BrpPosture::new(
                brp_offset.norm(),
                BrpAngle::from_ccw_heading(brp_offset.heading().unwrap().deg()),
            )
            .unwrap(),
            hands: HandRelation::CoupledToBrp {
                distance: Mm::from_const(640.0),
                elevation_angle: Deg::ZERO,
            },
        };
        let goals = FitGoals {
            load_state: LoadState::Dynamic,
            target,
            rail_pitch: Deg::from_const(5.0),
            bar_heading: Heading::new(Deg::ZERO),
            spacer_step: Mm::from_const(30.0),
            eccentric_bb_step: None,
        };
        let grip_oval = GripOval {
            semi_minor: Mm::from_const(10.0),
            semi_major: Mm::from_const(10.0),
            major_axis_heading: Heading::new(Deg::ZERO),
        };

        let options = [opt_15, opt_25];
        let candidates = match evaluate_cockpit_options(&options, &goals, &grip_oval).unwrap() {
            CockpitFitFamily::Reachable { candidates }
            | CockpitFitFamily::HandsOutOfRange { candidates } => candidates,
            other => panic!("expected rear-reachable candidates, got {other:?}"),
        };
        let cand_15 = candidates
            .iter()
            .find(|c| c.stem == stem_15)
            .expect("60 mm option produced candidate");
        let cand_25 = candidates
            .iter()
            .find(|c| c.stem == stem_25)
            .expect("90 mm option produced candidate");

        assert!(
            (cand_15.setup.measurements.bb_spindle_height.value()
                - cand_25.setup.measurements.bb_spindle_height.value())
            .abs()
                > 1.0
        );
        for (opt, cand) in [(&options[0], cand_15), (&options[1], cand_25)] {
            let direct =
                place_on_ground(opt.tree(), &cand.setup.configuration, opt.dynamic_load()).unwrap();
            let direct_grip = direct
                .feature_point("handlebar", bike::FeatureName::HandGrip)
                .unwrap();
            assert!(
                direct_grip
                    .point()
                    .distance_to(cand.setup.measurements.placed_grip.point())
                    .value()
                    < 1e-10
            );
        }
    }
}
