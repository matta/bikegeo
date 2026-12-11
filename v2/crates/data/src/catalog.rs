#![expect(
    missing_docs,
    clippy::missing_errors_doc,
    reason = "not yet documented"
)]

use std::collections::HashMap;
use std::path::Path;

use bike::{Deg, Mm, SagPct};
use bike::{
    Fork, ForkSpec, Frame, FrameChart, FrameSpec, LowerCup, LowerCupSpec, ReachDimension, Saddle,
    SaddleMeasurements, SaddleSpec, SeatTubeDimension, Seatpost, SeatpostSpec, Stem, StemSpec,
    check_cup_fits_bore,
};
use serde::Deserialize;

use crate::error::DataError;
use crate::parse::{
    LowerCupRecord, parse_cup_standard, parse_lower_bore, parse_steerer, read_toml,
};
use crate::sources::{AssumedInput, InputProvenance, Sources, ValueRecord};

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
    source: Option<String>,
    default_lower_cup: LowerCupRecord,
    geometry: FrameGeometryRecord,
}

#[derive(Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct FrameGeometryRecord {
    reach_mm: Option<ValueRecord>,
    effective_top_tube_mm: Option<ValueRecord>,
    stack_mm: ValueRecord,
    head_tube_angle_deg: ValueRecord,
    seat_tube_angle_deg: ValueRecord,
    head_tube_length_mm: ValueRecord,
    seat_tube_length_mm: Option<ValueRecord>,
    seat_tube_cc_mm: Option<ValueRecord>,
    seat_tube_top_offset_mm: Option<ValueRecord>,
    bb_drop_mm: ValueRecord,
    chainstay_mm: ValueRecord,
    max_post_insertion_mm: Option<ValueRecord>,
    min_frame_insertion_mm: Option<ValueRecord>,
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
        source: Option<String>,
        static_a2c_mm: ValueRecord,
        rake_mm: ValueRecord,
        steerer: String,
    },
    Suspension {
        id: String,
        name: String,
        source: Option<String>,
        static_a2c_mm: ValueRecord,
        rake_mm: ValueRecord,
        travel_mm: ValueRecord,
        sag_pct: f64,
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
        source: Option<String>,
        total_length_mm: ValueRecord,
        min_insertion_mm: ValueRecord,
        max_insertion_mm: ValueRecord,
        setback_mm: ValueRecord,
        rail_clamp_length_mm: ValueRecord,
    },
    Linkage {
        id: String,
        name: String,
        source: Option<String>,
        total_length_mm: ValueRecord,
        min_insertion_mm: ValueRecord,
        max_insertion_mm: ValueRecord,
        static_setback_mm: ValueRecord,
        rail_clamp_length_mm: ValueRecord,
        sag_along_shaft_mm: ValueRecord,
        sag_rearward_mm: ValueRecord,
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
    upper_stack_mm: ValueRecord,
    max_spacers_mm: f64,
    spacer_step_mm: f64,
    stem_clamp_height_mm: ValueRecord,
    wheel_radius_mm: ValueRecord,
    dynamic_rail_pitch_deg: f64,
}

#[derive(Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct SaddleRecord {
    id: String,
    name: String,
    source: Option<String>,
    rail_center_to_brp_mm: ValueRecord,
    rail_center_to_sit_bones_mm: ValueRecord,
    rail_to_brp_height_mm: ValueRecord,
    sit_bones_elevation_mm: ValueRecord,
    rail_length_mm: ValueRecord,
    nose_x_mm: ValueRecord,
    tail_x_mm: ValueRecord,
    level_rail_pitch_deg: ValueRecord,
}

#[derive(Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct StemGroupRecord {
    length_mm: f64,
    source: String,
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
    pub default_lower_cup: LowerCup,
    pub provenance: Vec<InputProvenance>,
}

#[derive(Clone, Debug)]
pub struct CatalogFork {
    pub id: String,
    pub name: String,
    pub fork: Fork,
    pub sag: Option<SagPct>,
    pub provenance: Vec<InputProvenance>,
}

#[derive(Clone, Debug)]
pub struct CatalogSeatpost {
    pub id: String,
    pub name: String,
    pub seatpost: Seatpost,
    pub provenance: Vec<InputProvenance>,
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
    pub defaults_provenance: Vec<InputProvenance>,
    pub saddle_id: String,
    pub saddle_name: String,
    pub saddle: Saddle,
    pub saddle_provenance: Vec<InputProvenance>,
    pub stems: Vec<Stem>,
}

struct ProvenanceCollector<'a> {
    sources: &'a Sources,
    owner: String,
    default_source: Option<&'a str>,
    entries: Vec<InputProvenance>,
}

impl<'a> ProvenanceCollector<'a> {
    fn new(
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

    fn mm(&mut self, field: &str, rec: &ValueRecord) -> Result<Mm, DataError> {
        let (val, prov) = self
            .sources
            .resolve(&self.owner, field, self.default_source, rec)?;
        self.entries.push(prov);
        Ok(Mm::try_new(val)?)
    }

    fn mm_without_default(&mut self, field: &str, rec: &ValueRecord) -> Result<Mm, DataError> {
        let (val, prov) = self.sources.resolve(&self.owner, field, None, rec)?;
        self.entries.push(prov);
        Ok(Mm::try_new(val)?)
    }

    fn opt_mm(&mut self, field: &str, rec: &Option<ValueRecord>) -> Result<Option<Mm>, DataError> {
        rec.as_ref().map(|r| self.mm(field, r)).transpose()
    }

    fn deg(&mut self, field: &str, rec: &ValueRecord) -> Result<Deg, DataError> {
        let (val, prov) = self
            .sources
            .resolve(&self.owner, field, self.default_source, rec)?;
        self.entries.push(prov);
        Ok(Deg::try_new(val)?)
    }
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
            let mut c = ProvenanceCollector::new(&sources, what.clone(), rec.source.as_deref())?;
            let lower_bore = parse_lower_bore(&rec.lower_bore)?;
            // Lower cup stack never inherits the frame's geometry-chart source,
            // because charts closed on a bare head tube state no physical cup stack.
            let default_lower_cup = LowerCup::from_spec(LowerCupSpec::new(
                parse_cup_standard(&rec.default_lower_cup.standard)?,
                c.mm_without_default(
                    "default_lower_cup.stack_mm",
                    &rec.default_lower_cup.stack_mm,
                )?,
            )?);
            check_cup_fits_bore(lower_bore, default_lower_cup.standard())?;
            let reach = match (
                c.opt_mm("reach_mm", &g.reach_mm)?,
                c.opt_mm("effective_top_tube_mm", &g.effective_top_tube_mm)?,
            ) {
                (Some(r), None) => ReachDimension::Reach(r),
                (None, Some(ett)) => ReachDimension::EffectiveTopTube(ett),
                _ => {
                    return Err(DataError::Schema(format!(
                        "{what} must specify exactly one of reach_mm or effective_top_tube_mm"
                    )));
                }
            };
            let (seat_tube, seat_tube_len) = match (
                c.opt_mm("seat_tube_length_mm", &g.seat_tube_length_mm)?,
                c.opt_mm("seat_tube_cc_mm", &g.seat_tube_cc_mm)?,
                c.opt_mm("seat_tube_top_offset_mm", &g.seat_tube_top_offset_mm)?,
            ) {
                (Some(stl), None, None) => (SeatTubeDimension::Length(stl), stl),
                (None, Some(cc), Some(off)) => (
                    SeatTubeDimension::CenterToCenter {
                        center_to_center: cc,
                        top_offset: off,
                    },
                    cc.checked_add(off)?,
                ),
                _ => {
                    return Err(DataError::Schema(format!(
                        "{what} must specify seat_tube_length_mm or (seat_tube_cc_mm + seat_tube_top_offset_mm)"
                    )));
                }
            };
            let min_post_insertion = c
                .opt_mm("min_frame_insertion_mm", &g.min_frame_insertion_mm)?
                .unwrap_or(Mm::ZERO);
            let max_post_insertion =
                match c.opt_mm("max_post_insertion_mm", &g.max_post_insertion_mm)? {
                    Some(max) => max,
                    None => seat_tube_len.checked_sub(Mm::from_const(20.0))?,
                };
            let frame = Frame::from_spec(FrameSpec::new(FrameChart {
                reach,
                stack: c.mm("stack_mm", &g.stack_mm)?,
                head_tube_angle: c.deg("head_tube_angle_deg", &g.head_tube_angle_deg)?,
                seat_tube_angle: c.deg("seat_tube_angle_deg", &g.seat_tube_angle_deg)?,
                head_tube_length: c.mm("head_tube_length_mm", &g.head_tube_length_mm)?,
                seat_tube,
                bb_drop: c.mm("bb_drop_mm", &g.bb_drop_mm)?,
                chainstay: c.mm("chainstay_mm", &g.chainstay_mm)?,
                lower_bore,
                min_post_insertion,
                max_post_insertion,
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
                        default_lower_cup,
                        provenance: c.entries,
                    },
                )
                .is_some()
            {
                return Err(DataError::Schema("duplicate frame+size entry".into()));
            }
        }

        let mut forks = HashMap::new();
        for rec in forks_file.forks {
            let (id, name, fork, sag, provenance) = match rec {
                ForkRecord::Rigid {
                    id,
                    name,
                    source,
                    static_a2c_mm,
                    rake_mm,
                    steerer,
                } => {
                    let mut c = ProvenanceCollector::new(
                        &sources,
                        format!("fork {id}"),
                        source.as_deref(),
                    )?;
                    let spec = ForkSpec::rigid(
                        c.mm("static_a2c_mm", &static_a2c_mm)?,
                        c.mm("rake_mm", &rake_mm)?,
                        parse_steerer(&steerer)?,
                    )?;
                    (id, name, Fork::from_spec(spec), None, c.entries)
                }
                ForkRecord::Suspension {
                    id,
                    name,
                    source,
                    static_a2c_mm,
                    rake_mm,
                    travel_mm,
                    sag_pct,
                    steerer,
                } => {
                    let mut c = ProvenanceCollector::new(
                        &sources,
                        format!("fork {id}"),
                        source.as_deref(),
                    )?;
                    let spec = ForkSpec::suspension(
                        c.mm("static_a2c_mm", &static_a2c_mm)?,
                        c.mm("rake_mm", &rake_mm)?,
                        c.mm("travel_mm", &travel_mm)?,
                        parse_steerer(&steerer)?,
                    )?;
                    (
                        id,
                        name,
                        Fork::from_spec(spec),
                        Some(SagPct::new(sag_pct)?),
                        c.entries,
                    )
                }
            };
            if forks
                .insert(
                    id.clone(),
                    CatalogFork {
                        id,
                        name,
                        fork,
                        sag,
                        provenance,
                    },
                )
                .is_some()
            {
                return Err(DataError::Schema("duplicate fork id".into()));
            }
        }

        let mut seatposts = HashMap::new();
        for rec in seatposts_file.seatposts {
            let (id, name, seatpost, provenance) = match rec {
                SeatpostRecord::Rigid {
                    id,
                    name,
                    source,
                    total_length_mm,
                    min_insertion_mm,
                    max_insertion_mm,
                    setback_mm,
                    rail_clamp_length_mm,
                } => {
                    let mut c = ProvenanceCollector::new(
                        &sources,
                        format!("seatpost {id}"),
                        source.as_deref(),
                    )?;
                    let post = SeatpostSpec::rigid(
                        c.mm("total_length_mm", &total_length_mm)?,
                        c.mm("min_insertion_mm", &min_insertion_mm)?,
                        c.mm("max_insertion_mm", &max_insertion_mm)?,
                        c.mm("setback_mm", &setback_mm)?,
                        c.mm("rail_clamp_length_mm", &rail_clamp_length_mm)?,
                    )?;
                    (id, name, Seatpost::from_spec(post), c.entries)
                }
                SeatpostRecord::Linkage {
                    id,
                    name,
                    source,
                    total_length_mm,
                    min_insertion_mm,
                    max_insertion_mm,
                    static_setback_mm,
                    rail_clamp_length_mm,
                    sag_along_shaft_mm,
                    sag_rearward_mm,
                } => {
                    let mut c = ProvenanceCollector::new(
                        &sources,
                        format!("seatpost {id}"),
                        source.as_deref(),
                    )?;
                    let post = SeatpostSpec::linkage(
                        c.mm("total_length_mm", &total_length_mm)?,
                        c.mm("min_insertion_mm", &min_insertion_mm)?,
                        c.mm("max_insertion_mm", &max_insertion_mm)?,
                        c.mm("static_setback_mm", &static_setback_mm)?,
                        c.mm("rail_clamp_length_mm", &rail_clamp_length_mm)?,
                        c.mm("sag_along_shaft_mm", &sag_along_shaft_mm)?,
                        c.mm("sag_rearward_mm", &sag_rearward_mm)?,
                    )?;
                    (id, name, Seatpost::from_spec(post), c.entries)
                }
            };
            if seatposts
                .insert(
                    id.clone(),
                    CatalogSeatpost {
                        id,
                        name,
                        seatpost,
                        provenance,
                    },
                )
                .is_some()
            {
                return Err(DataError::Schema("duplicate seatpost id".into()));
            }
        }

        let d = &cockpit_file.defaults;
        let mut defaults_c = ProvenanceCollector::new(&sources, "cockpit defaults".into(), None)?;
        let defaults = CockpitDefaults {
            upper_stack: defaults_c.mm("upper_stack_mm", &d.upper_stack_mm)?,
            max_spacers: Mm::try_new(d.max_spacers_mm)?,
            spacer_step: Mm::try_new(d.spacer_step_mm)?,
            stem_clamp_height: defaults_c.mm("stem_clamp_height_mm", &d.stem_clamp_height_mm)?,
            wheel_radius: defaults_c.mm("wheel_radius_mm", &d.wheel_radius_mm)?,
            dynamic_rail_pitch: Deg::try_new(d.dynamic_rail_pitch_deg)?,
        };

        let defaults_provenance = defaults_c.entries;

        let s = &cockpit_file.saddle;
        let mut saddle_c =
            ProvenanceCollector::new(&sources, format!("saddle {}", s.id), s.source.as_deref())?;
        let saddle = Saddle::from_spec(SaddleSpec::new(SaddleMeasurements {
            rail_center_to_brp: saddle_c.mm("rail_center_to_brp_mm", &s.rail_center_to_brp_mm)?,
            rail_center_to_sit_bones: saddle_c.mm(
                "rail_center_to_sit_bones_mm",
                &s.rail_center_to_sit_bones_mm,
            )?,
            rail_to_brp_height: saddle_c.mm("rail_to_brp_height_mm", &s.rail_to_brp_height_mm)?,
            sit_bones_elevation: saddle_c
                .mm("sit_bones_elevation_mm", &s.sit_bones_elevation_mm)?,
            rail_length: saddle_c.mm("rail_length_mm", &s.rail_length_mm)?,
            nose_x: saddle_c.mm("nose_x_mm", &s.nose_x_mm)?,
            tail_x: saddle_c.mm("tail_x_mm", &s.tail_x_mm)?,
            level_rail_pitch: saddle_c.deg("level_rail_pitch_deg", &s.level_rail_pitch_deg)?,
        })?);

        let saddle_provenance = saddle_c.entries;

        let mut stems = Vec::new();
        for group in &cockpit_file.stem_groups {
            sources.check_source(&format!("stem group {} mm", group.length_mm), &group.source)?;
            for &angle in &group.angles_deg {
                stems.push(Stem::from_spec(StemSpec::new(
                    defaults.stem_clamp_height,
                    Mm::try_new(group.length_mm)?,
                    Deg::try_new(angle)?,
                )?));
            }
        }

        Ok(Self {
            sources,
            frames,
            forks,
            seatposts,
            defaults,
            defaults_provenance,
            saddle_id: cockpit_file.saddle.id,
            saddle_name: cockpit_file.saddle.name,
            saddle,
            saddle_provenance,
            stems,
        })
    }

    pub fn frame(&self, id: &str, size: &str) -> Result<Frame, DataError> {
        self.frames
            .get(&(id.to_string(), size.to_string()))
            .map(|f| f.frame)
            .ok_or_else(|| DataError::Schema(format!("unknown frame {id} size {size}")))
    }

    pub fn frame_entry(&self, id: &str, size: &str) -> Result<&CatalogFrame, DataError> {
        self.frames
            .get(&(id.to_string(), size.to_string()))
            .ok_or_else(|| DataError::Schema(format!("unknown frame {id} size {size}")))
    }

    pub fn fork(&self, id: &str) -> Result<Fork, DataError> {
        self.forks
            .get(id)
            .map(|f| f.fork)
            .ok_or_else(|| DataError::Schema(format!("unknown fork {id}")))
    }

    pub fn fork_entry(&self, id: &str) -> Result<&CatalogFork, DataError> {
        self.forks
            .get(id)
            .ok_or_else(|| DataError::Schema(format!("unknown fork {id}")))
    }

    pub fn seatpost(&self, id: &str) -> Result<Seatpost, DataError> {
        self.seatposts
            .get(id)
            .map(|s| s.seatpost)
            .ok_or_else(|| DataError::Schema(format!("unknown seatpost {id}")))
    }

    /// Lists every unverified (`assumed = true`) physical dimension entering a
    /// candidate build, excluding policy/scenario settings and unused catalog items.
    pub fn build_assumptions(
        &self,
        frame_id: &str,
        size: &str,
        fork_id: &str,
        seatpost_id: &str,
    ) -> Result<Vec<AssumedInput>, DataError> {
        let frame_entry = self
            .frames
            .get(&(frame_id.to_string(), size.to_string()))
            .ok_or_else(|| DataError::Schema(format!("unknown frame {frame_id} size {size}")))?;
        let fork_entry = self
            .forks
            .get(fork_id)
            .ok_or_else(|| DataError::Schema(format!("unknown fork {fork_id}")))?;
        let seatpost_entry = self
            .seatposts
            .get(seatpost_id)
            .ok_or_else(|| DataError::Schema(format!("unknown seatpost {seatpost_id}")))?;

        let mut assumed = Vec::new();
        for group in [
            &frame_entry.provenance,
            &fork_entry.provenance,
            &seatpost_entry.provenance,
            &self.defaults_provenance,
            &self.saddle_provenance,
        ] {
            assumed.extend(group.iter().filter_map(InputProvenance::to_assumed));
        }
        Ok(assumed)
    }
}
