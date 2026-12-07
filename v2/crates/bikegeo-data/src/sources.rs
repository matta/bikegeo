//! Source records cited by data values, and per-value provenance parsing.
//!
//! Every numeric part value in the data files is an inline table
//! `{ value, provenance, source }`. A value that is not `assumed` must name a
//! source; the source id must exist in `sources.toml`.

use std::collections::HashMap;
use std::path::Path;

use bikegeo_core::provenance::{Provenance, SourceId, Sourced};
use serde::Deserialize;

use crate::error::DataError;
use crate::parse::read_toml;

#[derive(Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct SourcesFile {
    sources: Vec<SourceRecord>,
}

/// One cited source: the repository record holding its full citation and any derivation.
#[derive(Clone, Debug, Deserialize)]
#[serde(deny_unknown_fields)]
pub struct SourceRecord {
    pub id: String,
    pub record: String,
    pub note: String,
}

/// All source records, indexed by the `SourceId`s handed to the core.
#[derive(Clone, Debug)]
pub struct Sources {
    records: Vec<SourceRecord>,
    by_id: HashMap<String, SourceId>,
}

impl Sources {
    pub fn load_file(path: &Path) -> Result<Self, DataError> {
        let file: SourcesFile = read_toml(path)?;
        Self::from_records(file.sources)
    }

    fn from_records(records: Vec<SourceRecord>) -> Result<Self, DataError> {
        let mut by_id = HashMap::new();
        for (index, rec) in records.iter().enumerate() {
            let id = SourceId::new(u32::try_from(index).expect("fewer than 2^32 sources"));
            if by_id.insert(rec.id.clone(), id).is_some() {
                return Err(DataError::Schema(format!(
                    "duplicate source id {:?}",
                    rec.id
                )));
            }
        }
        Ok(Self { records, by_id })
    }

    /// The record for an id this `Sources` handed out.
    pub fn get(&self, id: SourceId) -> &SourceRecord {
        &self.records[id.index() as usize]
    }

    /// Checks a provenance and optional source id, returning the source's `SourceId`.
    pub(crate) fn check(
        &self,
        what: &str,
        provenance: ProvenanceRecord,
        source: Option<&str>,
    ) -> Result<Option<SourceId>, DataError> {
        match source {
            Some(name) => self
                .by_id
                .get(name)
                .copied()
                .map(Some)
                .ok_or_else(|| DataError::Schema(format!("{what}: unknown source {name:?}"))),
            None if provenance == ProvenanceRecord::Assumed => Ok(None),
            None => Err(DataError::Schema(format!(
                "{what}: a {provenance:?} value needs a source"
            ))),
        }
    }

    /// Resolves one inline-table value; `what` names it in errors.
    pub(crate) fn resolve(
        &self,
        what: &str,
        rec: &SourcedRecord,
    ) -> Result<Sourced<f64>, DataError> {
        let source = self.check(what, rec.provenance, rec.source.as_deref())?;
        Ok(Sourced::new(rec.value, rec.provenance.into(), source))
    }
}

#[derive(Copy, Clone, Debug, PartialEq, Eq, Deserialize)]
#[serde(rename_all = "snake_case")]
pub(crate) enum ProvenanceRecord {
    Published,
    Measured,
    Derived,
    Assumed,
    Hypothesis,
}

impl From<ProvenanceRecord> for Provenance {
    fn from(p: ProvenanceRecord) -> Self {
        match p {
            ProvenanceRecord::Published => Provenance::Published,
            ProvenanceRecord::Measured => Provenance::Measured,
            ProvenanceRecord::Derived => Provenance::Derived,
            ProvenanceRecord::Assumed => Provenance::Assumed,
            ProvenanceRecord::Hypothesis => Provenance::Hypothesis,
        }
    }
}

/// A numeric value as written in the data files.
#[derive(Clone, Debug, Deserialize)]
#[serde(deny_unknown_fields)]
pub(crate) struct SourcedRecord {
    pub value: f64,
    pub provenance: ProvenanceRecord,
    pub source: Option<String>,
}

#[cfg(test)]
mod tests {
    use super::*;

    fn sources() -> Sources {
        let record = |id: &str| SourceRecord {
            id: id.into(),
            record: "docs/example.md".into(),
            note: "example".into(),
        };
        Sources::from_records(vec![record("chart"), record("bench")]).unwrap()
    }

    fn value(text: &str) -> SourcedRecord {
        #[derive(Deserialize)]
        struct Wrapper {
            v: SourcedRecord,
        }
        toml::from_str::<Wrapper>(&format!("v = {text}")).unwrap().v
    }

    #[test]
    fn resolves_value_provenance_and_source() {
        let s = sources();
        let got = s
            .resolve(
                "x",
                &value(r#"{ value = 1.5, provenance = "measured", source = "bench" }"#),
            )
            .unwrap();
        assert_eq!(got.value, 1.5);
        assert_eq!(got.provenance, Provenance::Measured);
        assert_eq!(s.get(got.source.unwrap()).id, "bench");
    }

    #[test]
    fn assumed_value_needs_no_source() {
        let got = sources()
            .resolve("x", &value(r#"{ value = 12.0, provenance = "assumed" }"#))
            .unwrap();
        assert_eq!(got.source, None);
    }

    #[test]
    fn sourced_provenance_without_source_is_rejected() {
        let err = sources()
            .resolve("x", &value(r#"{ value = 1.0, provenance = "published" }"#))
            .unwrap_err();
        assert!(err.to_string().contains("needs a source"), "{err}");
    }

    #[test]
    fn unknown_source_is_rejected() {
        let err = sources()
            .resolve(
                "x",
                &value(r#"{ value = 1.0, provenance = "derived", source = "nowhere" }"#),
            )
            .unwrap_err();
        assert!(err.to_string().contains("unknown source"), "{err}");
    }

    #[test]
    fn unknown_provenance_and_extra_fields_fail_to_parse() {
        #[derive(Debug, Deserialize)]
        #[allow(dead_code)]
        struct Wrapper {
            v: SourcedRecord,
        }
        for text in [
            r#"v = { value = 1.0, provenance = "catalog" }"#,
            r#"v = { value = 1.0, provenance = "assumed", note = "x" }"#,
            "v = 1.0",
        ] {
            assert!(toml::from_str::<Wrapper>(text).is_err(), "{text}");
        }
    }

    #[test]
    fn duplicate_source_id_is_rejected() {
        let record = || SourceRecord {
            id: "chart".into(),
            record: "docs/a.md".into(),
            note: "a".into(),
        };
        assert!(Sources::from_records(vec![record(), record()]).is_err());
    }
}
