//! Domain-agnostic planar kinematic tree: rigid links, local frames, joints,
//! and pure forward kinematics in the base link's frame.
//!
//! This crate intentionally knows nothing about bicycles, part standards,
//! `FeatureKind`, wheels, ground leveling, or rider fit. Callers in domain
//! crates (such as `bikegeo-core`) map domain interfaces into [`Link`]s and
//! [`Joint`]s, run [`place`], and interpret the resulting [`Placement`].

mod error;
mod geometry;
mod tree;
mod units;
mod urdf;

pub use error::KinematicsError;
pub use geometry::{
    Heading, PartLocal, Point, Pose, Rotation, Transform, Vector, deflection_over_span,
    right_triangle_leg,
};
pub use tree::{
    Attachment, Configuration, Frame, Joint, JointMotion, JointRole, JointValue, Link, Load,
    Placement, SlideDirection, Tree, build_tree, place,
};
pub use units::{Deg, Mm};
pub use urdf::{export_urdf, urdf_frame_link_name};
