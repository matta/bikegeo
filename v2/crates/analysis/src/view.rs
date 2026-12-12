use bike::{
    BrpParallelogram, CockpitReach, ComparisonOverlay, DynamicBikeOverlayEntry, FitTargetOverlay,
    GroundPlacement, HandRelation, Heading, LayerStyle, LinkSketches, LoadState, Mm,
    OverlayAlignment, Scene, StaticBikeOverlayEntry, TargetEllipse, Vector, ViewRegion, World,
    assemble_bike, bike_sketches, compare_bikes_view, rear_frameset_sketches,
};
use data::Catalog;
use serde::{Deserialize, Serialize};

use crate::build::{
    evaluate_build, evaluate_frameset, resolve_build_parts, resolve_frameset_parts,
};
use crate::error::{AnalysisError, from_bike_error, from_data_lookup};
use crate::scenario::{GripOvalSpec, ResolvedHandsRelation};
use crate::solve::{ScenarioReport, ScenarioRow};

/// Reference anchor aligning overlaid bicycles on the scenario diagram stage.
#[derive(Copy, Clone, Debug, Default, PartialEq, Eq, Hash, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub enum StageAnchor {
    /// Aligns every bicycle's dynamic or static crank spindle (`BbSpindle`) at `(0, 0)`.
    #[default]
    Bb,
    /// Aligns every bicycle's placed `Brp` at `(0, 0)` (falling back to `Bb` for `HeightOutOfRange`).
    Saddle,
    /// Aligns every bicycle's leveled tires on `y = 0` and `BbSpindle` on `x = 0`.
    Ground,
}

/// Configuration controlling row highlight, alignment, load state, and 1:1 region crop for [`scenario_scene`].
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct ScenarioSceneOptions {
    /// Returned `row_key` to highlight in solid primary stroke, or `None` to select `report.rows[0]`.
    pub selected_row_key: Option<String>,
    /// Shared alignment anchor across overlaid rows.
    pub anchor: StageAnchor,
    /// Static (unloaded) vs. dynamic (seated) placement state.
    pub load: LoadState,
    /// Full-bike framing or 1:1 zoomed saddle/cockpit envelope crop.
    pub region: ViewRegion,
}

impl Default for ScenarioSceneOptions {
    fn default() -> Self {
        Self {
            selected_row_key: None,
            anchor: StageAnchor::Bb,
            load: LoadState::Dynamic,
            region: ViewRegion::FullBike,
        }
    }
}

/// Builds a 1:1 comparison [`Scene`] for up to four rows from `report`.
///
/// Always highlights the active selected row (`selected_row_key`, defaulting to `report.rows[0]`)
/// in solid primary stroke (`LayerStyle::solid(0)`) and overlays up to three top-ranked
/// non-`HeightOutOfRange` sibling rows ghosted (`LayerStyle::ghost(1..=3)`), matching `svg`'s
/// 4-color CVD-safe palette while omitting unselected `HeightOutOfRange` rows from overlays.
/// When the selected
/// row is [`ScenarioRow::RearLimit`] under coupled hands, the target grip marker and acceptance
/// ellipse anchor to that row's clamped `placed_brp` while the target BRP marker remains at the
/// nominal target so the rail clamp miss stays visible. When the selected
/// row is `HeightOutOfRange`, renders its 8-part rear frameset at neutral configuration (plus
/// `best_bb_angle` if eccentric), draws its dynamic [`BrpParallelogram`] and target BRP height arc
/// when `options.load == LoadState::Dynamic`, and falls back to
/// [`OverlayAlignment::BottomBracketSpindle`] when `options.anchor == StageAnchor::Saddle`.
///
/// # Errors
///
/// Returns [`AnalysisError::Validation`] if `report.rows` is empty, `selected_row_key` does not
/// match any returned row, or scenario target/settings fail validation; propagates [`AnalysisError`]
/// from catalog lookups, build/frameset evaluation, or [`bike::compare_bikes_view`].
pub fn scenario_scene(
    catalog: &Catalog,
    report: &ScenarioReport,
    options: &ScenarioSceneOptions,
) -> Result<Scene, AnalysisError> {
    if report.rows.is_empty() {
        return Err(AnalysisError::Validation(
            "cannot build scenario scene from an empty ScenarioReport".into(),
        ));
    }

    let selected_idx = match &options.selected_row_key {
        Some(key) => report
            .rows
            .iter()
            .position(|row| row.row_key() == key)
            .ok_or_else(|| {
                AnalysisError::Validation(format!(
                    "selected_row_key {key:?} does not match any returned row"
                ))
            })?,
        None => 0,
    };
    let selected_row = &report.rows[selected_idx];

    let alignment = match (options.anchor, selected_row) {
        (StageAnchor::Bb, _) => OverlayAlignment::BottomBracketSpindle,
        (StageAnchor::Saddle, ScenarioRow::HeightOutOfRange { .. }) => {
            OverlayAlignment::BottomBracketSpindle
        }
        (StageAnchor::Saddle, _) => OverlayAlignment::PlacedBrp,
        (StageAnchor::Ground, _) => OverlayAlignment::GroundAndBottomBracketX,
    };

    let mut plotted_indices = Vec::with_capacity(4);
    plotted_indices.push(selected_idx);
    for (idx, row) in report.rows.iter().enumerate() {
        if plotted_indices.len() == 4 {
            break;
        }
        if idx == selected_idx || matches!(row, ScenarioRow::HeightOutOfRange { .. }) {
            continue;
        }
        plotted_indices.push(idx);
    }

    let title = scene_title(selected_row);
    let subtitle = format!(
        "{} · {} · {}",
        load_label(options.load),
        alignment_label(alignment),
        region_label(options.region),
    );

    match options.load {
        LoadState::Dynamic => {
            let mut prepared = Vec::with_capacity(plotted_indices.len());
            for (slot_idx, &row_idx) in plotted_indices.iter().enumerate() {
                let row = &report.rows[row_idx];
                let style = if slot_idx == 0 {
                    LayerStyle::solid(0)
                } else {
                    LayerStyle::ghost(slot_idx)
                };
                prepared.push(prepare_dynamic_entry(catalog, report, row, style)?);
            }

            let fit_target = report.fit_target.to_fit_target()?;
            let grip_ellipse = report
                .scenario
                .settings
                .grip_oval
                .map(GripOvalSpec::to_grip_oval)
                .transpose()?
                .map(TargetEllipse::from);
            // Anchor coupled hands to the clamped BRP on RearLimit while keeping target BRP
            // nominal so the saddle rail clamp miss remains visible.
            let grip_offset = match (
                selected_row,
                report.fit_target.hands_relation,
                fit_target.hands,
            ) {
                (
                    ScenarioRow::RearLimit { setup, .. },
                    ResolvedHandsRelation::CoupledToBrp { .. },
                    HandRelation::CoupledToBrp {
                        distance,
                        elevation_angle,
                    },
                ) => {
                    let placed_brp = Vector::<World>::new(
                        Mm::try_new(setup.dynamic_brp.x_mm)?,
                        Mm::try_new(setup.dynamic_brp.y_mm)?,
                    );
                    placed_brp + Vector::along(Heading::new(elevation_angle), distance)
                }
                _ => fit_target.grip_offset(),
            };
            let target_overlay = FitTargetOverlay {
                brp_offset: fit_target.brp_offset(),
                grip_offset,
                grip_ellipse,
                show_brp_arc: true,
            };

            let entries: Vec<DynamicBikeOverlayEntry<'_>> = prepared
                .iter()
                .map(|item| DynamicBikeOverlayEntry {
                    label: item.label.clone(),
                    placement: &item.placement,
                    sketches: &item.sketches,
                    style: item.style,
                    brp_reach: Some(&item.brp_reach),
                    cockpit_reach: item.cockpit_reach.as_ref(),
                })
                .collect();

            Ok(compare_bikes_view(
                title,
                subtitle,
                alignment,
                options.region,
                ComparisonOverlay::Dynamic {
                    entries: &entries,
                    target: Some(&target_overlay),
                },
            )
            .map_err(from_bike_error)?)
        }
        LoadState::Static => {
            let mut prepared = Vec::with_capacity(plotted_indices.len());
            for (slot_idx, &row_idx) in plotted_indices.iter().enumerate() {
                let row = &report.rows[row_idx];
                let style = if slot_idx == 0 {
                    LayerStyle::solid(0)
                } else {
                    LayerStyle::ghost(slot_idx)
                };
                prepared.push(prepare_static_entry(catalog, row, style)?);
            }

            let entries: Vec<StaticBikeOverlayEntry<'_>> = prepared
                .iter()
                .map(|item| StaticBikeOverlayEntry {
                    label: item.label.clone(),
                    placement: &item.placement,
                    sketches: &item.sketches,
                    style: item.style,
                })
                .collect();

            Ok(compare_bikes_view(
                title,
                subtitle,
                alignment,
                options.region,
                ComparisonOverlay::Static { entries: &entries },
            )
            .map_err(from_bike_error)?)
        }
    }
}

struct PreparedDynamicEntry {
    label: String,
    placement: GroundPlacement,
    sketches: LinkSketches,
    style: LayerStyle,
    brp_reach: BrpParallelogram,
    cockpit_reach: Option<CockpitReach>,
}

struct PreparedStaticEntry {
    label: String,
    placement: GroundPlacement,
    sketches: LinkSketches,
    style: LayerStyle,
}

fn prepare_dynamic_entry(
    catalog: &Catalog,
    report: &ScenarioReport,
    row: &ScenarioRow,
    style: LayerStyle,
) -> Result<PreparedDynamicEntry, AnalysisError> {
    let top_pitch = report.fit_target.saddle_top_pitch()?;
    match row {
        ScenarioRow::HeightOutOfRange { frameset, .. } => {
            let evaluated = evaluate_frameset(catalog, frameset)?;
            let (rear_parts, _, bb_angle) = resolve_frameset_parts(catalog, frameset)?;
            let sketches = rear_frameset_sketches(&rear_parts).map_err(from_bike_error)?;
            let saddle = catalog
                .saddle(&frameset.saddle_id)
                .map_err(from_data_lookup)?;
            let dyn_rail_pitch = saddle.spec().rail_pitch_for_top_pitch(top_pitch)?;
            let brp_reach = BrpParallelogram::from_tree(
                evaluated.dynamic_placement.tree(),
                &evaluated.dynamic_load,
                dyn_rail_pitch,
                bb_angle,
            )
            .map_err(from_bike_error)?;
            Ok(PreparedDynamicEntry {
                label: row_legend_label(row),
                placement: evaluated.dynamic_placement,
                sketches,
                style,
                brp_reach,
                cockpit_reach: None,
            })
        }
        ScenarioRow::Reached { build, .. }
        | ScenarioRow::HandsOutOfRange { build, .. }
        | ScenarioRow::RearLimit { build, .. } => {
            let evaluated = evaluate_build(catalog, build)?;
            let (parts, fork_sag, bb_angle) = resolve_build_parts(catalog, build)?;
            let sketches = bike_sketches(&parts).map_err(from_bike_error)?;
            let saddle = catalog.saddle(&build.saddle_id).map_err(from_data_lookup)?;
            let dyn_rail_pitch = saddle.spec().rail_pitch_for_top_pitch(top_pitch)?;
            let brp_reach = BrpParallelogram::from_tree(
                evaluated.dynamic_placement.tree(),
                &evaluated.dynamic_load,
                dyn_rail_pitch,
                bb_angle,
            )
            .map_err(from_bike_error)?;

            let max_spacers = Mm::try_new(
                report
                    .scenario
                    .settings
                    .max_spacers_mm
                    .max(build.stem_spacers_mm),
            )?;
            let spacer_step = Mm::try_new(report.scenario.settings.spacer_step_mm)?;
            let bar_heading = report.fit_target.bar_heading()?;
            let full_range_assembled =
                assemble_bike(&parts, fork_sag, max_spacers).map_err(from_bike_error)?;
            let cockpit_reach = CockpitReach::from_trees(
                &[full_range_assembled.tree],
                &full_range_assembled.dynamic_load,
                bar_heading,
                bb_angle,
                spacer_step,
            )
            .map_err(from_bike_error)?;

            Ok(PreparedDynamicEntry {
                label: row_legend_label(row),
                placement: evaluated.dynamic_placement,
                sketches,
                style,
                brp_reach,
                cockpit_reach: Some(cockpit_reach),
            })
        }
    }
}

fn prepare_static_entry(
    catalog: &Catalog,
    row: &ScenarioRow,
    style: LayerStyle,
) -> Result<PreparedStaticEntry, AnalysisError> {
    match row {
        ScenarioRow::HeightOutOfRange { frameset, .. } => {
            let evaluated = evaluate_frameset(catalog, frameset)?;
            let (rear_parts, _, _) = resolve_frameset_parts(catalog, frameset)?;
            let sketches = rear_frameset_sketches(&rear_parts).map_err(from_bike_error)?;
            Ok(PreparedStaticEntry {
                label: row_legend_label(row),
                placement: evaluated.static_placement,
                sketches,
                style,
            })
        }
        ScenarioRow::Reached { build, .. }
        | ScenarioRow::HandsOutOfRange { build, .. }
        | ScenarioRow::RearLimit { build, .. } => {
            let evaluated = evaluate_build(catalog, build)?;
            let (parts, _, _) = resolve_build_parts(catalog, build)?;
            let sketches = bike_sketches(&parts).map_err(from_bike_error)?;
            Ok(PreparedStaticEntry {
                label: row_legend_label(row),
                placement: evaluated.static_placement,
                sketches,
                style,
            })
        }
    }
}

fn scene_title(row: &ScenarioRow) -> String {
    match row {
        ScenarioRow::HeightOutOfRange {
            height_miss_mm,
            frameset,
            ..
        } => format!(
            "{} {} · {} (height miss {:+.1} mm)",
            frameset.frame_id, frameset.size, frameset.fork_id, height_miss_mm
        ),
        ScenarioRow::RearLimit {
            angle_miss_deg,
            build,
            ..
        } => format!(
            "{} {} · {} · {} (rear limit {:+.2}°)",
            build.frame_id, build.size, build.fork_id, build.stem_id, angle_miss_deg
        ),
        ScenarioRow::Reached { build, .. } | ScenarioRow::HandsOutOfRange { build, .. } => {
            format!(
                "{} {} · {} · {}",
                build.frame_id, build.size, build.fork_id, build.stem_id
            )
        }
    }
}

fn row_legend_label(row: &ScenarioRow) -> String {
    match row {
        ScenarioRow::HeightOutOfRange { frameset, .. } => {
            format!(
                "{} {} · {} (height miss)",
                frameset.frame_id, frameset.size, frameset.fork_id
            )
        }
        ScenarioRow::Reached { build, .. }
        | ScenarioRow::HandsOutOfRange { build, .. }
        | ScenarioRow::RearLimit { build, .. } => {
            format!(
                "{} {} · {} · {}",
                build.frame_id, build.size, build.fork_id, build.stem_id
            )
        }
    }
}

const fn load_label(load: LoadState) -> &'static str {
    match load {
        LoadState::Dynamic => "Dynamic",
        LoadState::Static => "Static",
    }
}

const fn alignment_label(alignment: OverlayAlignment) -> &'static str {
    match alignment {
        OverlayAlignment::BottomBracketSpindle => "BB spindle aligned",
        OverlayAlignment::PlacedBrp => "Placed BRP aligned",
        OverlayAlignment::GroundAndBottomBracketX => "Ground + BB X aligned",
    }
}

const fn region_label(region: ViewRegion) -> &'static str {
    match region {
        ViewRegion::FullBike => "Full bike",
        ViewRegion::SaddleEnvelope => "Saddle envelope",
        ViewRegion::CockpitEnvelope => "Cockpit envelope",
    }
}

#[cfg(test)]
mod tests {
    use std::path::{Path, PathBuf};
    use std::sync::atomic::{AtomicU64, Ordering};

    use bike::{Point, Shape, StyleRole};
    use data::load_data_dir;

    use super::*;
    use crate::scenario::{RowStatus, Scenario, load_scenarios_dir};
    use crate::solve::solve;

    static NEXT_TEMP_ID: AtomicU64 = AtomicU64::new(0);

    struct TempDataDir {
        path: PathBuf,
    }

    impl TempDataDir {
        fn copy_from_workspace() -> Self {
            let src = Path::new(env!("CARGO_MANIFEST_DIR")).join("../../data");
            let id = NEXT_TEMP_ID.fetch_add(1, Ordering::Relaxed);
            let path =
                std::env::temp_dir().join(format!("bikegeo-view-test-{}-{id}", std::process::id()));
            std::fs::create_dir_all(&path).expect("create temp data dir");
            for file in [
                "sources.toml",
                "frames.toml",
                "forks.toml",
                "seatposts.toml",
                "components.toml",
                "surveys.toml",
            ] {
                std::fs::copy(src.join(file), path.join(file)).expect("copy fixture TOML");
            }
            Self { path }
        }

        fn append_components(&self, extra: &str) {
            let file_path = self.path.join("components.toml");
            let mut content = std::fs::read_to_string(&file_path).expect("read components.toml");
            content.push('\n');
            content.push_str(extra);
            std::fs::write(file_path, content).expect("write components.toml");
        }
    }

    impl Drop for TempDataDir {
        fn drop(&mut self) {
            let _ = std::fs::remove_dir_all(&self.path);
        }
    }

    fn load_workspace() -> (Catalog, data::Surveys, PathBuf) {
        let data_dir = Path::new(env!("CARGO_MANIFEST_DIR")).join("../../data");
        let (catalog, surveys) = load_data_dir(&data_dir).expect("load workspace data");
        (catalog, surveys, data_dir)
    }

    #[test]
    fn scenario_scene_validates_empty_rows_and_unknown_selected_key() {
        let (catalog, surveys, _) = load_workspace();
        let empty_scenario = Scenario::from_toml_str(
            r#"
status = ["height_out_of_range"]
[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0
[fit.target]
kind = "survey"
survey = "fenrir-2026-11-30"
trial = "460mm"
hands = { kind = "coupled_to_brp" }
[settings]
spacer_step_mm = 30.0
max_spacers_mm = 30.0
[include]
frame = ["surly-krampus"]
size = ["XL"]
fork = ["surly_krampus_483"]
seatpost = ["redshift_shockstop_pro"]
stem = ["stem-market/80x+0"]
"#,
        )
        .unwrap();
        let empty_report = solve(&catalog, &surveys, &empty_scenario).unwrap();
        assert!(empty_report.rows.is_empty());
        assert!(matches!(
            scenario_scene(&catalog, &empty_report, &ScenarioSceneOptions::default()).unwrap_err(),
            AnalysisError::Validation(msg) if msg.contains("empty")
        ));

        let non_empty = Scenario::from_toml_str(
            r#"
fork_kind = "rigid"
[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0
[fit.target]
kind = "survey"
survey = "fenrir-2026-11-30"
trial = "460mm"
hands = { kind = "coupled_to_brp" }
[settings]
spacer_step_mm = 30.0
max_spacers_mm = 30.0
[include]
frame = ["surly-krampus"]
size = ["XL"]
fork = ["surly_krampus_483"]
seatpost = ["redshift_shockstop_pro"]
stem = ["stem-market/80x+0"]
"#,
        )
        .unwrap();
        let report = solve(&catalog, &surveys, &non_empty).unwrap();
        assert!(!report.rows.is_empty());
        let bad_opts = ScenarioSceneOptions {
            selected_row_key: Some("no-such-row-key".into()),
            ..ScenarioSceneOptions::default()
        };
        assert!(matches!(
            scenario_scene(&catalog, &report, &bad_opts).unwrap_err(),
            AnalysisError::Validation(msg) if msg.contains("no-such-row-key")
        ));
    }

    #[test]
    fn scenario_scene_covers_anchors_loads_regions_and_overlay_limits() {
        let (catalog, surveys, data_dir) = load_workspace();
        let scenarios =
            load_scenarios_dir(&data_dir.join("scenarios"), &catalog, &surveys).unwrap();
        let all_outcomes = &scenarios[0];
        let report = solve(&catalog, &surveys, all_outcomes.scenario()).unwrap();
        assert!(report.rows.len() > 4);

        // Selecting a non-first non-HeightOutOfRange row plots it at bike_0 (solid(0)) + 3 ghosts.
        let second_key = report
            .rows
            .iter()
            .filter(|r| !matches!(r, ScenarioRow::HeightOutOfRange { .. }))
            .nth(1)
            .unwrap()
            .row_key()
            .to_owned();

        for anchor in [StageAnchor::Bb, StageAnchor::Saddle, StageAnchor::Ground] {
            for load in [LoadState::Dynamic, LoadState::Static] {
                for region in [
                    ViewRegion::FullBike,
                    ViewRegion::SaddleEnvelope,
                    ViewRegion::CockpitEnvelope,
                ] {
                    let scene = scenario_scene(
                        &catalog,
                        &report,
                        &ScenarioSceneOptions {
                            selected_row_key: Some(second_key.clone()),
                            anchor,
                            load,
                            region,
                        },
                    )
                    .unwrap();

                    let bike_layers: Vec<_> = scene
                        .layers
                        .iter()
                        .filter(|l| l.name.starts_with("bike_"))
                        .collect();
                    assert_eq!(bike_layers.len(), 4);
                    assert_eq!(bike_layers[0].style, LayerStyle::solid(0));
                    assert_eq!(bike_layers[1].style, LayerStyle::ghost(1));
                    assert_eq!(bike_layers[2].style, LayerStyle::ghost(2));
                    assert_eq!(bike_layers[3].style, LayerStyle::ghost(3));

                    if region == ViewRegion::FullBike {
                        assert!(scene.view_bounds.is_none());
                    } else {
                        assert!(scene.view_bounds.is_some());
                    }

                    let target_layer = scene.layers.iter().find(|l| l.name == "fit_target");
                    match load {
                        LoadState::Dynamic => {
                            let target = target_layer.expect("Dynamic has fit_target");
                            assert!(
                                target
                                    .shapes
                                    .iter()
                                    .any(|s| matches!(s, Shape::Ellipse { .. }))
                            );
                            assert!(target.shapes.iter().any(|s| matches!(s, Shape::Arc { .. })));
                            assert!(scene.layers.iter().any(|l| l.name == "brp_reach_0"));
                            assert!(scene.layers.iter().any(|l| l.name == "cockpit_reach_0"));
                        }
                        LoadState::Static => {
                            assert!(target_layer.is_none());
                            assert!(!scene.layers.iter().any(|l| l.name == "brp_reach_0"));
                            assert!(!scene.layers.iter().any(|l| l.name == "cockpit_reach_0"));
                        }
                    }

                    // In Ground anchor, ground layer sits at y = 0.
                    if anchor == StageAnchor::Ground {
                        let ground = scene
                            .layers
                            .iter()
                            .find(|l| l.name == "ground")
                            .expect("ground layer");
                        assert!(ground.shapes.iter().any(|s| matches!(
                            s,
                            Shape::Segment { start, end, role: StyleRole::Ground }
                                if start.y().value().abs() < 1e-9 && end.y().value().abs() < 1e-9
                        )));
                    }

                    // In Bb anchor + Dynamic, Target BRP sits at resolved fit target coordinates.
                    if anchor == StageAnchor::Bb && load == LoadState::Dynamic {
                        let target = target_layer.unwrap();
                        let want_brp = Point::new(
                            Mm::try_new(report.fit_target.brp_mm.x_mm).unwrap(),
                            Mm::try_new(report.fit_target.brp_mm.y_mm).unwrap(),
                        );
                        assert!(target.shapes.iter().any(|s| matches!(
                            s,
                            Shape::Marker { point, label: Some(lbl), .. }
                                if lbl.starts_with("Target BRP")
                                    && point.distance_to(want_brp).value() < 1e-9
                        )));
                    }
                }
            }
        }
    }

    #[test]
    fn scenario_scene_omits_unselected_height_miss_and_renders_selected_height_miss() {
        let temp = TempDataDir::copy_from_workspace();
        temp.append_components(
            r#"
[[bottom_brackets]]
id = "test-eccentric-bb"
maker = { kind = "generic" }
kind = "eccentric"
spindle_offset_mm = { value = 8.5, assumed = true, note = "test eccentric BB" }
min_rotation_deg = { value = -180.0, assumed = true, note = "test eccentric BB" }
max_rotation_deg = { value = 180.0, assumed = true, note = "test eccentric BB" }
"#,
        );
        let (catalog, surveys) = load_data_dir(&temp.path).unwrap();

        // Build a report with 1 Reached (XL), 1 HeightOutOfRange (S), 1 HeightOutOfRange (M),
        // without grip_oval so grip_ellipse is None.
        let scenario = Scenario::from_toml_str(
            r#"
fork_kind = "rigid"
distinct_by = "per_frame_size"
order_by = [{ axis = "grip_miss_distance_mm", direction = "asc" }]

[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0

[fit.target]
kind = "survey"
survey = "fenrir-2026-11-30"
trial = "460mm"
hands = { kind = "coupled_to_brp" }

[settings]
spacer_step_mm = 30.0
max_spacers_mm = 30.0
eccentric_bb_step_deg = 90.0

[include]
frame = ["surly-krampus"]
size = ["S", "M", "XL"]
bottom_bracket = ["test-eccentric-bb"]
lower_headset_cup = ["generic-ec44-12"]
fork = ["enve_mountain_boost-490x44"]
seatpost = ["redshift_shockstop_pro"]
stem = ["stem-market/80x+0"]
"#,
        )
        .unwrap();
        let report = solve(&catalog, &surveys, &scenario).unwrap();
        assert_eq!(report.rows.len(), 3);
        assert_eq!(report.rows[0].status(), RowStatus::Reached);
        assert_eq!(report.rows[1].status(), RowStatus::HeightOutOfRange);
        assert_eq!(report.rows[2].status(), RowStatus::HeightOutOfRange);

        // 1. Default selection (Reached): omits both unselected HeightOutOfRange siblings -> 1 bike layer!
        let default_scene =
            scenario_scene(&catalog, &report, &ScenarioSceneOptions::default()).unwrap();
        let bike_layers: Vec<_> = default_scene
            .layers
            .iter()
            .filter(|l| l.name.starts_with("bike_"))
            .collect();
        assert_eq!(bike_layers.len(), 1);
        let target = default_scene
            .layers
            .iter()
            .find(|l| l.name == "fit_target")
            .unwrap();
        assert!(
            !target
                .shapes
                .iter()
                .any(|s| matches!(s, Shape::Ellipse { .. }))
        );

        // 2. Selecting HeightOutOfRange row with StageAnchor::Saddle falls back to BbSpindle alignment,
        // includes the 1 Reached sibling ghosted (omitting the other HeightOutOfRange), shows
        // dynamic BrpParallelogram and target BRP arc, and has no cockpit_reach_0.
        let height_key = report.rows[1].row_key().to_owned();
        let height_dyn = scenario_scene(
            &catalog,
            &report,
            &ScenarioSceneOptions {
                selected_row_key: Some(height_key.clone()),
                anchor: StageAnchor::Saddle,
                load: LoadState::Dynamic,
                region: ViewRegion::CockpitEnvelope,
            },
        )
        .unwrap();
        assert_eq!(
            height_dyn.subtitle,
            "Dynamic · BB spindle aligned · Cockpit envelope"
        );
        let h_bikes: Vec<_> = height_dyn
            .layers
            .iter()
            .filter(|l| l.name.starts_with("bike_"))
            .collect();
        assert_eq!(h_bikes.len(), 2);
        assert_eq!(h_bikes[0].style, LayerStyle::solid(0));
        assert_eq!(h_bikes[1].style, LayerStyle::ghost(1));
        assert!(height_dyn.layers.iter().any(|l| l.name == "brp_reach_0"));
        assert!(
            !height_dyn
                .layers
                .iter()
                .any(|l| l.name == "cockpit_reach_0")
        );
        assert!(height_dyn.view_bounds.is_some());
        let h_target = height_dyn
            .layers
            .iter()
            .find(|l| l.name == "fit_target")
            .unwrap();
        assert!(
            h_target
                .shapes
                .iter()
                .any(|s| matches!(s, Shape::Arc { .. }))
        );

        // Also test Static load on the selected HeightOutOfRange row.
        let height_static = scenario_scene(
            &catalog,
            &report,
            &ScenarioSceneOptions {
                selected_row_key: Some(height_key),
                anchor: StageAnchor::Bb,
                load: LoadState::Static,
                region: ViewRegion::FullBike,
            },
        )
        .unwrap();
        assert!(!height_static.layers.iter().any(|l| l.name == "fit_target"));
        assert!(!height_static.layers.iter().any(|l| l.name == "brp_reach_0"));
    }

    #[test]
    fn scenario_scene_anchors_coupled_grip_target_to_placed_brp_on_rear_limit() {
        let (catalog, surveys, _) = load_workspace();

        // Force a RearLimit setup under CoupledToBrp by requesting a steep BRP angle beyond rail limits.
        let coupled_scenario = Scenario::from_toml_str(
            r#"
status = ["rear_limit"]
fork_kind = "rigid"

[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0

[fit.target]
kind = "explicit"
brp_height_mm = 735.0
brp_angle_deg = 80.0
hands = { kind = "coupled_to_brp", brp_to_grip_delta_mm = { x_mm = 710.0, y_mm = 20.0 } }

[settings]
spacer_step_mm = 30.0
max_spacers_mm = 30.0

[settings.grip_oval]
semi_minor_mm = 10.0
semi_major_mm = 20.0
major_axis_heading_deg = 60.0

[include]
frame = ["surly-krampus"]
size = ["XL"]
fork = ["surly_krampus_483"]
seatpost = ["redshift_shockstop_pro"]
stem = ["stem-market/80x+0"]
"#,
        )
        .unwrap();
        let report = solve(&catalog, &surveys, &coupled_scenario).unwrap();
        assert!(!report.rows.is_empty());
        let (build, setup) = match &report.rows[0] {
            ScenarioRow::RearLimit { build, setup, .. } => (build, setup),
            other => panic!("expected RearLimit row, got {:?}", other.status()),
        };
        let ResolvedHandsRelation::CoupledToBrp {
            brp_to_grip_delta_mm,
            ..
        } = report.fit_target.hands_relation
        else {
            panic!("expected CoupledToBrp hands_relation");
        };

        let fit_target = report.fit_target.to_fit_target().unwrap();
        let scene = scenario_scene(&catalog, &report, &ScenarioSceneOptions::default()).unwrap();
        let target_layer = scene
            .layers
            .iter()
            .find(|l| l.name == "fit_target")
            .expect("Dynamic RearLimit has fit_target");

        let want_brp = Point::new(
            Mm::try_new(fit_target.brp_offset().dx().value()).unwrap(),
            Mm::try_new(fit_target.brp_offset().dy().value()).unwrap(),
        );
        let placed_brp = Vector::<World>::new(
            Mm::try_new(setup.dynamic_brp.x_mm).unwrap(),
            Mm::try_new(setup.dynamic_brp.y_mm).unwrap(),
        );
        // Nominal target BRP differs from clamped placed_brp so the rail clamp miss stays visible.
        assert!((fit_target.brp_offset() - placed_brp).norm().value() > 1.0);

        let brp_to_grip = Vector::<World>::new(
            Mm::try_new(brp_to_grip_delta_mm.x_mm).unwrap(),
            Mm::try_new(brp_to_grip_delta_mm.y_mm).unwrap(),
        );
        let want_grip = Point::origin() + placed_brp + brp_to_grip;

        let target_brp_pt = target_layer
            .shapes
            .iter()
            .find_map(|s| match s {
                Shape::Marker {
                    point,
                    label: Some(lbl),
                    ..
                } if lbl.starts_with("Target BRP") => Some(*point),
                _ => None,
            })
            .expect("Target BRP marker");
        assert!(target_brp_pt.distance_to(want_brp).value() < 1e-9);

        let target_grip_pt = target_layer
            .shapes
            .iter()
            .find_map(|s| match s {
                Shape::Marker {
                    point,
                    label: Some(lbl),
                    ..
                } if lbl.starts_with("Target Grip") => Some(*point),
                _ => None,
            })
            .expect("Target Grip marker");
        assert!(target_grip_pt.distance_to(want_grip).value() < 1e-9);

        let ellipse_center = target_layer
            .shapes
            .iter()
            .find_map(|s| match s {
                Shape::Ellipse { center, .. } => Some(*center),
                _ => None,
            })
            .expect("grip_ellipse shape");
        assert!(ellipse_center.distance_to(want_grip).value() < 1e-9);

        let evaluated = evaluate_build(&catalog, build).unwrap();
        let rendered_miss = evaluated.grip_offset - (target_grip_pt - Point::origin());
        let reported_miss = Vector::<World>::new(
            Mm::try_new(setup.grip_miss_mm.x_mm).unwrap(),
            Mm::try_new(setup.grip_miss_mm.y_mm).unwrap(),
        );
        assert!((rendered_miss - reported_miss).norm().value() < 1e-9);

        // Under FixedHands on the same RearLimit clamp, Target Grip stays at nominal fit_target.grip_offset().
        let fixed_scenario = Scenario::from_toml_str(
            r#"
status = ["rear_limit"]
fork_kind = "rigid"

[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0

[fit.target]
kind = "explicit"
brp_height_mm = 735.0
brp_angle_deg = 80.0
hands = { kind = "fixed_hands", grip_mm = { x_mm = 460.0, y_mm = 755.0 } }

[settings]
spacer_step_mm = 30.0
max_spacers_mm = 30.0

[include]
frame = ["surly-krampus"]
size = ["XL"]
fork = ["surly_krampus_483"]
seatpost = ["redshift_shockstop_pro"]
stem = ["stem-market/80x+0"]
"#,
        )
        .unwrap();
        let fixed_report = solve(&catalog, &surveys, &fixed_scenario).unwrap();
        assert_eq!(fixed_report.rows[0].status(), RowStatus::RearLimit);
        let fixed_target = fixed_report.fit_target.to_fit_target().unwrap();
        let fixed_scene =
            scenario_scene(&catalog, &fixed_report, &ScenarioSceneOptions::default()).unwrap();
        let fixed_grip_pt = fixed_scene
            .layers
            .iter()
            .find(|l| l.name == "fit_target")
            .unwrap()
            .shapes
            .iter()
            .find_map(|s| match s {
                Shape::Marker {
                    point,
                    label: Some(lbl),
                    ..
                } if lbl.starts_with("Target Grip") => Some(*point),
                _ => None,
            })
            .unwrap();
        assert!(
            fixed_grip_pt
                .distance_to(Point::origin() + fixed_target.grip_offset())
                .value()
                < 1e-9
        );
    }

    #[test]
    fn scenario_scene_renders_report_with_only_height_out_of_range_rows() {
        let (catalog, surveys, _) = load_workspace();
        let scenario = Scenario::from_toml_str(
            r#"
fork_kind = "rigid"

[fit]
saddle_top_pitch_deg = 0.0
bar_heading_deg = 0.0

[fit.target]
kind = "survey"
survey = "fenrir-2026-11-30"
trial = "460mm"
hands = { kind = "coupled_to_brp" }

[settings]
spacer_step_mm = 30.0
max_spacers_mm = 30.0

[include]
frame = ["surly-krampus"]
size = ["S", "M"]
fork = ["surly_krampus_483"]
seatpost = ["redshift_shockstop_pro"]
stem = ["stem-market/80x+0"]
"#,
        )
        .unwrap();
        let report = solve(&catalog, &surveys, &scenario).unwrap();
        assert!(report.rows.len() > 1);
        assert!(
            report
                .rows
                .iter()
                .all(|r| r.status() == RowStatus::HeightOutOfRange)
        );

        for load in [LoadState::Static, LoadState::Dynamic] {
            let scene = scenario_scene(
                &catalog,
                &report,
                &ScenarioSceneOptions {
                    selected_row_key: None,
                    anchor: StageAnchor::Saddle,
                    load,
                    region: ViewRegion::CockpitEnvelope,
                },
            )
            .unwrap();

            assert!(scene.subtitle.contains("BB spindle aligned"));
            assert!(scene.subtitle.contains("Cockpit envelope"));
            assert!(scene.view_bounds.is_some());

            let bike_layers: Vec<_> = scene
                .layers
                .iter()
                .filter(|l| l.name.starts_with("bike_"))
                .collect();
            assert_eq!(bike_layers.len(), 1);
            assert_eq!(bike_layers[0].style, LayerStyle::solid(0));
            assert!(!scene.layers.iter().any(|l| l.name == "cockpit_reach_0"));

            match load {
                LoadState::Dynamic => {
                    assert!(scene.layers.iter().any(|l| l.name == "brp_reach_0"));
                    assert!(scene.layers.iter().any(|l| l.name == "fit_target"));
                }
                LoadState::Static => {
                    assert!(!scene.layers.iter().any(|l| l.name == "brp_reach_0"));
                    assert!(!scene.layers.iter().any(|l| l.name == "fit_target"));
                }
            }
        }
    }
}
