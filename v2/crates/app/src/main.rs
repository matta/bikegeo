//! Command-line driver that loads the v2 catalog and rider fit, evaluates the
//! comparison builds as JSON, and renders their SVG figures.

use std::path::{Path, PathBuf};

use analysis::{FIT_OVAL_TOLERANCE, GripOval};
use bike::{
    BikeError, BikeLoad, BikeParts, BottomBracketSpec, BrpArcReach, BrpParallelogram, CockpitReach,
    Deg, FeatureKind, FitEnvelopeOverlay, FitGoals, FitOutcome, FitSetup, FitTarget, ForkReference,
    FrameEnvelope, FrameSpec, HandlebarSpec, Heading, LoadState, LowerCupSpec, Mm, Point,
    SaddleSpec, SagCurve, SagPct, SagSensitivity, SeatpostSpec, Steerer, StemSpec, TargetEllipse,
    Tree, TrialLandmark, UpperHeadsetSpec, WheelSpec, assemble_bike, fit,
    fit_envelope_overlay_view, handling_metrics, neutral_configuration, place_on_ground,
    sag_sensitivity_plot,
};
use data::{Catalog, CatalogFork, ResolvedSurvey, load_data_dir};
use serde::Serialize;
use svg::{render_plot, render_scene};

const SPIKE_SPECS: [(&str, &str, &str, &str, f64, bool); 3] = [
    (
        "Otso Fenrir L (rear chip, SID 110 @15%)",
        "otso-fenrir-stainless-rear",
        "L",
        "rockshox-sid-d1-110",
        15.0,
        true,
    ),
    (
        "Surly Krampus XL (SID 110 @20%)",
        "surly-krampus",
        "XL",
        "rockshox-sid-d1-110",
        20.0,
        false,
    ),
    (
        "Seven Rev 2 Custom (SID 100 @15%)",
        "seven-custom-rev2",
        "Custom",
        "rockshox-sid-d1-100",
        15.0,
        false,
    ),
];

const MAX_SPACERS_MM: f64 = 30.0;
const SPACER_STEP_MM: f64 = 1.0;

fn default_grip_oval() -> TargetEllipse {
    TargetEllipse {
        semi_minor: Mm::from_const(10.0),
        semi_major: Mm::from_const(20.0),
        major_axis_heading: Heading::new(Deg::from_const(60.0)),
    }
}

const SAG_SPECS: [(&str, &str, &str); 3] = [
    (
        "Otso Fenrir L (rear chip)",
        "otso-fenrir-stainless-rear",
        "L",
    ),
    ("Surly Krampus XL", "surly-krampus", "XL"),
    ("Seven Rev 2 Custom", "seven-custom-rev2", "Custom"),
];

#[derive(Copy, Clone, Debug, Eq, PartialEq)]
enum HandsMode {
    Coupled,
    Fixed,
}

impl HandsMode {
    fn parse(raw: &str) -> Result<Self, String> {
        match raw {
            "coupled" => Ok(Self::Coupled),
            "fixed" => Ok(Self::Fixed),
            _ => Err(format!(
                "invalid --hands value {raw:?} (expected coupled|fixed)"
            )),
        }
    }

    const fn as_str(self) -> &'static str {
        match self {
            Self::Coupled => "coupled_to_brp",
            Self::Fixed => "fixed_hands",
        }
    }

    const fn label(self) -> &'static str {
        match self {
            Self::Coupled => "CoupledToBrp",
            Self::Fixed => "FixedHands",
        }
    }
}

#[derive(Debug, Serialize)]
struct EvaluationReport {
    data_dir: String,
    hands_mode: &'static str,
    trials: Vec<TrialTargetReport>,
    frames: Vec<FrameEvaluationReport>,
}

#[derive(Debug, Serialize)]
struct TrialTargetReport {
    label: String,
    brp_height_mm: f64,
    brp_angle_deg: f64,
    brp_mm: [f64; 2],
    target_grip_mm: [f64; 2],
}

#[derive(Debug, Serialize)]
struct FrameEvaluationReport {
    label: String,
    frame_id: String,
    size: String,
    fork_id: String,
    dynamic_head_angle_deg: f64,
    trail_mm: f64,
    wheelbase_mm: f64,
    brp_arc: BrpArcReport,
    trial_outcomes: Vec<TrialOutcomeReport>,
}

#[derive(Debug, Serialize)]
#[serde(tag = "status", rename_all = "snake_case")]
enum BrpArcReport {
    InRange {
        min_brp_angle_deg: f64,
        max_brp_angle_deg: f64,
    },
    HeightOutOfRange {
        miss_mm: f64,
    },
}

#[derive(Debug, Serialize)]
struct TrialOutcomeReport {
    label: String,
    #[serde(flatten)]
    outcome: OutcomeReport,
}

#[derive(Debug, Serialize)]
#[serde(tag = "status", rename_all = "snake_case")]
enum OutcomeReport {
    Reachable {
        passing_setup_count: usize,
        insertion_mm: f64,
        rail_offset_mm: f64,
        spacers_mm: f64,
        stem_length_mm: f64,
        stem_angle_deg: f64,
        grip_oval_r: f64,
    },
    BrpHeightOutOfRange {
        miss_mm: f64,
    },
    RearLimit {
        angle_miss_deg: f64,
        clamped_insertion_mm: f64,
        clamped_rail_offset_mm: f64,
    },
    HandsOutOfRange {
        best_grip_oval_r: f64,
        insertion_mm: f64,
        rail_offset_mm: f64,
    },
}

impl From<BrpArcReach> for BrpArcReport {
    fn from(arc: BrpArcReach) -> Self {
        match arc {
            BrpArcReach::InRange {
                min_brp_angle,
                max_brp_angle,
            } => Self::InRange {
                min_brp_angle_deg: min_brp_angle.value(),
                max_brp_angle_deg: max_brp_angle.value(),
            },
            BrpArcReach::HeightOutOfRange { miss } => Self::HeightOutOfRange {
                miss_mm: miss.value(),
            },
        }
    }
}

#[derive(Clone, Debug)]
struct CockpitOption {
    stem: StemSpec,
    tree: Tree<FeatureKind>,
    dynamic_load: BikeLoad,
}

impl CockpitOption {
    fn assemble(
        parts: &BikeParts,
        fork_sag: Option<SagPct>,
        max_spacers: Mm,
    ) -> Result<Self, BikeError> {
        let assembled = assemble_bike(parts, fork_sag, max_spacers)?;
        Ok(Self {
            stem: parts.stem,
            tree: assembled.tree,
            dynamic_load: assembled.dynamic_load,
        })
    }

    const fn stem(&self) -> StemSpec {
        self.stem
    }

    const fn tree(&self) -> &Tree<FeatureKind> {
        &self.tree
    }

    const fn dynamic_load(&self) -> &BikeLoad {
        &self.dynamic_load
    }
}

#[derive(Clone, Debug)]
struct CockpitCandidate {
    stem: StemSpec,
    grip_oval_r: f64,
    setup: FitSetup,
}

#[derive(Clone, Debug)]
struct ClampedCockpitCandidate {
    angle_miss: Deg,
    candidate: CockpitCandidate,
}

#[derive(Clone, Debug)]
enum CockpitFitFamily {
    Reachable {
        candidates: Vec<CockpitCandidate>,
    },
    BrpHeightOutOfRange {
        miss: Mm,
    },
    RearLimit {
        clamped_candidates: Vec<ClampedCockpitCandidate>,
    },
    HandsOutOfRange {
        candidates: Vec<CockpitCandidate>,
    },
}

fn evaluate_cockpit_options(
    options: &[CockpitOption],
    goals: &FitGoals,
    grip_oval: &GripOval,
) -> Result<CockpitFitFamily, BikeError> {
    let mut reachable = Vec::new();
    let mut hands_out = Vec::new();
    let mut clamped_candidates = Vec::new();
    let mut best_height_miss: Option<Mm> = None;

    for option in options {
        match fit(option.tree(), option.dynamic_load(), goals)? {
            FitOutcome::Reachable { setups } => {
                for setup in setups {
                    let grip_oval_r = grip_oval.normalized_error(setup.measurements.grip_error)?;
                    let candidate = CockpitCandidate {
                        stem: option.stem(),
                        grip_oval_r,
                        setup,
                    };
                    if grip_oval_r <= 1.0 + FIT_OVAL_TOLERANCE {
                        reachable.push(candidate);
                    } else {
                        hands_out.push(candidate);
                    }
                }
            }
            FitOutcome::RearLimit { clamped_setups, .. } => {
                for clamped in clamped_setups {
                    let grip_oval_r =
                        grip_oval.normalized_error(clamped.setup.measurements.grip_error)?;
                    clamped_candidates.push(ClampedCockpitCandidate {
                        angle_miss: clamped.angle_miss,
                        candidate: CockpitCandidate {
                            stem: option.stem(),
                            grip_oval_r,
                            setup: clamped.setup,
                        },
                    });
                }
            }
            FitOutcome::BrpHeightOutOfRange { miss, .. } => {
                if best_height_miss.is_none_or(|b| miss.value().abs() < b.value().abs()) {
                    best_height_miss = Some(miss);
                }
            }
        }
    }

    if !reachable.is_empty() {
        return Ok(CockpitFitFamily::Reachable {
            candidates: reachable,
        });
    }
    if !hands_out.is_empty() {
        return Ok(CockpitFitFamily::HandsOutOfRange {
            candidates: hands_out,
        });
    }
    if !clamped_candidates.is_empty() {
        return Ok(CockpitFitFamily::RearLimit { clamped_candidates });
    }
    Ok(CockpitFitFamily::BrpHeightOutOfRange {
        miss: best_height_miss.ok_or_else(|| BikeError::InvalidInput("no options".into()))?,
    })
}

fn pick_closest_grip(candidates: &[CockpitCandidate]) -> Option<&CockpitCandidate> {
    candidates
        .iter()
        .min_by(|a, b| a.grip_oval_r.total_cmp(&b.grip_oval_r))
}

impl TryFrom<CockpitFitFamily> for OutcomeReport {
    type Error = String;

    fn try_from(family: CockpitFitFamily) -> Result<Self, Self::Error> {
        match family {
            CockpitFitFamily::Reachable { candidates } => {
                let passing_setup_count = candidates.len();
                let best = pick_closest_grip(&candidates)
                    .ok_or_else(|| "Reachable family has no candidates".to_owned())?;
                Ok(Self::Reachable {
                    passing_setup_count,
                    insertion_mm: best.setup.measurements.seat_insertion.value(),
                    rail_offset_mm: best.setup.measurements.rail_offset.value(),
                    spacers_mm: best.setup.measurements.stem_spacers.value(),
                    stem_length_mm: best.stem.length().value(),
                    stem_angle_deg: best.stem.angle().value(),
                    grip_oval_r: best.grip_oval_r,
                })
            }
            CockpitFitFamily::BrpHeightOutOfRange { miss } => Ok(Self::BrpHeightOutOfRange {
                miss_mm: miss.value(),
            }),
            CockpitFitFamily::RearLimit { clamped_candidates } => {
                let representative = clamped_candidates
                    .iter()
                    .min_by(|a, b| {
                        a.angle_miss
                            .value()
                            .abs()
                            .total_cmp(&b.angle_miss.value().abs())
                            .then_with(|| {
                                a.candidate.grip_oval_r.total_cmp(&b.candidate.grip_oval_r)
                            })
                            .then_with(|| {
                                a.candidate
                                    .setup
                                    .measurements
                                    .stem_spacers
                                    .value()
                                    .total_cmp(&b.candidate.setup.measurements.stem_spacers.value())
                            })
                            .then_with(|| {
                                a.candidate
                                    .stem
                                    .length()
                                    .value()
                                    .total_cmp(&b.candidate.stem.length().value())
                            })
                    })
                    .ok_or_else(|| "RearLimit family has no clamped candidates".to_owned())?;
                Ok(Self::RearLimit {
                    angle_miss_deg: representative.angle_miss.value(),
                    clamped_insertion_mm: representative
                        .candidate
                        .setup
                        .measurements
                        .seat_insertion
                        .value(),
                    clamped_rail_offset_mm: representative
                        .candidate
                        .setup
                        .measurements
                        .rail_offset
                        .value(),
                })
            }
            CockpitFitFamily::HandsOutOfRange { candidates } => {
                let best = pick_closest_grip(&candidates)
                    .ok_or_else(|| "HandsOutOfRange family has no candidates".to_owned())?;
                Ok(Self::HandsOutOfRange {
                    best_grip_oval_r: best.grip_oval_r,
                    insertion_mm: best.setup.measurements.seat_insertion.value(),
                    rail_offset_mm: best.setup.measurements.rail_offset.value(),
                })
            }
        }
    }
}

#[expect(
    clippy::too_many_arguments,
    reason = "prototype CLI helper replaced in Stage 3C"
)]
fn build_cockpit_options(
    catalog: &Catalog,
    frame: FrameSpec,
    lower_cup: LowerCupSpec,
    upper_headset: UpperHeadsetSpec,
    wheel: WheelSpec,
    fork: &CatalogFork,
    fork_sag: Option<SagPct>,
    seatpost: SeatpostSpec,
    saddle: SaddleSpec,
    handlebar: HandlebarSpec,
) -> Result<Vec<CockpitOption>, BikeError> {
    let max_spacers = Mm::from_const(MAX_SPACERS_MM);
    let mut options = Vec::with_capacity(catalog.stems().len());
    for stem in catalog.stems() {
        options.push(CockpitOption::assemble(
            &BikeParts {
                frame,
                bottom_bracket: BottomBracketSpec::concentric(),
                lower_cup,
                upper_headset,
                fork: fork.spec(),
                rear_wheel: wheel,
                front_wheel: wheel,
                seatpost,
                saddle,
                stem: stem.spec(),
                handlebar,
            },
            fork_sag,
            max_spacers,
        )?);
    }
    if options.is_empty() {
        return Err(BikeError::InvalidInput("catalog has no stems".into()));
    }
    Ok(options)
}

fn anchor_for_mode(
    session: &ResolvedSurvey,
    hands: HandsMode,
) -> Result<FitTarget, Box<dyn std::error::Error>> {
    let anchor = match hands {
        HandsMode::Coupled => session.coupled_anchor,
        HandsMode::Fixed => session.fixed_anchor()?,
    };
    Ok(anchor)
}

fn evaluate_report(
    data_dir: &Path,
    hands: HandsMode,
) -> Result<EvaluationReport, Box<dyn std::error::Error>> {
    let (catalog, surveys) = load_data_dir(data_dir)?;
    let session = surveys.survey("fenrir-2026-11-30")?;
    let anchor = anchor_for_mode(session, hands)?;
    let stock_post = catalog.seatpost("redshift_shockstop_pro")?.spec();
    let lower_cup = catalog.lower_cup("generic-ec44-12")?.spec();
    let upper_headset = catalog.upper_headset("generic-upper-6")?.spec();
    let wheel = catalog.wheel("generic-29-372")?.spec();
    let saddle = catalog.saddle("sqlab_610")?.spec();
    let handlebar = catalog.handlebar("persuader")?.spec();
    let dynamic_rail_pitch = saddle.rail_pitch_for_top_pitch(Deg::ZERO)?;
    let spacer_step = Mm::from_const(SPACER_STEP_MM);

    let mut trials = Vec::with_capacity(session.trials.len());
    for trial in &session.trials {
        let target = anchor.shift_brp_angle(trial.brp_angle_delta);
        let brp_pt = Point::origin() + target.brp_offset();
        let grip_pt = Point::origin() + target.grip_offset();
        trials.push(TrialTargetReport {
            label: trial.label.clone(),
            brp_height_mm: target.brp.height.value(),
            brp_angle_deg: target.brp.brp_angle.value(),
            brp_mm: [brp_pt.x().value(), brp_pt.y().value()],
            target_grip_mm: [grip_pt.x().value(), grip_pt.y().value()],
        });
    }

    let mut frames = Vec::with_capacity(SPIKE_SPECS.len());
    for &(label, frame_id, size, fork_id, sag_pct, _) in &SPIKE_SPECS {
        let (_, frame_size) = catalog.frame_size(frame_id, size)?;
        let fork = catalog.fork(fork_id)?;
        let options = build_cockpit_options(
            &catalog,
            frame_size.spec(),
            lower_cup,
            upper_headset,
            wheel,
            fork,
            Some(SagPct::new(sag_pct)?),
            stock_post,
            saddle,
            handlebar,
        )?;
        let first = options.first().ok_or("catalog has no stems")?;
        let placed = place_on_ground(
            first.tree(),
            &neutral_configuration(first.tree())?,
            first.dynamic_load(),
        )?;
        let metrics = handling_metrics(&placed)?;
        let para = BrpParallelogram::from_tree(
            first.tree(),
            first.dynamic_load(),
            dynamic_rail_pitch,
            None,
        )?;
        let brp_arc = BrpArcReport::from(para.intersect_height(anchor.brp.height));

        let mut trial_outcomes = Vec::with_capacity(session.trials.len());
        let grip_oval = GripOval::from(default_grip_oval());
        for trial in &session.trials {
            let target = anchor.shift_brp_angle(trial.brp_angle_delta);
            let goals = FitGoals {
                load_state: LoadState::Dynamic,
                target,
                rail_pitch: dynamic_rail_pitch,
                bar_heading: Heading::new(Deg::ZERO),
                spacer_step,
                eccentric_bb_step: None,
            };
            let family = evaluate_cockpit_options(&options, &goals, &grip_oval)?;
            trial_outcomes.push(TrialOutcomeReport {
                label: trial.label.clone(),
                outcome: OutcomeReport::try_from(family)?,
            });
        }

        frames.push(FrameEvaluationReport {
            label: label.to_string(),
            frame_id: frame_id.to_string(),
            size: size.to_string(),
            fork_id: fork_id.to_string(),
            dynamic_head_angle_deg: metrics.leveled_hta.value(),
            trail_mm: metrics.trail.value(),
            wheelbase_mm: metrics.wheelbase.value(),
            brp_arc,
            trial_outcomes,
        });
    }

    Ok(EvaluationReport {
        data_dir: data_dir.display().to_string(),
        hands_mode: hands.as_str(),
        trials,
        frames,
    })
}

fn render_svgs(
    data_dir: &Path,
    hands: HandsMode,
    trial_label: &str,
    out_dir: &Path,
) -> Result<(PathBuf, PathBuf), Box<dyn std::error::Error>> {
    let (catalog, surveys) = load_data_dir(data_dir)?;
    let session = surveys.survey("fenrir-2026-11-30")?;
    let anchor = anchor_for_mode(session, hands)?;
    let stock_post = catalog.seatpost("redshift_shockstop_pro")?.spec();
    let lower_cup = catalog.lower_cup("generic-ec44-12")?.spec();
    let upper_headset = catalog.upper_headset("generic-upper-6")?.spec();
    let wheel = catalog.wheel("generic-29-372")?.spec();
    let saddle = catalog.saddle("sqlab_610")?.spec();
    let handlebar = catalog.handlebar("persuader")?.spec();
    let dynamic_rail_pitch = saddle.rail_pitch_for_top_pitch(Deg::ZERO)?;
    let spacer_step = Mm::from_const(SPACER_STEP_MM);

    let active_trial = session.trial(trial_label)?;
    let active_target = anchor.shift_brp_angle(active_trial.brp_angle_delta);
    let brp_height = active_target.brp.height;

    let mut frame_overlays = Vec::with_capacity(SPIKE_SPECS.len());
    for (idx, &(label, frame_id, size, fork_id, sag_pct, show_tubes)) in
        SPIKE_SPECS.iter().enumerate()
    {
        let (_, frame_size) = catalog.frame_size(frame_id, size)?;
        let fork = catalog.fork(fork_id)?;
        let options = build_cockpit_options(
            &catalog,
            frame_size.spec(),
            lower_cup,
            upper_headset,
            wheel,
            fork,
            Some(SagPct::new(sag_pct)?),
            stock_post,
            saddle,
            handlebar,
        )?;
        let dynamic_load = options
            .first()
            .ok_or("catalog has no stems")?
            .dynamic_load()
            .clone();
        let trees: Vec<Tree<FeatureKind>> = options.iter().map(|opt| opt.tree().clone()).collect();
        let para = BrpParallelogram::from_tree(&trees[0], &dynamic_load, dynamic_rail_pitch, None)?;
        let cockpit = CockpitReach::from_trees(
            &trees,
            &dynamic_load,
            Heading::new(Deg::ZERO),
            None,
            spacer_step,
        )?;
        let stem_segments = cockpit
            .stem_segments()
            .into_iter()
            .map(|(_, a, b)| (Point::origin() + a, Point::origin() + b))
            .collect();
        let anchor_tubes = if show_tubes {
            let placed =
                place_on_ground(&trees[0], &neutral_configuration(&trees[0])?, &dynamic_load)?;
            Some(FrameEnvelope::tubes_from_placement(&placed)?)
        } else {
            None
        };
        frame_overlays.push(FrameEnvelope {
            label: label.to_string(),
            color_index: idx,
            brp_corners: para.corners().map(|v| Point::origin() + v),
            stem_segments,
            anchor_tubes,
        });
    }

    let t460 = session.trial("460mm")?;
    let t455 = session.trial("455mm")?;
    let p460 = anchor.shift_brp_angle(t460.brp_angle_delta);
    let p455 = anchor.shift_brp_angle(t455.brp_angle_delta);

    let overlay = FitEnvelopeOverlay {
        title: format!(
            "BB-Anchored Fit-Envelope Overlay ({}, {})",
            active_trial.label,
            hands.label()
        ),
        load_state: LoadState::Dynamic,
        brp_height,
        frames: frame_overlays,
        landmarks: vec![
            TrialLandmark {
                label: "460mm balanced".into(),
                point: Point::origin() + p460.brp_offset(),
                brp_angle: p460.brp.brp_angle,
            },
            TrialLandmark {
                label: "455mm trial".into(),
                point: Point::origin() + p455.brp_offset(),
                brp_angle: p455.brp.brp_angle,
            },
        ],
        uncertainty_center: Point::origin()
            + session.fit_frame.offset_to(session.dynamic_brp)?.vector(),
        sigma_brp_x: session.uncertainty.brp_x,
        sigma_brp_y: session.uncertainty.brp_y,
        target_grip: Point::origin() + active_target.grip_offset(),
        grip_ellipse: Some(default_grip_oval()),
    };

    let a2c_samples: Vec<Mm> = (475..=515)
        .map(|x| Mm::try_new(f64::from(x)))
        .collect::<Result<Vec<_>, _>>()?;
    let mut curves = Vec::with_capacity(SAG_SPECS.len());
    for (idx, &(label, frame_id, size)) in SAG_SPECS.iter().enumerate() {
        let (_, frame_size) = catalog.frame_size(frame_id, size)?;
        curves.push(SagCurve::sweep(
            label,
            idx,
            frame_size.spec(),
            bike::BottomBracketSetting::Concentric,
            lower_cup,
            Mm::from_const(44.0),
            Steerer::Tapered,
            wheel.radius(),
            stock_post,
            saddle,
            dynamic_rail_pitch,
            brp_height,
            &a2c_samples,
        )?);
    }

    let sag = SagSensitivity {
        title: "Fork Dynamic A2C vs. Reachable BRP Angle".into(),
        load_state: LoadState::Dynamic,
        brp_height,
        a2c_range: (Mm::from_const(475.0), Mm::from_const(515.0)),
        target_band_label: "Target band 460–455 mm".into(),
        target_angle_band: (p460.brp.brp_angle, p455.brp.brp_angle),
        curves,
        fork_markers: vec![
            ForkReference {
                label: "Krampus 483".into(),
                dynamic_a2c: Mm::from_const(483.0),
            },
            ForkReference {
                label: "SID 100 @15% (489.5)".into(),
                dynamic_a2c: Mm::from_const(489.5),
            },
            ForkReference {
                label: "ENVE 492".into(),
                dynamic_a2c: Mm::from_const(492.0),
            },
            ForkReference {
                label: "SID 110 @20% (492.5)".into(),
                dynamic_a2c: Mm::from_const(492.5),
            },
            ForkReference {
                label: "SID 110 @15% (498.0)".into(),
                dynamic_a2c: Mm::from_const(498.0),
            },
        ],
    };

    let overlay_scene = fit_envelope_overlay_view(&overlay)?;
    let sag_plot = sag_sensitivity_plot(&sag)?;

    std::fs::create_dir_all(out_dir)?;
    let overlay_path = out_dir.join("bb_fit_envelope_overlay.svg");
    let sag_path = out_dir.join("fork_a2c_sag_sensitivity.svg");
    std::fs::write(&overlay_path, render_scene(&overlay_scene))?;
    std::fs::write(&sag_path, render_plot(&sag_plot))?;
    Ok((overlay_path, sag_path))
}

fn next_arg(args: &[String], idx: &mut usize, flag: &str) -> Result<String, String> {
    *idx += 1;
    args.get(*idx)
        .cloned()
        .ok_or_else(|| format!("missing value for {flag}"))
}

fn usage() -> &'static str {
    "Usage:
  bikegeo evaluate [--data-dir <dir>] [--hands coupled|fixed]
  bikegeo render [--data-dir <dir>] [--hands coupled|fixed] [--trial <label>] [--out-dir <dir>]"
}

fn main() -> Result<(), Box<dyn std::error::Error>> {
    let args: Vec<String> = std::env::args().skip(1).collect();
    let Some(cmd) = args.first().map(String::as_str) else {
        return Err(usage().into());
    };

    let mut data_dir = PathBuf::from("v2/data");
    let mut hands = HandsMode::Coupled;
    let mut trial_label = String::from("460mm");
    let mut out_dir = PathBuf::from(".");

    let mut idx = 1;
    while idx < args.len() {
        match (cmd, args[idx].as_str()) {
            (_, "--data-dir") => {
                data_dir = PathBuf::from(next_arg(&args, &mut idx, "--data-dir")?);
            }
            (_, "--hands") => {
                hands = HandsMode::parse(&next_arg(&args, &mut idx, "--hands")?)?;
            }
            ("render", "--trial") => {
                trial_label = next_arg(&args, &mut idx, "--trial")?;
            }
            ("render", "--out-dir") => {
                out_dir = PathBuf::from(next_arg(&args, &mut idx, "--out-dir")?);
            }
            (_, "--help" | "-h") => {
                println!("{}", usage());
                return Ok(());
            }
            _ => {
                return Err(format!("unknown argument {:?}\n\n{}", args[idx], usage()).into());
            }
        }
        idx += 1;
    }

    match cmd {
        "evaluate" => {
            let report = evaluate_report(&data_dir, hands)?;
            println!("{}", serde_json::to_string_pretty(&report)?);
        }
        "render" => {
            let (overlay_path, sag_path) = render_svgs(&data_dir, hands, &trial_label, &out_dir)?;
            println!("{}", overlay_path.display());
            println!("{}", sag_path.display());
        }
        _ => return Err(format!("unknown subcommand {cmd:?}\n\n{}", usage()).into()),
    }

    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;

    fn workspace_data_dir() -> PathBuf {
        Path::new(env!("CARGO_MANIFEST_DIR")).join("../../data")
    }

    #[test]
    fn evaluate_distinguishes_coupled_and_fixed_hands_on_455_trial() {
        let data_dir = workspace_data_dir();
        let coupled = evaluate_report(&data_dir, HandsMode::Coupled).unwrap();
        let fixed = evaluate_report(&data_dir, HandsMode::Fixed).unwrap();

        let c460 = coupled.trials.iter().find(|t| t.label == "460mm").unwrap();
        let f460 = fixed.trials.iter().find(|t| t.label == "460mm").unwrap();
        assert!((c460.brp_mm[0] - f460.brp_mm[0]).abs() < 1e-12);
        assert!((c460.brp_mm[1] - f460.brp_mm[1]).abs() < 1e-12);
        assert!((c460.target_grip_mm[0] - f460.target_grip_mm[0]).abs() < 1e-12);
        assert!((c460.target_grip_mm[1] - f460.target_grip_mm[1]).abs() < 1e-12);

        let c455 = coupled.trials.iter().find(|t| t.label == "455mm").unwrap();
        let f455 = fixed.trials.iter().find(|t| t.label == "455mm").unwrap();
        assert!((c455.brp_mm[0] - f455.brp_mm[0]).abs() < 1e-12);
        assert!((c455.brp_mm[1] - f455.brp_mm[1]).abs() < 1e-12);

        // Under CoupledToBrp, 455mm shifts the target grip ~5 mm relative to 460mm;
        // under FixedHands, the target grip stays pinned to the 460mm anchor.
        assert!((f455.target_grip_mm[0] - f460.target_grip_mm[0]).abs() < 1e-12);
        assert!((f455.target_grip_mm[1] - f460.target_grip_mm[1]).abs() < 1e-12);
        assert!((c455.target_grip_mm[0] - c460.target_grip_mm[0]).abs() > 4.0);

        let krampus = coupled
            .frames
            .iter()
            .find(|f| f.frame_id == "surly-krampus")
            .unwrap();
        let krampus_460 = krampus
            .trial_outcomes
            .iter()
            .find(|t| t.label == "460mm")
            .unwrap();
        assert!(matches!(
            krampus_460.outcome,
            OutcomeReport::Reachable {
                passing_setup_count,
                ..
            } if passing_setup_count >= 1
        ));

        let rev2 = coupled
            .frames
            .iter()
            .find(|f| f.frame_id == "seven-custom-rev2")
            .unwrap();
        let rev2_460 = rev2
            .trial_outcomes
            .iter()
            .find(|t| t.label == "460mm")
            .unwrap();
        assert!(matches!(rev2_460.outcome, OutcomeReport::RearLimit { .. }));
    }
}
