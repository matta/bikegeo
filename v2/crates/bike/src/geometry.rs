//! Bicycle world coordinate-space marker, load-tagged world geometry, and re-exports.

use crate::error::BikeError;
use crate::load_state::LoadState;

pub use kinematics::{
    Heading, PartLocal, Point, Pose, Rotation, Transform, Vector, deflection_over_span,
    right_triangle_leg,
};

/// Coordinates in the leveled ground world (BB shell at origin, `+X` forward, `+Y` up).
///
/// Load state (`Static` vs. `Dynamic`) is carried as runtime data on boundary values
/// such as [`PlacedPoint`] and [`PlacedVector`] rather than encoded in the coordinate space type.
#[derive(Copy, Clone, Debug, PartialEq, Eq)]
pub struct World;

/// A position in leveled ground [`World`] paired with the [`LoadState`] in which its
/// coordinates hold.
///
/// Provenance is intentionally left out: a `PlacedPoint` may come from a workshop survey
/// reading, a catalog-spec forward-kinematics solve, a cross-load-state [`transfer`], or a
/// fit target. Callers that transfer a point rigidly attached to a bike link supply the
/// owning link name directly at the transfer boundary.
///
/// [`transfer`]: crate::transfer
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct PlacedPoint {
    point: Point<World>,
    load_state: LoadState,
}

impl PlacedPoint {
    /// Pairs a [`World`] point with the [`LoadState`] in which its coordinates hold.
    pub const fn new(point: Point<World>, load_state: LoadState) -> Self {
        Self { point, load_state }
    }

    /// Coordinates of the point in [`World`].
    pub const fn point(self) -> Point<World> {
        self.point
    }

    /// Physical load state in which these coordinates hold.
    pub const fn load_state(self) -> LoadState {
        self.load_state
    }

    /// Displacement from `self` to `other`, tagged with their shared [`LoadState`].
    ///
    /// # Errors
    ///
    /// Returns [`BikeError::LoadStateMismatch`] if the two points come from different load states.
    pub fn vector_to(self, other: Self) -> Result<PlacedVector, BikeError> {
        if self.load_state != other.load_state {
            return Err(BikeError::LoadStateMismatch {
                expected: self.load_state,
                actual: other.load_state,
            });
        }
        Ok(PlacedVector::new(other.point - self.point, self.load_state))
    }
}

/// A free displacement vector in leveled ground [`World`] paired with the [`LoadState`] in
/// which its components hold.
///
/// Provenance is intentionally left out: a `PlacedVector` may represent a workshop survey
/// span (such as clamp-to-grip), a catalog-spec forward-kinematics delta, or a cross-load-state
/// [`transfer_vector`] result.
///
/// [`transfer_vector`]: crate::transfer_vector
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct PlacedVector {
    vector: Vector<World>,
    load_state: LoadState,
}

impl PlacedVector {
    /// Pairs a [`World`] free vector with the [`LoadState`] in which its components hold.
    pub const fn new(vector: Vector<World>, load_state: LoadState) -> Self {
        Self { vector, load_state }
    }

    /// Components of the vector in [`World`].
    pub const fn vector(self) -> Vector<World> {
        self.vector
    }

    /// Physical load state in which these components hold.
    pub const fn load_state(self) -> LoadState {
        self.load_state
    }
}
