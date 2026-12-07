//! Layer 2 kinematic tree: links joined by joints into one tree rooted at a base link.
//!
//! A [`Link`] is a rigid body that carries its part's named [`Features`]. A
//! [`Joint`] connects one link's feature (the parent) to another link's
//! feature (the child) and says how the child may move relative to the parent:
//! fixed, prismatic, or revolute with limits. A movable joint is either
//! [`JointRole::Active`] (the rider's configuration sets it) or
//! [`JointRole::Passive`] (the load sets it, as fork and post sag do).
//!
//! [`build_tree`] is the only way to make a [`Tree`]. It checks the structure:
//! names are unique, every joint attaches to features that exist, every child
//! link has exactly one parent joint, and all links hang from one base link.
//! It also checks that each joint is valid: the two features it joins must be a
//! pair that the current assembly in `bike.rs` connects, and the joint's motion
//! must be one that connection uses. Forward kinematics is not here yet.

use std::collections::{HashMap, HashSet};

use crate::error::BikeError;
use crate::features::{FeatureKind, FeatureName, Features};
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

/// Whether a movable joint's value comes from the rider or from the load.
#[derive(Copy, Clone, Debug, PartialEq, Eq)]
pub enum JointRole {
    /// The rider's configuration sets the value, such as insertion or saddle tilt.
    Active,
    /// The load sets the value, such as fork sag or post sag.
    Passive,
}

/// How a joint lets its child move relative to its parent, with limits on that motion.
#[derive(Copy, Clone, Debug, PartialEq)]
pub enum JointKind {
    /// The child stays at its attachment, with no value to set.
    Fixed,
    /// The child slides along the parent's feature `+X` axis, between these distances.
    Prismatic { min: Mm, max: Mm, role: JointRole },
    /// The child turns about the parent's feature origin, between these angles.
    Revolute { min: Deg, max: Deg, role: JointRole },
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
    /// Rejects an empty name, non-finite limits, and limits with `min` above `max`.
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
        check_limits(&name, kind)?;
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

fn check_limits(name: &str, kind: JointKind) -> Result<(), BikeError> {
    match kind {
        JointKind::Fixed => Ok(()),
        JointKind::Prismatic { min, max, .. } => {
            if !min.is_finite() || !max.is_finite() || min.0 > max.0 {
                return Err(BikeError::InvalidInput(format!(
                    "joint {name} needs finite prismatic limits with min <= max, got [{min}, {max}]"
                )));
            }
            Ok(())
        }
        JointKind::Revolute { min, max, .. } => {
            if !min.is_finite() || !max.is_finite() || min.0 > max.0 {
                return Err(BikeError::InvalidInput(format!(
                    "joint {name} needs finite revolute limits with min <= max, got [{min}, {max}]"
                )));
            }
            Ok(())
        }
    }
}

/// The three joint motions, without their limits or role.
#[derive(Copy, Clone, Debug, PartialEq, Eq)]
enum JointFamily {
    Fixed,
    Prismatic,
    Revolute,
}

fn joint_family(kind: JointKind) -> JointFamily {
    match kind {
        JointKind::Fixed => JointFamily::Fixed,
        JointKind::Prismatic { .. } => JointFamily::Prismatic,
        JointKind::Revolute { .. } => JointFamily::Revolute,
    }
}

/// The joint motions allowed when a parent's `parent` feature is joined to a child's `child`
/// feature. An empty slice means the pair may not be joined at all.
///
/// Each allowed pair is a connection `bike.rs` already makes between real parts: a seatpost shaft slides in a seat tube,
/// a saddle's rails clamp to a seatpost cradle (fixed, or slid for rail offset), a bar's
/// clamped section is held by a stem's bar clamp, and the lower cup seats in the head tube
/// and takes the fork's crown race. Landmarks are measurement frames, so nothing joins to them.
fn permitted_families(parent: FeatureKind, child: FeatureKind) -> &'static [JointFamily] {
    use FeatureKind as F;
    use JointFamily::{Fixed, Prismatic};
    match (parent, child) {
        (F::SeatTubeBore { .. }, F::SeatpostShaft { .. }) => &[Prismatic],
        (F::RailCradle { .. }, F::SaddleRails { .. }) => &[Fixed, Prismatic],
        (F::BarClamp, F::ClampedBar) => &[Fixed],
        (F::LowerHeadsetBore { .. }, F::LowerCupInBore { .. }) => &[Fixed],
        (F::CrownRaceSeat { .. }, F::CrownRace { .. }) => &[Fixed],
        _ => &[],
    }
}

/// A validated kinematic tree. Fields are private so the structure checks in
/// [`build_tree`] cannot be bypassed.
#[derive(Clone, Debug, PartialEq)]
pub struct Tree {
    base: String,
    links: Vec<Link>,
    joints: Vec<Joint>,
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
}

/// Builds a [`Tree`] from links and joints, checking its structure.
///
/// Rejects: duplicate link or joint names; a joint naming a missing link or
/// feature; a joint whose parent and child are the same link; a joint whose
/// feature kinds, or whose motion, that connection does not use; a child link with more than
/// one parent joint; anything other than exactly one base link; and links that
/// do not all hang from the base (which also catches cycles among links that
/// have no path to the base).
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
        let child_kind = child_link.features().get(joint.child().feature).kind;
        let family = joint_family(joint.kind());
        if !permitted_families(parent_kind, child_kind).contains(&family) {
            return Err(BikeError::InvalidInput(format!(
                "joint {} cannot connect {:?} to {:?} as a {:?} joint",
                joint.name(),
                parent_kind,
                child_kind,
                family
            )));
        }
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
    use crate::geometry::Pose;

    fn seat_tube_bore() -> FeatureKind {
        FeatureKind::SeatTubeBore {
            min_insertion: Mm(0.0),
            max_insertion: Mm(100.0),
        }
    }

    fn seatpost_shaft() -> FeatureKind {
        FeatureKind::SeatpostShaft {
            min_insertion: Mm(0.0),
            max_insertion: Mm(100.0),
        }
    }

    fn rail_cradle() -> FeatureKind {
        FeatureKind::RailCradle {
            clamp_length: Mm(40.0),
        }
    }

    fn saddle_rails() -> FeatureKind {
        FeatureKind::SaddleRails {
            rail_length: Mm(250.0),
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

    fn insertion(name: &str, parent: Attachment, child: Attachment) -> Joint {
        Joint::new(
            name,
            parent,
            child,
            JointKind::Prismatic {
                min: Mm(0.0),
                max: Mm(100.0),
                role: JointRole::Active,
            },
        )
        .expect("test joint is valid")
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

    #[test]
    fn builds_a_chain_and_names_its_base() {
        let (links, joints) = frame_and_seatpost();
        let tree = build_tree(links, joints).expect("chain is a valid tree");
        assert_eq!(tree.base_name(), "frame");
        assert_eq!(tree.links().len(), 2);
        assert_eq!(tree.joints()[0].name(), "seat_insertion");
    }

    #[test]
    fn builds_a_saddle_on_the_seatpost_cradle_with_a_rail_offset() {
        let (mut links, mut joints) = frame_and_seatpost();
        links.push(link(
            "saddle",
            &[(FeatureName::SaddleRails, saddle_rails())],
        ));
        joints.push(
            Joint::new(
                "rail_offset",
                attach("seatpost", FeatureName::SeatpostCradle),
                attach("saddle", FeatureName::SaddleRails),
                JointKind::Prismatic {
                    min: Mm(-20.0),
                    max: Mm(20.0),
                    role: JointRole::Active,
                },
            )
            .expect("test joint is valid"),
        );
        assert!(build_tree(links, joints).is_ok());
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
        // Both joints use pairs that `permitted_families` allows, so the cycle is the only defect.
        let links = vec![
            link("frame", &[(FeatureName::Collar, FeatureKind::Landmark)]),
            link(
                "a",
                &[
                    (FeatureName::BarClamp, FeatureKind::BarClamp),
                    (FeatureName::SeatpostShaftBottom, seatpost_shaft()),
                ],
            ),
            link(
                "b",
                &[
                    (FeatureName::HandlebarClamp, FeatureKind::ClampedBar),
                    (FeatureName::Collar, seat_tube_bore()),
                ],
            ),
        ];
        let joints = vec![
            fixed(
                "a_to_b",
                attach("a", FeatureName::BarClamp),
                attach("b", FeatureName::HandlebarClamp),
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
        let (mut links, mut joints) = frame_and_seatpost();
        links.push(link(
            "other_post",
            &[
                (FeatureName::SeatpostShaftBottom, seatpost_shaft()),
                (FeatureName::SeatpostCradle, rail_cradle()),
            ],
        ));
        links.push(link(
            "saddle",
            &[(FeatureName::SaddleRails, saddle_rails())],
        ));
        joints.push(insertion(
            "second_insertion",
            attach("frame", FeatureName::Collar),
            attach("other_post", FeatureName::SeatpostShaftBottom),
        ));
        joints.push(fixed(
            "seatpost_to_saddle",
            attach("seatpost", FeatureName::SeatpostCradle),
            attach("saddle", FeatureName::SaddleRails),
        ));
        joints.push(fixed(
            "other_post_to_saddle",
            attach("other_post", FeatureName::SeatpostCradle),
            attach("saddle", FeatureName::SaddleRails),
        ));
        let err = build_tree(links, joints).unwrap_err();
        assert!(
            err.to_string()
                .contains("saddle has more than one parent joint")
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
                (FeatureName::BarClamp, FeatureKind::BarClamp),
                (FeatureName::HandlebarClamp, FeatureKind::ClampedBar),
            ],
        )];
        let joints = vec![fixed(
            "loop",
            attach("frame", FeatureName::BarClamp),
            attach("frame", FeatureName::HandlebarClamp),
        )];
        let err = build_tree(links, joints).unwrap_err();
        assert!(err.to_string().contains("connects link frame to itself"));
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

    #[test]
    fn rejects_inverted_or_non_finite_limits() {
        let attachment = || attach("frame", FeatureName::Collar);
        let inverted = Joint::new(
            "inverted",
            attachment(),
            attachment(),
            JointKind::Revolute {
                min: Deg(10.0),
                max: Deg(-10.0),
                role: JointRole::Passive,
            },
        );
        assert!(inverted.is_err());

        let infinite = Joint::new(
            "infinite",
            attachment(),
            attachment(),
            JointKind::Prismatic {
                min: Mm(0.0),
                max: Mm(f64::INFINITY),
                role: JointRole::Active,
            },
        );
        assert!(infinite.is_err());
    }

    #[test]
    fn rejects_an_empty_link_name() {
        assert!(Link::new("", Features::new(vec![])).is_err());
    }
}
