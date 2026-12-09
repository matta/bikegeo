//! Command-line driver that loads the v2 catalog and rider fit, evaluates the
//! comparison builds as JSON, and renders their SVG figures.

use std::path::{Path, PathBuf};

use bikegeo_core::Frameset;
use bikegeo_core::Mm;
use bikegeo_core::Steerer;
use bikegeo_core::{BrpArcReach, FramesetReach};
use bikegeo_core::{FitOutcome, FitTarget};
use bikegeo_core::{
    ForkMarker, FrameOverlay, LandmarkMarker, OverlayScene, SagCurve, SagSensitivityScene,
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
    RailLimit {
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

impl From<FitOutcome> for OutcomeReport {
    fn from(outcome: FitOutcome) -> Self {
        match outcome {
            FitOutcome::Reachable {
                insertion,
                rail_offset,
                spacers,
                stem_length,
                stem_angle,
                grip_oval_r,
            } => Self::Reachable {
                insertion_mm: insertion.value(),
                rail_offset_mm: rail_offset.value(),
                spacers_mm: spacers.value(),
                stem_length_mm: stem_length.value(),
                stem_angle_deg: stem_angle.value(),
                grip_oval_r,
            },
            FitOutcome::BrpHeightOutOfRange { miss } => Self::BrpHeightOutOfRange {
                miss_mm: miss.value(),
            },
            FitOutcome::RailLimit {
                angle_miss,
                clamped_insertion,
                clamped_rail_offset,
            } => Self::RailLimit {
                angle_miss_deg: angle_miss.value(),
                clamped_insertion_mm: clamped_insertion.value(),
                clamped_rail_offset_mm: clamped_rail_offset.value(),
            },
            FitOutcome::HandsOutOfRange {
                best_grip_oval_r,
                insertion,
                rail_offset,
            } => Self::HandsOutOfRange {
                best_grip_oval_r,
                insertion_mm: insertion.value(),
                rail_offset_mm: rail_offset.value(),
            },
        }
    }
}

fn anchor_for_mode(
    rider_fit: &RiderFit,
    catalog: &Catalog,
    hands: HandsMode,
) -> Result<(bikegeo_data::ResolvedSurveySession, FitTarget), Box<dyn std::error::Error>> {
    let session = rider_fit.resolve_survey_session(catalog)?;
    let anchor = match hands {
        HandsMode::Coupled => session.coupled_anchor,
        HandsMode::Fixed => {
            FitTarget::fixed_from_points(session.dynamic_brp, session.dynamic_grip)?
        }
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
        let brp_pt = target.brp_point().point();
        let grip_pt = target.grip_point().point();
        trials.push(TrialTargetReport {
            label: trial.label.clone(),
            brp_height_mm: target.brp().height.value(),
            brp_angle_deg: target.brp().brp_angle.value(),
            brp_mm: [brp_pt.x().value(), brp_pt.y().value()],
            target_grip_mm: [grip_pt.x().value(), grip_pt.y().value()],
        });
    }

    let mut frames = Vec::with_capacity(SPIKE_SPECS.len());
    for &(label, frame_id, size, fork_id, _) in &SPIKE_SPECS {
        let frame = catalog.frame(frame_id, size)?;
        let fork = catalog.fork(fork_id)?;
        let fs = Frameset::mate(
            frame,
            frame.default_lower_cup(),
            catalog.defaults.upper_stack,
            catalog.defaults.max_spacers,
            fork,
            catalog.defaults.wheel_radius,
        )?;
        let dyn_fs = fs.place_dynamic();
        let reach = FramesetReach::new(
            fs,
            stock_post,
            catalog.saddle,
            catalog.defaults.dynamic_rail_pitch,
            session.handlebar,
            &catalog.stems,
            catalog.defaults.spacer_step,
            rider_fit.grip_oval,
        )?;

        let brp_arc = BrpArcReport::from(reach.brp().intersect_height(anchor.brp().height));
        let mut trial_outcomes = Vec::with_capacity(rider_fit.trials.len());
        for trial in &rider_fit.trials {
            let target = anchor.shift_brp_angle(trial.brp_angle_delta);
            trial_outcomes.push(TrialOutcomeReport {
                label: trial.label.clone(),
                outcome: OutcomeReport::from(reach.evaluate(target)),
            });
        }

        frames.push(FrameEvaluationReport {
            label: label.to_string(),
            frame_id: frame_id.to_string(),
            size: size.to_string(),
            fork_id: fork_id.to_string(),
            dynamic_head_angle_deg: dyn_fs.leveled_hta().value(),
            trail_mm: dyn_fs.trail().value(),
            wheelbase_mm: dyn_fs.wheelbase().value(),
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
    let brp_height = active_target.brp().height;

    let mut frame_overlays = Vec::with_capacity(SPIKE_SPECS.len());
    for (idx, &(label, frame_id, size, fork_id, show_tubes)) in SPIKE_SPECS.iter().enumerate() {
        let frame = catalog.frame(frame_id, size)?;
        let fork = catalog.fork(fork_id)?;
        let fs = Frameset::mate(
            frame,
            frame.default_lower_cup(),
            catalog.defaults.upper_stack,
            catalog.defaults.max_spacers,
            fork,
            catalog.defaults.wheel_radius,
        )?;
        let reach = FramesetReach::new(
            fs,
            stock_post,
            catalog.saddle,
            catalog.defaults.dynamic_rail_pitch,
            session.handlebar,
            &catalog.stems,
            catalog.defaults.spacer_step,
            rider_fit.grip_oval,
        )?;
        let brp_arc = reach.brp().intersect_height(brp_height);
        let stem_segments = reach
            .cockpit()
            .stem_segments()
            .into_iter()
            .map(|(_, a, b)| (a, b))
            .collect();
        frame_overlays.push(FrameOverlay {
            label: label.to_string(),
            color_index: idx,
            brp_corners: reach.brp().corners(),
            brp_arc,
            stem_segments,
            anchor_tubes: show_tubes.then(|| FrameOverlay::tubes_from_frameset(&fs)),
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

    let overlay_scene = OverlayScene {
        title: format!(
            "BB-Anchored Fit-Envelope Overlay ({}, {})",
            active_trial.label,
            hands.label()
        ),
        // TODO(docs/V2_CHARTER.md): Replace "DynamicWorld" with the step 5 load-state label when step 7 updates SVG snapshots.
        load_state_label: "DynamicWorld",
        brp_height,
        frames: frame_overlays,
        landmarks: vec![
            LandmarkMarker {
                label: "460mm balanced".into(),
                point: p460.brp_point().point(),
                brp_angle: p460.brp().brp_angle,
            },
            LandmarkMarker {
                label: "455mm trial".into(),
                point: p455.brp_point().point(),
                brp_angle: p455.brp().brp_angle,
            },
        ],
        uncertainty_center: session.dynamic_brp.point(),
        sigma_brp_x: session.uncertainty.brp_x,
        sigma_brp_y: session.uncertainty.brp_y,
        target_grip: active_target.grip_point().point(),
        grip_oval: rider_fit.grip_oval,
    };

    let a2c_samples: Vec<Mm> = (475..=515)
        .map(|x| Mm::try_new(x as f64).unwrap())
        .collect();
    let mut curves = Vec::with_capacity(SAG_SPECS.len());
    for (idx, &(label, frame_id, size)) in SAG_SPECS.iter().enumerate() {
        let frame = catalog.frame(frame_id, size)?;
        curves.push(SagCurve::sweep(
            label,
            idx,
            frame,
            frame.default_lower_cup(),
            catalog.defaults.upper_stack,
            catalog.defaults.max_spacers,
            Mm::from_const(44.0),
            Steerer::Tapered,
            catalog.defaults.wheel_radius,
            stock_post,
            catalog.saddle,
            catalog.defaults.dynamic_rail_pitch,
            brp_height,
            &a2c_samples,
        )?);
    }

    let sag_scene = SagSensitivityScene {
        title: "Fork Dynamic A2C vs. Reachable BRP Angle".into(),
        brp_height,
        a2c_range: (Mm::from_const(475.0), Mm::from_const(515.0)),
        target_angle_band: (p460.brp().brp_angle, p455.brp().brp_angle),
        curves,
        fork_markers: vec![
            ForkMarker {
                label: "Krampus 483".into(),
                dynamic_a2c: Mm::from_const(483.0),
            },
            ForkMarker {
                label: "SID 100 @15% (489.5)".into(),
                dynamic_a2c: Mm::from_const(489.5),
            },
            ForkMarker {
                label: "ENVE 492".into(),
                dynamic_a2c: Mm::from_const(492.0),
            },
            ForkMarker {
                label: "SID 110 @20% (492.5)".into(),
                dynamic_a2c: Mm::from_const(492.5),
            },
            ForkMarker {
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
    }
}
