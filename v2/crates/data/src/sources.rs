//! Source records cited by data values, and out-of-band input provenance resolution.
//!
//! Each physical input field in `v2/data/*.toml` is either:
//! - a plain number (`reach_mm = 470.0`), inheriting its enclosing record's
//!   `source` in `sources.toml`; or
//! - an inline table overriding its provenance with `source = "..."`,
//!   `sources = ["...", ...]`, or `assumed = true` plus a required `note`.
//!
//! `data` resolves each field into a plain number for `bike`
//! alongside an out-of-band [`InputProvenance`] record for auditing.
//!
//! Cited-without-source, assumed-with-source, and missing source IDs fail closed
//! at load time; any physical fact or caveat that matters to a reader belongs in
//! a `note` field rather than a TOML `#` comment.

use std::collections::HashSet;
use std::path::Path;

use bike::{Deg, Mm};
use serde::Deserialize;

use crate::error::DataError;
use crate::parse::{Registry, non_empty_trimmed, optional_note, read_toml};

#[derive(Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct SourcesFile {
    sources: Vec<SourceRecord>,
}

/// One cited source: the repository record holding its full citation and any derivation.
#[derive(Clone, Debug, Deserialize, PartialEq, Eq)]
#[serde(deny_unknown_fields)]
pub struct SourceRecord {
    /// Short identifier referenced by `source` or `sources` fields in TOML data files.
    pub id: String,
    /// Repository path (optionally with an anchor) to the Markdown or data record.
    pub record: String,
    /// Concise summary of what this source establishes.
    pub note: String,
}

/// All source records from `sources.toml`, indexed by source ID.
#[derive(Clone, Debug)]
pub struct Sources {
    registry: Registry<SourceRecord>,
}

impl Sources {
    /// Loads and validates `sources.toml` from `path`.
    ///
    /// # Errors
    ///
    /// Fails if `path` cannot be read or parsed, contains blank fields, or defines
    /// duplicate source identifiers.
    pub fn load_file(path: &Path) -> Result<Self, DataError> {
        let file: SourcesFile = read_toml(path)?;
        Self::from_records(file.sources)
    }

    pub(crate) fn from_records(records: Vec<SourceRecord>) -> Result<Self, DataError> {
        let mut registry = Registry::new();
        for rec in records {
            let id = non_empty_trimmed("sources.toml", "id", &rec.id)?;
            let record = non_empty_trimmed(&format!("source {id:?}"), "record", &rec.record)?;
            let note = non_empty_trimmed(&format!("source {id:?}"), "note", &rec.note)?;
            registry.insert("source", id.clone(), SourceRecord { id, record, note })?;
        }
        Ok(Self { registry })
    }

    /// Looks up a source record by its string ID.
    #[must_use]
    pub fn get(&self, id: &str) -> Option<&SourceRecord> {
        self.registry.get(id)
    }

    /// All loaded source records in declaration order.
    #[must_use]
    pub fn records(&self) -> &[SourceRecord] {
        self.registry.as_slice()
    }

    /// Checks that `id` names a source in `sources.toml`.
    pub(crate) fn check_source(&self, what: &str, id: &str) -> Result<(), DataError> {
        if self.registry.contains(id) {
            Ok(())
        } else {
            Err(DataError::Schema(format!("{what}: unknown source {id:?}")))
        }
    }

    /// Resolves one TOML physical value into its finite number and out-of-band provenance.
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
                if !value.is_finite() {
                    return Err(DataError::Schema(format!(
                        "{what}: value must be finite, got {value}"
                    )));
                }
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
                if !d.value.is_finite() {
                    return Err(DataError::Schema(format!(
                        "{what}: value must be finite, got {}",
                        d.value
                    )));
                }
                let note = optional_note(&what, d.note.clone())?;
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
        /// Source IDs from `sources.toml` backing this value.
        sources: Vec<String>,
        /// Optional context or derivation note for this field.
        note: Option<String>,
    },
    /// An unverified physical estimate or placeholder, with its required explanation.
    Assumed {
        /// Explanation of why the value is assumed and what it represents.
        note: String,
    },
}

/// Out-of-band provenance entry for one physical input parameter.
#[derive(Clone, Debug, PartialEq)]
pub struct InputProvenance {
    /// Enclosing catalog item or survey identifier (for example, `"frame surly-krampus XL"`).
    pub owner: String,
    /// TOML field name or dotted sub-field path within the owner.
    pub field: String,
    /// Resolved numeric value in the field's declared unit.
    pub value: f64,
    /// Whether the number is cited from `sources.toml` or flagged as an assumption.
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
    /// Enclosing catalog item or survey identifier.
    pub owner: String,
    /// TOML field name or dotted sub-field path within the owner.
    pub field: String,
    /// Assumed numeric value in the field's declared unit.
    pub value: f64,
    /// Explanation recorded on the `assumed = true` TOML value.
    pub note: String,
}

/// A physical numeric value as written in the TOML data files.
#[derive(Clone, Debug, Deserialize)]
#[serde(untagged)]
pub(crate) enum ValueRecord {
    Plain(f64),
    Detailed(Box<DetailedValueRecord>),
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

/// Two-dimensional coordinate or vector table (`{ x_mm, y_mm }`) with leaf provenance.
#[derive(Clone, Debug, Deserialize)]
#[serde(deny_unknown_fields)]
pub(crate) struct Vector2dRecord {
    pub x_mm: ValueRecord,
    pub y_mm: ValueRecord,
}

pub(crate) struct ProvenanceCollector<'a> {
    sources: &'a Sources,
    owner: String,
    default_source: Option<&'a str>,
    entries: Vec<InputProvenance>,
}

impl<'a> ProvenanceCollector<'a> {
    pub(crate) fn new(
        sources: &'a Sources,
        owner: String,
        default_source: Option<&'a str>,
    ) -> Result<Self, DataError> {
        if let Some(src) = default_source {
            sources.check_source(&owner, src)?;
        }
        Ok(Self {
            sources,
            owner,
            default_source,
            entries: Vec::new(),
        })
    }

    pub(crate) fn raw_f64(&mut self, field: &str, rec: &ValueRecord) -> Result<f64, DataError> {
        self.raw_f64_with_default(field, self.default_source, rec)
    }

    pub(crate) fn raw_f64_with_default(
        &mut self,
        field: &str,
        override_default: Option<&str>,
        rec: &ValueRecord,
    ) -> Result<f64, DataError> {
        let (val, prov) = self
            .sources
            .resolve(&self.owner, field, override_default, rec)?;
        self.entries.push(prov);
        Ok(val)
    }

    pub(crate) fn mm(&mut self, field: &str, rec: &ValueRecord) -> Result<Mm, DataError> {
        Ok(Mm::try_new(self.raw_f64(field, rec)?)?)
    }

    pub(crate) fn mm_with_default(
        &mut self,
        field: &str,
        override_default: Option<&str>,
        rec: &ValueRecord,
    ) -> Result<Mm, DataError> {
        Ok(Mm::try_new(self.raw_f64_with_default(
            field,
            override_default,
            rec,
        )?)?)
    }

    pub(crate) fn non_negative_mm(
        &mut self,
        field: &str,
        rec: &ValueRecord,
    ) -> Result<Mm, DataError> {
        let value = self.mm(field, rec)?;
        if value < Mm::ZERO {
            return Err(DataError::Schema(format!(
                "{} {field}: must be non-negative, got {value}",
                self.owner
            )));
        }
        Ok(value)
    }

    pub(crate) fn opt_mm(
        &mut self,
        field: &str,
        rec: &Option<ValueRecord>,
    ) -> Result<Option<Mm>, DataError> {
        rec.as_ref().map(|r| self.mm(field, r)).transpose()
    }

    pub(crate) fn deg(&mut self, field: &str, rec: &ValueRecord) -> Result<Deg, DataError> {
        Ok(Deg::try_new(self.raw_f64(field, rec)?)?)
    }

    pub(crate) fn deg_with_default(
        &mut self,
        field: &str,
        override_default: Option<&str>,
        rec: &ValueRecord,
    ) -> Result<Deg, DataError> {
        Ok(Deg::try_new(self.raw_f64_with_default(
            field,
            override_default,
            rec,
        )?)?)
    }

    pub(crate) fn into_entries(self) -> Vec<InputProvenance> {
        self.entries
    }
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
                "axle_to_crown_mm",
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
            "nan",
            "inf",
            r#"{ value = nan, assumed = true, note = "not finite" }"#,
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

        let blank_id = SourceRecord {
            id: "   ".into(),
            record: "docs/a.md".into(),
            note: "a".into(),
        };
        assert!(Sources::from_records(vec![blank_id]).is_err());
    }
}
