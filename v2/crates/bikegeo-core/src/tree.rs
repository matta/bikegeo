//! Kinematic tree: links joined by joints into one tree rooted at a base link.
//!
//! A [`Link`] is a rigid body that carries its part's named [`Features`]. A
//! [`Joint`] connects one link's feature (the parent) to another link's
//! feature (the child) and says how the child may move relative to the parent:
//! fixed, prismatic (sliding), or revolute (turning). The rider's configuration
//! sets every movable joint.
//!
//! [`build_tree`] is the only way to make a [`Tree`]. It checks the structure:
//! names are unique, every joint attaches to features that exist, every child
//! link has exactly one parent joint, and all links hang from one base link.
//! It also checks that each joint is valid: the two features it joins must be a
//! pair that the current assembly in `bike.rs` connects, and the joint's motion
//! must be one that connection uses. A sliding joint's limits come from the two
//! features it joins, never from the caller.
//!
//! [`place`] computes where each link sits for a set of joint values.

use std::collections::{HashMap, HashSet};

use crate::error::BikeError;
use crate::features::{FeatureKind, FeatureName, Features};
use crate::geometry::{PartLocal, Pose, Transform};
use crate::parts::saddle::rail_offset_limit;
use crate::parts::{check_cup_fits_bore, check_cup_takes_steerer};
use crate::units::{Deg, Mm};

/// A rigid body in the tree, named, carrying the features its part defines.
#[derive(Clone, Debug, PartialEq)]
pub struct Link {
    name: String,
    features: Features,
}

impl Link {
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
}

/// One end of a joint: a feature on a named link.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Attachment {
    pub link: String,
    pub feature: FeatureName,
}

/// How a joint lets its child move relative to its parent.
///
/// Limits and direction are not part of it: [`build_tree`] works them out from
/// the two features the joint joins.
#[derive(Copy, Clone, Debug, PartialEq)]
pub enum JointKind {
    /// The child stays at its attachment, with no value to set.
    Fixed,
    /// The child slides relative to the parent.
    Prismatic,
    /// The feature frames coincide at zero. A positive angle turns the child
    /// counterclockwise about the parent feature's origin.
    Revolute,
}

impl JointKind {
    fn describe(self) -> &'static str {
        match self {
            Self::Fixed => "fixed",
            Self::Prismatic => "prismatic",
            Self::Revolute => "revolute",
        }
    }
}

/// A connection from a parent link's feature to a child link's feature.
#[derive(Clone, Debug, PartialEq)]
pub struct Joint {
    name: String,
    parent: Attachment,
    child: Attachment,
    kind: JointKind,
}

impl Joint {
    /// Rejects an empty name: joints are looked up by name, so a blank one cannot be found.
    pub fn new(
        name: impl Into<String>,
        parent: Attachment,
        child: Attachment,
        kind: JointKind,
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
            kind,
        })
    }

    pub fn name(&self) -> &str {
        &self.name
    }

    pub fn parent(&self) -> &Attachment {
        &self.parent
    }

    pub fn child(&self) -> &Attachment {
        &self.child
    }

    pub fn kind(&self) -> JointKind {
        self.kind
    }
}

/// How a joint in a built tree moves, worked out from the two features it joins.
// TODO: add motions the load sets rather than the rider (fork sag and post sag), and
// let `place` take a load to set them.
#[derive(Copy, Clone, Debug, PartialEq)]
enum Motion {
    Fixed,
    /// A positive distance moves the child along the parent feature's `-X`.
    SlideAlongNegativeX {
        min: Mm,
        max: Mm,
    },
    Turn,
}

/// Works out how a joint between these two features moves, from the features' own data.
///
/// Each accepted pair is a connection `bike.rs` makes between real parts: a seatpost
/// shaft slides in a seat tube, the clamp head turns on the cradle and grips
/// the saddle rails, and the lower cup seats in the head tube and takes the fork's
/// crown race. Landmarks are measurement frames, so nothing joins to them.
fn motion_for(
    joint: &Joint,
    parent: FeatureKind,
    child_features: &Features,
) -> Result<Motion, BikeError> {
    use FeatureKind as F;
    let child = child_features.get(joint.child().feature).kind;
    match (parent, child, joint.kind()) {
        (
            F::SeatTubeBore {
                min_insertion: frame_min,
                max_insertion: frame_max,
            },
            F::SeatpostShaft {
                min_insertion: post_min,
                max_insertion: post_max,
            },
            JointKind::Prismatic,
        ) => insertion_motion(joint.name(), (frame_min, frame_max), (post_min, post_max)),
        (F::RailCradle { clamp_length }, F::ClampHeadPivot, JointKind::Revolute) => {
            let head_clamp = child_features.find(FeatureName::SaddleRailClamp);
            if !matches!(head_clamp.map(|feature| feature.kind),
                Some(F::RailClamp { clamp_length: head_length })
                    if head_length == clamp_length && head_length > Mm::ZERO)
            {
                return Err(BikeError::InvalidInput(format!(
                    "joint {} needs a positive rail footprint matching the post's {clamp_length}",
                    joint.name()
                )));
            }
            Ok(Motion::Turn)
        }
        (F::RailClamp { clamp_length }, F::SaddleRails { rail_length }, JointKind::Prismatic)
            if joint.parent().feature == FeatureName::SaddleRailClamp =>
        {
            let limit = rail_offset_limit(rail_length, clamp_length)?;
            Ok(Motion::SlideAlongNegativeX {
                min: -limit,
                max: limit,
            })
        }
        (F::LowerHeadsetBore { bore }, F::LowerCupInBore { standard }, JointKind::Fixed) => {
            check_cup_fits_bore(bore, standard).map_err(|e| name_joint(joint, e))?;
            Ok(Motion::Fixed)
        }
        (F::CrownRaceSeat { standard }, F::CrownRace { steerer }, JointKind::Fixed) => {
            check_cup_takes_steerer(standard, steerer).map_err(|e| name_joint(joint, e))?;
            Ok(Motion::Fixed)
        }
        _ => Err(BikeError::InvalidInput(format!(
            "joint {} cannot connect {:?} to {:?} with a {} joint",
            joint.name(),
            parent,
            child,
            joint.kind().describe()
        ))),
    }
}

/// Says which joint a headset check failed at.
fn name_joint(joint: &Joint, err: BikeError) -> BikeError {
    match err {
        BikeError::IncompatibleHeadset(message) => {
            BikeError::IncompatibleHeadset(format!("joint {}: {message}", joint.name()))
        }
        other => other,
    }
}

/// The insertion range both the frame and the post allow.
///
/// The post must go in at least as far as each part requires, so the minimum is
/// the larger of the two minimums. It can go in no farther than either part
/// allows, so the maximum is the smaller of the two maximums.
fn insertion_motion(name: &str, frame: (Mm, Mm), post: (Mm, Mm)) -> Result<Motion, BikeError> {
    let (frame_min, frame_max) = frame;
    let (post_min, post_max) = post;
    let min = frame_min.max(post_min);
    let max = frame_max.min(post_max);
    if min > max {
        return Err(BikeError::InvalidInput(format!(
            "joint {name} has no insertion both parts allow: the post must go in at least {min}, \
             but can go in at most {max}"
        )));
    }
    Ok(Motion::SlideAlongNegativeX { min, max })
}

/// A validated kinematic tree. Fields are private so the checks in
/// [`build_tree`] cannot be bypassed.
#[derive(Clone, Debug, PartialEq)]
pub struct Tree {
    base: String,
    links: Vec<Link>,
    joints: Vec<Joint>,
    /// One per joint, in the same order as `joints`.
    motions: Vec<Motion>,
}

impl Tree {
    /// Name of the base link, the one that no joint's child attaches to.
    pub fn base_name(&self) -> &str {
        &self.base
    }

    pub fn links(&self) -> &[Link] {
        &self.links
    }

    pub fn joints(&self) -> &[Joint] {
        &self.joints
    }

    /// The range of values a sliding joint accepts, worked out from the two
    /// features it joins. `None` for a joint that does not slide or is absent.
    pub fn slide_limits(&self, joint: &str) -> Option<(Mm, Mm)> {
        let index = self.joints.iter().position(|j| j.name() == joint)?;
        match self.motions[index] {
            Motion::SlideAlongNegativeX { min, max } => Some((min, max)),
            Motion::Fixed | Motion::Turn => None,
        }
    }
}

/// Builds a [`Tree`] from links and joints, checking its structure and working out
/// how each joint moves.
///
/// Rejects: duplicate link or joint names; a joint naming a missing link or
/// feature; a joint whose parent and child are the same link; a joint joining a
/// pair of features, or using a motion, that the connections in `bike.rs` do not
/// use; a sliding joint whose two features allow no common range; a child link
/// with more than one parent joint; anything other than exactly one base link;
/// and links that do not all hang from the base (which also catches cycles among
/// links that have no path to the base).
///
/// It checks how parts connect, not whether the parts themselves or the build as a
/// whole make sense:
///
/// - A part's own dimensions are checked where the part is built, before its
///   features reach the tree.
/// - Which parts make up a build, such as one seatpost per seat tube, belongs to the
///   code that picks the parts. Several children may attach at one feature, as a
///   steerer carries spacers, a stem, and a top cap.
pub fn build_tree(links: Vec<Link>, joints: Vec<Joint>) -> Result<Tree, BikeError> {
    if links.is_empty() {
        return Err(BikeError::InvalidInput(
            "tree needs at least one link".into(),
        ));
    }

    let mut link_by_name: HashMap<&str, &Link> = HashMap::new();
    for link in &links {
        if link_by_name.insert(link.name(), link).is_some() {
            return Err(BikeError::InvalidInput(format!(
                "link {} is listed twice",
                link.name()
            )));
        }
    }

    let mut joint_names: HashSet<&str> = HashSet::new();
    let mut parent_joint_of: HashMap<&str, &str> = HashMap::new();
    let mut children_of: HashMap<&str, Vec<&str>> = HashMap::new();
    let mut motions = Vec::with_capacity(joints.len());
    for joint in &joints {
        if !joint_names.insert(joint.name()) {
            return Err(BikeError::InvalidInput(format!(
                "joint {} is listed twice",
                joint.name()
            )));
        }
        let parent_link = link_by_name
            .get(joint.parent().link.as_str())
            .ok_or_else(|| missing_link(joint.name(), &joint.parent().link))?;
        let child_link = link_by_name
            .get(joint.child().link.as_str())
            .ok_or_else(|| missing_link(joint.name(), &joint.child().link))?;
        for (end, link) in [(joint.parent(), parent_link), (joint.child(), child_link)] {
            if link.features().find(end.feature).is_none() {
                return Err(BikeError::InvalidInput(format!(
                    "joint {} attaches to {:?}, which link {} does not have",
                    joint.name(),
                    end.feature,
                    link.name()
                )));
            }
        }
        if joint.parent().link == joint.child().link {
            return Err(BikeError::InvalidInput(format!(
                "joint {} connects link {} to itself",
                joint.name(),
                joint.parent().link
            )));
        }
        // Both features were checked to exist just above.
        let parent_kind = parent_link.features().get(joint.parent().feature).kind;
        motions.push(motion_for(joint, parent_kind, child_link.features())?);
        if parent_joint_of
            .insert(child_link.name(), joint.name())
            .is_some()
        {
            return Err(BikeError::InvalidInput(format!(
                "link {} has more than one parent joint",
                child_link.name()
            )));
        }
        children_of
            .entry(parent_link.name())
            .or_default()
            .push(child_link.name());
    }

    let roots: Vec<&str> = links
        .iter()
        .map(Link::name)
        .filter(|name| !parent_joint_of.contains_key(name))
        .collect();
    let base = match roots.as_slice() {
        [only] => *only,
        _ => {
            return Err(BikeError::InvalidInput(format!(
                "tree needs exactly one base link, found {}",
                roots.len()
            )));
        }
    };

    let mut reached: HashSet<&str> = HashSet::new();
    let mut frontier = vec![base];
    while let Some(name) = frontier.pop() {
        if reached.insert(name) {
            frontier.extend(children_of.get(name).into_iter().flatten().copied());
        }
    }
    if reached.len() != links.len() {
        let unreached: Vec<&str> = links
            .iter()
            .map(Link::name)
            .filter(|name| !reached.contains(name))
            .collect();
        return Err(BikeError::InvalidInput(format!(
            "links {unreached:?} do not hang from base link {base}"
        )));
    }

    Ok(Tree {
        base: base.to_owned(),
        links,
        joints,
        motions,
    })
}

/// The value the rider sets for one active joint: a distance for a sliding joint,
/// an angle for a turning one.
#[derive(Copy, Clone, Debug, PartialEq)]
pub enum JointValue {
    /// Signed displacement along the joint's sliding direction.
    Distance(Mm),
    /// Counterclockwise from the aligned feature frames at zero.
    Angle(Deg),
}

/// The rider's value for each active joint, keyed by joint name.
#[derive(Clone, Debug, Default, PartialEq)]
pub struct Configuration {
    values: HashMap<String, JointValue>,
}

impl Configuration {
    /// Rejects a joint named twice, since one joint cannot take two values.
    pub fn new(values: Vec<(String, JointValue)>) -> Result<Self, BikeError> {
        let mut by_name = HashMap::new();
        for (name, value) in values {
            if by_name.insert(name.clone(), value).is_some() {
                return Err(BikeError::InvalidInput(format!(
                    "joint {name} is given a value twice"
                )));
            }
        }
        Ok(Self { values: by_name })
    }
}

/// Where each link sits in the base link's frame, keyed by link name.
#[derive(Clone, Debug)]
pub struct Placement {
    links: HashMap<String, Transform<PartLocal, PartLocal>>,
}

impl Placement {
    /// Transform from the link's own frame into the base link's frame, or `None`
    /// when the tree has no link of that name.
    pub fn link_in_base(&self, name: &str) -> Option<Transform<PartLocal, PartLocal>> {
        self.links.get(name).copied()
    }
}

/// Places every link for the given configuration, with the base link at the
/// identity transform.
///
/// Each joint moves its child so the child's feature lands on the parent's
/// feature, offset by the joint's motion. Joints are visited outward from the
/// base, so a child is placed after its parent.
///
/// Errors when a movable joint has no value, when a value has the wrong kind or
/// lies outside the limits [`build_tree`] worked out, and when the configuration
/// names a joint that is fixed or not in the tree.
pub fn place(tree: &Tree, configuration: &Configuration) -> Result<Placement, BikeError> {
    for name in configuration.values.keys() {
        match tree.joints().iter().position(|joint| joint.name() == name) {
            None => {
                return Err(BikeError::InvalidInput(format!(
                    "configuration sets joint {name}, which is not in the tree"
                )));
            }
            Some(index) if tree.motions[index] == Motion::Fixed => {
                return Err(BikeError::InvalidInput(format!(
                    "configuration sets joint {name}, which is fixed"
                )));
            }
            Some(_) => {}
        }
    }

    // TODO: level the base link so both wheels touch the ground.
    let mut placed: HashMap<String, Transform<PartLocal, PartLocal>> = HashMap::new();
    placed.insert(
        tree.base_name().to_owned(),
        Transform::from_origin_pose(Pose::at_origin()),
    );
    let mut pending: Vec<(&Joint, Motion)> = tree
        .joints
        .iter()
        .zip(tree.motions.iter().copied())
        .collect();
    while !pending.is_empty() {
        let mut still_pending = Vec::new();
        let count_before = pending.len();
        for (joint, motion) in pending {
            let Some(parent_in_base) = placed.get(&joint.parent().link).copied() else {
                still_pending.push((joint, motion));
                continue;
            };
            let moved = joint_motion(joint, motion, configuration)?;
            let parent_feature = feature_pose(tree, joint.parent())?;
            let child_feature = feature_pose(tree, joint.child())?;
            // Child link -> child feature -> parent feature (after the motion) -> parent link -> base.
            let child_in_base = Transform::<PartLocal, PartLocal>::from_origin_pose(child_feature)
                .inverse()
                .compose(Transform::from_origin_pose(moved))
                .compose(Transform::from_origin_pose(parent_feature))
                .compose(parent_in_base);
            placed.insert(joint.child().link.clone(), child_in_base);
        }
        if still_pending.len() == count_before {
            return Err(BikeError::InvalidInput(
                "some links cannot be reached from the base link".into(),
            ));
        }
        pending = still_pending;
    }
    Ok(Placement { links: placed })
}

/// The child feature's pose in the parent feature's frame for this joint's value.
fn joint_motion(
    joint: &Joint,
    motion: Motion,
    configuration: &Configuration,
) -> Result<Pose<PartLocal>, BikeError> {
    let value = configuration.values.get(joint.name()).copied();
    match (motion, value) {
        (Motion::Fixed, _) => Ok(Pose::at_origin()),
        (Motion::SlideAlongNegativeX { min, max }, Some(JointValue::Distance(distance))) => {
            check_range(joint.name(), distance, min, max)?;
            Ok(Pose::at_origin().advance(-distance))
        }
        (Motion::Turn, Some(JointValue::Angle(angle))) => Ok(Pose::at_origin().turn(angle)),
        (_, None) => Err(BikeError::InvalidInput(format!(
            "joint {} has no configured value",
            joint.name()
        ))),
        (_, Some(_)) => Err(BikeError::InvalidInput(format!(
            "joint {} takes the wrong kind of value",
            joint.name()
        ))),
    }
}

fn check_range(name: &str, value: Mm, min: Mm, max: Mm) -> Result<(), BikeError> {
    if value < min || value > max {
        return Err(BikeError::InvalidInput(format!(
            "joint {name} value {value} is outside its limits [{min}, {max}]"
        )));
    }
    Ok(())
}

/// The pose of an attachment's feature in its own link's frame.
fn feature_pose(tree: &Tree, attachment: &Attachment) -> Result<Pose<PartLocal>, BikeError> {
    let link = tree
        .links()
        .iter()
        .find(|link| link.name() == attachment.link)
        .ok_or_else(|| BikeError::InvalidInput(format!("no link named {}", attachment.link)))?;
    link.features()
        .find(attachment.feature)
        .map(|feature| feature.pose)
        .ok_or_else(|| {
            BikeError::InvalidInput(format!(
                "link {} has no feature {:?}",
                attachment.link, attachment.feature
            ))
        })
}

fn missing_link(joint: &str, link: &str) -> BikeError {
    BikeError::InvalidInput(format!(
        "joint {joint} names link {link}, which is not in the tree"
    ))
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::features::Feature;
    use crate::geometry::{Heading, Point, Pose};
    use crate::standards::{LowerBore, LowerCupStandard, Steerer};

    fn head_tube_bottom() -> FeatureKind {
        FeatureKind::LowerHeadsetBore {
            bore: LowerBore::Pressed44,
        }
    }

    fn cup_in_bore() -> FeatureKind {
        FeatureKind::LowerCupInBore {
            standard: LowerCupStandard::Ec44,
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

    /// A link whose features are given as (name, kind) pairs, each at the origin.
    fn link(name: &str, parts: &[(FeatureName, FeatureKind)]) -> Link {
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
        Link::new(name, features).expect("test link name is non-empty")
    }

    fn attach(link: &str, feature: FeatureName) -> Attachment {
        Attachment {
            link: link.into(),
            feature,
        }
    }

    fn fixed(name: &str, parent: Attachment, child: Attachment) -> Joint {
        Joint::new(name, parent, child, JointKind::Fixed).expect("test joint is valid")
    }

    /// A sliding joint for a seatpost in a seat tube. [`build_tree`] takes its
    /// limits from the two features it joins.
    fn insertion(name: &str, parent: Attachment, child: Attachment) -> Joint {
        Joint::new(name, parent, child, JointKind::Prismatic).expect("test joint is valid")
    }

    /// A frame whose head tube takes `bore`, holding a lower cup of `standard`.
    fn cup_in_frame(bore: LowerBore, standard: LowerCupStandard) -> Result<Tree, BikeError> {
        build_tree(
            vec![
                link(
                    "frame",
                    &[(
                        FeatureName::HeadTubeBottom,
                        FeatureKind::LowerHeadsetBore { bore },
                    )],
                ),
                link(
                    "lower_cup",
                    &[(
                        FeatureName::LowerCupHeadTubeSeat,
                        FeatureKind::LowerCupInBore { standard },
                    )],
                ),
            ],
            vec![fixed(
                "cup_in_head_tube",
                attach("frame", FeatureName::HeadTubeBottom),
                attach("lower_cup", FeatureName::LowerCupHeadTubeSeat),
            )],
        )
    }

    /// A lower cup of `standard` holding a fork whose steerer is `steerer`.
    fn fork_in_cup(standard: LowerCupStandard, steerer: Steerer) -> Result<Tree, BikeError> {
        build_tree(
            vec![
                link(
                    "lower_cup",
                    &[(
                        FeatureName::LowerCupCrownRaceSeat,
                        FeatureKind::CrownRaceSeat { standard },
                    )],
                ),
                link(
                    "fork",
                    &[(FeatureName::CrownRace, FeatureKind::CrownRace { steerer })],
                ),
            ],
            vec![fixed(
                "fork_in_cup",
                attach("lower_cup", FeatureName::LowerCupCrownRaceSeat),
                attach("fork", FeatureName::CrownRace),
            )],
        )
    }

    fn frame_and_seatpost() -> (Vec<Link>, Vec<Joint>) {
        let links = vec![
            link("frame", &[(FeatureName::Collar, seat_tube_bore())]),
            link(
                "seatpost",
                &[
                    (FeatureName::SeatpostShaftBottom, seatpost_shaft()),
                    (FeatureName::SeatpostCradle, rail_cradle()),
                ],
            ),
        ];
        let joints = vec![insertion(
            "seat_insertion",
            attach("frame", FeatureName::Collar),
            attach("seatpost", FeatureName::SeatpostShaftBottom),
        )];
        (links, joints)
    }

    /// A frame whose seat tube bore is `frame_bore`, holding a seatpost whose shaft is
    /// `post_shaft`, joined by the `insertion` joint.
    fn seatpost_in_frame(
        frame_bore: FeatureKind,
        post_shaft: FeatureKind,
    ) -> Result<Tree, BikeError> {
        build_tree(
            vec![
                link("frame", &[(FeatureName::Collar, frame_bore)]),
                link(
                    "seatpost",
                    &[(FeatureName::SeatpostShaftBottom, post_shaft)],
                ),
            ],
            vec![insertion(
                "seat_insertion",
                attach("frame", FeatureName::Collar),
                attach("seatpost", FeatureName::SeatpostShaftBottom),
            )],
        )
    }

    #[test]
    fn builds_a_chain_and_names_its_base() {
        let (links, joints) = frame_and_seatpost();
        let tree = build_tree(links, joints).expect("chain is a valid tree");
        assert_eq!(tree.base_name(), "frame");
        assert_eq!(tree.links().len(), 2);
        assert_eq!(tree.joints()[0].name(), "seat_insertion");
    }

    #[test]
    fn insertion_limits_honor_the_stricter_part_at_each_end() {
        // The post's minimum is deeper and its maximum shallower than the frame's.
        let post_limits = seatpost_in_frame(bore(80.0, 290.0), shaft(100.0, 270.0))
            .expect("ranges overlap")
            .slide_limits("seat_insertion");
        assert_eq!(
            post_limits,
            Some((Mm::from_const(100.0), Mm::from_const(270.0)))
        );

        // The frame's minimum is deeper and its maximum shallower than the post's.
        let frame_limits = seatpost_in_frame(bore(120.0, 250.0), shaft(100.0, 270.0))
            .expect("ranges overlap")
            .slide_limits("seat_insertion");
        assert_eq!(
            frame_limits,
            Some((Mm::from_const(120.0), Mm::from_const(250.0)))
        );
    }

    #[test]
    fn slide_limits_are_none_for_a_fixed_joint_or_an_unknown_name() {
        let tree =
            cup_in_frame(LowerBore::Pressed44, LowerCupStandard::Ec44).expect("tree is valid");
        assert_eq!(tree.slide_limits("cup_in_head_tube"), None);
        assert_eq!(tree.slide_limits("no_such_joint"), None);
    }

    #[test]
    fn the_lower_cup_must_fit_the_head_tube_bore() {
        assert!(cup_in_frame(LowerBore::Pressed44, LowerCupStandard::Ec44).is_ok());
        let err = cup_in_frame(LowerBore::Pressed56, LowerCupStandard::Ec44).unwrap_err();
        assert!(matches!(err, BikeError::IncompatibleHeadset(_)));
        assert!(err.to_string().contains("joint cup_in_head_tube"));
    }

    #[test]
    fn the_lower_cup_must_take_the_fork_steerer() {
        assert!(fork_in_cup(LowerCupStandard::Ec44, Steerer::Tapered).is_ok());
        assert!(fork_in_cup(LowerCupStandard::Zs44, Steerer::Straight118).is_ok());
        let err = fork_in_cup(LowerCupStandard::Zs44, Steerer::Tapered).unwrap_err();
        assert!(matches!(err, BikeError::IncompatibleHeadset(_)));
        assert!(err.to_string().contains("joint fork_in_cup"));
    }

    #[test]
    fn rejects_insertion_ranges_that_do_not_overlap() {
        // The frame needs at least 200 mm in the tube, but the post allows at most 150 mm.
        let err = seatpost_in_frame(bore(200.0, 290.0), shaft(100.0, 150.0)).unwrap_err();
        assert!(err.to_string().contains("no insertion both parts allow"));
    }

    #[test]
    fn rejects_insertion_limits_that_are_not_finite() {
        assert!(Mm::try_new(f64::NAN).is_err());
    }

    #[test]
    fn rejects_two_base_links() {
        let links = vec![
            link("frame", &[(FeatureName::Collar, FeatureKind::Landmark)]),
            link("fork", &[(FeatureName::FrontAxle, FeatureKind::Landmark)]),
        ];
        let err = build_tree(links, vec![]).unwrap_err();
        assert!(err.to_string().contains("exactly one base link, found 2"));
    }

    #[test]
    fn rejects_a_cycle_away_from_the_base() {
        // Both joints use pairs that `motion_for` accepts, so the cycle is the only defect.
        let links = vec![
            link("frame", &[(FeatureName::Collar, FeatureKind::Landmark)]),
            link(
                "a",
                &[
                    (FeatureName::HeadTubeBottom, head_tube_bottom()),
                    (FeatureName::SeatpostShaftBottom, seatpost_shaft()),
                ],
            ),
            link(
                "b",
                &[
                    (FeatureName::LowerCupHeadTubeSeat, cup_in_bore()),
                    (FeatureName::Collar, seat_tube_bore()),
                ],
            ),
        ];
        let joints = vec![
            fixed(
                "a_to_b",
                attach("a", FeatureName::HeadTubeBottom),
                attach("b", FeatureName::LowerCupHeadTubeSeat),
            ),
            insertion(
                "b_to_a",
                attach("b", FeatureName::Collar),
                attach("a", FeatureName::SeatpostShaftBottom),
            ),
        ];
        let err = build_tree(links, joints).unwrap_err();
        assert!(err.to_string().contains("do not hang from base link frame"));
    }

    #[test]
    fn rejects_a_child_with_two_parents() {
        let (links, mut joints) = frame_and_seatpost();
        joints.push(insertion(
            "second_insertion",
            attach("frame", FeatureName::Collar),
            attach("seatpost", FeatureName::SeatpostShaftBottom),
        ));
        let err = build_tree(links, joints).unwrap_err();
        assert!(
            err.to_string()
                .contains("seatpost has more than one parent joint")
        );
    }

    #[test]
    fn rejects_an_attachment_to_a_feature_the_link_lacks() {
        let (links, _) = frame_and_seatpost();
        let joints = vec![insertion(
            "bad",
            attach("frame", FeatureName::HeadTubeTop),
            attach("seatpost", FeatureName::SeatpostShaftBottom),
        )];
        let err = build_tree(links, joints).unwrap_err();
        assert!(err.to_string().contains("which link frame does not have"));
    }

    #[test]
    fn rejects_a_joint_naming_a_missing_link() {
        let (links, _) = frame_and_seatpost();
        let joints = vec![fixed(
            "dangling",
            attach("frame", FeatureName::Collar),
            attach("stem", FeatureName::SteererClampBottom),
        )];
        let err = build_tree(links, joints).unwrap_err();
        assert!(err.to_string().contains("names link stem"));
    }

    #[test]
    fn rejects_a_link_joined_to_itself() {
        let links = vec![link(
            "frame",
            &[
                (FeatureName::HeadTubeBottom, head_tube_bottom()),
                (FeatureName::LowerCupHeadTubeSeat, cup_in_bore()),
            ],
        )];
        let joints = vec![fixed(
            "loop",
            attach("frame", FeatureName::HeadTubeBottom),
            attach("frame", FeatureName::LowerCupHeadTubeSeat),
        )];
        let err = build_tree(links, joints).unwrap_err();
        assert!(err.to_string().contains("connects link frame to itself"));
    }

    #[test]
    fn rejects_a_direct_fixed_connection_to_the_saddle_or_handlebar() {
        // A fixed joint would line up axes that point different ways. The
        // saddle needs a clamp head, and the bar needs a rotation setting.
        let saddle = build_tree(
            vec![
                link("seatpost", &[(FeatureName::SeatpostCradle, rail_cradle())]),
                link("saddle", &[(FeatureName::SaddleRails, saddle_rails())]),
            ],
            vec![fixed(
                "saddle_clamp",
                attach("seatpost", FeatureName::SeatpostCradle),
                attach("saddle", FeatureName::SaddleRails),
            )],
        );
        assert!(saddle.unwrap_err().to_string().contains("cannot connect"));

        let bar = build_tree(
            vec![
                link("stem", &[(FeatureName::BarClamp, FeatureKind::BarClamp)]),
                link(
                    "bar",
                    &[(FeatureName::HandlebarClamp, FeatureKind::ClampedBar)],
                ),
            ],
            vec![fixed(
                "bar_clamp",
                attach("stem", FeatureName::BarClamp),
                attach("bar", FeatureName::HandlebarClamp),
            )],
        );
        assert!(bar.unwrap_err().to_string().contains("cannot connect"));
    }

    fn post_and_clamp_head(post_length: Mm, head_length: Mm) -> Result<Tree, BikeError> {
        let links = vec![
            link(
                "post",
                &[(
                    FeatureName::SeatpostCradle,
                    FeatureKind::RailCradle {
                        clamp_length: post_length,
                    },
                )],
            ),
            link(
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
        let joint = Joint::new(
            "tilt",
            attach("post", FeatureName::SeatpostCradle),
            attach("head", FeatureName::SaddleClampHeadPivot),
            JointKind::Revolute,
        )
        .unwrap();
        build_tree(links, vec![joint])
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
    ) -> Result<Tree, BikeError> {
        let links = vec![
            link(
                "head",
                &[(clamp_feature, FeatureKind::RailClamp { clamp_length })],
            ),
            link("saddle", &[(FeatureName::SaddleRails, saddle_rails())]),
        ];
        let joint = Joint::new(
            "offset",
            attach("head", clamp_feature),
            attach("saddle", FeatureName::SaddleRails),
            JointKind::Prismatic,
        )
        .unwrap();
        build_tree(links, vec![joint])
    }

    #[test]
    fn rejects_invalid_rail_clamp_lengths() {
        for length in [-1.0, 0.0, 251.0] {
            assert!(
                clamp_head_and_saddle(FeatureName::SaddleRailClamp, Mm::try_new(length).unwrap())
                    .is_err()
            );
        }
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
    fn rejects_a_joint_motion_the_pair_does_not_allow() {
        // A seat tube bore takes a seatpost only by sliding, so a fixed joint is wrong.
        let (links, _) = frame_and_seatpost();
        let joints = vec![fixed(
            "glued_post",
            attach("frame", FeatureName::Collar),
            attach("seatpost", FeatureName::SeatpostShaftBottom),
        )];
        let err = build_tree(links, joints).unwrap_err();
        assert!(err.to_string().contains("cannot connect"));
    }

    #[test]
    fn rejects_a_landmark_as_either_end_of_a_joint() {
        let (mut links, _) = frame_and_seatpost();
        links.push(link("saddle", &[(FeatureName::Brp, FeatureKind::Landmark)]));
        let joints = vec![fixed(
            "to_landmark",
            attach("frame", FeatureName::Collar),
            attach("saddle", FeatureName::Brp),
        )];
        let err = build_tree(links, joints).unwrap_err();
        assert!(err.to_string().contains("cannot connect"));
    }

    #[test]
    fn rejects_duplicate_link_and_joint_names() {
        let duplicate_links = vec![link("frame", &[]), link("frame", &[])];
        assert!(build_tree(duplicate_links, vec![]).is_err());

        let (links, joints) = frame_and_seatpost();
        let mut twice = joints.clone();
        twice.push(twice[0].clone());
        let err = build_tree(links, twice).unwrap_err();
        assert!(err.to_string().contains("seat_insertion is listed twice"));
    }

    fn posed_link(name: &str, features: &[(FeatureName, Pose<PartLocal>, FeatureKind)]) -> Link {
        let features = Features::new(
            features
                .iter()
                .map(|&(name, pose, kind)| Feature { name, pose, kind })
                .collect(),
        );
        Link::new(name, features).expect("test link name is non-empty")
    }

    fn pose(x: f64, y: f64, heading_deg: f64) -> Pose<PartLocal> {
        Pose::new(
            Point::new(Mm::try_new(x).unwrap(), Mm::try_new(y).unwrap()),
            Heading::new(Deg::try_new(heading_deg).unwrap()),
        )
    }

    /// A frame with a seat tube bore at `collar` and a seatpost with its shaft bottom
    /// at `shaft`, joined by the `insertion` joint. Both poses are in their own links.
    fn frame_and_seatpost_tree(collar: Pose<PartLocal>, shaft: Pose<PartLocal>) -> Tree {
        build_tree(
            vec![
                posed_link("frame", &[(FeatureName::Collar, collar, seat_tube_bore())]),
                posed_link(
                    "seatpost",
                    &[(FeatureName::SeatpostShaftBottom, shaft, seatpost_shaft())],
                ),
            ],
            vec![insertion(
                "seat_insertion",
                attach("frame", FeatureName::Collar),
                attach("seatpost", FeatureName::SeatpostShaftBottom),
            )],
        )
        .expect("frame and seatpost tree is valid")
    }

    fn insertion_config(distance: f64) -> Configuration {
        Configuration::new(vec![(
            "seat_insertion".into(),
            JointValue::Distance(Mm::try_new(distance).unwrap()),
        )])
        .expect("test configuration is valid")
    }

    fn assert_point_near(actual: Point<PartLocal>, x: f64, y: f64) {
        let dx = actual.x().value() - x;
        let dy = actual.y().value() - y;
        assert!(
            dx.abs() < 1e-9 && dy.abs() < 1e-9,
            "expected ({x}, {y}), got ({}, {})",
            actual.x().value(),
            actual.y().value()
        );
    }

    #[test]
    fn insertion_slides_the_post_into_the_bore() {
        // The bore's +X points out of the tube, so inserting the post moves it along -X.
        let tree = frame_and_seatpost_tree(pose(0.0, 0.0, 0.0), pose(0.0, 0.0, 0.0));
        let placement = place(&tree, &insertion_config(150.0)).expect("placement succeeds");
        let seatpost = placement
            .link_in_base("seatpost")
            .expect("seatpost is placed");
        assert_point_near(seatpost.apply_point(Point::origin()), -150.0, 0.0);
    }

    #[test]
    fn a_bore_pointing_up_takes_the_post_downward() {
        let tree = frame_and_seatpost_tree(pose(0.0, 0.0, 90.0), pose(0.0, 0.0, 0.0));
        let placement = place(&tree, &insertion_config(150.0)).expect("placement succeeds");
        let seatpost = placement
            .link_in_base("seatpost")
            .expect("seatpost is placed");
        assert_point_near(seatpost.apply_point(Point::origin()), 0.0, -150.0);
    }

    #[test]
    fn the_child_feature_lands_on_the_parent_feature_plus_the_motion() {
        // The shaft bottom is offset 30 mm along the post's own +Y. Wherever the post
        // is inserted, that offset point is the one that moves into the bore.
        let tree = frame_and_seatpost_tree(pose(0.0, 0.0, 0.0), pose(0.0, 30.0, 0.0));
        let placement = place(&tree, &insertion_config(100.0)).expect("placement succeeds");
        let seatpost = placement
            .link_in_base("seatpost")
            .expect("seatpost is placed");
        assert_point_near(
            seatpost.apply_point(Point::new(Mm::ZERO, Mm::from_const(30.0))),
            -100.0,
            0.0,
        );
    }

    #[test]
    fn base_link_is_placed_at_the_identity() {
        let tree = frame_and_seatpost_tree(pose(0.0, 0.0, 0.0), pose(0.0, 0.0, 0.0));
        let placement = place(&tree, &insertion_config(150.0)).expect("placement succeeds");
        let frame = placement.link_in_base("frame").expect("base is placed");
        assert_point_near(
            frame.apply_point(Point::new(Mm::from_const(7.0), Mm::from_const(-3.0))),
            7.0,
            -3.0,
        );
    }

    #[test]
    fn placement_rejects_bad_configurations() {
        let tree = frame_and_seatpost_tree(pose(0.0, 0.0, 0.0), pose(0.0, 0.0, 0.0));

        let missing = place(&tree, &Configuration::default());
        assert!(
            missing
                .unwrap_err()
                .to_string()
                .contains("has no configured value")
        );

        let wrong_kind = Configuration::new(vec![(
            "seat_insertion".into(),
            JointValue::Angle(Deg::from_const(10.0)),
        )])
        .expect("test configuration is valid");
        assert!(
            place(&tree, &wrong_kind)
                .unwrap_err()
                .to_string()
                .contains("wrong kind of value")
        );

        // The derived range is 100 to 270 mm.
        for outside in [99.0, 271.0] {
            assert!(
                place(&tree, &insertion_config(outside))
                    .unwrap_err()
                    .to_string()
                    .contains("outside its limits")
            );
        }

        let unknown = Configuration::new(vec![
            (
                "seat_insertion".into(),
                JointValue::Distance(Mm::from_const(150.0)),
            ),
            (
                "stem_reach".into(),
                JointValue::Distance(Mm::from_const(10.0)),
            ),
        ])
        .expect("test configuration is valid");
        assert!(
            place(&tree, &unknown)
                .unwrap_err()
                .to_string()
                .contains("stem_reach")
        );

        assert!(
            Configuration::new(vec![
                (
                    "seat_insertion".into(),
                    JointValue::Distance(Mm::from_const(150.0))
                ),
                (
                    "seat_insertion".into(),
                    JointValue::Distance(Mm::from_const(160.0))
                ),
            ])
            .unwrap_err()
            .to_string()
            .contains("given a value twice")
        );
    }

    #[test]
    fn placement_rejects_a_value_for_a_fixed_joint() {
        let tree =
            cup_in_frame(LowerBore::Pressed44, LowerCupStandard::Ec44).expect("tree is valid");
        assert!(place(&tree, &Configuration::default()).is_ok());
        let config = Configuration::new(vec![(
            "cup_in_head_tube".into(),
            JointValue::Distance(Mm::from_const(5.0)),
        )])
        .expect("test configuration is valid");
        let err = place(&tree, &config).unwrap_err();
        assert!(err.to_string().contains("cup_in_head_tube, which is fixed"));
    }

    #[test]
    fn rejects_an_empty_link_name() {
        assert!(Link::new("", Features::new(vec![])).is_err());
    }
}
