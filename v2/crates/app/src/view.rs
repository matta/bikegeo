//! Compile-time `maud` HTML markup for the read-only HTMX workbench.
//!
//! Renders complete `<!DOCTYPE html>` documents with zero domain calculations
//! and zero custom JavaScript (vendored `htmx.min.js` only upgrades plain
//! `<a href>` links, so deleting it leaves every workflow functional), reading
//! directly from [`ScenarioReport`] and [`Catalog`] display metadata.
//!
//! Layout pairs a persistent `19rem` sticky left rail (scenario list, active
//! scenario summary, raw TOML disclosure, incompatibility/assumption
//! disclosures) with a right canvas where the 1:1 `<svg>` stage sits at a
//! constant vertical offset beneath a single-line `Anchor` / `Load` / `Region`
//! bar so multi-tab visual blinking never shifts vertically; narrow viewports
//! (`<= 60em`) stack to a single column. The Selected Build inspector renders
//! strictly status-tagged sections (no nulls) and an explicit zero-row empty
//! state pointing to the drop in [`FunnelCounts`].

use analysis::{
    BrpReachReadout, Build, DistinctPolicy, ExplicitHandsSpec, FitTargetSpec, ForkKind,
    FramesetBuild, FunnelCounts, HandlingReadout, IncompatibleDetails, IncompatiblePair,
    LoadedScenarioFile, MetricAxis, NumericBounds, OrderKey, RowStatus, Scenario, ScenarioReport,
    ScenarioRow, SetupReadout, SlotFilter, SortDirection, StageAnchor, SurveyHandsSpec,
};
use bike::{LoadState, ViewRegion};
use data::{Catalog, Maker, MakerKind};
use maud::{DOCTYPE, Markup, PreEscaped, html};

use crate::web::{WorkbenchQuery, workbench_url};

/// Rail travel margin threshold below which table cells receive `.margin-tight` styling.
///
/// Purely a visual emphasis cue in the results table; does not filter or rank rows.
const VISUAL_TIGHT_RAIL_MARGIN_MM: f64 = 5.0;

/// Seatpost insertion margin threshold below which table cells receive `.margin-tight` styling.
///
/// Purely a visual emphasis cue in the results table; does not filter or rank rows.
const VISUAL_TIGHT_INSERTION_MARGIN_MM: f64 = 15.0;

pub(crate) struct WorkbenchPage<'a> {
    pub catalog: &'a Catalog,
    pub scenarios: &'a [LoadedScenarioFile],
    pub active: &'a LoadedScenarioFile,
    pub report: &'a ScenarioReport,
    pub selected_row: Option<&'a ScenarioRow>,
    pub svg_markup: Option<&'a str>,
    pub query: &'a WorkbenchQuery,
}

pub(crate) fn render_workbench(page: &WorkbenchPage<'_>) -> Markup {
    let title = format!("{} — bikegeo workbench", page.active.name());
    html! {
        (DOCTYPE)
        html lang="en" {
            head {
                meta charset="utf-8";
                meta name="viewport" content="width=device-width, initial-scale=1";
                title { (title) }
                link rel="stylesheet" href="/assets/workbench.css";
                script src="/assets/htmx.min.js" defer {}
            }
            body {
                div #workbench
                    hx-boost="true"
                    hx-select="#workbench"
                    hx-target="#workbench"
                    hx-swap="outerHTML"
                    hx-push-url="true"
                {
                    div.wb-shell {
                        (render_rail(page))
                        main.wb-canvas {
                            div.wb-top-split {
                                (render_stage(page))
                                (render_detail_panel(page))
                            }
                            (render_funnel_strip(page.report))
                            (render_results_panel(page))
                        }
                    }
                }
            }
        }
    }
}

pub(crate) fn render_error_page(status_title: &str, message: &str) -> Markup {
    html! {
        (DOCTYPE)
        html lang="en" {
            head {
                meta charset="utf-8";
                meta name="viewport" content="width=device-width, initial-scale=1";
                title { (status_title) " — bikegeo workbench" }
                link rel="stylesheet" href="/assets/workbench.css";
            }
            body {
                main.wb-canvas {
                    section.panel {
                        div.panel__header {
                            h1.panel__title { (status_title) }
                        }
                        div.panel__body {
                            div.callout.callout--err {
                                p { (message) }
                            }
                            p style="margin-top: 0.75rem;" {
                                a.btn href="/" { "Return to workbench" }
                            }
                        }
                    }
                }
            }
        }
    }
}

fn render_rail(page: &WorkbenchPage<'_>) -> Markup {
    let scenario = page.active.scenario();
    let incompat_count = page.report.incompatible.len();
    let assumed_count = page.report.assumed_inputs.len();
    let diag_open = page.report.rows.is_empty();

    html! {
        aside.wb-rail aria-label="Scenarios and summary" {
            div.wb-brand {
                span.wb-brand__name { "bikegeo" }
                span.wb-brand__meta { "v2 workbench" }
            }

            section {
                h2.rail-section__title { "Scenarios" }
                nav.rail-presets aria-label="Saved scenarios" {
                    @for item in page.scenarios {
                        @let is_active = item.id() == page.active.id();
                        @let href = workbench_url(
                            item.id(),
                            None,
                            page.query.anchor,
                            page.query.load,
                            page.query.crop,
                        );
                        a href=(href) aria-current=[is_active.then_some("page")] {
                            span { (item.name()) }
                        }
                    }
                }
            }

            section {
                h2.rail-section__title { "Active Scenario" }
                div.scenario-summary {
                    @if let Some(notes) = page.active.notes() {
                        p.muted style="margin: 0 0 0.45rem;" { (notes) }
                    }
                    dl.summary-list {
                        dt { "Target" }
                        dd { (format_fit_source(&scenario.fit.target)) }
                        dt { "Posture" }
                        dd {
                            (format!(
                                "R {:.1} mm · {:.2}° · saddle {:+.1}° · bar {:+.1}°",
                                page.report.fit_target.brp_height_mm,
                                page.report.fit_target.brp_angle_deg,
                                page.report.fit_target.saddle_top_pitch_deg,
                                page.report.fit_target.bar_heading_deg,
                            ))
                        }
                        dt { "Spacers" }
                        dd {
                            (format!(
                                "0–{:.0} mm (step {:.1} mm)",
                                scenario.settings.max_spacers_mm,
                                scenario.settings.spacer_step_mm,
                            ))
                        }
                        @if let Some(sag) = scenario.settings.fork_sag_pct {
                            dt { "Fork sag" }
                            dd { (format!("{sag:.1}%")) }
                        }
                        @if let Some(ebb) = scenario.settings.eccentric_bb_step_deg {
                            dt { "EBB step" }
                            dd { (format!("{ebb:.1}°")) }
                        }
                        dt { "Grip oval" }
                        dd {
                            @if let Some(oval) = scenario.settings.grip_oval {
                                (format!(
                                    "{:.0}×{:.0} mm @ {:.0}°",
                                    oval.semi_minor_mm,
                                    oval.semi_major_mm,
                                    oval.major_axis_heading_deg,
                                ))
                            } @else {
                                "none"
                            }
                        }
                        dt { "Filters" }
                        dd { (format_active_filters(scenario)) }
                        dt { "Order" }
                        dd { (format_order_by(&scenario.order_by)) }
                        dt { "Distinct" }
                        dd { (format_distinct_policy(scenario.distinct_by)) }
                        @if let Some(limit) = scenario.limit {
                            dt { "Limit" }
                            dd { (limit) }
                        }
                    }
                }
            }

            details.disclosure {
                summary {
                    span.disclosure__summary-left { "Scenario TOML" }
                }
                div.disclosure__body {
                    p.muted.mono style="margin: 0 0 0.45rem; overflow-wrap: anywhere;" {
                        (page.active.path.display())
                    }
                    pre.toml-pre { (page.active.raw_toml) }
                }
            }

            details.disclosure open[diag_open] {
                summary {
                    span.disclosure__summary-left {
                        (format!("Incompatible ({incompat_count}) & Assumed ({assumed_count})"))
                    }
                }
                div.disclosure__body {
                    @if incompat_count == 0 && assumed_count == 0 {
                        p.muted style="margin: 0;" { "No incompatibilities or assumed inputs." }
                    } @else {
                        ul.diag-list {
                            @for pair in &page.report.incompatible {
                                li { (format_incompatible_pair(pair)) }
                            }
                            @for assumed in &page.report.assumed_inputs {
                                li {
                                    "Assumed "
                                    code { (assumed.owner) "." (assumed.field) }
                                    " = "
                                    code { (format!("{:.3}", assumed.value)) }
                                    ": "
                                    (assumed.note)
                                }
                            }
                        }
                    }
                }
            }
        }
    }
}

fn render_stage(page: &WorkbenchPage<'_>) -> Markup {
    let selected_key = page.selected_row.map(ScenarioRow::row_key);
    let anchors = [
        (StageAnchor::Bb, "BB"),
        (StageAnchor::Saddle, "Saddle"),
        (StageAnchor::Ground, "Ground"),
    ];
    let loads = [
        (LoadState::Dynamic, "Dynamic"),
        (LoadState::Static, "Static"),
    ];
    let crops = [
        (ViewRegion::FullBike, "Full"),
        (ViewRegion::SaddleEnvelope, "Saddle"),
        (ViewRegion::CockpitEnvelope, "Cockpit"),
    ];

    html! {
        section.stage-frame aria-label="Geometry diagram" {
            div.stage-frame__bar {
                div.view-controls {
                    div.seg-group {
                        span.seg-group__label { "Anchor" }
                        span.seg role="group" aria-label="Alignment anchor" {
                            @for (anchor, label) in anchors {
                                @let href = workbench_url(
                                    page.active.id(),
                                    selected_key,
                                    anchor,
                                    page.query.load,
                                    page.query.crop,
                                );
                                a href=(href) aria-current=[(page.query.anchor == anchor).then_some("true")] {
                                    (label)
                                }
                            }
                        }
                    }
                    div.seg-group {
                        span.seg-group__label { "Load" }
                        span.seg role="group" aria-label="Load state" {
                            @for (load, label) in loads {
                                @let href = workbench_url(
                                    page.active.id(),
                                    selected_key,
                                    page.query.anchor,
                                    load,
                                    page.query.crop,
                                );
                                a href=(href) aria-current=[(page.query.load == load).then_some("true")] {
                                    (label)
                                }
                            }
                        }
                    }
                    div.seg-group {
                        span.seg-group__label { "Region" }
                        span.seg role="group" aria-label="Diagram region crop" {
                            @for (crop, label) in crops {
                                @let href = workbench_url(
                                    page.active.id(),
                                    selected_key,
                                    page.query.anchor,
                                    page.query.load,
                                    crop,
                                );
                                a href=(href) aria-current=[(page.query.crop == crop).then_some("true")] {
                                    (label)
                                }
                            }
                        }
                    }
                }
                span.muted.mono { "1:1" }
            }
            div.stage-frame__canvas {
                @if let Some(svg_markup) = page.svg_markup {
                    (PreEscaped(svg_markup))
                } @else {
                    div.stage-empty {
                        strong { "No builds match this scenario" }
                        p { (funnel_drop_explanation(&page.report.funnel)) }
                    }
                }
            }
        }
    }
}

fn render_detail_panel(page: &WorkbenchPage<'_>) -> Markup {
    let Some(row) = page.selected_row else {
        return html! {
            aside.panel aria-label="Selected build detail" {
                div.panel__header {
                    h2.panel__title { "Selected Build" }
                }
                div.panel__body {
                    p.muted style="margin: 0;" {
                        "No build is selected because this scenario returned 0 rows. "
                        (funnel_drop_explanation(&page.report.funnel))
                    }
                }
            }
        };
    };

    let frame_name = frame_display_name(page.catalog, row.frame_id());
    let heading = format!("{frame_name} · {}", row.size());
    let active_load = page.query.load;

    html! {
        aside.panel aria-label="Selected build detail" {
            div.panel__header {
                h2.panel__title { (heading) }
                (render_status_badge(row))
            }

            @match row {
                ScenarioRow::Reached {
                    build,
                    brp_reach,
                    setup,
                    static_handling,
                    dynamic_handling,
                    ..
                } => {
                    (render_workshop_setup(build))
                    (render_fit_and_margins(setup, brp_reach))
                    (render_handling_section(static_handling, dynamic_handling, active_load))
                    (render_build_parts_disclosure(build))
                }
                ScenarioRow::HandsOutOfRange {
                    build,
                    brp_reach,
                    setup,
                    static_handling,
                    dynamic_handling,
                    ..
                } => {
                    div.inspector-section {
                        div.callout.callout--warn {
                            p {
                                strong { "Hand grip outside oval: " }
                                (format!(
                                    "miss ({:+.1}, {:+.1}) mm ({:.1} mm)",
                                    setup.grip_miss_mm.x_mm,
                                    setup.grip_miss_mm.y_mm,
                                    setup.grip_miss_distance_mm(),
                                ))
                                @if let Some(oval_r) = setup.grip_oval_r {
                                    (format!(" · oval r = {oval_r:.2}"))
                                }
                            }
                        }
                    }
                    (render_workshop_setup(build))
                    (render_fit_and_margins(setup, brp_reach))
                    (render_handling_section(static_handling, dynamic_handling, active_load))
                    (render_build_parts_disclosure(build))
                }
                ScenarioRow::RearLimit {
                    angle_miss_deg,
                    build,
                    brp_reach,
                    setup,
                    static_handling,
                    dynamic_handling,
                    ..
                } => {
                    div.inspector-section {
                        div.callout.callout--warn {
                            p {
                                strong { "Saddle rail limit reached: " }
                                (format!(
                                    "BRP angle miss {:+.2}° (clamped to rail stop).",
                                    angle_miss_deg,
                                ))
                            }
                        }
                    }
                    (render_workshop_setup(build))
                    (render_fit_and_margins(setup, brp_reach))
                    (render_handling_section(static_handling, dynamic_handling, active_load))
                    (render_build_parts_disclosure(build))
                }
                ScenarioRow::HeightOutOfRange {
                    height_miss_mm,
                    frameset,
                    static_handling,
                    dynamic_handling,
                    ..
                } => {
                    div.inspector-section {
                        div.callout.callout--err {
                            p {
                                strong { "BRP height out of range: " }
                                (format!(
                                    "nearest reachable BRP height misses target by {:+.1} mm.",
                                    height_miss_mm,
                                ))
                            }
                            p { "No cockpit setup is generated for height-miss framesets." }
                        }
                    }
                    @if frameset.fork_sag_pct.is_some() || frameset.bb_rotation_deg.is_some() {
                        div.inspector-section {
                            h3.inspector-section__title { "Frameset Evaluation Settings" }
                            div.kv-grid {
                                @if let Some(sag) = frameset.fork_sag_pct {
                                    div.kv-item {
                                        span.kv-item__k { "Fork sag" }
                                        span.kv-item__v { (format!("{sag:.1}%")) }
                                    }
                                }
                                @if let Some(bb_rot) = frameset.bb_rotation_deg {
                                    div.kv-item {
                                        span.kv-item__k { "BB rotation" }
                                        span.kv-item__v { (format!("{bb_rot:+.1}°")) }
                                    }
                                }
                            }
                        }
                    }
                    (render_handling_section(static_handling, dynamic_handling, active_load))
                    (render_frameset_parts_disclosure(frameset))
                }
            }
        }
    }
}

fn render_workshop_setup(build: &Build) -> Markup {
    html! {
        div.inspector-section {
            h3.inspector-section__title { "Static Workshop Setup" }
            div.kv-grid {
                div.kv-item {
                    span.kv-item__k { "Post insertion" }
                    span.kv-item__v { (format!("{:.1} mm", build.seatpost_insertion_mm)) }
                }
                div.kv-item {
                    span.kv-item__k { "Rail offset / pitch" }
                    span.kv-item__v {
                        (format!(
                            "{:+.1} mm · {:+.1}°",
                            build.saddle_rail_offset_mm,
                            build.saddle_rail_pitch_deg,
                        ))
                    }
                }
                div.kv-item {
                    span.kv-item__k { "Spacers / bar" }
                    span.kv-item__v {
                        (format!(
                            "{:.1} mm · {:+.1}°",
                            build.stem_spacers_mm,
                            build.handlebar_heading_deg,
                        ))
                    }
                }
                @if let Some(sag) = build.fork_sag_pct {
                    div.kv-item {
                        span.kv-item__k { "Fork sag" }
                        span.kv-item__v { (format!("{sag:.1}%")) }
                    }
                }
                @if let Some(bb_rot) = build.bb_rotation_deg {
                    div.kv-item {
                        span.kv-item__k { "BB rotation" }
                        span.kv-item__v { (format!("{bb_rot:+.1}°")) }
                    }
                }
            }
        }
    }
}

fn render_fit_and_margins(setup: &SetupReadout, brp_reach: &BrpReachReadout) -> Markup {
    let grip_summary = match setup.grip_oval_r {
        Some(r) => format!(
            "{:+.1}, {:+.1} mm (r {:.2})",
            setup.grip_miss_mm.x_mm, setup.grip_miss_mm.y_mm, r
        ),
        None => format!(
            "{:+.1}, {:+.1} mm ({:.1} mm)",
            setup.grip_miss_mm.x_mm,
            setup.grip_miss_mm.y_mm,
            setup.grip_miss_distance_mm(),
        ),
    };

    html! {
        div.inspector-section {
            h3.inspector-section__title { "Fit & Joint Margins (Dynamic)" }
            div.kv-grid {
                div.kv-item {
                    span.kv-item__k { "Grip miss" }
                    span.kv-item__v { (grip_summary) }
                }
                div.kv-item {
                    span.kv-item__k { "BRP room (fwd / rear)" }
                    span.kv-item__v {
                        (format!(
                            "{} / {}",
                            format_room_deg(brp_reach.forward_room_deg),
                            format_room_deg(-brp_reach.rearward_room_deg),
                        ))
                    }
                }
                div.kv-item {
                    span.kv-item__k { "Rail (min / max)" }
                    span.kv-item__v {
                        (format!(
                            "{:.1} / {:.1} mm",
                            setup.rail_margin.to_min_mm,
                            setup.rail_margin.to_max_mm,
                        ))
                    }
                }
                div.kv-item {
                    span.kv-item__k { "Insertion (min / max)" }
                    span.kv-item__v {
                        (format!(
                            "{:.1} / {:.1} mm",
                            setup.seat_insertion_margin.to_min_mm,
                            setup.seat_insertion_margin.to_max_mm,
                        ))
                    }
                }
            }
        }
    }
}

fn render_handling_section(
    static_h: &HandlingReadout,
    dynamic_h: &HandlingReadout,
    active_load: LoadState,
) -> Markup {
    let static_active = active_load == LoadState::Static;
    let dynamic_active = active_load == LoadState::Dynamic;

    html! {
        div.inspector-section {
            h3.inspector-section__title { "Handling" }
            table.handling-table {
                thead {
                    tr {
                        th { "Metric" }
                        th class=[static_active.then_some("col-active")] { "Static" }
                        th class=[dynamic_active.then_some("col-active")] { "Dynamic" }
                    }
                }
                tbody {
                    tr {
                        td { "HTA / STA" }
                        td class=[static_active.then_some("col-active")] {
                            (format!("{:.1}° / {:.1}°", static_h.leveled_hta_deg, static_h.leveled_sta_deg))
                        }
                        td class=[dynamic_active.then_some("col-active")] {
                            (format!("{:.1}° / {:.1}°", dynamic_h.leveled_hta_deg, dynamic_h.leveled_sta_deg))
                        }
                    }
                    tr {
                        td { "Trail" }
                        td class=[static_active.then_some("col-active")] {
                            (format!("{:.1} mm", static_h.trail_mm))
                        }
                        td class=[dynamic_active.then_some("col-active")] {
                            (format!("{:.1} mm", dynamic_h.trail_mm))
                        }
                    }
                    tr {
                        td { "BB height" }
                        td class=[static_active.then_some("col-active")] {
                            (format!("{:.1} mm", static_h.bb_height_mm))
                        }
                        td class=[dynamic_active.then_some("col-active")] {
                            (format!("{:.1} mm", dynamic_h.bb_height_mm))
                        }
                    }
                    tr {
                        td { "Wheelbase" }
                        td class=[static_active.then_some("col-active")] {
                            (format!("{:.1} mm", static_h.wheelbase_mm))
                        }
                        td class=[dynamic_active.then_some("col-active")] {
                            (format!("{:.1} mm", dynamic_h.wheelbase_mm))
                        }
                    }
                    tr {
                        td { "ETT" }
                        td class=[static_active.then_some("col-active")] {
                            (format!("{:.1} mm", static_h.ett_mm))
                        }
                        td class=[dynamic_active.then_some("col-active")] {
                            (format!("{:.1} mm", dynamic_h.ett_mm))
                        }
                    }
                }
            }
        }
    }
}

fn render_build_parts_disclosure(build: &Build) -> Markup {
    html! {
        div.inspector-section {
            details {
                summary.inspector-section__title style="cursor: pointer; margin: 0;" {
                    "All 11 Catalog Parts"
                }
                dl.parts-list style="margin-top: 0.45rem;" {
                    dt { (format!("Frame ({})", build.size)) } dd { (build.frame_id) }
                    dt { "Fork" } dd { (build.fork_id) }
                    dt { "Lower cup" } dd { (build.lower_headset_cup_id) }
                    dt { "Upper headset" } dd { (build.upper_headset_id) }
                    dt { "Bottom bracket" } dd { (build.bottom_bracket_id) }
                    dt { "Rear wheel" } dd { (build.rear_wheel_id) }
                    dt { "Front wheel" } dd { (build.front_wheel_id) }
                    dt { "Seatpost" } dd { (build.seatpost_id) }
                    dt { "Saddle" } dd { (build.saddle_id) }
                    dt { "Stem" } dd { (build.stem_id) }
                    dt { "Handlebar" } dd { (build.handlebar_id) }
                }
            }
        }
    }
}

fn render_frameset_parts_disclosure(frameset: &FramesetBuild) -> Markup {
    html! {
        div.inspector-section {
            details open {
                summary.inspector-section__title style="cursor: pointer; margin: 0;" {
                    "8 Frameset Catalog Parts"
                }
                dl.parts-list style="margin-top: 0.45rem;" {
                    dt { (format!("Frame ({})", frameset.size)) } dd { (frameset.frame_id) }
                    dt { "Fork" } dd { (frameset.fork_id) }
                    dt { "Lower cup" } dd { (frameset.lower_headset_cup_id) }
                    dt { "Bottom bracket" } dd { (frameset.bottom_bracket_id) }
                    dt { "Rear wheel" } dd { (frameset.rear_wheel_id) }
                    dt { "Front wheel" } dd { (frameset.front_wheel_id) }
                    dt { "Seatpost" } dd { (frameset.seatpost_id) }
                    dt { "Saddle" } dd { (frameset.saddle_id) }
                }
            }
        }
    }
}

fn render_funnel_strip(report: &ScenarioReport) -> Markup {
    let f = &report.funnel;
    let chips = constraint_chips(&report.scenario);

    html! {
        section.funnel-strip aria-label="Solver funnel summary" {
            div.funnel-steps {
                span { strong { (f.candidate_framesets) } " framesets" }
                span.funnel-sep { "→" }
                span { strong { (f.compatible_framesets) } " compatible" }
                span.funnel-sep { "→" }
                span {
                    strong { (f.reached_setups) } " reached · "
                    strong { (f.hands_out_of_range_setups) } " hands miss · "
                    strong { (f.rear_limit_setups) } " rear limit · "
                    strong { (f.height_out_of_range_framesets) } " height miss"
                }
                span.funnel-sep { "→" }
                span class=[(f.after_constraints == 0).then_some("funnel-zero")] {
                    strong { (f.after_constraints) } " after constraints"
                }
                span.funnel-sep { "→" }
                span class=[(f.returned_rows == 0).then_some("funnel-zero")] {
                    strong { (f.returned_rows) } " returned"
                }
            }
            @if !chips.is_empty() {
                div.chip-row {
                    @for chip in chips {
                        span.chip { (chip) }
                    }
                }
            }
        }
    }
}

fn render_results_panel(page: &WorkbenchPage<'_>) -> Markup {
    let show_oval_r = page.report.scenario.settings.grip_oval.is_some();
    let selected_key = page.selected_row.map(ScenarioRow::row_key);
    let title = format!(
        "Matching Builds · {}",
        format_order_by(&page.report.scenario.order_by)
    );

    html! {
        section.panel aria-label="Candidate builds" {
            div.panel__header {
                h2.panel__title { (title) }
                span.muted {
                    @if page.report.rows.is_empty() {
                        "0 rows"
                    } @else {
                        "Click a row to inspect"
                    }
                }
            }
            @if page.report.rows.is_empty() {
                div.empty-state {
                    h3 { "No builds survived scenario constraints" }
                    p { (funnel_drop_explanation(&page.report.funnel)) }
                    p.muted {
                        "Edit "
                        code { (page.active.path.display()) }
                        " and refresh to adjust filters, status tiers, or numeric bounds."
                    }
                }
            } @else {
                div.table-wrap {
                    table.results-table {
                        thead {
                            tr {
                                th { "Frame / Size" }
                                th { "Fork" }
                                th { "Seatpost" }
                                th { "Status" }
                                th { "Cockpit / Miss" }
                                @if show_oval_r {
                                    th.num { "Oval r" }
                                }
                                th.num { "Rail Margin" }
                                th.num { "Ins Margin" }
                                th.num { "Dyn Trail" }
                                th.num { "Dyn BB" }
                                th.num { "Setups" }
                            }
                        }
                        tbody {
                            @for row in &page.report.rows {
                                (render_result_row(page, row, selected_key, show_oval_r))
                            }
                        }
                    }
                }
            }
        }
    }
}

fn render_result_row(
    page: &WorkbenchPage<'_>,
    row: &ScenarioRow,
    selected_key: Option<&str>,
    show_oval_r: bool,
) -> Markup {
    let is_selected = selected_key == Some(row.row_key());
    let href = workbench_url(
        page.active.id(),
        Some(row.row_key()),
        page.query.anchor,
        page.query.load,
        page.query.crop,
    );
    let frame_name = frame_display_name(page.catalog, row.frame_id());
    let fork_sag = match row {
        ScenarioRow::HeightOutOfRange { frameset, .. } => frameset.fork_sag_pct,
        ScenarioRow::Reached { build, .. }
        | ScenarioRow::HandsOutOfRange { build, .. }
        | ScenarioRow::RearLimit { build, .. } => build.fork_sag_pct,
    };
    let fork_name = fork_display_name(page.catalog, row.fork_id(), fork_sag);
    let post_name = seatpost_display_name(page.catalog, row.seatpost_id());
    let dyn_h = row.dynamic_handling();

    html! {
        tr class=[is_selected.then_some("is-selected")] {
            td {
                a.row-link href=(href) aria-current=[is_selected.then_some("true")] {
                    (frame_name)
                }
                " "
                span.muted { (row.size()) }
            }
            td { (fork_name) }
            td { (post_name) }
            td { (render_status_badge(row)) }
            @match row {
                ScenarioRow::Reached { build, setup, .. }
                | ScenarioRow::HandsOutOfRange { build, setup, .. }
                | ScenarioRow::RearLimit { build, setup, .. } => {
                    td { (cockpit_summary(page.catalog, build)) }
                    @if show_oval_r {
                        td.num {
                            @if let Some(r) = setup.grip_oval_r {
                                (format!("{r:.2}"))
                            }
                        }
                    }
                    td.num {
                        span class=[(setup.rail_margin.min_mm < VISUAL_TIGHT_RAIL_MARGIN_MM).then_some("margin-tight")] {
                            (format!("{:.1} mm", setup.rail_margin.min_mm))
                        }
                    }
                    td.num {
                        span class=[(setup.seat_insertion_margin.min_mm < VISUAL_TIGHT_INSERTION_MARGIN_MM).then_some("margin-tight")] {
                            (format!("{:.0} mm", setup.seat_insertion_margin.min_mm))
                        }
                    }
                }
                ScenarioRow::HeightOutOfRange { height_miss_mm, .. } => {
                    td {
                        span.muted { (format!("BRP height miss {:+.1} mm", height_miss_mm)) }
                    }
                    @if show_oval_r {
                        td.num.muted { "—" }
                    }
                    td.num.muted { "—" }
                    td.num.muted { "—" }
                }
            }
            td.num { (format!("{:.1} mm", dyn_h.trail_mm)) }
            td.num { (format!("{:.1} mm", dyn_h.bb_height_mm)) }
            td.num { (row.matching_setup_count()) }
        }
    }
}

fn render_status_badge(row: &ScenarioRow) -> Markup {
    match row {
        ScenarioRow::Reached { .. } => {
            html! { span.badge.badge--reached { "Reached" } }
        }
        ScenarioRow::HandsOutOfRange { setup, .. } => {
            let text = match setup.grip_oval_r {
                Some(r) => format!("HandsMiss r={r:.2}"),
                None => format!("HandsMiss {:.1} mm", setup.grip_miss_distance_mm()),
            };
            html! { span.badge.badge--hands-miss { (text) } }
        }
        ScenarioRow::RearLimit { angle_miss_deg, .. } => {
            html! { span.badge.badge--rear-limit { (format!("RearLimit {angle_miss_deg:+.2}°")) } }
        }
        ScenarioRow::HeightOutOfRange { height_miss_mm, .. } => {
            html! { span.badge.badge--height-miss { (format!("HeightMiss {height_miss_mm:+.1} mm")) } }
        }
    }
}

fn maker_label(maker: &Maker, fallback_id: &str) -> String {
    match maker {
        Maker::Product { brand, model, .. } => format!("{brand} {model}"),
        Maker::Generic => fallback_id.to_owned(),
    }
}

fn frame_display_name(catalog: &Catalog, frame_id: &str) -> String {
    catalog
        .frame(frame_id)
        .map_or_else(|_| frame_id.to_owned(), |f| maker_label(&f.maker, &f.id))
}

fn fork_display_name(catalog: &Catalog, fork_id: &str, sag_pct: Option<f64>) -> String {
    let base = catalog
        .fork(fork_id)
        .map_or_else(|_| fork_id.to_owned(), |f| maker_label(&f.maker, &f.id));
    match sag_pct {
        Some(sag) => format!("{base} ({sag:.0}%)"),
        None => base,
    }
}

fn seatpost_display_name(catalog: &Catalog, seatpost_id: &str) -> String {
    catalog
        .seatpost(seatpost_id)
        .map_or_else(|_| seatpost_id.to_owned(), |p| maker_label(&p.maker, &p.id))
}

fn cockpit_summary(catalog: &Catalog, build: &Build) -> String {
    let stem_part = catalog.stem(&build.stem_id).map_or_else(
        |_| build.stem_id.clone(),
        |s| {
            let spec = s.spec();
            format!(
                "{:.0} mm / {:+.0}°",
                spec.length().value(),
                spec.angle().value()
            )
        },
    );
    format!("{stem_part} · {:.0} mm", build.stem_spacers_mm)
}

fn format_fit_source(target: &FitTargetSpec) -> String {
    match target {
        FitTargetSpec::Survey {
            survey,
            trial,
            brp_angle_delta_deg,
            brp_height_delta_mm,
            hands,
        } => {
            let mut parts = vec![format!("{survey} / {trial}")];
            if let Some(da) = brp_angle_delta_deg {
                parts.push(format!("Δangle {da:+.2}°"));
            }
            if let Some(dh) = brp_height_delta_mm {
                parts.push(format!("Δheight {dh:+.1} mm"));
            }
            let hand_label = match hands {
                SurveyHandsSpec::CoupledToBrp { grip_delta_mm } => match grip_delta_mm {
                    Some(d) => format!("coupled ({:+.1}, {:+.1} mm)", d.x_mm, d.y_mm),
                    None => "coupled".to_owned(),
                },
                SurveyHandsSpec::FixedHands { grip_delta_mm } => match grip_delta_mm {
                    Some(d) => format!("fixed ({:+.1}, {:+.1} mm)", d.x_mm, d.y_mm),
                    None => "fixed".to_owned(),
                },
            };
            parts.push(hand_label);
            parts.join(" · ")
        }
        FitTargetSpec::Explicit { hands, .. } => {
            let hand_label = match hands {
                ExplicitHandsSpec::CoupledToBrp {
                    brp_to_grip_delta_mm,
                } => format!(
                    "coupled ({:+.1}, {:+.1} mm)",
                    brp_to_grip_delta_mm.x_mm, brp_to_grip_delta_mm.y_mm
                ),
                ExplicitHandsSpec::FixedHands { grip_mm } => {
                    format!("fixed ({:.1}, {:.1} mm)", grip_mm.x_mm, grip_mm.y_mm)
                }
            };
            format!("explicit · {hand_label}")
        }
    }
}

fn format_active_filters(scenario: &Scenario) -> String {
    let chips = constraint_chips(scenario);
    if chips.is_empty() {
        "none".to_owned()
    } else {
        chips.join(", ")
    }
}

fn constraint_chips(scenario: &Scenario) -> Vec<String> {
    let mut chips = Vec::new();
    if let Some(fk) = scenario.fork_kind {
        let label = match fk {
            ForkKind::Rigid => "rigid",
            ForkKind::Suspension => "suspension",
        };
        chips.push(format!("fork_kind={label}"));
    }
    for (slot, kind) in &scenario.maker_kinds {
        let kind_str = match kind {
            MakerKind::Product => "product",
            MakerKind::Generic => "generic",
        };
        chips.push(format!("{slot}:{kind_str}"));
    }
    for (slot, filter) in &scenario.slot_filters {
        chips.push(format_slot_filter(slot.as_str(), filter));
    }
    if let Some(sizes) = &scenario.frame_sizes {
        chips.push(format_slot_filter("size", sizes));
    }
    if let Some(statuses) = &scenario.status {
        let list: Vec<&str> = statuses.iter().map(|s| row_status_str(*s)).collect();
        chips.push(format!("status=[{}]", list.join(",")));
    }
    for (axis, bounds) in &scenario.bounds {
        chips.push(format_bound_chip(*axis, *bounds));
    }
    chips
}

fn format_slot_filter(slot: &str, filter: &SlotFilter) -> String {
    let op = match filter {
        SlotFilter::IncludeOnly(_) => "=",
        SlotFilter::Exclude(_) => "!=",
    };
    let vals: Vec<&str> = filter.values().iter().map(String::as_str).collect();
    format!("{slot}{op}[{}]", vals.join(","))
}

fn format_bound_chip(axis: MetricAxis, bounds: NumericBounds) -> String {
    let name = metric_axis_str(axis);
    match (bounds.min, bounds.max) {
        (Some(lo), Some(hi)) => format!("{name}∈[{lo},{hi}]"),
        (Some(lo), None) => format!("{name}>={lo}"),
        (None, Some(hi)) => format!("{name}<={hi}"),
        (None, None) => name.to_owned(),
    }
}

fn format_order_by(order_by: &[OrderKey]) -> String {
    if order_by.is_empty() {
        return "status tier + identity".to_owned();
    }
    order_by
        .iter()
        .map(|key| {
            let dir = match key.direction {
                SortDirection::Asc => "↑",
                SortDirection::Desc => "↓",
            };
            format!("{} {dir}", metric_axis_str(key.axis))
        })
        .collect::<Vec<_>>()
        .join(", ")
}

const fn format_distinct_policy(policy: DistinctPolicy) -> &'static str {
    match policy {
        DistinctPolicy::AllSetups => "all_setups",
        DistinctPolicy::PerFrameSize => "per_frame_size",
        DistinctPolicy::PerFrameSizeAndFork => "per_frame_size_and_fork",
        DistinctPolicy::PerFrameSizeAndSeatpost => "per_frame_size_and_seatpost",
    }
}

const fn row_status_str(status: RowStatus) -> &'static str {
    match status {
        RowStatus::Reached => "reached",
        RowStatus::HandsOutOfRange => "hands_out_of_range",
        RowStatus::RearLimit => "rear_limit",
        RowStatus::HeightOutOfRange => "height_out_of_range",
    }
}

const fn metric_axis_str(axis: MetricAxis) -> &'static str {
    match axis {
        MetricAxis::StemLengthMm => "stem_length_mm",
        MetricAxis::StemAngleDeg => "stem_angle_deg",
        MetricAxis::SpacersMm => "spacers_mm",
        MetricAxis::SeatInsertionMarginMm => "seat_insertion_margin_mm",
        MetricAxis::RailMarginMm => "rail_margin_mm",
        MetricAxis::GripOvalR => "grip_oval_r",
        MetricAxis::GripMissDistanceMm => "grip_miss_distance_mm",
        MetricAxis::BrpForwardRoomDeg => "brp_forward_room_deg",
        MetricAxis::BrpRearwardRoomDeg => "brp_rearward_room_deg",
        MetricAxis::DynamicTrailMm => "dynamic_trail_mm",
        MetricAxis::DynamicBbHeightMm => "dynamic_bb_height_mm",
        MetricAxis::DynamicHeadTubeAngleDeg => "dynamic_head_tube_angle_deg",
        MetricAxis::DynamicEffectiveTopTubeMm => "dynamic_effective_top_tube_mm",
    }
}

fn format_incompatible_pair(pair: &IncompatiblePair) -> String {
    let detail = match &pair.details {
        IncompatibleDetails::LowerCupInBore {
            bore,
            cup,
            required_bore,
        } => format!("bore {bore} vs cup {cup} (requires {required_bore})"),
        IncompatibleDetails::SteererInLowerCup { cup, steerer } => {
            format!("cup {cup} vs steerer {steerer}")
        }
        IncompatibleDetails::SeatpostInSeatTube {
            frame_min_mm,
            frame_max_mm,
            post_min_mm,
            post_max_mm,
        } => format!(
            "frame [{frame_min_mm:.0}, {frame_max_mm:.0}] mm vs post [{post_min_mm:.0}, {post_max_mm:.0}] mm"
        ),
        IncompatibleDetails::ClampOnSaddleRails {
            clamp_length_mm,
            rail_length_mm,
        } => format!("clamp {clamp_length_mm:.1} mm > rails {rail_length_mm:.1} mm"),
    };
    format!(
        "{}: {} ({}) vs {} ({}) — {}",
        pair.joint, pair.host_item, pair.host_slot, pair.inserted_item, pair.inserted_slot, detail
    )
}

/// Formats a signed angular room delta so values rounding to zero display `0.00°` rather than `-0.00°`.
fn format_room_deg(room_deg: f64) -> String {
    if room_deg.abs() < 0.005 {
        "0.00°".to_owned()
    } else {
        format!("{room_deg:+.2}°")
    }
}

fn funnel_drop_explanation(funnel: &FunnelCounts) -> String {
    if funnel.candidate_framesets == 0 {
        "Zero candidate framesets passed the scenario's part, size, fork_kind, or maker filters."
            .to_owned()
    } else if funnel.compatible_framesets == 0 {
        format!(
            "All {} candidate framesets were physically incompatible (see Incompatible disclosure).",
            funnel.candidate_framesets
        )
    } else if funnel.after_constraints == 0 {
        let pre = funnel.reached_setups
            + funnel.hands_out_of_range_setups
            + funnel.rear_limit_setups
            + funnel.height_out_of_range_framesets;
        if pre == 0 {
            format!(
                "{} compatible framesets were found, but zero cockpit combinations matched the scenario's stem, handlebar, or upper-headset filters.",
                funnel.compatible_framesets
            )
        } else {
            format!(
                "All {pre} evaluated candidate rows were removed by status filters or numeric [bounds.*] constraints."
            )
        }
    } else {
        format!(
            "{} rows passed constraints, but limit cut returned_rows to 0.",
            funnel.after_constraints
        )
    }
}

#[cfg(test)]
mod tests {
    use analysis::{JointMarginReadout, Vector2dMm};

    use super::*;

    fn sample_setup() -> SetupReadout {
        let zero_margin = JointMarginReadout {
            to_min_mm: 10.0,
            to_max_mm: 10.0,
            min_mm: 10.0,
        };
        SetupReadout {
            dynamic_brp: Vector2dMm {
                x_mm: -200.0,
                y_mm: 720.0,
            },
            dynamic_bb_height_mm: 290.0,
            grip_miss_mm: Vector2dMm {
                x_mm: 0.0,
                y_mm: 0.0,
            },
            grip_oval_r: None,
            seat_insertion_margin: zero_margin,
            rail_margin: zero_margin,
            stem_spacers_margin: zero_margin,
        }
    }

    #[test]
    fn room_formatting_avoids_negative_zero_for_forward_and_rearward() {
        let setup = sample_setup();
        let at_rear_limit = BrpReachReadout {
            min_angle_deg: 73.0,
            max_angle_deg: 74.25,
            forward_room_deg: 1.25,
            rearward_room_deg: 0.0,
        };
        let rendered_rear_zero = render_fit_and_margins(&setup, &at_rear_limit).into_string();
        assert!(
            rendered_rear_zero.contains("+1.25° / 0.00°"),
            "unexpected BRP room markup: {rendered_rear_zero}"
        );
        assert!(!rendered_rear_zero.contains("-0.00°"));

        let tiny_rooms = BrpReachReadout {
            min_angle_deg: 73.0,
            max_angle_deg: 73.0,
            forward_room_deg: -0.004,
            rearward_room_deg: 0.004,
        };
        let rendered_tiny = render_fit_and_margins(&setup, &tiny_rooms).into_string();
        assert!(
            rendered_tiny.contains("0.00° / 0.00°"),
            "unexpected tiny BRP room markup: {rendered_tiny}"
        );
        assert!(!rendered_tiny.contains("-0.00°"));

        assert_eq!(format_room_deg(0.005), "+0.01°");
        assert_eq!(format_room_deg(-0.005), "-0.01°");
    }

    #[test]
    fn funnel_drop_explanation_distinguishes_empty_cockpit_from_constraint_drops() {
        let empty_cockpit = FunnelCounts {
            candidate_framesets: 4,
            compatible_framesets: 3,
            reached_setups: 0,
            hands_out_of_range_setups: 0,
            rear_limit_setups: 0,
            height_out_of_range_framesets: 0,
            after_constraints: 0,
            returned_rows: 0,
        };
        let msg = funnel_drop_explanation(&empty_cockpit);
        assert!(msg.contains("3 compatible framesets"), "got: {msg}");
        assert!(msg.contains("zero cockpit combinations"), "got: {msg}");
        assert!(
            !msg.contains("All 0 evaluated candidate rows"),
            "must not blame constraints on 0 rows: {msg}"
        );

        let dropped_by_constraints = FunnelCounts {
            candidate_framesets: 4,
            compatible_framesets: 3,
            reached_setups: 6,
            hands_out_of_range_setups: 0,
            rear_limit_setups: 0,
            height_out_of_range_framesets: 0,
            after_constraints: 0,
            returned_rows: 0,
        };
        let dropped_msg = funnel_drop_explanation(&dropped_by_constraints);
        assert!(
            dropped_msg.contains("All 6 evaluated candidate rows"),
            "got: {dropped_msg}"
        );
    }
}
