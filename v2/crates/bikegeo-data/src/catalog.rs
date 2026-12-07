use std::collections::HashMap;
use std::path::Path;

use bikegeo_core::parts::{
    Fork, ForkSpec, Frame, FrameChart, FrameSpec, LowerCupSpec, ReachDimension, Saddle,
    SaddleMeasurements, SaddleSpec, SeatTubeDimension, Seatpost, SeatpostSpec, Stem, StemSpec,
};
use bikegeo_core::provenance::Sourced;
use bikegeo_core::units::{Deg, Mm, SagPct};
use serde::Deserialize;

use crate::error::DataError;
use crate::parse::{
    LowerCupRecord, parse_cup_standard, parse_lower_bore, parse_steerer, read_toml,
};
use crate::sources::{ProvenanceRecord, SourcedRecord, Sources};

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
    reach_mm: Option<SourcedRecord>,
    effective_top_tube_mm: Option<SourcedRecord>,
    stack_mm: SourcedRecord,
    head_tube_angle_deg: SourcedRecord,
    seat_tube_angle_deg: SourcedRecord,
    head_tube_length_mm: SourcedRecord,
    seat_tube_length_mm: Option<SourcedRecord>,
    seat_tube_cc_mm: Option<SourcedRecord>,
    seat_tube_top_offset_mm: Option<SourcedRecord>,
    bb_drop_mm: SourcedRecord,
    chainstay_mm: SourcedRecord,
    max_post_insertion_mm: Option<SourcedRecord>,
    min_frame_insertion_mm: Option<SourcedRecord>,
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
        static_a2c_mm: SourcedRecord,
        rake_mm: SourcedRecord,
        steerer: String,
    },
    Suspension {
        id: String,
        name: String,
        static_a2c_mm: SourcedRecord,
        rake_mm: SourcedRecord,
        travel_mm: SourcedRecord,
        sag_pct: SourcedRecord,
        steerer: String,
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
        total_length_mm: SourcedRecord,
        min_insertion_mm: SourcedRecord,
        max_insertion_mm: SourcedRecord,
        setback_mm: SourcedRecord,
        rail_clamp_length_mm: SourcedRecord,
    },
    Linkage {
        id: String,
        name: String,
        total_length_mm: SourcedRecord,
        min_insertion_mm: SourcedRecord,
        max_insertion_mm: SourcedRecord,
        static_setback_mm: SourcedRecord,
        rail_clamp_length_mm: SourcedRecord,
        sag_along_shaft_mm: SourcedRecord,
        sag_rearward_mm: SourcedRecord,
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
    upper_stack_mm: SourcedRecord,
    max_spacers_mm: SourcedRecord,
    spacer_step_mm: SourcedRecord,
    stem_clamp_height_mm: SourcedRecord,
    wheel_radius_mm: SourcedRecord,
    dynamic_rail_pitch_deg: SourcedRecord,
}

#[derive(Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct SaddleRecord {
    id: String,
    name: String,
    rail_center_to_brp_mm: SourcedRecord,
    rail_center_to_sit_bones_mm: SourcedRecord,
    rail_to_brp_height_mm: SourcedRecord,
    sit_bones_elevation_mm: SourcedRecord,
    rail_length_mm: SourcedRecord,
    nose_x_mm: SourcedRecord,
    tail_x_mm: SourcedRecord,
    level_rail_pitch_deg: SourcedRecord,
}

#[derive(Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct StemGroupRecord {
    length_mm: f64,
    provenance: ProvenanceRecord,
    source: Option<String>,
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
    pub sources: Sources,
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
        let sources = Sources::load_file(&dir.join("sources.toml"))?;
        let frames_file: FramesFile = read_toml(&dir.join("frames.toml"))?;
        let forks_file: ForksFile = read_toml(&dir.join("forks.toml"))?;
        let seatposts_file: SeatpostsFile = read_toml(&dir.join("seatposts.toml"))?;
        let cockpit_file: CockpitFile = read_toml(&dir.join("cockpit.toml"))?;

        let mut frames = HashMap::new();
        for rec in frames_file.frames {
            let what = format!("frame {} {}", rec.id, rec.size);
            let g = &rec.geometry;
            let v = |field: &str, r: &SourcedRecord| sources.resolve(&format!("{what} {field}"), r);
            let opt = |field: &str, r: &Option<SourcedRecord>| {
                r.as_ref().map(|r| v(field, r)).transpose()
            };
            let mm = |field: &str, r: &SourcedRecord| -> Result<Sourced<Mm>, DataError> {
                Ok(v(field, r)?.try_map(Mm::try_new)?)
            };
            let deg = |field: &str, r: &SourcedRecord| -> Result<Sourced<Deg>, DataError> {
                Ok(v(field, r)?.try_map(Deg::try_new)?)
            };
            let default_lower_cup = LowerCupSpec::new(
                parse_cup_standard(&rec.default_lower_cup.standard)?,
                mm(
                    "default_lower_cup stack_mm",
                    &rec.default_lower_cup.stack_mm,
                )?,
            )?;
            let reach = match (
                opt("reach_mm", &g.reach_mm)?,
                opt("effective_top_tube_mm", &g.effective_top_tube_mm)?,
            ) {
                (Some(r), None) => ReachDimension::Reach(r.try_map(Mm::try_new)?),
                (None, Some(ett)) => ReachDimension::EffectiveTopTube(ett.try_map(Mm::try_new)?),
                _ => {
                    return Err(DataError::Schema(format!(
                        "{what} must specify exactly one of reach_mm or effective_top_tube_mm"
                    )));
                }
            };
            let seat_tube = match (
                opt("seat_tube_length_mm", &g.seat_tube_length_mm)?,
                opt("seat_tube_cc_mm", &g.seat_tube_cc_mm)?,
                opt("seat_tube_top_offset_mm", &g.seat_tube_top_offset_mm)?,
            ) {
                (Some(stl), None, None) => SeatTubeDimension::Length(stl.try_map(Mm::try_new)?),
                (None, Some(cc), Some(off)) => SeatTubeDimension::CenterToCenter {
                    center_to_center: cc.try_map(Mm::try_new)?,
                    top_offset: off.try_map(Mm::try_new)?,
                },
                _ => {
                    return Err(DataError::Schema(format!(
                        "{what} must specify seat_tube_length_mm or (seat_tube_cc_mm + seat_tube_top_offset_mm)"
                    )));
                }
            };
            let frame = Frame::from_spec(FrameSpec::new(FrameChart {
                reach,
                stack: mm("stack_mm", &g.stack_mm)?,
                head_tube_angle: deg("head_tube_angle_deg", &g.head_tube_angle_deg)?,
                seat_tube_angle: deg("seat_tube_angle_deg", &g.seat_tube_angle_deg)?,
                head_tube_length: mm("head_tube_length_mm", &g.head_tube_length_mm)?,
                seat_tube,
                bb_drop: mm("bb_drop_mm", &g.bb_drop_mm)?,
                chainstay: mm("chainstay_mm", &g.chainstay_mm)?,
                lower_bore: parse_lower_bore(&rec.lower_bore)?,
                default_lower_cup,
                max_post_insertion: opt("max_post_insertion_mm", &g.max_post_insertion_mm)?
                    .map(|s| s.try_map(Mm::try_new))
                    .transpose()?,
                min_frame_insertion: opt("min_frame_insertion_mm", &g.min_frame_insertion_mm)?
                    .map_or(Ok(Sourced::assumed(Mm::ZERO)), |s| s.try_map(Mm::try_new))?,
            })?);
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
                } => {
                    let mm = |field: &str, r: &SourcedRecord| -> Result<Sourced<Mm>, DataError> {
                        Ok(sources
                            .resolve(&format!("fork {id} {field}"), r)?
                            .try_map(Mm::try_new)?)
                    };
                    let spec = ForkSpec::rigid(
                        mm("static_a2c_mm", &static_a2c_mm)?,
                        mm("rake_mm", &rake_mm)?,
                        parse_steerer(&steerer)?,
                    )?;
                    (id, name, Fork::from_spec(spec))
                }
                ForkRecord::Suspension {
                    id,
                    name,
                    static_a2c_mm,
                    rake_mm,
                    travel_mm,
                    sag_pct,
                    steerer,
                } => {
                    let v = |field: &str, r: &SourcedRecord| {
                        sources.resolve(&format!("fork {id} {field}"), r)
                    };
                    let spec = ForkSpec::suspension(
                        v("static_a2c_mm", &static_a2c_mm)?.try_map(Mm::try_new)?,
                        v("rake_mm", &rake_mm)?.try_map(Mm::try_new)?,
                        v("travel_mm", &travel_mm)?.try_map(Mm::try_new)?,
                        v("sag_pct", &sag_pct)?.try_map(SagPct::new)?,
                        parse_steerer(&steerer)?,
                    )?;
                    (id, name, Fork::from_spec(spec))
                }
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
                } => {
                    let v = |field: &str, r: &SourcedRecord| -> Result<Sourced<Mm>, DataError> {
                        Ok(sources
                            .resolve(&format!("seatpost {id} {field}"), r)?
                            .try_map(Mm::try_new)?)
                    };
                    let post = SeatpostSpec::rigid(
                        v("total_length_mm", &total_length_mm)?,
                        v("min_insertion_mm", &min_insertion_mm)?,
                        v("max_insertion_mm", &max_insertion_mm)?,
                        v("setback_mm", &setback_mm)?,
                        v("rail_clamp_length_mm", &rail_clamp_length_mm)?,
                    )?;
                    (id, name, Seatpost::from_spec(post))
                }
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
                } => {
                    let v = |field: &str, r: &SourcedRecord| -> Result<Sourced<Mm>, DataError> {
                        Ok(sources
                            .resolve(&format!("seatpost {id} {field}"), r)?
                            .try_map(Mm::try_new)?)
                    };
                    let post = SeatpostSpec::linkage(
                        v("total_length_mm", &total_length_mm)?,
                        v("min_insertion_mm", &min_insertion_mm)?,
                        v("max_insertion_mm", &max_insertion_mm)?,
                        v("static_setback_mm", &static_setback_mm)?,
                        v("rail_clamp_length_mm", &rail_clamp_length_mm)?,
                        v("sag_along_shaft_mm", &sag_along_shaft_mm)?,
                        v("sag_rearward_mm", &sag_rearward_mm)?,
                    )?;
                    (id, name, Seatpost::from_spec(post))
                }
            };
            if seatposts
                .insert(id.clone(), CatalogSeatpost { id, name, seatpost })
                .is_some()
            {
                return Err(DataError::Schema("duplicate seatpost id".into()));
            }
        }

        let d = &cockpit_file.defaults;
        let v = |what: &str, r: &SourcedRecord| -> Result<f64, DataError> {
            Ok(sources.resolve(what, r)?.value)
        };
        let defaults = CockpitDefaults {
            upper_stack: Mm::try_new(v("defaults upper_stack_mm", &d.upper_stack_mm)?)?,
            max_spacers: Mm::try_new(v("defaults max_spacers_mm", &d.max_spacers_mm)?)?,
            spacer_step: Mm::try_new(v("defaults spacer_step_mm", &d.spacer_step_mm)?)?,
            stem_clamp_height: Mm::try_new(v(
                "defaults stem_clamp_height_mm",
                &d.stem_clamp_height_mm,
            )?)?,
            wheel_radius: Mm::try_new(v("defaults wheel_radius_mm", &d.wheel_radius_mm)?)?,
            dynamic_rail_pitch: Deg::try_new(v(
                "defaults dynamic_rail_pitch_deg",
                &d.dynamic_rail_pitch_deg,
            )?)?,
        };

        let s = &cockpit_file.saddle;
        let mm = |field: &str, r: &SourcedRecord| -> Result<Sourced<Mm>, DataError> {
            Ok(sources
                .resolve(&format!("saddle {} {field}", s.id), r)?
                .try_map(Mm::try_new)?)
        };
        let saddle = Saddle::from_spec(SaddleSpec::new(SaddleMeasurements {
            rail_center_to_brp: mm("rail_center_to_brp_mm", &s.rail_center_to_brp_mm)?,
            rail_center_to_sit_bones: mm(
                "rail_center_to_sit_bones_mm",
                &s.rail_center_to_sit_bones_mm,
            )?,
            rail_to_brp_height: mm("rail_to_brp_height_mm", &s.rail_to_brp_height_mm)?,
            sit_bones_elevation: mm("sit_bones_elevation_mm", &s.sit_bones_elevation_mm)?,
            rail_length: mm("rail_length_mm", &s.rail_length_mm)?,
            nose_x: mm("nose_x_mm", &s.nose_x_mm)?,
            tail_x: mm("tail_x_mm", &s.tail_x_mm)?,
            level_rail_pitch: sources
                .resolve(
                    &format!("saddle {} level_rail_pitch_deg", s.id),
                    &s.level_rail_pitch_deg,
                )?
                .try_map(Deg::try_new)?,
        })?);

        let clamp_height = sources
            .resolve("defaults stem_clamp_height_mm", &d.stem_clamp_height_mm)?
            .try_map(Mm::try_new)?;
        let mut stems = Vec::new();
        for group in &cockpit_file.stem_groups {
            let source = sources.check(
                &format!("stem group {} mm", group.length_mm),
                group.provenance,
                group.source.as_deref(),
            )?;
            let provenance = group.provenance.into();
            for &angle in &group.angles_deg {
                stems.push(Stem::from_spec(StemSpec::new(
                    clamp_height,
                    Sourced::new(Mm::try_new(group.length_mm)?, provenance, source),
                    Sourced::new(Deg::try_new(angle)?, provenance, source),
                )?));
            }
        }

        Ok(Self {
            sources,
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
