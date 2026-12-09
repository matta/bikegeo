#![expect(
    missing_docs,
    clippy::missing_errors_doc,
    clippy::missing_panics_doc,
    reason = "not yet documented"
)]

use crate::assembly::{BikeLoad, FitFrame, find_unique_feature_link, fit_frame, place_on_ground};
use crate::error::BikeError;
use crate::features::{FeatureKind, FeatureName};
use crate::geometry::{Heading, PlacedPoint, PlacedVector, Vector, World};
use crate::load_state::LoadState;
use crate::reach::{
    BrpArcReach, BrpParallelogram, FIT_OVAL_TOL, GripOval, RevoluteJointSpec,
    build_tree_configuration, compute_last_spacer_idx, discover_tree_topology,
    slide_heading_in_world, solve_bar_clamp, solve_saddle_tilt, spacer_stack_at,
    validate_dynamic_load, validate_spacer_step,
};
use crate::units::{BrpAngle, Deg, Mm};
use kinematics::{Configuration, Tree};

/// Biomechanical BRP target around the dynamic BB spindle in frame-chart angle convention.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct BrpPosture {
    pub height: Mm,
    pub brp_angle: BrpAngle,
}

impl BrpPosture {
    pub fn new(height: Mm, brp_angle: BrpAngle) -> Result<Self, BikeError> {
        if height <= Mm::ZERO {
            return Err(BikeError::InvalidInput(format!(
                "BRP height must be positive, got {height}"
            )));
        }
        Ok(Self { height, brp_angle })
    }

    /// Spindle-to-BRP displacement vector in dynamic [`World`].
    pub fn offset(self) -> Vector<World> {
        let heading = Heading::<World>::new(self.brp_angle.to_ccw_heading());
        Vector::along(heading, self.height)
    }

    /// World position of BRP relative to `frame`'s crank spindle.
    pub fn in_world(self, frame: FitFrame) -> PlacedPoint {
        frame
            .point_at(PlacedVector::new(self.offset(), frame.load_state()))
            .expect("PlacedVector matches FitFrame load state")
    }

    /// Converts a dynamic BRP [`PlacedPoint`] into spindle-relative polar posture coordinates.
    ///
    /// # Errors
    ///
    /// Returns [`BikeError::LoadStateMismatch`] when `brp` or `frame` is not dynamic, or
    /// [`BikeError::InvalidInput`] if `brp` coincides with `frame`'s crank spindle.
    pub fn from_point(frame: FitFrame, brp: PlacedPoint) -> Result<Self, BikeError> {
        let offset = frame.offset_to(brp)?.vector();
        let height = offset.norm();
        if height <= Mm::ZERO {
            return Err(BikeError::InvalidInput(
                "BRP point cannot coincide with the crank spindle".into(),
            ));
        }
        let heading = offset.heading().ok_or_else(|| {
            BikeError::InvalidInput("BRP point cannot coincide with the crank spindle".into())
        })?;
        Ok(Self {
            height,
            brp_angle: BrpAngle::from_ccw_heading(heading.deg()),
        })
    }
}

/// Explicit experiment choice for how `HandGrip` relates to `BRP`.
#[derive(Copy, Clone, Debug, PartialEq)]
pub enum HandRelation {
    /// Hands move rigidly with BRP (whole-fit comparison).
    CoupledToBrp { distance: Mm, elevation_angle: Deg },
    /// Hands stay pinned relative to the dynamic BB spindle (saddle-only fixed-stem trial).
    FixedHands { grip_offset: Vector<World> },
}

/// Rider fit target: rear posture in biomechanical coordinates plus explicit hand relation.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct FitTarget {
    pub brp: BrpPosture,
    pub hands: HandRelation,
}

impl FitTarget {
    /// Constructs a whole-fit coupled target from dynamic BRP and grip [`PlacedPoint`]s.
    ///
    /// # Errors
    ///
    /// Returns [`BikeError::LoadStateMismatch`] if either point or `frame` is not dynamic.
    pub fn coupled_from_points(
        frame: FitFrame,
        brp: PlacedPoint,
        grip: PlacedPoint,
    ) -> Result<Self, BikeError> {
        let brp_offset = frame.offset_to(brp)?.vector();
        let grip_offset = frame.offset_to(grip)?.vector();
        let posture = BrpPosture::from_point(frame, brp)?;
        let delta = grip_offset - brp_offset;
        let distance = delta.norm();
        let elevation_angle = delta
            .heading()
            .unwrap_or_else(|| Heading::new(Deg::ZERO))
            .deg();
        Ok(Self {
            brp: posture,
            hands: HandRelation::CoupledToBrp {
                distance,
                elevation_angle,
            },
        })
    }

    /// Constructs a fixed-hands trial target from dynamic BRP and grip [`PlacedPoint`]s.
    ///
    /// # Errors
    ///
    /// Returns [`BikeError::LoadStateMismatch`] if either point or `frame` is not dynamic.
    pub fn fixed_from_points(
        frame: FitFrame,
        brp: PlacedPoint,
        grip: PlacedPoint,
    ) -> Result<Self, BikeError> {
        let posture = BrpPosture::from_point(frame, brp)?;
        let grip_offset = frame.offset_to(grip)?.vector();
        Ok(Self {
            brp: posture,
            hands: HandRelation::FixedHands { grip_offset },
        })
    }

    pub fn brp_offset(self) -> Vector<World> {
        self.brp.offset()
    }

    pub fn grip_offset(self) -> Vector<World> {
        match self.hands {
            HandRelation::CoupledToBrp {
                distance,
                elevation_angle,
            } => self.brp_offset() + Vector::along(Heading::new(elevation_angle), distance),
            HandRelation::FixedHands { grip_offset } => grip_offset,
        }
    }

    pub fn brp_in_world(self, frame: FitFrame) -> PlacedPoint {
        frame
            .point_at(PlacedVector::new(self.brp_offset(), frame.load_state()))
            .expect("PlacedVector matches FitFrame load state")
    }

    pub fn grip_in_world(self, frame: FitFrame) -> PlacedPoint {
        frame
            .point_at(PlacedVector::new(self.grip_offset(), frame.load_state()))
            .expect("PlacedVector matches FitFrame load state")
    }

    /// Shifts BRP angle (`+` steeper/forward, `-` slacker/rearward)
    /// while honoring `HandRelation` automatically.
    pub fn shift_brp_angle(self, delta: Deg) -> Self {
        Self {
            brp: BrpPosture {
                height: self.brp.height,
                brp_angle: self.brp.brp_angle.shift(delta),
            },
            hands: self.hands,
        }
    }

    pub fn shift_brp_height(self, delta: Mm) -> Result<Self, BikeError> {
        let height = self.brp.height.checked_add(delta)?;
        let brp = BrpPosture::new(height, self.brp.brp_angle)?;
        Ok(Self {
            brp,
            hands: self.hands,
        })
    }

    pub const fn with_hands(self, hands: HandRelation) -> Self {
        Self {
            brp: self.brp,
            hands,
        }
    }
}

/// Complete physical goals and discrete search steps supplied to [`fit`].
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct FitGoals {
    pub load_state: LoadState,
    pub target: FitTarget,
    pub rail_pitch: Deg,
    pub bar_heading: Heading<World>,
    pub grip_oval: GripOval,
    pub spacer_step: Mm,
    pub eccentric_bb_step: Option<Deg>,
}

/// Remaining adjustment margin to each limit of a bounded active joint.
#[derive(Clone, Debug, PartialEq)]
pub enum JointMargin {
    Distance {
        joint: String,
        to_min: Mm,
        to_max: Mm,
    },
    Angle {
        joint: String,
        to_min: Deg,
        to_max: Deg,
    },
}

impl JointMargin {
    pub fn joint_name(&self) -> &str {
        match self {
            Self::Distance { joint, .. } | Self::Angle { joint, .. } => joint,
        }
    }
}

/// Physical measurements reported for every setup returned by [`fit`].
#[derive(Clone, Debug, PartialEq)]
pub struct SetupMeasurements {
    pub joint_margins: Vec<JointMargin>,
    pub bb_spindle_height: Mm,
    pub grip_oval_r: f64,
    pub grip_error: Vector<World>,
    pub placed_brp: PlacedPoint,
    pub placed_grip: PlacedPoint,
}

impl SetupMeasurements {
    pub fn distance_margin(&self, joint: &str) -> Option<(Mm, Mm)> {
        self.joint_margins.iter().find_map(|m| match m {
            JointMargin::Distance {
                joint: name,
                to_min,
                to_max,
            } if name == joint => Some((*to_min, *to_max)),
            _ => None,
        })
    }

    pub fn angle_margin(&self, joint: &str) -> Option<(Deg, Deg)> {
        self.joint_margins.iter().find_map(|m| match m {
            JointMargin::Angle {
                joint: name,
                to_min,
                to_max,
            } if name == joint => Some((*to_min, *to_max)),
            _ => None,
        })
    }
}

/// One complete configuration and its physical measurements returned by [`fit`].
#[derive(Clone, Debug, PartialEq)]
pub struct FitSetup {
    pub configuration: Configuration,
    pub measurements: SetupMeasurements,
}

/// Outcome of fitting one kinematic tree to [`FitGoals`].
#[derive(Clone, Debug, PartialEq)]
pub enum FitOutcome {
    Reachable {
        setups: Vec<FitSetup>,
    },
    BrpHeightOutOfRange {
        miss: Mm,
    },
    RearLimit {
        /// Signed BRP-angle miss (`target_brp_angle - nearest_brp_angle`):
        /// positive when target is steeper than the steepest reachable angle,
        /// negative when target is slacker than the slackest reachable angle.
        angle_miss: Deg,
        clamped_setups: Vec<FitSetup>,
    },
    HandsOutOfRange {
        setups: Vec<FitSetup>,
    },
}

fn bb_sweep_angles(
    bb_joint: Option<&RevoluteJointSpec>,
    step_opt: Option<Deg>,
) -> Result<Vec<Option<Deg>>, BikeError> {
    let Some(bb) = bb_joint else {
        return Ok(vec![None]);
    };
    let (min, max) = bb.limits.ok_or_else(|| {
        BikeError::InvalidInput("eccentric bottom bracket must carry rotation limits".into())
    })?;
    let step = step_opt.ok_or_else(|| {
        BikeError::InvalidInput("eccentric bottom bracket requires eccentric_bb_step".into())
    })?;
    if step <= Deg::ZERO {
        return Err(BikeError::InvalidInput(format!(
            "eccentric_bb_step must be positive, got {step}"
        )));
    }
    let span = max.value() - min.value();
    if span / step.value() > 1_000_000.0 {
        return Err(BikeError::InvalidInput(
            "eccentric_bb_step is too small for the bottom bracket rotation range".into(),
        ));
    }
    let mut angles = Vec::new();
    let mut idx = 0_usize;
    loop {
        let candidate = min.value() + (idx as f64) * step.value();
        if candidate >= max.value() - 1e-12 {
            angles.push(Some(max));
            break;
        }
        angles.push(Some(Deg::try_new(candidate)?));
        idx += 1;
    }
    Ok(angles)
}

fn distance_margin(name: &str, value: Mm, min: Mm, max: Mm) -> Result<JointMargin, BikeError> {
    Ok(JointMargin::Distance {
        joint: name.to_owned(),
        to_min: value.checked_sub(min)?,
        to_max: max.checked_sub(value)?,
    })
}

fn optional_angle_margin(
    joint: &RevoluteJointSpec,
    value: Deg,
) -> Result<Option<JointMargin>, BikeError> {
    let Some((min, max)) = joint.limits else {
        return Ok(None);
    };
    Ok(Some(JointMargin::Angle {
        joint: joint.name.clone(),
        to_min: value.checked_sub(min)?,
        to_max: max.checked_sub(value)?,
    }))
}

/// Evaluates every feasible setup on `tree` under `load` against `goals`.
///
/// Layer 2 computes facts and never chooses: on a pass, `Reachable` returns
/// every discrete `(eccentric BB step, spacer step)` setup that meets both the
/// BRP target and the hand oval.
pub fn fit(
    tree: &Tree<FeatureKind>,
    load: &BikeLoad,
    goals: &FitGoals,
) -> Result<FitOutcome, BikeError> {
    if goals.load_state != LoadState::Dynamic {
        return Err(BikeError::LoadStateMismatch {
            expected: LoadState::Dynamic,
            actual: goals.load_state,
        });
    }
    validate_dynamic_load(load)?;
    validate_spacer_step(goals.spacer_step)?;
    goals.grip_oval.validate()?;
    if goals.target.brp.height <= Mm::ZERO {
        return Err(BikeError::InvalidInput(format!(
            "BRP height must be positive, got {}",
            goals.target.brp.height
        )));
    }
    if let HandRelation::CoupledToBrp { distance, .. } = goals.target.hands
        && distance < Mm::ZERO
    {
        return Err(BikeError::InvalidInput(format!(
            "coupled hand distance must be non-negative, got {distance}"
        )));
    }
    if let Some(step) = goals.eccentric_bb_step
        && step <= Deg::ZERO
    {
        return Err(BikeError::InvalidInput(format!(
            "eccentric_bb_step must be positive, got {step}"
        )));
    }

    let topology = discover_tree_topology(tree)?;
    let rear = topology.rear.as_ref().ok_or_else(|| {
        BikeError::InvalidInput("tree is missing rear saddle/seatpost fit joints".into())
    })?;
    let front = topology.front.as_ref().ok_or_else(|| {
        BikeError::InvalidInput("tree is missing front cockpit fit joints".into())
    })?;
    // Verify unique spindle exists up front even before placing.
    let _ = find_unique_feature_link(tree, FeatureName::BbSpindle)?;

    let bb_angles = bb_sweep_angles(topology.bottom_bracket.as_ref(), goals.eccentric_bb_step)?;
    let target_brp_offset = goals.target.brp_offset();
    let target_grip_offset = goals.target.grip_offset();
    let last_spacer_idx = compute_last_spacer_idx(
        front.stem_spacers.min,
        front.stem_spacers.max,
        goals.spacer_step,
    )?;

    let mut passing_setups = Vec::new();
    let mut out_of_range_setups = Vec::new();
    let mut best_angle_miss: Option<Deg> = None;
    let mut clamped_setups = Vec::new();
    let mut best_height_miss: Option<Mm> = None;

    for bb_angle in bb_angles {
        let saddle_tilt = solve_saddle_tilt(tree, &topology, load, goals.rail_pitch, bb_angle)?;
        let bar_clamp = solve_bar_clamp(tree, &topology, load, goals.bar_heading, bb_angle)?;
        let para = BrpParallelogram::from_tree(tree, load, goals.rail_pitch, bb_angle)?;

        let (min_sa, max_sa) = match para.intersect_height(goals.target.brp.height) {
            BrpArcReach::HeightOutOfRange { miss } => {
                let replace =
                    best_height_miss.is_none_or(|best| miss.value().abs() < best.value().abs());
                if replace {
                    best_height_miss = Some(miss);
                }
                continue;
            }
            BrpArcReach::InRange {
                min_brp_angle,
                max_brp_angle,
            } => (min_brp_angle, max_brp_angle),
        };

        let make_margins =
            |ins: Mm, rail: Mm, spacers: Mm| -> Result<Vec<JointMargin>, BikeError> {
                let mut margins = vec![
                    distance_margin(
                        &rear.seat_insertion.name,
                        ins,
                        rear.seat_insertion.min,
                        rear.seat_insertion.max,
                    )?,
                    distance_margin(
                        &rear.rail_offset.name,
                        rail,
                        rear.rail_offset.min,
                        rear.rail_offset.max,
                    )?,
                    distance_margin(
                        &front.stem_spacers.name,
                        spacers,
                        front.stem_spacers.min,
                        front.stem_spacers.max,
                    )?,
                ];
                if let Some(m) = optional_angle_margin(&rear.saddle_tilt, saddle_tilt)? {
                    margins.push(m);
                }
                if let Some(m) = optional_angle_margin(&front.bar_clamp, bar_clamp)? {
                    margins.push(m);
                }
                if let (Some(bb), Some(angle)) = (&topology.bottom_bracket, bb_angle)
                    && let Some(m) = optional_angle_margin(bb, angle)?
                {
                    margins.push(m);
                }
                Ok(margins)
            };

        let Some((ins, rail)) = para.solve_exact(target_brp_offset) else {
            let mid = (min_sa.value() + max_sa.value()) / 2.0;
            let wrapped_sa = mid
                + Deg::try_new(goals.target.brp.brp_angle.value() - mid)?
                    .wrapped()
                    .value();
            let angle_miss = if wrapped_sa < min_sa.value() {
                Deg::try_new(wrapped_sa - min_sa.value())?
            } else if wrapped_sa > max_sa.value() {
                Deg::try_new(wrapped_sa - max_sa.value())?
            } else {
                Deg::ZERO
            };
            let replace =
                best_angle_miss.is_none_or(|best| angle_miss.value().abs() < best.value().abs());
            if replace {
                best_angle_miss = Some(angle_miss);
            }

            let (ins_min, ins_max) = para.insertion_range();
            let (rail_min, rail_max) = para.rail_range();
            let (raw_ins, raw_rail) = para
                .solve_unclamped(target_brp_offset)
                .unwrap_or((ins_min, rail_min));
            let clamped_ins = raw_ins.clamp(ins_min, ins_max);
            let clamped_rail = raw_rail.clamp(rail_min, rail_max);
            let spacers = front.stem_spacers.min;
            let cfg = build_tree_configuration(
                &topology,
                Some((clamped_ins, saddle_tilt, clamped_rail)),
                Some((spacers, bar_clamp)),
                bb_angle,
            )?;
            let ground = place_on_ground(tree, &cfg, load)?;
            let frame = fit_frame(&ground)?;
            let placed_brp = ground.feature_point(&rear.brp_link, FeatureName::Brp)?;
            let placed_grip = ground.feature_point(&front.hand_grip_link, FeatureName::HandGrip)?;
            let placed_grip_offset = frame.offset_to(placed_grip)?.vector();
            let grip_error = placed_grip_offset - target_grip_offset;
            let grip_oval_r = goals
                .grip_oval
                .normalized_radius_offset(target_grip_offset, placed_grip_offset)?;
            let bb_spindle_height = frame
                .spindle()
                .point()
                .y()
                .checked_sub(ground.rear_tire_contact().point().y())?;
            clamped_setups.push(FitSetup {
                configuration: cfg,
                measurements: SetupMeasurements {
                    joint_margins: make_margins(clamped_ins, clamped_rail, spacers)?,
                    bb_spindle_height,
                    grip_oval_r,
                    grip_error,
                    placed_brp,
                    placed_grip,
                },
            });
            continue;
        };

        let base_cfg = build_tree_configuration(
            &topology,
            Some((ins, saddle_tilt, rail)),
            Some((front.stem_spacers.min, bar_clamp)),
            bb_angle,
        )?;
        let base_ground = place_on_ground(tree, &base_cfg, load)?;
        let frame = fit_frame(&base_ground)?;
        let placed_brp = base_ground.feature_point(&rear.brp_link, FeatureName::Brp)?;
        let base_grip = base_ground.feature_point(&front.hand_grip_link, FeatureName::HandGrip)?;
        let spacer_heading = slide_heading_in_world(&base_ground, &front.stem_spacers)?;
        let bb_spindle_height = frame
            .spindle()
            .point()
            .y()
            .checked_sub(base_ground.rear_tire_contact().point().y())?;

        for idx in 0..=last_spacer_idx {
            let spacers = spacer_stack_at(
                front.stem_spacers.min,
                front.stem_spacers.max,
                goals.spacer_step,
                idx,
            );
            let travel = spacers.checked_sub(front.stem_spacers.min)?;
            let placed_grip_pt = base_grip.point() + Vector::along(spacer_heading, travel);
            let placed_grip = PlacedPoint::new(placed_grip_pt, goals.load_state);
            let placed_grip_offset = frame.offset_to(placed_grip)?.vector();
            let grip_error = placed_grip_offset - target_grip_offset;
            let grip_oval_r = goals
                .grip_oval
                .normalized_radius_offset(target_grip_offset, placed_grip_offset)?;
            let cfg = build_tree_configuration(
                &topology,
                Some((ins, saddle_tilt, rail)),
                Some((spacers, bar_clamp)),
                bb_angle,
            )?;
            let setup = FitSetup {
                configuration: cfg,
                measurements: SetupMeasurements {
                    joint_margins: make_margins(ins, rail, spacers)?,
                    bb_spindle_height,
                    grip_oval_r,
                    grip_error,
                    placed_brp,
                    placed_grip,
                },
            };
            if grip_oval_r <= 1.0 + FIT_OVAL_TOL {
                passing_setups.push(setup);
            } else {
                out_of_range_setups.push(setup);
            }
        }
    }

    if !passing_setups.is_empty() {
        return Ok(FitOutcome::Reachable {
            setups: passing_setups,
        });
    }
    if !out_of_range_setups.is_empty() {
        return Ok(FitOutcome::HandsOutOfRange {
            setups: out_of_range_setups,
        });
    }
    if let Some(angle_miss) = best_angle_miss {
        return Ok(FitOutcome::RearLimit {
            angle_miss,
            clamped_setups,
        });
    }
    Ok(FitOutcome::BrpHeightOutOfRange {
        miss: best_height_miss.expect("at least one BB step ran"),
    })
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::PartLocal;
    use crate::assembly::{BikeParts, assemble_bike, fit_frame, place_on_ground};
    use crate::geometry::Point;
    use crate::parts::{
        BottomBracketSpec, ForkSpec, FrameChart, FrameSpec, HandlebarSpec, LowerBore, LowerCupSpec,
        LowerCupStandard, ReachDimension, SaddleMeasurements, SaddleSpec, SeatTubeDimension,
        SeatpostSpec, StemSpec, UpperHeadsetSpec, WheelSpec,
    };
    use crate::standards::Steerer;
    use crate::units::SagPct;

    #[test]
    fn posture_and_fit_target_reject_static_points() {
        let frame_spec = FrameSpec::new(FrameChart {
            reach: ReachDimension::Reach(Mm::from_const(420.0)),
            stack: Mm::from_const(610.0),
            head_tube_angle: Deg::from_const(71.0),
            seat_tube_angle: Deg::from_const(73.0),
            head_tube_length: Mm::from_const(120.0),
            seat_tube: SeatTubeDimension::Length(Mm::from_const(490.0)),
            bb_drop: Mm::from_const(70.0),
            chainstay: Mm::from_const(445.0),
            lower_bore: LowerBore::Pressed44,
            default_lower_cup: LowerCupSpec::new(LowerCupStandard::Ec44, Mm::from_const(12.0))
                .unwrap(),
            max_post_insertion: Some(Mm::from_const(290.0)),
            min_frame_insertion: Mm::ZERO,
        })
        .unwrap();
        let assembled = assemble_bike(&BikeParts {
            frame: frame_spec,
            bottom_bracket: BottomBracketSpec::concentric(),
            lower_cup: frame_spec.chart().default_lower_cup,
            upper_headset: UpperHeadsetSpec::new(Mm::from_const(6.0), Mm::from_const(30.0))
                .unwrap(),
            fork: ForkSpec::suspension(
                Mm::from_const(514.5),
                Mm::from_const(44.0),
                Mm::from_const(110.0),
                SagPct::new(15.0).unwrap(),
                Steerer::Tapered,
            )
            .unwrap(),
            rear_wheel: WheelSpec::new(Mm::from_const(372.0)).unwrap(),
            front_wheel: WheelSpec::new(Mm::from_const(372.0)).unwrap(),
            seatpost: SeatpostSpec::rigid(
                Mm::from_const(380.0),
                Mm::from_const(100.0),
                Mm::from_const(280.0),
                Mm::ZERO,
                Mm::from_const(42.0),
            )
            .unwrap(),
            saddle: SaddleSpec::new(SaddleMeasurements {
                rail_center_to_brp: Mm::from_const(20.0),
                rail_center_to_sit_bones: Mm::from_const(-47.0),
                rail_to_brp_height: Mm::from_const(37.25),
                sit_bones_elevation: Mm::from_const(12.75),
                rail_length: Mm::from_const(60.0),
                nose_x: Mm::from_const(148.0),
                tail_x: Mm::from_const(-127.0),
                level_rail_pitch: Deg::from_const(5.0),
            })
            .unwrap(),
            stem: StemSpec::new(
                Mm::from_const(40.0),
                Mm::from_const(80.0),
                Deg::from_const(6.0),
            )
            .unwrap(),
            handlebar: HandlebarSpec::new(Vector::<PartLocal>::new(
                Mm::from_const(-58.0),
                Mm::from_const(36.0),
            ))
            .unwrap(),
        })
        .unwrap();
        let topology = discover_tree_topology(&assembled.tree).unwrap();
        let cfg = build_tree_configuration(&topology, None, None, None).unwrap();
        let dyn_ground = place_on_ground(&assembled.tree, &cfg, &assembled.dynamic_load).unwrap();
        let fit_frame = fit_frame(&dyn_ground).unwrap();

        let brp_pt = Point::new(Mm::from_const(-220.0), Mm::from_const(720.0));
        let grip_pt = Point::new(Mm::from_const(450.0), Mm::from_const(740.0));
        let static_brp = PlacedPoint::new(brp_pt, LoadState::Static);
        let static_grip = PlacedPoint::new(grip_pt, LoadState::Static);
        let dyn_brp = PlacedPoint::new(brp_pt, LoadState::Dynamic);
        let dyn_grip = PlacedPoint::new(grip_pt, LoadState::Dynamic);

        let mismatch = BikeError::LoadStateMismatch {
            expected: LoadState::Dynamic,
            actual: LoadState::Static,
        };
        assert_eq!(
            BrpPosture::from_point(fit_frame, static_brp).unwrap_err(),
            mismatch
        );
        assert_eq!(
            FitTarget::coupled_from_points(fit_frame, static_brp, dyn_grip).unwrap_err(),
            mismatch
        );
        assert_eq!(
            FitTarget::coupled_from_points(fit_frame, dyn_brp, static_grip).unwrap_err(),
            mismatch
        );
        assert_eq!(
            FitTarget::fixed_from_points(fit_frame, static_brp, dyn_grip).unwrap_err(),
            mismatch
        );
        assert_eq!(
            FitTarget::fixed_from_points(fit_frame, dyn_brp, static_grip).unwrap_err(),
            mismatch
        );

        assert!(FitTarget::coupled_from_points(fit_frame, dyn_brp, dyn_grip).is_ok());
        assert!(FitTarget::fixed_from_points(fit_frame, dyn_brp, dyn_grip).is_ok());
    }

    #[test]
    fn grip_oval_rejects_static_points_and_non_positive_axes() {
        let oval = GripOval {
            semi_minor: Mm::from_const(10.0),
            semi_major: Mm::from_const(20.0),
            major_axis_heading: Heading::new(Deg::from_const(45.0)),
        };
        let static_center = PlacedPoint::new(
            Point::new(Mm::from_const(400.0), Mm::from_const(700.0)),
            LoadState::Static,
        );
        let dyn_center = PlacedPoint::new(
            Point::new(Mm::from_const(400.0), Mm::from_const(700.0)),
            LoadState::Dynamic,
        );
        let static_pt = PlacedPoint::new(
            Point::new(Mm::from_const(405.0), Mm::from_const(705.0)),
            LoadState::Static,
        );
        let dyn_pt = PlacedPoint::new(
            Point::new(Mm::from_const(405.0), Mm::from_const(705.0)),
            LoadState::Dynamic,
        );

        let mismatch = BikeError::LoadStateMismatch {
            expected: LoadState::Dynamic,
            actual: LoadState::Static,
        };
        assert_eq!(
            oval.normalized_radius(static_center, dyn_pt).unwrap_err(),
            mismatch
        );
        assert_eq!(
            oval.normalized_radius(dyn_center, static_pt).unwrap_err(),
            mismatch
        );
        assert!(oval.normalized_radius(dyn_center, dyn_pt).is_ok());

        let bad_oval = GripOval {
            semi_minor: Mm::ZERO,
            ..oval
        };
        assert!(matches!(
            bad_oval.normalized_radius(dyn_center, dyn_pt).unwrap_err(),
            BikeError::InvalidInput(_)
        ));
        assert!(matches!(
            bad_oval
                .normalized_radius_offset(
                    Vector::new(Mm::ZERO, Mm::ZERO),
                    Vector::new(Mm::from_const(5.0), Mm::ZERO),
                )
                .unwrap_err(),
            BikeError::InvalidInput(_)
        ));
    }
}
