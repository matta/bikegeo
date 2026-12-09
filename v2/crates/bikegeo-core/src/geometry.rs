//! Bicycle world coordinate-space marker and re-exported planar geometry.

pub use kinematics::{
    Heading, PartLocal, Point, Pose, Rotation, Transform, Vector, deflection_over_span,
    right_triangle_leg,
};

/// Coordinates in the leveled ground world (BB shell at origin, `+X` forward, `+Y` up).
///
/// Load state (`Static` vs. `Dynamic`) is carried as runtime data on boundary values
/// rather than encoded in the coordinate space type.
#[derive(Copy, Clone, Debug, PartialEq, Eq)]
pub struct World;
