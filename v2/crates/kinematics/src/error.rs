#![expect(missing_docs, reason = "not yet documented")]

use thiserror::Error;

/// Typed errors for planar units, geometry, and kinematic tree validation.
#[derive(Clone, Debug, PartialEq, Error)]
pub enum KinematicsError {
    #[error("invalid input: {0}")]
    InvalidInput(String),
}
