use std::fs;
use std::path::Path;

use bikegeo_core::parts::{LowerBore, LowerCupStandard, Steerer};
use serde::Deserialize;

use crate::error::DataError;

#[derive(Clone, Debug, Deserialize)]
#[serde(deny_unknown_fields)]
pub(crate) struct LowerCupRecord {
    pub standard: String,
    pub stack_mm: f64,
    #[allow(dead_code)]
    pub provenance: String,
}

pub(crate) fn read_toml<T: for<'de> Deserialize<'de>>(path: &Path) -> Result<T, DataError> {
    let text = fs::read_to_string(path).map_err(|source| DataError::Io {
        path: path.to_path_buf(),
        source,
    })?;
    toml::from_str(&text).map_err(|source| DataError::Toml {
        path: path.to_path_buf(),
        source,
    })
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
        "EC34" => Ok(LowerCupStandard::Ec34),
        "EC44" => Ok(LowerCupStandard::Ec44),
        "ZS44" => Ok(LowerCupStandard::Zs44),
        "ZS56" => Ok(LowerCupStandard::Zs56),
        "IS42" => Ok(LowerCupStandard::Is42),
        "IS52" => Ok(LowerCupStandard::Is52),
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
