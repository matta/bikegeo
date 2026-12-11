//! Exact 2D reachability geometry derived directly from kinematic trees.

#![expect(
    missing_docs,
    clippy::missing_errors_doc,
    clippy::missing_panics_doc,
    reason = "not yet documented"
)]

use crate::assembly::{
    BikeLoad, GroundPlacement, feature_name_from_frame, find_unique_feature_link, fit_frame,
    place_on_ground,
};
use crate::error::BikeError;
use crate::features::{FeatureKind, FeatureName};
use crate::geometry::{Heading, Vector, World};
use crate::load_state::LoadState;
use crate::units::{BrpAngle, Deg, Mm};
use kinematics::{Configuration, JointMotion, JointRole, JointValue, SlideDirection, Tree};

/// Tolerance matching v1 `fitBoundTolMm` so analytical reachability agrees with
/// forward placement and discrete coverage at hardware limits.
pub const FIT_BOUND_TOLERANCE_MM: f64 = 1e-9;

/// Degree tolerance on bounded revolute clamp angles matching hardware limits.
pub const FIT_ANGLE_TOLERANCE_DEG: f64 = 1e-9;

/// Minimum discrete stem-spacer step permitted for fit and reach evaluation.
pub const MIN_SPACER_STEP: Mm = Mm::from_const(1.0);

#[derive(Clone, Debug)]
pub(crate) struct PrismaticJointSpec {
    pub name: String,
    pub parent_link: String,
    pub parent_feature: FeatureName,
    pub direction: SlideDirection,
    pub min: Mm,
    pub max: Mm,
}

#[derive(Clone, Debug)]
pub(crate) struct RevoluteJointSpec {
    pub name: String,
    pub limits: Option<(Deg, Deg)>,
}

#[derive(Clone, Debug)]
pub(crate) struct RearTreeJoints {
    pub seat_insertion: PrismaticJointSpec,
    pub saddle_tilt: RevoluteJointSpec,
    pub rail_offset: PrismaticJointSpec,
    pub saddle_rails_link: String,
    pub brp_link: String,
}

#[derive(Clone, Debug)]
pub(crate) struct FrontTreeJoints {
    pub stem_spacers: PrismaticJointSpec,
    pub bar_clamp: RevoluteJointSpec,
    pub hand_grip_link: String,
}

#[derive(Clone, Debug)]
pub(crate) struct TreeFitTopology {
    pub rear: Option<RearTreeJoints>,
    pub front: Option<FrontTreeJoints>,
    pub bottom_bracket: Option<RevoluteJointSpec>,
}

pub(crate) fn slide_heading_in_world(
    placement: &GroundPlacement,
    joint: &PrismaticJointSpec,
) -> Result<Heading<World>, BikeError> {
    let pose = placement.feature_pose(&joint.parent_link, joint.parent_feature)?;
    Ok(match joint.direction {
        SlideDirection::PositiveX => pose.heading(),
        SlideDirection::NegativeX => pose.heading().turn(Deg::from_const(180.0)),
    })
}

pub(crate) fn discover_tree_topology(
    tree: &Tree<FeatureKind>,
) -> Result<TreeFitTopology, BikeError> {
    let mut seat_insertion: Option<PrismaticJointSpec> = None;
    let mut saddle_tilt: Option<RevoluteJointSpec> = None;
    let mut rail_offset: Option<PrismaticJointSpec> = None;
    let mut stem_spacers: Option<PrismaticJointSpec> = None;
    let mut bar_clamp: Option<RevoluteJointSpec> = None;
    let mut bottom_bracket: Option<RevoluteJointSpec> = None;

    for joint in tree.joints() {
        if joint.role() != Some(JointRole::Active) {
            continue;
        }
        let parent_link = tree.link(&joint.parent().link).ok_or_else(|| {
            BikeError::InvalidInput(format!("joint {} missing parent link", joint.name()))
        })?;
        let child_link = tree.link(&joint.child().link).ok_or_else(|| {
            BikeError::InvalidInput(format!("joint {} missing child link", joint.name()))
        })?;
        let parent_frame = parent_link.frame(&joint.parent().frame).ok_or_else(|| {
            BikeError::InvalidInput(format!("joint {} missing parent frame", joint.name()))
        })?;
        let child_frame = child_link.frame(&joint.child().frame).ok_or_else(|| {
            BikeError::InvalidInput(format!("joint {} missing child frame", joint.name()))
        })?;
        let parent_feature = feature_name_from_frame(&joint.parent().frame).ok_or_else(|| {
            BikeError::InvalidInput(format!(
                "joint {} uses unknown feature frame {}",
                joint.name(),
                joint.parent().frame
            ))
        })?;

        let make_prismatic = || match joint.motion() {
            JointMotion::Prismatic {
                direction,
                min,
                max,
            } => Ok(PrismaticJointSpec {
                name: joint.name().to_owned(),
                parent_link: joint.parent().link.clone(),
                parent_feature,
                direction,
                min,
                max,
            }),
            _ => Err(BikeError::InvalidInput(format!(
                "joint {} must be prismatic",
                joint.name()
            ))),
        };
        let make_revolute = || match joint.motion() {
            JointMotion::Revolute { limits } => Ok(RevoluteJointSpec {
                name: joint.name().to_owned(),
                limits,
            }),
            _ => Err(BikeError::InvalidInput(format!(
                "joint {} must be revolute",
                joint.name()
            ))),
        };

        fn store_unique<T>(slot: &mut Option<T>, value: T, label: &str) -> Result<(), BikeError> {
            if slot.is_some() {
                return Err(BikeError::InvalidInput(format!(
                    "tree has multiple {label} active joints"
                )));
            }
            *slot = Some(value);
            Ok(())
        }

        match (parent_frame.data(), child_frame.data()) {
            (FeatureKind::SeatTubeBore { .. }, FeatureKind::SeatpostShaft { .. }) => {
                store_unique(&mut seat_insertion, make_prismatic()?, "seat insertion")?;
            }
            (FeatureKind::RailCradle { .. }, FeatureKind::ClampHeadPivot) => {
                store_unique(&mut saddle_tilt, make_revolute()?, "saddle tilt")?;
            }
            (FeatureKind::RailClamp { .. }, FeatureKind::SaddleRails { .. }) => {
                store_unique(&mut rail_offset, make_prismatic()?, "rail offset")?;
            }
            (FeatureKind::SpacerStack { .. }, FeatureKind::SteererClamp { .. }) => {
                store_unique(&mut stem_spacers, make_prismatic()?, "stem spacers")?;
            }
            (FeatureKind::BarClamp, FeatureKind::ClampedBar) => {
                store_unique(&mut bar_clamp, make_revolute()?, "bar clamp")?;
            }
            (
                FeatureKind::BbShell,
                FeatureKind::BbShellSeat {
                    rotation_limits: Some(_),
                },
            ) => {
                let rev = make_revolute()?;
                if rev.limits.is_none() {
                    return Err(BikeError::InvalidInput(format!(
                        "eccentric bottom bracket joint {} must carry rotation limits",
                        joint.name()
                    )));
                }
                store_unique(&mut bottom_bracket, rev, "bottom bracket")?;
            }
            _ => {
                return Err(BikeError::InvalidInput(format!(
                    "tree contains unsupported active joint {}",
                    joint.name()
                )));
            }
        }
    }

    let rear = match (seat_insertion, saddle_tilt, rail_offset) {
        (Some(seat_insertion), Some(saddle_tilt), Some(rail_offset)) => Some(RearTreeJoints {
            seat_insertion,
            saddle_tilt,
            rail_offset,
            saddle_rails_link: find_unique_feature_link(tree, FeatureName::SaddleRails)?.to_owned(),
            brp_link: find_unique_feature_link(tree, FeatureName::Brp)?.to_owned(),
        }),
        (None, None, None) => None,
        _ => {
            return Err(BikeError::InvalidInput(
                "tree has an incomplete rear fit joint chain".into(),
            ));
        }
    };

    let front = match (stem_spacers, bar_clamp) {
        (Some(stem_spacers), Some(bar_clamp)) => Some(FrontTreeJoints {
            stem_spacers,
            bar_clamp,
            hand_grip_link: find_unique_feature_link(tree, FeatureName::HandGrip)?.to_owned(),
        }),
        (None, None) => None,
        _ => {
            return Err(BikeError::InvalidInput(
                "tree has an incomplete front cockpit joint chain".into(),
            ));
        }
    };

    Ok(TreeFitTopology {
        rear,
        front,
        bottom_bracket,
    })
}

pub(crate) fn validate_dynamic_load(load: &BikeLoad) -> Result<(), BikeError> {
    if load.load_state() != LoadState::Dynamic {
        return Err(BikeError::LoadStateMismatch {
            expected: LoadState::Dynamic,
            actual: load.load_state(),
        });
    }
    Ok(())
}

pub(crate) fn validate_bb_angle(
    bb_joint: Option<&RevoluteJointSpec>,
    bb_angle: Option<Deg>,
) -> Result<Option<Deg>, BikeError> {
    match (bb_joint, bb_angle) {
        (Some(_), Some(angle)) => Ok(Some(angle)),
        (Some(_), None) => Err(BikeError::InvalidInput(
            "eccentric bottom bracket requires a bb_angle".into(),
        )),
        (None, Some(_)) => Err(BikeError::InvalidInput(
            "concentric bottom bracket does not accept a bb_angle".into(),
        )),
        (None, None) => Ok(None),
    }
}

pub(crate) fn default_angle_in_limits(limits: Option<(Deg, Deg)>) -> Deg {
    limits.map_or(Deg::ZERO, |(min, max)| Deg::ZERO.clamp(min, max))
}

pub(crate) fn default_distance_in_limits(min: Mm, max: Mm) -> Mm {
    Mm::ZERO.clamp(min, max)
}

pub(crate) fn normalize_angle_into_limits(
    joint: &RevoluteJointSpec,
    angle: Deg,
) -> Result<Deg, BikeError> {
    let wrapped = angle.wrapped();
    let Some((min, max)) = joint.limits else {
        return Ok(wrapped);
    };
    let shift_turns = ((min.value() - FIT_ANGLE_TOLERANCE_DEG - wrapped.value()) / 360.0).ceil();
    let candidate = wrapped.value() + shift_turns * 360.0;
    if candidate >= min.value() - FIT_ANGLE_TOLERANCE_DEG
        && candidate <= max.value() + FIT_ANGLE_TOLERANCE_DEG
    {
        Ok(Deg::try_new(candidate.clamp(min.value(), max.value()))?)
    } else {
        Err(BikeError::OutOfBounds {
            field: "revolute_joint_angle",
            value: wrapped.value(),
            min: min.value(),
            max: max.value(),
        })
    }
}

pub(crate) fn build_tree_configuration(
    topology: &TreeFitTopology,
    rear_values: Option<(Mm, Deg, Mm)>,
    front_values: Option<(Mm, Deg)>,
    bb_angle: Option<Deg>,
) -> Result<Configuration, BikeError> {
    let mut entries = Vec::new();
    if let Some(rear) = &topology.rear {
        let (ins, tilt, rail) = rear_values.unwrap_or((
            rear.seat_insertion.min,
            default_angle_in_limits(rear.saddle_tilt.limits),
            default_distance_in_limits(rear.rail_offset.min, rear.rail_offset.max),
        ));
        entries.push((rear.seat_insertion.name.clone(), JointValue::Distance(ins)));
        entries.push((rear.saddle_tilt.name.clone(), JointValue::Angle(tilt)));
        entries.push((rear.rail_offset.name.clone(), JointValue::Distance(rail)));
    }
    if let Some(front) = &topology.front {
        let (spacers, bar) = front_values.unwrap_or((
            front.stem_spacers.min,
            default_angle_in_limits(front.bar_clamp.limits),
        ));
        entries.push((
            front.stem_spacers.name.clone(),
            JointValue::Distance(spacers),
        ));
        entries.push((front.bar_clamp.name.clone(), JointValue::Angle(bar)));
    }
    if let Some(bb) = &topology.bottom_bracket {
        let angle = bb_angle.ok_or_else(|| {
            BikeError::InvalidInput("eccentric bottom bracket requires a bb_angle".into())
        })?;
        entries.push((bb.name.clone(), JointValue::Angle(angle)));
    }
    Ok(Configuration::new(entries)?)
}

pub(crate) fn solve_saddle_tilt(
    tree: &Tree<FeatureKind>,
    topology: &TreeFitTopology,
    load: &BikeLoad,
    rail_pitch: Deg,
    bb_angle: Option<Deg>,
) -> Result<Deg, BikeError> {
    let rear = topology.rear.as_ref().ok_or_else(|| {
        BikeError::InvalidInput("tree is missing rear saddle/seatpost fit joints".into())
    })?;
    let probe_tilt = default_angle_in_limits(rear.saddle_tilt.limits);
    let probe_cfg = build_tree_configuration(
        topology,
        Some((
            rear.seat_insertion.min,
            probe_tilt,
            default_distance_in_limits(rear.rail_offset.min, rear.rail_offset.max),
        )),
        None,
        bb_angle,
    )?;
    let probe = place_on_ground(tree, &probe_cfg, load)?;
    let probe_rails = probe.feature_pose(&rear.saddle_rails_link, FeatureName::SaddleRails)?;
    let raw_tilt = probe_tilt.checked_add(Heading::new(rail_pitch) - probe_rails.heading())?;
    normalize_angle_into_limits(&rear.saddle_tilt, raw_tilt)
}

pub(crate) fn solve_bar_clamp(
    tree: &Tree<FeatureKind>,
    topology: &TreeFitTopology,
    load: &BikeLoad,
    bar_heading: Heading<World>,
    bb_angle: Option<Deg>,
) -> Result<Deg, BikeError> {
    let front = topology.front.as_ref().ok_or_else(|| {
        BikeError::InvalidInput("tree is missing front cockpit fit joints".into())
    })?;
    let probe_clamp = default_angle_in_limits(front.bar_clamp.limits);
    let probe_cfg = build_tree_configuration(
        topology,
        None,
        Some((front.stem_spacers.min, probe_clamp)),
        bb_angle,
    )?;
    let probe = place_on_ground(tree, &probe_cfg, load)?;
    let probe_grip = probe.feature_pose(&front.hand_grip_link, FeatureName::HandGrip)?;
    let raw_clamp = probe_clamp.checked_add(bar_heading - probe_grip.heading())?;
    normalize_angle_into_limits(&front.bar_clamp, raw_clamp)
}

/// Exact reachability of BRP on the fixed-height circle centered at the BB spindle.
#[derive(Copy, Clone, Debug, PartialEq)]
pub enum BrpArcReach {
    InRange {
        min_brp_angle: BrpAngle,
        max_brp_angle: BrpAngle,
    },
    HeightOutOfRange {
        miss: Mm,
    },
}

/// Exact 2D convex BRP parallelogram spanned by seatpost insertion and saddle rail offset,
/// expressed relative to the dynamic BB spindle.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct BrpParallelogram {
    origin: Vector<World>,
    ins_heading: Heading<World>,
    rail_heading: Heading<World>,
    ins_range: (Mm, Mm),
    rail_range: (Mm, Mm),
    corners: [Vector<World>; 4],
}

impl BrpParallelogram {
    /// Derives the exact spindle-relative BRP parallelogram directly from a kinematic tree.
    pub fn from_tree(
        tree: &Tree<FeatureKind>,
        load: &BikeLoad,
        rail_pitch: Deg,
        bb_angle: Option<Deg>,
    ) -> Result<Self, BikeError> {
        validate_dynamic_load(load)?;
        let topology = discover_tree_topology(tree)?;
        let checked_bb = validate_bb_angle(topology.bottom_bracket.as_ref(), bb_angle)?;
        let saddle_tilt = solve_saddle_tilt(tree, &topology, load, rail_pitch, checked_bb)?;
        Self::from_topology(tree, &topology, load, saddle_tilt, checked_bb)
    }

    pub(crate) fn from_topology(
        tree: &Tree<FeatureKind>,
        topology: &TreeFitTopology,
        load: &BikeLoad,
        saddle_tilt: Deg,
        bb_angle: Option<Deg>,
    ) -> Result<Self, BikeError> {
        let rear = topology.rear.as_ref().ok_or_else(|| {
            BikeError::InvalidInput("tree is missing rear saddle/seatpost fit joints".into())
        })?;

        let ins_range = (rear.seat_insertion.min, rear.seat_insertion.max);
        let rail_range = (rear.rail_offset.min, rear.rail_offset.max);

        let place_corner = |ins: Mm,
                            rail: Mm|
         -> Result<(GroundPlacement, Vector<World>), BikeError> {
            let cfg =
                build_tree_configuration(topology, Some((ins, saddle_tilt, rail)), None, bb_angle)?;
            let ground = place_on_ground(tree, &cfg, load)?;
            let frame = fit_frame(&ground)?;
            let brp_pt = ground.feature_point(&rear.brp_link, FeatureName::Brp)?;
            let offset = frame.offset_to(brp_pt)?.vector();
            Ok((ground, offset))
        };

        let (ground0, c0) = place_corner(ins_range.0, rail_range.0)?;
        let (_, c1) = place_corner(ins_range.1, rail_range.0)?;
        let (_, c2) = place_corner(ins_range.1, rail_range.1)?;
        let (_, c3) = place_corner(ins_range.0, rail_range.1)?;

        let ins_heading = slide_heading_in_world(&ground0, &rear.seat_insertion)?;
        let rail_heading = slide_heading_in_world(&ground0, &rear.rail_offset)?;

        if Vector::along(rail_heading, Mm::from_const(1.0))
            .decompose_along(ins_heading, rail_heading)
            .is_none()
        {
            return Err(BikeError::InvalidInput(
                "saddle rail pitch is parallel to the seat axis".into(),
            ));
        }

        Ok(Self {
            origin: c0,
            ins_heading,
            rail_heading,
            ins_range,
            rail_range,
            corners: [c0, c1, c2, c3],
        })
    }

    #[must_use]
    pub(crate) fn translate(self, delta: Vector<World>) -> Self {
        Self {
            origin: self.origin + delta,
            ins_heading: self.ins_heading,
            rail_heading: self.rail_heading,
            ins_range: self.ins_range,
            rail_range: self.rail_range,
            corners: self.corners.map(|c| c + delta),
        }
    }

    pub(crate) const fn headings(&self) -> (Heading<World>, Heading<World>) {
        (self.ins_heading, self.rail_heading)
    }

    pub const fn corners(&self) -> [Vector<World>; 4] {
        self.corners
    }

    pub const fn insertion_range(&self) -> (Mm, Mm) {
        self.ins_range
    }

    pub const fn rail_range(&self) -> (Mm, Mm) {
        self.rail_range
    }

    pub fn solve_unclamped(&self, target_brp_offset: Vector<World>) -> Option<(Mm, Mm)> {
        let (d_ins, d_rail) = (target_brp_offset - self.origin)
            .decompose_along(self.ins_heading, self.rail_heading)?;
        Some((
            self.ins_range.0.checked_add(d_ins).ok()?,
            self.rail_range.0.checked_add(d_rail).ok()?,
        ))
    }

    pub fn solve_exact(&self, target_brp_offset: Vector<World>) -> Option<(Mm, Mm)> {
        let (ins, rail) = self.solve_unclamped(target_brp_offset)?;
        if ins.value() >= self.ins_range.0.value() - FIT_BOUND_TOLERANCE_MM
            && ins.value() <= self.ins_range.1.value() + FIT_BOUND_TOLERANCE_MM
            && rail.value() >= self.rail_range.0.value() - FIT_BOUND_TOLERANCE_MM
            && rail.value() <= self.rail_range.1.value() + FIT_BOUND_TOLERANCE_MM
        {
            Some((
                ins.clamp(self.ins_range.0, self.ins_range.1),
                rail.clamp(self.rail_range.0, self.rail_range.1),
            ))
        } else {
            None
        }
    }

    pub fn contains(&self, target_brp_offset: Vector<World>) -> bool {
        self.solve_exact(target_brp_offset).is_some()
    }

    fn contains_strict(&self, target_brp_offset: Vector<World>) -> bool {
        let Some((ins, rail)) = self.solve_unclamped(target_brp_offset) else {
            return false;
        };
        ins >= self.ins_range.0
            && ins <= self.ins_range.1
            && rail >= self.rail_range.0
            && rail <= self.rail_range.1
    }

    /// Exact analytical intersection between the BRP parallelogram and the
    /// circle centered at the BB spindle of radius `height`.
    pub fn intersect_height(&self, height: Mm) -> BrpArcReach {
        let r = height.value();
        if r <= 0.0 {
            return BrpArcReach::HeightOutOfRange { miss: height };
        }
        let roundoff = 4.0 * (r - f64::from_bits(r.to_bits() - 1));
        let ref_heading = self.corners[0]
            .heading()
            .unwrap_or_else(|| Heading::new(Deg::from_const(90.0)));

        let mut nearest = f64::INFINITY;
        let mut farthest = 0.0_f64;
        let mut crossings: Vec<f64> = Vec::new();
        let mut push_crossing = |radial: Vector<World>| {
            if let Some(h) = radial.heading() {
                crossings.push((h - ref_heading).wrapped().value());
            }
        };

        for i in 0..4 {
            let start = self.corners[i];
            let end = self.corners[(i + 1) % 4];
            let start_h = start.norm().value();
            let end_h = end.norm().value();
            farthest = farthest.max(start_h);
            let start_on = (start_h - r).abs() <= roundoff;
            let end_on = (end_h - r).abs() <= roundoff;
            if start_on {
                push_crossing(start);
            }
            let edge = end - start;
            let length = edge.norm().value();
            if length == 0.0 {
                nearest = nearest.min(start_h);
                continue;
            }
            let dir = edge.scale(1.0 / length);
            let proj = (-start).dot(dir);
            let closest = (start + dir.scale(proj.clamp(0.0, length))).norm().value();
            nearest = nearest.min(closest);

            if r < closest - roundoff || r > start_h.max(end_h) + roundoff {
                continue;
            }
            let line_dist = (start + dir.scale(proj)).norm().value();
            let mut push_interior = |along: f64| {
                if along > roundoff && along < length - roundoff {
                    push_crossing(start + dir.scale(along));
                }
            };
            if (r - line_dist).abs() <= roundoff {
                if !start_on && !end_on {
                    push_interior(proj);
                }
                continue;
            }
            match (start_on, end_on) {
                (true, true) => {}
                (true, false) => push_interior(2.0 * proj),
                (false, true) => push_interior(2.0 * proj - length),
                (false, false) => {
                    let half_chord = (r - line_dist).sqrt() * (r + line_dist).sqrt();
                    push_interior(proj - half_chord);
                    push_interior(proj + half_chord);
                }
            }
        }

        if self.contains_strict(Vector::new(Mm::ZERO, Mm::ZERO)) {
            nearest = 0.0;
        }
        if r < nearest - roundoff {
            return BrpArcReach::HeightOutOfRange {
                miss: Mm::try_new(r - nearest).expect("nearest is finite"),
            };
        }
        if r > farthest + roundoff {
            return BrpArcReach::HeightOutOfRange {
                miss: Mm::try_new(r - farthest).expect("farthest is finite"),
            };
        }

        crossings.sort_by(f64::total_cmp);
        crossings.dedup_by(|a, b| (*a - *b).abs() <= 1e-12);

        let mut front_delta = -180.0;
        let mut rear_delta = 180.0;
        let mut found_gap = false;
        if !crossings.is_empty() {
            for idx in 0..crossings.len() {
                let before = crossings[idx];
                let next = crossings[(idx + 1) % crossings.len()];
                let after = if idx + 1 == crossings.len() {
                    next + 360.0
                } else {
                    next
                };
                let mid_heading = ref_heading
                    .turn(Deg::try_new((before + after) / 2.0).expect("crossings are finite"));
                let midpoint = Vector::along(mid_heading, height);
                if self.contains_strict(midpoint) {
                    continue;
                }
                if found_gap {
                    // Tangency/multi-gap fallback shouldn't happen on convex parallelograms;
                    // keep first interval defensively.
                    continue;
                }
                found_gap = true;
                front_delta = next;
                rear_delta = before;
                if rear_delta < front_delta {
                    rear_delta += 360.0;
                }
                if (front_delta + rear_delta) / 2.0 >= 180.0 {
                    front_delta -= 360.0;
                    rear_delta -= 360.0;
                }
            }
        }

        let min_heading = ref_heading
            .deg()
            .checked_add(Deg::try_new(front_delta).expect("front_delta is finite"))
            .expect("min_heading is finite");
        let max_heading = ref_heading
            .deg()
            .checked_add(Deg::try_new(rear_delta).expect("rear_delta is finite"))
            .expect("max_heading is finite");
        BrpArcReach::InRange {
            min_brp_angle: BrpAngle::from_ccw_heading(max_heading),
            max_brp_angle: BrpAngle::from_ccw_heading(min_heading),
        }
    }
}

/// One discrete `(tree_index, spacers)` cockpit step evaluated against a target grip offset.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct CockpitStep {
    pub tree_index: usize,
    pub spacers: Mm,
    pub placed_grip_offset: Vector<World>,
    pub grip_error: Vector<World>,
}

/// Factual base grip position and discrete steerer-spacer axis for one tree in [`CockpitReach`].
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct CockpitStemAxis {
    pub tree_index: usize,
    pub base_grip_offset: Vector<World>,
    pub spacer_heading: Heading<World>,
    pub min_spacers: Mm,
    pub max_spacers: Mm,
    pub last_spacer_idx: usize,
}

pub(crate) fn validate_spacer_step(step: Mm) -> Result<(), BikeError> {
    if step < MIN_SPACER_STEP {
        return Err(BikeError::InvalidInput(format!(
            "spacer step must be at least {MIN_SPACER_STEP}, got {step}"
        )));
    }
    Ok(())
}

pub(crate) fn compute_last_spacer_idx(min: Mm, max: Mm, step: Mm) -> Result<usize, BikeError> {
    validate_spacer_step(step)?;
    let span = max.value() - min.value();
    if span <= 0.0 {
        return Ok(0);
    }
    if span / step.value() > 1_000_000.0 {
        return Err(BikeError::InvalidInput(
            "spacer step is too small for the spacer travel range".into(),
        ));
    }
    let mut last = ((span + FIT_BOUND_TOLERANCE_MM) / step.value()).floor() as usize;
    while last > 0 && (last as f64) * step.value() > span + FIT_BOUND_TOLERANCE_MM {
        last -= 1;
    }
    while let Some(next) = last.checked_add(1)
        && (next as f64) * step.value() <= span + FIT_BOUND_TOLERANCE_MM
    {
        last = next;
    }
    Ok(last)
}

pub(crate) fn spacer_stack_at(min: Mm, max: Mm, step: Mm, idx: usize) -> Mm {
    step.checked_mul(idx as f64)
        .and_then(|offset| min.checked_add(offset))
        .map_or(max, |stack| stack.min(max))
}

/// Exact front-cockpit reachability across a set of assembled trees and discrete spacer steps.
///
/// Layer 2 computes all factual steps and workspace segments without choosing one
/// "best" stem or spacer stack; acceptance regions and preference ranking belong to Layer 3 (`analysis`).
#[derive(Clone, Debug)]
pub struct CockpitReach {
    spacer_step: Mm,
    axes: Vec<CockpitStemAxis>,
}

impl CockpitReach {
    /// Builds exact cockpit reachability from one or more kinematic trees (e.g. one per stem).
    pub fn from_trees(
        trees: &[Tree<FeatureKind>],
        load: &BikeLoad,
        bar_heading: Heading<World>,
        bb_angle: Option<Deg>,
        spacer_step: Mm,
    ) -> Result<Self, BikeError> {
        validate_dynamic_load(load)?;
        if trees.is_empty() {
            return Err(BikeError::InvalidInput(
                "cockpit reach requires at least one tree".into(),
            ));
        }
        validate_spacer_step(spacer_step)?;

        let mut axes = Vec::with_capacity(trees.len());
        for (tree_index, tree) in trees.iter().enumerate() {
            let topology = discover_tree_topology(tree)?;
            let checked_bb = validate_bb_angle(topology.bottom_bracket.as_ref(), bb_angle)?;
            let front = topology.front.as_ref().ok_or_else(|| {
                BikeError::InvalidInput("tree is missing front cockpit fit joints".into())
            })?;
            let bar_clamp = solve_bar_clamp(tree, &topology, load, bar_heading, checked_bb)?;
            let cfg = build_tree_configuration(
                &topology,
                None,
                Some((front.stem_spacers.min, bar_clamp)),
                checked_bb,
            )?;
            let ground = place_on_ground(tree, &cfg, load)?;
            let frame = fit_frame(&ground)?;
            let grip_pt = ground.feature_point(&front.hand_grip_link, FeatureName::HandGrip)?;
            let base_grip_offset = frame.offset_to(grip_pt)?.vector();

            let spacer_heading = slide_heading_in_world(&ground, &front.stem_spacers)?;
            let min_spacers = front.stem_spacers.min;
            let max_spacers = front.stem_spacers.max;
            let last_spacer_idx = compute_last_spacer_idx(min_spacers, max_spacers, spacer_step)?;

            axes.push(CockpitStemAxis {
                tree_index,
                base_grip_offset,
                spacer_heading,
                min_spacers,
                max_spacers,
                last_spacer_idx,
            });
        }

        Ok(Self { spacer_step, axes })
    }

    /// Discrete spacer step size in millimeters used when generating steps.
    pub const fn spacer_step(&self) -> Mm {
        self.spacer_step
    }

    /// Factual linear steerer-spacer axes and discrete step limits for every tree.
    pub fn stem_axes(&self) -> &[CockpitStemAxis] {
        &self.axes
    }

    /// Exact `[min_spacers, max_spacers]` grip line segments in spindle-relative coordinates.
    pub fn stem_segments(&self) -> Vec<(usize, Vector<World>, Vector<World>)> {
        self.axes
            .iter()
            .map(|a| {
                let span = a.max_spacers.checked_sub(a.min_spacers).unwrap_or(Mm::ZERO);
                let top = a.base_grip_offset + Vector::along(a.spacer_heading, span);
                (a.tree_index, a.base_grip_offset, top)
            })
            .collect()
    }

    fn step_for_axis(
        &self,
        axis: &CockpitStemAxis,
        idx: usize,
        target_grip_offset: Vector<World>,
    ) -> CockpitStep {
        let spacers = spacer_stack_at(axis.min_spacers, axis.max_spacers, self.spacer_step, idx);
        let travel = spacers.checked_sub(axis.min_spacers).unwrap_or(Mm::ZERO);
        let placed_grip_offset = axis.base_grip_offset + Vector::along(axis.spacer_heading, travel);
        let grip_error = placed_grip_offset - target_grip_offset;
        CockpitStep {
            tree_index: axis.tree_index,
            spacers,
            placed_grip_offset,
            grip_error,
        }
    }

    /// Evaluates every discrete `(tree_index, spacers)` combination against `target_grip_offset`.
    pub fn all_steps(&self, target_grip_offset: Vector<World>) -> Vec<CockpitStep> {
        let mut out = Vec::new();
        for axis in &self.axes {
            for idx in 0..=axis.last_spacer_idx {
                out.push(self.step_for_axis(axis, idx, target_grip_offset));
            }
        }
        out
    }

    /// Evaluates the two discrete spacer steps on `tree_index` bracketing `travel_from_min`
    /// along the steerer axis (`floor` and `ceil`, clamped to `[0, last_spacer_idx]`).
    pub fn bracketing_steps(
        &self,
        tree_index: usize,
        travel_from_min: Mm,
        target_grip_offset: Vector<World>,
    ) -> Result<[CockpitStep; 2], BikeError> {
        let axis = self.axes.get(tree_index).ok_or_else(|| {
            BikeError::InvalidInput(format!("cockpit reach has no tree at index {tree_index}"))
        })?;
        let below_f = (travel_from_min.value() / self.spacer_step.value()).floor();
        let below = if below_f.is_finite() && below_f >= 0.0 {
            (below_f as usize).min(axis.last_spacer_idx)
        } else {
            0
        };
        let above = (below + 1).min(axis.last_spacer_idx);
        Ok([
            self.step_for_axis(axis, below, target_grip_offset),
            self.step_for_axis(axis, above, target_grip_offset),
        ])
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn bounded_joint(min: f64, max: f64) -> RevoluteJointSpec {
        RevoluteJointSpec {
            name: "test_clamp".into(),
            limits: Some((Deg::try_new(min).unwrap(), Deg::try_new(max).unwrap())),
        }
    }

    #[test]
    fn normalize_angle_into_limits_handles_boundary_tolerances_and_wraparound() {
        let joint = bounded_joint(-10.0, 10.0);
        // Just below min within tolerance must clamp to min, not wrap by +360 deg.
        let slightly_below =
            normalize_angle_into_limits(&joint, Deg::try_new(-10.0 - 5e-10).unwrap()).unwrap();
        assert_eq!(slightly_below, Deg::from_const(-10.0));

        // Positive bounds excluding 0 deg must also clamp cleanly just below min.
        let positive_joint = bounded_joint(10.0, 30.0);
        let pos_slightly_below =
            normalize_angle_into_limits(&positive_joint, Deg::try_new(10.0 - 5e-10).unwrap())
                .unwrap();
        assert_eq!(pos_slightly_below, Deg::from_const(10.0));

        // Slightly above max within tolerance must clamp to max.
        let slightly_above =
            normalize_angle_into_limits(&joint, Deg::try_new(10.0 + 5e-10).unwrap()).unwrap();
        assert_eq!(slightly_above, Deg::from_const(10.0));

        // Strictly outside tolerance must be rejected with OutOfBounds.
        assert!(matches!(
            normalize_angle_into_limits(&joint, Deg::try_new(-10.0 - 1e-6).unwrap()).unwrap_err(),
            BikeError::OutOfBounds { .. }
        ));
        assert!(matches!(
            normalize_angle_into_limits(&joint, Deg::try_new(10.0 + 1e-6).unwrap()).unwrap_err(),
            BikeError::OutOfBounds { .. }
        ));

        // Ranges crossing +-180 deg must map wrapped angles into the interval.
        let across_180 = bounded_joint(160.0, 200.0);
        let mapped = normalize_angle_into_limits(&across_180, Deg::from_const(-170.0)).unwrap();
        assert_eq!(mapped, Deg::from_const(190.0));
    }
}
