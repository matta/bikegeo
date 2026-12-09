//! Bicycle world coordinate-space markers and re-exported planar geometry.

#![expect(missing_docs, reason = "not yet documented")]

use crate::units::LoadState;

pub use kinematics::{
    Heading, PartLocal, Point, Pose, Rotation, Transform, Vector, deflection_over_span,
    right_triangle_leg,
};

#[derive(Copy, Clone, Debug, PartialEq, Eq)]
pub struct StaticWorld;
#[derive(Copy, Clone, Debug, PartialEq, Eq)]
pub struct DynamicWorld;

/// World coordinate system bound to a physical `LoadState`.
pub trait WorldSpace: Copy {
    const LOAD_STATE: LoadState;
}

impl WorldSpace for StaticWorld {
    const LOAD_STATE: LoadState = LoadState::Static;
}

impl WorldSpace for DynamicWorld {
    const LOAD_STATE: LoadState = LoadState::Dynamic;
}
