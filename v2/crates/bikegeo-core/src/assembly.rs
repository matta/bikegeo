//! Bike-specific mating and assembly rules on top of [`crate::tree`].
//!
//! This module is the boundary between bicycle part interfaces ([`Features`],
//! [`FeatureKind`], standards, and part-derived travel limits) and the
//! domain-agnostic kinematic tree in [`crate::tree`].
//!
//! [`build_bike_tree`] checks that every requested [`Connection`] joins a valid
//! pair of bike features with a motion that connection allows, verifies
//! interface compatibility (such as headset bore/cup/steerer fit and clamp-head
//! footprint matching), derives each sliding joint's direction and limits from
//! both parts' features, and hands plain links and joints to [`tree::build_tree`]
//! for structural validation.
//!
//! Bike-specific operations that live outside the kinematic tree — such as
//! leveling the base link so both wheels touch the ground — belong here rather
//! than in `tree.rs`.

use std::collections::HashMap;

use crate::error::BikeError;
use crate::features::{FeatureKind, FeatureName, Features};
use crate::geometry::{Heading, PartLocal, Point, Pose, Transform, WorldSpace};
use crate::parts::rail_offset_limit;
use crate::parts::{check_cup_fits_bore, check_cup_takes_steerer};
use crate::tree::{
    self, Attachment, Configuration, Frame, Joint, JointMotion, Link, Placement, SlideDirection,
    Tree,
};
use crate::units::{Deg, Mm};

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
        Link::new(self.name.clone(), frames)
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

/// The kind of motion a bike connection requests.
///
/// Direction and limits are not part of it: [`build_bike_tree`] works them out
/// from the two bike features the connection joins.
#[derive(Copy, Clone, Debug, PartialEq, Eq)]
pub enum ConnectionKind {
    Fixed,
    Prismatic,
    Revolute,
}

impl ConnectionKind {
    fn describe(self) -> &'static str {
        match self {
            Self::Fixed => "fixed",
            Self::Prismatic => "prismatic",
            Self::Revolute => "revolute",
        }
    }
}

/// A requested connection between a parent part's feature and a child part's feature.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Connection {
    name: String,
    parent: FeatureAttachment,
    child: FeatureAttachment,
    kind: ConnectionKind,
}

impl Connection {
    /// Rejects an empty name: joints are looked up by name, so a blank one cannot be found.
    pub fn new(
        name: impl Into<String>,
        parent: FeatureAttachment,
        child: FeatureAttachment,
        kind: ConnectionKind,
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

    pub fn parent(&self) -> &FeatureAttachment {
        &self.parent
    }

    pub fn child(&self) -> &FeatureAttachment {
        &self.child
    }

    pub fn kind(&self) -> ConnectionKind {
        self.kind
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
        let parent_kind = parent_link.features().get(connection.parent().feature).kind;
        let motion = motion_for(connection, parent_kind, child_link.features())?;
        joints.push(Joint::new(
            connection.name().to_owned(),
            connection.parent().to_tree_attachment(),
            connection.child().to_tree_attachment(),
            motion,
        )?);
    }

    let tree_links = links
        .iter()
        .map(PartLink::to_tree_link)
        .collect::<Result<Vec<_>, _>>()?;
    tree::build_tree(tree_links, joints)
}

/// World placement with a common ground height for both tires. The frame base
/// remains at the world origin, so ground height is measured from the BB shell.
#[derive(Clone, Debug)]
pub struct GroundPlacement<W> {
    placement: Placement,
    base_to_world: Transform<PartLocal, W>,
    pub rear_tire_contact: Point<W>,
    pub front_tire_contact: Point<W>,
}

impl<W> GroundPlacement<W> {
    pub fn link_in_world(&self, name: &str) -> Option<Transform<PartLocal, W>> {
        self.placement
            .link_in_base(name)
            .map(|link_in_base| link_in_base.compose(self.base_to_world))
    }
}

/// Places the assembly and rotates it about its base origin so both tires touch
/// the same horizontal ground, with the front wheel ahead. Requires exactly
/// one wheel mounted at each named axle and enough hub separation to level them.
pub fn place_on_ground<W: WorldSpace>(
    tree: &Tree<FeatureKind>,
    configuration: &Configuration,
) -> Result<GroundPlacement<W>, BikeError> {
    let placement = tree::place(tree, configuration)?;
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
        rear_tire_contact: contact(rear_hub, rear_radius),
        front_tire_contact: contact(front_hub, front_radius),
        placement,
        base_to_world,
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

/// Translates a bike feature pair into a generic kinematic [`JointMotion`].
///
/// This is the single place where bike-specific interface rules enter the
/// kinematic tree: it enforces which [`FeatureKind`] pairs may mate, validates
/// part standards and cross-feature invariants, and computes each sliding
/// joint's direction and limits from both parts' dimensions. Landmarks are
/// measurement frames, so nothing joins to them.
fn motion_for(
    connection: &Connection,
    parent: FeatureKind,
    child_features: &Features,
) -> Result<JointMotion, BikeError> {
    use FeatureKind as F;
    let child = child_features.get(connection.child().feature).kind;
    match (parent, child, connection.kind()) {
        // Wheel spin leaves the side-view tire geometry unchanged.
        (F::Axle, F::WheelHub { .. }, ConnectionKind::Fixed) => Ok(JointMotion::Fixed),
        (
            F::SeatTubeBore {
                min_insertion: frame_min,
                max_insertion: frame_max,
            },
            F::SeatpostShaft {
                min_insertion: post_min,
                max_insertion: post_max,
            },
            ConnectionKind::Prismatic,
        ) => insertion_motion(
            connection.name(),
            (frame_min, frame_max),
            (post_min, post_max),
        ),
        (F::RailCradle { clamp_length }, F::ClampHeadPivot, ConnectionKind::Revolute) => {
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
            Ok(JointMotion::Revolute)
        }
        (
            F::RailClamp { clamp_length },
            F::SaddleRails { rail_length },
            ConnectionKind::Prismatic,
        ) if connection.parent().feature == FeatureName::SaddleRailClamp => {
            let limit = rail_offset_limit(rail_length, clamp_length)?;
            Ok(JointMotion::Prismatic {
                direction: SlideDirection::NegativeX,
                min: -limit,
                max: limit,
            })
        }
        (F::LowerHeadsetBore { bore }, F::LowerCupInBore { standard }, ConnectionKind::Fixed) => {
            check_cup_fits_bore(bore, standard).map_err(|e| name_joint(connection, e))?;
            Ok(JointMotion::Fixed)
        }
        (F::CrownRaceSeat { standard }, F::CrownRace { steerer }, ConnectionKind::Fixed) => {
            check_cup_takes_steerer(standard, steerer).map_err(|e| name_joint(connection, e))?;
            Ok(JointMotion::Fixed)
        }
        (F::UpperHeadset, F::UpperHeadsetCup, ConnectionKind::Fixed) => Ok(JointMotion::Fixed),
        (F::SpacerStack { max_spacers }, F::SteererClamp { .. }, ConnectionKind::Prismatic) => {
            Ok(JointMotion::Prismatic {
                direction: SlideDirection::PositiveX,
                min: Mm::ZERO,
                max: max_spacers,
            })
        }
        (F::BarClamp, F::ClampedBar, ConnectionKind::Revolute) => Ok(JointMotion::Revolute),
        _ => Err(BikeError::InvalidInput(format!(
            "joint {} cannot connect {:?} to {:?} with a {} joint",
            connection.name(),
            parent,
            child,
            connection.kind().describe()
        ))),
    }
}

/// Says which joint a headset check failed at.
fn name_joint(connection: &Connection, err: BikeError) -> BikeError {
    match err {
        BikeError::IncompatibleHeadset(message) => {
            BikeError::IncompatibleHeadset(format!("joint {}: {message}", connection.name()))
        }
        other => other,
    }
}

/// The insertion range both the frame and the post allow.
///
/// The post must go in at least as far as each part requires, so the minimum is
/// the larger of the two minimums. It can go in no farther than either part
/// allows, so the maximum is the smaller of the two maximums.
fn insertion_motion(name: &str, frame: (Mm, Mm), post: (Mm, Mm)) -> Result<JointMotion, BikeError> {
    // TODO: consider a range instead of a tuple of values.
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
    Ok(JointMotion::Prismatic {
        direction: SlideDirection::NegativeX,
        min,
        max,
    })
}

/// Stable frame name used in [`crate::tree`] for a bike [`FeatureName`].
pub const fn feature_frame_name(feature: FeatureName) -> &'static str {
    match feature {
        FeatureName::RearAxle => "rear_axle",
        FeatureName::SeatTubeAxis => "seat_tube_axis",
        FeatureName::Collar => "collar",
        FeatureName::HeadTubeTop => "head_tube_top",
        FeatureName::HeadTubeBottom => "head_tube_bottom",
        FeatureName::CrownRace => "crown_race",
        FeatureName::FrontAxle => "front_axle",
        FeatureName::WheelHub => "wheel_hub",
        FeatureName::SeatpostShaftBottom => "seatpost_shaft_bottom",
        FeatureName::SeatpostCradle => "seatpost_cradle",
        FeatureName::SaddleClampHeadPivot => "saddle_clamp_head_pivot",
        FeatureName::SaddleRailClamp => "saddle_rail_clamp",
        FeatureName::SaddleRails => "saddle_rails",
        FeatureName::Brp => "brp",
        FeatureName::SitBones => "sit_bones",
        FeatureName::HandlebarClamp => "handlebar_clamp",
        FeatureName::HandGrip => "hand_grip",
        FeatureName::LowerCupHeadTubeSeat => "lower_cup_head_tube_seat",
        FeatureName::LowerCupCrownRaceSeat => "lower_cup_crown_race_seat",
        FeatureName::UpperHeadsetHeadTubeSeat => "upper_headset_head_tube_seat",
        FeatureName::UpperHeadsetTop => "upper_headset_top",
        FeatureName::SteererClampBottom => "steerer_clamp_bottom",
        FeatureName::SteererClampTop => "steerer_clamp_top",
        FeatureName::BarClamp => "bar_clamp",
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::features::Feature;
    use crate::geometry::Pose;
    use crate::standards::{LowerBore, LowerCupStandard, Steerer};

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

    fn fixed(name: &str, parent: FeatureAttachment, child: FeatureAttachment) -> Connection {
        Connection::new(name, parent, child, ConnectionKind::Fixed).expect("test joint is valid")
    }

    fn insertion(name: &str, parent: FeatureAttachment, child: FeatureAttachment) -> Connection {
        Connection::new(name, parent, child, ConnectionKind::Prismatic)
            .expect("test joint is valid")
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
            vec![fixed(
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
            vec![fixed(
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
            vec![insertion(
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
        let connections = vec![insertion(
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
        assert!(err.to_string().contains("no insertion both parts allow"));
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
    fn rejects_a_direct_fixed_connection_to_the_saddle_or_handlebar() {
        let saddle = build_bike_tree(
            vec![
                part_link("seatpost", &[(FeatureName::SeatpostCradle, rail_cradle())]),
                part_link("saddle", &[(FeatureName::SaddleRails, saddle_rails())]),
            ],
            vec![fixed(
                "saddle_clamp",
                attach("seatpost", FeatureName::SeatpostCradle),
                attach("saddle", FeatureName::SaddleRails),
            )],
        );
        assert!(saddle.unwrap_err().to_string().contains("cannot connect"));

        let bar = build_bike_tree(
            vec![
                part_link("stem", &[(FeatureName::BarClamp, FeatureKind::BarClamp)]),
                part_link(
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
            ConnectionKind::Revolute,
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
            ConnectionKind::Prismatic,
        )
        .unwrap();
        build_bike_tree(links, vec![connection])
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
        let (links, _) = frame_and_seatpost();
        let connections = vec![fixed(
            "glued_post",
            attach("frame", FeatureName::Collar),
            attach("seatpost", FeatureName::SeatpostShaftBottom),
        )];
        let err = build_bike_tree(links, connections).unwrap_err();
        assert!(err.to_string().contains("cannot connect"));
    }

    #[test]
    fn rejects_a_landmark_as_either_end_of_a_joint() {
        let (mut links, _) = frame_and_seatpost();
        links.push(part_link(
            "saddle",
            &[(FeatureName::Brp, FeatureKind::Landmark)],
        ));
        let connections = vec![fixed(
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
            vec![insertion(
                "bad",
                attach("frame", FeatureName::HeadTubeTop),
                attach("seatpost", FeatureName::SeatpostShaftBottom),
            )],
        )
        .unwrap_err();
        assert!(err.to_string().contains("which link frame does not have"));

        let err = build_bike_tree(
            links,
            vec![fixed(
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
                ConnectionKind::Fixed,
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
                fixed(
                    "upper_headset_on_frame",
                    attach("frame", FeatureName::HeadTubeTop),
                    attach("upper_headset", FeatureName::UpperHeadsetHeadTubeSeat),
                ),
                Connection::new(
                    "stem_spacers",
                    attach("upper_headset", FeatureName::UpperHeadsetTop),
                    attach("stem", FeatureName::SteererClampBottom),
                    ConnectionKind::Prismatic,
                )
                .unwrap(),
                Connection::new(
                    "bar_clamp",
                    attach("stem", FeatureName::BarClamp),
                    attach("handlebar", FeatureName::HandlebarClamp),
                    ConnectionKind::Revolute,
                )
                .unwrap(),
            ],
        )
        .unwrap();
        assert_eq!(
            tree.slide_limits("stem_spacers"),
            Some((Mm::ZERO, Mm::from_const(40.0)))
        );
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
                    ConnectionKind::Prismatic,
                )
                .unwrap(),
            ],
        );
        assert!(result.is_err());
    }
}
