//! Command-line driver that loads the v2 catalog and rider fit, evaluates the
//! comparison builds as JSON, and renders their SVG figures.

use std::path::{Path, PathBuf};

use analysis::{
    CockpitFitFamily, CockpitOption, Preference, evaluate_cockpit_options, pick_preferred,
};
use bikegeo_core::{
    BikeError, BikeLoad, BikeParts, BottomBracketSpec, BrpArcReach, BrpParallelogram, CockpitReach,
    Configuration, Deg, FeatureKind, FitGoals, FitTarget, ForkSpec, FrameSpec, HandlebarSpec,
    Heading, JointValue, LoadState, LowerCupSpec, Mm, Point, SaddleSpec, SeatpostSpec, Steerer,
    Tree, UpperHeadsetSpec, WheelSpec, handling_metrics, place_on_ground,
};
use bikegeo_data::{Catalog, RiderFit};
use bikegeo_svg::{render_overlay_svg, render_sag_sensitivity_svg};
use serde::Serialize;

const SPIKE_SPECS: [(&str, &str, &str, &str, bool); 3] = [
    (
        "Otso Fenrir L (rear chip, SID 110 @15%)",
        "otso-fenrir-stainless-rear",
        "L",
        "sid_d1_110_sag15",
        true,
    ),
    (
        "Surly Krampus XL (SID 110 @20%)",
        "surly-krampus",
        "XL",
        "sid_d1_110_sag20",
        false,
    ),
    (
        "Seven Rev 2 Custom (SID 100 @15%)",
        "seven-custom-rev2",
        "Custom",
        "sid_d1_100_sag15",
        false,
    ),
];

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

impl TryFrom<CockpitFitFamily> for OutcomeReport {
    type Error = String;

    fn try_from(family: CockpitFitFamily) -> Result<Self, Self::Error> {
        match family {
            CockpitFitFamily::Reachable { candidates } => {
                let passing_setup_count = candidates.len();
                let best = pick_preferred(&candidates, Preference::ClosestGrip)
                    .ok_or_else(|| "Reachable family has no candidates".to_owned())?;
                Ok(Self::Reachable {
                    passing_setup_count,
                    insertion_mm: best.setup.measurements.seat_insertion.value(),
                    rail_offset_mm: best.setup.measurements.rail_offset.value(),
                    spacers_mm: best.setup.measurements.stem_spacers.value(),
                    stem_length_mm: best.stem.length().value(),
                    stem_angle_deg: best.stem.angle().value(),
                    grip_oval_r: best.setup.measurements.grip_oval_r,
                })
            }
            CockpitFitFamily::BrpHeightOutOfRange { miss } => Ok(Self::BrpHeightOutOfRange {
                miss_mm: miss.value(),
            }),
            CockpitFitFamily::RearLimit {
                angle_miss: _,
                clamped_candidates,
            } => {
                let representative = clamped_candidates
                    .iter()
                    .min_by(|a, b| {
                        a.angle_miss
                            .value()
                            .abs()
                            .total_cmp(&b.angle_miss.value().abs())
                            .then_with(|| {
                                a.candidate
                                    .setup
                                    .measurements
                                    .grip_oval_r
                                    .total_cmp(&b.candidate.setup.measurements.grip_oval_r)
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
                let best = pick_preferred(&candidates, Preference::ClosestGrip)
                    .ok_or_else(|| "HandsOutOfRange family has no candidates".to_owned())?;
                Ok(Self::HandsOutOfRange {
                    best_grip_oval_r: best.setup.measurements.grip_oval_r,
                    insertion_mm: best.setup.measurements.seat_insertion.value(),
                    rail_offset_mm: best.setup.measurements.rail_offset.value(),
                })
            }
        }
    }
}

struct CockpitOptions {
    options: Vec<CockpitOption>,
    dynamic_load: BikeLoad,
}

fn build_cockpit_options(
    catalog: &Catalog,
    frame: FrameSpec,
    lower_cup: LowerCupSpec,
    fork: ForkSpec,
    seatpost: SeatpostSpec,
    saddle: SaddleSpec,
    handlebar: HandlebarSpec,
) -> Result<CockpitOptions, BikeError> {
    let upper_headset =
        UpperHeadsetSpec::new(catalog.defaults.upper_stack, catalog.defaults.max_spacers)?;
    let wheel = WheelSpec::new(catalog.defaults.wheel_radius)?;
    let mut options = Vec::with_capacity(catalog.stems.len());
    let mut dynamic_load = None;
    for stem in &catalog.stems {
        let option = CockpitOption::assemble(&BikeParts {
            frame,
            bottom_bracket: BottomBracketSpec::concentric(),
            lower_cup,
            upper_headset,
            fork,
            rear_wheel: wheel,
            front_wheel: wheel,
            seatpost,
            saddle,
            stem: stem.spec(),
            handlebar,
        })?;
        if dynamic_load.is_none() {
            dynamic_load = Some(option.dynamic_load().clone());
        }
        options.push(option);
    }
    Ok(CockpitOptions {
        options,
        dynamic_load: dynamic_load
            .ok_or_else(|| BikeError::InvalidInput("catalog has no stems".into()))?,
    })
}

fn neutral_configuration(tree: &Tree<FeatureKind>) -> Result<Configuration, BikeError> {
    let (min_ins, _) = tree
        .slide_limits("seat_insertion")
        .ok_or_else(|| BikeError::InvalidInput("tree missing seat_insertion".into()))?;
    Ok(Configuration::new(vec![
        ("seat_insertion".into(), JointValue::Distance(min_ins)),
        ("saddle_tilt".into(), JointValue::Angle(Deg::ZERO)),
        ("rail_offset".into(), JointValue::Distance(Mm::ZERO)),
        ("stem_spacers".into(), JointValue::Distance(Mm::ZERO)),
        ("bar_clamp".into(), JointValue::Angle(Deg::ZERO)),
    ])?)
}

fn anchor_for_mode(
    rider_fit: &RiderFit,
    catalog: &Catalog,
    hands: HandsMode,
) -> Result<(bikegeo_data::ResolvedSurveySession, FitTarget), Box<dyn std::error::Error>> {
    let session = rider_fit.resolve_survey_session(catalog)?;
    let anchor = match hands {
        HandsMode::Coupled => session.coupled_anchor,
        HandsMode::Fixed => FitTarget::fixed_from_points(
            session.fit_frame,
            session.dynamic_brp,
            session.dynamic_grip,
        )?,
    };
    Ok((session, anchor))
}

fn evaluate_report(
    data_dir: &Path,
    hands: HandsMode,
) -> Result<EvaluationReport, Box<dyn std::error::Error>> {
    let catalog = Catalog::load_dir(data_dir)?;
    let rider_fit = RiderFit::load_file(&data_dir.join("rider_fit.toml"))?;
    let (session, anchor) = anchor_for_mode(&rider_fit, &catalog, hands)?;
    let stock_post = catalog.seatpost("redshift_shockstop_pro")?;

    let mut trials = Vec::with_capacity(rider_fit.trials.len());
    for trial in &rider_fit.trials {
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
    for &(label, frame_id, size, fork_id, _) in &SPIKE_SPECS {
        let frame = catalog.frame(frame_id, size)?;
        let fork = catalog.fork(fork_id)?;
        let CockpitOptions {
            options,
            dynamic_load,
        } = build_cockpit_options(
            &catalog,
            frame.spec(),
            frame.default_lower_cup().spec(),
            fork.spec(),
            stock_post.spec(),
            catalog.saddle.spec(),
            session.handlebar.spec(),
        )?;
        let first_tree = options
            .first()
            .map(CockpitOption::tree)
            .ok_or("catalog has no stems")?;
        let placed = place_on_ground(
            first_tree,
            &neutral_configuration(first_tree)?,
            &dynamic_load,
        )?;
        let metrics = handling_metrics(&placed)?;
        let para = BrpParallelogram::from_tree(
            first_tree,
            &dynamic_load,
            catalog.defaults.dynamic_rail_pitch,
            None,
        )?;
        let brp_arc = BrpArcReport::from(para.intersect_height(anchor.brp.height));

        let mut trial_outcomes = Vec::with_capacity(rider_fit.trials.len());
        for trial in &rider_fit.trials {
            let target = anchor.shift_brp_angle(trial.brp_angle_delta);
            let goals = FitGoals {
                load_state: LoadState::Dynamic,
                target,
                rail_pitch: catalog.defaults.dynamic_rail_pitch,
                bar_heading: Heading::new(Deg::ZERO),
                grip_oval: rider_fit.grip_oval,
                spacer_step: catalog.defaults.spacer_step,
                eccentric_bb_step: None,
            };
            let family = evaluate_cockpit_options(&options, &dynamic_load, &goals)?;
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
    let catalog = Catalog::load_dir(data_dir)?;
    let rider_fit = RiderFit::load_file(&data_dir.join("rider_fit.toml"))?;
    let (session, anchor) = anchor_for_mode(&rider_fit, &catalog, hands)?;
    let stock_post = catalog.seatpost("redshift_shockstop_pro")?;

    let active_trial = rider_fit
        .trials
        .iter()
        .find(|t| t.label == trial_label)
        .ok_or_else(|| format!("unknown trial label {trial_label:?}"))?;
    let active_target = anchor.shift_brp_angle(active_trial.brp_angle_delta);
    let brp_height = active_target.brp.height;

    let mut frame_overlays = Vec::with_capacity(SPIKE_SPECS.len());
    for (idx, &(label, frame_id, size, fork_id, show_tubes)) in SPIKE_SPECS.iter().enumerate() {
        let frame = catalog.frame(frame_id, size)?;
        let fork = catalog.fork(fork_id)?;
        let CockpitOptions {
            options,
            dynamic_load,
        } = build_cockpit_options(
            &catalog,
            frame.spec(),
            frame.default_lower_cup().spec(),
            fork.spec(),
            stock_post.spec(),
            catalog.saddle.spec(),
            session.handlebar.spec(),
        )?;
        let trees: Vec<Tree<FeatureKind>> = options.iter().map(|opt| opt.tree().clone()).collect();
        let para = BrpParallelogram::from_tree(
            &trees[0],
            &dynamic_load,
            catalog.defaults.dynamic_rail_pitch,
            None,
        )?;
        let cockpit = CockpitReach::from_trees(
            &trees,
            &dynamic_load,
            Heading::new(Deg::ZERO),
            None,
            catalog.defaults.spacer_step,
            rider_fit.grip_oval,
        )?;
        let brp_arc = para.intersect_height(brp_height);
        let stem_segments = cockpit
            .stem_segments()
            .into_iter()
            .map(|(_, a, b)| (Point::origin() + a, Point::origin() + b))
            .collect();
        let anchor_tubes = if show_tubes {
            let placed =
                place_on_ground(&trees[0], &neutral_configuration(&trees[0])?, &dynamic_load)?;
            Some(bikegeo_core::FrameOverlay::tubes_from_placement(&placed)?)
        } else {
            None
        };
        frame_overlays.push(bikegeo_core::FrameOverlay {
            label: label.to_string(),
            color_index: idx,
            brp_corners: para.corners().map(|v| Point::origin() + v),
            brp_arc,
            stem_segments,
            anchor_tubes,
        });
    }

    let t460 = rider_fit
        .trials
        .iter()
        .find(|t| t.label == "460mm")
        .ok_or("missing 460mm trial")?;
    let t455 = rider_fit
        .trials
        .iter()
        .find(|t| t.label == "455mm")
        .ok_or("missing 455mm trial")?;
    let p460 = anchor.shift_brp_angle(t460.brp_angle_delta);
    let p455 = anchor.shift_brp_angle(t455.brp_angle_delta);

    let overlay_scene = bikegeo_core::OverlayScene {
        title: format!(
            "BB-Anchored Fit-Envelope Overlay ({}, {})",
            active_trial.label,
            hands.label()
        ),
        load_state_label: "DynamicWorld",
        brp_height,
        frames: frame_overlays,
        landmarks: vec![
            bikegeo_core::LandmarkMarker {
                label: "460mm balanced".into(),
                point: Point::origin() + p460.brp_offset(),
                brp_angle: p460.brp.brp_angle,
            },
            bikegeo_core::LandmarkMarker {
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
        grip_oval: rider_fit.grip_oval,
    };

    let a2c_samples: Vec<Mm> = (475..=515)
        .map(|x| Mm::try_new(f64::from(x)))
        .collect::<Result<Vec<_>, _>>()?;
    let mut curves = Vec::with_capacity(SAG_SPECS.len());
    for (idx, &(label, frame_id, size)) in SAG_SPECS.iter().enumerate() {
        let frame = catalog.frame(frame_id, size)?;
        curves.push(bikegeo_core::SagCurve::sweep(
            label,
            idx,
            frame.spec(),
            bikegeo_core::BottomBracketSetting::Concentric,
            frame.default_lower_cup().spec(),
            Mm::from_const(44.0),
            Steerer::Tapered,
            catalog.defaults.wheel_radius,
            stock_post.spec(),
            catalog.saddle.spec(),
            catalog.defaults.dynamic_rail_pitch,
            brp_height,
            &a2c_samples,
        )?);
    }

    let sag_scene = bikegeo_core::SagSensitivityScene {
        title: "Fork Dynamic A2C vs. Reachable BRP Angle".into(),
        brp_height,
        a2c_range: (Mm::from_const(475.0), Mm::from_const(515.0)),
        target_angle_band: (p460.brp.brp_angle, p455.brp.brp_angle),
        curves,
        fork_markers: vec![
            bikegeo_core::ForkMarker {
                label: "Krampus 483".into(),
                dynamic_a2c: Mm::from_const(483.0),
            },
            bikegeo_core::ForkMarker {
                label: "SID 100 @15% (489.5)".into(),
                dynamic_a2c: Mm::from_const(489.5),
            },
            bikegeo_core::ForkMarker {
                label: "ENVE 492".into(),
                dynamic_a2c: Mm::from_const(492.0),
            },
            bikegeo_core::ForkMarker {
                label: "SID 110 @20% (492.5)".into(),
                dynamic_a2c: Mm::from_const(492.5),
            },
            bikegeo_core::ForkMarker {
                label: "SID 110 @15% (498.0)".into(),
                dynamic_a2c: Mm::from_const(498.0),
            },
        ],
    };

    std::fs::create_dir_all(out_dir)?;
    let overlay_path = out_dir.join("bb_fit_envelope_overlay.svg");
    let sag_path = out_dir.join("fork_a2c_sag_sensitivity.svg");
    std::fs::write(&overlay_path, render_overlay_svg(&overlay_scene))?;
    std::fs::write(&sag_path, render_sag_sensitivity_svg(&sag_scene))?;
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
  bikegeo-cli evaluate [--data-dir <dir>] [--hands coupled|fixed]
  bikegeo-cli render [--data-dir <dir>] [--hands coupled|fixed] [--trial <label>] [--out-dir <dir>]"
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
