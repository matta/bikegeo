//! Source records cited by data values, and out-of-band input provenance resolution.
//!
//! Each physical input field in `v2/data/*.toml` is either:
//! - a plain number (`reach_mm = 470.0`), inheriting its enclosing record's
//!   `source` in `sources.toml`; or
//! - an inline table overriding its provenance with `source = "..."`,
//!   `sources = ["...", ...]`, or `assumed = true` plus a required `note`.
//!
//! `bikegeo-data` resolves each field into a plain number for `bikegeo-core`
//! alongside an out-of-band [`InputProvenance`] record for auditing.

#![expect(
    missing_docs,
    clippy::missing_errors_doc,
    reason = "not yet documented"
)]

use std::collections::{HashMap, HashSet};
use std::path::Path;

use serde::Deserialize;

use crate::error::DataError;
use crate::parse::read_toml;

#[derive(Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct SourcesFile {
    sources: Vec<SourceRecord>,
}

/// One cited source: the repository record holding its full citation and any derivation.
#[derive(Clone, Debug, Deserialize, PartialEq, Eq)]
#[serde(deny_unknown_fields)]
pub struct SourceRecord {
    pub id: String,
    pub record: String,
    pub note: String,
}

/// All source records from `sources.toml`, indexed by source ID.
#[derive(Clone, Debug)]
pub struct Sources {
    records: Vec<SourceRecord>,
    by_id: HashMap<String, usize>,
}

impl Sources {
    pub fn load_file(path: &Path) -> Result<Self, DataError> {
        let file: SourcesFile = read_toml(path)?;
        Self::from_records(file.sources)
    }

    fn from_records(records: Vec<SourceRecord>) -> Result<Self, DataError> {
        let mut by_id = HashMap::new();
        for (index, rec) in records.iter().enumerate() {
            if by_id.insert(rec.id.clone(), index).is_some() {
                return Err(DataError::Schema(format!(
                    "duplicate source id {:?}",
                    rec.id
                )));
            }
        }
        Ok(Self { records, by_id })
    }

    /// Looks up a source record by its string ID.
    pub fn get(&self, id: &str) -> Option<&SourceRecord> {
        self.by_id.get(id).map(|&index| &self.records[index])
    }

    /// All loaded source records in declaration order.
    pub fn records(&self) -> &[SourceRecord] {
        &self.records
    }

    /// Checks that `id` names a source in `sources.toml`.
    pub(crate) fn check_source(&self, what: &str, id: &str) -> Result<(), DataError> {
        if self.by_id.contains_key(id) {
            Ok(())
        } else {
            Err(DataError::Schema(format!("{what}: unknown source {id:?}")))
        }
    }

    /// Resolves one TOML physical value into its number and out-of-band provenance.
    pub(crate) fn resolve(
        &self,
        owner: &str,
        field: &str,
        default_source: Option<&str>,
        rec: &ValueRecord,
    ) -> Result<(f64, InputProvenance), DataError> {
        let what = format!("{owner} {field}");
        match rec {
            ValueRecord::Plain(value) => {
                let src = default_source.ok_or_else(|| {
                    DataError::Schema(format!(
                        "{what}: plain value requires a record-level source or an inline source/assumed table"
                    ))
                })?;
                self.check_source(&what, src)?;
                Ok((
                    *value,
                    InputProvenance {
                        owner: owner.into(),
                        field: field.into(),
                        value: *value,
                        origin: FieldOrigin::Cited {
                            sources: vec![src.into()],
                            note: None,
                        },
                    },
                ))
            }
            ValueRecord::Detailed(d) => {
                let note = match &d.note {
                    Some(raw) => {
                        let trimmed = raw.trim();
                        if trimmed.is_empty() {
                            return Err(DataError::Schema(format!("{what}: note cannot be empty")));
                        }
                        Some(trimmed.to_string())
                    }
                    None => None,
                };
                if d.assumed {
                    if d.source.is_some() || d.sources.is_some() {
                        return Err(DataError::Schema(format!(
                            "{what}: assumed value cannot cite source/sources; put context in note"
                        )));
                    }
                    let note = note.ok_or_else(|| {
                        DataError::Schema(format!(
                            "{what}: assumed value requires a non-empty note"
                        ))
                    })?;
                    Ok((
                        d.value,
                        InputProvenance {
                            owner: owner.into(),
                            field: field.into(),
                            value: d.value,
                            origin: FieldOrigin::Assumed { note },
                        },
                    ))
                } else {
                    let sources = match (&d.source, &d.sources) {
                        (Some(single), None) => vec![single.clone()],
                        (None, Some(list)) => {
                            if list.is_empty() {
                                return Err(DataError::Schema(format!(
                                    "{what}: sources list cannot be empty"
                                )));
                            }
                            let mut seen = HashSet::new();
                            for id in list {
                                if !seen.insert(id.as_str()) {
                                    return Err(DataError::Schema(format!(
                                        "{what}: duplicate source id {id:?} in sources list"
                                    )));
                                }
                            }
                            list.clone()
                        }
                        (Some(_), Some(_)) => {
                            return Err(DataError::Schema(format!(
                                "{what}: inline value cannot specify both source and sources"
                            )));
                        }
                        (None, None) => {
                            return Err(DataError::Schema(format!(
                                "{what}: inline value must specify source, sources, or assumed = true"
                            )));
                        }
                    };
                    for src in &sources {
                        self.check_source(&what, src)?;
                    }
                    Ok((
                        d.value,
                        InputProvenance {
                            owner: owner.into(),
                            field: field.into(),
                            value: d.value,
                            origin: FieldOrigin::Cited { sources, note },
                        },
                    ))
                }
            }
        }
    }
}

/// How one physical input number in the data files is backed.
#[derive(Clone, Debug, PartialEq, Eq)]
pub enum FieldOrigin {
    /// Backed by one or more cited source records in `sources.toml`.
    Cited {
        sources: Vec<String>,
        note: Option<String>,
    },
    /// An unverified physical estimate or placeholder, with its required explanation.
    Assumed { note: String },
}

/// Out-of-band provenance entry for one physical input parameter.
#[derive(Clone, Debug, PartialEq)]
pub struct InputProvenance {
    pub owner: String,
    pub field: String,
    pub value: f64,
    pub origin: FieldOrigin,
}

impl InputProvenance {
    pub(crate) fn to_assumed(&self) -> Option<AssumedInput> {
        match &self.origin {
            FieldOrigin::Assumed { note } => Some(AssumedInput {
                owner: self.owner.clone(),
                field: self.field.clone(),
                value: self.value,
                note: note.clone(),
            }),
            FieldOrigin::Cited { .. } => None,
        }
    }
}

/// One unverified physical assumption entering a build or survey session.
#[derive(Clone, Debug, PartialEq)]
pub struct AssumedInput {
    pub owner: String,
    pub field: String,
    pub value: f64,
    pub note: String,
}

/// A physical numeric value as written in the TOML data files.
#[derive(Clone, Debug, Deserialize)]
#[serde(untagged)]
pub(crate) enum ValueRecord {
    Plain(f64),
    Detailed(DetailedValueRecord),
}

#[derive(Clone, Debug, Deserialize)]
#[serde(deny_unknown_fields)]
pub(crate) struct DetailedValueRecord {
    pub value: f64,
    pub source: Option<String>,
    pub sources: Option<Vec<String>>,
    #[serde(default)]
    pub assumed: bool,
    pub note: Option<String>,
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
        Sources::from_records(vec![record("chart"), record("bench"), record("chip")]).unwrap()
    }

    fn value(text: &str) -> ValueRecord {
        #[derive(Deserialize)]
        struct Wrapper {
            v: ValueRecord,
        }
        toml::from_str::<Wrapper>(&format!("v = {text}")).unwrap().v
    }

    #[test]
    fn plain_value_inherits_record_source() {
        let s = sources();
        let (got, prov) = s
            .resolve(
                "frame krampus XL",
                "reach_mm",
                Some("chart"),
                &value("470.0"),
            )
            .unwrap();
        assert_eq!(got, 470.0);
        assert_eq!(prov.owner, "frame krampus XL");
        assert_eq!(prov.field, "reach_mm");
        assert_eq!(
            prov.origin,
            FieldOrigin::Cited {
                sources: vec!["chart".into()],
                note: None,
            }
        );
    }

    #[test]
    fn plain_value_without_record_source_is_rejected() {
        let err = sources()
            .resolve("defaults", "upper_stack_mm", None, &value("6.0"))
            .unwrap_err();
        assert!(err.to_string().contains("record-level source"), "{err}");
    }

    #[test]
    fn inline_single_and_multiple_sources_resolve() {
        let s = sources();
        let (_, single) = s
            .resolve(
                "fork sid",
                "static_a2c_mm",
                Some("chart"),
                &value(r#"{ value = 514.5, source = "bench" }"#),
            )
            .unwrap();
        assert_eq!(
            single.origin,
            FieldOrigin::Cited {
                sources: vec!["bench".into()],
                note: None,
            }
        );

        let (_, multi) = s
            .resolve(
                "frame fenrir L",
                "reach_mm",
                Some("chart"),
                &value(r#"{ value = 426.2, sources = ["chart", "chip"], note = "rotated" }"#),
            )
            .unwrap();
        assert_eq!(
            multi.origin,
            FieldOrigin::Cited {
                sources: vec!["chart".into(), "chip".into()],
                note: Some("rotated".into()),
            }
        );
    }

    #[test]
    fn assumed_value_requires_note_and_forbids_source() {
        let s = sources();
        let (val, prov) = s
            .resolve(
                "defaults",
                "upper_stack_mm",
                None,
                &value(r#"{ value = 6.0, assumed = true, note = "typical cover" }"#),
            )
            .unwrap();
        assert_eq!(val, 6.0);
        assert_eq!(
            prov.origin,
            FieldOrigin::Assumed {
                note: "typical cover".into(),
            }
        );

        for bad in [
            r#"{ value = 6.0, assumed = true }"#,
            r#"{ value = 6.0, assumed = true, note = "   " }"#,
            r#"{ value = 6.0, assumed = true, source = "chart", note = "mixed" }"#,
            r#"{ value = 6.0, assumed = true, sources = ["chart"], note = "mixed" }"#,
        ] {
            assert!(
                s.resolve("defaults", "upper_stack_mm", None, &value(bad))
                    .is_err(),
                "expected error for {bad}"
            );
        }
    }

    #[test]
    fn invalid_inline_citations_and_unknown_sources_are_rejected() {
        let s = sources();
        for bad in [
            r#"{ value = 1.0 }"#,
            r#"{ value = 1.0, source = "nowhere" }"#,
            r#"{ value = 1.0, sources = [] }"#,
            r#"{ value = 1.0, sources = ["chart", "chart"] }"#,
            r#"{ value = 1.0, source = "chart", sources = ["bench"] }"#,
            r#"{ value = 1.0, source = "chart", note = "  " }"#,
        ] {
            assert!(
                s.resolve("part", "x", Some("chart"), &value(bad)).is_err(),
                "expected error for {bad}"
            );
        }
    }

    #[test]
    fn unknown_toml_fields_and_duplicate_source_ids_fail() {
        #[derive(Debug, Deserialize)]
        #[expect(
            dead_code,
            reason = "the test only checks that deserialization fails, so `v` is never read"
        )]
        struct Wrapper {
            v: ValueRecord,
        }
        assert!(
            toml::from_str::<Wrapper>(r#"v = { value = 1.0, source = "chart", extra = 2 }"#)
                .is_err()
        );

        let dup = || SourceRecord {
            id: "chart".into(),
            record: "docs/a.md".into(),
            note: "a".into(),
        };
        assert!(Sources::from_records(vec![dup(), dup()]).is_err());
    }
}
