//! Spindle-relative dynamic fit targets and rear-before-front inverse kinematics.
//!
//! Rear frameset fitting ([`fit_rear`]) runs independently of front cockpit
//! expansion ([`sweep_cockpit`], [`fit_cockpit`], [`fit`]) so callers can solve
//! rear geometry once per frameset before sweeping stems and spacers. Under
//! [`HandRelation::CoupledToBrp`], the effective hand target anchors to each
//! setup's placed BRP rather than the unclamped target, so clamped `RearLimit`
//! setups measure `grip_error` relative to where the saddle actually sits.
//!
//! Layer 2 computes geometric reach and raw `grip_error` without acceptance
//! ovals or ranking; elliptical hand tolerances (`GripOval`) and
//! `HandsOutOfRange` classification live in Layer 3 (`analysis`).

#![expect(
    missing_docs,
    clippy::missing_errors_doc,
    reason = "not yet documented"
)]

use crate::assembly::{
    BikeLoad, FitFrame, feature_frame_name, find_unique_feature_link, fit_frame, place_on_ground,
};
use crate::error::BikeError;
use crate::features::{FeatureKind, FeatureName};
use crate::geometry::{Heading, PartLocal, PlacedPoint, Point, Pose, Transform, Vector, World};
use crate::load_state::LoadState;
use crate::parts::{
    HandlebarSpec, StemSpec, UpperHeadsetSpec, handlebar_feature_poses, stem_feature_poses,
    upper_headset_feature_poses,
};
use crate::reach::{
    BrpArcReach, BrpParallelogram, RearTreeJoints, RevoluteJointSpec, TreeFitTopology,
    build_tree_configuration, compute_last_spacer_idx, discover_tree_topology,
    slide_heading_in_world, solve_bar_clamp, solve_saddle_tilt, spacer_stack_at, validate_bb_angle,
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

/// Rear-frameset physical goals and EBB search step supplied to [`fit_rear`].
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct RearFitGoals {
    pub load_state: LoadState,
    pub target_brp: BrpPosture,
    pub rail_pitch: Deg,
    pub eccentric_bb_step: Option<Deg>,
}

/// Dynamic frameset anchor captured by [`fit_rear`] for [`sweep_cockpit`].
#[derive(Copy, Clone, Debug, PartialEq)]
struct CockpitMount {
    spindle: Point<World>,
    head_tube_top: Pose<World>,
}

/// One solved rear-frameset step returned by [`fit_rear`].
#[derive(Clone, Debug, PartialEq)]
pub struct RearFitStep {
    pub bb_angle: Option<Deg>,
    pub seat_insertion: Mm,
    pub saddle_tilt: Deg,
    pub rail_offset: Mm,
    pub rail_margin: (Mm, Mm),
    pub insertion_margin: (Mm, Mm),
    pub bb_margin: Option<(Deg, Deg)>,
    pub bb_spindle_height: Mm,
    pub placed_brp: PlacedPoint,
    pub placed_brp_offset: Vector<World>,
    pub min_brp_angle: BrpAngle,
    pub max_brp_angle: BrpAngle,
    pub configuration: Configuration,
    cockpit_mount: Option<CockpitMount>,
}

/// Front-cockpit part specifications swept on top of a solved [`RearFitStep`].
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct CockpitParts {
    /// Upper headset cup seated on the frame's head tube top.
    pub upper_headset: UpperHeadsetSpec,
    /// Stem clamped to the steerer above the spacer stack.
    pub stem: StemSpec,
    /// Handlebar clamped in the stem and rotated to the target bar heading.
    pub handlebar: HandlebarSpec,
}

/// One discrete spacer setting and its dynamic grip error produced by [`sweep_cockpit`].
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct CockpitSpacerStep {
    /// Spacer stack beneath the stem in millimeters.
    pub stem_spacers: Mm,
    /// Distance margin `(to_min, to_max)` within `[0, max_spacers]`.
    pub spacer_margin: (Mm, Mm),
    /// Dynamic `placed_grip_offset - target_grip_offset` vector.
    pub grip_error: Vector<World>,
}

/// Zero-allocation linear spacer sweep for one front cockpit on a placed [`RearFitStep`].
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct CockpitSweep {
    base_grip_error: Vector<World>,
    spacer_heading: Heading<World>,
    max_spacers: Mm,
    spacer_step: Mm,
    count: usize,
}

impl CockpitSweep {
    /// Returns the number of discrete spacer settings in this sweep.
    #[must_use]
    pub const fn len(&self) -> usize {
        self.count
    }

    /// Returns `true` when the sweep contains no spacer settings.
    #[must_use]
    pub const fn is_empty(&self) -> bool {
        self.count == 0
    }

    /// Evaluates the spacer setting at `index`, or returns `None` if `index >= self.len()`.
    #[must_use]
    pub fn get(&self, index: usize) -> Option<CockpitSpacerStep> {
        if index >= self.count {
            return None;
        }
        let stem_spacers = spacer_stack_at(Mm::ZERO, self.max_spacers, self.spacer_step, index);
        let to_max = self.max_spacers.checked_sub(stem_spacers).ok()?;
        let grip_error = self.base_grip_error + Vector::along(self.spacer_heading, stem_spacers);
        Some(CockpitSpacerStep {
            stem_spacers,
            spacer_margin: (stem_spacers, to_max),
            grip_error,
        })
    }

    /// Returns an iterator over every discrete [`CockpitSpacerStep`] in ascending spacer order.
    pub fn iter(&self) -> CockpitSweepIter {
        CockpitSweepIter {
            sweep: *self,
            index: 0,
        }
    }
}

/// Iterator over [`CockpitSpacerStep`] values in a [`CockpitSweep`].
#[derive(Copy, Clone, Debug)]
pub struct CockpitSweepIter {
    sweep: CockpitSweep,
    index: usize,
}

impl Iterator for CockpitSweepIter {
    type Item = CockpitSpacerStep;

    fn next(&mut self) -> Option<Self::Item> {
        let step = self.sweep.get(self.index)?;
        self.index += 1;
        Some(step)
    }

    fn size_hint(&self) -> (usize, Option<usize>) {
        let remaining = self.sweep.count.saturating_sub(self.index);
        (remaining, Some(remaining))
    }
}

impl ExactSizeIterator for CockpitSweepIter {}

/// Minimal rear and bottom-bracket joint settings consumed by [`fit_cockpit`].
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct RearJointSettings {
    pub seat_insertion: Mm,
    pub saddle_tilt: Deg,
    pub rail_offset: Mm,
    pub bb_angle: Option<Deg>,
}

impl RearFitStep {
    /// Extracts the joint settings consumed by [`fit_cockpit`].
    pub const fn joint_settings(&self) -> RearJointSettings {
        RearJointSettings {
            seat_insertion: self.seat_insertion,
            saddle_tilt: self.saddle_tilt,
            rail_offset: self.rail_offset,
            bb_angle: self.bb_angle,
        }
    }
}

/// One clamped rear step paired with the signed BRP-angle miss at its configuration.
#[derive(Clone, Debug, PartialEq)]
pub struct ClampedRearStep {
    /// Signed BRP-angle miss (`target_brp_angle - nearest_brp_angle`) at this step's BB angle.
    pub angle_miss: Deg,
    /// Clamped rear configuration and measurements.
    pub step: RearFitStep,
}

/// Outcome of fitting the rear frameset of one kinematic tree to [`RearFitGoals`].
#[derive(Clone, Debug, PartialEq)]
pub enum RearFitOutcome {
    Reachable {
        steps: Vec<RearFitStep>,
    },
    BrpHeightOutOfRange {
        miss: Mm,
        best_bb_angle: Option<Deg>,
    },
    RearLimit {
        /// Signed BRP-angle miss (`target_brp_angle - nearest_brp_angle`) closest to zero.
        angle_miss: Deg,
        clamped_steps: Vec<ClampedRearStep>,
    },
}

/// Complete physical goals and discrete search steps supplied to [`fit`].
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct FitGoals {
    pub load_state: LoadState,
    pub target: FitTarget,
    pub rail_pitch: Deg,
    pub bar_heading: Heading<World>,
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

/// Physical measurements reported for every setup returned by [`fit`] and [`fit_cockpit`].
#[derive(Clone, Debug, PartialEq)]
pub struct SetupMeasurements {
    pub joint_margins: Vec<JointMargin>,
    pub seat_insertion: Mm,
    pub rail_offset: Mm,
    pub stem_spacers: Mm,
    pub rail_margin: (Mm, Mm),
    pub bb_spindle_height: Mm,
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

/// One complete configuration and its physical measurements returned by [`fit`] and [`fit_cockpit`].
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
        best_bb_angle: Option<Deg>,
    },
    RearLimit {
        /// Signed BRP-angle miss (`target_brp_angle - nearest_brp_angle`) closest to zero.
        angle_miss: Deg,
        clamped_setups: Vec<ClampedSetup>,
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

struct RearStepInputs<'a> {
    topology: &'a TreeFitTopology,
    rear: &'a RearTreeJoints,
    frame: FitFrame,
    head_tube_top: Option<Pose<World>>,
    bb_spindle_height: Mm,
    placed_brp: PlacedPoint,
    ins: Mm,
    rail: Mm,
    saddle_tilt: Deg,
    bb_angle: Option<Deg>,
    min_brp_angle: BrpAngle,
    max_brp_angle: BrpAngle,
}

fn find_upper_headset_mount_link(tree: &Tree<FeatureKind>) -> Option<&str> {
    let link_name = find_unique_feature_link(tree, FeatureName::HeadTubeTop).ok()?;
    let frame = tree
        .link(link_name)?
        .frame(feature_frame_name(FeatureName::HeadTubeTop))?;
    matches!(frame.data(), FeatureKind::UpperHeadset).then_some(link_name)
}

fn build_rear_step(inputs: RearStepInputs<'_>) -> Result<RearFitStep, BikeError> {
    let rear = inputs.rear;
    let rail_margin = (
        inputs.rail.checked_sub(rear.rail_offset.min)?,
        rear.rail_offset.max.checked_sub(inputs.rail)?,
    );
    let insertion_margin = (
        inputs.ins.checked_sub(rear.seat_insertion.min)?,
        rear.seat_insertion.max.checked_sub(inputs.ins)?,
    );
    let bb_margin = match (&inputs.topology.bottom_bracket, inputs.bb_angle) {
        (Some(bb), Some(angle)) => bb
            .limits
            .map(|(min, max)| {
                Ok::<_, BikeError>((angle.checked_sub(min)?, max.checked_sub(angle)?))
            })
            .transpose()?,
        _ => None,
    };
    let placed_brp_offset = inputs.frame.offset_to(inputs.placed_brp)?.vector();
    let configuration = build_tree_configuration(
        inputs.topology,
        Some((inputs.ins, inputs.saddle_tilt, inputs.rail)),
        None,
        inputs.bb_angle,
    )?;
    let cockpit_mount = inputs.head_tube_top.map(|head_tube_top| CockpitMount {
        spindle: inputs.frame.spindle().point(),
        head_tube_top,
    });

    Ok(RearFitStep {
        bb_angle: inputs.bb_angle,
        seat_insertion: inputs.ins,
        saddle_tilt: inputs.saddle_tilt,
        rail_offset: inputs.rail,
        rail_margin,
        insertion_margin,
        bb_margin,
        bb_spindle_height: inputs.bb_spindle_height,
        placed_brp: inputs.placed_brp,
        placed_brp_offset,
        min_brp_angle: inputs.min_brp_angle,
        max_brp_angle: inputs.max_brp_angle,
        configuration,
        cockpit_mount,
    })
}

fn bb_spindle_is_leaf_rear(
    tree: &Tree<FeatureKind>,
    bb: &RevoluteJointSpec,
    spindle_link: &str,
    rear: &RearTreeJoints,
    topology: &TreeFitTopology,
) -> bool {
    let Some(bb_joint) = tree.joints().iter().find(|j| j.name() == bb.name) else {
        return false;
    };
    let bb_child = bb_joint.child().link.as_str();
    let Some(bb_link) = tree.link(bb_child) else {
        return false;
    };
    bb_child == spindle_link
        && bb_child != rear.brp_link
        && bb_child != rear.saddle_rails_link
        && topology
            .front
            .as_ref()
            .is_none_or(|front| bb_child != front.hand_grip_link)
        && bb_link
            .frame(feature_frame_name(FeatureName::RearAxle))
            .is_none()
        && bb_link
            .frame(feature_frame_name(FeatureName::FrontAxle))
            .is_none()
        && !tree.joints().iter().any(|j| j.parent().link == bb_child)
}

#[derive(Default)]
struct RearFitAccumulator {
    exact_steps: Vec<RearFitStep>,
    best_angle_miss: Option<Deg>,
    clamped_steps: Vec<ClampedRearStep>,
    best_height_miss: Option<(Mm, Option<Deg>)>,
}

impl RearFitAccumulator {
    fn record_bb_step(
        &mut self,
        para: BrpParallelogram,
        target_brp: BrpPosture,
        target_brp_offset: Vector<World>,
        bb_angle: Option<Deg>,
        build_step: impl FnOnce(Mm, Mm, BrpAngle, BrpAngle) -> Result<RearFitStep, BikeError>,
    ) -> Result<(), BikeError> {
        let (min_sa, max_sa) = match para.intersect_height(target_brp.height) {
            BrpArcReach::HeightOutOfRange { miss } => {
                if self
                    .best_height_miss
                    .is_none_or(|(best, _)| miss.value().abs() < best.value().abs())
                {
                    self.best_height_miss = Some((miss, bb_angle));
                }
                return Ok(());
            }
            BrpArcReach::InRange {
                min_brp_angle,
                max_brp_angle,
            } => (min_brp_angle, max_brp_angle),
        };

        if let Some((ins, rail)) = para.solve_exact(target_brp_offset) {
            self.exact_steps
                .push(build_step(ins, rail, min_sa, max_sa)?);
            return Ok(());
        }

        let angle_miss = clamped_angle_miss(target_brp.brp_angle, min_sa, max_sa)?;
        if self
            .best_angle_miss
            .is_none_or(|best| angle_miss.value().abs() < best.value().abs())
        {
            self.best_angle_miss = Some(angle_miss);
        }
        let (ins_min, ins_max) = para.insertion_range();
        let (rail_min, rail_max) = para.rail_range();
        let (raw_ins, raw_rail) = para
            .solve_unclamped(target_brp_offset)
            .unwrap_or((ins_min, rail_min));
        let clamped_ins = raw_ins.clamp(ins_min, ins_max);
        let clamped_rail = raw_rail.clamp(rail_min, rail_max);
        let step = build_step(clamped_ins, clamped_rail, min_sa, max_sa)?;
        self.clamped_steps
            .push(ClampedRearStep { angle_miss, step });
        Ok(())
    }

    fn into_outcome(self) -> Result<RearFitOutcome, BikeError> {
        if !self.exact_steps.is_empty() {
            return Ok(RearFitOutcome::Reachable {
                steps: self.exact_steps,
            });
        }
        if let Some(angle_miss) = self.best_angle_miss {
            return Ok(RearFitOutcome::RearLimit {
                angle_miss,
                clamped_steps: self.clamped_steps,
            });
        }
        let Some((miss, best_bb_angle)) = self.best_height_miss else {
            return Err(BikeError::InvalidInput(
                "fit_rear evaluated no bottom bracket positions".into(),
            ));
        };
        Ok(RearFitOutcome::BrpHeightOutOfRange {
            miss,
            best_bb_angle,
        })
    }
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

/// Evaluates rear frameset BRP reachability on `tree` under `load` against `goals`.
///
/// Works directly on either a rear-only frameset tree (from [`crate::assemble_rear_frameset`])
/// or a full bicycle tree (from [`crate::assemble_bike`]), sweeping any eccentric bottom
/// bracket across `goals.eccentric_bb_step`.
pub fn fit_rear(
    tree: &Tree<FeatureKind>,
    load: &BikeLoad,
    goals: &RearFitGoals,
) -> Result<RearFitOutcome, BikeError> {
    if goals.load_state != LoadState::Dynamic {
        return Err(BikeError::LoadStateMismatch {
            expected: LoadState::Dynamic,
            actual: goals.load_state,
        });
    }
    validate_dynamic_load(load)?;
    if goals.target_brp.height <= Mm::ZERO {
        return Err(BikeError::InvalidInput(format!(
            "BRP height must be positive, got {}",
            goals.target_brp.height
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
    let spindle_link = find_unique_feature_link(tree, FeatureName::BbSpindle)?;
    let head_tube_top_link = find_upper_headset_mount_link(tree);

    let bb_angles = bb_sweep_angles(topology.bottom_bracket.as_ref(), goals.eccentric_bb_step)?;
    let target_brp_offset = goals.target_brp.offset();

    let mut acc = RearFitAccumulator::default();

    if let Some(bb) = &topology.bottom_bracket
        && bb_spindle_is_leaf_rear(tree, bb, spindle_link, rear, &topology)
        && let Some(&first_bb) = bb_angles.first()
    {
        let saddle_tilt = solve_saddle_tilt(tree, &topology, load, goals.rail_pitch, first_bb)?;
        let base_para =
            BrpParallelogram::from_topology(tree, &topology, load, saddle_tilt, first_bb)?;
        let (ins_heading, rail_heading) = base_para.headings();

        let cfg_0 = build_tree_configuration(
            &topology,
            Some((rear.seat_insertion.min, saddle_tilt, rear.rail_offset.min)),
            None,
            first_bb,
        )?;
        let ground_0 = place_on_ground(tree, &cfg_0, load)?;
        let frame_0 = fit_frame(&ground_0)?;
        let spindle_0 = frame_0.spindle().point();
        let brp_0 = ground_0
            .feature_point(&rear.brp_link, FeatureName::Brp)?
            .point();

        for (bb_idx, &bb_angle) in bb_angles.iter().enumerate() {
            let ground_owned;
            let ground_bb = if bb_idx == 0 {
                &ground_0
            } else {
                let cfg_bb = build_tree_configuration(
                    &topology,
                    Some((rear.seat_insertion.min, saddle_tilt, rear.rail_offset.min)),
                    None,
                    bb_angle,
                )?;
                ground_owned = place_on_ground(tree, &cfg_bb, load)?;
                &ground_owned
            };
            let frame = fit_frame(ground_bb)?;
            let head_tube_top = head_tube_top_link
                .and_then(|link| ground_bb.feature_pose(link, FeatureName::HeadTubeTop).ok());
            let bb_spindle_height = frame
                .spindle()
                .point()
                .y()
                .checked_sub(ground_bb.rear_tire_contact().point().y())?;
            let para = base_para.translate(spindle_0 - frame.spindle().point());

            acc.record_bb_step(
                para,
                goals.target_brp,
                target_brp_offset,
                bb_angle,
                |ins, rail, min_brp_angle, max_brp_angle| {
                    let d_ins = ins.checked_sub(rear.seat_insertion.min)?;
                    let d_rail = rail.checked_sub(rear.rail_offset.min)?;
                    let placed_brp = PlacedPoint::new(
                        brp_0
                            + Vector::along(ins_heading, d_ins)
                            + Vector::along(rail_heading, d_rail),
                        goals.load_state,
                    );
                    build_rear_step(RearStepInputs {
                        topology: &topology,
                        rear,
                        frame,
                        head_tube_top,
                        bb_spindle_height,
                        placed_brp,
                        ins,
                        rail,
                        saddle_tilt,
                        bb_angle,
                        min_brp_angle,
                        max_brp_angle,
                    })
                },
            )?;
        }
    } else {
        for bb_angle in bb_angles {
            let saddle_tilt = solve_saddle_tilt(tree, &topology, load, goals.rail_pitch, bb_angle)?;
            let para =
                BrpParallelogram::from_topology(tree, &topology, load, saddle_tilt, bb_angle)?;

            acc.record_bb_step(
                para,
                goals.target_brp,
                target_brp_offset,
                bb_angle,
                |ins, rail, min_brp_angle, max_brp_angle| {
                    let cfg = build_tree_configuration(
                        &topology,
                        Some((ins, saddle_tilt, rail)),
                        None,
                        bb_angle,
                    )?;
                    let ground = place_on_ground(tree, &cfg, load)?;
                    let frame = fit_frame(&ground)?;
                    let head_tube_top = head_tube_top_link
                        .and_then(|link| ground.feature_pose(link, FeatureName::HeadTubeTop).ok());
                    let placed_brp = ground.feature_point(&rear.brp_link, FeatureName::Brp)?;
                    let bb_spindle_height = frame
                        .spindle()
                        .point()
                        .y()
                        .checked_sub(ground.rear_tire_contact().point().y())?;
                    build_rear_step(RearStepInputs {
                        topology: &topology,
                        rear,
                        frame,
                        head_tube_top,
                        bb_spindle_height,
                        placed_brp,
                        ins,
                        rail,
                        saddle_tilt,
                        bb_angle,
                        min_brp_angle,
                        max_brp_angle,
                    })
                },
            )?;
        }
    }

    acc.into_outcome()
}

/// Sweeps discrete front-cockpit spacer steps directly from an already-placed
/// [`RearFitStep`] without rebuilding a full bicycle kinematic tree.
///
/// Composes the canonical `upper_headset`, `stem`, and `handlebar` feature poses
/// onto the dynamic `HeadTubeTop` pose recorded in `rear`, producing the exact
/// same grip positions and spacer discretization as [`crate::assemble_bike`]
/// followed by [`fit_cockpit`].
///
/// Under [`HandRelation::CoupledToBrp`], the effective target grip is anchored
/// to `rear.placed_brp_offset`, so clamped `RearLimit` steps measure hand error
/// relative to where the saddle actually sits.
///
/// # Errors
///
/// Returns [`BikeError::InvalidInput`] if `max_spacers` is negative,
/// `spacer_step` is not positive or exceeds the discrete step cap, a coupled
/// hand distance is negative, or `rear` came from a tree without a unique
/// `UpperHeadset`-typed `HeadTubeTop` feature.
pub fn sweep_cockpit(
    rear: &RearFitStep,
    cockpit: &CockpitParts,
    max_spacers: Mm,
    hands: HandRelation,
    bar_heading: Heading<World>,
    spacer_step: Mm,
) -> Result<CockpitSweep, BikeError> {
    validate_spacer_step(spacer_step)?;
    if let HandRelation::CoupledToBrp { distance, .. } = hands
        && distance < Mm::ZERO
    {
        return Err(BikeError::InvalidInput(format!(
            "coupled hand distance must be non-negative, got {distance}"
        )));
    }
    let Some(mount) = rear.cockpit_mount else {
        return Err(BikeError::InvalidInput(
            "rear fit step is missing a HeadTubeTop upper-headset mount".into(),
        ));
    };

    let (uh_seat, uh_top) = upper_headset_feature_poses(&cockpit.upper_headset, max_spacers)?;
    let (stem_bottom, stem_bar_clamp) = stem_feature_poses(&cockpit.stem);
    let (bar_clamp_local, hand_grip_local) = handlebar_feature_poses(&cockpit.handlebar);

    let last_spacer_idx = compute_last_spacer_idx(Mm::ZERO, max_spacers, spacer_step)?;

    // Mirror kinematics::place along frame.HeadTubeTop -> upper_headset -> stem -> handlebar
    // at zero spacers so the spacer sweep starts at the exact assembled base grip.
    let uh_in_world = Transform::<PartLocal, PartLocal>::from_origin_pose(uh_seat)
        .inverse()
        .compose(Transform::<PartLocal, World>::from_origin_pose(
            mount.head_tube_top,
        ));
    let uh_top_world = uh_in_world.apply_pose(uh_top);
    let spacer_heading = uh_top_world.heading();

    let stem_in_world_0 = Transform::<PartLocal, PartLocal>::from_origin_pose(stem_bottom)
        .inverse()
        .compose(Transform::<PartLocal, World>::from_origin_pose(
            uh_top_world,
        ));
    let bar_clamp_world_0 = stem_in_world_0.apply_pose(stem_bar_clamp);

    let bar_clamp_inv =
        Transform::<PartLocal, PartLocal>::from_origin_pose(bar_clamp_local).inverse();
    let bar_clamp_world_tf = Transform::<PartLocal, World>::from_origin_pose(bar_clamp_world_0);
    let probe_grip_heading = bar_clamp_inv
        .compose(bar_clamp_world_tf)
        .apply_pose(hand_grip_local)
        .heading();
    let clamp_rotation = (bar_heading - probe_grip_heading).wrapped();
    let moved_clamp = Pose::<PartLocal>::at_origin().turn(clamp_rotation);
    let bar_in_world = bar_clamp_inv
        .compose(Transform::from_origin_pose(moved_clamp))
        .compose(bar_clamp_world_tf);
    let base_grip = bar_in_world.apply_pose(hand_grip_local).origin();

    let target_grip_offset = match hands {
        HandRelation::CoupledToBrp {
            distance,
            elevation_angle,
        } => rear.placed_brp_offset + Vector::along(Heading::new(elevation_angle), distance),
        HandRelation::FixedHands { grip_offset } => grip_offset,
    };
    let base_grip_offset = base_grip - mount.spindle;
    let base_grip_error = base_grip_offset - target_grip_offset;

    Ok(CockpitSweep {
        base_grip_error,
        spacer_heading,
        max_spacers,
        spacer_step,
        count: last_spacer_idx + 1,
    })
}

/// Expands discrete front cockpit spacer steps on a full bicycle `tree` for
/// pre-solved [`RearJointSettings`] without re-solving [`BrpParallelogram`].
///
/// Under [`HandRelation::CoupledToBrp`], the effective target grip is anchored
/// to the placed BRP computed directly from `tree` and `rear`, so clamped
/// `RearLimit` setups measure hand error relative to where the saddle actually sits.
pub fn fit_cockpit(
    tree: &Tree<FeatureKind>,
    load: &BikeLoad,
    rear: RearJointSettings,
    hands: HandRelation,
    bar_heading: Heading<World>,
    spacer_step: Mm,
) -> Result<Vec<FitSetup>, BikeError> {
    validate_dynamic_load(load)?;
    validate_spacer_step(spacer_step)?;
    if let HandRelation::CoupledToBrp { distance, .. } = hands
        && distance < Mm::ZERO
    {
        return Err(BikeError::InvalidInput(format!(
            "coupled hand distance must be non-negative, got {distance}"
        )));
    }

    let topology = discover_tree_topology(tree)?;
    let rear_joints = topology.rear.as_ref().ok_or_else(|| {
        BikeError::InvalidInput("tree is missing rear saddle/seatpost fit joints".into())
    })?;
    let front = topology.front.as_ref().ok_or_else(|| {
        BikeError::InvalidInput("tree is missing front cockpit fit joints".into())
    })?;
    let checked_bb = validate_bb_angle(topology.bottom_bracket.as_ref(), rear.bb_angle)?;

    let bar_clamp = solve_bar_clamp(tree, &topology, load, bar_heading, checked_bb)?;
    let last_spacer_idx =
        compute_last_spacer_idx(front.stem_spacers.min, front.stem_spacers.max, spacer_step)?;

    let base_cfg = build_tree_configuration(
        &topology,
        Some((rear.seat_insertion, rear.saddle_tilt, rear.rail_offset)),
        Some((front.stem_spacers.min, bar_clamp)),
        checked_bb,
    )?;
    let base_ground = place_on_ground(tree, &base_cfg, load)?;
    let frame = fit_frame(&base_ground)?;
    let placed_brp = base_ground.feature_point(&rear_joints.brp_link, FeatureName::Brp)?;
    let placed_brp_offset = frame.offset_to(placed_brp)?.vector();
    let base_grip = base_ground
        .feature_point(&front.hand_grip_link, FeatureName::HandGrip)?
        .point();
    let spacer_heading = slide_heading_in_world(&base_ground, &front.stem_spacers)?;
    let bb_spindle_height = frame
        .spindle()
        .point()
        .y()
        .checked_sub(base_ground.rear_tire_contact().point().y())?;

    // Anchor coupled hands to the setup's placed BRP so clamped RearLimit setups measure
    // hand miss relative to where the saddle actually sits.
    let target_grip_offset = match hands {
        HandRelation::CoupledToBrp {
            distance,
            elevation_angle,
        } => placed_brp_offset + Vector::along(Heading::new(elevation_angle), distance),
        HandRelation::FixedHands { grip_offset } => grip_offset,
    };

    let rail_margin = (
        rear.rail_offset.checked_sub(rear_joints.rail_offset.min)?,
        rear_joints.rail_offset.max.checked_sub(rear.rail_offset)?,
    );

    let mut setups = Vec::with_capacity(last_spacer_idx + 1);
    for idx in 0..=last_spacer_idx {
        let spacers = spacer_stack_at(
            front.stem_spacers.min,
            front.stem_spacers.max,
            spacer_step,
            idx,
        );
        let travel = spacers.checked_sub(front.stem_spacers.min)?;
        let placed_grip_pt = base_grip + Vector::along(spacer_heading, travel);
        let placed_grip = PlacedPoint::new(placed_grip_pt, LoadState::Dynamic);
        let placed_grip_offset = frame.offset_to(placed_grip)?.vector();
        let grip_error = placed_grip_offset - target_grip_offset;
        let cfg = build_tree_configuration(
            &topology,
            Some((rear.seat_insertion, rear.saddle_tilt, rear.rail_offset)),
            Some((spacers, bar_clamp)),
            checked_bb,
        )?;
        let mut joint_margins = vec![
            distance_margin(
                &rear_joints.seat_insertion.name,
                rear.seat_insertion,
                rear_joints.seat_insertion.min,
                rear_joints.seat_insertion.max,
            )?,
            distance_margin(
                &rear_joints.rail_offset.name,
                rear.rail_offset,
                rear_joints.rail_offset.min,
                rear_joints.rail_offset.max,
            )?,
            distance_margin(
                &front.stem_spacers.name,
                spacers,
                front.stem_spacers.min,
                front.stem_spacers.max,
            )?,
        ];
        if let Some(m) = optional_angle_margin(&rear_joints.saddle_tilt, rear.saddle_tilt)? {
            joint_margins.push(m);
        }
        if let Some(m) = optional_angle_margin(&front.bar_clamp, bar_clamp)? {
            joint_margins.push(m);
        }
        if let (Some(bb), Some(angle)) = (&topology.bottom_bracket, checked_bb)
            && let Some(m) = optional_angle_margin(bb, angle)?
        {
            joint_margins.push(m);
        }

        setups.push(FitSetup {
            configuration: cfg,
            measurements: SetupMeasurements {
                joint_margins,
                seat_insertion: rear.seat_insertion,
                rail_offset: rear.rail_offset,
                stem_spacers: spacers,
                rail_margin,
                bb_spindle_height,
                grip_error,
                placed_brp,
                placed_grip,
            },
        });
    }
    Ok(setups)
}

/// Evaluates every feasible setup on `tree` under `load` against `goals`.
///
/// Layer 2 computes facts and never chooses: on a BRP pass, `Reachable` returns
/// every discrete `(eccentric BB step, spacer step)` setup with its factual
/// `grip_error`; hand-oval acceptance belongs to Layer 3 (`analysis`).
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
    if let HandRelation::CoupledToBrp { distance, .. } = goals.target.hands
        && distance < Mm::ZERO
    {
        return Err(BikeError::InvalidInput(format!(
            "coupled hand distance must be non-negative, got {distance}"
        )));
    }

    let topology = discover_tree_topology(tree)?;
    if topology.front.is_none() {
        return Err(BikeError::InvalidInput(
            "tree is missing front cockpit fit joints".into(),
        ));
    }

    let rear_goals = RearFitGoals {
        load_state: goals.load_state,
        target_brp: goals.target.brp,
        rail_pitch: goals.rail_pitch,
        eccentric_bb_step: goals.eccentric_bb_step,
    };

    match fit_rear(tree, load, &rear_goals)? {
        RearFitOutcome::Reachable { steps } => {
            let mut setups = Vec::new();
            for step in &steps {
                setups.extend(fit_cockpit(
                    tree,
                    load,
                    step.joint_settings(),
                    goals.target.hands,
                    goals.bar_heading,
                    goals.spacer_step,
                )?);
            }
            Ok(FitOutcome::Reachable { setups })
        }
        RearFitOutcome::RearLimit {
            angle_miss,
            clamped_steps,
        } => {
            let mut clamped_setups = Vec::new();
            for clamped in &clamped_steps {
                for setup in fit_cockpit(
                    tree,
                    load,
                    clamped.step.joint_settings(),
                    goals.target.hands,
                    goals.bar_heading,
                    goals.spacer_step,
                )? {
                    clamped_setups.push(ClampedSetup {
                        angle_miss: clamped.angle_miss,
                        setup,
                    });
                }
            }
            Ok(FitOutcome::RearLimit {
                angle_miss,
                clamped_setups,
            })
        }
        RearFitOutcome::BrpHeightOutOfRange {
            miss,
            best_bb_angle,
        } => Ok(FitOutcome::BrpHeightOutOfRange {
            miss,
            best_bb_angle,
        }),
    }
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
            min_post_insertion: Mm::ZERO,
            max_post_insertion: Mm::from_const(290.0),
        })
        .unwrap();
        let assembled = assemble_bike(
            &BikeParts {
                frame: frame_spec,
                bottom_bracket: BottomBracketSpec::concentric(),
                lower_cup: LowerCupSpec::new(LowerCupStandard::Ec44, Mm::from_const(12.0)).unwrap(),
                upper_headset: UpperHeadsetSpec::new(Mm::from_const(6.0)).unwrap(),
                fork: ForkSpec::suspension(
                    Mm::from_const(514.5),
                    Mm::from_const(44.0),
                    Mm::from_const(110.0),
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
            },
            Some(SagPct::new(15.0).unwrap()),
            Mm::from_const(30.0),
        )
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
            min_post_insertion: Mm::ZERO,
            max_post_insertion: Mm::from_const(290.0),
        })
        .unwrap()
    }

    fn assemble_test_bike(bb: BottomBracketSpec) -> crate::assembly::AssembledBike {
        let frame_spec = test_frame_spec();
        assemble_bike(
            &BikeParts {
                frame: frame_spec,
                bottom_bracket: bb,
                lower_cup: LowerCupSpec::new(LowerCupStandard::Ec44, Mm::from_const(12.0)).unwrap(),
                upper_headset: UpperHeadsetSpec::new(Mm::from_const(6.0)).unwrap(),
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
            },
            None,
            Mm::from_const(30.0),
        )
        .unwrap()
    }

    #[test]
    fn brp_height_out_of_range_reports_closest_height_miss_for_concentric_and_ebb() {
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
            spacer_step: Mm::from_const(5.0),
            eccentric_bb_step: None,
        };
        let FitOutcome::BrpHeightOutOfRange {
            miss,
            best_bb_angle,
        } = fit(&conc.tree, &conc.dynamic_load, &conc_goals).unwrap()
        else {
            panic!("expected BrpHeightOutOfRange");
        };
        assert!((miss.value() - expected_miss.value()).abs() < 1e-12);
        assert_eq!(best_bb_angle, None);

        // Eccentric BB with [-90, 90] and 90 deg step chooses the BB angle whose arc gets closest.
        let ebb = assemble_test_bike(
            BottomBracketSpec::eccentric(
                Mm::from_const(10.0),
                Deg::from_const(-90.0),
                Deg::from_const(90.0),
            )
            .unwrap(),
        );
        let mut expected_ebb_miss: Option<(Mm, Deg)> = None;
        for deg in [-90.0, 0.0, 90.0] {
            let bb_deg = Deg::try_new(deg).unwrap();
            let p = BrpParallelogram::from_tree(
                &ebb.tree,
                &ebb.dynamic_load,
                Deg::from_const(5.0),
                Some(bb_deg),
            )
            .unwrap();
            let BrpArcReach::HeightOutOfRange { miss: m } =
                p.intersect_height(high_target.brp.height)
            else {
                panic!("expected HeightOutOfRange at {deg} deg");
            };
            if expected_ebb_miss.is_none_or(|(b, _)| m.value().abs() < b.value().abs()) {
                expected_ebb_miss = Some((m, bb_deg));
            }
        }
        let ebb_goals = FitGoals {
            eccentric_bb_step: Some(Deg::from_const(90.0)),
            ..conc_goals
        };
        let FitOutcome::BrpHeightOutOfRange {
            miss: got_ebb_miss,
            best_bb_angle: got_best_bb,
        } = fit(&ebb.tree, &ebb.dynamic_load, &ebb_goals).unwrap()
        else {
            panic!("expected BrpHeightOutOfRange on eccentric bike");
        };
        let (expected_miss, expected_bb) = expected_ebb_miss.unwrap();
        assert!((got_ebb_miss.value() - expected_miss.value()).abs() < 1e-12);
        assert_eq!(got_best_bb, Some(expected_bb));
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
    fn rear_limit_coupled_hands_anchor_to_placed_brp() {
        let bike = assemble_test_bike(BottomBracketSpec::concentric());
        let para =
            BrpParallelogram::from_tree(&bike.tree, &bike.dynamic_load, Deg::from_const(5.0), None)
                .unwrap();
        let target_height = Mm::from_const(740.0);
        let BrpArcReach::InRange { max_brp_angle, .. } = para.intersect_height(target_height)
        else {
            panic!("expected height in range");
        };
        let target_brp =
            BrpPosture::new(target_height, max_brp_angle.shift(Deg::from_const(3.0))).unwrap();
        let distance = Mm::from_const(640.0);
        let elevation_angle = Deg::from_const(2.5);
        let coupled_target = FitTarget {
            brp: target_brp,
            hands: HandRelation::CoupledToBrp {
                distance,
                elevation_angle,
            },
        };
        let coupled_goals = FitGoals {
            load_state: LoadState::Dynamic,
            target: coupled_target,
            rail_pitch: Deg::from_const(5.0),
            bar_heading: Heading::new(Deg::ZERO),
            spacer_step: Mm::from_const(10.0),
            eccentric_bb_step: None,
        };
        let FitOutcome::RearLimit {
            clamped_setups: coupled_clamped,
            ..
        } = fit(&bike.tree, &bike.dynamic_load, &coupled_goals).unwrap()
        else {
            panic!("expected RearLimit under CoupledToBrp");
        };
        assert!(!coupled_clamped.is_empty());

        let unclamped_target_brp = coupled_target.brp_offset();
        let unclamped_target_grip = coupled_target.grip_offset();
        for clamped in &coupled_clamped {
            let direct =
                place_on_ground(&bike.tree, &clamped.setup.configuration, &bike.dynamic_load)
                    .unwrap();
            let frame = fit_frame(&direct).unwrap();
            let placed_brp_offset = frame
                .offset_to(clamped.setup.measurements.placed_brp)
                .unwrap()
                .vector();
            let placed_grip_offset = frame
                .offset_to(clamped.setup.measurements.placed_grip)
                .unwrap()
                .vector();
            let brp_miss = placed_brp_offset - unclamped_target_brp;
            assert!(
                brp_miss.norm().value() > 1.0,
                "expected significant BRP clamp miss"
            );

            // Effective target grip used to compute grip_error is placed_grip - grip_error.
            let effective_target_grip = placed_grip_offset - clamped.setup.measurements.grip_error;
            let target_shift = effective_target_grip - unclamped_target_grip;
            assert!((target_shift - brp_miss).norm().value() < 1e-12);
        }

        // FixedHands must stay pinned at the explicit grip_offset even on the exact same RearLimit clamp.
        let fixed_grip = Vector::new(Mm::from_const(445.0), Mm::from_const(745.0));
        let fixed_goals = FitGoals {
            target: coupled_target.with_hands(HandRelation::FixedHands {
                grip_offset: fixed_grip,
            }),
            ..coupled_goals
        };
        let FitOutcome::RearLimit {
            clamped_setups: fixed_clamped,
            ..
        } = fit(&bike.tree, &bike.dynamic_load, &fixed_goals).unwrap()
        else {
            panic!("expected RearLimit under FixedHands");
        };
        for clamped in &fixed_clamped {
            let direct =
                place_on_ground(&bike.tree, &clamped.setup.configuration, &bike.dynamic_load)
                    .unwrap();
            let frame = fit_frame(&direct).unwrap();
            let placed_grip_offset = frame
                .offset_to(clamped.setup.measurements.placed_grip)
                .unwrap()
                .vector();
            let effective_target_grip = placed_grip_offset - clamped.setup.measurements.grip_error;
            assert!((effective_target_grip - fixed_grip).norm().value() < 1e-12);
        }
    }

    #[test]
    fn fit_rear_and_fit_cockpit_match_full_fit_across_rear_and_full_trees() {
        use crate::assembly::{RearFramesetParts, assemble_rear_frameset};

        let frame_spec = test_frame_spec();
        let bb = BottomBracketSpec::eccentric(
            Mm::from_const(8.0),
            Deg::from_const(-60.0),
            Deg::from_const(60.0),
        )
        .unwrap();
        let cup = LowerCupSpec::new(LowerCupStandard::Ec44, Mm::from_const(12.0)).unwrap();
        let fork = ForkSpec::rigid(
            Mm::from_const(490.0),
            Mm::from_const(44.0),
            Steerer::Tapered,
        )
        .unwrap();
        let wheel = WheelSpec::new(Mm::from_const(372.0)).unwrap();
        let seatpost = SeatpostSpec::rigid(
            Mm::from_const(380.0),
            Mm::from_const(100.0),
            Mm::from_const(280.0),
            Mm::ZERO,
            Mm::from_const(42.0),
        )
        .unwrap();
        let saddle = SaddleSpec::new(SaddleMeasurements {
            rail_center_to_brp: Mm::from_const(20.0),
            rail_center_to_sit_bones: Mm::from_const(-47.0),
            rail_to_brp_height: Mm::from_const(37.25),
            sit_bones_elevation: Mm::from_const(12.75),
            rail_length: Mm::from_const(60.0),
            nose_x: Mm::from_const(148.0),
            tail_x: Mm::from_const(-127.0),
            level_rail_pitch: Deg::from_const(5.0),
        })
        .unwrap();

        let rear = assemble_rear_frameset(
            &RearFramesetParts {
                frame: frame_spec,
                bottom_bracket: bb,
                lower_cup: cup,
                fork,
                rear_wheel: wheel,
                front_wheel: wheel,
                seatpost,
                saddle,
            },
            None,
        )
        .unwrap();
        let full = assemble_test_bike(bb);

        let base_para = BrpParallelogram::from_tree(
            &rear.tree,
            &rear.dynamic_load,
            Deg::from_const(5.0),
            Some(Deg::ZERO),
        )
        .unwrap();
        let c = base_para.corners();
        let center_brp = (c[0] + c[1] + c[2] + c[3]).scale(0.25);
        let target_brp = BrpPosture::new(
            center_brp.norm(),
            BrpAngle::from_ccw_heading(center_brp.heading().unwrap().deg()),
        )
        .unwrap();
        let rear_goals = RearFitGoals {
            load_state: LoadState::Dynamic,
            target_brp,
            rail_pitch: Deg::from_const(5.0),
            eccentric_bb_step: Some(Deg::from_const(60.0)),
        };

        let rear_only_out = fit_rear(&rear.tree, &rear.dynamic_load, &rear_goals).unwrap();
        let full_rear_out = fit_rear(&full.tree, &full.dynamic_load, &rear_goals).unwrap();
        let (
            RearFitOutcome::Reachable { steps: rear_steps },
            RearFitOutcome::Reachable { steps: full_steps },
        ) = (&rear_only_out, &full_rear_out)
        else {
            panic!("expected Reachable rear outcomes");
        };
        assert_eq!(rear_steps.len(), full_steps.len());
        assert!(!rear_steps.is_empty());

        let hands = HandRelation::CoupledToBrp {
            distance: Mm::from_const(640.0),
            elevation_angle: Deg::from_const(1.5),
        };
        let bar_heading = Heading::new(Deg::ZERO);
        let spacer_step = Mm::from_const(15.0);

        let mut factored_setups = Vec::new();
        for (rs, fs) in rear_steps.iter().zip(full_steps.iter()) {
            assert_eq!(rs.bb_angle, fs.bb_angle);
            assert!((rs.seat_insertion.value() - fs.seat_insertion.value()).abs() < 1e-12);
            assert!((rs.rail_offset.value() - fs.rail_offset.value()).abs() < 1e-12);
            assert!((rs.saddle_tilt.value() - fs.saddle_tilt.value()).abs() < 1e-12);
            assert!((rs.placed_brp_offset - fs.placed_brp_offset).norm().value() < 1e-12);
            assert!((rs.min_brp_angle.value() - fs.min_brp_angle.value()).abs() < 1e-12);
            assert!((rs.max_brp_angle.value() - fs.max_brp_angle.value()).abs() < 1e-12);
            assert_eq!(rs.insertion_margin, fs.insertion_margin);
            assert_eq!(rs.rail_margin, fs.rail_margin);
            assert_eq!(rs.bb_margin, fs.bb_margin);

            // Rear-only configuration places cleanly on the rear tree.
            assert!(place_on_ground(&rear.tree, &rs.configuration, &rear.dynamic_load).is_ok());

            factored_setups.extend(
                fit_cockpit(
                    &full.tree,
                    &full.dynamic_load,
                    rs.joint_settings(),
                    hands,
                    bar_heading,
                    spacer_step,
                )
                .unwrap(),
            );
        }

        let full_goals = FitGoals {
            load_state: LoadState::Dynamic,
            target: FitTarget {
                brp: target_brp,
                hands,
            },
            rail_pitch: Deg::from_const(5.0),
            bar_heading,
            spacer_step,
            eccentric_bb_step: Some(Deg::from_const(60.0)),
        };
        let FitOutcome::Reachable {
            setups: full_setups,
        } = fit(&full.tree, &full.dynamic_load, &full_goals).unwrap()
        else {
            panic!("expected Reachable full fit");
        };
        assert_eq!(factored_setups.len(), full_setups.len());
        for (factored, direct) in factored_setups.iter().zip(full_setups.iter()) {
            assert_eq!(factored.configuration, direct.configuration);
            assert!(
                (factored.measurements.grip_error - direct.measurements.grip_error)
                    .norm()
                    .value()
                    < 1e-12
            );
        }

        // fit_cockpit rejects rear-only trees missing front cockpit joints.
        assert!(matches!(
            fit_cockpit(
                &rear.tree,
                &rear.dynamic_load,
                rear_steps[0].joint_settings(),
                hands,
                bar_heading,
                spacer_step,
            )
            .unwrap_err(),
            BikeError::InvalidInput(_)
        ));

        // RearLimit and BrpHeightOutOfRange on rear-only vs full trees match exactly.
        let high_rear_goals = RearFitGoals {
            target_brp: BrpPosture::new(Mm::from_const(950.0), target_brp.brp_angle).unwrap(),
            ..rear_goals
        };
        assert_eq!(
            fit_rear(&rear.tree, &rear.dynamic_load, &high_rear_goals).unwrap(),
            fit_rear(&full.tree, &full.dynamic_load, &high_rear_goals).unwrap()
        );
        let BrpArcReach::InRange { max_brp_angle, .. } =
            base_para.intersect_height(target_brp.height)
        else {
            panic!("expected height in range");
        };
        let steep_rear_goals = RearFitGoals {
            target_brp: BrpPosture::new(
                target_brp.height,
                max_brp_angle.shift(Deg::from_const(5.0)),
            )
            .unwrap(),
            ..rear_goals
        };
        let RearFitOutcome::RearLimit {
            angle_miss: rear_miss,
            clamped_steps: rear_clamped,
        } = fit_rear(&rear.tree, &rear.dynamic_load, &steep_rear_goals).unwrap()
        else {
            panic!("expected RearLimit on rear-only tree");
        };
        let RearFitOutcome::RearLimit {
            angle_miss: full_miss,
            clamped_steps: full_clamped,
        } = fit_rear(&full.tree, &full.dynamic_load, &steep_rear_goals).unwrap()
        else {
            panic!("expected RearLimit on full tree");
        };
        assert!((rear_miss.value() - full_miss.value()).abs() < 1e-12);
        assert_eq!(rear_clamped.len(), full_clamped.len());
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
            spacer_step: Mm::from_const(15.0),
            eccentric_bb_step: Some(Deg::from_const(90.0)),
        };

        let FitOutcome::Reachable { setups } = fit(&ebb.tree, &ebb.dynamic_load, &goals).unwrap()
        else {
            panic!("expected exact BRP reach on hoisted EBB test");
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

    #[test]
    fn fit_cockpit_handles_rear_limit_and_anchors_coupled_hands_to_placed_brp() {
        let bike = assemble_test_bike(BottomBracketSpec::concentric());
        let para =
            BrpParallelogram::from_tree(&bike.tree, &bike.dynamic_load, Deg::from_const(5.0), None)
                .unwrap();
        let target_height = Mm::from_const(740.0);
        let BrpArcReach::InRange { max_brp_angle, .. } = para.intersect_height(target_height)
        else {
            panic!("expected height in range");
        };
        let target_brp =
            BrpPosture::new(target_height, max_brp_angle.shift(Deg::from_const(3.0))).unwrap();
        let rear_goals = RearFitGoals {
            load_state: LoadState::Dynamic,
            target_brp,
            rail_pitch: Deg::from_const(5.0),
            eccentric_bb_step: None,
        };
        let RearFitOutcome::RearLimit { clamped_steps, .. } =
            fit_rear(&bike.tree, &bike.dynamic_load, &rear_goals).unwrap()
        else {
            panic!("expected RearLimit from fit_rear");
        };
        assert_eq!(clamped_steps.len(), 1);
        let clamped_step = &clamped_steps[0].step;

        let distance = Mm::from_const(640.0);
        let elevation_angle = Deg::from_const(2.5);
        let hands = HandRelation::CoupledToBrp {
            distance,
            elevation_angle,
        };
        let bar_heading = Heading::new(Deg::ZERO);
        let spacer_step = Mm::from_const(10.0);
        let setups = fit_cockpit(
            &bike.tree,
            &bike.dynamic_load,
            clamped_step.joint_settings(),
            hands,
            bar_heading,
            spacer_step,
        )
        .unwrap();
        assert_eq!(setups.len(), 4);

        let hand_offset = Vector::along(Heading::new(elevation_angle), distance);
        let unreachable_target_brp_offset = target_brp.offset();
        for setup in &setups {
            let direct =
                place_on_ground(&bike.tree, &setup.configuration, &bike.dynamic_load).unwrap();
            let frame = fit_frame(&direct).unwrap();
            let placed_brp_offset = frame
                .offset_to(setup.measurements.placed_brp)
                .unwrap()
                .vector();
            let placed_grip_offset = frame
                .offset_to(setup.measurements.placed_grip)
                .unwrap()
                .vector();
            assert!(
                (placed_brp_offset - clamped_step.placed_brp_offset)
                    .norm()
                    .value()
                    < 1e-12
            );
            assert!(
                (placed_brp_offset - unreachable_target_brp_offset)
                    .norm()
                    .value()
                    > 1.0
            );
            let effective_target_grip = placed_grip_offset - setup.measurements.grip_error;
            let expected_target_grip = placed_brp_offset + hand_offset;
            assert!(
                (effective_target_grip - expected_target_grip)
                    .norm()
                    .value()
                    < 1e-12
            );
        }

        let fixed_grip = Vector::new(Mm::from_const(445.0), Mm::from_const(745.0));
        let fixed_setups = fit_cockpit(
            &bike.tree,
            &bike.dynamic_load,
            clamped_step.joint_settings(),
            HandRelation::FixedHands {
                grip_offset: fixed_grip,
            },
            bar_heading,
            spacer_step,
        )
        .unwrap();
        for setup in &fixed_setups {
            let direct =
                place_on_ground(&bike.tree, &setup.configuration, &bike.dynamic_load).unwrap();
            let frame = fit_frame(&direct).unwrap();
            let placed_grip_offset = frame
                .offset_to(setup.measurements.placed_grip)
                .unwrap()
                .vector();
            let effective_target_grip = placed_grip_offset - setup.measurements.grip_error;
            assert!((effective_target_grip - fixed_grip).norm().value() < 1e-12);
        }
    }

    #[test]
    fn fit_cockpit_rejects_invalid_load_hands_and_bb_angle() {
        let conc = assemble_test_bike(BottomBracketSpec::concentric());
        let conc_para =
            BrpParallelogram::from_tree(&conc.tree, &conc.dynamic_load, Deg::from_const(5.0), None)
                .unwrap();
        let c = conc_para.corners();
        let center_brp = (c[0] + c[1] + c[2] + c[3]).scale(0.25);
        let rear_goals = RearFitGoals {
            load_state: LoadState::Dynamic,
            target_brp: BrpPosture::new(
                center_brp.norm(),
                BrpAngle::from_ccw_heading(center_brp.heading().unwrap().deg()),
            )
            .unwrap(),
            rail_pitch: Deg::from_const(5.0),
            eccentric_bb_step: None,
        };
        let RearFitOutcome::Reachable { steps: conc_steps } =
            fit_rear(&conc.tree, &conc.dynamic_load, &rear_goals).unwrap()
        else {
            panic!("expected Reachable concentric rear fit");
        };
        let conc_rear = conc_steps[0].joint_settings();
        let valid_hands = HandRelation::CoupledToBrp {
            distance: Mm::from_const(640.0),
            elevation_angle: Deg::ZERO,
        };
        let bar_heading = Heading::new(Deg::ZERO);
        let spacer_step = Mm::from_const(10.0);

        assert_eq!(
            fit_cockpit(
                &conc.tree,
                &BikeLoad::Static,
                conc_rear,
                valid_hands,
                bar_heading,
                spacer_step,
            )
            .unwrap_err(),
            BikeError::LoadStateMismatch {
                expected: LoadState::Dynamic,
                actual: LoadState::Static,
            }
        );

        assert!(matches!(
            fit_cockpit(
                &conc.tree,
                &conc.dynamic_load,
                conc_rear,
                HandRelation::CoupledToBrp {
                    distance: Mm::from_const(-1.0),
                    elevation_angle: Deg::ZERO,
                },
                bar_heading,
                spacer_step,
            )
            .unwrap_err(),
            BikeError::InvalidInput(msg) if msg.contains("distance")
        ));

        assert!(matches!(
            fit_cockpit(
                &conc.tree,
                &conc.dynamic_load,
                RearJointSettings {
                    bb_angle: Some(Deg::ZERO),
                    ..conc_rear
                },
                valid_hands,
                bar_heading,
                spacer_step,
            )
            .unwrap_err(),
            BikeError::InvalidInput(msg) if msg.contains("bb_angle")
        ));

        let ebb = assemble_test_bike(
            BottomBracketSpec::eccentric(
                Mm::from_const(8.0),
                Deg::from_const(-60.0),
                Deg::from_const(60.0),
            )
            .unwrap(),
        );
        assert!(matches!(
            fit_cockpit(
                &ebb.tree,
                &ebb.dynamic_load,
                RearJointSettings {
                    bb_angle: None,
                    ..conc_rear
                },
                valid_hands,
                bar_heading,
                spacer_step,
            )
            .unwrap_err(),
            BikeError::InvalidInput(msg) if msg.contains("bb_angle")
        ));
    }

    #[test]
    fn bb_spindle_is_leaf_rear_rejects_axles_on_bb_link() {
        let ebb = assemble_test_bike(
            BottomBracketSpec::eccentric(
                Mm::from_const(8.0),
                Deg::from_const(-60.0),
                Deg::from_const(60.0),
            )
            .unwrap(),
        );
        let topology = discover_tree_topology(&ebb.tree).unwrap();
        let bb = topology.bottom_bracket.as_ref().unwrap();
        let rear = topology.rear.as_ref().unwrap();
        let spindle_link = find_unique_feature_link(&ebb.tree, FeatureName::BbSpindle).unwrap();
        assert!(bb_spindle_is_leaf_rear(
            &ebb.tree,
            bb,
            spindle_link,
            rear,
            &topology
        ));

        let base_para = BrpParallelogram::from_tree(
            &ebb.tree,
            &ebb.dynamic_load,
            Deg::from_const(5.0),
            Some(Deg::ZERO),
        )
        .unwrap();
        let c = base_para.corners();
        let center_brp = (c[0] + c[1] + c[2] + c[3]).scale(0.25);
        let goals = RearFitGoals {
            load_state: LoadState::Dynamic,
            target_brp: BrpPosture::new(
                center_brp.norm(),
                BrpAngle::from_ccw_heading(center_brp.heading().unwrap().deg()),
            )
            .unwrap(),
            rail_pitch: Deg::from_const(5.0),
            eccentric_bb_step: Some(Deg::from_const(60.0)),
        };
        let baseline = fit_rear(&ebb.tree, &ebb.dynamic_load, &goals).unwrap();

        for axle_feature in [FeatureName::RearAxle, FeatureName::FrontAxle] {
            let links: Vec<_> = ebb
                .tree
                .links()
                .iter()
                .map(|link| {
                    if link.name() == spindle_link {
                        let mut frames = link.frames().to_vec();
                        frames.push(
                            kinematics::Frame::with_data(
                                feature_frame_name(axle_feature),
                                crate::geometry::Pose::at_origin(),
                                FeatureKind::Axle,
                            )
                            .unwrap(),
                        );
                        kinematics::Link::new(link.name(), frames).unwrap()
                    } else {
                        link.clone()
                    }
                })
                .collect();
            let modified_tree = kinematics::build_tree(links, ebb.tree.joints().to_vec()).unwrap();
            let mod_topology = discover_tree_topology(&modified_tree).unwrap();
            assert!(!bb_spindle_is_leaf_rear(
                &modified_tree,
                mod_topology.bottom_bracket.as_ref().unwrap(),
                spindle_link,
                mod_topology.rear.as_ref().unwrap(),
                &mod_topology,
            ));
            let RearFitOutcome::Reachable { steps: mod_steps } =
                fit_rear(&modified_tree, &ebb.dynamic_load, &goals).unwrap()
            else {
                panic!("expected Reachable on modified tree");
            };
            let RearFitOutcome::Reachable { steps: base_steps } = &baseline else {
                panic!("expected Reachable baseline");
            };
            assert_eq!(mod_steps.len(), base_steps.len());
            for (ms, bs) in mod_steps.iter().zip(base_steps.iter()) {
                assert_eq!(ms.bb_angle, bs.bb_angle);
                assert!((ms.seat_insertion.value() - bs.seat_insertion.value()).abs() < 1e-12);
                assert!((ms.rail_offset.value() - bs.rail_offset.value()).abs() < 1e-12);
                assert!((ms.saddle_tilt.value() - bs.saddle_tilt.value()).abs() < 1e-12);
                assert!((ms.placed_brp.point().distance_to(bs.placed_brp.point())).value() < 1e-12);
                assert!((ms.placed_brp_offset - bs.placed_brp_offset).norm().value() < 1e-12);
                assert!(
                    (ms.bb_spindle_height.value() - bs.bb_spindle_height.value()).abs() < 1e-12
                );
                assert!((ms.min_brp_angle.value() - bs.min_brp_angle.value()).abs() < 1e-12);
                assert!((ms.max_brp_angle.value() - bs.max_brp_angle.value()).abs() < 1e-12);
            }
        }
    }

    #[test]
    fn sweep_cockpit_matches_assemble_bike_and_fit_cockpit_across_configurations() {
        let base_frame = test_frame_spec();
        let saddle = SaddleSpec::new(SaddleMeasurements {
            rail_center_to_brp: Mm::from_const(20.0),
            rail_center_to_sit_bones: Mm::from_const(-47.0),
            rail_to_brp_height: Mm::from_const(37.25),
            sit_bones_elevation: Mm::from_const(12.75),
            rail_length: Mm::from_const(60.0),
            nose_x: Mm::from_const(148.0),
            tail_x: Mm::from_const(-127.0),
            level_rail_pitch: Deg::from_const(5.0),
        })
        .unwrap();
        let lower_cup = LowerCupSpec::new(LowerCupStandard::Ec44, Mm::from_const(12.0)).unwrap();
        let wheel = WheelSpec::new(Mm::from_const(372.0)).unwrap();

        let rear_cases = [
            (
                BottomBracketSpec::concentric(),
                ForkSpec::rigid(
                    Mm::from_const(490.0),
                    Mm::from_const(44.0),
                    Steerer::Tapered,
                )
                .unwrap(),
                None,
                SeatpostSpec::rigid(
                    Mm::from_const(380.0),
                    Mm::from_const(100.0),
                    Mm::from_const(280.0),
                    Mm::ZERO,
                    Mm::from_const(42.0),
                )
                .unwrap(),
                None,
            ),
            (
                BottomBracketSpec::eccentric(
                    Mm::from_const(8.0),
                    Deg::from_const(-60.0),
                    Deg::from_const(60.0),
                )
                .unwrap(),
                ForkSpec::suspension(
                    Mm::from_const(514.5),
                    Mm::from_const(44.0),
                    Mm::from_const(110.0),
                    Steerer::Tapered,
                )
                .unwrap(),
                Some(SagPct::new(20.0).unwrap()),
                SeatpostSpec::linkage(
                    Mm::from_const(380.0),
                    Mm::from_const(100.0),
                    Mm::from_const(280.0),
                    Mm::from_const(20.0),
                    Mm::from_const(42.0),
                    Mm::from_const(12.0),
                    Mm::from_const(4.0),
                )
                .unwrap(),
                Some(Deg::from_const(60.0)),
            ),
        ];

        let cockpits = [
            (
                CockpitParts {
                    upper_headset: UpperHeadsetSpec::new(Mm::from_const(6.0)).unwrap(),
                    stem: StemSpec::new(
                        Mm::from_const(40.0),
                        Mm::from_const(80.0),
                        Deg::from_const(-17.0),
                    )
                    .unwrap(),
                    handlebar: HandlebarSpec::new(Vector::<PartLocal>::new(
                        Mm::from_const(-35.0),
                        Mm::from_const(25.0),
                    ))
                    .unwrap(),
                },
                Mm::from_const(30.0),
                Mm::from_const(7.0),
                Heading::new(Deg::from_const(12.5)),
            ),
            (
                CockpitParts {
                    upper_headset: UpperHeadsetSpec::new(Mm::ZERO).unwrap(),
                    stem: StemSpec::new(
                        Mm::from_const(36.0),
                        Mm::from_const(110.0),
                        Deg::from_const(25.0),
                    )
                    .unwrap(),
                    handlebar: HandlebarSpec::new(Vector::<PartLocal>::new(
                        Mm::from_const(15.0),
                        Mm::from_const(-10.0),
                    ))
                    .unwrap(),
                },
                Mm::ZERO,
                Mm::from_const(5.0),
                Heading::new(Deg::from_const(-8.0)),
            ),
        ];

        let hand_relations = [
            HandRelation::CoupledToBrp {
                distance: Mm::from_const(640.0),
                elevation_angle: Deg::from_const(3.5),
            },
            HandRelation::FixedHands {
                grip_offset: Vector::new(Mm::from_const(445.0), Mm::from_const(715.0)),
            },
        ];

        for (bb, fork, fork_sag, seatpost, ebb_step) in rear_cases {
            let rear_parts = crate::assembly::RearFramesetParts {
                frame: base_frame,
                bottom_bracket: bb,
                lower_cup,
                fork,
                rear_wheel: wheel,
                front_wheel: wheel,
                seatpost,
                saddle,
            };
            let rear_assembled =
                crate::assembly::assemble_rear_frameset(&rear_parts, fork_sag).unwrap();

            // Probe both an in-range BRP (Reachable) and an out-of-angle BRP (RearLimit).
            let para = BrpParallelogram::from_tree(
                &rear_assembled.tree,
                &rear_assembled.dynamic_load,
                Deg::from_const(5.0),
                ebb_step.map(|_| Deg::ZERO),
            )
            .unwrap();
            let c = para.corners();
            let center = (c[0] + c[1] + c[2] + c[3]).scale(0.25);
            let center_height = center.norm();
            let center_angle = BrpAngle::from_ccw_heading(center.heading().unwrap().deg());
            let targets = [
                BrpPosture::new(center_height, center_angle).unwrap(),
                BrpPosture::new(center_height, center_angle.shift(Deg::from_const(8.0))).unwrap(),
            ];

            for target_brp in targets {
                let rear_goals = RearFitGoals {
                    load_state: LoadState::Dynamic,
                    target_brp,
                    rail_pitch: Deg::from_const(5.0),
                    eccentric_bb_step: ebb_step,
                };
                let steps: Vec<RearFitStep> = match fit_rear(
                    &rear_assembled.tree,
                    &rear_assembled.dynamic_load,
                    &rear_goals,
                )
                .unwrap()
                {
                    RearFitOutcome::Reachable { steps } => steps,
                    RearFitOutcome::RearLimit { clamped_steps, .. } => {
                        clamped_steps.into_iter().map(|c| c.step).collect()
                    }
                    RearFitOutcome::BrpHeightOutOfRange { .. } => {
                        panic!("expected Reachable or RearLimit for probed center height")
                    }
                };
                assert!(!steps.is_empty());

                for (cockpit, max_spacers, spacer_step, bar_heading) in cockpits {
                    let full = assemble_bike(
                        &BikeParts {
                            frame: base_frame,
                            bottom_bracket: bb,
                            lower_cup,
                            upper_headset: cockpit.upper_headset,
                            fork,
                            rear_wheel: wheel,
                            front_wheel: wheel,
                            seatpost,
                            saddle,
                            stem: cockpit.stem,
                            handlebar: cockpit.handlebar,
                        },
                        fork_sag,
                        max_spacers,
                    )
                    .unwrap();

                    for step in &steps {
                        for hands in hand_relations {
                            let expected = fit_cockpit(
                                &full.tree,
                                &full.dynamic_load,
                                step.joint_settings(),
                                hands,
                                bar_heading,
                                spacer_step,
                            )
                            .unwrap();
                            let sweep = sweep_cockpit(
                                step,
                                &cockpit,
                                max_spacers,
                                hands,
                                bar_heading,
                                spacer_step,
                            )
                            .unwrap();

                            assert_eq!(sweep.len(), expected.len());
                            assert!(!sweep.is_empty());
                            assert_eq!(sweep.get(sweep.len()), None);
                            let actual: Vec<_> = sweep.iter().collect();
                            assert_eq!(actual.len(), expected.len());

                            for (idx, (got, want)) in actual.iter().zip(expected.iter()).enumerate()
                            {
                                assert_eq!(sweep.get(idx), Some(*got));
                                assert!(
                                    (got.stem_spacers.value()
                                        - want.measurements.stem_spacers.value())
                                    .abs()
                                        < 1e-12
                                );
                                let want_margin =
                                    want.measurements.distance_margin("stem_spacers").unwrap();
                                assert!(
                                    (got.spacer_margin.0.value() - want_margin.0.value()).abs()
                                        < 1e-12
                                );
                                assert!(
                                    (got.spacer_margin.1.value() - want_margin.1.value()).abs()
                                        < 1e-12
                                );
                                assert!(
                                    (got.grip_error - want.measurements.grip_error)
                                        .norm()
                                        .value()
                                        < 1e-9
                                );
                            }
                        }
                    }
                }
            }
        }
    }

    #[test]
    fn sweep_cockpit_rejects_invalid_inputs_and_missing_head_tube_mount() {
        let bike = assemble_test_bike(BottomBracketSpec::concentric());
        let para =
            BrpParallelogram::from_tree(&bike.tree, &bike.dynamic_load, Deg::from_const(5.0), None)
                .unwrap();
        let c = para.corners();
        let center = (c[0] + c[1] + c[2] + c[3]).scale(0.25);
        let goals = RearFitGoals {
            load_state: LoadState::Dynamic,
            target_brp: BrpPosture::new(
                center.norm(),
                BrpAngle::from_ccw_heading(center.heading().unwrap().deg()),
            )
            .unwrap(),
            rail_pitch: Deg::from_const(5.0),
            eccentric_bb_step: None,
        };
        let RearFitOutcome::Reachable { steps } =
            fit_rear(&bike.tree, &bike.dynamic_load, &goals).unwrap()
        else {
            panic!("expected Reachable");
        };
        let rear_step = &steps[0];
        let cockpit = CockpitParts {
            upper_headset: UpperHeadsetSpec::new(Mm::from_const(6.0)).unwrap(),
            stem: StemSpec::new(
                Mm::from_const(40.0),
                Mm::from_const(80.0),
                Deg::from_const(6.0),
            )
            .unwrap(),
            handlebar: HandlebarSpec::new(Vector::<PartLocal>::new(Mm::ZERO, Mm::ZERO)).unwrap(),
        };
        let valid_hands = HandRelation::FixedHands {
            grip_offset: Vector::new(Mm::from_const(440.0), Mm::from_const(700.0)),
        };

        assert!(matches!(
            sweep_cockpit(
                rear_step,
                &cockpit,
                Mm::from_const(-1.0),
                valid_hands,
                Heading::new(Deg::ZERO),
                Mm::from_const(5.0),
            )
            .unwrap_err(),
            BikeError::InvalidInput(msg) if msg.contains("max spacers")
        ));
        assert!(matches!(
            sweep_cockpit(
                rear_step,
                &cockpit,
                Mm::from_const(30.0),
                valid_hands,
                Heading::new(Deg::ZERO),
                Mm::ZERO,
            )
            .unwrap_err(),
            BikeError::InvalidInput(msg) if msg.contains("spacer step")
        ));
        assert!(matches!(
            sweep_cockpit(
                rear_step,
                &cockpit,
                Mm::from_const(30.0),
                HandRelation::CoupledToBrp {
                    distance: Mm::from_const(-10.0),
                    elevation_angle: Deg::ZERO,
                },
                Heading::new(Deg::ZERO),
                Mm::from_const(5.0),
            )
            .unwrap_err(),
            BikeError::InvalidInput(msg) if msg.contains("coupled hand distance")
        ));

        // Strip HeadTubeTop from a rear-only tree so fit_rear succeeds without a cockpit mount.
        let rear_only = crate::assembly::assemble_rear_frameset(
            &crate::assembly::RearFramesetParts {
                frame: test_frame_spec(),
                bottom_bracket: BottomBracketSpec::concentric(),
                lower_cup: LowerCupSpec::new(LowerCupStandard::Ec44, Mm::from_const(12.0)).unwrap(),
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
            },
            None,
        )
        .unwrap();
        let htt_name = feature_frame_name(FeatureName::HeadTubeTop);
        let stripped_links: Vec<_> = rear_only
            .tree
            .links()
            .iter()
            .map(|link| {
                let frames: Vec<_> = link
                    .frames()
                    .iter()
                    .filter(|f| f.name() != htt_name)
                    .cloned()
                    .collect();
                kinematics::Link::new(link.name(), frames).unwrap()
            })
            .collect();
        let stripped_tree =
            kinematics::build_tree(stripped_links, rear_only.tree.joints().to_vec()).unwrap();
        let RearFitOutcome::Reachable {
            steps: stripped_steps,
        } = fit_rear(&stripped_tree, &rear_only.dynamic_load, &goals).unwrap()
        else {
            panic!("expected Reachable on stripped rear tree");
        };
        assert!(matches!(
            sweep_cockpit(
                &stripped_steps[0],
                &cockpit,
                Mm::from_const(30.0),
                valid_hands,
                Heading::new(Deg::ZERO),
                Mm::from_const(5.0),
            )
            .unwrap_err(),
            BikeError::InvalidInput(msg) if msg.contains("HeadTubeTop")
        ));
    }
}
