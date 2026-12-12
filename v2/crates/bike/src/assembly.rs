//! Bike-specific mating and assembly rules on top of [`kinematics`].
//!
//! This module is the boundary between bicycle part interfaces ([`Features`],
//! [`FeatureKind`], standards, and part-derived travel limits) and the
//! domain-agnostic kinematic tree in [`kinematics`].
//!
//! [`build_bike_tree`] checks that every requested [`Connection`] joins a valid
//! pair of bike features, verifies interface compatibility (such as headset
//! bore/cup/steerer fit and clamp-head footprint matching), derives each joint's
//! motion, direction, and limits from the part features, and hands plain links
//! and joints to [`kinematics::build_tree`] for structural validation.
//!
//! Bike-specific operations that live outside the kinematic tree — such as
//! leveling the base link so both wheels touch the ground — belong here rather
//! than in `tree.rs`.

#![expect(
    missing_docs,
    clippy::missing_errors_doc,
    reason = "not yet documented"
)]

use std::collections::HashMap;

use crate::error::{BikeError, IncompatibleParts};
use crate::features::{Feature, FeatureKind, FeatureName, Features};
use crate::geometry::{
    Heading, PartLocal, PlacedPoint, PlacedVector, Point, Pose, Transform, World,
};
use crate::load_state::LoadState;
use crate::parts::{
    BottomBracketSpec, ForkSpec, FrameSpec, HandlebarSpec, LowerCupSpec, SaddleSpec, SeatpostSpec,
    StemSpec, UpperHeadsetSpec, WheelSpec, bottom_bracket_features, bottom_bracket_sketch,
    check_cup_fits_bore, check_cup_takes_steerer, fork_crown_features, fork_crown_sketch,
    fork_features, fork_lowers_features, fork_lowers_sketch, fork_sketch, frame_features,
    frame_sketch, handlebar_features, handlebar_sketch, lower_cup_features, lower_cup_sketch,
    rail_offset_limit, saddle_features, saddle_sketch, seatpost_clamp_head_features,
    seatpost_clamp_head_sketch, seatpost_cradle_features, seatpost_cradle_sketch,
    seatpost_features, seatpost_shaft_features, seatpost_shaft_sketch, seatpost_sketch,
    stem_features, stem_sketch, upper_headset_features, upper_headset_sketch, wheel_features,
    wheel_sketch,
};
use crate::sketch::LinkSketches;
use crate::units::{Deg, Mm, SagPct};
use kinematics::{
    self, Attachment, Configuration, Frame, Joint, JointMotion, JointRole, JointValue, Link, Load,
    Placement, SlideDirection, Tree,
};

/// A bike part (or sub-body) carrying its named [`Features`], ready to be
/// connected into a kinematic [`Tree`].
#[derive(Clone, Debug, PartialEq)]
pub struct PartLink {
    name: String,
    features: Features,
}

impl PartLink {
    /// Rejects an empty name: links are looked up by name, so a blank one cannot be found.
    pub fn new(name: impl Into<String>, features: Features) -> Result<Self, BikeError> {
        let name = name.into();
        if name.is_empty() {
            return Err(BikeError::InvalidInput(
                "link name must not be empty".into(),
            ));
        }
        Ok(Self { name, features })
    }

    pub fn name(&self) -> &str {
        &self.name
    }

    pub fn features(&self) -> &Features {
        &self.features
    }

    fn to_tree_link(&self) -> Result<Link<FeatureKind>, BikeError> {
        let frames = self
            .features
            .iter()
            .map(|feature| {
                Frame::with_data(feature_frame_name(feature.name), feature.pose, feature.kind)
            })
            .collect::<Result<Vec<_>, _>>()?;
        Ok(Link::new(self.name.clone(), frames)?)
    }
}

/// One end of a bike connection: a named feature on a named [`PartLink`].
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct FeatureAttachment {
    pub link: String,
    pub feature: FeatureName,
}

impl FeatureAttachment {
    fn to_tree_attachment(&self) -> Attachment {
        Attachment {
            link: self.link.clone(),
            frame: feature_frame_name(self.feature).into(),
        }
    }
}

/// A requested connection between a parent part's feature and a child part's feature.
///
/// Motion kind, direction, and limits are not specified here: [`build_bike_tree`]
/// derives them from the two mated [`FeatureKind`] interfaces.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Connection {
    name: String,
    parent: FeatureAttachment,
    child: FeatureAttachment,
}

impl Connection {
    /// Rejects an empty name: joints are looked up by name, so a blank one cannot be found.
    pub fn new(
        name: impl Into<String>,
        parent: FeatureAttachment,
        child: FeatureAttachment,
    ) -> Result<Self, BikeError> {
        let name = name.into();
        if name.is_empty() {
            return Err(BikeError::InvalidInput(
                "joint name must not be empty".into(),
            ));
        }
        Ok(Self {
            name,
            parent,
            child,
        })
    }

    pub fn name(&self) -> &str {
        &self.name
    }

    pub fn parent(&self) -> &FeatureAttachment {
        &self.parent
    }

    pub fn child(&self) -> &FeatureAttachment {
        &self.child
    }
}

/// Validates bike feature connections and derives each joint's motion and limits
/// before building a kinematic tree whose frames preserve the feature kinds.
///
/// It checks how parts connect, not whether the parts themselves or the build
/// as a whole make sense:
///
/// - A part's own dimensions are checked where the part is built, before its
///   features reach assembly.
/// - Which parts make up a build, such as one seatpost per seat tube, belongs
///   to the code that picks the parts. Several children may attach at one
///   feature, as a steerer carries spacers, a stem, and a top cap.
pub fn build_bike_tree(
    links: Vec<PartLink>,
    connections: Vec<Connection>,
) -> Result<Tree<FeatureKind>, BikeError> {
    let mut link_by_name: HashMap<&str, &PartLink> = HashMap::new();
    for link in &links {
        if link_by_name.insert(link.name(), link).is_some() {
            return Err(BikeError::InvalidInput(format!(
                "link {} is listed twice",
                link.name()
            )));
        }
    }

    let mut joints = Vec::with_capacity(connections.len());
    for connection in &connections {
        let parent_link = link_by_name
            .get(connection.parent().link.as_str())
            .ok_or_else(|| {
                BikeError::InvalidInput(format!(
                    "joint {} names link {}, which is not in the tree",
                    connection.name(),
                    connection.parent().link
                ))
            })?;
        let child_link = link_by_name
            .get(connection.child().link.as_str())
            .ok_or_else(|| {
                BikeError::InvalidInput(format!(
                    "joint {} names link {}, which is not in the tree",
                    connection.name(),
                    connection.child().link
                ))
            })?;
        for (end, link) in [
            (connection.parent(), parent_link),
            (connection.child(), child_link),
        ] {
            if link.features().find(end.feature).is_none() {
                return Err(BikeError::InvalidInput(format!(
                    "joint {} attaches to {:?}, which link {} does not have",
                    connection.name(),
                    end.feature,
                    link.name()
                )));
            }
        }
        // Both features were checked to exist just above.
        let parent_feature = parent_link.features().get(connection.parent().feature);
        let derived = motion_for(connection, parent_feature, child_link.features())?;
        let joint = if derived.passive {
            Joint::passive(
                connection.name().to_owned(),
                connection.parent().to_tree_attachment(),
                connection.child().to_tree_attachment(),
                derived.motion,
            )?
        } else {
            Joint::new(
                connection.name().to_owned(),
                connection.parent().to_tree_attachment(),
                connection.child().to_tree_attachment(),
                derived.motion,
            )?
        };
        joints.push(joint);
    }

    let tree_links = links
        .iter()
        .map(PartLink::to_tree_link)
        .collect::<Result<Vec<_>, _>>()?;
    Ok(kinematics::build_tree(tree_links, joints)?)
}

/// Load case supplied to [`place_on_ground`].
///
/// Coupling the load state with its passive joint values makes a compressed
/// static placement unrepresentable: [`Self::Static`] always drives every
/// passive joint in the tree to zero.
#[derive(Clone, Debug, PartialEq)]
pub enum BikeLoad {
    /// Unloaded bicycle: every passive joint in the tree is set to zero.
    Static,
    /// Seated rider load with explicit values for every passive joint.
    Dynamic(Load),
}

impl BikeLoad {
    pub const fn load_state(&self) -> LoadState {
        match self {
            Self::Static => LoadState::Static,
            Self::Dynamic(_) => LoadState::Dynamic,
        }
    }

    fn to_kinematics_load(&self, tree: &Tree<FeatureKind>) -> Result<Load, BikeError> {
        match self {
            Self::Static => {
                let mut zero_entries = Vec::new();
                for joint in tree.joints() {
                    if joint.role() == Some(JointRole::Passive) {
                        let zero = match joint.motion() {
                            JointMotion::Prismatic { .. } => JointValue::Distance(Mm::ZERO),
                            JointMotion::Revolute { .. } => JointValue::Angle(Deg::ZERO),
                            JointMotion::Fixed => continue,
                        };
                        zero_entries.push((joint.name().to_owned(), zero));
                    }
                }
                Ok(Load::new(zero_entries)?)
            }
            Self::Dynamic(load) => Ok(load.clone()),
        }
    }
}

/// World placement with a common ground height for both tires. The frame base
/// remains at the world origin, so ground height is measured from the BB shell.
#[derive(Clone, Debug)]
pub struct GroundPlacement {
    load_state: LoadState,
    tree: Tree<FeatureKind>,
    configuration: Configuration,
    placement: Placement,
    base_to_world: Transform<PartLocal, World>,
    spindle_in_base: Option<Point<PartLocal>>,
    rear_tire_contact: Point<World>,
    front_tire_contact: Point<World>,
}

impl GroundPlacement {
    pub const fn load_state(&self) -> LoadState {
        self.load_state
    }

    pub const fn tree(&self) -> &Tree<FeatureKind> {
        &self.tree
    }

    pub const fn configuration(&self) -> &Configuration {
        &self.configuration
    }

    pub const fn rear_tire_contact(&self) -> PlacedPoint {
        PlacedPoint::new(self.rear_tire_contact, self.load_state)
    }

    pub const fn front_tire_contact(&self) -> PlacedPoint {
        PlacedPoint::new(self.front_tire_contact, self.load_state)
    }

    pub fn link_in_world(&self, name: &str) -> Option<Transform<PartLocal, World>> {
        self.placement
            .link_in_base(name)
            .map(|link_in_base| link_in_base.compose(self.base_to_world))
    }

    /// Reads a placed feature's pose from this placement's own tree in [`World`].
    ///
    /// # Errors
    ///
    /// Rejects an unknown link or a feature absent from that link.
    pub fn feature_pose(&self, link: &str, feature: FeatureName) -> Result<Pose<World>, BikeError> {
        let tree_link = self
            .tree
            .link(link)
            .ok_or_else(|| BikeError::InvalidInput(format!("link {link} is not in the tree")))?;
        let frame_name = feature_frame_name(feature);
        let frame = tree_link.frame(frame_name).ok_or_else(|| {
            BikeError::InvalidInput(format!("link {link} has no feature {feature:?}"))
        })?;
        let link_tf = self.link_in_world(link).ok_or_else(|| {
            BikeError::InvalidInput(format!("link {link} is missing from placement"))
        })?;
        Ok(link_tf.apply_pose(frame.pose()))
    }

    /// Reads a placed feature's origin from this placement's own tree as a
    /// [`PlacedPoint`] tagged with its load state.
    ///
    /// # Errors
    ///
    /// Rejects an unknown link or a feature absent from that link.
    pub fn feature_point(
        &self,
        link: &str,
        feature: FeatureName,
    ) -> Result<PlacedPoint, BikeError> {
        let pose = self.feature_pose(link, feature)?;
        Ok(PlacedPoint::new(pose.origin(), self.load_state))
    }
}

fn link_transfer_transform(
    source: &GroundPlacement,
    target: &GroundPlacement,
    link: &str,
    load_state: LoadState,
) -> Result<Transform<World, World>, BikeError> {
    if link.is_empty() {
        return Err(BikeError::InvalidInput(
            "link name must not be empty".into(),
        ));
    }
    if source.tree != target.tree {
        return Err(BikeError::InvalidInput(
            "cannot transfer between placements of different trees".into(),
        ));
    }
    if source.configuration != target.configuration {
        return Err(BikeError::InvalidInput(
            "cannot transfer between placements with different configurations".into(),
        ));
    }
    if source.load_state() == target.load_state() {
        return Err(BikeError::InvalidInput(format!(
            "cannot transfer between identical load states ({})",
            source.load_state()
        )));
    }
    if load_state != source.load_state() {
        return Err(BikeError::LoadStateMismatch {
            expected: source.load_state(),
            actual: load_state,
        });
    }
    let source_tf = source.link_in_world(link).ok_or_else(|| {
        BikeError::InvalidInput(format!("link {link} is missing from source placement"))
    })?;
    let target_tf = target.link_in_world(link).ok_or_else(|| {
        BikeError::InvalidInput(format!("link {link} is missing from target placement"))
    })?;
    Ok(source_tf.inverse().compose(target_tf))
}

/// Transfers a [`PlacedPoint`] rigidly attached to `link` from `source` to `target`.
///
/// # Errors
///
/// Rejects an empty `link`, placements from different trees or configurations, identical
/// load states, a mismatch between `point.load_state()` and `source.load_state()`, or a
/// link absent from either placement.
pub fn transfer(
    source: &GroundPlacement,
    target: &GroundPlacement,
    link: &str,
    point: PlacedPoint,
) -> Result<PlacedPoint, BikeError> {
    let link_motion = link_transfer_transform(source, target, link, point.load_state())?;
    Ok(PlacedPoint::new(
        link_motion.apply_point(point.point()),
        target.load_state(),
    ))
}

/// Transfers a [`PlacedVector`] rigidly attached to `link` from `source` to `target`.
///
/// # Errors
///
/// Rejects an empty `link`, placements from different trees or configurations, identical
/// load states, a mismatch between `vector.load_state()` and `source.load_state()`, or a
/// link absent from either placement.
pub fn transfer_vector(
    source: &GroundPlacement,
    target: &GroundPlacement,
    link: &str,
    vector: PlacedVector,
) -> Result<PlacedVector, BikeError> {
    let link_motion = link_transfer_transform(source, target, link, vector.load_state())?;
    Ok(PlacedVector::new(
        link_motion.apply_vector(vector.vector()),
        target.load_state(),
    ))
}

/// Fit coordinates measured from the placed crank spindle along the dynamic world's axes.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct FitFrame {
    load_state: LoadState,
    spindle: Point<World>,
}

impl FitFrame {
    pub const fn load_state(self) -> LoadState {
        self.load_state
    }

    pub const fn spindle(self) -> PlacedPoint {
        PlacedPoint::new(self.spindle, self.load_state)
    }

    /// Measures the displacement from the spindle to a load-tagged [`PlacedPoint`].
    ///
    /// # Errors
    ///
    /// Returns [`BikeError::LoadStateMismatch`] when `point.load_state()` differs
    /// from this fit frame's load state.
    pub fn offset_to(self, point: PlacedPoint) -> Result<PlacedVector, BikeError> {
        if point.load_state() != self.load_state {
            return Err(BikeError::LoadStateMismatch {
                expected: self.load_state,
                actual: point.load_state(),
            });
        }
        Ok(PlacedVector::new(
            point.point() - self.spindle,
            self.load_state,
        ))
    }

    /// Locates a spindle-relative displacement in the dynamic world.
    ///
    /// # Errors
    ///
    /// Returns [`BikeError::LoadStateMismatch`] when `offset.load_state()` differs
    /// from this fit frame's load state.
    pub fn point_at(self, offset: PlacedVector) -> Result<PlacedPoint, BikeError> {
        if offset.load_state() != self.load_state {
            return Err(BikeError::LoadStateMismatch {
                expected: self.load_state,
                actual: offset.load_state(),
            });
        }
        Ok(PlacedPoint::new(
            self.spindle + offset.vector(),
            self.load_state,
        ))
    }
}

/// Looks up the spindle in a dynamic ground placement, keeping the world axes level.
///
/// # Errors
///
/// Returns [`BikeError::LoadStateMismatch`] when `placement` is not dynamic, or
/// [`BikeError::InvalidInput`] when the assembly has no crank spindle.
pub fn fit_frame(placement: &GroundPlacement) -> Result<FitFrame, BikeError> {
    if placement.load_state() != LoadState::Dynamic {
        return Err(BikeError::LoadStateMismatch {
            expected: LoadState::Dynamic,
            actual: placement.load_state(),
        });
    }
    let spindle = placement
        .spindle_in_base
        .map(|spindle| placement.base_to_world.apply_point(spindle))
        .ok_or_else(|| BikeError::InvalidInput("fit frame requires a crank spindle".into()))?;
    Ok(FitFrame {
        load_state: placement.load_state(),
        spindle,
    })
}

/// Places the assembly and rotates it about its base origin so both tires touch
/// the same horizontal ground, with the front wheel ahead.
///
/// # Errors
///
/// Rejects an invalid configuration or load, missing or duplicate wheels at either
/// named axle, insufficient hub separation for leveling, or multiple crank spindles.
pub fn place_on_ground(
    tree: &Tree<FeatureKind>,
    configuration: &Configuration,
    load: &BikeLoad,
) -> Result<GroundPlacement, BikeError> {
    let kinematics_load = load.to_kinematics_load(tree)?;
    let placement = kinematics::place(tree, configuration, &kinematics_load)?;
    let (rear_hub, rear_radius) = placed_wheel(tree, &placement, FeatureName::RearAxle)?;
    let (front_hub, front_radius) = placed_wheel(tree, &placement, FeatureName::FrontAxle)?;
    let between_hubs = front_hub - rear_hub;
    let separation = between_hubs.norm();
    let rise = front_radius.checked_sub(rear_radius)?;
    let base_heading = between_hubs
        .heading()
        .filter(|_| rise.abs() < separation)
        .ok_or_else(|| {
            BikeError::InvalidInput(
                "wheel hubs must be farther apart than the radius difference".into(),
            )
        })?;

    // Equal contact heights require the front hub to be higher by the radius
    // difference. The principal arcsine keeps the front hub ahead of the rear.
    let ground_heading = Heading::new(Deg::try_from_radians(
        (rise.value() / separation.value()).asin(),
    )?);
    let pitch = ground_heading - base_heading;
    let base_to_world = Transform::from_origin_pose(Pose::at_origin().turn(pitch));
    let down = Heading::new(Deg::from_const(-90.0));
    let contact = |hub, radius| {
        base_to_world
            .apply_point(hub)
            .face(down)
            .advance(radius)
            .origin()
    };
    Ok(GroundPlacement {
        load_state: load.load_state(),
        tree: tree.clone(),
        configuration: configuration.clone(),
        rear_tire_contact: contact(rear_hub, rear_radius),
        front_tire_contact: contact(front_hub, front_radius),
        spindle_in_base: placed_spindle(tree, &placement)?,
        placement,
        base_to_world,
    })
}

/// Finds the optional crank spindle so the dynamic placement can serve as a fit datum.
fn placed_spindle(
    tree: &Tree<FeatureKind>,
    placement: &Placement,
) -> Result<Option<Point<PartLocal>>, BikeError> {
    let mut spindles = tree.links().iter().filter_map(|link| {
        let spindle = link.frame(feature_frame_name(FeatureName::BbSpindle))?;
        if *spindle.data() != FeatureKind::BbSpindle {
            return None;
        }
        let link_in_base = placement.link_in_base(link.name())?;
        Some(link_in_base.apply_point(spindle.pose().origin()))
    });
    let spindle = spindles.next();
    if spindles.next().is_some() {
        return Err(BikeError::InvalidInput(
            "ground placement has multiple crank spindles".into(),
        ));
    }
    Ok(spindle)
}

/// Complete specification of a hardtail bicycle build (frame, wheels, suspension, saddle, cockpit).
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct BikeParts {
    pub frame: FrameSpec,
    pub bottom_bracket: BottomBracketSpec,
    pub lower_cup: LowerCupSpec,
    pub upper_headset: UpperHeadsetSpec,
    pub fork: ForkSpec,
    pub rear_wheel: WheelSpec,
    pub front_wheel: WheelSpec,
    pub seatpost: SeatpostSpec,
    pub saddle: SaddleSpec,
    pub stem: StemSpec,
    pub handlebar: HandlebarSpec,
}

/// Frameset and rear-end parts without a stem or handlebar, for rear-only placement and reach.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct RearFramesetParts {
    pub frame: FrameSpec,
    pub bottom_bracket: BottomBracketSpec,
    pub lower_cup: LowerCupSpec,
    pub fork: ForkSpec,
    pub rear_wheel: WheelSpec,
    pub front_wheel: WheelSpec,
    pub seatpost: SeatpostSpec,
    pub saddle: SaddleSpec,
}

/// Validated kinematic tree for a bicycle build paired with its dynamic passive-joint load.
#[derive(Clone, Debug, PartialEq)]
pub struct AssembledBike {
    pub tree: Tree<FeatureKind>,
    pub dynamic_load: BikeLoad,
}

struct RearFramesetTopology {
    links: Vec<PartLink>,
    connections: Vec<Connection>,
    dynamic_passive: Vec<(String, JointValue)>,
}

fn assemble_rear_frameset_parts(
    parts: &RearFramesetParts,
    fork_sag: Option<SagPct>,
) -> Result<RearFramesetTopology, BikeError> {
    use FeatureName as F;

    let attach = |link: &str, feature| FeatureAttachment {
        link: link.into(),
        feature,
    };
    let connect = |name: &str, parent, child| Connection::new(name, parent, child);

    let mut links = vec![
        PartLink::new("frame", frame_features(&parts.frame))?,
        PartLink::new(
            "bottom_bracket",
            bottom_bracket_features(&parts.bottom_bracket),
        )?,
        PartLink::new("lower_cup", lower_cup_features(&parts.lower_cup))?,
        PartLink::new("rear_wheel", wheel_features(&parts.rear_wheel))?,
        PartLink::new("front_wheel", wheel_features(&parts.front_wheel))?,
        PartLink::new("clamp_head", seatpost_clamp_head_features(&parts.seatpost))?,
        PartLink::new("saddle", saddle_features(&parts.saddle))?,
    ];
    let mut connections = vec![
        connect(
            "bottom_bracket",
            attach("frame", F::BbShell),
            attach("bottom_bracket", F::BbShellSeat),
        )?,
        connect(
            "cup_in_head_tube",
            attach("frame", F::HeadTubeBottom),
            attach("lower_cup", F::LowerCupHeadTubeSeat),
        )?,
        connect(
            "rear_wheel",
            attach("frame", F::RearAxle),
            attach("rear_wheel", F::WheelHub),
        )?,
        connect(
            "rail_offset",
            attach("clamp_head", F::SaddleRailClamp),
            attach("saddle", F::SaddleRails),
        )?,
    ];
    let mut dynamic_passive = Vec::new();

    if let Some(fork_sag) = parts.fork.sag_distance(fork_sag)? {
        links.push(PartLink::new(
            "fork_crown",
            fork_crown_features(&parts.fork)?,
        )?);
        links.push(PartLink::new(
            "fork_lowers",
            fork_lowers_features(&parts.fork)?,
        )?);
        connections.push(connect(
            "fork_on_crown_seat",
            attach("lower_cup", F::LowerCupCrownRaceSeat),
            attach("fork_crown", F::CrownRace),
        )?);
        connections.push(connect(
            "fork_sag",
            attach("fork_crown", F::ForkStanchions),
            attach("fork_lowers", F::ForkLowers),
        )?);
        connections.push(connect(
            "front_wheel",
            attach("fork_lowers", F::FrontAxle),
            attach("front_wheel", F::WheelHub),
        )?);
        dynamic_passive.push(("fork_sag".into(), JointValue::Distance(fork_sag)));
    } else {
        links.push(PartLink::new("fork", fork_features(&parts.fork))?);
        connections.push(connect(
            "fork_on_crown_seat",
            attach("lower_cup", F::LowerCupCrownRaceSeat),
            attach("fork", F::CrownRace),
        )?);
        connections.push(connect(
            "front_wheel",
            attach("fork", F::FrontAxle),
            attach("front_wheel", F::WheelHub),
        )?);
    }

    if let Some(post_sag) = parts.seatpost.sag_distance() {
        links.push(PartLink::new(
            "seatpost_shaft",
            seatpost_shaft_features(&parts.seatpost)?,
        )?);
        links.push(PartLink::new(
            "seatpost_cradle",
            seatpost_cradle_features(&parts.seatpost)?,
        )?);
        connections.push(connect(
            "seat_insertion",
            attach("frame", F::Collar),
            attach("seatpost_shaft", F::SeatpostShaftBottom),
        )?);
        connections.push(connect(
            "post_sag",
            attach("seatpost_shaft", F::SeatpostLinkageBase),
            attach("seatpost_cradle", F::SeatpostLinkageSlider),
        )?);
        connections.push(connect(
            "saddle_tilt",
            attach("seatpost_cradle", F::SeatpostCradle),
            attach("clamp_head", F::SaddleClampHeadPivot),
        )?);
        dynamic_passive.push(("post_sag".into(), JointValue::Distance(post_sag)));
    } else {
        links.push(PartLink::new(
            "seatpost",
            seatpost_features(&parts.seatpost),
        )?);
        connections.push(connect(
            "seat_insertion",
            attach("frame", F::Collar),
            attach("seatpost", F::SeatpostShaftBottom),
        )?);
        connections.push(connect(
            "saddle_tilt",
            attach("seatpost", F::SeatpostCradle),
            attach("clamp_head", F::SaddleClampHeadPivot),
        )?);
    }

    Ok(RearFramesetTopology {
        links,
        connections,
        dynamic_passive,
    })
}

/// Assembles a standard hardtail frameset and rear end (without stem or handlebar)
/// into a validated kinematic tree and dynamic load.
pub fn assemble_rear_frameset(
    parts: &RearFramesetParts,
    fork_sag: Option<SagPct>,
) -> Result<AssembledBike, BikeError> {
    let topology = assemble_rear_frameset_parts(parts, fork_sag)?;
    let tree = build_bike_tree(topology.links, topology.connections)?;
    let dynamic_load = BikeLoad::Dynamic(Load::new(topology.dynamic_passive)?);
    Ok(AssembledBike { tree, dynamic_load })
}

/// Assembles a complete hardtail bicycle from part specs into a validated kinematic
/// tree and its matching dynamic passive-joint load.
pub fn assemble_bike(
    parts: &BikeParts,
    fork_sag: Option<SagPct>,
    max_spacers: Mm,
) -> Result<AssembledBike, BikeError> {
    use FeatureName as F;

    let attach = |link: &str, feature| FeatureAttachment {
        link: link.into(),
        feature,
    };
    let connect = |name: &str, parent, child| Connection::new(name, parent, child);

    let topology = assemble_rear_frameset_parts(
        &RearFramesetParts {
            frame: parts.frame,
            bottom_bracket: parts.bottom_bracket,
            lower_cup: parts.lower_cup,
            fork: parts.fork,
            rear_wheel: parts.rear_wheel,
            front_wheel: parts.front_wheel,
            seatpost: parts.seatpost,
            saddle: parts.saddle,
        },
        fork_sag,
    )?;
    let mut links = topology.links;
    let mut connections = topology.connections;
    let dynamic_passive = topology.dynamic_passive;

    links.push(PartLink::new(
        "upper_headset",
        upper_headset_features(&parts.upper_headset, max_spacers)?,
    )?);
    links.push(PartLink::new("stem", stem_features(&parts.stem))?);
    links.push(PartLink::new(
        "handlebar",
        handlebar_features(&parts.handlebar),
    )?);

    connections.push(connect(
        "upper_headset_on_frame",
        attach("frame", F::HeadTubeTop),
        attach("upper_headset", F::UpperHeadsetHeadTubeSeat),
    )?);
    connections.push(connect(
        "stem_spacers",
        attach("upper_headset", F::UpperHeadsetTop),
        attach("stem", F::SteererClampBottom),
    )?);
    connections.push(connect(
        "bar_clamp",
        attach("stem", F::BarClamp),
        attach("handlebar", F::HandlebarClamp),
    )?);

    let tree = build_bike_tree(links, connections)?;
    let dynamic_load = BikeLoad::Dynamic(Load::new(dynamic_passive)?);
    Ok(AssembledBike { tree, dynamic_load })
}

/// Builds a neutral active [`Configuration`] for any kinematic [`Tree`].
///
/// Prismatic joints use `min` for `seat_insertion` (or any [`FeatureKind::SeatTubeBore`]
/// joint) and `0.0` clamped into `[min, max]` for other prismatic joints; revolute joints
/// use `0.0°` clamped into their limits when bounded. Safe for rear-only frameset trees
/// and eccentric bottom brackets.
pub fn neutral_configuration(tree: &Tree<FeatureKind>) -> Result<Configuration, BikeError> {
    let mut entries = Vec::new();
    for joint in tree.joints() {
        if joint.role() != Some(JointRole::Active) {
            continue;
        }
        let is_seat_insertion = joint.name() == "seat_insertion"
            || tree
                .link(&joint.parent().link)
                .and_then(|link| link.frame(&joint.parent().frame))
                .is_some_and(|frame| matches!(frame.data(), FeatureKind::SeatTubeBore { .. }));
        let value = match joint.motion() {
            JointMotion::Prismatic { min, max, .. } => {
                if min > max {
                    return Err(BikeError::InvalidInput(format!(
                        "joint {} has inverted limits [{min}, {max}]",
                        joint.name()
                    )));
                }
                let d = if is_seat_insertion {
                    min
                } else {
                    Mm::ZERO.clamp(min, max)
                };
                JointValue::Distance(d)
            }
            JointMotion::Revolute { limits } => {
                let a = match limits {
                    Some((min, max)) => {
                        if min > max {
                            return Err(BikeError::InvalidInput(format!(
                                "joint {} has inverted limits [{min}, {max}]",
                                joint.name()
                            )));
                        }
                        Deg::ZERO.clamp(min, max)
                    }
                    None => Deg::ZERO,
                };
                JointValue::Angle(a)
            }
            JointMotion::Fixed => continue,
        };
        entries.push((joint.name().to_owned(), value));
    }
    Ok(Configuration::new(entries)?)
}

/// Builds part-local sketches keyed by every link name produced by [`assemble_rear_frameset`].
pub fn rear_frameset_sketches(parts: &RearFramesetParts) -> Result<LinkSketches, BikeError> {
    let mut sketches = LinkSketches::new();
    sketches.insert("frame", frame_sketch(&parts.frame))?;
    sketches.insert(
        "bottom_bracket",
        bottom_bracket_sketch(&parts.bottom_bracket),
    )?;
    sketches.insert("lower_cup", lower_cup_sketch(&parts.lower_cup))?;
    sketches.insert("rear_wheel", wheel_sketch(&parts.rear_wheel))?;
    sketches.insert("front_wheel", wheel_sketch(&parts.front_wheel))?;
    sketches.insert("clamp_head", seatpost_clamp_head_sketch(&parts.seatpost))?;
    sketches.insert("saddle", saddle_sketch(&parts.saddle))?;

    if parts.fork.travel().is_some() {
        sketches.insert("fork_crown", fork_crown_sketch(&parts.fork)?)?;
        sketches.insert("fork_lowers", fork_lowers_sketch(&parts.fork)?)?;
    } else {
        sketches.insert("fork", fork_sketch(&parts.fork))?;
    }

    if parts.seatpost.sag_distance().is_some() {
        sketches.insert("seatpost_shaft", seatpost_shaft_sketch(&parts.seatpost)?)?;
        sketches.insert("seatpost_cradle", seatpost_cradle_sketch(&parts.seatpost)?)?;
    } else {
        sketches.insert("seatpost", seatpost_sketch(&parts.seatpost))?;
    }

    Ok(sketches)
}

/// Builds part-local sketches keyed by every link name produced by [`assemble_bike`].
pub fn bike_sketches(parts: &BikeParts) -> Result<LinkSketches, BikeError> {
    let mut sketches = rear_frameset_sketches(&RearFramesetParts {
        frame: parts.frame,
        bottom_bracket: parts.bottom_bracket,
        lower_cup: parts.lower_cup,
        fork: parts.fork,
        rear_wheel: parts.rear_wheel,
        front_wheel: parts.front_wheel,
        seatpost: parts.seatpost,
        saddle: parts.saddle,
    })?;
    sketches.insert("upper_headset", upper_headset_sketch(&parts.upper_headset))?;
    sketches.insert("stem", stem_sketch(&parts.stem))?;
    sketches.insert("handlebar", handlebar_sketch(&parts.handlebar))?;
    Ok(sketches)
}

/// Leveled frameset handling and chart-equivalent geometry readouts from a [`GroundPlacement`].
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct HandlingMetrics {
    pub load_state: LoadState,
    pub pitch: Deg,
    pub leveled_hta: Deg,
    pub leveled_sta: Deg,
    /// Horizontal distance between the rear and front axles (and tire contacts) on level ground.
    pub wheelbase: Mm,
    pub rear_center: Mm,
    /// Vertical drop from the rear axle down to the bottom bracket shell center on level ground.
    pub leveled_bb_drop: Mm,
    pub leveled_reach: Mm,
    pub leveled_stack: Mm,
    pub trail: Mm,
    pub ett: Mm,
}

pub(crate) fn find_unique_feature_link(
    tree: &Tree<FeatureKind>,
    feature: FeatureName,
) -> Result<&str, BikeError> {
    let frame_name = feature_frame_name(feature);
    let mut matches = tree
        .links()
        .iter()
        .filter(|link| link.frame(frame_name).is_some())
        .map(kinematics::Link::name);
    let first = matches.next().ok_or_else(|| {
        BikeError::InvalidInput(format!("tree has no link carrying feature {feature:?}"))
    })?;
    if matches.next().is_some() {
        return Err(BikeError::InvalidInput(format!(
            "tree has multiple links carrying feature {feature:?}"
        )));
    }
    Ok(first)
}

fn unique_feature_pose(
    placement: &GroundPlacement,
    feature: FeatureName,
) -> Result<Pose<World>, BikeError> {
    let link = find_unique_feature_link(placement.tree(), feature)?;
    placement.feature_pose(link, feature)
}

/// Computes leveled frameset handling and chart-equivalent geometry readouts
/// directly from a [`GroundPlacement`].
pub fn handling_metrics(placement: &GroundPlacement) -> Result<HandlingMetrics, BikeError> {
    let bb_shell = unique_feature_pose(placement, FeatureName::BbShell)?;
    let rear_axle = unique_feature_pose(placement, FeatureName::RearAxle)?;
    let front_axle = unique_feature_pose(placement, FeatureName::FrontAxle)?;
    let head_tube_top = unique_feature_pose(placement, FeatureName::HeadTubeTop)?;
    let seat_tube_axis = unique_feature_pose(placement, FeatureName::SeatTubeAxis)?;

    let pitch = bb_shell.heading().deg();
    let straight = Deg::from_const(180.0);
    let leveled_hta = straight.checked_sub(head_tube_top.heading().deg())?;
    let leveled_sta = straight.checked_sub(seat_tube_axis.heading().deg())?;
    let wheelbase = (front_axle.origin() - rear_axle.origin()).dx();
    let rear_center = (bb_shell.origin() - rear_axle.origin()).dx();
    let leveled_bb_drop = bb_shell.origin().vertical_offset_to(rear_axle.origin());
    let leveled_reach = (head_tube_top.origin() - bb_shell.origin()).dx();
    let leveled_stack = bb_shell.origin().vertical_offset_to(head_tube_top.origin());

    let world_horiz = Heading::new(Deg::ZERO);
    let steerer_down = head_tube_top.turn(straight).heading();
    let (_, ahead) = (placement.front_tire_contact().point() - head_tube_top.origin())
        .decompose_along(steerer_down, world_horiz)
        .ok_or_else(|| BikeError::InvalidInput("steering axis cannot be horizontal".into()))?;
    let trail = -ahead;

    let (_, ett) = (head_tube_top.origin() - seat_tube_axis.origin())
        .decompose_along(seat_tube_axis.heading(), world_horiz)
        .ok_or_else(|| BikeError::InvalidInput("seat axis cannot be horizontal".into()))?;

    Ok(HandlingMetrics {
        load_state: placement.load_state(),
        pitch,
        leveled_hta,
        leveled_sta,
        wheelbase,
        rear_center,
        leveled_bb_drop,
        leveled_reach,
        leveled_stack,
        trail,
        ett,
    })
}

fn placed_wheel(
    tree: &Tree<FeatureKind>,
    placement: &Placement,
    axle: FeatureName,
) -> Result<(Point<PartLocal>, Mm), BikeError> {
    let mut wheels = tree
        .joints()
        .iter()
        .filter(|joint| joint.parent().frame == feature_frame_name(axle))
        .filter_map(|joint| {
            let attachment = joint.child();
            let hub = tree.link(&attachment.link)?.frame(&attachment.frame)?;
            match *hub.data() {
                FeatureKind::WheelHub { radius } => Some((&attachment.link, hub, radius)),
                _ => None,
            }
        });
    let (link, hub, radius) = match (wheels.next(), wheels.next()) {
        (Some(wheel), None) => wheel,
        _ => {
            return Err(BikeError::InvalidInput(format!(
                "ground placement requires exactly one wheel at {axle:?}"
            )));
        }
    };
    let wheel_in_base = placement.link_in_base(link).ok_or_else(|| {
        BikeError::InvalidInput(format!("wheel {link} is missing from placement"))
    })?;
    Ok((wheel_in_base.apply_point(hub.pose().origin()), radius))
}

struct DerivedJoint {
    motion: JointMotion,
    passive: bool,
}

impl DerivedJoint {
    const fn active(motion: JointMotion) -> Self {
        Self {
            motion,
            passive: false,
        }
    }

    const fn passive(motion: JointMotion) -> Self {
        Self {
            motion,
            passive: true,
        }
    }
}

/// Translates a bike feature pair into a generic kinematic [`JointMotion`] and role.
///
/// This is the single place where bike-specific interface rules enter the
/// kinematic tree: it enforces which [`FeatureKind`] pairs may mate, validates
/// part standards and cross-feature invariants, and derives joint directions
/// and limits from feature data. Landmarks are
/// measurement frames, so nothing joins to them.
fn motion_for(
    connection: &Connection,
    parent_feature: &Feature,
    child_features: &Features,
) -> Result<DerivedJoint, BikeError> {
    use FeatureKind as F;
    let child_feature = child_features.get(connection.child().feature);
    match (parent_feature.kind, child_feature.kind) {
        // Wheel spin leaves the side-view tire geometry unchanged.
        (F::Axle, F::WheelHub { .. }) => Ok(DerivedJoint::active(JointMotion::Fixed)),
        (
            F::BbShell,
            F::BbShellSeat {
                rotation_limits: None,
            },
        ) => Ok(DerivedJoint::active(JointMotion::Fixed)),
        (
            F::BbShell,
            F::BbShellSeat {
                rotation_limits: Some(limits),
            },
        ) => Ok(DerivedJoint::active(JointMotion::Revolute {
            limits: Some(limits.bounds()),
        })),
        (
            F::SeatTubeBore {
                min_insertion: frame_min,
                max_insertion: frame_max,
            },
            F::SeatpostShaft {
                min_insertion: post_min,
                max_insertion: post_max,
            },
        ) => Ok(DerivedJoint::active(insertion_motion(
            (frame_min, frame_max),
            (post_min, post_max),
        )?)),
        (F::RailCradle { clamp_length }, F::ClampHeadPivot) => {
            let head_clamp = child_features.find(FeatureName::SaddleRailClamp);
            if !matches!(head_clamp.map(|feature| feature.kind),
                Some(F::RailClamp { clamp_length: head_length })
                    if head_length == clamp_length && head_length > Mm::ZERO)
            {
                return Err(BikeError::InvalidInput(format!(
                    "joint {} needs a positive rail footprint matching the post's {clamp_length}",
                    connection.name()
                )));
            }
            Ok(DerivedJoint::active(JointMotion::Revolute { limits: None }))
        }
        (F::RailClamp { clamp_length }, F::SaddleRails { rail_length })
            if connection.parent().feature == FeatureName::SaddleRailClamp =>
        {
            let limit = rail_offset_limit(rail_length, clamp_length)?;
            // Zero sits at the rail markings center; positive moves the saddle forward along +X.
            Ok(DerivedJoint::active(JointMotion::Prismatic {
                direction: SlideDirection::PositiveX,
                min: -limit,
                max: limit,
            }))
        }
        (F::LowerHeadsetBore { bore }, F::LowerCupInBore { standard }) => {
            check_cup_fits_bore(bore, standard)?;
            Ok(DerivedJoint::active(JointMotion::Fixed))
        }
        (F::CrownRaceSeat { standard }, F::CrownRace { steerer }) => {
            check_cup_takes_steerer(standard, steerer)?;
            Ok(DerivedJoint::active(JointMotion::Fixed))
        }
        (
            F::ForkStanchions {
                travel: crown_travel,
            },
            F::ForkLowers {
                travel: lowers_travel,
            },
        ) => {
            if crown_travel != lowers_travel || crown_travel <= Mm::ZERO {
                return Err(BikeError::InvalidInput(format!(
                    "joint {} needs matching positive fork travel ({crown_travel} vs {lowers_travel})",
                    connection.name()
                )));
            }
            Ok(DerivedJoint::passive(JointMotion::Prismatic {
                direction: SlideDirection::NegativeX,
                min: Mm::ZERO,
                max: crown_travel,
            }))
        }
        (
            F::SeatpostLinkage {
                sag_step: shaft_step,
            },
            F::SeatpostLinkageSlider {
                sag_step: cradle_step,
            },
        ) => {
            let shaft_heading = parent_feature.pose.heading();
            let cradle_heading = child_feature.pose.heading();
            if shaft_step != cradle_step || shaft_heading != cradle_heading || shaft_step < Mm::ZERO
            {
                return Err(BikeError::InvalidInput(format!(
                    "joint {} needs matching linkage deflection ({shaft_step} @ {}° vs {cradle_step} @ {}°)",
                    connection.name(),
                    shaft_heading.deg().value(),
                    cradle_heading.deg().value(),
                )));
            }
            Ok(DerivedJoint::passive(JointMotion::Prismatic {
                direction: SlideDirection::PositiveX,
                min: Mm::ZERO,
                max: shaft_step,
            }))
        }
        (F::UpperHeadset, F::UpperHeadsetCup) => Ok(DerivedJoint::active(JointMotion::Fixed)),
        (F::SpacerStack { max_spacers }, F::SteererClamp { .. }) => {
            Ok(DerivedJoint::active(JointMotion::Prismatic {
                direction: SlideDirection::PositiveX,
                min: Mm::ZERO,
                max: max_spacers,
            }))
        }
        (F::BarClamp, F::ClampedBar) => {
            Ok(DerivedJoint::active(JointMotion::Revolute { limits: None }))
        }
        _ => Err(BikeError::InvalidInput(format!(
            "joint {} cannot connect {:?} to {:?}",
            connection.name(),
            parent_feature.kind,
            child_feature.kind,
        ))),
    }
}

/// The insertion range both the frame and the post allow.
///
/// The post must go in at least as far as each part requires, so the minimum is
/// the larger of the two minimums. It can go in no farther than either part
/// allows, so the maximum is the smaller of the two maximums.
fn insertion_motion(frame: (Mm, Mm), post: (Mm, Mm)) -> Result<JointMotion, BikeError> {
    // TODO: consider a range instead of a tuple of values.
    let (frame_min, frame_max) = frame;
    let (post_min, post_max) = post;
    let min = frame_min.max(post_min);
    let max = frame_max.min(post_max);
    if min > max {
        return Err(BikeError::IncompatibleParts(
            IncompatibleParts::SeatpostInSeatTube {
                frame_min,
                frame_max,
                post_min,
                post_max,
            },
        ));
    }
    Ok(JointMotion::Prismatic {
        direction: SlideDirection::NegativeX,
        min,
        max,
    })
}

macro_rules! feature_frame_mapping {
    ($( $variant:ident => $name:literal ),+ $(,)?) => {
        /// Stable frame name used in [`kinematics`] for a bike [`FeatureName`].
        pub const fn feature_frame_name(feature: FeatureName) -> &'static str {
            match feature {
                $(FeatureName::$variant => $name,)+
            }
        }

        pub(crate) fn feature_name_from_frame(frame: &str) -> Option<FeatureName> {
            match frame {
                $($name => Some(FeatureName::$variant),)+
                _ => None,
            }
        }
    };
}

feature_frame_mapping!(
    RearAxle => "rear_axle",
    BbShell => "bb_shell",
    BbShellSeat => "bb_shell_seat",
    BbSpindle => "bb_spindle",
    SeatTubeAxis => "seat_tube_axis",
    Collar => "collar",
    HeadTubeTop => "head_tube_top",
    HeadTubeBottom => "head_tube_bottom",
    CrownRace => "crown_race",
    ForkStanchions => "fork_stanchions",
    ForkLowers => "fork_lowers",
    FrontAxle => "front_axle",
    WheelHub => "wheel_hub",
    SeatpostShaftBottom => "seatpost_shaft_bottom",
    SeatpostLinkageBase => "seatpost_linkage_base",
    SeatpostLinkageSlider => "seatpost_linkage_slider",
    SeatpostCradle => "seatpost_cradle",
    SaddleClampHeadPivot => "saddle_clamp_head_pivot",
    SaddleRailClamp => "saddle_rail_clamp",
    SaddleRails => "saddle_rails",
    Brp => "brp",
    SitBones => "sit_bones",
    HandlebarClamp => "handlebar_clamp",
    HandGrip => "hand_grip",
    LowerCupHeadTubeSeat => "lower_cup_head_tube_seat",
    LowerCupCrownRaceSeat => "lower_cup_crown_race_seat",
    UpperHeadsetHeadTubeSeat => "upper_headset_head_tube_seat",
    UpperHeadsetTop => "upper_headset_top",
    SteererClampBottom => "steerer_clamp_bottom",
    SteererClampTop => "steerer_clamp_top",
    BarClamp => "bar_clamp",
);

#[cfg(test)]
mod tests {
    use super::*;
    use crate::geometry::{Pose, Vector};
    use crate::standards::{LowerBore, LowerCupStandard, Steerer};

    fn wheeled_frameset_parts(
        rear_radius: Mm,
        front_radius: Mm,
    ) -> (Vec<PartLink>, Vec<Connection>, Features, Features) {
        use crate::parts::{
            ForkSpec, FrameChart, FrameSpec, LowerCupSpec, ReachDimension, SeatTubeDimension,
            WheelSpec, fork_features, frame_features, lower_cup_features, wheel_features,
        };
        use FeatureName as F;

        let cup_spec = LowerCupSpec::new(LowerCupStandard::Ec44, Mm::from_const(12.0)).unwrap();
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
        let fork_spec = ForkSpec::rigid(
            Mm::from_const(490.0),
            Mm::from_const(45.0),
            Steerer::Tapered,
        )
        .unwrap();
        let frame_f = frame_features(&frame_spec);
        let fork_f = fork_features(&fork_spec);
        let mut links = vec![
            PartLink::new("frame", frame_f.clone()).unwrap(),
            PartLink::new("lower_cup", lower_cup_features(&cup_spec)).unwrap(),
            PartLink::new("fork", fork_f.clone()).unwrap(),
        ];
        let mut connections = vec![
            connect(
                "cup_in_head_tube",
                attach("frame", F::HeadTubeBottom),
                attach("lower_cup", F::LowerCupHeadTubeSeat),
            ),
            connect(
                "fork_on_crown_seat",
                attach("lower_cup", F::LowerCupCrownRaceSeat),
                attach("fork", F::CrownRace),
            ),
        ];
        for (wheel, parent, axle, radius) in [
            ("rear_wheel", "frame", F::RearAxle, rear_radius),
            ("front_wheel", "fork", F::FrontAxle, front_radius),
        ] {
            let spec = WheelSpec::new(radius).unwrap();
            links.push(PartLink::new(wheel, wheel_features(&spec)).unwrap());
            connections.push(connect(
                wheel,
                attach(parent, axle),
                attach(wheel, F::WheelHub),
            ));
        }
        (links, connections, frame_f, fork_f)
    }

    #[cfg(not(target_arch = "wasm32"))]
    proptest::proptest! {
        #[test]
        fn spindle_relative_coordinates_survive_world_translation(
            eccentric_offset in 0.1_f64..20.0,
            rotation in -180.0_f64..180.0,
            rear_radius in 330.0_f64..380.0,
            front_radius in 330.0_f64..380.0,
            forward_shift in -2000.0_f64..2000.0,
            upward_shift in -2000.0_f64..2000.0,
        ) {
            use crate::parts::{BottomBracketSpec, bottom_bracket_features};
            use kinematics::JointValue;
            use FeatureName as F;

            let (mut links, mut connections, frame_f, fork_f) = wheeled_frameset_parts(
                Mm::try_new(rear_radius).unwrap(),
                Mm::try_new(front_radius).unwrap(),
            );
            let half_turn = Deg::from_const(180.0);
            let spec = BottomBracketSpec::eccentric(
                Mm::try_new(eccentric_offset).unwrap(),
                -half_turn,
                half_turn,
            ).unwrap();
            let bb_f = bottom_bracket_features(&spec);
            links.push(PartLink::new("bottom_bracket", bb_f.clone()).unwrap());
            connections.push(Connection::new(
                "bottom_bracket",
                attach("frame", F::BbShell),
                attach("bottom_bracket", F::BbShellSeat),
            ).unwrap());
            let tree = build_bike_tree(links, connections).unwrap();
            let configuration = Configuration::new(vec![(
                "bottom_bracket".into(),
                JointValue::Angle(Deg::try_new(rotation).unwrap()),
            )]).unwrap();
            let ground = place_on_ground(
                &tree,
                &configuration,
                &BikeLoad::Dynamic(Load::default()),
            )
            .unwrap();

            let shift = Vector::new(
                Mm::try_new(forward_shift).unwrap(),
                Mm::try_new(upward_shift).unwrap(),
            );
            let world_shift = Transform::from_origin_pose(Pose::new(
                Point::origin() + shift,
                Heading::new(Deg::ZERO),
            ));
            let translated_ground = GroundPlacement {
                base_to_world: ground.base_to_world.compose(world_shift),
                rear_tire_contact: ground.rear_tire_contact + shift,
                front_tire_contact: ground.front_tire_contact + shift,
                ..ground.clone()
            };
            let fit = fit_frame(&ground).unwrap();
            let translated_fit = fit_frame(&translated_ground).unwrap();

            let spindle_in_bb = bb_f.get(F::BbSpindle).pose.origin();
            let placed_spindle = ground
                .link_in_world("bottom_bracket")
                .unwrap()
                .apply_point(spindle_in_bb);
            proptest::prop_assert_eq!(fit.spindle().load_state(), LoadState::Dynamic);
            proptest::prop_assert!(fit.spindle().point().distance_to(placed_spindle).value() < 1e-9);

            for (link_name, feature_name) in [
                ("frame", F::Collar),
                ("frame", F::HeadTubeTop),
                ("fork", F::FrontAxle),
            ] {
                let feature_pt = ground.feature_point(link_name, feature_name).unwrap();
                let translated_world_point = translated_ground
                    .link_in_world(link_name)
                    .unwrap()
                    .apply_point(
                        match link_name {
                            "frame" => frame_f.get(feature_name).pose.origin(),
                            "fork" => fork_f.get(feature_name).pose.origin(),
                            _ => unreachable!(),
                        },
                    );
                let translated_pt = PlacedPoint::new(translated_world_point, LoadState::Dynamic);
                let offset = fit.offset_to(feature_pt).unwrap();
                let translated_offset = translated_fit.offset_to(translated_pt).unwrap();
                let expected_world_offset = Vector::new(
                    feature_pt
                        .point()
                        .x()
                        .checked_sub(fit.spindle().point().x())
                        .unwrap(),
                    feature_pt
                        .point()
                        .y()
                        .checked_sub(fit.spindle().point().y())
                        .unwrap(),
                );
                proptest::prop_assert_eq!(offset.load_state(), LoadState::Dynamic);
                proptest::prop_assert_eq!(translated_offset.load_state(), LoadState::Dynamic);
                proptest::prop_assert!(
                    (offset.vector() - expected_world_offset).norm().value() < 1e-9
                );
                proptest::prop_assert!(
                    (translated_offset.vector() - offset.vector())
                        .norm()
                        .value()
                        < 1e-9
                );
                let roundtripped = translated_fit.point_at(offset).unwrap();
                proptest::prop_assert_eq!(roundtripped.load_state(), LoadState::Dynamic);
                proptest::prop_assert!(
                    roundtripped
                        .point()
                        .distance_to(translated_world_point)
                        .value()
                        < 1e-9
                );
            }
        }
    }

    #[test]
    fn bottom_bracket_mating_derives_fixed_or_revolute_motion() {
        use crate::parts::{BottomBracketSpec, bottom_bracket_features};
        use FeatureName as F;

        let build = |spec: &BottomBracketSpec| {
            build_bike_tree(
                vec![
                    part_link("frame", &[(F::BbShell, FeatureKind::BbShell)]),
                    PartLink::new("bottom_bracket", bottom_bracket_features(spec)).unwrap(),
                ],
                vec![
                    Connection::new(
                        "bottom_bracket",
                        attach("frame", F::BbShell),
                        attach("bottom_bracket", F::BbShellSeat),
                    )
                    .unwrap(),
                ],
            )
            .expect("valid bottom bracket mate")
        };

        let concentric_tree = build(&BottomBracketSpec::concentric());
        assert_eq!(concentric_tree.joints()[0].motion(), JointMotion::Fixed);
        assert_eq!(concentric_tree.rotation_limits("bottom_bracket"), None);

        let min = Deg::from_const(-30.0);
        let max = Deg::from_const(60.0);
        let eccentric =
            BottomBracketSpec::eccentric(Mm::from_const(8.5), min, max).expect("valid eccentric");
        let eccentric_tree = build(&eccentric);
        assert_eq!(
            eccentric_tree.joints()[0].motion(),
            JointMotion::Revolute {
                limits: Some((min, max))
            }
        );
        assert_eq!(
            eccentric_tree.rotation_limits("bottom_bracket"),
            Some((min, max))
        );
    }

    #[test]
    fn place_on_ground_rejects_multiple_crank_spindles() {
        use crate::parts::{BottomBracketSpec, bottom_bracket_features};
        use FeatureName as F;

        let (mut links, mut connections, _, _) =
            wheeled_frameset_parts(Mm::from_const(350.0), Mm::from_const(350.0));
        let concentric = bottom_bracket_features(&BottomBracketSpec::concentric());
        for bb_name in ["bb_one", "bb_two"] {
            links.push(PartLink::new(bb_name, concentric.clone()).unwrap());
            connections.push(connect(
                bb_name,
                attach("frame", F::BbShell),
                attach(bb_name, F::BbShellSeat),
            ));
        }
        let tree = build_bike_tree(links, connections)
            .expect("structurally valid tree with two spindle links");
        let err = place_on_ground(
            &tree,
            &Configuration::default(),
            &BikeLoad::Dynamic(Load::default()),
        )
        .unwrap_err();
        assert!(matches!(err, BikeError::InvalidInput(_)));
        assert!(err.to_string().contains("multiple crank spindles"), "{err}");
    }

    fn head_tube_bottom() -> FeatureKind {
        FeatureKind::LowerHeadsetBore {
            bore: LowerBore::Pressed44,
        }
    }

    fn seat_tube_bore() -> FeatureKind {
        bore(80.0, 290.0)
    }

    fn seatpost_shaft() -> FeatureKind {
        shaft(100.0, 270.0)
    }

    fn bore(min_insertion: f64, max_insertion: f64) -> FeatureKind {
        FeatureKind::SeatTubeBore {
            min_insertion: Mm::try_new(min_insertion).unwrap(),
            max_insertion: Mm::try_new(max_insertion).unwrap(),
        }
    }

    fn shaft(min_insertion: f64, max_insertion: f64) -> FeatureKind {
        FeatureKind::SeatpostShaft {
            min_insertion: Mm::try_new(min_insertion).unwrap(),
            max_insertion: Mm::try_new(max_insertion).unwrap(),
        }
    }

    fn rail_cradle() -> FeatureKind {
        FeatureKind::RailCradle {
            clamp_length: Mm::from_const(40.0),
        }
    }

    fn saddle_rails() -> FeatureKind {
        FeatureKind::SaddleRails {
            rail_length: Mm::from_const(250.0),
        }
    }

    fn part_link(name: &str, parts: &[(FeatureName, FeatureKind)]) -> PartLink {
        let features = Features::new(
            parts
                .iter()
                .map(|&(name, kind)| Feature {
                    name,
                    pose: Pose::at_origin(),
                    kind,
                })
                .collect(),
        );
        PartLink::new(name, features).expect("test link name is non-empty")
    }

    fn attach(link: &str, feature: FeatureName) -> FeatureAttachment {
        FeatureAttachment {
            link: link.into(),
            feature,
        }
    }

    fn connect(name: &str, parent: FeatureAttachment, child: FeatureAttachment) -> Connection {
        Connection::new(name, parent, child).expect("test joint is valid")
    }

    fn cup_in_frame(
        bore: LowerBore,
        standard: LowerCupStandard,
    ) -> Result<Tree<FeatureKind>, BikeError> {
        build_bike_tree(
            vec![
                part_link(
                    "frame",
                    &[(
                        FeatureName::HeadTubeBottom,
                        FeatureKind::LowerHeadsetBore { bore },
                    )],
                ),
                part_link(
                    "lower_cup",
                    &[(
                        FeatureName::LowerCupHeadTubeSeat,
                        FeatureKind::LowerCupInBore { standard },
                    )],
                ),
            ],
            vec![connect(
                "cup_in_head_tube",
                attach("frame", FeatureName::HeadTubeBottom),
                attach("lower_cup", FeatureName::LowerCupHeadTubeSeat),
            )],
        )
    }

    fn fork_in_cup(
        standard: LowerCupStandard,
        steerer: Steerer,
    ) -> Result<Tree<FeatureKind>, BikeError> {
        build_bike_tree(
            vec![
                part_link(
                    "lower_cup",
                    &[(
                        FeatureName::LowerCupCrownRaceSeat,
                        FeatureKind::CrownRaceSeat { standard },
                    )],
                ),
                part_link(
                    "fork",
                    &[(FeatureName::CrownRace, FeatureKind::CrownRace { steerer })],
                ),
            ],
            vec![connect(
                "fork_in_cup",
                attach("lower_cup", FeatureName::LowerCupCrownRaceSeat),
                attach("fork", FeatureName::CrownRace),
            )],
        )
    }

    fn seatpost_in_frame(
        frame_bore: FeatureKind,
        post_shaft: FeatureKind,
    ) -> Result<Tree<FeatureKind>, BikeError> {
        build_bike_tree(
            vec![
                part_link("frame", &[(FeatureName::Collar, frame_bore)]),
                part_link(
                    "seatpost",
                    &[(FeatureName::SeatpostShaftBottom, post_shaft)],
                ),
            ],
            vec![connect(
                "seat_insertion",
                attach("frame", FeatureName::Collar),
                attach("seatpost", FeatureName::SeatpostShaftBottom),
            )],
        )
    }

    fn frame_and_seatpost() -> (Vec<PartLink>, Vec<Connection>) {
        let links = vec![
            part_link("frame", &[(FeatureName::Collar, seat_tube_bore())]),
            part_link(
                "seatpost",
                &[
                    (FeatureName::SeatpostShaftBottom, seatpost_shaft()),
                    (FeatureName::SeatpostCradle, rail_cradle()),
                ],
            ),
        ];
        let connections = vec![connect(
            "seat_insertion",
            attach("frame", FeatureName::Collar),
            attach("seatpost", FeatureName::SeatpostShaftBottom),
        )];
        (links, connections)
    }

    #[test]
    fn insertion_limits_honor_the_stricter_part_at_each_end() {
        let post_limits = seatpost_in_frame(bore(80.0, 290.0), shaft(100.0, 270.0))
            .expect("ranges overlap")
            .slide_limits("seat_insertion");
        assert_eq!(
            post_limits,
            Some((Mm::from_const(100.0), Mm::from_const(270.0)))
        );

        let frame_limits = seatpost_in_frame(bore(120.0, 250.0), shaft(100.0, 270.0))
            .expect("ranges overlap")
            .slide_limits("seat_insertion");
        assert_eq!(
            frame_limits,
            Some((Mm::from_const(120.0), Mm::from_const(250.0)))
        );
    }

    #[test]
    fn rejects_insertion_ranges_that_do_not_overlap() {
        let err = seatpost_in_frame(bore(200.0, 290.0), shaft(100.0, 150.0)).unwrap_err();
        assert_eq!(
            err,
            BikeError::IncompatibleParts(IncompatibleParts::SeatpostInSeatTube {
                frame_min: Mm::from_const(200.0),
                frame_max: Mm::from_const(290.0),
                post_min: Mm::from_const(100.0),
                post_max: Mm::from_const(150.0),
            })
        );
    }

    #[test]
    fn the_lower_cup_must_fit_the_head_tube_bore() {
        assert!(cup_in_frame(LowerBore::Pressed44, LowerCupStandard::Ec44).is_ok());
        let err = cup_in_frame(LowerBore::Pressed56, LowerCupStandard::Ec44).unwrap_err();
        assert_eq!(
            err,
            BikeError::IncompatibleParts(IncompatibleParts::LowerCupInBore {
                bore: LowerBore::Pressed56,
                cup: LowerCupStandard::Ec44,
                required_bore: LowerBore::Pressed44,
            })
        );
    }

    #[test]
    fn the_lower_cup_must_take_the_fork_steerer() {
        assert!(fork_in_cup(LowerCupStandard::Ec44, Steerer::Tapered).is_ok());
        assert!(fork_in_cup(LowerCupStandard::Zs44, Steerer::Straight118).is_ok());
        let err = fork_in_cup(LowerCupStandard::Zs44, Steerer::Tapered).unwrap_err();
        assert_eq!(
            err,
            BikeError::IncompatibleParts(IncompatibleParts::SteererInLowerCup {
                cup: LowerCupStandard::Zs44,
                steerer: Steerer::Tapered,
            })
        );
    }

    #[test]
    fn rejects_a_direct_connection_from_seatpost_cradle_to_saddle_rails() {
        let saddle = build_bike_tree(
            vec![
                part_link("seatpost", &[(FeatureName::SeatpostCradle, rail_cradle())]),
                part_link("saddle", &[(FeatureName::SaddleRails, saddle_rails())]),
            ],
            vec![connect(
                "saddle_clamp",
                attach("seatpost", FeatureName::SeatpostCradle),
                attach("saddle", FeatureName::SaddleRails),
            )],
        );
        assert!(saddle.unwrap_err().to_string().contains("cannot connect"));
    }

    fn post_and_clamp_head(
        post_length: Mm,
        head_length: Mm,
    ) -> Result<Tree<FeatureKind>, BikeError> {
        let links = vec![
            part_link(
                "post",
                &[(
                    FeatureName::SeatpostCradle,
                    FeatureKind::RailCradle {
                        clamp_length: post_length,
                    },
                )],
            ),
            part_link(
                "head",
                &[
                    (
                        FeatureName::SaddleClampHeadPivot,
                        FeatureKind::ClampHeadPivot,
                    ),
                    (
                        FeatureName::SaddleRailClamp,
                        FeatureKind::RailClamp {
                            clamp_length: head_length,
                        },
                    ),
                ],
            ),
        ];
        let connection = Connection::new(
            "tilt",
            attach("post", FeatureName::SeatpostCradle),
            attach("head", FeatureName::SaddleClampHeadPivot),
        )
        .unwrap();
        build_bike_tree(links, vec![connection])
    }

    #[test]
    fn the_clamp_head_footprint_must_be_positive_and_match_the_post() {
        assert!(post_and_clamp_head(Mm::from_const(40.0), Mm::from_const(41.0)).is_err());
        for length in [Mm::ZERO, Mm::from_const(-1.0)] {
            assert!(post_and_clamp_head(length, length).is_err());
        }
    }

    fn clamp_head_and_saddle(
        clamp_feature: FeatureName,
        clamp_length: Mm,
    ) -> Result<Tree<FeatureKind>, BikeError> {
        let links = vec![
            part_link(
                "head",
                &[(clamp_feature, FeatureKind::RailClamp { clamp_length })],
            ),
            part_link("saddle", &[(FeatureName::SaddleRails, saddle_rails())]),
        ];
        let connection = Connection::new(
            "offset",
            attach("head", clamp_feature),
            attach("saddle", FeatureName::SaddleRails),
        )
        .unwrap();
        build_bike_tree(links, vec![connection])
    }

    #[test]
    fn rejects_invalid_rail_clamp_lengths() {
        for length in [-1.0, 0.0] {
            let err =
                clamp_head_and_saddle(FeatureName::SaddleRailClamp, Mm::try_new(length).unwrap())
                    .unwrap_err();
            assert!(matches!(err, BikeError::InvalidInput(_)));
        }
        let err =
            clamp_head_and_saddle(FeatureName::SaddleRailClamp, Mm::from_const(251.0)).unwrap_err();
        assert_eq!(
            err,
            BikeError::IncompatibleParts(IncompatibleParts::ClampOnSaddleRails {
                clamp_length: Mm::from_const(251.0),
                rail_length: Mm::from_const(250.0),
            })
        );
    }

    #[test]
    fn the_clamp_may_fill_the_marked_rail_with_zero_travel() {
        let tree =
            clamp_head_and_saddle(FeatureName::SaddleRailClamp, Mm::from_const(250.0)).unwrap();
        assert_eq!(tree.slide_limits("offset"), Some((Mm::ZERO, Mm::ZERO)));
    }

    #[test]
    fn rail_offset_must_use_the_clamp_heads_named_rail_clamp() {
        assert!(
            clamp_head_and_saddle(FeatureName::SaddleClampHeadPivot, Mm::from_const(40.0)).is_err()
        );
    }

    #[test]
    fn rejects_a_landmark_as_either_end_of_a_joint() {
        let (mut links, _) = frame_and_seatpost();
        links.push(part_link(
            "saddle",
            &[(FeatureName::Brp, FeatureKind::Landmark)],
        ));
        let connections = vec![connect(
            "to_landmark",
            attach("frame", FeatureName::Collar),
            attach("saddle", FeatureName::Brp),
        )];
        let err = build_bike_tree(links, connections).unwrap_err();
        assert!(err.to_string().contains("cannot connect"));
    }

    #[test]
    fn rejects_missing_feature_missing_link_and_empty_names() {
        let (links, _) = frame_and_seatpost();
        let err = build_bike_tree(
            links.clone(),
            vec![connect(
                "bad",
                attach("frame", FeatureName::HeadTubeTop),
                attach("seatpost", FeatureName::SeatpostShaftBottom),
            )],
        )
        .unwrap_err();
        assert!(err.to_string().contains("which link frame does not have"));

        let err = build_bike_tree(
            links,
            vec![connect(
                "dangling",
                attach("frame", FeatureName::Collar),
                attach("stem", FeatureName::SteererClampBottom),
            )],
        )
        .unwrap_err();
        assert!(err.to_string().contains("names link stem"));

        assert!(PartLink::new("", Features::new(vec![])).is_err());
        assert!(
            Connection::new(
                "",
                attach("frame", FeatureName::HeadTubeBottom),
                attach("cup", FeatureName::LowerCupHeadTubeSeat),
            )
            .is_err()
        );

        // Sanity-check that valid headset bore feature is accepted by helper.
        assert!(matches!(
            head_tube_bottom(),
            FeatureKind::LowerHeadsetBore { .. }
        ));
    }

    #[test]
    fn cockpit_mating_derives_spacer_limits_and_allows_revolute_bar_clamp() {
        let tree = build_bike_tree(
            vec![
                part_link(
                    "frame",
                    &[(FeatureName::HeadTubeTop, FeatureKind::UpperHeadset)],
                ),
                part_link(
                    "upper_headset",
                    &[
                        (
                            FeatureName::UpperHeadsetHeadTubeSeat,
                            FeatureKind::UpperHeadsetCup,
                        ),
                        (
                            FeatureName::UpperHeadsetTop,
                            FeatureKind::SpacerStack {
                                max_spacers: Mm::from_const(40.0),
                            },
                        ),
                    ],
                ),
                part_link(
                    "stem",
                    &[
                        (
                            FeatureName::SteererClampBottom,
                            FeatureKind::SteererClamp {
                                clamp_height: Mm::from_const(40.0),
                            },
                        ),
                        (FeatureName::BarClamp, FeatureKind::BarClamp),
                    ],
                ),
                part_link(
                    "handlebar",
                    &[(FeatureName::HandlebarClamp, FeatureKind::ClampedBar)],
                ),
            ],
            vec![
                connect(
                    "upper_headset_on_frame",
                    attach("frame", FeatureName::HeadTubeTop),
                    attach("upper_headset", FeatureName::UpperHeadsetHeadTubeSeat),
                ),
                Connection::new(
                    "stem_spacers",
                    attach("upper_headset", FeatureName::UpperHeadsetTop),
                    attach("stem", FeatureName::SteererClampBottom),
                )
                .unwrap(),
                Connection::new(
                    "bar_clamp",
                    attach("stem", FeatureName::BarClamp),
                    attach("handlebar", FeatureName::HandlebarClamp),
                )
                .unwrap(),
            ],
        )
        .unwrap();
        assert_eq!(
            tree.slide_limits("stem_spacers"),
            Some((Mm::ZERO, Mm::from_const(40.0)))
        );
        let bar_clamp = tree
            .joints()
            .iter()
            .find(|joint| joint.name() == "bar_clamp")
            .unwrap();
        assert_eq!(bar_clamp.motion(), JointMotion::Revolute { limits: None });
    }

    #[test]
    fn rejects_negative_max_spacers_on_spacer_stack() {
        let result = build_bike_tree(
            vec![
                part_link(
                    "upper_headset",
                    &[(
                        FeatureName::UpperHeadsetTop,
                        FeatureKind::SpacerStack {
                            max_spacers: Mm::from_const(-5.0),
                        },
                    )],
                ),
                part_link(
                    "stem",
                    &[(
                        FeatureName::SteererClampBottom,
                        FeatureKind::SteererClamp {
                            clamp_height: Mm::from_const(40.0),
                        },
                    )],
                ),
            ],
            vec![
                Connection::new(
                    "stem_spacers",
                    attach("upper_headset", FeatureName::UpperHeadsetTop),
                    attach("stem", FeatureName::SteererClampBottom),
                )
                .unwrap(),
            ],
        );
        assert!(result.is_err());
    }

    #[test]
    fn suspension_fork_and_linkage_post_mate_as_passive_prismatic_joints() {
        use crate::parts::{
            ForkSpec, SeatpostSpec, fork_crown_features, fork_lowers_features,
            seatpost_cradle_features, seatpost_shaft_features,
        };
        use kinematics::JointRole;

        let fork_spec = ForkSpec::suspension(
            Mm::from_const(514.5),
            Mm::from_const(44.0),
            Mm::from_const(110.0),
            Steerer::Tapered,
        )
        .unwrap();
        let post_spec = SeatpostSpec::linkage(
            Mm::from_const(350.0),
            Mm::from_const(100.0),
            Mm::from_const(260.0),
            Mm::from_const(7.0),
            Mm::from_const(44.0),
            Mm::from_const(-4.3),
            Mm::from_const(5.5),
        )
        .unwrap();

        let tree = build_bike_tree(
            vec![
                PartLink::new("fork_crown", fork_crown_features(&fork_spec).unwrap()).unwrap(),
                PartLink::new("fork_lowers", fork_lowers_features(&fork_spec).unwrap()).unwrap(),
                PartLink::new("post_shaft", seatpost_shaft_features(&post_spec).unwrap()).unwrap(),
                PartLink::new("post_cradle", seatpost_cradle_features(&post_spec).unwrap())
                    .unwrap(),
            ],
            vec![
                connect(
                    "fork_sag",
                    attach("fork_crown", FeatureName::ForkStanchions),
                    attach("fork_lowers", FeatureName::ForkLowers),
                ),
                connect(
                    "post_sag",
                    attach("post_shaft", FeatureName::SeatpostLinkageBase),
                    attach("post_cradle", FeatureName::SeatpostLinkageSlider),
                ),
            ],
        );
        // Two disconnected subtrees should be rejected by kinematics::build_tree; test each subtree separately.
        assert!(tree.is_err());

        let fork_tree = build_bike_tree(
            vec![
                PartLink::new("fork_crown", fork_crown_features(&fork_spec).unwrap()).unwrap(),
                PartLink::new("fork_lowers", fork_lowers_features(&fork_spec).unwrap()).unwrap(),
            ],
            vec![connect(
                "fork_sag",
                attach("fork_crown", FeatureName::ForkStanchions),
                attach("fork_lowers", FeatureName::ForkLowers),
            )],
        )
        .unwrap();
        let fork_joint = &fork_tree.joints()[0];
        assert_eq!(fork_joint.role(), Some(JointRole::Passive));
        assert_eq!(
            fork_joint.motion(),
            JointMotion::Prismatic {
                direction: SlideDirection::NegativeX,
                min: Mm::ZERO,
                max: Mm::from_const(110.0),
            }
        );

        let post_tree = build_bike_tree(
            vec![
                PartLink::new("post_shaft", seatpost_shaft_features(&post_spec).unwrap()).unwrap(),
                PartLink::new("post_cradle", seatpost_cradle_features(&post_spec).unwrap())
                    .unwrap(),
            ],
            vec![connect(
                "post_sag",
                attach("post_shaft", FeatureName::SeatpostLinkageBase),
                attach("post_cradle", FeatureName::SeatpostLinkageSlider),
            )],
        )
        .unwrap();
        let post_joint = &post_tree.joints()[0];
        assert_eq!(post_joint.role(), Some(JointRole::Passive));
        assert_eq!(
            post_joint.motion(),
            JointMotion::Prismatic {
                direction: SlideDirection::PositiveX,
                min: Mm::ZERO,
                max: post_spec.sag_distance().unwrap(),
            }
        );

        let mismatched = build_bike_tree(
            vec![
                PartLink::new("fork_crown", fork_crown_features(&fork_spec).unwrap()).unwrap(),
                PartLink::new("post_cradle", seatpost_cradle_features(&post_spec).unwrap())
                    .unwrap(),
            ],
            vec![connect(
                "bad_sag",
                attach("fork_crown", FeatureName::ForkStanchions),
                attach("post_cradle", FeatureName::SeatpostLinkageSlider),
            )],
        );
        assert!(
            mismatched
                .unwrap_err()
                .to_string()
                .contains("cannot connect")
        );

        let fork_100 = ForkSpec::suspension(
            Mm::from_const(504.5),
            Mm::from_const(44.0),
            Mm::from_const(100.0),
            Steerer::Tapered,
        )
        .unwrap();
        let mismatched_fork = build_bike_tree(
            vec![
                PartLink::new("fork_crown", fork_crown_features(&fork_spec).unwrap()).unwrap(),
                PartLink::new("fork_lowers", fork_lowers_features(&fork_100).unwrap()).unwrap(),
            ],
            vec![connect(
                "fork_sag",
                attach("fork_crown", FeatureName::ForkStanchions),
                attach("fork_lowers", FeatureName::ForkLowers),
            )],
        );
        assert!(
            mismatched_fork
                .unwrap_err()
                .to_string()
                .contains("matching positive fork travel")
        );

        let other_post = SeatpostSpec::linkage(
            Mm::from_const(350.0),
            Mm::from_const(100.0),
            Mm::from_const(260.0),
            Mm::from_const(7.0),
            Mm::from_const(44.0),
            Mm::from_const(-6.0),
            Mm::from_const(4.0),
        )
        .unwrap();
        let mismatched_post = build_bike_tree(
            vec![
                PartLink::new("post_shaft", seatpost_shaft_features(&post_spec).unwrap()).unwrap(),
                PartLink::new(
                    "post_cradle",
                    seatpost_cradle_features(&other_post).unwrap(),
                )
                .unwrap(),
            ],
            vec![connect(
                "post_sag",
                attach("post_shaft", FeatureName::SeatpostLinkageBase),
                attach("post_cradle", FeatureName::SeatpostLinkageSlider),
            )],
        );
        assert!(
            mismatched_post
                .unwrap_err()
                .to_string()
                .contains("matching linkage deflection")
        );

        let rotated_post = SeatpostSpec::linkage(
            Mm::from_const(350.0),
            Mm::from_const(100.0),
            Mm::from_const(260.0),
            Mm::from_const(7.0),
            Mm::from_const(44.0),
            Mm::from_const(-5.5),
            Mm::from_const(4.3),
        )
        .unwrap();
        assert_eq!(post_spec.sag_distance(), rotated_post.sag_distance());
        let same_step_diff_heading = build_bike_tree(
            vec![
                PartLink::new("post_shaft", seatpost_shaft_features(&post_spec).unwrap()).unwrap(),
                PartLink::new(
                    "post_cradle",
                    seatpost_cradle_features(&rotated_post).unwrap(),
                )
                .unwrap(),
            ],
            vec![connect(
                "post_sag",
                attach("post_shaft", FeatureName::SeatpostLinkageBase),
                attach("post_cradle", FeatureName::SeatpostLinkageSlider),
            )],
        );
        assert!(
            same_step_diff_heading
                .unwrap_err()
                .to_string()
                .contains("matching linkage deflection")
        );

        let same_step_mismatched_pose = build_bike_tree(
            vec![
                PartLink::new(
                    "post_shaft",
                    Features::new(vec![Feature {
                        name: FeatureName::SeatpostLinkageBase,
                        pose: Pose::new(Point::origin(), Heading::new(Deg::from_const(120.0))),
                        kind: FeatureKind::SeatpostLinkage {
                            sag_step: Mm::from_const(7.0),
                        },
                    }]),
                )
                .unwrap(),
                PartLink::new(
                    "post_cradle",
                    Features::new(vec![Feature {
                        name: FeatureName::SeatpostLinkageSlider,
                        pose: Pose::new(Point::origin(), Heading::new(Deg::from_const(135.0))),
                        kind: FeatureKind::SeatpostLinkageSlider {
                            sag_step: Mm::from_const(7.0),
                        },
                    }]),
                )
                .unwrap(),
            ],
            vec![connect(
                "post_sag",
                attach("post_shaft", FeatureName::SeatpostLinkageBase),
                attach("post_cradle", FeatureName::SeatpostLinkageSlider),
            )],
        );
        assert!(
            same_step_mismatched_pose
                .unwrap_err()
                .to_string()
                .contains("matching linkage deflection")
        );

        for bad_travel in [0.0, -5.0] {
            let bad_mm = Mm::try_new(bad_travel).unwrap();
            let err = build_bike_tree(
                vec![
                    part_link(
                        "fork_crown",
                        &[(
                            FeatureName::ForkStanchions,
                            FeatureKind::ForkStanchions { travel: bad_mm },
                        )],
                    ),
                    part_link(
                        "fork_lowers",
                        &[(
                            FeatureName::ForkLowers,
                            FeatureKind::ForkLowers { travel: bad_mm },
                        )],
                    ),
                ],
                vec![connect(
                    "fork_sag",
                    attach("fork_crown", FeatureName::ForkStanchions),
                    attach("fork_lowers", FeatureName::ForkLowers),
                )],
            )
            .unwrap_err();
            assert!(err.to_string().contains("matching positive fork travel"));
        }

        let negative_sag_step = Mm::from_const(-1.0);
        let neg_post = build_bike_tree(
            vec![
                part_link(
                    "post_shaft",
                    &[(
                        FeatureName::SeatpostLinkageBase,
                        FeatureKind::SeatpostLinkage {
                            sag_step: negative_sag_step,
                        },
                    )],
                ),
                part_link(
                    "post_cradle",
                    &[(
                        FeatureName::SeatpostLinkageSlider,
                        FeatureKind::SeatpostLinkageSlider {
                            sag_step: negative_sag_step,
                        },
                    )],
                ),
            ],
            vec![connect(
                "post_sag",
                attach("post_shaft", FeatureName::SeatpostLinkageBase),
                attach("post_cradle", FeatureName::SeatpostLinkageSlider),
            )],
        )
        .unwrap_err();
        assert!(neg_post.to_string().contains("matching linkage deflection"));
    }

    #[test]
    fn ground_placement_feature_point_rejects_missing_link_and_missing_feature() {
        let (links, connections, _, _) =
            wheeled_frameset_parts(Mm::from_const(350.0), Mm::from_const(350.0));
        let tree = build_bike_tree(links, connections).unwrap();
        let ground = place_on_ground(&tree, &Configuration::default(), &BikeLoad::Static).unwrap();

        let missing_link = ground
            .feature_point("ghost", FeatureName::Collar)
            .unwrap_err();
        assert!(matches!(missing_link, BikeError::InvalidInput(_)));
        assert!(missing_link.to_string().contains("not in the tree"));

        let missing_feature = ground.feature_point("frame", FeatureName::Brp).unwrap_err();
        assert!(matches!(missing_feature, BikeError::InvalidInput(_)));
        assert!(missing_feature.to_string().contains("has no feature"));
    }

    #[test]
    fn handling_metrics_measures_horizontal_wheelbase_on_mixed_wheels() {
        let rear_r = Mm::from_const(350.0);
        let front_r = Mm::from_const(372.0);
        let (links, connections, _, _) = wheeled_frameset_parts(rear_r, front_r);
        let tree = build_bike_tree(links, connections).unwrap();
        let ground = place_on_ground(&tree, &Configuration::default(), &BikeLoad::Static).unwrap();
        let metrics = handling_metrics(&ground).unwrap();

        let contact_dx =
            (ground.front_tire_contact().point() - ground.rear_tire_contact().point()).dx();
        assert!((metrics.wheelbase.value() - contact_dx.value()).abs() < 1e-9);

        let rear_axle = ground
            .feature_point("frame", FeatureName::RearAxle)
            .unwrap()
            .point();
        let front_axle = ground
            .feature_point("fork", FeatureName::FrontAxle)
            .unwrap()
            .point();
        let euclidean = rear_axle.distance_to(front_axle);
        assert!(euclidean.value() - metrics.wheelbase.value() > 0.1);
    }

    #[test]
    fn sketch_maps_match_assembled_link_names_for_rigid_and_suspension_builds() {
        use crate::parts::{
            FrameChart, LowerBore, LowerCupStandard, ReachDimension, SaddleMeasurements,
            SeatTubeDimension, Steerer,
        };
        use crate::units::SagPct;
        use std::collections::BTreeSet;

        let lower_cup = LowerCupSpec::new(LowerCupStandard::Ec44, Mm::from_const(12.0)).unwrap();
        let frame = FrameSpec::new(FrameChart {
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
        .unwrap();
        let wheel = WheelSpec::new(Mm::from_const(372.0)).unwrap();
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
        let max_spacers = Mm::from_const(40.0);
        let upper_headset = UpperHeadsetSpec::new(Mm::from_const(6.0)).unwrap();
        let stem = StemSpec::new(
            Mm::from_const(40.0),
            Mm::from_const(80.0),
            Deg::from_const(-6.0),
        )
        .unwrap();
        let handlebar =
            HandlebarSpec::new(Vector::new(Mm::from_const(-58.0), Mm::from_const(36.0))).unwrap();

        let cases = [
            (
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
            ),
            (
                ForkSpec::suspension(
                    Mm::from_const(514.5),
                    Mm::from_const(44.0),
                    Mm::from_const(110.0),
                    Steerer::Tapered,
                )
                .unwrap(),
                Some(SagPct::new(15.0).unwrap()),
                SeatpostSpec::linkage(
                    Mm::from_const(350.0),
                    Mm::from_const(100.0),
                    Mm::from_const(260.0),
                    Mm::from_const(7.0),
                    Mm::from_const(44.0),
                    Mm::from_const(-4.3),
                    Mm::from_const(5.5),
                )
                .unwrap(),
            ),
        ];

        for (fork, fork_sag, seatpost) in cases {
            let rear_parts = RearFramesetParts {
                frame,
                bottom_bracket: BottomBracketSpec::concentric(),
                lower_cup,
                fork,
                rear_wheel: wheel,
                front_wheel: wheel,
                seatpost,
                saddle,
            };
            let rear_tree = assemble_rear_frameset(&rear_parts, fork_sag).unwrap().tree;
            let rear_sketches = rear_frameset_sketches(&rear_parts).unwrap();
            let rear_tree_links: BTreeSet<&str> = rear_tree
                .links()
                .iter()
                .map(kinematics::Link::name)
                .collect();
            let rear_sketch_links: BTreeSet<&str> =
                rear_sketches.iter().map(|(name, _)| name).collect();
            assert_eq!(rear_tree_links, rear_sketch_links);

            let full_parts = BikeParts {
                frame,
                bottom_bracket: BottomBracketSpec::concentric(),
                lower_cup,
                upper_headset,
                fork,
                rear_wheel: wheel,
                front_wheel: wheel,
                seatpost,
                saddle,
                stem,
                handlebar,
            };
            let full_tree = assemble_bike(&full_parts, fork_sag, max_spacers)
                .unwrap()
                .tree;
            let full_sketches = bike_sketches(&full_parts).unwrap();
            let full_tree_links: BTreeSet<&str> = full_tree
                .links()
                .iter()
                .map(kinematics::Link::name)
                .collect();
            let full_sketch_links: BTreeSet<&str> =
                full_sketches.iter().map(|(name, _)| name).collect();
            assert_eq!(full_tree_links, full_sketch_links);
        }

        // Mismatched fork sag (Some on rigid, None on suspension) fails assembly cleanly.
        let rigid_rear = RearFramesetParts {
            frame,
            bottom_bracket: BottomBracketSpec::concentric(),
            lower_cup,
            fork: cases[0].0,
            rear_wheel: wheel,
            front_wheel: wheel,
            seatpost: cases[0].2,
            saddle,
        };
        assert!(matches!(
            assemble_rear_frameset(&rigid_rear, Some(SagPct::new(15.0).unwrap())).unwrap_err(),
            BikeError::InvalidInput(_)
        ));
        let susp_rear = RearFramesetParts {
            fork: cases[1].0,
            ..rigid_rear
        };
        assert!(matches!(
            assemble_rear_frameset(&susp_rear, None).unwrap_err(),
            BikeError::InvalidInput(_)
        ));
        let full_parts = BikeParts {
            frame,
            bottom_bracket: BottomBracketSpec::concentric(),
            lower_cup,
            upper_headset,
            fork: cases[0].0,
            rear_wheel: wheel,
            front_wheel: wheel,
            seatpost: cases[0].2,
            saddle,
            stem,
            handlebar,
        };
        assert!(matches!(
            assemble_bike(&full_parts, None, Mm::from_const(-1.0)).unwrap_err(),
            BikeError::InvalidInput(_)
        ));
    }

    #[test]
    fn neutral_configuration_handles_full_rear_only_and_ebb_trees() {
        use crate::parts::{
            ForkSpec, FrameChart, FrameSpec, HandlebarSpec, LowerBore, LowerCupSpec,
            LowerCupStandard, ReachDimension, SaddleMeasurements, SaddleSpec, SeatTubeDimension,
            SeatpostSpec, Steerer, StemSpec, UpperHeadsetSpec, WheelSpec,
        };
        let frame = FrameSpec::new(FrameChart {
            reach: ReachDimension::Reach(Mm::from_const(430.0)),
            stack: Mm::from_const(635.0),
            head_tube_angle: Deg::from_const(68.0),
            seat_tube_angle: Deg::from_const(74.0),
            head_tube_length: Mm::from_const(120.0),
            seat_tube: SeatTubeDimension::Length(Mm::from_const(490.0)),
            bb_drop: Mm::from_const(70.0),
            chainstay: Mm::from_const(445.0),
            lower_bore: LowerBore::Pressed44,
            min_post_insertion: Mm::from_const(120.0),
            max_post_insertion: Mm::from_const(290.0),
        })
        .unwrap();
        let wheel = WheelSpec::new(Mm::from_const(372.0)).unwrap();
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
        let cup = LowerCupSpec::new(LowerCupStandard::Ec44, Mm::from_const(12.0)).unwrap();

        // 1. Full bike with EBB whose bounds exclude 0 deg (+30..+90 deg).
        let ebb_excl_zero = BottomBracketSpec::eccentric(
            Mm::from_const(8.5),
            Deg::from_const(30.0),
            Deg::from_const(90.0),
        )
        .unwrap();
        let full = assemble_bike(
            &BikeParts {
                frame,
                bottom_bracket: ebb_excl_zero,
                lower_cup: cup,
                upper_headset: UpperHeadsetSpec::new(Mm::from_const(6.0)).unwrap(),
                fork,
                rear_wheel: wheel,
                front_wheel: wheel,
                seatpost: post,
                saddle,
                stem: StemSpec::new(
                    Mm::from_const(40.0),
                    Mm::from_const(80.0),
                    Deg::from_const(6.0),
                )
                .unwrap(),
                handlebar: HandlebarSpec::new(crate::geometry::Vector::new(
                    Mm::from_const(-58.0),
                    Mm::from_const(36.0),
                ))
                .unwrap(),
            },
            None,
            Mm::from_const(30.0),
        )
        .unwrap();
        let full_cfg = neutral_configuration(&full.tree).unwrap();
        assert_eq!(
            full_cfg.get("seat_insertion"),
            Some(JointValue::Distance(Mm::from_const(120.0)))
        );
        assert_eq!(
            full_cfg.get("rail_offset"),
            Some(JointValue::Distance(Mm::ZERO))
        );
        assert_eq!(
            full_cfg.get("stem_spacers"),
            Some(JointValue::Distance(Mm::ZERO))
        );
        assert_eq!(
            full_cfg.get("bottom_bracket"),
            Some(JointValue::Angle(Deg::from_const(30.0)))
        );
        assert!(place_on_ground(&full.tree, &full_cfg, &full.dynamic_load).is_ok());

        // 2. Rear-only frameset with EBB whose bounds include 0 deg (-60..+60 deg).
        let rear = assemble_rear_frameset(
            &RearFramesetParts {
                frame,
                bottom_bracket: BottomBracketSpec::eccentric(
                    Mm::from_const(8.5),
                    Deg::from_const(-60.0),
                    Deg::from_const(60.0),
                )
                .unwrap(),
                lower_cup: cup,
                fork,
                rear_wheel: wheel,
                front_wheel: wheel,
                seatpost: post,
                saddle,
            },
            None,
        )
        .unwrap();
        let rear_cfg = neutral_configuration(&rear.tree).unwrap();
        assert_eq!(rear_cfg.get("stem_spacers"), None);
        assert_eq!(rear_cfg.get("bar_clamp"), None);
        assert_eq!(
            rear_cfg.get("bottom_bracket"),
            Some(JointValue::Angle(Deg::ZERO))
        );
        assert!(place_on_ground(&rear.tree, &rear_cfg, &rear.dynamic_load).is_ok());
    }
}
