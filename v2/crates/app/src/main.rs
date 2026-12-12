//! Command-line entrypoint for serving the localhost read-only HTMX workbench
//! (`serve`), solving scenarios to JSON and 1:1 SVG diagrams (`solve`), and
//! validating v2 catalog, survey, and scenario data (`check`).
//!
//! One global flag (`--data <dir>`, defaulting to `v2/data`) selects the data
//! directory. JSON and SVG are intentionally the CLI's only outputs—no Markdown
//! digest, CSV, or JSONL—so there is one machine-readable contract for agents
//! and notebooks without extra renderers, formatter-side ranking judgment, or
//! flattening rules for status-tagged rows, while `serve` provides the
//! human-readable view. `check` fails closed on invalid TOML, broken ID
//! references, invalid provenance, out-of-domain bounds, or an empty scenarios
//! directory.

use std::error::Error;
use std::path::{Path, PathBuf};
use std::process::{Command as ProcessCommand, ExitCode};

mod assets;
mod view;
mod web;

use analysis::{
    ScenarioSceneOptions, StageAnchor, load_scenario_file, load_scenarios_dir, scenario_scene,
    solve,
};
use bike::{LoadState, ViewRegion};
use data::load_data_dir;
use svg::render_scene;

const DEFAULT_DATA_DIR: &str = "v2/data";
const DEFAULT_PORT: u16 = 3000;

#[derive(Debug, PartialEq, Eq)]
enum Command {
    Check {
        data_dir: PathBuf,
    },
    Solve {
        data_dir: PathBuf,
        scenario_path: PathBuf,
        svg_out: Option<PathBuf>,
    },
    Serve {
        data_dir: PathBuf,
        port: u16,
        open: bool,
    },
}

#[derive(Debug, PartialEq, Eq)]
enum ParseAction {
    Run(Command),
    Help,
}

fn usage() -> &'static str {
    "Usage:
  bikegeo [--data <dir>] serve [--port 3000] [--open]
  bikegeo [--data <dir>] solve <scenario.toml> [--svg <out.svg>]
  bikegeo [--data <dir>] check"
}

fn take_flag_value(args: &[String], idx: &mut usize, flag: &str) -> Result<String, String> {
    *idx += 1;
    let value = args
        .get(*idx)
        .ok_or_else(|| format!("missing value for {flag}\n\n{}", usage()))?;
    if value.trim().is_empty() {
        return Err(format!("{flag} value cannot be empty\n\n{}", usage()));
    }
    Ok(value.clone())
}

fn parse_args(args: &[String]) -> Result<ParseAction, String> {
    if args.is_empty() {
        return Err(usage().into());
    }

    let mut data_dir: Option<PathBuf> = None;
    let mut svg_out: Option<PathBuf> = None;
    let mut port: Option<u16> = None;
    let mut open = false;
    let mut subcommand: Option<String> = None;
    let mut positionals: Vec<String> = Vec::new();

    let mut idx = 0;
    while idx < args.len() {
        let arg = args[idx].as_str();
        match arg {
            "--help" | "-h" => return Ok(ParseAction::Help),
            "--data" => {
                if data_dir.is_some() {
                    return Err(format!("duplicate --data flag\n\n{}", usage()));
                }
                let val = take_flag_value(args, &mut idx, "--data")?;
                data_dir = Some(PathBuf::from(val));
            }
            "--svg" => {
                if svg_out.is_some() {
                    return Err(format!("duplicate --svg flag\n\n{}", usage()));
                }
                let val = take_flag_value(args, &mut idx, "--svg")?;
                svg_out = Some(PathBuf::from(val));
            }
            "--port" => {
                if port.is_some() {
                    return Err(format!("duplicate --port flag\n\n{}", usage()));
                }
                let val = take_flag_value(args, &mut idx, "--port")?;
                port = Some(parse_port(&val)?);
            }
            "--open" => {
                if open {
                    return Err(format!("duplicate --open flag\n\n{}", usage()));
                }
                open = true;
            }
            _ if arg.starts_with("--data=") => {
                if data_dir.is_some() {
                    return Err(format!("duplicate --data flag\n\n{}", usage()));
                }
                let val = &arg["--data=".len()..];
                if val.trim().is_empty() {
                    return Err(format!("--data value cannot be empty\n\n{}", usage()));
                }
                data_dir = Some(PathBuf::from(val));
            }
            _ if arg.starts_with("--svg=") => {
                if svg_out.is_some() {
                    return Err(format!("duplicate --svg flag\n\n{}", usage()));
                }
                let val = &arg["--svg=".len()..];
                if val.trim().is_empty() {
                    return Err(format!("--svg value cannot be empty\n\n{}", usage()));
                }
                svg_out = Some(PathBuf::from(val));
            }
            _ if arg.starts_with("--port=") => {
                if port.is_some() {
                    return Err(format!("duplicate --port flag\n\n{}", usage()));
                }
                let val = &arg["--port=".len()..];
                if val.trim().is_empty() {
                    return Err(format!("--port value cannot be empty\n\n{}", usage()));
                }
                port = Some(parse_port(val)?);
            }
            _ if arg.starts_with('-') => {
                return Err(format!("unknown flag {arg:?}\n\n{}", usage()));
            }
            _ => {
                if subcommand.is_none() {
                    subcommand = Some(arg.to_owned());
                } else {
                    positionals.push(arg.to_owned());
                }
            }
        }
        idx += 1;
    }

    let resolved_data_dir = data_dir.unwrap_or_else(|| PathBuf::from(DEFAULT_DATA_DIR));
    let Some(cmd) = subcommand else {
        return Err(usage().into());
    };

    match cmd.as_str() {
        "check" => {
            if svg_out.is_some() {
                return Err(format!(
                    "--svg is only valid with the solve subcommand\n\n{}",
                    usage()
                ));
            }
            if port.is_some() || open {
                return Err(format!(
                    "--port and --open are only valid with the serve subcommand\n\n{}",
                    usage()
                ));
            }
            if let Some(extra) = positionals.first() {
                return Err(format!(
                    "unexpected argument {extra:?} for check\n\n{}",
                    usage()
                ));
            }
            Ok(ParseAction::Run(Command::Check {
                data_dir: resolved_data_dir,
            }))
        }
        "solve" => {
            if port.is_some() || open {
                return Err(format!(
                    "--port and --open are only valid with the serve subcommand\n\n{}",
                    usage()
                ));
            }
            let Some(scenario_raw) = positionals.first() else {
                return Err(format!("solve requires <scenario.toml>\n\n{}", usage()));
            };
            if let Some(extra) = positionals.get(1) {
                return Err(format!(
                    "unexpected extra argument {extra:?} for solve\n\n{}",
                    usage()
                ));
            }
            Ok(ParseAction::Run(Command::Solve {
                data_dir: resolved_data_dir,
                scenario_path: PathBuf::from(scenario_raw),
                svg_out,
            }))
        }
        "serve" => {
            if svg_out.is_some() {
                return Err(format!(
                    "--svg is only valid with the solve subcommand\n\n{}",
                    usage()
                ));
            }
            if let Some(extra) = positionals.first() {
                return Err(format!(
                    "unexpected argument {extra:?} for serve\n\n{}",
                    usage()
                ));
            }
            Ok(ParseAction::Run(Command::Serve {
                data_dir: resolved_data_dir,
                port: port.unwrap_or(DEFAULT_PORT),
                open,
            }))
        }
        _ => Err(format!("unknown subcommand {cmd:?}\n\n{}", usage())),
    }
}

fn parse_port(raw: &str) -> Result<u16, String> {
    raw.parse::<u16>()
        .map_err(|err| format!("invalid --port value {raw:?}: {err}\n\n{}", usage()))
}

fn execute_command(command: Command) -> Result<Option<String>, Box<dyn Error>> {
    match command {
        Command::Check { data_dir } => run_check(&data_dir).map(Some),
        Command::Solve {
            data_dir,
            scenario_path,
            svg_out,
        } => run_solve(&data_dir, &scenario_path, svg_out.as_deref()).map(Some),
        Command::Serve {
            data_dir,
            port,
            open,
        } => {
            run_serve(&data_dir, port, open)?;
            Ok(None)
        }
    }
}

fn run_serve(data_dir: &Path, port: u16, open: bool) -> Result<(), Box<dyn Error>> {
    let runtime = tokio::runtime::Builder::new_multi_thread()
        .enable_all()
        .build()?;
    let data_dir = data_dir.to_path_buf();
    runtime.block_on(async move {
        let listener = tokio::net::TcpListener::bind(("127.0.0.1", port)).await?;
        let local_addr = listener.local_addr()?;
        let url = format!("http://127.0.0.1:{}", local_addr.port());
        println!("{url}");
        if open {
            open_browser(&url);
        }
        axum::serve(listener, web::router(data_dir))
            .with_graceful_shutdown(async {
                let _ = tokio::signal::ctrl_c().await;
            })
            .await?;
        Ok(())
    })
}

fn open_browser(url: &str) {
    #[cfg(target_os = "macos")]
    let launcher = Some("open");
    #[cfg(target_os = "linux")]
    let launcher = Some("xdg-open");
    #[cfg(not(any(target_os = "macos", target_os = "linux")))]
    let launcher: Option<&str> = None;

    if let Some(cmd) = launcher
        && let Err(err) = ProcessCommand::new(cmd).arg(url).spawn()
    {
        eprintln!("warning: could not launch browser via {cmd}: {err}");
    }
}

fn run_check(data_dir: &Path) -> Result<String, Box<dyn Error>> {
    let (catalog, surveys) = load_data_dir(data_dir)?;
    let scenarios = load_scenarios_dir(&data_dir.join("scenarios"), &catalog, &surveys)?;
    let frame_sizes: usize = catalog.frames().iter().map(|f| f.sizes().len()).sum();
    Ok(format!(
        "ok: {} frames ({} sizes), {} forks, {} seatposts, {} stems, {} surveys, {} scenarios",
        catalog.frames().len(),
        frame_sizes,
        catalog.forks().len(),
        catalog.seatposts().len(),
        catalog.stems().len(),
        surveys.len(),
        scenarios.len(),
    ))
}

fn run_solve(
    data_dir: &Path,
    scenario_path: &Path,
    svg_out: Option<&Path>,
) -> Result<String, Box<dyn Error>> {
    let (catalog, surveys) = load_data_dir(data_dir)?;
    let loaded = load_scenario_file(scenario_path, &catalog, &surveys)?;
    let report = solve(&catalog, &surveys, loaded.scenario())?;

    if let Some(out_path) = svg_out {
        if report.rows.is_empty() {
            return Err(format!(
                "cannot write SVG to {}: scenario {:?} returned 0 rows",
                out_path.display(),
                loaded.id(),
            )
            .into());
        }
        let scene = scenario_scene(
            &catalog,
            &report,
            &ScenarioSceneOptions {
                selected_row_key: None,
                anchor: StageAnchor::Bb,
                load: LoadState::Dynamic,
                region: ViewRegion::FullBike,
            },
        )?;
        let svg_text = render_scene(&scene);
        std::fs::write(out_path, svg_text)
            .map_err(|err| format!("writing SVG to {}: {err}", out_path.display()))?;
    }

    Ok(serde_json::to_string_pretty(&report)?)
}

fn run(args: &[String]) -> Result<Option<String>, Box<dyn Error>> {
    match parse_args(args)? {
        ParseAction::Help => Ok(Some(usage().to_owned())),
        ParseAction::Run(cmd) => execute_command(cmd),
    }
}

fn main() -> ExitCode {
    let args: Vec<String> = std::env::args().skip(1).collect();
    match run(&args) {
        Ok(Some(output)) => {
            println!("{output}");
            ExitCode::SUCCESS
        }
        Ok(None) => ExitCode::SUCCESS,
        Err(err) => {
            eprintln!("error: {err}");
            ExitCode::FAILURE
        }
    }
}

#[cfg(test)]
mod tests {
    use std::sync::atomic::{AtomicU64, Ordering};

    use serde_json::Value;

    use super::*;

    static NEXT_TEMP_ID: AtomicU64 = AtomicU64::new(0);

    struct TempDir {
        path: PathBuf,
    }

    impl TempDir {
        fn new(prefix: &str) -> Self {
            let id = NEXT_TEMP_ID.fetch_add(1, Ordering::Relaxed);
            let path = std::env::temp_dir().join(format!("{prefix}-{}-{id}", std::process::id()));
            std::fs::create_dir_all(&path).expect("create temp dir");
            Self { path }
        }

        fn copy_workspace_data() -> Self {
            let temp = Self::new("bikegeo-app-data");
            let src = workspace_data_dir();
            for file in [
                "sources.toml",
                "frames.toml",
                "forks.toml",
                "seatposts.toml",
                "components.toml",
                "surveys.toml",
            ] {
                std::fs::copy(src.join(file), temp.path.join(file)).expect("copy data TOML");
            }
            let scen_dst = temp.path.join("scenarios");
            std::fs::create_dir_all(&scen_dst).expect("create scenarios dir");
            for entry in std::fs::read_dir(src.join("scenarios")).expect("read scenarios dir") {
                let entry = entry.expect("dir entry");
                let path = entry.path();
                if path.extension().and_then(|e| e.to_str()) == Some("toml") {
                    std::fs::copy(&path, scen_dst.join(path.file_name().unwrap()))
                        .expect("copy scenario TOML");
                }
            }
            temp
        }
    }

    impl Drop for TempDir {
        fn drop(&mut self) {
            let _ = std::fs::remove_dir_all(&self.path);
        }
    }

    fn workspace_data_dir() -> PathBuf {
        Path::new(env!("CARGO_MANIFEST_DIR")).join("../../data")
    }

    fn s(items: &[&str]) -> Vec<String> {
        items.iter().map(|v| (*v).to_owned()).collect()
    }

    fn assert_no_json_nulls(value: &Value) {
        match value {
            Value::Null => panic!("unexpected JSON null"),
            Value::Array(items) => items.iter().for_each(assert_no_json_nulls),
            Value::Object(map) => map.values().for_each(assert_no_json_nulls),
            Value::Bool(_) | Value::Number(_) | Value::String(_) => {}
        }
    }

    #[test]
    fn parse_args_accepts_data_before_or_after_subcommand_and_rejects_bad_flags() {
        assert_eq!(
            parse_args(&s(&["--data", "custom/data", "check"])).unwrap(),
            ParseAction::Run(Command::Check {
                data_dir: PathBuf::from("custom/data"),
            })
        );
        assert_eq!(
            parse_args(&s(&["check", "--data", "custom/data"])).unwrap(),
            ParseAction::Run(Command::Check {
                data_dir: PathBuf::from("custom/data"),
            })
        );
        assert_eq!(
            parse_args(&s(&[
                "solve",
                "s.toml",
                "--data=custom/data",
                "--svg",
                "out.svg"
            ]))
            .unwrap(),
            ParseAction::Run(Command::Solve {
                data_dir: PathBuf::from("custom/data"),
                scenario_path: PathBuf::from("s.toml"),
                svg_out: Some(PathBuf::from("out.svg")),
            })
        );
        assert_eq!(
            parse_args(&s(&["--svg=out.svg", "solve", "s.toml"])).unwrap(),
            ParseAction::Run(Command::Solve {
                data_dir: PathBuf::from(DEFAULT_DATA_DIR),
                scenario_path: PathBuf::from("s.toml"),
                svg_out: Some(PathBuf::from("out.svg")),
            })
        );
        assert_eq!(
            parse_args(&s(&["serve"])).unwrap(),
            ParseAction::Run(Command::Serve {
                data_dir: PathBuf::from(DEFAULT_DATA_DIR),
                port: DEFAULT_PORT,
                open: false,
            })
        );
        assert_eq!(
            parse_args(&s(&[
                "--data",
                "custom/data",
                "serve",
                "--port",
                "4123",
                "--open"
            ]))
            .unwrap(),
            ParseAction::Run(Command::Serve {
                data_dir: PathBuf::from("custom/data"),
                port: 4123,
                open: true,
            })
        );
        assert_eq!(
            parse_args(&s(&["serve", "--port=8080"])).unwrap(),
            ParseAction::Run(Command::Serve {
                data_dir: PathBuf::from(DEFAULT_DATA_DIR),
                port: 8080,
                open: false,
            })
        );
        assert_eq!(parse_args(&s(&["--help"])).unwrap(), ParseAction::Help);

        for bad in [
            vec![],
            s(&["unknown"]),
            s(&["--bogus", "check"]),
            s(&["check", "--svg", "out.svg"]),
            s(&["check", "--port", "3000"]),
            s(&["check", "--open"]),
            s(&["check", "extra"]),
            s(&["solve"]),
            s(&["solve", "a.toml", "b.toml"]),
            s(&["solve", "a.toml", "--port", "3000"]),
            s(&["solve", "a.toml", "--open"]),
            s(&["serve", "--svg", "out.svg"]),
            s(&["serve", "extra"]),
            s(&["serve", "--port"]),
            s(&["serve", "--port", "not-a-port"]),
            s(&["serve", "--port=99999"]),
            s(&["serve", "--port", "3000", "--port", "3001"]),
            s(&["serve", "--open", "--open"]),
            s(&["check", "--data"]),
            s(&["solve", "a.toml", "--svg"]),
            s(&["--data", "a", "--data", "b", "check"]),
        ] {
            assert!(parse_args(&bad).is_err(), "expected error for {bad:?}");
        }
    }

    #[test]
    fn cli_check_validates_workspace_and_fails_closed_on_invalid_data() {
        let data_dir = workspace_data_dir();
        let ok = run(&s(&["--data", &data_dir.display().to_string(), "check"]))
            .unwrap()
            .unwrap();
        assert!(ok.contains("scenarios"), "unexpected check output: {ok}");

        // Failing closed: empty scenarios dir or unknown part reference fails check.
        let bad_dir = TempDir::copy_workspace_data();
        std::fs::write(
            bad_dir.path.join("scenarios/bad.toml"),
            r#"
id = "bad"
name = "Bad"
[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0
[fit.target]
kind = "explicit"
brp_height_mm = 750.0
brp_angle_deg = 74.0
hands = { kind = "coupled_to_brp", brp_to_grip_delta_mm = { x_mm = 650.0, y_mm = 20.0 } }
[settings]
spacer_step_mm = 1.0
max_spacers_mm = 30.0
[include]
frame = ["no-such-frame"]
"#,
        )
        .unwrap();
        assert!(
            run(&s(&[
                "check",
                "--data",
                &bad_dir.path.display().to_string()
            ]))
            .is_err()
        );

        // Missing data directory fails cleanly.
        assert!(run(&s(&["check", "--data", "/nonexistent/bikegeo/data"])).is_err());
    }

    #[test]
    fn cli_solve_outputs_valid_null_free_json_and_svg_and_errors_on_zero_rows_svg() {
        let data_dir = workspace_data_dir();
        let data_str = data_dir.display().to_string();
        let tmp = TempDir::new("bikegeo-app-solve");
        let svg_path = tmp.path.join("balanced-460.svg");
        let scenario_path = data_dir.join("scenarios/balanced-460.toml");

        let json = run(&s(&[
            "--data",
            &data_str,
            "solve",
            &scenario_path.display().to_string(),
            "--svg",
            &svg_path.display().to_string(),
        ]))
        .unwrap()
        .unwrap();

        assert!(!json.contains("null"), "CLI JSON contained null:\n{json}");
        let value: Value = serde_json::from_str(&json).unwrap();
        assert_no_json_nulls(&value);
        assert!(
            !value["rows"].as_array().unwrap().is_empty(),
            "expected non-empty rows"
        );

        let svg_text = std::fs::read_to_string(&svg_path).unwrap();
        assert!(svg_text.trim_start().starts_with("<svg"));
        assert!(svg_text.trim_end().ends_with("</svg>"));

        // Zero-row report with --svg must fail cleanly without creating an empty SVG.
        let empty_scen = tmp.path.join("zero.toml");
        std::fs::write(
            &empty_scen,
            r#"
id = "zero"
name = "Zero Rows"
fork_kind = "rigid"
[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0
[fit.target]
kind = "explicit"
brp_height_mm = 750.0
brp_angle_deg = 74.0
hands = { kind = "coupled_to_brp", brp_to_grip_delta_mm = { x_mm = 650.0, y_mm = 20.0 } }
[settings]
spacer_step_mm = 10.0
max_spacers_mm = 30.0
[bounds.stem_length_mm]
min = 500.0
max = 600.0
"#,
        )
        .unwrap();
        let zero_svg = tmp.path.join("zero.svg");
        let zero_err = run(&s(&[
            "solve",
            &empty_scen.display().to_string(),
            "--data",
            &data_str,
            "--svg",
            &zero_svg.display().to_string(),
        ]))
        .unwrap_err();
        assert!(
            zero_err.to_string().contains("0 rows"),
            "unexpected error: {zero_err}"
        );
        assert!(!zero_svg.exists());

        // Without --svg, zero-row report still succeeds and returns valid JSON.
        let zero_json = run(&s(&[
            "solve",
            &empty_scen.display().to_string(),
            "--data",
            &data_str,
        ]))
        .unwrap()
        .unwrap();
        assert!(!zero_json.contains("null"));
        let zero_val: Value = serde_json::from_str(&zero_json).unwrap();
        assert_eq!(zero_val["rows"].as_array().unwrap().len(), 0);

        // Missing scenario path fails cleanly.
        assert!(
            run(&s(&[
                "solve",
                "/nonexistent/bikegeo/missing.toml",
                "--data",
                &data_str
            ]))
            .is_err()
        );
    }
}
