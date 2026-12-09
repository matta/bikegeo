//! Load-tagged world-space point and vector measurements anchored to a named link.

use crate::error::BikeError;
use crate::geometry::{Point, Vector, World};
use crate::load_state::LoadState;

/// A world-space point measurement recorded on a named link in a known [`LoadState`].
#[derive(Clone, Debug, PartialEq)]
pub struct Measurement {
    link: String,
    point: Point<World>,
    load_state: LoadState,
}

impl Measurement {
    /// Creates a load-tagged point measurement on `link`.
    ///
    /// # Errors
    ///
    /// Returns [`BikeError::InvalidInput`] if `link` is empty, since transfers look up
    /// the owning link by name.
    pub fn new(
        link: impl Into<String>,
        point: Point<World>,
        load_state: LoadState,
    ) -> Result<Self, BikeError> {
        let link = link.into();
        if link.is_empty() {
            return Err(BikeError::InvalidInput(
                "measurement link name must not be empty".into(),
            ));
        }
        Ok(Self {
            link,
            point,
            load_state,
        })
    }

    /// Name of the link carrying this measurement.
    pub fn link(&self) -> &str {
        &self.link
    }

    /// Coordinates of the measurement in [`World`].
    pub const fn point(&self) -> Point<World> {
        self.point
    }

    /// Physical load state in which this measurement was taken.
    pub const fn load_state(&self) -> LoadState {
        self.load_state
    }

    /// Displacement from `self` to `other` when both share the same [`LoadState`].
    ///
    /// # Errors
    ///
    /// Returns [`BikeError::LoadStateMismatch`] if the two measurements come from different load states.
    pub fn vector_to(&self, other: &Self) -> Result<Vector<World>, BikeError> {
        if self.load_state != other.load_state {
            return Err(BikeError::LoadStateMismatch {
                expected: self.load_state,
                actual: other.load_state,
            });
        }
        Ok(other.point - self.point)
    }
}

/// A world-space free vector measurement rigidly attached to a named link in a known [`LoadState`].
#[derive(Clone, Debug, PartialEq)]
pub struct VectorMeasurement {
    link: String,
    vector: Vector<World>,
    load_state: LoadState,
}

impl VectorMeasurement {
    /// Creates a load-tagged vector measurement rigidly attached to `link`.
    ///
    /// # Errors
    ///
    /// Returns [`BikeError::InvalidInput`] if `link` is empty, since transfers look up
    /// the owning link by name.
    pub fn new(
        link: impl Into<String>,
        vector: Vector<World>,
        load_state: LoadState,
    ) -> Result<Self, BikeError> {
        let link = link.into();
        if link.is_empty() {
            return Err(BikeError::InvalidInput(
                "measurement link name must not be empty".into(),
            ));
        }
        Ok(Self {
            link,
            vector,
            load_state,
        })
    }

    /// Name of the link carrying this vector.
    pub fn link(&self) -> &str {
        &self.link
    }

    /// Components of the vector in [`World`].
    pub const fn vector(&self) -> Vector<World> {
        self.vector
    }

    /// Physical load state in which this vector was recorded.
    pub const fn load_state(&self) -> LoadState {
        self.load_state
    }
}
