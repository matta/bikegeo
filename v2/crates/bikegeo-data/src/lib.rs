//! TOML catalog and rider-fit loading boundary for `bikegeo-core`.

mod catalog;
mod error;
mod parse;
mod rider_fit;
mod sources;

pub use catalog::{Catalog, CatalogFork, CatalogFrame, CatalogSeatpost, CockpitDefaults};
pub use error::DataError;
pub use rider_fit::{FitUncertainty, ResolvedSurveySession, RiderFit, RiderTrial};
pub use sources::{AssumedInput, FieldOrigin, InputProvenance, SourceRecord, Sources};
