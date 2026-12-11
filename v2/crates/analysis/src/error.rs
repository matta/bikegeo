use std::path::PathBuf;

use bike::{BikeError, IncompatibleParts, KinematicsError};
use data::DataError;
use thiserror::Error;

/// Typed errors for scenario validation, build evaluation, solving, and scene preparation.
#[derive(Debug, Error)]
pub enum AnalysisError {
    /// Loading or looking up catalog/survey data failed.
    #[error(transparent)]
    Data(#[from] DataError),
    /// Domain geometry, kinematics, or fit calculation failed.
    #[error(transparent)]
    Bike(#[from] BikeError),
    /// Reading a scenario TOML file or directory failed.
    #[error("reading {}: {source}", path.display())]
    Io {
        /// File or directory path that could not be read.
        path: PathBuf,
        /// Underlying filesystem error.
        #[source]
        source: std::io::Error,
    },
    /// Parsing a scenario TOML file failed due to syntax, type mismatch, or unknown fields.
    #[error("parsing {}: {source}", path.display())]
    Toml {
        /// File path that could not be parsed.
        path: PathBuf,
        /// Underlying TOML deserialization error.
        #[source]
        source: toml::de::Error,
    },
    /// Scenario schema, build setting, or cross-reference validation failed.
    #[error("invalid analysis input: {0}")]
    Validation(String),
    /// Two catalog parts cannot mate at a mechanical joint.
    #[error(transparent)]
    IncompatibleBuild(IncompatibleParts),
    /// Candidate enumeration exceeded the safety cap before solving completed.
    #[error("candidate cap exceeded for {kind}: {count} exceeds limit {cap}")]
    CandidateCapExceeded {
        /// Candidate pool stage (`"framesets"` or `"setups"`).
        kind: &'static str,
        /// Observed candidate count.
        count: usize,
        /// Maximum allowed candidate count.
        cap: usize,
    },
}

pub(crate) fn from_bike_error(err: BikeError) -> AnalysisError {
    match err {
        BikeError::IncompatibleParts(parts) => AnalysisError::IncompatibleBuild(parts),
        other => AnalysisError::Bike(other),
    }
}

pub(crate) fn from_data_lookup(err: DataError) -> AnalysisError {
    match err {
        DataError::Schema(message) => AnalysisError::Validation(message),
        other => AnalysisError::Data(other),
    }
}

impl From<KinematicsError> for AnalysisError {
    fn from(err: KinematicsError) -> Self {
        Self::Bike(BikeError::from(err))
    }
}
