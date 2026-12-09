//! Generic planar kinematic tree: rigid links joined by joints into one tree
//! rooted at a base link.
//!
//! This module is intentionally domain-agnostic: it knows only about rigid
//! bodies ([`Link`]), named local coordinate frames ([`Frame`]), and joints
//! ([`Joint`]) with explicit [`JointMotion`] (fixed, prismatic with direction
//! and limits, or revolute). It has no knowledge of bicycles, part standards,
//! domain interfaces, or ground leveling; domain-specific mating rules and
//! assembly live in callers above this crate.
//!
//! [`build_tree`] is the only way to make a [`Tree`]. It checks tree structure:
//! names are unique, every joint attaches to frames that exist, no link joins
//! to itself, every child link has exactly one parent joint, and all links hang
//! from one base link.
//!
//! [`place`] runs pure forward kinematics in the base link's frame for a given
//! [`Configuration`] and [`Load`].

#![expect(
    missing_docs,
    clippy::missing_errors_doc,
    reason = "not yet documented"
)]

use std::collections::{HashMap, HashSet};

use crate::error::KinematicsError;
use crate::geometry::{PartLocal, Pose, Transform};
use crate::units::{Deg, Mm};

/// A named coordinate frame on a [`Link`], in the link's own local space.
/// Callers can attach metadata that the kinematic solver leaves untouched.
#[derive(Clone, Debug, PartialEq)]
pub struct Frame<Data = ()> {
    name: String,
    pose: Pose<PartLocal>,
    data: Data,
}

impl Frame {
    pub fn new(name: impl Into<String>, pose: Pose<PartLocal>) -> Result<Self, KinematicsError> {
        Self::with_data(name, pose, ())
    }
}

impl<Data> Frame<Data> {
    /// Rejects an empty name: frames are looked up by name, so a blank one cannot be found.
    pub fn with_data(
        name: impl Into<String>,
        pose: Pose<PartLocal>,
        data: Data,
    ) -> Result<Self, KinematicsError> {
        let name = name.into();
        if name.is_empty() {
            return Err(KinematicsError::InvalidInput(
                "frame name must not be empty".into(),
            ));
        }
        Ok(Self { name, pose, data })
    }

    pub fn name(&self) -> &str {
        &self.name
    }

    pub fn pose(&self) -> Pose<PartLocal> {
        self.pose
    }

    pub fn data(&self) -> &Data {
        &self.data
    }
}

/// A rigid body in the tree, named, carrying named local [`Frame`]s.
#[derive(Clone, Debug, PartialEq)]
pub struct Link<Data = ()> {
    name: String,
    frames: Vec<Frame<Data>>,
}

impl<Data> Link<Data> {
    /// Rejects an empty link name or duplicate frame names on the same link.
    pub fn new(name: impl Into<String>, frames: Vec<Frame<Data>>) -> Result<Self, KinematicsError> {
        let name = name.into();
        if name.is_empty() {
            return Err(KinematicsError::InvalidInput(
                "link name must not be empty".into(),
            ));
        }
        let mut seen = HashSet::with_capacity(frames.len());
        for frame in &frames {
            if !seen.insert(frame.name()) {
                return Err(KinematicsError::InvalidInput(format!(
                    "link {name} lists frame {} twice",
                    frame.name()
                )));
            }
        }
        Ok(Self { name, frames })
    }

    pub fn name(&self) -> &str {
        &self.name
    }

    pub fn frames(&self) -> &[Frame<Data>] {
        &self.frames
    }

    pub fn frame(&self, name: &str) -> Option<&Frame<Data>> {
        self.frames.iter().find(|frame| frame.name() == name)
    }
}

/// One end of a joint: a named frame on a named link.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Attachment {
    pub link: String,
    pub frame: String,
}

/// Which direction along the parent frame's X axis a positive slide distance moves the child.
#[derive(Copy, Clone, Debug, PartialEq, Eq)]
pub enum SlideDirection {
    PositiveX,
    NegativeX,
}

/// Whether a movable joint is set by the rider's configuration or by an external load.
#[derive(Copy, Clone, Debug, PartialEq, Eq)]
pub enum JointRole {
    /// Set by the rider or fit configuration (such as seatpost insertion or stem spacers).
    Active,
    /// Driven by an external load (such as fork or suspension-post sag).
    Passive,
}

/// How a joint lets its child move relative to its parent.
#[derive(Copy, Clone, Debug, PartialEq)]
pub enum JointMotion {
    /// The child stays at its attachment, with no value to set.
    Fixed,
    /// The child slides along the parent frame's X axis between `min` and `max`.
    Prismatic {
        direction: SlideDirection,
        min: Mm,
        max: Mm,
    },
    /// The frames coincide at zero. A positive angle turns the child
    /// counterclockwise about the parent frame's origin.
    /// `limits` is an optional inclusive range of angles measured from that alignment.
    Revolute { limits: Option<(Deg, Deg)> },
}

/// A connection from a parent link's frame to a child link's frame.
#[derive(Clone, Debug, PartialEq)]
pub struct Joint {
    name: String,
    parent: Attachment,
    child: Attachment,
    motion: JointMotion,
    role: Option<JointRole>,
}

impl Joint {
    /// Creates a fixed or active movable joint.
    ///
    /// Rejects an empty name or inverted motion limits (`min > max`).
    pub fn new(
        name: impl Into<String>,
        parent: Attachment,
        child: Attachment,
        motion: JointMotion,
    ) -> Result<Self, KinematicsError> {
        let name = validate_joint_name_and_limits(name.into(), motion)?;
        let role = match motion {
            JointMotion::Fixed => None,
            JointMotion::Prismatic { .. } | JointMotion::Revolute { .. } => Some(JointRole::Active),
        };
        Ok(Self {
            name,
            parent,
            child,
            motion,
            role,
        })
    }

    /// Creates a passive movable joint driven by [`Load`].
    ///
    /// Rejects [`JointMotion::Fixed`], an empty name, or inverted motion limits (`min > max`).
    pub fn passive(
        name: impl Into<String>,
        parent: Attachment,
        child: Attachment,
        motion: JointMotion,
    ) -> Result<Self, KinematicsError> {
        let name = validate_joint_name_and_limits(name.into(), motion)?;
        if motion == JointMotion::Fixed {
            return Err(KinematicsError::InvalidInput(format!(
                "fixed joint {name} cannot be passive"
            )));
        }
        Ok(Self {
            name,
            parent,
            child,
            motion,
            role: Some(JointRole::Passive),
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

    pub fn motion(&self) -> JointMotion {
        self.motion
    }

    /// Returns `None` for fixed joints, or the joint's [`JointRole`] for movable joints.
    pub const fn role(&self) -> Option<JointRole> {
        self.role
    }
}

fn validate_joint_name_and_limits(
    name: String,
    motion: JointMotion,
) -> Result<String, KinematicsError> {
    if name.is_empty() {
        return Err(KinematicsError::InvalidInput(
            "joint name must not be empty".into(),
        ));
    }
    if let JointMotion::Prismatic { min, max, .. } = motion
        && min > max
    {
        return Err(KinematicsError::InvalidInput(format!(
            "joint {name} has inverted slide limits [{min}, {max}]"
        )));
    }
    if let JointMotion::Revolute {
        limits: Some((min, max)),
    } = motion
        && min > max
    {
        return Err(KinematicsError::InvalidInput(format!(
            "joint {name} has inverted rotation limits [{min}, {max}]"
        )));
    }
    Ok(name)
}

/// A validated kinematic tree. Fields are private so the structural checks in
/// [`build_tree`] cannot be bypassed.
#[derive(Clone, Debug, PartialEq)]
pub struct Tree<Data = ()> {
    base: String,
    links: Vec<Link<Data>>,
    joints: Vec<Joint>,
}

impl<Data> Tree<Data> {
    /// Name of the base link, the one that no joint's child attaches to.
    pub fn base_name(&self) -> &str {
        &self.base
    }

    pub fn links(&self) -> &[Link<Data>] {
        &self.links
    }

    pub fn link(&self, name: &str) -> Option<&Link<Data>> {
        self.links.iter().find(|link| link.name() == name)
    }

    pub fn joints(&self) -> &[Joint] {
        &self.joints
    }

    /// The range of values a prismatic joint accepts, or `None` for a joint
    /// that does not slide or is absent.
    pub fn slide_limits(&self, joint: &str) -> Option<(Mm, Mm)> {
        let joint = self.joints.iter().find(|j| j.name() == joint)?;
        match joint.motion() {
            JointMotion::Prismatic { min, max, .. } => Some((min, max)),
            JointMotion::Fixed | JointMotion::Revolute { .. } => None,
        }
    }

    /// Returns the inclusive angle range a bounded revolute joint accepts, or
    /// `None` for an unbounded revolute joint, a non-revolute joint, or an absent joint.
    pub fn rotation_limits(&self, joint: &str) -> Option<(Deg, Deg)> {
        let joint = self.joints.iter().find(|j| j.name() == joint)?;
        match joint.motion() {
            JointMotion::Revolute { limits } => limits,
            JointMotion::Fixed | JointMotion::Prismatic { .. } => None,
        }
    }
}

/// Builds a [`Tree`] from links and joints, checking only tree structure.
///
/// Rejects: empty link list; duplicate link or joint names; a joint naming a
/// missing link or frame; a joint whose parent and child are the same link; a
/// child link with more than one parent joint; anything other than exactly one
/// base link; and links that do not all hang from the base (which also catches
/// cycles among links that have no path to the base).
///
/// Several children may attach to the same parent frame (for example, parts
/// stacked along one axis). Domain compatibility rules and part-derived joint
/// limits belong to the caller above this crate.
pub fn build_tree<Data>(
    links: Vec<Link<Data>>,
    joints: Vec<Joint>,
) -> Result<Tree<Data>, KinematicsError> {
    if links.is_empty() {
        return Err(KinematicsError::InvalidInput(
            "tree needs at least one link".into(),
        ));
    }

    let mut link_by_name: HashMap<&str, &Link<Data>> = HashMap::new();
    for link in &links {
        if link_by_name.insert(link.name(), link).is_some() {
            return Err(KinematicsError::InvalidInput(format!(
                "link {} is listed twice",
                link.name()
            )));
        }
    }

    let mut joint_names: HashSet<&str> = HashSet::new();
    let mut parent_joint_of: HashMap<&str, &str> = HashMap::new();
    let mut children_of: HashMap<&str, Vec<&str>> = HashMap::new();
    for joint in &joints {
        if !joint_names.insert(joint.name()) {
            return Err(KinematicsError::InvalidInput(format!(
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
            if link.frame(&end.frame).is_none() {
                return Err(KinematicsError::InvalidInput(format!(
                    "joint {} attaches to frame {}, which link {} does not have",
                    joint.name(),
                    end.frame,
                    link.name()
                )));
            }
        }
        if joint.parent().link == joint.child().link {
            return Err(KinematicsError::InvalidInput(format!(
                "joint {} connects link {} to itself",
                joint.name(),
                joint.parent().link
            )));
        }
        if parent_joint_of
            .insert(child_link.name(), joint.name())
            .is_some()
        {
            return Err(KinematicsError::InvalidInput(format!(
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
            return Err(KinematicsError::InvalidInput(format!(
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
        return Err(KinematicsError::InvalidInput(format!(
            "links {unreached:?} do not hang from base link {base}"
        )));
    }

    Ok(Tree {
        base: base.to_owned(),
        links,
        joints,
    })
}

/// The value set for one movable joint (active or passive): a distance for a
/// prismatic joint, an angle for a revolute one.
#[derive(Copy, Clone, Debug, PartialEq)]
pub enum JointValue {
    /// Signed displacement along the joint's [`SlideDirection`].
    Distance(Mm),
    /// Counterclockwise from the aligned frames at zero.
    Angle(Deg),
}

/// The active joint values for one placement, keyed by joint name.
#[derive(Clone, Debug, Default, PartialEq)]
pub struct Configuration {
    values: HashMap<String, JointValue>,
}

impl Configuration {
    /// Rejects a joint named twice, since one joint cannot take two values.
    pub fn new(values: Vec<(String, JointValue)>) -> Result<Self, KinematicsError> {
        Ok(Self {
            values: unique_joint_map(values)?,
        })
    }

    pub fn get(&self, name: &str) -> Option<JointValue> {
        self.values.get(name).copied()
    }
}

/// The passive joint values for one load case, keyed by joint name.
#[derive(Clone, Debug, Default, PartialEq)]
pub struct Load {
    values: HashMap<String, JointValue>,
}

impl Load {
    /// Rejects a joint named twice, since one joint cannot take two load values.
    pub fn new(values: Vec<(String, JointValue)>) -> Result<Self, KinematicsError> {
        Ok(Self {
            values: unique_joint_map(values)?,
        })
    }

    pub fn get(&self, name: &str) -> Option<JointValue> {
        self.values.get(name).copied()
    }
}

fn unique_joint_map(
    values: Vec<(String, JointValue)>,
) -> Result<HashMap<String, JointValue>, KinematicsError> {
    let mut by_name = HashMap::new();
    for (name, value) in values {
        if by_name.insert(name.clone(), value).is_some() {
            return Err(KinematicsError::InvalidInput(format!(
                "joint {name} is given a value twice"
            )));
        }
    }
    Ok(by_name)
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

/// Places every link in the base link's frame for the given `configuration` and
/// `load`, with the base link at the identity transform.
///
/// Each joint moves its child so the child's frame lands on the parent's frame,
/// offset by the joint's motion. Joints are visited outward from the base, so a
/// child is placed after its parent.
///
/// Errors when a movable joint lacks a value in its role's map (`configuration`
/// for active joints, `load` for passive joints), when a value has the wrong
/// kind or lies outside the joint's limits, or when either map names a joint
/// with the wrong role (fixed, mismatched active/passive, or absent from the
/// tree).
pub fn place<Data>(
    tree: &Tree<Data>,
    configuration: &Configuration,
    load: &Load,
) -> Result<Placement, KinematicsError> {
    check_joint_role(
        tree,
        configuration.values.keys(),
        "configuration",
        JointRole::Active,
    )?;
    check_joint_role(tree, load.values.keys(), "load", JointRole::Passive)?;

    let mut placed: HashMap<String, Transform<PartLocal, PartLocal>> = HashMap::new();
    placed.insert(
        tree.base_name().to_owned(),
        Transform::from_origin_pose(Pose::at_origin()),
    );
    let mut pending: Vec<&Joint> = tree.joints().iter().collect();
    while !pending.is_empty() {
        let mut still_pending = Vec::new();
        let count_before = pending.len();
        for joint in pending {
            let Some(parent_in_base) = placed.get(&joint.parent().link).copied() else {
                still_pending.push(joint);
                continue;
            };
            let moved = joint_motion_pose(joint, configuration, load)?;
            let parent_frame = frame_pose(tree, joint.parent())?;
            let child_frame = frame_pose(tree, joint.child())?;
            // Child link -> child frame -> parent frame (after the motion) -> parent link -> base.
            let child_in_base = Transform::<PartLocal, PartLocal>::from_origin_pose(child_frame)
                .inverse()
                .compose(Transform::from_origin_pose(moved))
                .compose(Transform::from_origin_pose(parent_frame))
                .compose(parent_in_base);
            placed.insert(joint.child().link.clone(), child_in_base);
        }
        if still_pending.len() == count_before {
            return Err(KinematicsError::InvalidInput(
                "some links cannot be reached from the base link".into(),
            ));
        }
        pending = still_pending;
    }
    Ok(Placement { links: placed })
}

fn check_joint_role<'a, Data>(
    tree: &Tree<Data>,
    names: impl Iterator<Item = &'a String>,
    source: &str,
    expected: JointRole,
) -> Result<(), KinematicsError> {
    for name in names {
        let Some(joint) = tree.joints().iter().find(|joint| joint.name() == name) else {
            return Err(KinematicsError::InvalidInput(format!(
                "{source} sets joint {name}, which is not in the tree"
            )));
        };
        match joint.role() {
            None => {
                return Err(KinematicsError::InvalidInput(format!(
                    "{source} sets joint {name}, which is fixed"
                )));
            }
            Some(actual) if actual != expected => {
                let role_label = match actual {
                    JointRole::Active => "active",
                    JointRole::Passive => "passive",
                };
                return Err(KinematicsError::InvalidInput(format!(
                    "{source} sets joint {name}, which is {role_label}"
                )));
            }
            Some(_) => {}
        }
    }
    Ok(())
}

/// The child frame's pose in the parent frame for this joint's active or passive value.
fn joint_motion_pose(
    joint: &Joint,
    configuration: &Configuration,
    load: &Load,
) -> Result<Pose<PartLocal>, KinematicsError> {
    let value = match joint.role() {
        None => return Ok(Pose::at_origin()),
        Some(JointRole::Active) => configuration.get(joint.name()).ok_or_else(|| {
            KinematicsError::InvalidInput(format!("joint {} has no configured value", joint.name()))
        })?,
        Some(JointRole::Passive) => load.get(joint.name()).ok_or_else(|| {
            KinematicsError::InvalidInput(format!("joint {} has no load value", joint.name()))
        })?,
    };
    match (joint.motion(), value) {
        (JointMotion::Fixed, _) => Ok(Pose::at_origin()),
        (
            JointMotion::Prismatic {
                direction,
                min,
                max,
            },
            JointValue::Distance(distance),
        ) => {
            check_range(joint.name(), distance, min, max)?;
            let signed = match direction {
                SlideDirection::PositiveX => distance,
                SlideDirection::NegativeX => -distance,
            };
            Ok(Pose::at_origin().advance(signed))
        }
        (JointMotion::Revolute { limits }, JointValue::Angle(angle)) => {
            if let Some((min, max)) = limits {
                check_range(joint.name(), angle, min, max)?;
            }
            Ok(Pose::at_origin().turn(angle))
        }
        (_, _) => Err(KinematicsError::InvalidInput(format!(
            "joint {} takes the wrong kind of value",
            joint.name()
        ))),
    }
}

fn check_range<T: Ord + std::fmt::Display>(
    name: &str,
    value: T,
    min: T,
    max: T,
) -> Result<(), KinematicsError> {
    if value < min || value > max {
        return Err(KinematicsError::InvalidInput(format!(
            "joint {name} value {value} is outside its limits [{min}, {max}]"
        )));
    }
    Ok(())
}

/// The pose of an attachment's frame in its own link's local space.
fn frame_pose<Data>(
    tree: &Tree<Data>,
    attachment: &Attachment,
) -> Result<Pose<PartLocal>, KinematicsError> {
    let link = tree.link(&attachment.link).ok_or_else(|| {
        KinematicsError::InvalidInput(format!("no link named {}", attachment.link))
    })?;
    link.frame(&attachment.frame)
        .map(Frame::pose)
        .ok_or_else(|| {
            KinematicsError::InvalidInput(format!(
                "link {} has no frame {}",
                attachment.link, attachment.frame
            ))
        })
}

fn missing_link(joint: &str, link: &str) -> KinematicsError {
    KinematicsError::InvalidInput(format!(
        "joint {joint} names link {link}, which is not in the tree"
    ))
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::geometry::{Heading, Point, Pose};

    fn pose(x: f64, y: f64, heading_deg: f64) -> Pose<PartLocal> {
        Pose::new(
            Point::new(Mm::try_new(x).unwrap(), Mm::try_new(y).unwrap()),
            Heading::new(Deg::try_new(heading_deg).unwrap()),
        )
    }

    fn link(name: &str, frames: &[(&str, Pose<PartLocal>)]) -> Link {
        let built = frames
            .iter()
            .map(|&(frame_name, frame_pose)| {
                Frame::new(frame_name, frame_pose).expect("test frame name is non-empty")
            })
            .collect();
        Link::new(name, built).expect("test link is valid")
    }

    fn attach(link: &str, frame: &str) -> Attachment {
        Attachment {
            link: link.into(),
            frame: frame.into(),
        }
    }

    fn fixed(name: &str, parent: Attachment, child: Attachment) -> Joint {
        Joint::new(name, parent, child, JointMotion::Fixed).expect("test joint is valid")
    }

    fn slide(
        name: &str,
        parent: Attachment,
        child: Attachment,
        direction: SlideDirection,
        min: f64,
        max: f64,
    ) -> Joint {
        Joint::new(
            name,
            parent,
            child,
            JointMotion::Prismatic {
                direction,
                min: Mm::try_new(min).unwrap(),
                max: Mm::try_new(max).unwrap(),
            },
        )
        .expect("test joint is valid")
    }

    fn turn(name: &str, parent: Attachment, child: Attachment) -> Joint {
        Joint::new(name, parent, child, JointMotion::Revolute { limits: None })
            .expect("test joint is valid")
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

    fn simple_slide_tree(
        parent_pose: Pose<PartLocal>,
        child_pose: Pose<PartLocal>,
        direction: SlideDirection,
    ) -> Tree {
        build_tree(
            vec![
                link("base", &[("mount", parent_pose)]),
                link("arm", &[("socket", child_pose)]),
            ],
            vec![slide(
                "travel",
                attach("base", "mount"),
                attach("arm", "socket"),
                direction,
                100.0,
                270.0,
            )],
        )
        .expect("simple slide tree is valid")
    }

    fn travel_config(distance: f64) -> Configuration {
        Configuration::new(vec![(
            "travel".into(),
            JointValue::Distance(Mm::try_new(distance).unwrap()),
        )])
        .expect("test configuration is valid")
    }

    #[test]
    fn builds_a_chain_and_names_its_base() {
        let tree = simple_slide_tree(
            Pose::at_origin(),
            Pose::at_origin(),
            SlideDirection::NegativeX,
        );
        assert_eq!(tree.base_name(), "base");
        assert_eq!(tree.links().len(), 2);
        assert_eq!(tree.joints()[0].name(), "travel");
        assert_eq!(
            tree.slide_limits("travel"),
            Some((Mm::from_const(100.0), Mm::from_const(270.0)))
        );
    }

    #[test]
    fn slide_limits_are_none_for_non_sliding_or_unknown_joints() {
        let tree = build_tree(
            vec![
                link(
                    "base",
                    &[("a", Pose::at_origin()), ("b", Pose::at_origin())],
                ),
                link("fixed_child", &[("in", Pose::at_origin())]),
                link("pivot_child", &[("in", Pose::at_origin())]),
            ],
            vec![
                fixed("rigid", attach("base", "a"), attach("fixed_child", "in")),
                turn("hinge", attach("base", "b"), attach("pivot_child", "in")),
            ],
        )
        .expect("tree is valid");
        assert_eq!(tree.slide_limits("rigid"), None);
        assert_eq!(tree.slide_limits("hinge"), None);
        assert_eq!(tree.slide_limits("no_such_joint"), None);
    }

    #[test]
    fn rejects_empty_names_duplicate_frames_and_inverted_limits() {
        assert!(Frame::new("", Pose::at_origin()).is_err());
        assert!(Link::<()>::new("", vec![]).is_err());
        assert!(
            Link::new(
                "dup",
                vec![
                    Frame::new("a", Pose::at_origin()).unwrap(),
                    Frame::new("a", Pose::at_origin()).unwrap(),
                ],
            )
            .is_err()
        );
        assert!(Joint::new("", attach("a", "f"), attach("b", "f"), JointMotion::Fixed,).is_err());
        assert!(
            Joint::new(
                "bad_limits",
                attach("a", "f"),
                attach("b", "f"),
                JointMotion::Prismatic {
                    direction: SlideDirection::PositiveX,
                    min: Mm::from_const(200.0),
                    max: Mm::from_const(150.0),
                },
            )
            .is_err()
        );
        let bad_rotation = Joint::new(
            "bad_rotation",
            attach("a", "f"),
            attach("b", "f"),
            JointMotion::Revolute {
                limits: Some((Deg::from_const(90.0), Deg::from_const(45.0))),
            },
        )
        .unwrap_err();
        assert!(
            bad_rotation
                .to_string()
                .contains("inverted rotation limits")
        );
    }

    #[test]
    fn rejects_empty_tree_and_two_base_links() {
        assert!(build_tree::<()>(vec![], vec![]).is_err());

        let links = vec![link("a", &[]), link("b", &[])];
        let err = build_tree(links, vec![]).unwrap_err();
        assert!(err.to_string().contains("exactly one base link, found 2"));
    }

    #[test]
    fn rejects_a_cycle_away_from_the_base() {
        let links = vec![
            link("base", &[]),
            link(
                "a",
                &[("out", Pose::at_origin()), ("in", Pose::at_origin())],
            ),
            link(
                "b",
                &[("in", Pose::at_origin()), ("out", Pose::at_origin())],
            ),
        ];
        let joints = vec![
            fixed("a_to_b", attach("a", "out"), attach("b", "in")),
            fixed("b_to_a", attach("b", "out"), attach("a", "in")),
        ];
        let err = build_tree(links, joints).unwrap_err();
        assert!(err.to_string().contains("do not hang from base link base"));
    }

    #[test]
    fn rejects_a_child_with_two_parents() {
        let links = vec![
            link(
                "base",
                &[("a", Pose::at_origin()), ("b", Pose::at_origin())],
            ),
            link("child", &[("in", Pose::at_origin())]),
        ];
        let joints = vec![
            fixed("first", attach("base", "a"), attach("child", "in")),
            fixed("second", attach("base", "b"), attach("child", "in")),
        ];
        let err = build_tree(links, joints).unwrap_err();
        assert!(
            err.to_string()
                .contains("child has more than one parent joint")
        );
    }

    #[test]
    fn rejects_missing_frame_missing_link_self_loop_and_duplicates() {
        let links = vec![
            link("base", &[("a", Pose::at_origin())]),
            link("child", &[("in", Pose::at_origin())]),
        ];

        let err = build_tree(
            links.clone(),
            vec![fixed(
                "bad",
                attach("base", "missing"),
                attach("child", "in"),
            )],
        )
        .unwrap_err();
        assert!(err.to_string().contains("which link base does not have"));

        let err = build_tree(
            links.clone(),
            vec![fixed(
                "dangling",
                attach("base", "a"),
                attach("ghost", "in"),
            )],
        )
        .unwrap_err();
        assert!(err.to_string().contains("names link ghost"));

        let err = build_tree(
            vec![link(
                "base",
                &[("a", Pose::at_origin()), ("b", Pose::at_origin())],
            )],
            vec![fixed("loop", attach("base", "a"), attach("base", "b"))],
        )
        .unwrap_err();
        assert!(err.to_string().contains("connects link base to itself"));

        assert!(build_tree(vec![link("base", &[]), link("base", &[])], vec![]).is_err());

        let dup_joint = fixed("same", attach("base", "a"), attach("child", "in"));
        let err = build_tree(links, vec![dup_joint.clone(), dup_joint]).unwrap_err();
        assert!(err.to_string().contains("same is listed twice"));
    }

    #[test]
    fn prismatic_slides_along_configured_direction_and_parent_heading() {
        let neg = simple_slide_tree(
            pose(0.0, 0.0, 0.0),
            pose(0.0, 0.0, 0.0),
            SlideDirection::NegativeX,
        );
        let placed =
            place(&neg, &travel_config(150.0), &Load::default()).expect("placement succeeds");
        assert_point_near(
            placed
                .link_in_base("arm")
                .unwrap()
                .apply_point(Point::origin()),
            -150.0,
            0.0,
        );

        let pos = simple_slide_tree(
            pose(0.0, 0.0, 90.0),
            pose(0.0, 0.0, 0.0),
            SlideDirection::PositiveX,
        );
        let placed =
            place(&pos, &travel_config(150.0), &Load::default()).expect("placement succeeds");
        assert_point_near(
            placed
                .link_in_base("arm")
                .unwrap()
                .apply_point(Point::origin()),
            0.0,
            150.0,
        );

        let down = simple_slide_tree(
            pose(0.0, 0.0, 90.0),
            pose(0.0, 0.0, 0.0),
            SlideDirection::NegativeX,
        );
        let placed =
            place(&down, &travel_config(150.0), &Load::default()).expect("placement succeeds");
        assert_point_near(
            placed
                .link_in_base("arm")
                .unwrap()
                .apply_point(Point::origin()),
            0.0,
            -150.0,
        );
    }

    #[test]
    fn revolute_turns_child_counterclockwise_about_parent_frame() {
        let tree = build_tree(
            vec![
                link("base", &[("pivot", pose(10.0, 20.0, 0.0))]),
                link("lever", &[("hub", pose(0.0, 0.0, 0.0))]),
            ],
            vec![turn(
                "hinge",
                attach("base", "pivot"),
                attach("lever", "hub"),
            )],
        )
        .expect("tree is valid");
        let config = Configuration::new(vec![(
            "hinge".into(),
            JointValue::Angle(Deg::from_const(90.0)),
        )])
        .expect("config is valid");
        let placed = place(&tree, &config, &Load::default()).expect("placement succeeds");
        let lever = placed.link_in_base("lever").unwrap();
        // A point 50 mm along lever +X turns 90 deg CCW to +Y from (10, 20).
        assert_point_near(
            lever.apply_point(Point::new(Mm::from_const(50.0), Mm::ZERO)),
            10.0,
            70.0,
        );
    }

    #[test]
    fn child_frame_lands_on_parent_frame_plus_motion() {
        let tree = simple_slide_tree(
            pose(0.0, 0.0, 0.0),
            pose(0.0, 30.0, 0.0),
            SlideDirection::NegativeX,
        );
        let placed =
            place(&tree, &travel_config(100.0), &Load::default()).expect("placement succeeds");
        let arm = placed.link_in_base("arm").unwrap();
        assert_point_near(
            arm.apply_point(Point::new(Mm::ZERO, Mm::from_const(30.0))),
            -100.0,
            0.0,
        );
    }

    #[test]
    fn base_link_is_placed_at_the_identity() {
        let tree = simple_slide_tree(
            pose(0.0, 0.0, 0.0),
            pose(0.0, 0.0, 0.0),
            SlideDirection::NegativeX,
        );
        let placed =
            place(&tree, &travel_config(150.0), &Load::default()).expect("placement succeeds");
        let base = placed.link_in_base("base").unwrap();
        assert_point_near(
            base.apply_point(Point::new(Mm::from_const(7.0), Mm::from_const(-3.0))),
            7.0,
            -3.0,
        );
    }

    #[test]
    fn placement_rejects_bad_configurations() {
        let tree = simple_slide_tree(
            pose(0.0, 0.0, 0.0),
            pose(0.0, 0.0, 0.0),
            SlideDirection::NegativeX,
        );

        let missing = place(&tree, &Configuration::default(), &Load::default());
        assert!(
            missing
                .unwrap_err()
                .to_string()
                .contains("has no configured value")
        );

        let wrong_kind = Configuration::new(vec![(
            "travel".into(),
            JointValue::Angle(Deg::from_const(10.0)),
        )])
        .unwrap();
        assert!(
            place(&tree, &wrong_kind, &Load::default())
                .unwrap_err()
                .to_string()
                .contains("wrong kind of value")
        );

        for outside in [99.0, 271.0] {
            assert!(
                place(&tree, &travel_config(outside), &Load::default())
                    .unwrap_err()
                    .to_string()
                    .contains("outside its limits")
            );
        }

        let unknown = Configuration::new(vec![
            ("travel".into(), JointValue::Distance(Mm::from_const(150.0))),
            ("other".into(), JointValue::Distance(Mm::from_const(10.0))),
        ])
        .unwrap();
        assert!(
            place(&tree, &unknown, &Load::default())
                .unwrap_err()
                .to_string()
                .contains("other")
        );

        assert!(
            Configuration::new(vec![
                ("travel".into(), JointValue::Distance(Mm::from_const(150.0))),
                ("travel".into(), JointValue::Distance(Mm::from_const(160.0))),
            ])
            .unwrap_err()
            .to_string()
            .contains("given a value twice")
        );
    }

    #[test]
    fn placement_rejects_a_value_for_a_fixed_joint() {
        let tree = build_tree(
            vec![
                link("base", &[("a", Pose::at_origin())]),
                link("child", &[("in", Pose::at_origin())]),
            ],
            vec![fixed("rigid", attach("base", "a"), attach("child", "in"))],
        )
        .expect("tree is valid");
        assert!(place(&tree, &Configuration::default(), &Load::default()).is_ok());

        let config = Configuration::new(vec![(
            "rigid".into(),
            JointValue::Distance(Mm::from_const(5.0)),
        )])
        .unwrap();
        let err = place(&tree, &config, &Load::default()).unwrap_err();
        assert!(err.to_string().contains("rigid, which is fixed"));
    }

    #[test]
    fn rotation_limits_returns_bounds_only_for_bounded_revolute_joints() {
        let min = Deg::from_const(-30.0);
        let max = Deg::from_const(60.0);
        let tree = build_tree(
            vec![
                link(
                    "base",
                    &[
                        ("a", Pose::at_origin()),
                        ("b", Pose::at_origin()),
                        ("c", Pose::at_origin()),
                        ("d", Pose::at_origin()),
                    ],
                ),
                link("fixed_child", &[("in", Pose::at_origin())]),
                link("slide_child", &[("in", Pose::at_origin())]),
                link("free_pivot", &[("in", Pose::at_origin())]),
                link("bounded_pivot", &[("in", Pose::at_origin())]),
            ],
            vec![
                fixed("rigid", attach("base", "a"), attach("fixed_child", "in")),
                slide(
                    "slider",
                    attach("base", "b"),
                    attach("slide_child", "in"),
                    SlideDirection::PositiveX,
                    0.0,
                    50.0,
                ),
                turn(
                    "free_hinge",
                    attach("base", "c"),
                    attach("free_pivot", "in"),
                ),
                Joint::new(
                    "bounded_hinge",
                    attach("base", "d"),
                    attach("bounded_pivot", "in"),
                    JointMotion::Revolute {
                        limits: Some((min, max)),
                    },
                )
                .unwrap(),
            ],
        )
        .expect("tree is valid");
        assert_eq!(tree.rotation_limits("bounded_hinge"), Some((min, max)));
        assert_eq!(tree.rotation_limits("free_hinge"), None);
        assert_eq!(tree.rotation_limits("rigid"), None);
        assert_eq!(tree.rotation_limits("slider"), None);
        assert_eq!(tree.rotation_limits("no_such_joint"), None);
    }

    #[test]
    fn bounded_revolute_enforces_angle_limits_and_kind() {
        let min = Deg::from_const(-45.0);
        let max = Deg::from_const(90.0);
        let tree = build_tree(
            vec![
                link("base", &[("pivot", Pose::at_origin())]),
                link("lever", &[("hub", Pose::at_origin())]),
            ],
            vec![
                Joint::new(
                    "hinge",
                    attach("base", "pivot"),
                    attach("lever", "hub"),
                    JointMotion::Revolute {
                        limits: Some((min, max)),
                    },
                )
                .unwrap(),
            ],
        )
        .expect("tree is valid");

        for angle in [-45.0, 15.0, 90.0] {
            let config = Configuration::new(vec![(
                "hinge".into(),
                JointValue::Angle(Deg::from_const(angle)),
            )])
            .unwrap();
            assert!(
                place(&tree, &config, &Load::default()).is_ok(),
                "angle {angle} should pass"
            );
        }

        for outside in [-45.1, 90.1] {
            let config = Configuration::new(vec![(
                "hinge".into(),
                JointValue::Angle(Deg::from_const(outside)),
            )])
            .unwrap();
            let err = place(&tree, &config, &Load::default()).unwrap_err();
            assert!(err.to_string().contains("outside its limits"), "{err}");
        }

        let wrong_kind = Configuration::new(vec![(
            "hinge".into(),
            JointValue::Distance(Mm::from_const(10.0)),
        )])
        .unwrap();
        let err = place(&tree, &wrong_kind, &Load::default()).unwrap_err();
        assert!(err.to_string().contains("wrong kind of value"), "{err}");
    }

    #[test]
    fn passive_joints_follow_load_and_stay_isolated_from_configuration() {
        let fixed_joint = fixed("rigid", attach("base", "f"), attach("fixed_child", "in"));
        assert_eq!(fixed_joint.role(), None);

        let active_joint = slide(
            "active_slide",
            attach("base", "a"),
            attach("active_child", "in"),
            SlideDirection::PositiveX,
            0.0,
            100.0,
        );
        assert_eq!(active_joint.role(), Some(JointRole::Active));

        let passive_slide = Joint::passive(
            "passive_slide",
            attach("active_child", "out"),
            attach("passive_child", "in"),
            JointMotion::Prismatic {
                direction: SlideDirection::PositiveX,
                min: Mm::ZERO,
                max: Mm::from_const(50.0),
            },
        )
        .unwrap();
        assert_eq!(passive_slide.role(), Some(JointRole::Passive));

        let passive_pivot = Joint::passive(
            "passive_pivot",
            attach("base", "p"),
            attach("pivot_child", "in"),
            JointMotion::Revolute {
                limits: Some((Deg::from_const(-20.0), Deg::from_const(20.0))),
            },
        )
        .unwrap();
        assert_eq!(passive_pivot.role(), Some(JointRole::Passive));

        assert!(
            Joint::passive(
                "bad_fixed",
                attach("base", "f"),
                attach("fixed_child", "in"),
                JointMotion::Fixed,
            )
            .unwrap_err()
            .to_string()
            .contains("cannot be passive")
        );

        assert!(
            Joint::passive(
                "bad_limits",
                attach("base", "a"),
                attach("active_child", "in"),
                JointMotion::Prismatic {
                    direction: SlideDirection::PositiveX,
                    min: Mm::from_const(10.0),
                    max: Mm::ZERO,
                },
            )
            .is_err()
        );

        assert!(
            Load::new(vec![
                ("passive_slide".into(), JointValue::Distance(Mm::ZERO)),
                (
                    "passive_slide".into(),
                    JointValue::Distance(Mm::from_const(5.0))
                ),
            ])
            .unwrap_err()
            .to_string()
            .contains("given a value twice")
        );

        let tree = build_tree(
            vec![
                link(
                    "base",
                    &[
                        ("f", Pose::at_origin()),
                        ("a", Pose::at_origin()),
                        ("p", Pose::at_origin()),
                    ],
                ),
                link("fixed_child", &[("in", Pose::at_origin())]),
                link(
                    "active_child",
                    &[("in", Pose::at_origin()), ("out", Pose::at_origin())],
                ),
                link("passive_child", &[("in", Pose::at_origin())]),
                link("pivot_child", &[("in", Pose::at_origin())]),
            ],
            vec![fixed_joint, active_joint, passive_slide, passive_pivot],
        )
        .unwrap();

        let config = Configuration::new(vec![(
            "active_slide".into(),
            JointValue::Distance(Mm::from_const(30.0)),
        )])
        .unwrap();
        let load = Load::new(vec![
            (
                "passive_slide".into(),
                JointValue::Distance(Mm::from_const(15.0)),
            ),
            (
                "passive_pivot".into(),
                JointValue::Angle(Deg::from_const(10.0)),
            ),
        ])
        .unwrap();

        let placed = place(&tree, &config, &load).expect("placement succeeds");
        assert_point_near(
            placed
                .link_in_base("passive_child")
                .unwrap()
                .apply_point(Point::origin()),
            45.0,
            0.0,
        );
        let pivot = placed.link_in_base("pivot_child").unwrap();
        assert!((pivot.heading_in_dst().deg().value() - 10.0).abs() < 1e-12);

        // Rejects passive joint in configuration.
        let bad_cfg = Configuration::new(vec![
            (
                "active_slide".into(),
                JointValue::Distance(Mm::from_const(30.0)),
            ),
            (
                "passive_slide".into(),
                JointValue::Distance(Mm::from_const(15.0)),
            ),
        ])
        .unwrap();
        assert!(
            place(&tree, &bad_cfg, &load)
                .unwrap_err()
                .to_string()
                .contains("passive_slide, which is passive")
        );

        // Rejects active, fixed, or unknown joints in load, missing passive joint, and out-of-range load.
        let active_in_load = Load::new(vec![
            (
                "active_slide".into(),
                JointValue::Distance(Mm::from_const(10.0)),
            ),
            (
                "passive_slide".into(),
                JointValue::Distance(Mm::from_const(15.0)),
            ),
            (
                "passive_pivot".into(),
                JointValue::Angle(Deg::from_const(10.0)),
            ),
        ])
        .unwrap();
        assert!(
            place(&tree, &config, &active_in_load)
                .unwrap_err()
                .to_string()
                .contains("active_slide, which is active")
        );

        let fixed_in_load = Load::new(vec![
            ("rigid".into(), JointValue::Distance(Mm::ZERO)),
            ("passive_slide".into(), JointValue::Distance(Mm::ZERO)),
            ("passive_pivot".into(), JointValue::Angle(Deg::ZERO)),
        ])
        .unwrap();
        assert!(
            place(&tree, &config, &fixed_in_load)
                .unwrap_err()
                .to_string()
                .contains("rigid, which is fixed")
        );

        let unknown_in_load = Load::new(vec![
            ("ghost".into(), JointValue::Distance(Mm::ZERO)),
            ("passive_slide".into(), JointValue::Distance(Mm::ZERO)),
            ("passive_pivot".into(), JointValue::Angle(Deg::ZERO)),
        ])
        .unwrap();
        assert!(
            place(&tree, &config, &unknown_in_load)
                .unwrap_err()
                .to_string()
                .contains("not in the tree")
        );

        let missing_passive = Load::new(vec![(
            "passive_slide".into(),
            JointValue::Distance(Mm::ZERO),
        )])
        .unwrap();
        assert!(
            place(&tree, &config, &missing_passive)
                .unwrap_err()
                .to_string()
                .contains("has no load value")
        );

        let out_of_range = Load::new(vec![
            (
                "passive_slide".into(),
                JointValue::Distance(Mm::from_const(60.0)),
            ),
            ("passive_pivot".into(), JointValue::Angle(Deg::ZERO)),
        ])
        .unwrap();
        assert!(
            place(&tree, &config, &out_of_range)
                .unwrap_err()
                .to_string()
                .contains("outside its limits")
        );
    }
}
