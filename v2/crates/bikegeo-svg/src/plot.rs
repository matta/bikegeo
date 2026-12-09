//! Generic independent-axis XY [`Plot`] SVG renderer with automated label placement.

use bikegeo_core::{Plot, PlotShape, StyleRole};

use crate::box_layout::{
    DEFAULT_CANVAS_MARGIN, HeaderSpec, LegendEntry, LegendSwatch, SinglePanelSpec, draw_header,
    draw_legend_flow, layout_legend_flow, layout_panel_with_optional_key,
};
use crate::colors::{self, palette_color};
use crate::common::{
    AxisRange, BadgeAnchorMark, DataBounds, LayoutReport, Viewport, decimal_places_for_step,
    draw_badge_key, draw_placed_annotations_with_anchor_mark, grid_ticks, nice_step,
    normalize_zero,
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
    let span = data.span();
    if span <= 1e-9 {
        data.padded(DEGENERATE_AXIS_PAD)
    } else {
        data.padded(span * AUTO_BOUNDS_PAD_FRAC)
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

fn plot_annotations(plot: &Plot, vp: &Viewport) -> Vec<Annotation> {
    let center = vp.rect().center();
    let mut annotations = Vec::new();
    for layer in &plot.layers {
        for shape in &layer.shapes {
            if let PlotShape::Marker {
                point,
                label: Some(text),
                role,
            } = shape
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

/// Renders an independent-axis XY [`Plot`] to a deterministic, self-contained SVG string.
///
/// Uses the shared geometry-aware [`crate::label_layout`] engine so labels never
/// collide with curves, reference lines, or one another.
pub fn render_plot(plot: &Plot) -> String {
    render_plot_with_layout(plot).0
}

/// Renders an independent-axis XY [`Plot`] and returns the resulting [`LayoutReport`].
pub fn render_plot_with_layout(plot: &Plot) -> (String, LayoutReport) {
    let data = match plot.data_bounds() {
        Some((min_pt, max_pt)) => {
            DataBounds::from_extents(min_pt.x(), max_pt.x(), min_pt.y(), max_pt.y())
        }
        None => DataBounds::new(FALLBACK_AXIS_RANGE, FALLBACK_AXIS_RANGE),
    };
    let bounds = DataBounds::new(
        resolve_axis_bounds(plot.x_axis.bounds, data.x),
        resolve_axis_bounds(plot.y_axis.bounds, data.y),
    );

    let panel = layout_panel_with_optional_key(&PLOT_PANEL_SPEC, Tier1Content::TitleOnly, |rect| {
        let vp = Viewport::anisotropic(rect, bounds);
        let drawables = project_plot_drawables(plot, &vp);
        let annotations = plot_annotations(plot, &vp);
        (vp, drawables, annotations)
    });

    let x_step = plot
        .x_axis
        .tick_step
        .filter(|s| s.is_finite() && *s > 0.0)
        .unwrap_or_else(|| nice_step(bounds.x.span() / DEFAULT_TICK_DIVISOR, MIN_AUTO_TICK_STEP));
    let y_step = plot
        .y_axis
        .tick_step
        .filter(|s| s.is_finite() && *s > 0.0)
        .unwrap_or_else(|| nice_step(bounds.y.span() / DEFAULT_TICK_DIVISOR, MIN_AUTO_TICK_STEP));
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

    let mut w = SvgWriter::new(PxSize::new(PLOT_PANEL_SPEC.canvas_width, height));
    draw_header(&mut w, HeaderSpec::STANDARD, &plot.title, &plot.subtitle);
    w.defs(|w| w.clip_rect("plot-clip", panel.plot_rect));
    w.rect(
        panel.plot_rect,
        Some(Fill::solid(colors::PLOT_BG)),
        Some(StrokeStyle::solid(colors::BORDER, style::STROKE_HAIRLINE)),
        None,
    );

    w.clipped_group("plot-clip", |w| {
        let grid_stroke = StrokeStyle::solid(colors::GRID_LINE, style::STROKE_HAIRLINE);
        for &gx in &x_ticks {
            let p = panel.viewport.px_xy(gx, bounds.y.min);
            w.line(
                PxPoint::new(p.x, panel.plot_rect.top),
                PxPoint::new(p.x, panel.plot_rect.bottom),
                grid_stroke,
                false,
            );
        }
        for &gy in &y_ticks {
            let p = panel.viewport.px_xy(bounds.x.min, gy);
            w.line(
                PxPoint::new(panel.plot_rect.left, p.y),
                PxPoint::new(panel.plot_rect.right, p.y),
                grid_stroke,
                false,
            );
        }
        draw_primitives(w, &panel.drawables);
        if plot.layers.is_empty() {
            w.text(
                panel.plot_rect.center(),
                "(empty plot)",
                style::EMPTY_NOTE,
                colors::INK_MUTED,
                TextAnchor::Middle,
            );
        }
        draw_placed_annotations_with_anchor_mark(
            w,
            &panel.label_layout,
            Tier1Content::TitleOnly,
            BadgeAnchorMark::None,
        );
    });

    if let Some((divider_x, key_rect)) = panel.key_column {
        draw_badge_key(&mut w, divider_x, key_rect, &panel.label_layout);
    }

    for &gx in &x_ticks {
        let p = panel.viewport.px_xy(gx, bounds.y.min);
        let text = format_tick(gx, x_step, &plot.x_axis.unit_suffix);
        w.text(
            PxPoint::new(p.x, panel.plot_rect.bottom + PLOT_X_TICK_OFFSET),
            &text,
            style::PLOT_TICK,
            colors::STROKE_SECONDARY,
            TextAnchor::Middle,
        );
    }
    for &gy in &y_ticks {
        let p = panel.viewport.px_xy(bounds.x.min, gy);
        let text = format_tick(gy, y_step, &plot.y_axis.unit_suffix);
        w.text(
            PxPoint::new(
                panel.plot_rect.left - PLOT_Y_TICK_GAP,
                p.y + PLOT_Y_TICK_BASELINE,
            ),
            &text,
            style::PLOT_TICK,
            colors::STROKE_SECONDARY,
            TextAnchor::End,
        );
    }

    let plot_center = panel.plot_rect.center();
    w.text(
        PxPoint::new(plot_center.x, panel.plot_rect.bottom + PLOT_X_TITLE_OFFSET),
        &plot.x_axis.label,
        style::AXIS_TITLE,
        colors::INK_LABEL,
        TextAnchor::Middle,
    );
    w.rotated_text(
        PxPoint::new(PLOT_Y_TITLE_X, plot_center.y),
        AXIS_ROTATE_VERTICAL_DEG,
        &plot.y_axis.label,
        style::AXIS_TITLE,
        colors::INK_LABEL,
        TextAnchor::Middle,
    );

    draw_legend_flow(&mut w, &legend);

    (w.finish(), LayoutReport::from_layout(&panel.label_layout))
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::label_layout::LayoutTier;
    use bikegeo_core::{LayerStyle, PlotAxisSpec, PlotLabel, PlotLayer, PlotPoint};

    #[test]
    fn render_plot_handles_empty_plot_and_all_primitives() {
        let empty_plot = Plot::new(
            "Empty",
            "no data",
            PlotAxisSpec {
                label: "X".into(),
                unit_suffix: String::new(),
                bounds: None,
                tick_step: None,
            },
            PlotAxisSpec {
                label: "Y".into(),
                unit_suffix: "°".into(),
                bounds: None,
                tick_step: None,
            },
            Vec::new(),
        )
        .unwrap();
        let empty_svg = render_plot(&empty_plot);
        assert!(empty_svg.starts_with("<svg "));
        assert!(empty_svg.trim_end().ends_with("</svg>"));
        assert!(empty_svg.contains("(empty plot)"));
        assert!(!empty_svg.contains("NaN"));
        assert!(!empty_svg.contains("inf"));

        let plot = Plot::new(
            "Sample Plot",
            "auto bounds",
            PlotAxisSpec {
                label: "Fork A2C (mm)".into(),
                unit_suffix: String::new(),
                bounds: None,
                tick_step: None,
            },
            PlotAxisSpec {
                label: "BRP Angle (°)".into(),
                unit_suffix: "°".into(),
                bounds: Some((72.0, 76.0)),
                tick_step: Some(0.5),
            },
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
        )
        .unwrap();

        let (svg, report) = render_plot_with_layout(&plot);
        assert!(svg.starts_with("<svg "));
        assert!(svg.trim_end().ends_with("</svg>"));
        assert!(!svg.contains("NaN"));
        assert!(!svg.contains("inf"));
        assert!(svg.contains("Frame A"));
        assert!(svg.contains("72.5°"));
        assert!(svg.contains("Ref 490"));
        assert!(svg.contains("Sample"));
        assert_eq!(report.overlap_count, 0);
        assert_eq!(report.leader_box_overlaps, 0);
        assert_ne!(report.tier, LayoutTier::DegradedBackstop);
    }

    #[test]
    fn render_plot_terminates_on_extreme_magnitudes() {
        let base = 1e12_f64;
        let plot = Plot::new(
            "Extreme",
            "scale test",
            PlotAxisSpec {
                label: "X".into(),
                unit_suffix: String::new(),
                bounds: None,
                tick_step: None,
            },
            PlotAxisSpec {
                label: "Y".into(),
                unit_suffix: String::new(),
                bounds: None,
                tick_step: None,
            },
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
        )
        .unwrap();
        let svg = render_plot(&plot);
        assert!(svg.starts_with("<svg "));
        assert!(svg.trim_end().ends_with("</svg>"));
        assert!(!svg.contains("NaN"));
        assert!(!svg.contains("inf"));
    }

    #[test]
    fn render_plot_formats_fine_scale_ticks_distinctly_without_overshoot() {
        let fine = Plot::new(
            "Fine",
            "0.005 step",
            PlotAxisSpec {
                label: "X".into(),
                unit_suffix: String::new(),
                bounds: Some((0.0, 0.03)),
                tick_step: Some(0.005),
            },
            PlotAxisSpec {
                label: "Y".into(),
                unit_suffix: String::new(),
                bounds: Some((0.0, 3.5e-6)),
                tick_step: Some(1e-6),
            },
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
        )
        .unwrap();

        let svg = render_plot(&fine);
        assert!(svg.contains(">0.000<"));
        assert!(svg.contains(">0.005<"));
        assert!(svg.contains(">0.015<"));
        assert!(svg.contains(">0.030<"));
        assert!(svg.contains(">0.000000<"));
        assert!(svg.contains(">0.000003<"));
        assert!(!svg.contains(">0.000004<"));
    }

    #[test]
    fn render_plot_grows_height_for_wrapping_legend_and_preserves_ghost_polygon_stroke() {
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
            PlotAxisSpec {
                label: "X".into(),
                unit_suffix: String::new(),
                bounds: Some((0.0, 10.0)),
                tick_step: Some(2.0),
            },
            PlotAxisSpec {
                label: "Y".into(),
                unit_suffix: String::new(),
                bounds: Some((0.0, 3.0)),
                tick_step: Some(1.0),
            },
            layers,
        )
        .unwrap();

        let (svg, report) = render_plot_with_layout(&plot);
        assert_eq!(report.overlap_count, 0);
        // Ghost PrimaryOutline polygon must retain opacity and dashed stroke.
        assert!(svg.contains(r#"stroke-opacity="0.55" stroke-dasharray="6 4""#));
        // 8 wide legend entries wrap to 3 rows (532, 550, 568) -> height grows past 560 to 592.
        assert!(svg.contains(r#"height="592""#));
        assert!(svg.contains(r#"y="568.00""#));
    }

    #[test]
    fn render_plot_handles_narrow_sag_sensitivity_without_degrading() {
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
        let (svg, report) = render_plot_with_layout(&plot);
        assert_eq!(report.overlap_count, 0);
        assert_eq!(report.leader_box_overlaps, 0);
        assert_ne!(report.tier, LayoutTier::DegradedBackstop);
        assert!(svg.contains("Target band (73.33°–73.71°)"));
    }
}
