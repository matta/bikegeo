//! Strict TOML catalog, provenance, and workshop survey loading boundary for `bike`.
//!
//! Modules follow a strictly acyclic hierarchy (`error` -> `parse` -> `sources` -> `surveys` -> `catalog`):
//! - `sources` resolves leaf provenance (`ValueRecord`) against `sources.toml`.
//! - `surveys` reconciles workshop survey sessions from passed-in `bike` part specs.
//! - `catalog` loads frames, forks, seatposts, and components, resolves `surveys.toml`,
//!   expands stem families, and derives `from_survey` handlebars.

mod catalog;
mod error;
mod parse;
mod sources;
mod surveys;

pub use catalog::{
    BuildPartIds, Catalog, CatalogBottomBracket, CatalogFork, CatalogFrame, CatalogFrameSize,
    CatalogHandlebar, CatalogLowerCup, CatalogSaddle, CatalogSeatpost, CatalogStem,
    CatalogUpperHeadset, CatalogWheel, load_data_dir,
};
pub use error::DataError;
pub use parse::{Maker, MakerKind};
pub use sources::{AssumedInput, FieldOrigin, InputProvenance, SourceRecord, Sources};
pub use surveys::{
    FitUncertainty, ResolvedSurvey, SurveyPartSpecs, SurveyParts, SurveyTrial, Surveys,
    TrialVerdict,
};
