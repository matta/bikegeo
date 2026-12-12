//! End-to-end process tests for the `bikegeo` CLI binary.
#![cfg(not(target_arch = "wasm32"))]

use std::path::{Path, PathBuf};
use std::process::Command;

use serde_json::Value;

fn bikegeo_bin() -> &'static str {
    env!("CARGO_BIN_EXE_bikegeo")
}

fn repo_data_dir() -> PathBuf {
    Path::new(env!("CARGO_MANIFEST_DIR")).join("../../data")
}

struct TempDir {
    path: PathBuf,
}

impl TempDir {
    fn new(name: &str) -> Self {
        let unique = format!(
            "bikegeo-cli-test-{name}-{}-{:?}",
            std::process::id(),
            std::thread::current().id()
        );
        let path = std::env::temp_dir().join(unique);
        let _ = std::fs::remove_dir_all(&path);
        std::fs::create_dir_all(&path).expect("create temp test dir");
        Self { path }
    }
}

impl Drop for TempDir {
    fn drop(&mut self) {
        let _ = std::fs::remove_dir_all(&self.path);
    }
}

fn contains_json_null(value: &Value) -> bool {
    match value {
        Value::Null => true,
        Value::Array(items) => items.iter().any(contains_json_null),
        Value::Object(map) => map.values().any(contains_json_null),
        _ => false,
    }
}

#[test]
fn check_command_succeeds_with_data_flag_before_or_after_subcommand() {
    let data_dir = repo_data_dir();
    let data_str = data_dir.to_str().expect("UTF-8 data dir path");

    for args in [
        [&"--data", &data_str, &"check"],
        [&"check", &"--data", &data_str],
    ] {
        let output = Command::new(bikegeo_bin())
            .args(args)
            .output()
            .expect("spawn bikegeo check");
        assert!(
            output.status.success(),
            "check {args:?} failed: stderr={}",
            String::from_utf8_lossy(&output.stderr)
        );
        let stdout = String::from_utf8(output.stdout).expect("UTF-8 stdout");
        assert!(stdout.starts_with("ok:"), "unexpected stdout: {stdout:?}");
        assert!(
            stdout.contains("scenarios"),
            "unexpected stdout: {stdout:?}"
        );
    }
}

#[test]
fn solve_command_emits_null_free_json_and_optional_svg() {
    let data_dir = repo_data_dir();
    let scenario_path = data_dir.join("scenarios/all-outcomes.toml");
    let tmp = TempDir::new("solve-svg");
    let svg_path = tmp.path.join("report.svg");

    let output = Command::new(bikegeo_bin())
        .arg("--data")
        .arg(&data_dir)
        .arg("solve")
        .arg(&scenario_path)
        .arg("--svg")
        .arg(&svg_path)
        .output()
        .expect("spawn bikegeo solve");
    assert!(
        output.status.success(),
        "solve failed: stderr={}",
        String::from_utf8_lossy(&output.stderr)
    );

    let stdout = String::from_utf8(output.stdout).expect("UTF-8 stdout");
    assert!(
        !stdout.contains(": null"),
        "JSON output must not contain null values: {stdout}"
    );
    let report: Value = serde_json::from_str(&stdout).expect("stdout must be valid JSON");
    assert!(
        !contains_json_null(&report),
        "JSON tree must not contain any Value::Null: {report}"
    );
    let rows = report["rows"].as_array().expect("rows array");
    assert!(!rows.is_empty(), "expected non-empty rows for all-outcomes");
    let returned_rows = report["funnel"]["returned_rows"]
        .as_u64()
        .expect("funnel.returned_rows integer");
    assert_eq!(returned_rows as usize, rows.len());

    let svg_text = std::fs::read_to_string(&svg_path).expect("read rendered SVG");
    let trimmed = svg_text.trim();
    assert!(trimmed.starts_with("<svg"), "expected <svg header");
    assert!(trimmed.ends_with("</svg>"), "expected </svg> footer");
    assert!(trimmed.contains("viewBox="), "expected viewBox attribute");
}

#[test]
fn solve_zero_rows_with_svg_fails_without_writing_file() {
    let data_dir = repo_data_dir();
    let tmp = TempDir::new("zero-svg");
    let zero_scenario = tmp.path.join("zero.toml");
    let svg_path = tmp.path.join("zero.svg");

    std::fs::write(
        &zero_scenario,
        r#"
id = "zero"
name = "Zero CLI Rows"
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
    .expect("write zero.toml");

    let output = Command::new(bikegeo_bin())
        .arg("solve")
        .arg(&zero_scenario)
        .arg("--data")
        .arg(&data_dir)
        .arg("--svg")
        .arg(&svg_path)
        .output()
        .expect("spawn bikegeo solve on zero rows");
    assert!(
        !output.status.success(),
        "expected failure when requesting --svg on zero-row report"
    );
    let stderr = String::from_utf8_lossy(&output.stderr);
    assert!(stderr.contains("0 rows"), "unexpected stderr: {stderr}");
    assert!(
        !svg_path.exists(),
        "zero-row --svg failure must not leave an output file"
    );
}

#[test]
fn invalid_cli_invocations_and_missing_paths_exit_nonzero() {
    let tmp = TempDir::new("bad-cli");
    let missing_dir = tmp.path.join("does-not-exist");
    let missing_scen = tmp.path.join("missing.toml");

    let cases: Vec<Vec<String>> = vec![
        vec![],
        vec!["bogus".into()],
        vec!["check".into(), "--svg".into(), "out.svg".into()],
        vec!["solve".into()],
        vec![
            "--data".into(),
            missing_dir.display().to_string(),
            "check".into(),
        ],
        vec![
            "--data".into(),
            repo_data_dir().display().to_string(),
            "solve".into(),
            missing_scen.display().to_string(),
        ],
    ];

    for args in cases {
        let output = Command::new(bikegeo_bin())
            .args(&args)
            .output()
            .expect("spawn bikegeo bad args");
        assert!(
            !output.status.success(),
            "expected non-zero exit for args={args:?}, stdout={}",
            String::from_utf8_lossy(&output.stdout)
        );
        assert!(
            !output.stderr.is_empty(),
            "expected diagnostic message on stderr for args={args:?}"
        );
    }
}

#[test]
fn check_command_rejects_scenario_omitting_fork_sag_when_suspension_forks_match() {
    let src_data = repo_data_dir();
    let tmp = TempDir::new("check-missing-sag");
    let scenarios_dir = tmp.path.join("scenarios");
    std::fs::create_dir_all(&scenarios_dir).expect("create temp scenarios dir");

    for file in [
        "sources.toml",
        "frames.toml",
        "forks.toml",
        "seatposts.toml",
        "components.toml",
        "surveys.toml",
    ] {
        std::fs::copy(src_data.join(file), tmp.path.join(file)).expect("copy fixture TOML");
    }

    std::fs::write(
        scenarios_dir.join("missing-sag.toml"),
        r#"
id = "missing-sag"
name = "Missing Fork Sag"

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
"#,
    )
    .expect("write missing-sag.toml");

    let output = Command::new(bikegeo_bin())
        .arg("--data")
        .arg(&tmp.path)
        .arg("check")
        .output()
        .expect("spawn bikegeo check");
    assert!(
        !output.status.success(),
        "expected bikegeo check to fail when suspension forks match without fork_sag_pct, stdout={}",
        String::from_utf8_lossy(&output.stdout)
    );
    let stderr = String::from_utf8_lossy(&output.stderr);
    assert!(
        stderr.contains("fork_sag_pct"),
        "expected stderr to mention fork_sag_pct, got: {stderr}"
    );
}

#[test]
fn help_flags_exit_zero_and_print_usage() {
    for flag in ["--help", "-h"] {
        let output = Command::new(bikegeo_bin())
            .arg(flag)
            .output()
            .expect("spawn bikegeo help");
        assert!(
            output.status.success(),
            "{flag} failed: stderr={}",
            String::from_utf8_lossy(&output.stderr)
        );
        assert!(
            output.stderr.is_empty(),
            "expected empty stderr for {flag}, got: {}",
            String::from_utf8_lossy(&output.stderr)
        );
        let stdout = String::from_utf8(output.stdout).expect("UTF-8 stdout");
        assert!(
            stdout.contains("Usage:"),
            "missing Usage header: {stdout:?}"
        );
        assert!(
            stdout.contains("check"),
            "missing check subcommand: {stdout:?}"
        );
        assert!(
            stdout.contains("solve"),
            "missing solve subcommand: {stdout:?}"
        );
    }
}

#[test]
fn solve_height_out_of_range_only_with_svg_writes_valid_svg() {
    let data_dir = repo_data_dir();
    let tmp = TempDir::new("height-miss-svg");
    let scenario_path = tmp.path.join("height-miss.toml");
    let svg_path = tmp.path.join("height-miss.svg");

    std::fs::write(
        &scenario_path,
        r#"
id = "height-miss"
name = "Height Out Of Range"
fork_kind = "rigid"

[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0

[fit.target]
kind = "explicit"
brp_height_mm = 1200.0
brp_angle_deg = 74.0
hands = { kind = "coupled_to_brp", brp_to_grip_delta_mm = { x_mm = 650.0, y_mm = 20.0 } }

[settings]
spacer_step_mm = 10.0
max_spacers_mm = 30.0
"#,
    )
    .expect("write height-miss.toml");

    let output = Command::new(bikegeo_bin())
        .arg("--data")
        .arg(&data_dir)
        .arg("solve")
        .arg(&scenario_path)
        .arg("--svg")
        .arg(&svg_path)
        .output()
        .expect("spawn bikegeo solve on height-miss scenario");
    assert!(
        output.status.success(),
        "solve failed: stderr={}",
        String::from_utf8_lossy(&output.stderr)
    );

    let stdout = String::from_utf8(output.stdout).expect("UTF-8 stdout");
    let report: Value = serde_json::from_str(&stdout).expect("stdout must be valid JSON");
    assert!(
        !contains_json_null(&report),
        "JSON tree must not contain any Value::Null: {report}"
    );
    let rows = report["rows"].as_array().expect("rows array");
    assert!(!rows.is_empty(), "expected non-empty HeightOutOfRange rows");
    assert!(
        rows.iter()
            .all(|row| row["status"] == "height_out_of_range"),
        "expected every row to be height_out_of_range"
    );

    let svg_text = std::fs::read_to_string(&svg_path).expect("read rendered SVG");
    let trimmed = svg_text.trim();
    assert!(trimmed.starts_with("<svg"), "expected <svg header");
    assert!(trimmed.ends_with("</svg>"), "expected </svg> footer");
    assert!(trimmed.contains("viewBox="), "expected viewBox attribute");
}

#[test]
fn solve_with_unwritable_svg_path_exits_nonzero() {
    let data_dir = repo_data_dir();
    let scenario_path = data_dir.join("scenarios/balanced-460.toml");
    let tmp = TempDir::new("unwritable-svg");
    let missing_parent_svg = tmp.path.join("no-such-dir/out.svg");

    for bad_svg_path in [tmp.path.as_path(), missing_parent_svg.as_path()] {
        let output = Command::new(bikegeo_bin())
            .arg("--data")
            .arg(&data_dir)
            .arg("solve")
            .arg(&scenario_path)
            .arg("--svg")
            .arg(bad_svg_path)
            .output()
            .expect("spawn bikegeo solve with unwritable --svg");
        assert!(
            !output.status.success(),
            "expected non-zero exit for --svg {}",
            bad_svg_path.display()
        );
        let stderr = String::from_utf8_lossy(&output.stderr);
        assert!(
            stderr.contains("writing SVG to"),
            "expected SVG write diagnostic on stderr for {}, got: {stderr}",
            bad_svg_path.display()
        );
    }
}
