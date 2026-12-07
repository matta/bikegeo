//! TOML catalog and rider-fit loading boundary for `bikegeo-core`.

pub mod catalog;
pub mod error;
mod parse;
pub mod rider_fit;
pub mod sources;

pub use catalog::{Catalog, CatalogFork, CatalogFrame, CatalogSeatpost, CockpitDefaults};
pub use error::DataError;
pub use rider_fit::{FitUncertainty, ResolvedSurveySession, RiderFit, RiderTrial};
pub use sources::{SourceRecord, Sources};
