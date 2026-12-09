#![expect(
    missing_docs,
    clippy::missing_errors_doc,
    reason = "not yet documented"
)]

use crate::assembly::{BikeLoad, FitFrame, find_unique_feature_link, fit_frame, place_on_ground};
use crate::error::BikeError;
use crate::features::{FeatureKind, FeatureName};
use crate::geometry::{Heading, PlacedPoint, Point, Vector, World};
use crate::load_state::LoadState;
use crate::reach::{
    BrpArcReach, BrpParallelogram, FIT_OVAL_TOL, FrontTreeJoints, GripOval, RearTreeJoints,
    RevoluteJointSpec, TreeFitTopology, build_tree_configuration, compute_last_spacer_idx,
    discover_tree_topology, slide_heading_in_world, solve_bar_clamp, solve_saddle_tilt,
    spacer_stack_at, validate_dynamic_load, validate_spacer_step,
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
        PlacedPoint::new(frame.spindle().point() + self.offset(), frame.load_state())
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
        PlacedPoint::new(
            frame.spindle().point() + self.brp_offset(),
            frame.load_state(),
        )
    }

    pub fn grip_in_world(self, frame: FitFrame) -> PlacedPoint {
        PlacedPoint::new(
            frame.spindle().point() + self.grip_offset(),
            frame.load_state(),
        )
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
    pub seat_insertion: Mm,
    pub rail_offset: Mm,
    pub stem_spacers: Mm,
    pub rail_margin: (Mm, Mm),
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

/// One clamped setup paired with the signed BRP-angle miss at its configuration.
#[derive(Clone, Debug, PartialEq)]
pub struct ClampedSetup {
    /// Signed BRP-angle miss (`target_brp_angle - nearest_brp_angle`) at this setup's BB angle.
    pub angle_miss: Deg,
    /// Clamped kinematic configuration and measurements.
    pub setup: FitSetup,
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
        /// Signed BRP-angle miss (`target_brp_angle - nearest_brp_angle`) closest to zero.
        angle_miss: Deg,
        clamped_setups: Vec<ClampedSetup>,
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
    let is_full_turn = (span - 360.0).abs() <= 1e-12;
    let mut angles = Vec::new();
    let mut idx = 0_usize;
    loop {
        let candidate = min.value() + (idx as f64) * step.value();
        if candidate >= max.value() - 1e-12 {
            if !is_full_turn || angles.is_empty() {
                angles.push(Some(max));
            }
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

struct FitSweepContext<'a> {
    tree: &'a Tree<FeatureKind>,
    load: &'a BikeLoad,
    topology: &'a TreeFitTopology,
    rear: &'a RearTreeJoints,
    front: &'a FrontTreeJoints,
    goals: &'a FitGoals,
    last_spacer_idx: usize,
    target_grip_offset: Vector<World>,
}

struct SpacerSweepBase<'a> {
    ctx: &'a FitSweepContext<'a>,
    frame: FitFrame,
    placed_brp: PlacedPoint,
    base_grip: Point<World>,
    spacer_heading: Heading<World>,
    bb_spindle_height: Mm,
    ins: Mm,
    rail: Mm,
    saddle_tilt: Deg,
    bar_clamp: Deg,
    bb_angle: Option<Deg>,
}

fn build_setups_from_base(base: &SpacerSweepBase<'_>) -> Result<Vec<FitSetup>, BikeError> {
    let ctx = base.ctx;
    let rail_margin = (
        base.rail.checked_sub(ctx.rear.rail_offset.min)?,
        ctx.rear.rail_offset.max.checked_sub(base.rail)?,
    );

    let mut setups = Vec::with_capacity(ctx.last_spacer_idx + 1);
    for idx in 0..=ctx.last_spacer_idx {
        let spacers = spacer_stack_at(
            ctx.front.stem_spacers.min,
            ctx.front.stem_spacers.max,
            ctx.goals.spacer_step,
            idx,
        );
        let travel = spacers.checked_sub(ctx.front.stem_spacers.min)?;
        let placed_grip_pt = base.base_grip + Vector::along(base.spacer_heading, travel);
        let placed_grip = PlacedPoint::new(placed_grip_pt, ctx.goals.load_state);
        let placed_grip_offset = base.frame.offset_to(placed_grip)?.vector();
        let grip_error = placed_grip_offset - ctx.target_grip_offset;
        let grip_oval_r = ctx
            .goals
            .grip_oval
            .normalized_radius_offset(ctx.target_grip_offset, placed_grip_offset)?;
        let cfg = build_tree_configuration(
            ctx.topology,
            Some((base.ins, base.saddle_tilt, base.rail)),
            Some((spacers, base.bar_clamp)),
            base.bb_angle,
        )?;
        let mut joint_margins = vec![
            distance_margin(
                &ctx.rear.seat_insertion.name,
                base.ins,
                ctx.rear.seat_insertion.min,
                ctx.rear.seat_insertion.max,
            )?,
            distance_margin(
                &ctx.rear.rail_offset.name,
                base.rail,
                ctx.rear.rail_offset.min,
                ctx.rear.rail_offset.max,
            )?,
            distance_margin(
                &ctx.front.stem_spacers.name,
                spacers,
                ctx.front.stem_spacers.min,
                ctx.front.stem_spacers.max,
            )?,
        ];
        if let Some(m) = optional_angle_margin(&ctx.rear.saddle_tilt, base.saddle_tilt)? {
            joint_margins.push(m);
        }
        if let Some(m) = optional_angle_margin(&ctx.front.bar_clamp, base.bar_clamp)? {
            joint_margins.push(m);
        }
        if let (Some(bb), Some(angle)) = (&ctx.topology.bottom_bracket, base.bb_angle)
            && let Some(m) = optional_angle_margin(bb, angle)?
        {
            joint_margins.push(m);
        }

        setups.push(FitSetup {
            configuration: cfg,
            measurements: SetupMeasurements {
                joint_margins,
                seat_insertion: base.ins,
                rail_offset: base.rail,
                stem_spacers: spacers,
                rail_margin,
                bb_spindle_height: base.bb_spindle_height,
                grip_oval_r,
                grip_error,
                placed_brp: base.placed_brp,
                placed_grip,
            },
        });
    }
    Ok(setups)
}

fn evaluate_spacer_steps(
    ctx: &FitSweepContext<'_>,
    ins: Mm,
    rail: Mm,
    saddle_tilt: Deg,
    bar_clamp: Deg,
    bb_angle: Option<Deg>,
) -> Result<Vec<FitSetup>, BikeError> {
    let base_cfg = build_tree_configuration(
        ctx.topology,
        Some((ins, saddle_tilt, rail)),
        Some((ctx.front.stem_spacers.min, bar_clamp)),
        bb_angle,
    )?;
    let base_ground = place_on_ground(ctx.tree, &base_cfg, ctx.load)?;
    let frame = fit_frame(&base_ground)?;
    let placed_brp = base_ground.feature_point(&ctx.rear.brp_link, FeatureName::Brp)?;
    let base_grip = base_ground
        .feature_point(&ctx.front.hand_grip_link, FeatureName::HandGrip)?
        .point();
    let spacer_heading = slide_heading_in_world(&base_ground, &ctx.front.stem_spacers)?;
    let bb_spindle_height = frame
        .spindle()
        .point()
        .y()
        .checked_sub(base_ground.rear_tire_contact().point().y())?;

    build_setups_from_base(&SpacerSweepBase {
        ctx,
        frame,
        placed_brp,
        base_grip,
        spacer_heading,
        bb_spindle_height,
        ins,
        rail,
        saddle_tilt,
        bar_clamp,
        bb_angle,
    })
}

fn bb_spindle_is_leaf(
    tree: &Tree<FeatureKind>,
    bb: &RevoluteJointSpec,
    spindle_link: &str,
) -> bool {
    let Some(bb_joint) = tree.joints().iter().find(|j| j.name() == bb.name) else {
        return false;
    };
    let bb_child = bb_joint.child().link.as_str();
    bb_child == spindle_link && !tree.joints().iter().any(|j| j.parent().link == bb_child)
}

fn clamped_angle_miss(
    target_angle: BrpAngle,
    min_sa: BrpAngle,
    max_sa: BrpAngle,
) -> Result<Deg, BikeError> {
    let mid = (min_sa.value() + max_sa.value()) / 2.0;
    let wrapped_sa = mid + Deg::try_new(target_angle.value() - mid)?.wrapped().value();
    if wrapped_sa < min_sa.value() {
        Ok(Deg::try_new(wrapped_sa - min_sa.value())?)
    } else if wrapped_sa > max_sa.value() {
        Ok(Deg::try_new(wrapped_sa - max_sa.value())?)
    } else {
        Ok(Deg::ZERO)
    }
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
    let spindle_link = find_unique_feature_link(tree, FeatureName::BbSpindle)?;

    let bb_angles = bb_sweep_angles(topology.bottom_bracket.as_ref(), goals.eccentric_bb_step)?;
    let target_brp_offset = goals.target.brp_offset();
    let target_grip_offset = goals.target.grip_offset();
    let last_spacer_idx = compute_last_spacer_idx(
        front.stem_spacers.min,
        front.stem_spacers.max,
        goals.spacer_step,
    )?;
    let ctx = FitSweepContext {
        tree,
        load,
        topology: &topology,
        rear,
        front,
        goals,
        last_spacer_idx,
        target_grip_offset,
    };

    let mut passing_setups = Vec::new();
    let mut out_of_range_setups = Vec::new();
    let mut best_angle_miss: Option<Deg> = None;
    let mut clamped_setups = Vec::new();
    let mut best_height_miss: Option<Mm> = None;

    if let Some(bb) = &topology.bottom_bracket
        && bb_spindle_is_leaf(tree, bb, spindle_link)
        && let Some(&first_bb) = bb_angles.first()
    {
        let saddle_tilt = solve_saddle_tilt(tree, &topology, load, goals.rail_pitch, first_bb)?;
        let bar_clamp = solve_bar_clamp(tree, &topology, load, goals.bar_heading, first_bb)?;
        let base_para =
            BrpParallelogram::from_topology(tree, &topology, load, saddle_tilt, first_bb)?;
        let (ins_heading, rail_heading) = base_para.headings();

        let cfg_0 = build_tree_configuration(
            &topology,
            Some((rear.seat_insertion.min, saddle_tilt, rear.rail_offset.min)),
            Some((front.stem_spacers.min, bar_clamp)),
            first_bb,
        )?;
        let ground_0 = place_on_ground(tree, &cfg_0, load)?;
        let frame_0 = fit_frame(&ground_0)?;
        let spindle_0 = frame_0.spindle().point();
        let brp_0 = ground_0
            .feature_point(&rear.brp_link, FeatureName::Brp)?
            .point();
        let base_grip_0 = ground_0
            .feature_point(&front.hand_grip_link, FeatureName::HandGrip)?
            .point();
        let spacer_heading = slide_heading_in_world(&ground_0, &front.stem_spacers)?;

        for (bb_idx, &bb_angle) in bb_angles.iter().enumerate() {
            let ground_owned;
            let ground_bb = if bb_idx == 0 {
                &ground_0
            } else {
                let cfg_bb = build_tree_configuration(
                    &topology,
                    Some((rear.seat_insertion.min, saddle_tilt, rear.rail_offset.min)),
                    Some((front.stem_spacers.min, bar_clamp)),
                    bb_angle,
                )?;
                ground_owned = place_on_ground(tree, &cfg_bb, load)?;
                &ground_owned
            };
            let frame = fit_frame(ground_bb)?;
            let bb_spindle_height = frame
                .spindle()
                .point()
                .y()
                .checked_sub(ground_bb.rear_tire_contact().point().y())?;
            let para = base_para.translate(spindle_0 - frame.spindle().point());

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

            let (ins, rail, angle_miss) =
                if let Some((ins, rail)) = para.solve_exact(target_brp_offset) {
                    (ins, rail, None)
                } else {
                    let miss = clamped_angle_miss(goals.target.brp.brp_angle, min_sa, max_sa)?;
                    let replace =
                        best_angle_miss.is_none_or(|best| miss.value().abs() < best.value().abs());
                    if replace {
                        best_angle_miss = Some(miss);
                    }
                    let (ins_min, ins_max) = para.insertion_range();
                    let (rail_min, rail_max) = para.rail_range();
                    let (raw_ins, raw_rail) = para
                        .solve_unclamped(target_brp_offset)
                        .unwrap_or((ins_min, rail_min));
                    (
                        raw_ins.clamp(ins_min, ins_max),
                        raw_rail.clamp(rail_min, rail_max),
                        Some(miss),
                    )
                };

            let d_ins = ins.checked_sub(rear.seat_insertion.min)?;
            let d_rail = rail.checked_sub(rear.rail_offset.min)?;
            let placed_brp = PlacedPoint::new(
                brp_0 + Vector::along(ins_heading, d_ins) + Vector::along(rail_heading, d_rail),
                goals.load_state,
            );
            let setups = build_setups_from_base(&SpacerSweepBase {
                ctx: &ctx,
                frame,
                placed_brp,
                base_grip: base_grip_0,
                spacer_heading,
                bb_spindle_height,
                ins,
                rail,
                saddle_tilt,
                bar_clamp,
                bb_angle,
            })?;
            if let Some(miss) = angle_miss {
                for setup in setups {
                    clamped_setups.push(ClampedSetup {
                        angle_miss: miss,
                        setup,
                    });
                }
            } else {
                for setup in setups {
                    if setup.measurements.grip_oval_r <= 1.0 + FIT_OVAL_TOL {
                        passing_setups.push(setup);
                    } else {
                        out_of_range_setups.push(setup);
                    }
                }
            }
        }
    } else {
        for bb_angle in bb_angles {
            let saddle_tilt = solve_saddle_tilt(tree, &topology, load, goals.rail_pitch, bb_angle)?;
            let bar_clamp = solve_bar_clamp(tree, &topology, load, goals.bar_heading, bb_angle)?;
            let para =
                BrpParallelogram::from_topology(tree, &topology, load, saddle_tilt, bb_angle)?;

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

            let Some((ins, rail)) = para.solve_exact(target_brp_offset) else {
                let angle_miss = clamped_angle_miss(goals.target.brp.brp_angle, min_sa, max_sa)?;
                let replace = best_angle_miss
                    .is_none_or(|best| angle_miss.value().abs() < best.value().abs());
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
                for setup in evaluate_spacer_steps(
                    &ctx,
                    clamped_ins,
                    clamped_rail,
                    saddle_tilt,
                    bar_clamp,
                    bb_angle,
                )? {
                    clamped_setups.push(ClampedSetup { angle_miss, setup });
                }
                continue;
            };

            for setup in evaluate_spacer_steps(&ctx, ins, rail, saddle_tilt, bar_clamp, bb_angle)? {
                if setup.measurements.grip_oval_r <= 1.0 + FIT_OVAL_TOL {
                    passing_setups.push(setup);
                } else {
                    out_of_range_setups.push(setup);
                }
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
    let Some(miss) = best_height_miss else {
        return Err(BikeError::InvalidInput(
            "fit evaluated no bottom bracket positions".into(),
        ));
    };
    Ok(FitOutcome::BrpHeightOutOfRange { miss })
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

    fn test_frame_spec() -> FrameSpec {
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
            default_lower_cup: LowerCupSpec::new(LowerCupStandard::Ec44, Mm::from_const(12.0))
                .unwrap(),
            max_post_insertion: Some(Mm::from_const(290.0)),
            min_frame_insertion: Mm::ZERO,
        })
        .unwrap()
    }

    fn assemble_test_bike(bb: BottomBracketSpec) -> crate::assembly::AssembledBike {
        let frame_spec = test_frame_spec();
        assemble_bike(&BikeParts {
            frame: frame_spec,
            bottom_bracket: bb,
            lower_cup: frame_spec.chart().default_lower_cup,
            upper_headset: UpperHeadsetSpec::new(Mm::from_const(6.0), Mm::from_const(30.0))
                .unwrap(),
            fork: ForkSpec::rigid(
                Mm::from_const(490.0),
                Mm::from_const(44.0),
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
        .unwrap()
    }

    #[test]
    fn brp_height_out_of_range_reports_closest_height_miss_for_concentric_and_ebb() {
        let oval = GripOval {
            semi_minor: Mm::from_const(10.0),
            semi_major: Mm::from_const(20.0),
            major_axis_heading: Heading::new(Deg::ZERO),
        };
        let high_target = FitTarget {
            brp: BrpPosture::new(Mm::from_const(950.0), BrpAngle::try_new(74.0).unwrap()).unwrap(),
            hands: HandRelation::CoupledToBrp {
                distance: Mm::from_const(650.0),
                elevation_angle: Deg::ZERO,
            },
        };

        let conc = assemble_test_bike(BottomBracketSpec::concentric());
        let conc_para =
            BrpParallelogram::from_tree(&conc.tree, &conc.dynamic_load, Deg::from_const(5.0), None)
                .unwrap();
        let BrpArcReach::HeightOutOfRange {
            miss: expected_miss,
        } = conc_para.intersect_height(high_target.brp.height)
        else {
            panic!("expected HeightOutOfRange on concentric bike");
        };
        let conc_goals = FitGoals {
            load_state: LoadState::Dynamic,
            target: high_target,
            rail_pitch: Deg::from_const(5.0),
            bar_heading: Heading::new(Deg::ZERO),
            grip_oval: oval,
            spacer_step: Mm::from_const(5.0),
            eccentric_bb_step: None,
        };
        let FitOutcome::BrpHeightOutOfRange { miss } =
            fit(&conc.tree, &conc.dynamic_load, &conc_goals).unwrap()
        else {
            panic!("expected BrpHeightOutOfRange");
        };
        assert!((miss.value() - expected_miss.value()).abs() < 1e-12);

        // Eccentric BB with [-90, 90] and 90 deg step chooses the BB angle whose arc gets closest.
        let ebb = assemble_test_bike(
            BottomBracketSpec::eccentric(
                Mm::from_const(10.0),
                Deg::from_const(-90.0),
                Deg::from_const(90.0),
            )
            .unwrap(),
        );
        let mut expected_ebb_miss: Option<Mm> = None;
        for deg in [-90.0, 0.0, 90.0] {
            let p = BrpParallelogram::from_tree(
                &ebb.tree,
                &ebb.dynamic_load,
                Deg::from_const(5.0),
                Some(Deg::try_new(deg).unwrap()),
            )
            .unwrap();
            let BrpArcReach::HeightOutOfRange { miss: m } =
                p.intersect_height(high_target.brp.height)
            else {
                panic!("expected HeightOutOfRange at {deg} deg");
            };
            if expected_ebb_miss.is_none_or(|b| m.value().abs() < b.value().abs()) {
                expected_ebb_miss = Some(m);
            }
        }
        let ebb_goals = FitGoals {
            eccentric_bb_step: Some(Deg::from_const(90.0)),
            ..conc_goals
        };
        let FitOutcome::BrpHeightOutOfRange { miss: got_ebb_miss } =
            fit(&ebb.tree, &ebb.dynamic_load, &ebb_goals).unwrap()
        else {
            panic!("expected BrpHeightOutOfRange on eccentric bike");
        };
        assert!((got_ebb_miss.value() - expected_ebb_miss.unwrap().value()).abs() < 1e-12);
    }

    #[test]
    fn rear_limit_pairs_each_clamped_setup_with_its_own_miss_and_reports_margins() {
        let ebb = assemble_test_bike(
            BottomBracketSpec::eccentric(
                Mm::from_const(10.0),
                Deg::from_const(0.0),
                Deg::from_const(180.0),
            )
            .unwrap(),
        );
        // Place BRP target inside reachable height for both 0 deg and 180 deg, but steeper than
        // both BRP parallelograms so every BB angle hits RearLimit with distinct angle misses.
        let para_0 = BrpParallelogram::from_tree(
            &ebb.tree,
            &ebb.dynamic_load,
            Deg::from_const(5.0),
            Some(Deg::from_const(0.0)),
        )
        .unwrap();
        let para_180 = BrpParallelogram::from_tree(
            &ebb.tree,
            &ebb.dynamic_load,
            Deg::from_const(5.0),
            Some(Deg::from_const(180.0)),
        )
        .unwrap();
        let target_height = Mm::from_const(740.0);
        let BrpArcReach::InRange {
            max_brp_angle: max0,
            ..
        } = para_0.intersect_height(target_height)
        else {
            panic!("expected 0 deg in height range");
        };
        let BrpArcReach::InRange {
            max_brp_angle: max180,
            ..
        } = para_180.intersect_height(target_height)
        else {
            panic!("expected 180 deg in height range");
        };
        let steeper_max = if max0.value() >= max180.value() {
            max0
        } else {
            max180
        };
        let target_brp =
            BrpPosture::new(target_height, steeper_max.shift(Deg::from_const(2.0))).unwrap();
        let target = FitTarget {
            brp: target_brp,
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
            grip_oval: GripOval {
                semi_minor: Mm::from_const(15.0),
                semi_major: Mm::from_const(25.0),
                major_axis_heading: Heading::new(Deg::ZERO),
            },
            spacer_step: Mm::from_const(10.0),
            eccentric_bb_step: Some(Deg::from_const(180.0)),
        };

        let FitOutcome::RearLimit {
            angle_miss,
            clamped_setups,
        } = fit(&ebb.tree, &ebb.dynamic_load, &goals).unwrap()
        else {
            panic!("expected RearLimit");
        };

        // Two BB angles * 4 spacer steps (0, 10, 20, 30 mm) = 8 clamped setups.
        assert_eq!(clamped_setups.len(), 8);
        let min_per_setup_miss = clamped_setups
            .iter()
            .map(|c| c.angle_miss.value().abs())
            .fold(f64::INFINITY, f64::min);
        assert!((angle_miss.value().abs() - min_per_setup_miss).abs() < 1e-12);
        let distinct_misses: Vec<f64> = clamped_setups
            .iter()
            .map(|c| c.angle_miss.value())
            .collect();
        assert!(
            distinct_misses
                .iter()
                .any(|m| (*m - distinct_misses[0]).abs() > 0.1),
            "expected distinct per-BB-angle misses, got {distinct_misses:?}"
        );

        // Verify numerical margins and physical fields on a setup from a tree with renamed joints.
        let renamed_joints: Vec<kinematics::Joint> = ebb
            .tree
            .joints()
            .iter()
            .map(|joint| {
                let renamed = format!("custom_{}", joint.name());
                match joint.role() {
                    Some(kinematics::JointRole::Passive) => kinematics::Joint::passive(
                        renamed,
                        joint.parent().clone(),
                        joint.child().clone(),
                        joint.motion(),
                    )
                    .unwrap(),
                    _ => kinematics::Joint::new(
                        renamed,
                        joint.parent().clone(),
                        joint.child().clone(),
                        joint.motion(),
                    )
                    .unwrap(),
                }
            })
            .collect();
        let renamed_tree =
            kinematics::build_tree(ebb.tree.links().to_vec(), renamed_joints).unwrap();
        let FitOutcome::RearLimit {
            clamped_setups: renamed_setups,
            ..
        } = fit(&renamed_tree, &ebb.dynamic_load, &goals).unwrap()
        else {
            panic!("expected RearLimit on renamed tree");
        };
        let sample = &renamed_setups[1].setup;
        let m = &sample.measurements;
        assert_eq!(m.stem_spacers, Mm::from_const(10.0));
        assert_eq!(
            m.distance_margin("custom_stem_spacers").unwrap(),
            (Mm::from_const(10.0), Mm::from_const(20.0))
        );
        assert_eq!(
            m.distance_margin("custom_rail_offset").unwrap(),
            m.rail_margin
        );
        let (to_min, to_max) = m.angle_margin("custom_bottom_bracket").unwrap();
        assert_eq!(to_min.checked_add(to_max).unwrap(), Deg::from_const(180.0));
        assert!(
            m.joint_margins
                .iter()
                .any(|jm| jm.joint_name() == "custom_seat_insertion")
        );
    }

    #[test]
    fn full_turn_bb_sweep_omits_duplicate_endpoint_and_keeps_partial_endpoints() {
        let full_turn = RevoluteJointSpec {
            name: "bottom_bracket".into(),
            limits: Some((Deg::from_const(-180.0), Deg::from_const(180.0))),
        };
        let angles_30 = bb_sweep_angles(Some(&full_turn), Some(Deg::from_const(30.0))).unwrap();
        assert_eq!(angles_30.len(), 12);
        assert_eq!(angles_30[0], Some(Deg::from_const(-180.0)));
        assert_eq!(angles_30[11], Some(Deg::from_const(150.0)));

        let partial = RevoluteJointSpec {
            name: "bottom_bracket".into(),
            limits: Some((Deg::from_const(-30.0), Deg::from_const(120.0))),
        };
        let partial_angles = bb_sweep_angles(Some(&partial), Some(Deg::from_const(30.0))).unwrap();
        assert_eq!(
            partial_angles,
            vec![
                Some(Deg::from_const(-30.0)),
                Some(Deg::ZERO),
                Some(Deg::from_const(30.0)),
                Some(Deg::from_const(60.0)),
                Some(Deg::from_const(90.0)),
                Some(Deg::from_const(120.0)),
            ]
        );
    }

    #[test]
    fn hoisted_ebb_fit_matches_direct_placement_at_every_step() {
        let ebb = assemble_test_bike(
            BottomBracketSpec::eccentric(
                Mm::from_const(4.0),
                Deg::from_const(-180.0),
                Deg::from_const(180.0),
            )
            .unwrap(),
        );
        let base_para = BrpParallelogram::from_tree(
            &ebb.tree,
            &ebb.dynamic_load,
            Deg::from_const(5.0),
            Some(Deg::ZERO),
        )
        .unwrap();
        let corners = base_para.corners();
        let center_brp = (corners[0] + corners[1] + corners[2] + corners[3]).scale(0.25);
        let brp_posture = BrpPosture::new(
            center_brp.norm(),
            BrpAngle::from_ccw_heading(center_brp.heading().unwrap().deg()),
        )
        .unwrap();

        let cockpit = crate::reach::CockpitReach::from_trees(
            std::slice::from_ref(&ebb.tree),
            &ebb.dynamic_load,
            Heading::new(Deg::ZERO),
            Some(Deg::ZERO),
            Mm::from_const(10.0),
            GripOval {
                semi_minor: Mm::from_const(40.0),
                semi_major: Mm::from_const(50.0),
                major_axis_heading: Heading::new(Deg::ZERO),
            },
        )
        .unwrap();
        let (_, g0, g1) = cockpit.stem_segments()[0];
        let grip = (g0 + g1).scale(0.5);
        let delta = grip - center_brp;
        let goals = FitGoals {
            load_state: LoadState::Dynamic,
            target: FitTarget {
                brp: brp_posture,
                hands: HandRelation::CoupledToBrp {
                    distance: delta.norm(),
                    elevation_angle: delta.heading().unwrap().deg(),
                },
            },
            rail_pitch: Deg::from_const(5.0),
            bar_heading: Heading::new(Deg::ZERO),
            grip_oval: GripOval {
                semi_minor: Mm::from_const(40.0),
                semi_major: Mm::from_const(50.0),
                major_axis_heading: Heading::new(Deg::ZERO),
            },
            spacer_step: Mm::from_const(15.0),
            eccentric_bb_step: Some(Deg::from_const(90.0)),
        };

        let setups = match fit(&ebb.tree, &ebb.dynamic_load, &goals).unwrap() {
            FitOutcome::Reachable { setups } | FitOutcome::HandsOutOfRange { setups } => setups,
            other => panic!("expected exact BRP reach on hoisted EBB test, got {other:?}"),
        };
        // Full 360 at 90 deg -> 4 unique BB angles (-180, -90, 0, 90), no +180 duplicate.
        let mut unique_bb = Vec::new();
        for s in &setups {
            let kinematics::JointValue::Angle(a) = s.configuration.get("bottom_bracket").unwrap()
            else {
                panic!("missing bottom_bracket");
            };
            if !unique_bb.contains(&a) {
                unique_bb.push(a);
            }
            let direct = place_on_ground(&ebb.tree, &s.configuration, &ebb.dynamic_load).unwrap();
            let direct_frame = fit_frame(&direct).unwrap();
            let direct_brp = direct.feature_point("saddle", FeatureName::Brp).unwrap();
            let direct_grip = direct
                .feature_point("handlebar", FeatureName::HandGrip)
                .unwrap();
            assert!(
                direct_brp
                    .point()
                    .distance_to(s.measurements.placed_brp.point())
                    .value()
                    < 1e-10
            );
            assert!(
                direct_grip
                    .point()
                    .distance_to(s.measurements.placed_grip.point())
                    .value()
                    < 1e-10
            );
            let direct_h = direct_frame
                .spindle()
                .point()
                .y()
                .checked_sub(direct.rear_tire_contact().point().y())
                .unwrap();
            assert!((direct_h.value() - s.measurements.bb_spindle_height.value()).abs() < 1e-10);
        }
        assert_eq!(unique_bb.len(), 4);
    }
}
