#![expect(missing_docs, reason = "not yet documented")]

use kinematics::{KinematicsError, Mm};
use thiserror::Error;

use crate::load_state::LoadState;
use crate::standards::{LowerBore, LowerCupStandard, Steerer};

/// Specific geometric or standard mismatch between two parts at a joint.
///
/// Separated from [`BikeError::InvalidInput`] so valid catalog parts that cannot
/// physically mate report structured, deduplicated joint mismatches instead of
/// aborting as corrupt input.
#[derive(Copy, Clone, Debug, PartialEq, Error)]
pub enum IncompatibleParts {
    /// A lower headset cup does not fit the frame's head tube lower bore.
    #[error("{cup:?} lower cup requires {required_bore:?} bore, got {bore:?}")]
    LowerCupInBore {
        bore: LowerBore,
        cup: LowerCupStandard,
        required_bore: LowerBore,
    },
    /// A lower headset cup does not accept the fork's steerer tube.
    #[error("{cup:?} lower cup does not accept a {steerer:?} steerer")]
    SteererInLowerCup {
        cup: LowerCupStandard,
        steerer: Steerer,
    },
    /// The frame and seatpost insertion windows share no common insertion depth.
    #[error(
        "frame insertion [{frame_min}, {frame_max}] and post insertion [{post_min}, {post_max}] do not overlap"
    )]
    SeatpostInSeatTube {
        frame_min: Mm,
        frame_max: Mm,
        post_min: Mm,
        post_max: Mm,
    },
    /// The seatpost rail clamp is wider than the saddle's usable rail markings.
    #[error("seatpost clamp length ({clamp_length}) exceeds saddle rail length ({rail_length})")]
    ClampOnSaddleRails { clamp_length: Mm, rail_length: Mm },
}

/// Typed domain validation, part compatibility, and assembly errors.
#[derive(Clone, Debug, PartialEq, Error)]
pub enum BikeError {
    #[error(transparent)]
    Kinematics(#[from] KinematicsError),
    #[error("fork sag must be in [0%, 100%], got {0}%")]
    InvalidSag(f64),
    #[error("invalid input: {0}")]
    InvalidInput(String),
    #[error(transparent)]
    IncompatibleParts(#[from] IncompatibleParts),
    #[error("load state mismatch: expected {expected}, got {actual}")]
    LoadStateMismatch {
        expected: LoadState,
        actual: LoadState,
    },
    #[error("{field} = {value} is outside [{min}, {max}]")]
    OutOfBounds {
        field: &'static str,
        value: f64,
        min: f64,
        max: f64,
    },
}
