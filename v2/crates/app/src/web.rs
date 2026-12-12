//! Stateless read-only (`GET`-only) `axum` + `maud` + HTMX workbench router.
//!
//! Holds only the read-only `data_dir: PathBuf` in router state and reloads
//! catalog, surveys, and `scenarios/*.toml` from disk on every request so
//! external TOML edits appear immediately on browser refresh. Scenarios are
//! authored on disk rather than edited in the browser, and distinct scenarios
//! or builds are compared across separate browser tabs.
//!
//! `GET /` redirects (`303 See Other`) to `/workbench?scenario=<first_id>`.
//! `GET /workbench` strictly decodes `scenario`, optional `selected` (defaulting
//! to `rows[0]` when omitted and rejecting unknown keys), `anchor`, `load`, and
//! `crop`, rejecting unknown or duplicate query parameters. Routes always return
//! a complete HTML document with no `HX-Request` branching—HTMX extracts and
//! swaps `#workbench` client-side (`hx-select="#workbench"`) so browser Back,
//! reload, and no-JS navigation behave identically.

use std::fmt::Write as _;
use std::path::{Path, PathBuf};

use analysis::{ScenarioSceneOptions, StageAnchor, load_scenarios_dir, scenario_scene, solve};
use axum::Router;
use axum::extract::{RawQuery, State};
use axum::http::header::{CONTENT_TYPE, LOCATION};
use axum::http::{HeaderValue, StatusCode};
use axum::response::{IntoResponse, Response};
use axum::routing::get;
use bike::{LoadState, ViewRegion};
use data::load_data_dir;
use svg::render_scene;

use crate::assets::{HTMX_JS, WORKBENCH_CSS};
use crate::view::{WorkbenchPage, render_error_page, render_workbench};

const HTML_CONTENT_TYPE: &str = "text/html; charset=utf-8";
const CSS_CONTENT_TYPE: &str = "text/css; charset=utf-8";
const JS_CONTENT_TYPE: &str = "application/javascript; charset=utf-8";

#[derive(Clone, Debug, PartialEq, Eq)]
pub(crate) struct WorkbenchQuery {
    pub scenario: String,
    pub selected: Option<String>,
    pub anchor: StageAnchor,
    pub load: LoadState,
    pub crop: ViewRegion,
}

/// Builds the strictly read-only (`GET`-only) workbench [`Router`].
pub(crate) fn router(data_dir: PathBuf) -> Router {
    Router::new()
        .route("/", get(index_redirect))
        .route("/workbench", get(workbench_page))
        .route("/assets/workbench.css", get(serve_css))
        .route("/assets/htmx.min.js", get(serve_htmx))
        .with_state(data_dir)
}

pub(crate) fn workbench_url(
    scenario: &str,
    selected: Option<&str>,
    anchor: StageAnchor,
    load: LoadState,
    crop: ViewRegion,
) -> String {
    let mut url = String::from("/workbench?scenario=");
    percent_encode_into(scenario, &mut url);
    if let Some(key) = selected {
        url.push_str("&selected=");
        percent_encode_into(key, &mut url);
    }
    url.push_str("&anchor=");
    url.push_str(anchor_param(anchor));
    url.push_str("&load=");
    url.push_str(load_param(load));
    url.push_str("&crop=");
    url.push_str(crop_param(crop));
    url
}

const fn anchor_param(anchor: StageAnchor) -> &'static str {
    match anchor {
        StageAnchor::Bb => "bb",
        StageAnchor::Saddle => "saddle",
        StageAnchor::Ground => "ground",
    }
}

const fn load_param(load: LoadState) -> &'static str {
    match load {
        LoadState::Dynamic => "dynamic",
        LoadState::Static => "static",
    }
}

const fn crop_param(crop: ViewRegion) -> &'static str {
    match crop {
        ViewRegion::FullBike => "full",
        ViewRegion::SaddleEnvelope => "saddle",
        ViewRegion::CockpitEnvelope => "cockpit",
    }
}

fn percent_encode_into(input: &str, out: &mut String) {
    for byte in input.bytes() {
        if byte.is_ascii_alphanumeric() || matches!(byte, b'-' | b'_' | b'.' | b'~') {
            out.push(char::from(byte));
        } else {
            let _ = write!(out, "%{byte:02X}");
        }
    }
}

fn percent_decode(raw: &str) -> Result<String, String> {
    let bytes = raw.as_bytes();
    let mut decoded = Vec::with_capacity(bytes.len());
    let mut idx = 0;
    while idx < bytes.len() {
        match bytes[idx] {
            b'+' => {
                decoded.push(b' ');
                idx += 1;
            }
            b'%' => {
                if idx + 2 >= bytes.len() {
                    return Err(format!("truncated percent-escape in {raw:?}"));
                }
                let hi = hex_nibble(bytes[idx + 1])
                    .ok_or_else(|| format!("invalid hex escape in {raw:?}"))?;
                let lo = hex_nibble(bytes[idx + 2])
                    .ok_or_else(|| format!("invalid hex escape in {raw:?}"))?;
                decoded.push((hi << 4) | lo);
                idx += 3;
            }
            other => {
                decoded.push(other);
                idx += 1;
            }
        }
    }
    String::from_utf8(decoded).map_err(|_| format!("non-UTF-8 percent-encoded string {raw:?}"))
}

const fn hex_nibble(byte: u8) -> Option<u8> {
    match byte {
        b'0'..=b'9' => Some(byte - b'0'),
        b'a'..=b'f' => Some(byte - b'a' + 10),
        b'A'..=b'F' => Some(byte - b'A' + 10),
        _ => None,
    }
}

fn parse_workbench_query(raw: Option<&str>) -> Result<WorkbenchQuery, String> {
    let raw_str = raw.unwrap_or("");
    if raw_str.is_empty() {
        return Err("missing required query parameter `scenario`".into());
    }

    let mut scenario: Option<String> = None;
    let mut selected: Option<String> = None;
    let mut anchor: Option<StageAnchor> = None;
    let mut load: Option<LoadState> = None;
    let mut crop: Option<ViewRegion> = None;

    for pair in raw_str.split('&') {
        if pair.is_empty() {
            return Err("empty query segment".into());
        }
        let Some((raw_key, raw_val)) = pair.split_once('=') else {
            return Err(format!("query parameter {pair:?} is missing `=`"));
        };
        let key = percent_decode(raw_key)?;
        let val = percent_decode(raw_val)?;
        match key.as_str() {
            "scenario" => {
                if scenario.is_some() {
                    return Err("duplicate query parameter `scenario`".into());
                }
                if val.trim().is_empty() {
                    return Err("query parameter `scenario` cannot be empty".into());
                }
                scenario = Some(val);
            }
            "selected" => {
                if selected.is_some() {
                    return Err("duplicate query parameter `selected`".into());
                }
                if val.trim().is_empty() {
                    return Err("query parameter `selected` cannot be empty".into());
                }
                selected = Some(val);
            }
            "anchor" => {
                if anchor.is_some() {
                    return Err("duplicate query parameter `anchor`".into());
                }
                anchor = Some(match val.as_str() {
                    "bb" => StageAnchor::Bb,
                    "saddle" => StageAnchor::Saddle,
                    "ground" => StageAnchor::Ground,
                    _ => {
                        return Err(format!(
                            "invalid `anchor` value {val:?}; expected bb, saddle, or ground"
                        ));
                    }
                });
            }
            "load" => {
                if load.is_some() {
                    return Err("duplicate query parameter `load`".into());
                }
                load = Some(match val.as_str() {
                    "dynamic" => LoadState::Dynamic,
                    "static" => LoadState::Static,
                    _ => {
                        return Err(format!(
                            "invalid `load` value {val:?}; expected dynamic or static"
                        ));
                    }
                });
            }
            "crop" => {
                if crop.is_some() {
                    return Err("duplicate query parameter `crop`".into());
                }
                crop = Some(match val.as_str() {
                    "full" => ViewRegion::FullBike,
                    "saddle" => ViewRegion::SaddleEnvelope,
                    "cockpit" => ViewRegion::CockpitEnvelope,
                    _ => {
                        return Err(format!(
                            "invalid `crop` value {val:?}; expected full, saddle, or cockpit"
                        ));
                    }
                });
            }
            _ => {
                return Err(format!("unknown query parameter {key:?}"));
            }
        }
    }

    let Some(scenario) = scenario else {
        return Err("missing required query parameter `scenario`".into());
    };

    Ok(WorkbenchQuery {
        scenario,
        selected,
        anchor: anchor.unwrap_or(StageAnchor::Bb),
        load: load.unwrap_or(LoadState::Dynamic),
        crop: crop.unwrap_or(ViewRegion::FullBike),
    })
}

fn html_response(status: StatusCode, body: String) -> Response {
    (status, [(CONTENT_TYPE, HTML_CONTENT_TYPE)], body).into_response()
}

fn error_response(status: StatusCode, title: &str, message: &str) -> Response {
    html_response(status, render_error_page(title, message).into_string())
}

async fn serve_css() -> impl IntoResponse {
    (
        StatusCode::OK,
        [(CONTENT_TYPE, CSS_CONTENT_TYPE)],
        WORKBENCH_CSS,
    )
}

async fn serve_htmx() -> impl IntoResponse {
    (StatusCode::OK, [(CONTENT_TYPE, JS_CONTENT_TYPE)], HTMX_JS)
}

async fn run_blocking_response<F>(task: F) -> Response
where
    F: FnOnce() -> Response + Send + 'static,
{
    match tokio::task::spawn_blocking(task).await {
        Ok(response) => response,
        Err(err) => error_response(
            StatusCode::INTERNAL_SERVER_ERROR,
            "Internal Server Error",
            &format!("Workbench blocking task failed: {err}"),
        ),
    }
}

async fn index_redirect(State(data_dir): State<PathBuf>) -> Response {
    run_blocking_response(move || build_index_redirect(&data_dir)).await
}

fn build_index_redirect(data_dir: &Path) -> Response {
    let (catalog, surveys) = match load_data_dir(data_dir) {
        Ok(loaded) => loaded,
        Err(err) => {
            return error_response(
                StatusCode::INTERNAL_SERVER_ERROR,
                "Data Load Error",
                &format!(
                    "Failed to load catalog/surveys from {}: {err}",
                    data_dir.display()
                ),
            );
        }
    };

    let scenarios_dir = data_dir.join("scenarios");
    let scenarios = match load_scenarios_dir(&scenarios_dir, &catalog, &surveys) {
        Ok(list) => list,
        Err(err) => {
            return error_response(
                StatusCode::INTERNAL_SERVER_ERROR,
                "Scenario Load Error",
                &format!(
                    "Failed to load scenarios from {}: {err}",
                    scenarios_dir.display()
                ),
            );
        }
    };

    let Some(first) = scenarios.first() else {
        return error_response(
            StatusCode::INTERNAL_SERVER_ERROR,
            "No Scenarios Found",
            &format!("No scenario files found in {}", scenarios_dir.display()),
        );
    };

    let mut location = String::from("/workbench?scenario=");
    percent_encode_into(first.id(), &mut location);
    match HeaderValue::from_str(&location) {
        Ok(header_val) => (StatusCode::SEE_OTHER, [(LOCATION, header_val)]).into_response(),
        Err(err) => error_response(
            StatusCode::INTERNAL_SERVER_ERROR,
            "Invalid Redirect Location",
            &format!("Could not encode redirect location {location:?}: {err}"),
        ),
    }
}

async fn workbench_page(
    State(data_dir): State<PathBuf>,
    RawQuery(raw_query): RawQuery,
) -> Response {
    let query = match parse_workbench_query(raw_query.as_deref()) {
        Ok(parsed) => parsed,
        Err(msg) => return error_response(StatusCode::BAD_REQUEST, "400 Bad Request", &msg),
    };

    run_blocking_response(move || build_workbench_page(&data_dir, &query)).await
}

fn build_workbench_page(data_dir: &Path, query: &WorkbenchQuery) -> Response {
    let (catalog, surveys) = match load_data_dir(data_dir) {
        Ok(loaded) => loaded,
        Err(err) => {
            return error_response(
                StatusCode::INTERNAL_SERVER_ERROR,
                "Data Load Error",
                &format!(
                    "Failed to load catalog/surveys from {}: {err}",
                    data_dir.display()
                ),
            );
        }
    };

    let scenarios_dir = data_dir.join("scenarios");
    let scenarios = match load_scenarios_dir(&scenarios_dir, &catalog, &surveys) {
        Ok(list) => list,
        Err(err) => {
            return error_response(
                StatusCode::INTERNAL_SERVER_ERROR,
                "Scenario Load Error",
                &format!(
                    "Failed to load scenarios from {}: {err}",
                    scenarios_dir.display()
                ),
            );
        }
    };

    let Some(active) = scenarios.iter().find(|s| s.id() == query.scenario) else {
        return error_response(
            StatusCode::NOT_FOUND,
            "404 Scenario Not Found",
            &format!("Unknown scenario {:?}", query.scenario),
        );
    };

    let report = match solve(&catalog, &surveys, active.scenario()) {
        Ok(report) => report,
        Err(err) => {
            return error_response(
                StatusCode::INTERNAL_SERVER_ERROR,
                "Solver Error",
                &format!("Failed to solve scenario {:?}: {err}", active.id()),
            );
        }
    };

    let selected_row = if report.rows.is_empty() {
        if let Some(key) = &query.selected {
            return error_response(
                StatusCode::BAD_REQUEST,
                "400 Bad Request",
                &format!(
                    "unknown `selected` row_key {key:?}: scenario {:?} returned 0 rows",
                    active.id()
                ),
            );
        }
        None
    } else if let Some(key) = &query.selected {
        let Some(row) = report.rows.iter().find(|r| r.row_key() == key) else {
            return error_response(
                StatusCode::BAD_REQUEST,
                "400 Bad Request",
                &format!(
                    "unknown `selected` row_key {key:?} for scenario {:?}",
                    active.id()
                ),
            );
        };
        Some(row)
    } else {
        report.rows.first()
    };

    let svg_markup = if let Some(row) = selected_row {
        let options = ScenarioSceneOptions {
            selected_row_key: Some(row.row_key().to_owned()),
            anchor: query.anchor,
            load: query.load,
            region: query.crop,
        };
        match scenario_scene(&catalog, &report, &options) {
            Ok(scene) => Some(render_scene(&scene)),
            Err(err) => {
                return error_response(
                    StatusCode::INTERNAL_SERVER_ERROR,
                    "Diagram Render Error",
                    &format!(
                        "Failed to build scene for scenario {:?}: {err}",
                        active.id()
                    ),
                );
            }
        }
    } else {
        None
    };

    let markup = render_workbench(&WorkbenchPage {
        catalog: &catalog,
        scenarios: &scenarios,
        active,
        report: &report,
        selected_row,
        svg_markup: svg_markup.as_deref(),
        query,
    });

    html_response(StatusCode::OK, markup.into_string())
}

#[cfg(test)]
mod tests {
    use std::collections::BTreeSet;
    use std::path::Path;
    use std::sync::atomic::{AtomicU64, Ordering};

    use analysis::{RowStatus, load_scenarios_dir, solve};
    use axum::body::{Body, to_bytes};
    use axum::http::{Method, Request};
    use data::load_data_dir;
    use tower::ServiceExt;

    use super::*;

    static NEXT_WEB_TEMP_ID: AtomicU64 = AtomicU64::new(0);

    const COMPACT_ALL_OUTCOMES_TOML: &str = r#"
id = "all-outcomes"
name = "Balanced 460 mm (compact all outcomes)"
distinct_by = "per_frame_size_and_seatpost"
order_by = [{ axis = "grip_oval_r", direction = "asc" }]

[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0

[fit.target]
kind = "survey"
survey = "fenrir-2026-11-30"
trial = "460mm"
hands = { kind = "coupled_to_brp" }

[settings]
spacer_step_mm = 10.0
max_spacers_mm = 30.0
fork_sag_pct = 15.0

[settings.grip_oval]
semi_minor_mm = 10.0
semi_major_mm = 20.0
major_axis_heading_deg = 60.0

[maker]
seatpost = "product"

[include]
frame = ["otso-fenrir-stainless-rear", "surly-krampus"]
size = ["S", "L", "XL"]
fork = ["rockshox-sid-d1-110", "enve_mountain_boost-490x44"]
seatpost = ["redshift_shockstop_pro", "redshift_shockstop_pro_drop_best"]
stem = ["stem-market/70x+0", "stem-market/80x+0", "stem-market/80x+6", "stem-market/90x+6"]
"#;

    const COMPACT_BALANCED_460_TOML: &str = r#"
id = "balanced-460"
name = "Balanced 460 mm (compact)"
status = ["reached", "hands_out_of_range", "rear_limit"]
distinct_by = "per_frame_size_and_seatpost"
order_by = [{ axis = "grip_oval_r", direction = "asc" }]

[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0

[fit.target]
kind = "survey"
survey = "fenrir-2026-11-30"
trial = "460mm"
hands = { kind = "coupled_to_brp" }

[settings]
spacer_step_mm = 10.0
max_spacers_mm = 30.0
fork_sag_pct = 15.0

[settings.grip_oval]
semi_minor_mm = 10.0
semi_major_mm = 20.0
major_axis_heading_deg = 60.0

[maker]
seatpost = "product"

[include]
frame = ["otso-fenrir-stainless-rear", "surly-krampus"]
size = ["S", "L", "XL"]
fork = ["rockshox-sid-d1-110", "enve_mountain_boost-490x44"]
seatpost = ["redshift_shockstop_pro", "redshift_shockstop_pro_drop_best"]
stem = ["stem-market/70x+0", "stem-market/80x+0", "stem-market/80x+6", "stem-market/90x+6"]
"#;

    const COMPACT_TRIAL_455_TOML: &str = r#"
id = "trial-455-coupled"
name = "455 mm trial (compact)"
status = ["reached", "hands_out_of_range", "rear_limit"]
distinct_by = "per_frame_size_and_seatpost"
order_by = [{ axis = "grip_oval_r", direction = "asc" }]

[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0

[fit.target]
kind = "survey"
survey = "fenrir-2026-11-30"
trial = "455mm"
hands = { kind = "coupled_to_brp" }

[settings]
spacer_step_mm = 10.0
max_spacers_mm = 30.0
fork_sag_pct = 15.0

[settings.grip_oval]
semi_minor_mm = 10.0
semi_major_mm = 20.0
major_axis_heading_deg = 60.0

[maker]
seatpost = "product"

[include]
frame = ["otso-fenrir-stainless-rear", "surly-krampus"]
size = ["S", "L", "XL"]
fork = ["rockshox-sid-d1-110", "enve_mountain_boost-490x44"]
seatpost = ["redshift_shockstop_pro", "redshift_shockstop_pro_drop_best"]
stem = ["stem-market/70x+0", "stem-market/80x+0", "stem-market/80x+6", "stem-market/90x+6"]
"#;

    const ZERO_ROWS_FIXTURE_TOML: &str = r#"
id = "zero-rows-fixture"
name = "Zero Rows Fixture"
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

[include]
frame = ["surly-krampus"]
size = ["XL"]
fork = ["surly_krampus_483"]
seatpost = ["redshift_shockstop_pro"]
stem = ["stem-market/80x+0"]

[bounds.stem_length_mm]
min = 500.0
max = 600.0
"#;

    const HANDS_MISS_FIXTURE_TOML: &str = r#"
id = "hands-miss-fixture"
name = "Hands Miss Fixture"
status = ["hands_out_of_range"]
distinct_by = "per_frame_size"
order_by = [{ axis = "grip_oval_r", direction = "asc" }]

[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0

[fit.target]
kind = "survey"
survey = "fenrir-2026-11-30"
trial = "460mm"
hands = { kind = "coupled_to_brp" }

[settings]
spacer_step_mm = 10.0
max_spacers_mm = 30.0
fork_sag_pct = 15.0

[settings.grip_oval]
semi_minor_mm = 0.5
semi_major_mm = 0.5
major_axis_heading_deg = 0.0

[include]
frame = ["surly-krampus"]
size = ["XL"]
fork = ["enve_mountain_boost-490x44"]
seatpost = ["redshift_shockstop_pro"]
stem = ["stem-market/80x+0"]
"#;

    struct TempDataDir {
        path: PathBuf,
    }

    impl TempDataDir {
        fn compact_starter_fixtures() -> Self {
            let id = NEXT_WEB_TEMP_ID.fetch_add(1, Ordering::Relaxed);
            let path =
                std::env::temp_dir().join(format!("bikegeo-web-test-{}-{id}", std::process::id()));
            std::fs::create_dir_all(&path).expect("create temp dir");
            let src = workspace_data_dir();
            for file in [
                "sources.toml",
                "frames.toml",
                "forks.toml",
                "seatposts.toml",
                "components.toml",
                "surveys.toml",
            ] {
                std::fs::copy(src.join(file), path.join(file)).expect("copy data file");
            }
            let scen_dst = path.join("scenarios");
            std::fs::create_dir_all(&scen_dst).expect("create scenarios dir");
            let dir = Self { path };
            dir.write_scenario("all-outcomes.toml", COMPACT_ALL_OUTCOMES_TOML);
            dir.write_scenario("balanced-460.toml", COMPACT_BALANCED_460_TOML);
            dir.write_scenario("trial-455-coupled.toml", COMPACT_TRIAL_455_TOML);
            dir
        }

        fn write_scenario(&self, file_name: &str, toml: &str) {
            std::fs::write(self.path.join("scenarios").join(file_name), toml)
                .expect("write scenario fixture");
        }
    }

    impl Drop for TempDataDir {
        fn drop(&mut self) {
            let _ = std::fs::remove_dir_all(&self.path);
        }
    }

    fn workspace_data_dir() -> PathBuf {
        Path::new(env!("CARGO_MANIFEST_DIR")).join("../../data")
    }

    async fn send_request(
        app: &Router,
        method: Method,
        uri: &str,
    ) -> (StatusCode, String, Option<String>, Option<String>) {
        let req = Request::builder()
            .method(method)
            .uri(uri)
            .body(Body::empty())
            .expect("build request");
        let resp = app.clone().oneshot(req).await.expect("oneshot response");
        let status = resp.status();
        let content_type = resp
            .headers()
            .get(CONTENT_TYPE)
            .and_then(|v| v.to_str().ok())
            .map(str::to_owned);
        let location = resp
            .headers()
            .get(LOCATION)
            .and_then(|v| v.to_str().ok())
            .map(str::to_owned);
        let bytes = to_bytes(resp.into_body(), 8 * 1024 * 1024)
            .await
            .expect("read body");
        let body = String::from_utf8(bytes.to_vec()).expect("utf-8 body");
        (status, body, content_type, location)
    }

    async fn get_response(
        app: &Router,
        uri: &str,
    ) -> (StatusCode, String, Option<String>, Option<String>) {
        send_request(app, Method::GET, uri).await
    }

    fn extract_workbench_hrefs(html: &str) -> Vec<String> {
        let mut links = Vec::new();
        let needle = "href=\"/workbench?";
        let mut rest = html;
        while let Some(pos) = rest.find(needle) {
            let after_quote = &rest[pos + "href=\"".len()..];
            let Some(end) = after_quote.find('"') else {
                break;
            };
            let raw_href = &after_quote[..end];
            links.push(raw_href.replace("&amp;", "&"));
            rest = &after_quote[end + 1..];
        }
        links
    }

    fn slice_between<'a>(haystack: &'a str, start_marker: &str, end_marker: &str) -> &'a str {
        let start = haystack
            .find(start_marker)
            .unwrap_or_else(|| panic!("missing start marker {start_marker:?}"));
        let after = &haystack[start..];
        let end = after
            .find(end_marker)
            .unwrap_or_else(|| panic!("missing end marker {end_marker:?} after {start_marker:?}"));
        &after[..end + end_marker.len()]
    }

    fn assert_full_workbench_doc(body: &str, expect_svg: bool) {
        assert!(
            body.starts_with("<!DOCTYPE html>"),
            "expected full HTML document"
        );
        assert!(body.contains("id=\"workbench\""), "missing #workbench");
        assert!(
            body.contains("hx-select=\"#workbench\""),
            "missing hx-select=#workbench"
        );
        assert!(
            !body.contains("hx-swap-oob"),
            "forbidden hx-swap-oob found in HTML"
        );
        if expect_svg {
            assert!(
                body.contains("<svg ") && body.contains("</svg>"),
                "expected valid inline <svg> diagram"
            );
        }
    }

    #[tokio::test]
    async fn root_redirects_and_static_assets_serve_expected_headers() {
        let data_dir = workspace_data_dir();
        let app = router(data_dir.clone());

        let (catalog, surveys) = load_data_dir(&data_dir).unwrap();
        let scenarios =
            load_scenarios_dir(&data_dir.join("scenarios"), &catalog, &surveys).unwrap();
        let expected_first = scenarios[0].id();

        let (status, _body, _ct, location) = get_response(&app, "/").await;
        assert_eq!(status, StatusCode::SEE_OTHER);
        assert_eq!(
            location.as_deref(),
            Some(format!("/workbench?scenario={expected_first}").as_str())
        );

        let (css_status, css_body, css_ct, _) = get_response(&app, "/assets/workbench.css").await;
        assert_eq!(css_status, StatusCode::OK);
        assert_eq!(css_ct.as_deref(), Some(CSS_CONTENT_TYPE));
        assert!(css_body.contains(".wb-shell"));

        let (js_status, js_body, js_ct, _) = get_response(&app, "/assets/htmx.min.js").await;
        assert_eq!(js_status, StatusCode::OK);
        assert_eq!(js_ct.as_deref(), Some(JS_CONTENT_TYPE));
        assert!(js_body.contains("htmx"));
    }

    #[tokio::test]
    async fn workspace_starter_scenarios_smoke_test() {
        let app = router(workspace_data_dir());

        let (status, _, _, location) = get_response(&app, "/").await;
        assert_eq!(status, StatusCode::SEE_OTHER);
        assert_eq!(
            location.as_deref(),
            Some("/workbench?scenario=all-outcomes")
        );

        let (all_res, balanced_res, trial_res) = tokio::join!(
            get_response(&app, "/workbench?scenario=all-outcomes"),
            get_response(&app, "/workbench?scenario=balanced-460"),
            get_response(&app, "/workbench?scenario=trial-455-coupled"),
        );

        for (scenario_id, (st, html, ct, _)) in [
            ("all-outcomes", all_res),
            ("balanced-460", balanced_res),
            ("trial-455-coupled", trial_res),
        ] {
            assert_eq!(st, StatusCode::OK, "starter scenario failed: {scenario_id}");
            assert_eq!(ct.as_deref(), Some(HTML_CONTENT_TYPE));
            assert_full_workbench_doc(&html, true);
        }
    }

    #[tokio::test]
    async fn initial_workbench_links_all_round_trip_without_js() {
        let temp = TempDataDir::compact_starter_fixtures();
        let app = router(temp.path.clone());

        let (_, _, _, location) = get_response(&app, "/").await;
        let start_url = location.expect("redirect location");
        let (status, body, ct, _) = get_response(&app, &start_url).await;
        assert_eq!(status, StatusCode::OK);
        assert_eq!(ct.as_deref(), Some(HTML_CONTENT_TYPE));
        assert_full_workbench_doc(&body, true);

        let hrefs: BTreeSet<String> = extract_workbench_hrefs(&body).into_iter().collect();
        assert!(
            hrefs.len() >= 10,
            "expected scenario, view toggle, and row links; got {}",
            hrefs.len()
        );

        for href in &hrefs {
            let (st, html, ct, _) = get_response(&app, href).await;
            assert_eq!(st, StatusCode::OK, "link failed: {href}");
            assert_eq!(ct.as_deref(), Some(HTML_CONTENT_TYPE));
            assert_full_workbench_doc(&html, true);
        }
    }

    #[tokio::test]
    async fn traverses_all_scenarios_statuses_toggles_and_zero_row_fixture() {
        let temp = TempDataDir::compact_starter_fixtures();
        temp.write_scenario("hands-miss-fixture.toml", HANDS_MISS_FIXTURE_TOML);
        temp.write_scenario("zero-rows-fixture.toml", ZERO_ROWS_FIXTURE_TOML);

        let (catalog, surveys) = load_data_dir(&temp.path).unwrap();
        let scenarios =
            load_scenarios_dir(&temp.path.join("scenarios"), &catalog, &surveys).unwrap();
        let app = router(temp.path.clone());

        // 1. Traverse all 3 compact starter scenarios and verify Reached, RearLimit, and HeightOutOfRange rows.
        let mut saw_reached = false;
        let mut saw_rear_limit = false;
        let mut saw_height_miss = false;

        for scen_id in ["balanced-460", "trial-455-coupled", "all-outcomes"] {
            let loaded = scenarios.iter().find(|s| s.id() == scen_id).unwrap();
            let report = solve(&catalog, &surveys, loaded.scenario()).unwrap();
            assert!(!report.rows.is_empty(), "{scen_id} should return rows");

            for target_status in [
                RowStatus::Reached,
                RowStatus::RearLimit,
                RowStatus::HeightOutOfRange,
            ] {
                if let Some(row) = report.rows.iter().find(|r| r.status() == target_status) {
                    let url = workbench_url(
                        scen_id,
                        Some(row.row_key()),
                        StageAnchor::Bb,
                        LoadState::Dynamic,
                        ViewRegion::FullBike,
                    );
                    let (st, html, _, _) = get_response(&app, &url).await;
                    assert_eq!(st, StatusCode::OK, "failed on {url}");
                    assert_full_workbench_doc(&html, true);
                    match target_status {
                        RowStatus::Reached => {
                            saw_reached = true;
                            assert!(html.contains("badge--reached"));
                            assert!(html.contains("All 11 Catalog Parts"));
                        }
                        RowStatus::RearLimit => {
                            saw_rear_limit = true;
                            assert!(html.contains("badge--rear-limit"));
                            assert!(html.contains("Saddle rail limit reached:"));
                        }
                        RowStatus::HeightOutOfRange => {
                            saw_height_miss = true;
                            assert!(html.contains("badge--height-miss"));
                            assert!(html.contains("BRP height out of range:"));
                            assert!(html.contains("8 Frameset Catalog Parts"));
                            assert!(!html.contains("All 11 Catalog Parts"));

                            // Selecting a HeightOutOfRange row with anchor=saddle falls back to BB alignment.
                            let saddle_url = workbench_url(
                                scen_id,
                                Some(row.row_key()),
                                StageAnchor::Saddle,
                                LoadState::Dynamic,
                                ViewRegion::FullBike,
                            );
                            let (saddle_st, saddle_html, _, _) =
                                get_response(&app, &saddle_url).await;
                            assert_eq!(
                                saddle_st,
                                StatusCode::OK,
                                "HeightOutOfRange saddle-anchor fallback failed: {saddle_url}"
                            );
                            assert_full_workbench_doc(&saddle_html, true);
                        }
                        RowStatus::HandsOutOfRange => {}
                    }
                }
            }
        }
        assert!(saw_reached, "expected Reached row in starter scenarios");
        assert!(
            saw_rear_limit,
            "expected RearLimit row in starter scenarios"
        );
        assert!(
            saw_height_miss,
            "expected HeightOutOfRange row in all-outcomes"
        );

        // 2. Verify HandsOutOfRange fixture renders hand-oval miss callout.
        let (st, hands_html, _, _) =
            get_response(&app, "/workbench?scenario=hands-miss-fixture").await;
        assert_eq!(st, StatusCode::OK);
        assert_full_workbench_doc(&hands_html, true);
        assert!(hands_html.contains("badge--hands-miss"));
        assert!(hands_html.contains("Hand grip outside oval:"));

        // 3. Verify 0-row fixture renders diagnostic empty states and FunnelCounts.
        let (st, zero_html, _, _) =
            get_response(&app, "/workbench?scenario=zero-rows-fixture").await;
        assert_eq!(st, StatusCode::OK);
        assert_full_workbench_doc(&zero_html, false);
        assert!(!zero_html.contains("<svg "));
        assert!(zero_html.contains("stage-empty"));
        assert!(zero_html.contains("empty-state"));
        assert!(zero_html.contains("funnel-zero"));

        // 4. Verify all anchor x load x crop combinations (exhaustive on fast fixture + toggles on balanced-460).
        for anchor in [StageAnchor::Bb, StageAnchor::Saddle, StageAnchor::Ground] {
            for load in [LoadState::Dynamic, LoadState::Static] {
                for crop in [
                    ViewRegion::FullBike,
                    ViewRegion::SaddleEnvelope,
                    ViewRegion::CockpitEnvelope,
                ] {
                    let url = workbench_url("hands-miss-fixture", None, anchor, load, crop);
                    let (st, html, _, _) = get_response(&app, &url).await;
                    assert_eq!(st, StatusCode::OK, "toggle failed: {url}");
                    assert_full_workbench_doc(&html, true);
                }
            }
        }
        for (anchor, load, crop) in [
            (StageAnchor::Bb, LoadState::Dynamic, ViewRegion::FullBike),
            (
                StageAnchor::Saddle,
                LoadState::Static,
                ViewRegion::SaddleEnvelope,
            ),
            (
                StageAnchor::Ground,
                LoadState::Dynamic,
                ViewRegion::CockpitEnvelope,
            ),
        ] {
            let url = workbench_url("balanced-460", None, anchor, load, crop);
            let (st, html, _, _) = get_response(&app, &url).await;
            assert_eq!(st, StatusCode::OK, "toggle failed: {url}");
            assert_full_workbench_doc(&html, true);
        }
    }

    #[tokio::test]
    async fn load_toggle_moves_active_column_and_aria_current() {
        let temp = TempDataDir::compact_starter_fixtures();
        let app = router(temp.path.clone());

        for active_load in [LoadState::Static, LoadState::Dynamic] {
            let url = workbench_url(
                "balanced-460",
                None,
                StageAnchor::Bb,
                active_load,
                ViewRegion::FullBike,
            );
            let (status, html, _, _) = get_response(&app, &url).await;
            assert_eq!(status, StatusCode::OK);

            let load_group = slice_between(&html, "aria-label=\"Load state\"", "</span>");
            match active_load {
                LoadState::Static => {
                    assert!(
                        load_group.contains(
                            "load=static&amp;crop=full\" aria-current=\"true\">Static</a>"
                        ),
                        "expected Static toggle link to carry aria-current=\"true\": {load_group}"
                    );
                    assert!(
                        load_group.contains("load=dynamic&amp;crop=full\">Dynamic</a>"),
                        "expected Dynamic toggle link to omit aria-current: {load_group}"
                    );
                }
                LoadState::Dynamic => {
                    assert!(
                        load_group.contains(
                            "load=dynamic&amp;crop=full\" aria-current=\"true\">Dynamic</a>"
                        ),
                        "expected Dynamic toggle link to carry aria-current=\"true\": {load_group}"
                    );
                    assert!(
                        load_group.contains("load=static&amp;crop=full\">Static</a>"),
                        "expected Static toggle link to omit aria-current: {load_group}"
                    );
                }
            }

            let handling_table =
                slice_between(&html, "<table class=\"handling-table\">", "</table>");
            let thead = slice_between(handling_table, "<thead>", "</thead>");
            let tbody = slice_between(handling_table, "<tbody>", "</tbody>");

            match active_load {
                LoadState::Static => {
                    assert!(
                        thead.contains("<th class=\"col-active\">Static</th><th>Dynamic</th>"),
                        "expected Static header to have col-active: {thead}"
                    );
                }
                LoadState::Dynamic => {
                    assert!(
                        thead.contains("<th>Static</th><th class=\"col-active\">Dynamic</th>"),
                        "expected Dynamic header to have col-active: {thead}"
                    );
                }
            }

            let rows: Vec<&str> = tbody
                .split("<tr>")
                .skip(1)
                .map(|r| r.split("</tr>").next().unwrap())
                .collect();
            assert_eq!(rows.len(), 5, "expected 5 metric rows in .handling-table");
            for row in rows {
                // Split by `<td` to verify Static (cell 1) vs Dynamic (cell 2) col-active placement.
                let cells: Vec<&str> = row.split("<td").skip(1).collect();
                assert_eq!(
                    cells.len(),
                    3,
                    "expected Metric/Static/Dynamic cells: {row}"
                );
                assert!(!cells[0].contains("col-active"));
                match active_load {
                    LoadState::Static => {
                        assert!(cells[1].starts_with(" class=\"col-active\">"), "{row}");
                        assert!(cells[2].starts_with('>'), "{row}");
                    }
                    LoadState::Dynamic => {
                        assert!(cells[1].starts_with('>'), "{row}");
                        assert!(cells[2].starts_with(" class=\"col-active\">"), "{row}");
                    }
                }
            }
        }
    }

    #[tokio::test]
    async fn read_only_routes_reject_post_with_method_not_allowed() {
        let temp = TempDataDir::compact_starter_fixtures();
        let app = router(temp.path.clone());

        for uri in ["/", "/workbench", "/workbench?scenario=balanced-460"] {
            let (status, _, _, _) = send_request(&app, Method::POST, uri).await;
            assert_eq!(
                status,
                StatusCode::METHOD_NOT_ALLOWED,
                "POST {uri} should be rejected with 405"
            );
        }
    }

    #[tokio::test]
    async fn workbench_rejects_invalid_queries_and_unknown_scenarios() {
        let temp = TempDataDir::compact_starter_fixtures();
        temp.write_scenario("zero-rows-fixture.toml", ZERO_ROWS_FIXTURE_TOML);
        let app = router(temp.path.clone());

        let cases = [
            ("/workbench", StatusCode::BAD_REQUEST, "missing"),
            ("/workbench?anchor=bb", StatusCode::BAD_REQUEST, "missing"),
            (
                "/workbench?scenario=",
                StatusCode::BAD_REQUEST,
                "cannot be empty",
            ),
            (
                "/workbench?scenario=balanced-460&selected=",
                StatusCode::BAD_REQUEST,
                "cannot be empty",
            ),
            (
                "/workbench?scenario=balanced-460&&anchor=bb",
                StatusCode::BAD_REQUEST,
                "empty query segment",
            ),
            (
                "/workbench?scenario=balanced-460&",
                StatusCode::BAD_REQUEST,
                "empty query segment",
            ),
            (
                "/workbench?scenario",
                StatusCode::BAD_REQUEST,
                "missing `=`",
            ),
            (
                "/workbench?scenario=balanced-460&anchor",
                StatusCode::BAD_REQUEST,
                "missing `=`",
            ),
            (
                "/workbench?scenario=bad%2",
                StatusCode::BAD_REQUEST,
                "truncated percent-escape",
            ),
            (
                "/workbench?scenario=bad%ZZ",
                StatusCode::BAD_REQUEST,
                "invalid hex escape",
            ),
            (
                "/workbench?scenario=bad%FF",
                StatusCode::BAD_REQUEST,
                "non-UTF-8",
            ),
            (
                "/workbench?scenario=balanced-460&bogus=1",
                StatusCode::BAD_REQUEST,
                "unknown query parameter",
            ),
            (
                "/workbench?scenario=balanced-460&scenario=all-outcomes",
                StatusCode::BAD_REQUEST,
                "duplicate query parameter `scenario`",
            ),
            (
                "/workbench?scenario=balanced-460&selected=a&selected=b",
                StatusCode::BAD_REQUEST,
                "duplicate query parameter `selected`",
            ),
            (
                "/workbench?scenario=balanced-460&anchor=bb&anchor=ground",
                StatusCode::BAD_REQUEST,
                "duplicate query parameter `anchor`",
            ),
            (
                "/workbench?scenario=balanced-460&load=dynamic&load=static",
                StatusCode::BAD_REQUEST,
                "duplicate query parameter `load`",
            ),
            (
                "/workbench?scenario=balanced-460&crop=full&crop=saddle",
                StatusCode::BAD_REQUEST,
                "duplicate query parameter `crop`",
            ),
            (
                "/workbench?scenario=balanced-460&anchor=wheel",
                StatusCode::BAD_REQUEST,
                "invalid `anchor`",
            ),
            (
                "/workbench?scenario=balanced-460&load=ridden",
                StatusCode::BAD_REQUEST,
                "invalid `load`",
            ),
            (
                "/workbench?scenario=balanced-460&crop=fork",
                StatusCode::BAD_REQUEST,
                "invalid `crop`",
            ),
            (
                "/workbench?scenario=zero-rows-fixture&selected=anything",
                StatusCode::BAD_REQUEST,
                "returned 0 rows",
            ),
            (
                "/workbench?scenario=balanced-460&selected=no-such-row-key",
                StatusCode::BAD_REQUEST,
                "unknown `selected`",
            ),
            (
                "/workbench?scenario=no-such-scenario",
                StatusCode::NOT_FOUND,
                "Unknown scenario",
            ),
        ];

        for (uri, want_status, want_substr) in cases {
            let (status, body, _, _) = get_response(&app, uri).await;
            assert_eq!(status, want_status, "wrong status for {uri}");
            assert!(
                body.contains(want_substr),
                "expected {want_substr:?} in error body for {uri}, got:\n{body}"
            );
        }
    }
}
