//! Exports a validated [`Tree`] to planar URDF XML.
//!
//! Coordinates and prismatic limits are written in millimeters (with `z = 0`),
//! and headings (`rpy="0 0 <rad>"`) and revolute limits are written in radians,
//! matching [`crate::place`].

use std::collections::HashSet;
use std::fmt::Write;

use crate::error::KinematicsError;
use crate::geometry::{PartLocal, Pose, Transform};
use crate::tree::{JointMotion, SlideDirection, Tree};

/// Returns the deterministic URDF link name for a named [`Frame`](crate::Frame)
/// on a [`Link`](crate::Link).
pub fn urdf_frame_link_name(link: &str, frame: &str) -> String {
    format!("{link}__{frame}")
}

/// Exports `tree` as a planar URDF XML document (`<robot name="...">`).
///
/// Each [`Link`](crate::Link) becomes a `<link>`, each [`Joint`](crate::Joint)
/// becomes a URDF joint (with a synthetic `<joint>__mount` link and fixed
/// `<joint>__child_offset` joint when a moving joint attaches to a non-origin
/// child frame), and each named frame on a link becomes a `<link>` joined to its
/// owning link by a fixed `<frame_link>__frame` joint.
///
/// Planar coordinates and prismatic limits are exported in millimeters; headings
/// and revolute limits are exported in radians.
///
/// # Errors
///
/// Returns [`KinematicsError::InvalidInput`] if `robot_name` is empty or if any
/// generated synthetic link or joint name collides with an existing name in the
/// tree.
pub fn export_urdf<Data>(tree: &Tree<Data>, robot_name: &str) -> Result<String, KinematicsError> {
    if robot_name.is_empty() {
        return Err(KinematicsError::InvalidInput(
            "robot name must not be empty".into(),
        ));
    }

    let mut used_links: HashSet<String> = tree
        .links()
        .iter()
        .map(|link| link.name().to_owned())
        .collect();
    let mut used_joints: HashSet<String> = tree
        .joints()
        .iter()
        .map(|joint| joint.name().to_owned())
        .collect();

    let mut link_elements = Vec::new();
    for link in tree.links() {
        link_elements.push(format!(r#"  <link name="{}"/>"#, escape_xml(link.name())));
    }

    let mut joint_elements = Vec::new();
    for joint in tree.joints() {
        let parent = joint.parent();
        let child = joint.child();
        let parent_pose = lookup_frame_pose(tree, &parent.link, &parent.frame)?;
        let child_pose = lookup_frame_pose(tree, &child.link, &child.frame)?;
        let joint_name = joint.name();

        match joint.motion() {
            JointMotion::Fixed => {
                // Child frame lands on parent frame: T_parent_child = T_parent * T_child^-1.
                let relative = Transform::<PartLocal, PartLocal>::from_origin_pose(child_pose)
                    .inverse()
                    .compose(Transform::from_origin_pose(parent_pose))
                    .pose_in_dst();
                joint_elements.push(format_fixed_joint(
                    joint_name,
                    &parent.link,
                    &child.link,
                    relative,
                ));
            }
            JointMotion::Prismatic {
                direction,
                min,
                max,
            } => {
                let axis = match direction {
                    SlideDirection::PositiveX => "1 0 0",
                    SlideDirection::NegativeX => "-1 0 0",
                };
                let limit = format!(
                    r#"<limit lower="{}" upper="{}" effort="1" velocity="1"/>"#,
                    format_f64(min.value()),
                    format_f64(max.value()),
                );
                push_moving_joint(
                    joint_name,
                    "prismatic",
                    &parent.link,
                    &child.link,
                    parent_pose,
                    child_pose,
                    axis,
                    Some(&limit),
                    &mut used_links,
                    &mut used_joints,
                    &mut link_elements,
                    &mut joint_elements,
                )?;
            }
            JointMotion::Revolute { limits } => {
                let (urdf_type, limit) = match limits {
                    Some((min, max)) => (
                        "revolute",
                        Some(format!(
                            r#"<limit lower="{}" upper="{}" effort="1" velocity="1"/>"#,
                            format_f64(min.to_radians()),
                            format_f64(max.to_radians()),
                        )),
                    ),
                    None => ("continuous", None),
                };
                push_moving_joint(
                    joint_name,
                    urdf_type,
                    &parent.link,
                    &child.link,
                    parent_pose,
                    child_pose,
                    "0 0 1",
                    limit.as_deref(),
                    &mut used_links,
                    &mut used_joints,
                    &mut link_elements,
                    &mut joint_elements,
                )?;
            }
        }
    }

    for link in tree.links() {
        for frame in link.frames() {
            let frame_link = urdf_frame_link_name(link.name(), frame.name());
            reserve_name(&mut used_links, &frame_link, "link")?;
            let frame_joint = format!("{frame_link}__frame");
            reserve_name(&mut used_joints, &frame_joint, "joint")?;

            link_elements.push(format!(r#"  <link name="{}"/>"#, escape_xml(&frame_link)));
            joint_elements.push(format_fixed_joint(
                &frame_joint,
                link.name(),
                &frame_link,
                frame.pose(),
            ));
        }
    }

    let mut xml = String::new();
    let _ = writeln!(xml, r#"<robot name="{}">"#, escape_xml(robot_name));
    for elem in link_elements {
        let _ = writeln!(xml, "{elem}");
    }
    for elem in joint_elements {
        let _ = writeln!(xml, "{elem}");
    }
    xml.push_str("</robot>\n");
    Ok(xml)
}

#[expect(
    clippy::too_many_arguments,
    reason = "each argument is a separate attribute of the emitted URDF joint element"
)]
fn push_moving_joint(
    joint_name: &str,
    urdf_type: &str,
    parent_link: &str,
    child_link: &str,
    parent_pose: Pose<PartLocal>,
    child_pose: Pose<PartLocal>,
    axis: &str,
    limit_xml: Option<&str>,
    used_links: &mut HashSet<String>,
    used_joints: &mut HashSet<String>,
    link_elements: &mut Vec<String>,
    joint_elements: &mut Vec<String>,
) -> Result<(), KinematicsError> {
    let target_child = if child_pose == Pose::at_origin() {
        child_link.to_owned()
    } else {
        let mount_link = format!("{joint_name}__mount");
        reserve_name(used_links, &mount_link, "link")?;
        let offset_joint = format!("{joint_name}__child_offset");
        reserve_name(used_joints, &offset_joint, "joint")?;

        link_elements.push(format!(r#"  <link name="{}"/>"#, escape_xml(&mount_link)));
        let inv_child = Transform::<PartLocal, PartLocal>::from_origin_pose(child_pose)
            .inverse()
            .pose_in_dst();
        joint_elements.push(format_fixed_joint(
            &offset_joint,
            &mount_link,
            child_link,
            inv_child,
        ));
        mount_link
    };

    let limit_part = limit_xml.unwrap_or("");
    joint_elements.push(format!(
        r#"  <joint name="{}" type="{urdf_type}"><parent link="{}"/><child link="{}"/>{}<axis xyz="{axis}"/>{limit_part}</joint>"#,
        escape_xml(joint_name),
        escape_xml(parent_link),
        escape_xml(&target_child),
        format_origin(parent_pose),
    ));
    Ok(())
}

fn lookup_frame_pose<Data>(
    tree: &Tree<Data>,
    link_name: &str,
    frame_name: &str,
) -> Result<Pose<PartLocal>, KinematicsError> {
    let link = tree.link(link_name).ok_or_else(|| {
        KinematicsError::InvalidInput(format!("link {link_name} is missing from tree"))
    })?;
    let frame = link.frame(frame_name).ok_or_else(|| {
        KinematicsError::InvalidInput(format!("link {link_name} has no frame {frame_name}"))
    })?;
    Ok(frame.pose())
}

fn reserve_name(
    used: &mut HashSet<String>,
    candidate: &str,
    kind: &str,
) -> Result<(), KinematicsError> {
    if !used.insert(candidate.to_owned()) {
        return Err(KinematicsError::InvalidInput(format!(
            "synthetic URDF {kind} name {candidate} collides with an existing {kind}"
        )));
    }
    Ok(())
}

fn format_fixed_joint(name: &str, parent: &str, child: &str, pose: Pose<PartLocal>) -> String {
    format!(
        r#"  <joint name="{}" type="fixed"><parent link="{}"/><child link="{}"/>{}</joint>"#,
        escape_xml(name),
        escape_xml(parent),
        escape_xml(child),
        format_origin(pose),
    )
}

fn format_origin(pose: Pose<PartLocal>) -> String {
    let x = format_f64(pose.origin().x().value());
    let y = format_f64(pose.origin().y().value());
    let yaw = format_f64(pose.heading().deg().to_radians());
    format!(r#"<origin xyz="{x} {y} 0" rpy="0 0 {yaw}"/>"#)
}

fn format_f64(value: f64) -> String {
    let normalized = if value == 0.0 { 0.0 } else { value };
    format!("{normalized}")
}

fn escape_xml(input: &str) -> String {
    let mut out = String::with_capacity(input.len());
    for ch in input.chars() {
        match ch {
            '&' => out.push_str("&amp;"),
            '<' => out.push_str("&lt;"),
            '>' => out.push_str("&gt;"),
            '"' => out.push_str("&quot;"),
            '\'' => out.push_str("&apos;"),
            other => out.push(other),
        }
    }
    out
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::geometry::{Heading, Point};
    use crate::tree::{Attachment, Frame, Link, build_tree};
    use crate::units::{Deg, Mm};

    fn pose(x: f64, y: f64, heading_deg: f64) -> Pose<PartLocal> {
        Pose::new(
            Point::new(Mm::try_new(x).unwrap(), Mm::try_new(y).unwrap()),
            Heading::new(Deg::try_new(heading_deg).unwrap()),
        )
    }

    fn link(name: &str, frames: &[(&str, Pose<PartLocal>)]) -> Link {
        Link::new(
            name,
            frames
                .iter()
                .map(|&(frame_name, frame_pose)| Frame::new(frame_name, frame_pose).unwrap())
                .collect(),
        )
        .unwrap()
    }

    fn attach(link: &str, frame: &str) -> Attachment {
        Attachment {
            link: link.into(),
            frame: frame.into(),
        }
    }

    #[test]
    fn exports_fixed_prismatic_and_revolute_joints_and_frame_links() {
        let tree = build_tree(
            vec![
                link(
                    "base",
                    &[
                        ("f_fixed", pose(10.0, 20.0, 30.0)),
                        ("f_pos", pose(1.0, 2.0, 0.0)),
                        ("f_neg", pose(3.0, 4.0, 90.0)),
                        ("f_bounded", pose(0.0, 0.0, 0.0)),
                        ("f_free", pose(5.0, -5.0, 45.0)),
                    ],
                ),
                link("fixed_child", &[("in", pose(2.0, 0.0, 90.0))]),
                link("pos_child", &[("in", Pose::at_origin())]),
                link("neg_child", &[("in", pose(0.0, 0.0, 90.0))]),
                link("bounded_child", &[("in", Pose::at_origin())]),
                link("free_child", &[("in", Pose::at_origin())]),
            ],
            vec![
                crate::tree::Joint::new(
                    "j_fixed",
                    attach("base", "f_fixed"),
                    attach("fixed_child", "in"),
                    JointMotion::Fixed,
                )
                .unwrap(),
                crate::tree::Joint::new(
                    "j_pos",
                    attach("base", "f_pos"),
                    attach("pos_child", "in"),
                    JointMotion::Prismatic {
                        direction: SlideDirection::PositiveX,
                        min: Mm::from_const(0.0),
                        max: Mm::from_const(40.0),
                    },
                )
                .unwrap(),
                crate::tree::Joint::new(
                    "j_neg",
                    attach("base", "f_neg"),
                    attach("neg_child", "in"),
                    JointMotion::Prismatic {
                        direction: SlideDirection::NegativeX,
                        min: Mm::from_const(-15.0),
                        max: Mm::from_const(25.0),
                    },
                )
                .unwrap(),
                crate::tree::Joint::new(
                    "j_bounded",
                    attach("base", "f_bounded"),
                    attach("bounded_child", "in"),
                    JointMotion::Revolute {
                        limits: Some((Deg::from_const(-30.0), Deg::from_const(60.0))),
                    },
                )
                .unwrap(),
                crate::tree::Joint::new(
                    "j_free",
                    attach("base", "f_free"),
                    attach("free_child", "in"),
                    JointMotion::Revolute { limits: None },
                )
                .unwrap(),
            ],
        )
        .unwrap();

        let urdf = export_urdf(&tree, "sample_bot").unwrap();
        assert!(urdf.starts_with(r#"<robot name="sample_bot">"#));
        assert!(urdf.ends_with("</robot>\n"));

        // Fixed joint folds child frame inverse directly and emits no mount link.
        assert!(urdf.contains(
            r#"<joint name="j_fixed" type="fixed"><parent link="base"/><child link="fixed_child"/>"#
        ));
        assert!(!urdf.contains("j_fixed__mount"));

        // Origin child frame attaches directly without __mount.
        assert!(urdf.contains(
            r#"<joint name="j_pos" type="prismatic"><parent link="base"/><child link="pos_child"/><origin xyz="1 2 0" rpy="0 0 0"/><axis xyz="1 0 0"/><limit lower="0" upper="40" effort="1" velocity="1"/></joint>"#
        ));
        assert!(!urdf.contains("j_pos__mount"));

        // Non-origin child frame emits synthetic mount link + child_offset fixed joint.
        assert!(urdf.contains(r#"<link name="j_neg__mount"/>"#));
        assert!(urdf.contains(
            r#"<joint name="j_neg" type="prismatic"><parent link="base"/><child link="j_neg__mount"/>"#
        ));
        assert!(urdf.contains(
            r#"<axis xyz="-1 0 0"/><limit lower="-15" upper="25" effort="1" velocity="1"/></joint>"#
        ));
        assert!(urdf.contains(
            r#"<joint name="j_neg__child_offset" type="fixed"><parent link="j_neg__mount"/><child link="neg_child"/>"#
        ));

        // Bounded revolute uses type="revolute" with radian limits.
        let min_rad = Deg::from_const(-30.0).to_radians();
        let max_rad = Deg::from_const(60.0).to_radians();
        assert!(urdf.contains(&format!(
            r#"<joint name="j_bounded" type="revolute"><parent link="base"/><child link="bounded_child"/><origin xyz="0 0 0" rpy="0 0 0"/><axis xyz="0 0 1"/><limit lower="{min_rad}" upper="{max_rad}" effort="1" velocity="1"/></joint>"#
        )));

        // Unbounded revolute uses type="continuous" without a <limit>.
        assert!(urdf.contains(
            r#"<joint name="j_free" type="continuous"><parent link="base"/><child link="free_child"/>"#
        ));
        assert!(!urdf.contains(r#"j_free"/><axis xyz="0 0 1"/><limit"#));

        // Frame links and fixed joints are emitted for every frame.
        let frame_link = urdf_frame_link_name("base", "f_fixed");
        assert_eq!(frame_link, "base__f_fixed");
        assert!(urdf.contains(r#"<link name="base__f_fixed"/>"#));
        assert!(urdf.contains(
            r#"<joint name="base__f_fixed__frame" type="fixed"><parent link="base"/><child link="base__f_fixed"/>"#
        ));

        // Deterministic output.
        assert_eq!(urdf, export_urdf(&tree, "sample_bot").unwrap());
    }

    #[test]
    fn rejects_empty_robot_name_and_synthetic_collisions() {
        let simple = build_tree(vec![link("base", &[("f", Pose::at_origin())])], vec![]).unwrap();
        assert!(matches!(
            export_urdf(&simple, ""),
            Err(KinematicsError::InvalidInput(_))
        ));

        // Collide with synthetic frame link `base__f`.
        let colliding_link = build_tree(
            vec![
                link("base", &[("f", Pose::at_origin())]),
                link("base__f", &[("in", Pose::at_origin())]),
            ],
            vec![
                crate::tree::Joint::new(
                    "j",
                    attach("base", "f"),
                    attach("base__f", "in"),
                    JointMotion::Fixed,
                )
                .unwrap(),
            ],
        )
        .unwrap();
        let err = export_urdf(&colliding_link, "collide").unwrap_err();
        assert!(err.to_string().contains("collides"));

        // Collide with synthetic mount link `j__mount`.
        let colliding_mount = build_tree(
            vec![
                link(
                    "base",
                    &[("a", Pose::at_origin()), ("b", Pose::at_origin())],
                ),
                link("child", &[("in", pose(0.0, 0.0, 90.0))]),
                link("j__mount", &[("in", Pose::at_origin())]),
            ],
            vec![
                crate::tree::Joint::new(
                    "j",
                    attach("base", "a"),
                    attach("child", "in"),
                    JointMotion::Prismatic {
                        direction: SlideDirection::PositiveX,
                        min: Mm::ZERO,
                        max: Mm::from_const(10.0),
                    },
                )
                .unwrap(),
                crate::tree::Joint::new(
                    "k",
                    attach("base", "b"),
                    attach("j__mount", "in"),
                    JointMotion::Fixed,
                )
                .unwrap(),
            ],
        )
        .unwrap();
        let err = export_urdf(&colliding_mount, "collide").unwrap_err();
        assert!(err.to_string().contains("j__mount"));
    }

    #[test]
    fn escapes_xml_special_characters_and_normalizes_negative_zero() {
        let tree = build_tree(
            vec![link(r#"a&<b">"#, &[(r#"f'1"#, pose(-0.0, -0.0, -0.0))])],
            vec![],
        )
        .unwrap();
        let urdf = export_urdf(&tree, r#"r&"1'"#).unwrap();
        assert!(urdf.contains(r#"<robot name="r&amp;&quot;1&apos;">"#));
        assert!(urdf.contains(r#"<link name="a&amp;&lt;b&quot;&gt;"/>"#));
        assert!(urdf.contains(r#"<link name="a&amp;&lt;b&quot;&gt;__f&apos;1"/>"#));
        assert!(urdf.contains(r#"<origin xyz="0 0 0" rpy="0 0 0"/>"#));
        assert!(!urdf.contains("-0"));
    }

    #[test]
    fn passive_prismatic_joint_exports_same_urdf_as_active() {
        let links = || {
            vec![
                link("base", &[("mount", Pose::at_origin())]),
                link("child", &[("in", Pose::at_origin())]),
            ]
        };
        let motion = JointMotion::Prismatic {
            direction: SlideDirection::NegativeX,
            min: Mm::ZERO,
            max: Mm::from_const(110.0),
        };
        let active = build_tree(
            links(),
            vec![
                crate::tree::Joint::new(
                    "sag",
                    attach("base", "mount"),
                    attach("child", "in"),
                    motion,
                )
                .unwrap(),
            ],
        )
        .unwrap();
        let passive = build_tree(
            links(),
            vec![
                crate::tree::Joint::passive(
                    "sag",
                    attach("base", "mount"),
                    attach("child", "in"),
                    motion,
                )
                .unwrap(),
            ],
        )
        .unwrap();

        assert_eq!(
            export_urdf(&passive, "fork").unwrap(),
            export_urdf(&active, "fork").unwrap()
        );
    }
}
