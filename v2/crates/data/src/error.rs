use std::path::PathBuf;

use bike::{BikeError, KinematicsError};
use thiserror::Error;

/// Typed errors for loading and validating TOML catalog, provenance, and survey files.
#[derive(Debug, Error)]
pub enum DataError {
    /// Reading a TOML data file from disk failed.
    #[error("reading {}: {source}", path.display())]
    Io {
        /// File path that could not be read.
        path: PathBuf,
        /// Underlying filesystem error.
        #[source]
        source: std::io::Error,
    },
    /// Parsing a TOML file failed due to syntax, type mismatch, or unknown fields.
    #[error("parsing {}: {source}", path.display())]
    Toml {
        /// File path that could not be parsed.
        path: PathBuf,
        /// Underlying TOML deserialization error.
        #[source]
        source: toml::de::Error,
    },
    /// Schema, identifier, cross-reference, or provenance validation failed.
    #[error("invalid catalog data: {0}")]
    Schema(String),
    /// Domain geometry, parameter validation, or part compatibility failed.
    #[error(transparent)]
    Domain(#[from] BikeError),
    /// Kinematic tree construction or placement failed.
    #[error(transparent)]
    Kinematics(#[from] KinematicsError),
}
