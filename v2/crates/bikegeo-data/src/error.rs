#![expect(missing_docs, reason = "not yet documented")]

use std::path::PathBuf;

use bikegeo_core::{BikeError, KinematicsError};
use thiserror::Error;

/// Typed errors for loading and validating TOML catalog and rider-fit files.
#[derive(Debug, Error)]
pub enum DataError {
    #[error("reading {}: {source}", path.display())]
    Io {
        path: PathBuf,
        #[source]
        source: std::io::Error,
    },
    #[error("parsing {}: {source}", path.display())]
    Toml {
        path: PathBuf,
        #[source]
        source: toml::de::Error,
    },
    #[error("invalid catalog data: {0}")]
    Schema(String),
    #[error(transparent)]
    Domain(#[from] BikeError),
    #[error(transparent)]
    Kinematics(#[from] KinematicsError),
}
