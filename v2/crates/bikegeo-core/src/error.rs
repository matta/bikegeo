#![expect(missing_docs, reason = "not yet documented")]

use kinematics::KinematicsError;
use thiserror::Error;

/// Typed domain validation, headset compatibility, and assembly errors.
#[derive(Clone, Debug, PartialEq, Error)]
pub enum BikeError {
    #[error(transparent)]
    Kinematics(#[from] KinematicsError),
    #[error("fork sag must be in [0%, 100%], got {0}%")]
    InvalidSag(f64),
    #[error("invalid input: {0}")]
    InvalidInput(String),
    #[error("incompatible headset: {0}")]
    IncompatibleHeadset(String),
    #[error("{field} = {value} is outside [{min}, {max}]")]
    OutOfBounds {
        field: &'static str,
        value: f64,
        min: f64,
        max: f64,
    },
}
