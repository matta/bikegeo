use std::collections::HashMap;
use std::path::Path;

use bikegeo_core::parts::{
    Fork, Frame, FrameDimensions, LowerCup, Saddle, SaddleDimensions, Seatpost, Stem,
};
use bikegeo_core::units::{Deg, Mm, SagPct};
use serde::Deserialize;

use crate::error::DataError;
use crate::parse::{
    LowerCupRecord, parse_cup_standard, parse_lower_bore, parse_steerer, read_toml,
};

#[derive(Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct FramesFile {
    frames: Vec<FrameRecord>,
}

#[derive(Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct FrameRecord {
    id: String,
    manufacturer: String,
    model: String,
    year: u16,
    size: String,
    lower_bore: String,
    default_lower_cup: LowerCupRecord,
    geometry: FrameGeometryRecord,
}

#[derive(Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct FrameGeometryRecord {
    reach_mm: Option<f64>,
    effective_top_tube_mm: Option<f64>,
    stack_mm: f64,
    head_tube_angle_deg: f64,
    seat_tube_angle_deg: f64,
    head_tube_length_mm: f64,
    seat_tube_length_mm: Option<f64>,
    seat_tube_cc_mm: Option<f64>,
    seat_tube_top_offset_mm: Option<f64>,
    bb_drop_mm: f64,
    chainstay_mm: f64,
    max_post_insertion_mm: Option<f64>,
    min_frame_insertion_mm: Option<f64>,
    #[allow(dead_code)]
    provenance: String,
}

#[derive(Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct ForksFile {
    forks: Vec<ForkRecord>,
}

#[derive(Debug, Deserialize)]
#[serde(tag = "kind", rename_all = "snake_case", deny_unknown_fields)]
enum ForkRecord {
    Rigid {
        id: String,
        name: String,
        static_a2c_mm: f64,
        rake_mm: f64,
        steerer: String,
        #[allow(dead_code)]
        provenance: String,
    },
    Suspension {
        id: String,
        name: String,
        static_a2c_mm: f64,
        rake_mm: f64,
        travel_mm: f64,
        sag_pct: f64,
        steerer: String,
        #[allow(dead_code)]
        provenance: String,
    },
}

#[derive(Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct SeatpostsFile {
    seatposts: Vec<SeatpostRecord>,
}

#[derive(Debug, Deserialize)]
#[serde(tag = "kind", rename_all = "snake_case", deny_unknown_fields)]
enum SeatpostRecord {
    Rigid {
        id: String,
        name: String,
        total_length_mm: f64,
        min_insertion_mm: f64,
        max_insertion_mm: f64,
        setback_mm: f64,
        rail_clamp_length_mm: f64,
        #[allow(dead_code)]
        provenance: String,
    },
    Linkage {
        id: String,
        name: String,
        total_length_mm: f64,
        min_insertion_mm: f64,
        max_insertion_mm: f64,
        static_setback_mm: f64,
        rail_clamp_length_mm: f64,
        sag_along_shaft_mm: f64,
        sag_rearward_mm: f64,
        #[allow(dead_code)]
        provenance: String,
    },
}

#[derive(Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct CockpitFile {
    defaults: CockpitDefaultsRecord,
    saddle: SaddleRecord,
    stem_groups: Vec<StemGroupRecord>,
}

#[derive(Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct CockpitDefaultsRecord {
    upper_stack_mm: f64,
    max_spacers_mm: f64,
    spacer_step_mm: f64,
    stem_clamp_height_mm: f64,
    wheel_radius_mm: f64,
    dynamic_rail_pitch_deg: f64,
    #[allow(dead_code)]
    provenance: String,
}

#[derive(Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct SaddleRecord {
    id: String,
    name: String,
    rail_center_to_brp_mm: f64,
    rail_center_to_sit_bones_mm: f64,
    rail_to_brp_height_mm: f64,
    sit_bones_elevation_mm: f64,
    rail_length_mm: f64,
    nose_x_mm: f64,
    tail_x_mm: f64,
    level_rail_pitch_deg: f64,
    #[allow(dead_code)]
    provenance: String,
}

#[derive(Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct StemGroupRecord {
    length_mm: f64,
    angles_deg: Vec<f64>,
}

#[derive(Clone, Debug)]
pub struct CatalogFrame {
    pub id: String,
    pub manufacturer: String,
    pub model: String,
    pub year: u16,
    pub size: String,
    pub frame: Frame,
}

#[derive(Clone, Debug)]
pub struct CatalogFork {
    pub id: String,
    pub name: String,
    pub fork: Fork,
}

#[derive(Clone, Debug)]
pub struct CatalogSeatpost {
    pub id: String,
    pub name: String,
    pub seatpost: Seatpost,
}

#[derive(Copy, Clone, Debug)]
pub struct CockpitDefaults {
    pub upper_stack: Mm,
    pub max_spacers: Mm,
    pub spacer_step: Mm,
    pub stem_clamp_height: Mm,
    pub wheel_radius: Mm,
    pub dynamic_rail_pitch: Deg,
}

#[derive(Clone, Debug)]
pub struct Catalog {
    pub frames: HashMap<(String, String), CatalogFrame>,
    pub forks: HashMap<String, CatalogFork>,
    pub seatposts: HashMap<String, CatalogSeatpost>,
    pub defaults: CockpitDefaults,
    pub saddle_id: String,
    pub saddle_name: String,
    pub saddle: Saddle,
    pub stems: Vec<Stem>,
}

impl Catalog {
    pub fn load_dir(dir: &Path) -> Result<Self, DataError> {
        let frames_file: FramesFile = read_toml(&dir.join("frames.toml"))?;
        let forks_file: ForksFile = read_toml(&dir.join("forks.toml"))?;
        let seatposts_file: SeatpostsFile = read_toml(&dir.join("seatposts.toml"))?;
        let cockpit_file: CockpitFile = read_toml(&dir.join("cockpit.toml"))?;

        let mut frames = HashMap::new();
        for rec in frames_file.frames {
            let lower_bore = parse_lower_bore(&rec.lower_bore)?;
            let default_lower_cup = LowerCup::new(
                parse_cup_standard(&rec.default_lower_cup.standard)?,
                Mm(rec.default_lower_cup.stack_mm),
            )?;
            let reach = match (rec.geometry.reach_mm, rec.geometry.effective_top_tube_mm) {
                (Some(r), None) => Mm(r),
                (None, Some(ett)) => FrameDimensions::reach_from_effective_top_tube(
                    Mm(ett),
                    Mm(rec.geometry.stack_mm),
                    Deg(rec.geometry.seat_tube_angle_deg),
                ),
                _ => {
                    return Err(DataError::Schema(format!(
                        "frame {} {} must specify exactly one of reach_mm or effective_top_tube_mm",
                        rec.id, rec.size
                    )));
                }
            };
            let seat_tube_length = match (
                rec.geometry.seat_tube_length_mm,
                rec.geometry.seat_tube_cc_mm,
                rec.geometry.seat_tube_top_offset_mm,
            ) {
                (Some(stl), None, None) => Mm(stl),
                (None, Some(cc), Some(off)) => Mm(cc + off),
                _ => {
                    return Err(DataError::Schema(format!(
                        "frame {} {} must specify seat_tube_length_mm or (seat_tube_cc_mm + seat_tube_top_offset_mm)",
                        rec.id, rec.size
                    )));
                }
            };
            let frame = Frame::new(FrameDimensions {
                reach,
                stack: Mm(rec.geometry.stack_mm),
                head_tube_angle: Deg(rec.geometry.head_tube_angle_deg),
                seat_tube_angle: Deg(rec.geometry.seat_tube_angle_deg),
                head_tube_length: Mm(rec.geometry.head_tube_length_mm),
                seat_tube_length,
                bb_drop: Mm(rec.geometry.bb_drop_mm),
                chainstay: Mm(rec.geometry.chainstay_mm),
                lower_bore,
                default_lower_cup,
                max_post_insertion: rec.geometry.max_post_insertion_mm.map(Mm),
                min_frame_insertion: Mm(rec.geometry.min_frame_insertion_mm.unwrap_or(0.0)),
            })?;
            let key = (rec.id.clone(), rec.size.clone());
            if frames
                .insert(
                    key,
                    CatalogFrame {
                        id: rec.id,
                        manufacturer: rec.manufacturer,
                        model: rec.model,
                        year: rec.year,
                        size: rec.size,
                        frame,
                    },
                )
                .is_some()
            {
                return Err(DataError::Schema("duplicate frame+size entry".into()));
            }
        }

        let mut forks = HashMap::new();
        for rec in forks_file.forks {
            let (id, name, fork) = match rec {
                ForkRecord::Rigid {
                    id,
                    name,
                    static_a2c_mm,
                    rake_mm,
                    steerer,
                    ..
                } => (
                    id,
                    name,
                    Fork::rigid(Mm(static_a2c_mm), Mm(rake_mm), parse_steerer(&steerer)?)?,
                ),
                ForkRecord::Suspension {
                    id,
                    name,
                    static_a2c_mm,
                    rake_mm,
                    travel_mm,
                    sag_pct,
                    steerer,
                    ..
                } => (
                    id,
                    name,
                    Fork::suspension(
                        Mm(static_a2c_mm),
                        Mm(rake_mm),
                        Mm(travel_mm),
                        SagPct::new(sag_pct)?,
                        parse_steerer(&steerer)?,
                    )?,
                ),
            };
            if forks
                .insert(id.clone(), CatalogFork { id, name, fork })
                .is_some()
            {
                return Err(DataError::Schema("duplicate fork id".into()));
            }
        }

        let mut seatposts = HashMap::new();
        for rec in seatposts_file.seatposts {
            let (id, name, seatpost) = match rec {
                SeatpostRecord::Rigid {
                    id,
                    name,
                    total_length_mm,
                    min_insertion_mm,
                    max_insertion_mm,
                    setback_mm,
                    rail_clamp_length_mm,
                    ..
                } => (
                    id,
                    name,
                    Seatpost::rigid(
                        Mm(total_length_mm),
                        Mm(min_insertion_mm),
                        Mm(max_insertion_mm),
                        Mm(setback_mm),
                        Mm(rail_clamp_length_mm),
                    )?,
                ),
                SeatpostRecord::Linkage {
                    id,
                    name,
                    total_length_mm,
                    min_insertion_mm,
                    max_insertion_mm,
                    static_setback_mm,
                    rail_clamp_length_mm,
                    sag_along_shaft_mm,
                    sag_rearward_mm,
                    ..
                } => (
                    id,
                    name,
                    Seatpost::linkage(
                        Mm(total_length_mm),
                        Mm(min_insertion_mm),
                        Mm(max_insertion_mm),
                        Mm(static_setback_mm),
                        Mm(rail_clamp_length_mm),
                        Mm(sag_along_shaft_mm),
                        Mm(sag_rearward_mm),
                    )?,
                ),
            };
            if seatposts
                .insert(
                    id.clone(),
                    CatalogSeatpost {
                        id,
                        name,
                        seatpost,
                    },
                )
                .is_some()
            {
                return Err(DataError::Schema("duplicate seatpost id".into()));
            }
        }

        let defaults = CockpitDefaults {
            upper_stack: Mm(cockpit_file.defaults.upper_stack_mm),
            max_spacers: Mm(cockpit_file.defaults.max_spacers_mm),
            spacer_step: Mm(cockpit_file.defaults.spacer_step_mm),
            stem_clamp_height: Mm(cockpit_file.defaults.stem_clamp_height_mm),
            wheel_radius: Mm(cockpit_file.defaults.wheel_radius_mm),
            dynamic_rail_pitch: Deg(cockpit_file.defaults.dynamic_rail_pitch_deg),
        };

        let saddle = Saddle::new(SaddleDimensions {
            rail_center_to_brp: Mm(cockpit_file.saddle.rail_center_to_brp_mm),
            rail_center_to_sit_bones: Mm(cockpit_file.saddle.rail_center_to_sit_bones_mm),
            rail_to_brp_height: Mm(cockpit_file.saddle.rail_to_brp_height_mm),
            sit_bones_elevation: Mm(cockpit_file.saddle.sit_bones_elevation_mm),
            rail_length: Mm(cockpit_file.saddle.rail_length_mm),
            nose_x: Mm(cockpit_file.saddle.nose_x_mm),
            tail_x: Mm(cockpit_file.saddle.tail_x_mm),
            level_rail_pitch: Deg(cockpit_file.saddle.level_rail_pitch_deg),
        })?;

        let mut stems = Vec::new();
        for group in cockpit_file.stem_groups {
            for angle in group.angles_deg {
                stems.push(Stem::new(
                    defaults.stem_clamp_height,
                    Mm(group.length_mm),
                    Deg(angle),
                )?);
            }
        }

        Ok(Self {
            frames,
            forks,
            seatposts,
            defaults,
            saddle_id: cockpit_file.saddle.id,
            saddle_name: cockpit_file.saddle.name,
            saddle,
            stems,
        })
    }

    pub fn frame(&self, id: &str, size: &str) -> Result<Frame, DataError> {
        self.frames
            .get(&(id.to_string(), size.to_string()))
            .map(|f| f.frame)
            .ok_or_else(|| DataError::Schema(format!("unknown frame {id} size {size}")))
    }

    pub fn fork(&self, id: &str) -> Result<Fork, DataError> {
        self.forks
            .get(id)
            .map(|f| f.fork)
            .ok_or_else(|| DataError::Schema(format!("unknown fork {id}")))
    }

    pub fn seatpost(&self, id: &str) -> Result<Seatpost, DataError> {
        self.seatposts
            .get(id)
            .map(|s| s.seatpost)
            .ok_or_else(|| DataError::Schema(format!("unknown seatpost {id}")))
    }
}
