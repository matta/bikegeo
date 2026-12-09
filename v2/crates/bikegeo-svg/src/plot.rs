//! Generic independent-axis XY [`Plot`] SVG renderer with automated label placement.

use bikegeo_core::{Plot, PlotShape, StyleRole};

use crate::box_layout::{
    DEFAULT_CANVAS_MARGIN, FlowLegendLayout, HeaderSpec, LegendEntry, LegendSwatch, PanelLayout,
    SinglePanelSpec, draw_header, draw_legend_flow, layout_legend_flow,
    layout_panel_with_optional_key,
};
use crate::colors::{self, palette_color};
use crate::common::{
    AxisRange, BadgeAnchorMark, DataBounds, LayoutReport, Viewport, decimal_places_for_step,
    draw_badge_key, draw_grid_lines, draw_placed_annotations_with_anchor_mark, grid_ticks,
    nice_step, normalize_zero, resolve_grid_step,
};
use crate::drawable::{Drawable, draw_primitives};
use crate::label_layout::{Annotation, FillMode, PxPoint, Tier1Content};
use crate::style::{self, StrokeStyle, StyleContext, region_fill_opacity, resolve_stroke};
use crate::svg_writer::{Fill, PxSize, SvgWriter, TextAnchor};

const PLOT_PANEL_SPEC: SinglePanelSpec =
    SinglePanelSpec::standard(1000.0, 84.0, 76.0, 390.0, 294.0);

const PLOT_MIN_HEIGHT: f64 = 560.0;
const AUTO_BOUNDS_PAD_FRAC: f64 = 0.06;
const DEGENERATE_AXIS_PAD: f64 = 1.0;
const FALLBACK_AXIS_RANGE: AxisRange = AxisRange::new(0.0, 1.0);
const DEFAULT_TICK_DIVISOR: f64 = 6.0;
const MIN_AUTO_TICK_STEP: f64 = 1e-6;
const AXIS_ROTATE_VERTICAL_DEG: f64 = -90.0;

// Axis tick, title, and bottom legend spacings relative to `plot_rect` (px).
const PLOT_X_TICK_OFFSET: f64 = 18.0;
const PLOT_Y_TICK_GAP: f64 = 8.0;
const PLOT_Y_TICK_BASELINE: f64 = 4.0;
const PLOT_X_TITLE_OFFSET: f64 = 36.0;
const PLOT_Y_TITLE_X: f64 = 22.0;
const PLOT_LEGEND_TOP_GAP: f64 = 66.0;
const PLOT_LEGEND_ROW_HEIGHT: f64 = 18.0;
const PLOT_LEGEND_BOTTOM_PAD: f64 = 24.0;

fn resolve_axis_bounds(explicit: Option<(f64, f64)>, data: AxisRange) -> AxisRange {
    if let Some((lo, hi)) = explicit
        && lo.is_finite()
        && hi.is_finite()
        && lo < hi
    {
        return AxisRange::new(lo, hi);
    }
    if !data.min.is_finite() || !data.max.is_finite() {
        return FALLBACK_AXIS_RANGE;
    }
    let half_span = data.half_span();
    if half_span <= 0.5e-9 {
        data.padded(DEGENERATE_AXIS_PAD)
    } else {
        data.padded(half_span * (2.0 * AUTO_BOUNDS_PAD_FRAC))
    }
}

fn format_tick(val: f64, step: f64, unit_suffix: &str) -> String {
    let v = normalize_zero(val);
    let decimals = decimal_places_for_step(step);
    format!("{v:.decimals$}{unit_suffix}")
}

fn project_plot_drawables(plot: &Plot, vp: &Viewport) -> Vec<Drawable> {
    let mut drawables = Vec::new();
    for layer in &plot.layers {
        for shape in &layer.shapes {
            match shape {
                PlotShape::Segment { start, end, role } => {
                    drawables.push(Drawable::Line {
                        a: vp.px_plot(*start),
                        b: vp.px_plot(*end),
                        stroke: resolve_stroke(*role, layer.style, StyleContext::Plot),
                        round_cap: false,
                        obstacle: true,
                    });
                }
                PlotShape::Polyline { points, role } if points.len() >= 2 => {
                    drawables.push(Drawable::Polyline {
                        points: points.iter().map(|&p| vp.px_plot(p)).collect(),
                        stroke: resolve_stroke(*role, layer.style, StyleContext::Plot),
                        rounded: true,
                        obstacle: true,
                    });
                }
                PlotShape::Polygon { points, role } if points.len() >= 3 => {
                    let st = resolve_stroke(*role, layer.style, StyleContext::Plot);
                    let fill_opacity = region_fill_opacity(*role, layer.style, StyleContext::Plot);
                    drawables.push(Drawable::Polygon {
                        points: points.iter().map(|&p| vp.px_plot(p)).collect(),
                        fill: Fill::new(st.color, fill_opacity),
                        stroke: (st.width > 0.0).then_some(st),
                        round_join: false,
                        obstacle: *role != StyleRole::Region,
                    });
                }
                PlotShape::Marker { point, role, .. } => {
                    let st = resolve_stroke(*role, layer.style, StyleContext::Plot);
                    drawables.push(Drawable::Circle {
                        center: vp.px_plot(*point),
                        radius: style::MARKER_RADIUS_JOINT,
                        fill: Some(Fill::new(st.color, st.opacity)),
                        stroke: Some(StrokeStyle::solid(
                            colors::CANVAS_BG,
                            style::STROKE_WORLD_AXES,
                        )),
                        obstacle_fill: Some(FillMode::Filled),
                    });
                }
                PlotShape::Polyline { .. } | PlotShape::Polygon { .. } => {}
            }
        }
    }
    drawables
}

fn plot_annotations(
    plot: &Plot,
    vp: &Viewport,
    cull_bounds: Option<DataBounds>,
) -> Vec<Annotation> {
    let center = vp.rect().center();
    let in_bounds =
        |pt: bikegeo_core::PlotPoint| cull_bounds.is_none_or(|cull| cull.contains(pt.x(), pt.y()));
    let mut annotations = Vec::new();
    for layer in &plot.layers {
        for shape in &layer.shapes {
            if let PlotShape::Marker {
                point,
                label: Some(text),
                role,
            } = shape
                && in_bounds(*point)
            {
                let st = resolve_stroke(*role, layer.style, StyleContext::Plot);
                annotations.push(Annotation {
                    anchor: vp.px_plot(*point),
                    title: text.clone(),
                    detail: None,
                    color: st.color,
                    outward_hint: Some(center),
                });
            }
        }
        for label in &layer.labels {
            if !in_bounds(label.point) {
                continue;
            }
            let st = resolve_stroke(label.role, layer.style, StyleContext::Plot);
            annotations.push(Annotation {
                anchor: vp.px_plot(label.point),
                title: label.text.clone(),
                detail: None,
                color: st.color,
                outward_hint: Some(center),
            });
        }
    }
    annotations
}

fn plot_legend_entries(plot: &Plot) -> Vec<LegendEntry> {
    plot.layers
        .iter()
        .filter_map(|layer| {
            layer.legend_label.as_ref().map(|label| {
                let color = layer
                    .style
                    .series_index
                    .map(palette_color)
                    .unwrap_or(colors::INK_PRIMARY);
                LegendEntry {
                    label: label.clone(),
                    swatch: LegendSwatch::Box {
                        fill: Fill::new(color, style::FILL_SWATCH),
                        stroke: Some(StrokeStyle::solid(color, style::STROKE_JOINT)),
                    },
                }
            })
        })
        .collect()
}

struct PlotPlan<'a> {
    plot: &'a Plot,
    size: PxSize,
    bounds: DataBounds,
    panel: PanelLayout<Viewport>,
    x_step: f64,
    y_step: f64,
    x_ticks: Vec<f64>,
    y_ticks: Vec<f64>,
    legend: FlowLegendLayout,
    report: LayoutReport,
}

/// Renders an independent-axis XY [`Plot`] to a deterministic, self-contained SVG string.
///
/// Uses the shared geometry-aware [`crate::label_layout`] engine so labels never
/// collide with curves, reference lines, or one another.
pub fn render_plot(plot: &Plot) -> String {
    render_plot_with_layout(plot).0
}

/// Renders an independent-axis XY [`Plot`] and returns the resulting [`LayoutReport`].
pub fn render_plot_with_layout(plot: &Plot) -> (String, LayoutReport) {
    let plan = plan_plot(plot);
    (emit_plot(&plan), plan.report)
}

fn plan_plot(plot: &Plot) -> PlotPlan<'_> {
    let data = match plot.data_bounds() {
        Some((min_pt, max_pt)) => {
            DataBounds::from_extents(min_pt.x(), max_pt.x(), min_pt.y(), max_pt.y())
        }
        None => DataBounds::new(FALLBACK_AXIS_RANGE, FALLBACK_AXIS_RANGE),
    };
    let bounds = DataBounds::new(
        resolve_axis_bounds(plot.x_axis.bounds(), data.x),
        resolve_axis_bounds(plot.y_axis.bounds(), data.y),
    );
    let has_explicit_bounds = plot.x_axis.bounds().is_some() || plot.y_axis.bounds().is_some();

    let panel = layout_panel_with_optional_key(&PLOT_PANEL_SPEC, Tier1Content::TitleOnly, |rect| {
        let vp = Viewport::anisotropic(rect, bounds);
        let drawables = project_plot_drawables(plot, &vp);
        let cull = has_explicit_bounds.then(|| vp.cull_bounds());
        let annotations = plot_annotations(plot, &vp, cull);
        (vp, drawables, annotations)
    });

    let raw_x_step = plot.x_axis.tick_step().unwrap_or_else(|| {
        nice_step(
            bounds.x.half_span() * (2.0 / DEFAULT_TICK_DIVISOR),
            MIN_AUTO_TICK_STEP,
        )
    });
    let raw_y_step = plot.y_axis.tick_step().unwrap_or_else(|| {
        nice_step(
            bounds.y.half_span() * (2.0 / DEFAULT_TICK_DIVISOR),
            MIN_AUTO_TICK_STEP,
        )
    });
    let x_step = resolve_grid_step(bounds.x, raw_x_step);
    let y_step = resolve_grid_step(bounds.y, raw_y_step);
    let x_ticks = grid_ticks(bounds.x, x_step);
    let y_ticks = grid_ticks(bounds.y, y_step);

    let legend = layout_legend_flow(
        PxPoint::new(
            PLOT_PANEL_SPEC.left_gutter,
            panel.plot_rect.bottom + PLOT_LEGEND_TOP_GAP,
        ),
        PLOT_PANEL_SPEC.canvas_width - DEFAULT_CANVAS_MARGIN,
        PLOT_LEGEND_ROW_HEIGHT,
        PLOT_LEGEND_BOTTOM_PAD,
        plot_legend_entries(plot),
    );
    let height = PLOT_MIN_HEIGHT.max(legend.bottom_y);
    let report = LayoutReport::from_layout(&panel.label_layout);

    PlotPlan {
        plot,
        size: PxSize::new(PLOT_PANEL_SPEC.canvas_width, height),
        bounds,
        panel,
        x_step,
        y_step,
        x_ticks,
        y_ticks,
        legend,
        report,
    }
}

fn emit_plot(plan: &PlotPlan<'_>) -> String {
    let mut w = SvgWriter::new(plan.size);
    draw_header(
        &mut w,
        HeaderSpec::STANDARD,
        &plan.plot.title,
        &plan.plot.subtitle,
    );
    w.defs(|w| w.clip_rect("plot-clip", plan.panel.plot_rect));
    w.rect(
        plan.panel.plot_rect,
        Some(Fill::solid(colors::PLOT_BG)),
        Some(StrokeStyle::solid(colors::BORDER, style::STROKE_HAIRLINE)),
        None,
    );

    w.clipped_group("plot-clip", |w| {
        draw_grid_lines(w, &plan.panel.viewport, &plan.x_ticks, &plan.y_ticks);
        draw_primitives(w, &plan.panel.drawables);
        if plan.plot.layers.is_empty() {
            w.text(
                plan.panel.plot_rect.center(),
                "(empty plot)",
                style::EMPTY_NOTE,
                colors::INK_MUTED,
                TextAnchor::Middle,
            );
        }
        draw_placed_annotations_with_anchor_mark(
            w,
            &plan.panel.label_layout,
            Tier1Content::TitleOnly,
            BadgeAnchorMark::None,
        );
    });

    if let Some((divider_x, key_rect)) = plan.panel.key_column {
        draw_badge_key(&mut w, divider_x, key_rect, &plan.panel.label_layout);
    }

    for &gx in &plan.x_ticks {
        let p = plan.panel.viewport.px_xy(gx, plan.bounds.y.min);
        let text = format_tick(gx, plan.x_step, &plan.plot.x_axis.unit_suffix);
        w.text(
            PxPoint::new(p.x, plan.panel.plot_rect.bottom + PLOT_X_TICK_OFFSET),
            &text,
            style::PLOT_TICK,
            colors::STROKE_SECONDARY,
            TextAnchor::Middle,
        );
    }
    for &gy in &plan.y_ticks {
        let p = plan.panel.viewport.px_xy(plan.bounds.x.min, gy);
        let text = format_tick(gy, plan.y_step, &plan.plot.y_axis.unit_suffix);
        w.text(
            PxPoint::new(
                plan.panel.plot_rect.left - PLOT_Y_TICK_GAP,
                p.y + PLOT_Y_TICK_BASELINE,
            ),
            &text,
            style::PLOT_TICK,
            colors::STROKE_SECONDARY,
            TextAnchor::End,
        );
    }

    let plot_center = plan.panel.plot_rect.center();
    w.text(
        PxPoint::new(
            plot_center.x,
            plan.panel.plot_rect.bottom + PLOT_X_TITLE_OFFSET,
        ),
        &plan.plot.x_axis.label,
        style::AXIS_TITLE,
        colors::INK_LABEL,
        TextAnchor::Middle,
    );
    w.rotated_text(
        PxPoint::new(PLOT_Y_TITLE_X, plot_center.y),
        AXIS_ROTATE_VERTICAL_DEG,
        &plan.plot.y_axis.label,
        style::AXIS_TITLE,
        colors::INK_LABEL,
        TextAnchor::Middle,
    );

    draw_legend_flow(&mut w, &plan.legend);
    w.finish()
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::label_layout::LayoutTier;
    use bikegeo_core::{LayerStyle, PlotAxisSpec, PlotLabel, PlotLayer, PlotPoint};

    #[test]
    fn plan_plot_handles_empty_plot_and_all_primitives() {
        let empty_plot = Plot::new(
            "Empty",
            "no data",
            PlotAxisSpec::auto("X", ""),
            PlotAxisSpec::auto("Y", "°"),
            Vec::new(),
        );
        let empty_plan = plan_plot(&empty_plot);
        assert!(empty_plan.plot.layers.is_empty());
        assert_eq!(empty_plan.report.tier, LayoutTier::Empty);
        let empty_svg = emit_plot(&empty_plan);
        assert!(empty_svg.starts_with("<svg "));
        assert!(empty_svg.trim_end().ends_with("</svg>"));
        assert!(empty_svg.contains("(empty plot)"));
        assert!(!empty_svg.contains("NaN"));
        assert!(!empty_svg.contains("inf"));

        let plot = Plot::new(
            "Sample Plot",
            "auto bounds",
            PlotAxisSpec::auto("Fork A2C (mm)", ""),
            PlotAxisSpec::new("BRP Angle (°)", "°", Some((72.0, 76.0)), Some(0.5)).unwrap(),
            vec![
                PlotLayer {
                    name: "band".into(),
                    legend_label: None,
                    style: LayerStyle::neutral(),
                    shapes: vec![
                        PlotShape::Polygon {
                            points: vec![
                                PlotPoint::new(480.0, 73.0).unwrap(),
                                PlotPoint::new(500.0, 73.0).unwrap(),
                                PlotPoint::new(500.0, 73.5).unwrap(),
                                PlotPoint::new(480.0, 73.5).unwrap(),
                            ],
                            role: StyleRole::Region,
                        },
                        PlotShape::Segment {
                            start: PlotPoint::new(490.0, 72.0).unwrap(),
                            end: PlotPoint::new(490.0, 76.0).unwrap(),
                            role: StyleRole::Guide,
                        },
                    ],
                    labels: vec![PlotLabel {
                        point: PlotPoint::new(490.0, 75.5).unwrap(),
                        text: "Ref 490".into(),
                        role: StyleRole::Reference,
                    }],
                },
                PlotLayer {
                    name: "series_0".into(),
                    legend_label: Some("Frame A".into()),
                    style: LayerStyle::solid(0),
                    shapes: vec![
                        PlotShape::Polyline {
                            points: vec![
                                PlotPoint::new(480.0, 74.8).unwrap(),
                                PlotPoint::new(500.0, 73.9).unwrap(),
                            ],
                            role: StyleRole::PrimaryOutline,
                        },
                        PlotShape::Marker {
                            point: PlotPoint::new(485.0, 74.6).unwrap(),
                            label: Some("Sample".into()),
                            role: StyleRole::Landmark,
                        },
                    ],
                    labels: Vec::new(),
                },
            ],
        );

        let plan = plan_plot(&plot);
        assert_eq!(plan.report.overlap_count, 0);
        assert_eq!(plan.report.leader_box_overlaps, 0);
        assert_ne!(plan.report.tier, LayoutTier::DegradedBackstop);

        // Plot Region polygons stay borderless (`stroke: None`) and non-blocking (`obstacle: false`).
        assert!(plan.panel.drawables.iter().any(|d| matches!(
            d,
            Drawable::Polygon {
                stroke: None,
                obstacle: false,
                ..
            }
        )));
        assert!(
            plan.panel
                .drawables
                .iter()
                .any(|d| matches!(d, Drawable::Line { .. }))
        );
        assert!(
            plan.panel
                .drawables
                .iter()
                .any(|d| matches!(d, Drawable::Polyline { .. }))
        );
        assert!(
            plan.panel
                .drawables
                .iter()
                .any(|d| matches!(d, Drawable::Circle { .. }))
        );

        assert_eq!(plan.legend.items.len(), 1);
        assert_eq!(plan.legend.items[0].1.label, "Frame A");

        let y_tick_labels: Vec<String> = plan
            .y_ticks
            .iter()
            .map(|&y| format_tick(y, plan.y_step, &plot.y_axis.unit_suffix))
            .collect();
        assert!(y_tick_labels.iter().any(|t| t == "72.5°"));

        let titles: Vec<&str> = plan
            .panel
            .label_layout
            .placed
            .iter()
            .map(|p| p.title.as_str())
            .collect();
        assert!(titles.contains(&"Ref 490"));
        assert!(titles.contains(&"Sample"));

        let svg = emit_plot(&plan);
        assert!(svg.starts_with("<svg "));
        assert!(svg.trim_end().ends_with("</svg>"));
        assert!(!svg.contains("NaN"));
        assert!(!svg.contains("inf"));
    }

    #[test]
    fn plan_plot_terminates_on_extreme_magnitudes() {
        let base = 1e12_f64;
        let plot = Plot::new(
            "Extreme",
            "scale test",
            PlotAxisSpec::auto("X", ""),
            PlotAxisSpec::auto("Y", ""),
            vec![PlotLayer {
                name: "far".into(),
                legend_label: None,
                style: LayerStyle::neutral(),
                shapes: vec![PlotShape::Segment {
                    start: PlotPoint::new(base, base).unwrap(),
                    end: PlotPoint::new(base + 10.0, base + 10.0).unwrap(),
                    role: StyleRole::PrimaryOutline,
                }],
                labels: Vec::new(),
            }],
        );
        let plan = plan_plot(&plot);
        assert!(plan.size.width.is_finite() && plan.size.height.is_finite());
        assert!(plan.x_ticks.iter().all(|v| v.is_finite()));
        assert!(plan.y_ticks.iter().all(|v| v.is_finite()));
        let svg = emit_plot(&plan);
        assert!(svg.starts_with("<svg "));
        assert!(svg.trim_end().ends_with("</svg>"));
        assert!(!svg.contains("NaN"));
        assert!(!svg.contains("inf"));
    }

    #[test]
    fn plan_plot_formats_fine_scale_ticks_distinctly_without_overshoot() {
        let fine = Plot::new(
            "Fine",
            "0.005 step",
            PlotAxisSpec::new("X", "", Some((0.0, 0.03)), Some(0.005)).unwrap(),
            PlotAxisSpec::new("Y", "", Some((0.0, 3.5e-6)), Some(1e-6)).unwrap(),
            vec![PlotLayer {
                name: "pts".into(),
                legend_label: None,
                style: LayerStyle::neutral(),
                shapes: vec![PlotShape::Marker {
                    point: PlotPoint::new(0.015, 2e-6).unwrap(),
                    label: None,
                    role: StyleRole::Landmark,
                }],
                labels: Vec::new(),
            }],
        );

        let plan = plan_plot(&fine);
        let x_labels: Vec<String> = plan
            .x_ticks
            .iter()
            .map(|&v| format_tick(v, plan.x_step, &fine.x_axis.unit_suffix))
            .collect();
        let y_labels: Vec<String> = plan
            .y_ticks
            .iter()
            .map(|&v| format_tick(v, plan.y_step, &fine.y_axis.unit_suffix))
            .collect();
        assert!(x_labels.contains(&"0.000".to_string()));
        assert!(x_labels.contains(&"0.005".to_string()));
        assert!(x_labels.contains(&"0.015".to_string()));
        assert!(x_labels.contains(&"0.030".to_string()));
        assert!(y_labels.contains(&"0.000000".to_string()));
        assert!(y_labels.contains(&"0.000003".to_string()));
        assert!(!y_labels.contains(&"0.000004".to_string()));
    }

    #[test]
    fn plan_plot_grows_height_for_wrapping_legend_and_preserves_ghost_polygon_stroke() {
        let mut layers = Vec::new();
        for i in 0..6 {
            layers.push(PlotLayer {
                name: format!("series_{i}"),
                legend_label: Some(format!("Long Frame Comparison Legend Entry Number {i:02}")),
                style: if i == 0 {
                    LayerStyle::ghost(0)
                } else {
                    LayerStyle::solid(i)
                },
                shapes: vec![PlotShape::Polygon {
                    points: vec![
                        PlotPoint::new(1.0 + i as f64, 1.0).unwrap(),
                        PlotPoint::new(2.0 + i as f64, 1.0).unwrap(),
                        PlotPoint::new(1.5 + i as f64, 2.0).unwrap(),
                    ],
                    role: StyleRole::PrimaryOutline,
                }],
                labels: Vec::new(),
            });
        }
        let plot = Plot::new(
            "Wrapped Legend",
            "height growth + ghost polygon",
            PlotAxisSpec::new("X", "", Some((0.0, 10.0)), Some(2.0)).unwrap(),
            PlotAxisSpec::new("Y", "", Some((0.0, 3.0)), Some(1.0)).unwrap(),
            layers,
        );

        let plan = plan_plot(&plot);
        assert_eq!(plan.report.overlap_count, 0);
        // Ghost PrimaryOutline polygon retains lowered opacity and dashed stroke.
        assert!(plan.panel.drawables.iter().any(|d| matches!(
            d,
            Drawable::Polygon {
                stroke: Some(st),
                ..
            } if (st.opacity - 0.55).abs() < 1e-6 && st.dash == Some(style::DASH_LONG)
        )));
        // Wrapping legend flows across multiple baseline rows, growing height past PLOT_MIN_HEIGHT.
        let mut rows: Vec<i64> = plan
            .legend
            .items
            .iter()
            .map(|(pt, _)| pt.y.round() as i64)
            .collect();
        rows.dedup();
        assert!(
            rows.len() > 1,
            "expected wrapping legend to span multiple rows, got {rows:?}"
        );
        assert!(plan.size.height > PLOT_MIN_HEIGHT);
    }

    #[test]
    fn plan_plot_handles_narrow_sag_sensitivity_without_degrading() {
        use bikegeo_core::{
            BrpAngle, LoadState, Mm, SagCurve, SagSample, SagSensitivity, sag_sensitivity_plot,
        };
        let sag = SagSensitivity {
            title: "Narrow Range".into(),
            load_state: LoadState::Dynamic,
            brp_height: Mm::from_const(754.1),
            a2c_range: (Mm::from_const(490.0), Mm::from_const(490.5)),
            target_band_label: "Target band".into(),
            target_angle_band: (BrpAngle::from_const(73.33), BrpAngle::from_const(73.71)),
            curves: vec![SagCurve {
                label: "Single".into(),
                color_index: 0,
                samples: vec![SagSample {
                    dynamic_a2c: Mm::from_const(490.25),
                    min_brp_angle: BrpAngle::from_const(73.1),
                    max_brp_angle: BrpAngle::from_const(74.2),
                }],
            }],
            fork_markers: Vec::new(),
        };
        let plot = sag_sensitivity_plot(&sag).unwrap();
        let plan = plan_plot(&plot);
        assert_eq!(plan.report.overlap_count, 0);
        assert_eq!(plan.report.leader_box_overlaps, 0);
        assert_ne!(plan.report.tier, LayoutTier::DegradedBackstop);
        // Single-sample curve emits a vertical Line + endpoint Circle markers.
        assert!(
            plan.panel
                .drawables
                .iter()
                .any(|d| matches!(d, Drawable::Line { .. }))
        );
        assert!(
            plan.panel
                .drawables
                .iter()
                .filter(|d| matches!(d, Drawable::Circle { .. }))
                .count()
                >= 2
        );
        assert!(
            plan.panel
                .label_layout
                .placed
                .iter()
                .any(|item| item.title == "Target band (73.33°–73.71°)")
        );
    }

    #[test]
    fn plan_plot_culls_offscreen_annotations_and_handles_extreme_finite_bounds() {
        let culled_plot = Plot::new(
            "Culled Plot",
            "explicit bounds",
            PlotAxisSpec::new("X", "", Some((0.0, 10.0)), None).unwrap(),
            PlotAxisSpec::new("Y", "", Some((0.0, 10.0)), None).unwrap(),
            vec![PlotLayer {
                name: "pts".into(),
                legend_label: None,
                style: LayerStyle::solid(0),
                shapes: vec![
                    PlotShape::Marker {
                        point: PlotPoint::new(5.0, 5.0).unwrap(),
                        label: Some("in_plot".into()),
                        role: StyleRole::Landmark,
                    },
                    PlotShape::Marker {
                        point: PlotPoint::new(500.0, 5.0).unwrap(),
                        label: Some("off_marker".into()),
                        role: StyleRole::Landmark,
                    },
                ],
                labels: vec![PlotLabel {
                    point: PlotPoint::new(-500.0, 5.0).unwrap(),
                    text: "off_label".into(),
                    role: StyleRole::Landmark,
                }],
            }],
        );
        let culled_plan = plan_plot(&culled_plot);
        assert_eq!(culled_plan.report.tier, LayoutTier::DirectNearby);
        assert_eq!(culled_plan.report.annotation_count, 1);
        assert_eq!(culled_plan.panel.label_layout.placed[0].title, "in_plot");

        for (bounds, x_val) in [((1e308, 1.5e308), 1.25e308), ((-1e308, 1e308), 0.0)] {
            let extreme = Plot::new(
                "Extreme Bounds",
                "finite check",
                PlotAxisSpec::new("X", "", Some(bounds), Some(1.0)).unwrap(),
                PlotAxisSpec::new("Y", "", Some((0.0, 10.0)), Some(2.0)).unwrap(),
                vec![PlotLayer {
                    name: "pts".into(),
                    legend_label: None,
                    style: LayerStyle::solid(0),
                    shapes: vec![PlotShape::Marker {
                        point: PlotPoint::new(x_val, 5.0).unwrap(),
                        label: Some("mid".into()),
                        role: StyleRole::Landmark,
                    }],
                    labels: Vec::new(),
                }],
            );
            let plan = plan_plot(&extreme);
            assert!(!plan.x_ticks.is_empty());
            assert!(plan.x_ticks.iter().all(|v| v.is_finite()));
            let svg = emit_plot(&plan);
            assert!(!svg.contains("NaN"));
            assert!(!svg.contains("inf"));
        }
    }
}
