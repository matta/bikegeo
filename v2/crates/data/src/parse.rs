use std::collections::HashMap;
use std::fmt;
use std::fs;
use std::path::Path;

use bike::{LowerBore, LowerCupStandard, Steerer};
use serde::{Deserialize, Serialize};

use crate::error::DataError;

#[derive(Clone, Debug)]
pub(crate) struct Registry<T> {
    items: Vec<T>,
    by_id: HashMap<String, usize>,
}

impl<T> Default for Registry<T> {
    fn default() -> Self {
        Self::new()
    }
}

impl<T> Registry<T> {
    pub(crate) fn new() -> Self {
        Self {
            items: Vec::new(),
            by_id: HashMap::new(),
        }
    }

    pub(crate) fn insert(&mut self, kind: &str, id: String, item: T) -> Result<(), DataError> {
        let index = self.items.len();
        if self.by_id.contains_key(&id) {
            return Err(DataError::Schema(format!("duplicate {kind} id {id:?}")));
        }
        self.by_id.insert(id, index);
        self.items.push(item);
        Ok(())
    }

    pub(crate) fn get(&self, id: &str) -> Option<&T> {
        self.by_id.get(id).map(|&index| &self.items[index])
    }

    pub(crate) fn require(&self, kind: &str, id: &str) -> Result<&T, DataError> {
        self.get(id)
            .ok_or_else(|| DataError::Schema(format!("unknown {kind} {id:?}")))
    }

    pub(crate) fn contains(&self, id: &str) -> bool {
        self.by_id.contains_key(id)
    }

    pub(crate) fn as_slice(&self) -> &[T] {
        &self.items
    }

    pub(crate) fn len(&self) -> usize {
        self.items.len()
    }

    pub(crate) fn is_empty(&self) -> bool {
        self.items.is_empty()
    }
}

/// Whether a catalog part represents a specific commercial product or a generic stand-in.
#[derive(Copy, Clone, Debug, PartialEq, Eq, PartialOrd, Ord, Hash, Deserialize, Serialize)]
#[serde(rename_all = "snake_case")]
pub enum MakerKind {
    /// A specific commercial product with brand and model metadata.
    Product,
    /// A generic stand-in representing a class of parts rather than one product.
    Generic,
}

/// Product or generic origin metadata recorded on every catalog part.
#[derive(Clone, Debug, PartialEq, Eq, PartialOrd, Ord, Hash, Deserialize, Serialize)]
#[serde(tag = "kind", rename_all = "snake_case", deny_unknown_fields)]
pub enum Maker {
    /// A commercial product identified by brand, model, and optional model year.
    Product {
        /// Manufacturer or brand name.
        brand: String,
        /// Model or variant name.
        model: String,
        /// Optional model year.
        year: Option<u16>,
    },
    /// A generic stand-in part.
    Generic,
}

impl Maker {
    /// Classifies this maker as [`MakerKind::Product`] or [`MakerKind::Generic`].
    #[must_use]
    pub const fn kind(&self) -> MakerKind {
        match self {
            Self::Product { .. } => MakerKind::Product,
            Self::Generic => MakerKind::Generic,
        }
    }

    /// Trims product metadata and rejects blank brand or model strings.
    pub(crate) fn validated(self, what: &str) -> Result<Self, DataError> {
        match self {
            Self::Product { brand, model, year } => {
                let brand = non_empty_trimmed(what, "maker.brand", &brand)?;
                let model = non_empty_trimmed(what, "maker.model", &model)?;
                Ok(Self::Product { brand, model, year })
            }
            Self::Generic => Ok(Self::Generic),
        }
    }
}

impl fmt::Display for Maker {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            Self::Product {
                brand,
                model,
                year: Some(year),
            } => write!(f, "{brand} {model} ({year})"),
            Self::Product {
                brand,
                model,
                year: None,
            } => write!(f, "{brand} {model}"),
            Self::Generic => write!(f, "Generic"),
        }
    }
}

pub(crate) fn read_toml<T: for<'de> Deserialize<'de>>(path: &Path) -> Result<T, DataError> {
    let text = fs::read_to_string(path).map_err(|source| DataError::Io {
        path: path.to_path_buf(),
        source,
    })?;
    parse_toml_str(&text, path)
}

pub(crate) fn parse_toml_str<T: for<'de> Deserialize<'de>>(
    text: &str,
    path: &Path,
) -> Result<T, DataError> {
    toml::from_str(text).map_err(|source| DataError::Toml {
        path: path.to_path_buf(),
        source,
    })
}

pub(crate) fn non_empty_trimmed(what: &str, field: &str, raw: &str) -> Result<String, DataError> {
    let trimmed = raw.trim();
    if trimmed.is_empty() {
        return Err(DataError::Schema(format!(
            "{what}: {field} cannot be empty"
        )));
    }
    Ok(trimmed.to_owned())
}

pub(crate) fn optional_note(what: &str, raw: Option<String>) -> Result<Option<String>, DataError> {
    raw.map(|text| non_empty_trimmed(what, "note", &text))
        .transpose()
}

pub(crate) fn parse_lower_bore(raw: &str) -> Result<LowerBore, DataError> {
    match raw {
        "34_pressed" => Ok(LowerBore::Pressed34),
        "44_pressed" => Ok(LowerBore::Pressed44),
        "56_pressed" => Ok(LowerBore::Pressed56),
        "42_integrated" => Ok(LowerBore::Integrated42),
        "52_integrated" => Ok(LowerBore::Integrated52),
        _ => Err(DataError::Schema(format!("unknown lower_bore {raw:?}"))),
    }
}

pub(crate) fn parse_cup_standard(raw: &str) -> Result<LowerCupStandard, DataError> {
    match raw {
        "ec34" => Ok(LowerCupStandard::Ec34),
        "ec44" => Ok(LowerCupStandard::Ec44),
        "zs44" => Ok(LowerCupStandard::Zs44),
        "zs56" => Ok(LowerCupStandard::Zs56),
        "is42" => Ok(LowerCupStandard::Is42),
        "is52" => Ok(LowerCupStandard::Is52),
        _ => Err(DataError::Schema(format!(
            "unknown lower cup standard {raw:?}"
        ))),
    }
}

pub(crate) fn parse_steerer(raw: &str) -> Result<Steerer, DataError> {
    match raw {
        "straight_118" => Ok(Steerer::Straight118),
        "tapered" => Ok(Steerer::Tapered),
        _ => Err(DataError::Schema(format!("unknown steerer {raw:?}"))),
    }
}
