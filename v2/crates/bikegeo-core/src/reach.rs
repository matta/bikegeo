//! Exact 2D reachability geometry derived directly from kinematic trees.

#![expect(
    missing_docs,
    clippy::missing_errors_doc,
    clippy::missing_panics_doc,
    reason = "not yet documented"
)]

use crate::assembly::{
    BikeLoad, GroundPlacement, find_unique_feature_link, fit_frame, place_on_ground,
};
use crate::error::BikeError;
use crate::features::{FeatureKind, FeatureName};
use crate::geometry::{Heading, PlacedPoint, Vector, World};
use crate::load_state::LoadState;
use crate::units::{BrpAngle, Deg, Mm};
use kinematics::{Configuration, JointMotion, JointRole, JointValue, SlideDirection, Tree};

/// Tolerance matching v1 `fitBoundTolMm` so analytical reachability agrees with
/// forward placement and discrete coverage at hardware limits.
pub const FIT_BOUND_TOL_MM: f64 = 1e-9;

/// Dimensionless tolerance on normalized grip-oval radius `r <= 1 + FIT_OVAL_TOL`.
pub const FIT_OVAL_TOL: f64 = 1e-9;

/// Degree tolerance on bounded revolute clamp angles matching hardware limits.
pub const FIT_ANGLE_TOL_DEG: f64 = 1e-9;

/// Minimum discrete stem-spacer step permitted for fit and reach evaluation.
pub const MIN_SPACER_STEP: Mm = Mm::from_const(1.0);

/// Elliptical HandGrip acceptance region centered on the target HandGrip.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct GripOval {
    pub semi_minor: Mm,
    pub semi_major: Mm,
    pub major_axis_heading: Heading<World>,
}

impl GripOval {
    /// Rejects non-positive semi-axes.
    pub fn validate(self) -> Result<(), BikeError> {
        if self.semi_minor <= Mm::ZERO || self.semi_major <= Mm::ZERO {
            return Err(BikeError::InvalidInput(
                "grip oval semi-axes must be positive".into(),
            ));
        }
        Ok(())
    }

    /// Normalizes `placed` relative to `center` against the oval semi-axes.
    ///
    /// # Errors
    ///
    /// Rejects non-dynamic [`PlacedPoint`]s or non-positive semi-axes.
    pub fn normalized_radius(
        self,
        center: PlacedPoint,
        placed: PlacedPoint,
    ) -> Result<f64, BikeError> {
        if center.load_state() != LoadState::Dynamic {
            return Err(BikeError::LoadStateMismatch {
                expected: LoadState::Dynamic,
                actual: center.load_state(),
            });
        }
        if placed.load_state() != LoadState::Dynamic {
            return Err(BikeError::LoadStateMismatch {
                expected: LoadState::Dynamic,
                actual: placed.load_state(),
            });
        }
        self.validate()?;
        Ok(self.normalized_delta(placed.point() - center.point()))
    }

    /// Normalizes a spindle-relative `placed_offset` relative to `target_offset`.
    ///
    /// # Errors
    ///
    /// Rejects non-positive semi-axes.
    pub fn normalized_radius_offset(
        self,
        target_offset: Vector<World>,
        placed_offset: Vector<World>,
    ) -> Result<f64, BikeError> {
        self.validate()?;
        Ok(self.normalized_delta(placed_offset - target_offset))
    }

    fn normalized_delta(self, delta: Vector<World>) -> f64 {
        let major_dir = Vector::along(self.major_axis_heading, Mm::from_const(1.0));
        let minor_dir = Vector::along(
            self.major_axis_heading.turn(Deg::from_const(-90.0)),
            Mm::from_const(1.0),
        );
        let minor = delta.dot(minor_dir) / self.semi_minor.value();
        let major = delta.dot(major_dir) / self.semi_major.value();
        minor.hypot(major)
    }
}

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

fn feature_name_from_frame(frame: &str) -> Option<FeatureName> {
    match frame {
        "rear_axle" => Some(FeatureName::RearAxle),
        "bb_shell" => Some(FeatureName::BbShell),
        "bb_shell_seat" => Some(FeatureName::BbShellSeat),
        "bb_spindle" => Some(FeatureName::BbSpindle),
        "seat_tube_axis" => Some(FeatureName::SeatTubeAxis),
        "collar" => Some(FeatureName::Collar),
        "head_tube_top" => Some(FeatureName::HeadTubeTop),
        "head_tube_bottom" => Some(FeatureName::HeadTubeBottom),
        "crown_race" => Some(FeatureName::CrownRace),
        "fork_stanchions" => Some(FeatureName::ForkStanchions),
        "fork_lowers" => Some(FeatureName::ForkLowers),
        "front_axle" => Some(FeatureName::FrontAxle),
        "wheel_hub" => Some(FeatureName::WheelHub),
        "seatpost_shaft_bottom" => Some(FeatureName::SeatpostShaftBottom),
        "seatpost_linkage_base" => Some(FeatureName::SeatpostLinkageBase),
        "seatpost_linkage_slider" => Some(FeatureName::SeatpostLinkageSlider),
        "seatpost_cradle" => Some(FeatureName::SeatpostCradle),
        "saddle_clamp_head_pivot" => Some(FeatureName::SaddleClampHeadPivot),
        "saddle_rail_clamp" => Some(FeatureName::SaddleRailClamp),
        "saddle_rails" => Some(FeatureName::SaddleRails),
        "brp" => Some(FeatureName::Brp),
        "sit_bones" => Some(FeatureName::SitBones),
        "handlebar_clamp" => Some(FeatureName::HandlebarClamp),
        "hand_grip" => Some(FeatureName::HandGrip),
        "lower_cup_head_tube_seat" => Some(FeatureName::LowerCupHeadTubeSeat),
        "lower_cup_crown_race_seat" => Some(FeatureName::LowerCupCrownRaceSeat),
        "upper_headset_head_tube_seat" => Some(FeatureName::UpperHeadsetHeadTubeSeat),
        "upper_headset_top" => Some(FeatureName::UpperHeadsetTop),
        "steerer_clamp_bottom" => Some(FeatureName::SteererClampBottom),
        "steerer_clamp_top" => Some(FeatureName::SteererClampTop),
        "bar_clamp" => Some(FeatureName::BarClamp),
        _ => None,
    }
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
    let shift_turns = ((min.value() - FIT_ANGLE_TOL_DEG - wrapped.value()) / 360.0).ceil();
    let candidate = wrapped.value() + shift_turns * 360.0;
    if candidate >= min.value() - FIT_ANGLE_TOL_DEG && candidate <= max.value() + FIT_ANGLE_TOL_DEG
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
        if ins.value() >= self.ins_range.0.value() - FIT_BOUND_TOL_MM
            && ins.value() <= self.ins_range.1.value() + FIT_BOUND_TOL_MM
            && rail.value() >= self.rail_range.0.value() - FIT_BOUND_TOL_MM
            && rail.value() <= self.rail_range.1.value() + FIT_BOUND_TOL_MM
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

/// One discrete `(tree_index, spacers)` cockpit evaluation against a target grip offset.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct CockpitStep {
    pub tree_index: usize,
    pub spacers: Mm,
    pub grip_oval_r: f64,
    pub placed_grip_offset: Vector<World>,
    pub grip_error: Vector<World>,
}

#[derive(Copy, Clone, Debug)]
struct NormalPt {
    minor: f64,
    major: f64,
}

#[derive(Copy, Clone, Debug)]
struct CockpitTreeEntry {
    tree_index: usize,
    base_grip_offset: Vector<World>,
    base_norm: NormalPt,
    spacer_heading: Heading<World>,
    spacer_per_mm: NormalPt,
    spacer_per_mm_sq: f64,
    min_spacers: Mm,
    max_spacers: Mm,
    spacer_span: Mm,
    last_spacer_idx: usize,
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
    let mut last = ((span + FIT_BOUND_TOL_MM) / step.value()).floor() as usize;
    while last > 0 && (last as f64) * step.value() > span + FIT_BOUND_TOL_MM {
        last -= 1;
    }
    while let Some(next) = last.checked_add(1)
        && (next as f64) * step.value() <= span + FIT_BOUND_TOL_MM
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
/// "best" stem or spacer stack; preference ranking belongs to Layer 3 (`analysis`).
#[derive(Clone, Debug)]
pub struct CockpitReach {
    grip_oval: GripOval,
    minor_per_mm: Vector<World>,
    major_per_mm: Vector<World>,
    spacer_step: Mm,
    entries: Vec<CockpitTreeEntry>,
}

impl CockpitReach {
    /// Builds exact cockpit reachability from one or more kinematic trees (e.g. one per stem).
    pub fn from_trees(
        trees: &[Tree<FeatureKind>],
        load: &BikeLoad,
        bar_heading: Heading<World>,
        bb_angle: Option<Deg>,
        spacer_step: Mm,
        grip_oval: GripOval,
    ) -> Result<Self, BikeError> {
        validate_dynamic_load(load)?;
        if trees.is_empty() {
            return Err(BikeError::InvalidInput(
                "cockpit reach requires at least one tree".into(),
            ));
        }
        validate_spacer_step(spacer_step)?;
        grip_oval.validate()?;

        let major_per_mm = Vector::along(
            grip_oval.major_axis_heading,
            Mm::try_new(1.0 / grip_oval.semi_major.value())?,
        );
        let minor_per_mm = Vector::along(
            grip_oval.major_axis_heading.turn(Deg::from_const(-90.0)),
            Mm::try_new(1.0 / grip_oval.semi_minor.value())?,
        );
        let normalize = |v: Vector<World>| NormalPt {
            minor: v.dot(minor_per_mm),
            major: v.dot(major_per_mm),
        };

        let mut entries = Vec::with_capacity(trees.len());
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
            let base_norm = normalize(base_grip_offset);

            let spacer_heading = slide_heading_in_world(&ground, &front.stem_spacers)?;
            let spacer_per_mm = normalize(Vector::along(spacer_heading, Mm::from_const(1.0)));
            let spacer_per_mm_sq = spacer_per_mm.minor * spacer_per_mm.minor
                + spacer_per_mm.major * spacer_per_mm.major;
            let min_spacers = front.stem_spacers.min;
            let max_spacers = front.stem_spacers.max;
            let spacer_span = max_spacers.checked_sub(min_spacers)?;
            let last_spacer_idx = compute_last_spacer_idx(min_spacers, max_spacers, spacer_step)?;

            entries.push(CockpitTreeEntry {
                tree_index,
                base_grip_offset,
                base_norm,
                spacer_heading,
                spacer_per_mm,
                spacer_per_mm_sq,
                min_spacers,
                max_spacers,
                spacer_span,
                last_spacer_idx,
            });
        }

        Ok(Self {
            grip_oval,
            minor_per_mm,
            major_per_mm,
            spacer_step,
            entries,
        })
    }

    /// Exact `[min_spacers, max_spacers]` grip line segments in spindle-relative coordinates.
    pub fn stem_segments(&self) -> Vec<(usize, Vector<World>, Vector<World>)> {
        self.entries
            .iter()
            .map(|e| {
                let top = e.base_grip_offset + Vector::along(e.spacer_heading, e.spacer_span);
                (e.tree_index, e.base_grip_offset, top)
            })
            .collect()
    }

    fn step_for_entry(
        &self,
        entry: &CockpitTreeEntry,
        idx: usize,
        target_grip_offset: Vector<World>,
    ) -> CockpitStep {
        let spacers = spacer_stack_at(entry.min_spacers, entry.max_spacers, self.spacer_step, idx);
        let travel = spacers.checked_sub(entry.min_spacers).unwrap_or(Mm::ZERO);
        let placed_grip_offset =
            entry.base_grip_offset + Vector::along(entry.spacer_heading, travel);
        let grip_error = placed_grip_offset - target_grip_offset;
        let grip_oval_r = self.grip_oval.normalized_delta(grip_error);
        CockpitStep {
            tree_index: entry.tree_index,
            spacers,
            grip_oval_r,
            placed_grip_offset,
            grip_error,
        }
    }

    /// Evaluates every discrete `(tree_index, spacers)` combination against `target_grip_offset`.
    pub fn all_steps(&self, target_grip_offset: Vector<World>) -> Vec<CockpitStep> {
        let mut out = Vec::new();
        for entry in &self.entries {
            for idx in 0..=entry.last_spacer_idx {
                out.push(self.step_for_entry(entry, idx, target_grip_offset));
            }
        }
        out
    }

    /// Returns every discrete `(tree_index, spacers)` combination inside the `GripOval`.
    pub fn passing_steps(&self, target_grip_offset: Vector<World>) -> Vec<CockpitStep> {
        self.all_steps(target_grip_offset)
            .into_iter()
            .filter(|step| step.grip_oval_r <= 1.0 + FIT_OVAL_TOL)
            .collect()
    }

    /// Reports whether any discrete `(tree_index, spacers)` combination lands inside `GripOval`.
    pub fn hand_reachable(&self, target_grip_offset: Vector<World>) -> bool {
        let target_norm = NormalPt {
            minor: target_grip_offset.dot(self.minor_per_mm),
            major: target_grip_offset.dot(self.major_per_mm),
        };
        for entry in &self.entries {
            let d_minor = entry.base_norm.minor - target_norm.minor;
            let d_major = entry.base_norm.major - target_norm.major;
            let ideal_travel = if entry.spacer_per_mm_sq > 0.0 {
                -(d_minor * entry.spacer_per_mm.minor + d_major * entry.spacer_per_mm.major)
                    / entry.spacer_per_mm_sq
            } else {
                0.0
            };
            let below_f = (ideal_travel / self.spacer_step.value()).floor();
            let below = if below_f.is_finite() && below_f >= 0.0 {
                (below_f as usize).min(entry.last_spacer_idx)
            } else {
                0
            };
            let above = (below + 1).min(entry.last_spacer_idx);
            for idx in [below, above] {
                let stack =
                    spacer_stack_at(entry.min_spacers, entry.max_spacers, self.spacer_step, idx);
                let travel = stack.value() - entry.min_spacers.value();
                let minor = d_minor + travel * entry.spacer_per_mm.minor;
                let major = d_major + travel * entry.spacer_per_mm.major;
                if minor.hypot(major) <= 1.0 + FIT_OVAL_TOL {
                    return true;
                }
            }
        }
        false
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
