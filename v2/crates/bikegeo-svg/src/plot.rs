//! Generic independent-axis XY [`Plot`] SVG renderer with automated label placement.

use std::fmt::Write;

use bikegeo_core::{LayerStyle, Plot, PlotPoint, PlotShape, StyleRole};

use crate::colors::{self, palette_color};
use crate::common::{
    BadgeAnchorMark, LayoutReport, escape_xml, grid_ticks, nice_step, normalize_zero,
    write_badge_key, write_placed_annotations_with_anchor_mark,
};
use crate::label_layout::{
    Annotation, FillMode, LayoutResult, LayoutTier, Obstacle, PxPoint, PxRect, Tier1Content,
    layout_badges, layout_labels,
};

#[derive(Copy, Clone)]
struct PlotViewport {
    x0: f64,
    y0: f64,
    w: f64,
    h: f64,
    x_min: f64,
    x_max: f64,
    y_min: f64,
    y_max: f64,
}

impl PlotViewport {
    #[expect(
        clippy::too_many_arguments,
        reason = "the drawing bounds and canvas size are independent scalar coordinates"
    )]
    fn from_bounds(
        x0: f64,
        y0: f64,
        w: f64,
        h: f64,
        x_min: f64,
        x_max: f64,
        y_min: f64,
        y_max: f64,
    ) -> Self {
        Self {
            x0,
            y0,
            w,
            h,
            x_min,
            x_max,
            y_min,
            y_max,
        }
    }

    fn px(&self, pt: PlotPoint) -> (f64, f64) {
        self.px_xy(pt.x(), pt.y())
    }

    fn px_xy(&self, x: f64, y: f64) -> (f64, f64) {
        let tx = (x - self.x_min) / (self.x_max - self.x_min).max(1e-9);
        let ty = (y - self.y_min) / (self.y_max - self.y_min).max(1e-9);
        (self.x0 + tx * self.w, self.y0 + self.h - ty * self.h)
    }
}

fn plot_stroke(
    role: StyleRole,
    style: LayerStyle,
) -> (&'static str, f64, f64, Option<&'static str>) {
    let series = style.series_index.map(palette_color);
    let color = match role {
        StyleRole::PrimaryOutline | StyleRole::Tire | StyleRole::Region => {
            series.unwrap_or(colors::INK_PRIMARY)
        }
        StyleRole::SecondaryDetail => series.unwrap_or(colors::STROKE_SUBTLE),
        StyleRole::Reference | StyleRole::Guide | StyleRole::Ground => colors::STROKE_SECONDARY,
        StyleRole::Joint | StyleRole::Landmark => colors::INK_PRIMARY,
        StyleRole::Highlight | StyleRole::Uncertainty => colors::UNCERTAINTY,
    };
    let width = match role {
        StyleRole::PrimaryOutline => 2.0,
        StyleRole::Tire | StyleRole::Highlight => 2.2,
        StyleRole::SecondaryDetail | StyleRole::Reference => 1.3,
        StyleRole::Guide => 1.1,
        StyleRole::Ground => 1.6,
        StyleRole::Joint => 1.8,
        StyleRole::Landmark | StyleRole::Uncertainty => 1.4,
        StyleRole::Region => 0.0,
    };
    let opacity = match role {
        StyleRole::SecondaryDetail => (0.72 * style.opacity()).clamp(0.05, 1.0),
        _ => style.opacity(),
    };
    let dash = match role {
        StyleRole::Reference => Some("4 3"),
        StyleRole::Guide => Some("3 3"),
        StyleRole::Uncertainty => Some("3 2"),
        StyleRole::Ground
        | StyleRole::Joint
        | StyleRole::Landmark
        | StyleRole::Highlight
        | StyleRole::Region => None,
        StyleRole::PrimaryOutline | StyleRole::SecondaryDetail | StyleRole::Tire => {
            if style.dashed { Some("6 4") } else { None }
        }
    };
    (color, width, opacity, dash)
}

fn resolve_axis_bounds(explicit: Option<(f64, f64)>, data_min: f64, data_max: f64) -> (f64, f64) {
    if let Some((lo, hi)) = explicit
        && lo.is_finite()
        && hi.is_finite()
        && lo < hi
    {
        return (lo, hi);
    }
    if !data_min.is_finite() || !data_max.is_finite() {
        return (0.0, 1.0);
    }
    let span = data_max - data_min;
    if span <= 1e-9 {
        (data_min - 1.0, data_max + 1.0)
    } else {
        let pad = span * 0.06;
        (data_min - pad, data_max + pad)
    }
}

fn decimal_places_for_step(step: f64) -> usize {
    if !step.is_finite() || step <= 0.0 {
        return 2;
    }
    for decimals in 0..=8_usize {
        let factor = 10.0_f64.powi(decimals as i32);
        let scaled = step * factor;
        let rounded = scaled.round();
        if rounded >= 1.0 && (scaled - rounded).abs() <= 1e-6 * scaled.abs().max(1.0) {
            return decimals;
        }
    }
    ((-step.log10()).ceil().max(0.0) as usize).min(12)
}

fn format_tick(val: f64, step: f64, unit_suffix: &str) -> String {
    let v = normalize_zero(val);
    let decimals = decimal_places_for_step(step);
    format!("{v:.decimals$}{unit_suffix}")
}

fn collect_plot_obstacles(plot: &Plot, vp: &PlotViewport) -> Vec<Obstacle> {
    let px_pt = |pt: PlotPoint| -> PxPoint {
        let (x, y) = vp.px(pt);
        PxPoint::new(x, y)
    };
    let mut obstacles = Vec::new();
    for layer in &plot.layers {
        for shape in &layer.shapes {
            match shape {
                PlotShape::Segment { start, end, role } => {
                    let (_, width, _, _) = plot_stroke(*role, layer.style);
                    obstacles.push(Obstacle::Segment {
                        a: px_pt(*start),
                        b: px_pt(*end),
                        half_width: (width / 2.0).max(0.5),
                    });
                }
                PlotShape::Polyline { points, role } if points.len() >= 2 => {
                    let (_, width, _, _) = plot_stroke(*role, layer.style);
                    for pair in points.windows(2) {
                        obstacles.push(Obstacle::Segment {
                            a: px_pt(pair[0]),
                            b: px_pt(pair[1]),
                            half_width: (width / 2.0).max(0.5),
                        });
                    }
                }
                PlotShape::Polygon { points, role }
                    if points.len() >= 3 && *role != StyleRole::Region =>
                {
                    let (_, width, _, _) = plot_stroke(*role, layer.style);
                    obstacles.push(Obstacle::Polygon {
                        vertices: points.iter().map(|&p| px_pt(p)).collect(),
                        stroke_half_width: width / 2.0,
                        fill: FillMode::Filled,
                    });
                }
                PlotShape::Marker { point, .. } => {
                    obstacles.push(Obstacle::Circle {
                        center: px_pt(*point),
                        radius: 4.0,
                        stroke_half_width: 0.0,
                        fill: FillMode::Filled,
                    });
                }
                PlotShape::Polyline { .. } | PlotShape::Polygon { .. } => {}
            }
        }
    }
    obstacles
}

fn build_plot_annotations(plot: &Plot, vp: &PlotViewport) -> Vec<Annotation> {
    let px_pt = |pt: PlotPoint| -> PxPoint {
        let (x, y) = vp.px(pt);
        PxPoint::new(x, y)
    };
    let center = PxPoint::new(vp.x0 + vp.w / 2.0, vp.y0 + vp.h / 2.0);
    let mut annotations = Vec::new();
    for layer in &plot.layers {
        for shape in &layer.shapes {
            if let PlotShape::Marker {
                point,
                label: Some(text),
                role,
            } = shape
            {
                let (color, _, _, _) = plot_stroke(*role, layer.style);
                annotations.push(Annotation {
                    anchor: px_pt(*point),
                    title: text.clone(),
                    detail: None,
                    color,
                    outward_hint: Some(center),
                });
            }
        }
        for label in &layer.labels {
            let (color, _, _, _) = plot_stroke(label.role, layer.style);
            annotations.push(Annotation {
                anchor: px_pt(label.point),
                title: label.text.clone(),
                detail: None,
                color,
                outward_hint: Some(center),
            });
        }
    }
    annotations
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
    const FULL_WIDTH: f64 = 960.0;
    const KEY_WIDTH: f64 = 1000.0;
    const BASE_HEIGHT: f64 = 560.0;
    const PLOT_X0: f64 = 84.0;
    const PLOT_Y0: f64 = 76.0;
    const FULL_PLOT_W: f64 = 820.0;
    const KEY_PLOT_W: f64 = 580.0;
    const PLOT_H: f64 = 390.0;

    let (data_min_x, data_max_x, data_min_y, data_max_y) = match plot.data_bounds() {
        Some((min_pt, max_pt)) => (min_pt.x(), max_pt.x(), min_pt.y(), max_pt.y()),
        None => (0.0, 1.0, 0.0, 1.0),
    };
    let (x_min, x_max) = resolve_axis_bounds(plot.x_axis.bounds, data_min_x, data_max_x);
    let (y_min, y_max) = resolve_axis_bounds(plot.y_axis.bounds, data_min_y, data_max_y);

    let full_vp = PlotViewport::from_bounds(
        PLOT_X0,
        PLOT_Y0,
        FULL_PLOT_W,
        PLOT_H,
        x_min,
        x_max,
        y_min,
        y_max,
    );
    let full_bounds = PxRect {
        left: PLOT_X0 + 4.0,
        top: PLOT_Y0 + 4.0,
        right: PLOT_X0 + FULL_PLOT_W - 4.0,
        bottom: PLOT_Y0 + PLOT_H - 4.0,
    };
    let full_obstacles = collect_plot_obstacles(plot, &full_vp);
    let full_annotations = build_plot_annotations(plot, &full_vp);
    let full_layout = layout_labels(full_bounds, &full_obstacles, &full_annotations);

    let (width, plot_w, vp, layout): (f64, f64, PlotViewport, LayoutResult) = if matches!(
        full_layout.tier,
        LayoutTier::Empty | LayoutTier::DirectNearby
    ) {
        (FULL_WIDTH, FULL_PLOT_W, full_vp, full_layout)
    } else {
        let narrow_vp = PlotViewport::from_bounds(
            PLOT_X0, PLOT_Y0, KEY_PLOT_W, PLOT_H, x_min, x_max, y_min, y_max,
        );
        let narrow_bounds = PxRect {
            left: PLOT_X0 + 4.0,
            top: PLOT_Y0 + 4.0,
            right: PLOT_X0 + KEY_PLOT_W - 4.0,
            bottom: PLOT_Y0 + PLOT_H - 4.0,
        };
        let narrow_obstacles = collect_plot_obstacles(plot, &narrow_vp);
        let narrow_annotations = build_plot_annotations(plot, &narrow_vp);
        let narrow_layout = layout_badges(narrow_bounds, &narrow_obstacles, &narrow_annotations);
        (KEY_WIDTH, KEY_PLOT_W, narrow_vp, narrow_layout)
    };

    let x_step = plot
        .x_axis
        .tick_step
        .filter(|s| s.is_finite() && *s > 0.0)
        .unwrap_or_else(|| nice_step((x_max - x_min) / 6.0, 1e-6));
    let y_step = plot
        .y_axis
        .tick_step
        .filter(|s| s.is_finite() && *s > 0.0)
        .unwrap_or_else(|| nice_step((y_max - y_min) / 6.0, 1e-6));
    let x_ticks = grid_ticks(x_min, x_max, x_step);
    let y_ticks = grid_ticks(y_min, y_max, y_step);

    let mut legend_items: Vec<(f64, f64, &bikegeo_core::PlotLayer)> = Vec::new();
    let mut legend_x = PLOT_X0;
    let mut legend_y = 532.0;
    let max_legend_x = width - 40.0;
    let mut max_legend_y = 532.0_f64;
    for layer in &plot.layers {
        let Some(label) = layer.legend_label.as_deref() else {
            continue;
        };
        let item_w = 34.0 + (label.chars().count() as f64) * 6.8;
        if legend_x + item_w > max_legend_x && legend_x > PLOT_X0 {
            legend_x = PLOT_X0;
            legend_y += 18.0;
        }
        legend_items.push((legend_x, legend_y, layer));
        max_legend_y = max_legend_y.max(legend_y);
        legend_x += item_w;
    }
    let height = if legend_items.is_empty() {
        BASE_HEIGHT
    } else {
        BASE_HEIGHT.max(max_legend_y + 24.0)
    };

    let mut svg = String::with_capacity(12_288);
    let _ = writeln!(
        svg,
        r##"<svg xmlns="http://www.w3.org/2000/svg" width="{width}" height="{height}" viewBox="0 0 {width} {height}" font-family="ui-sans-serif, system-ui, -apple-system, sans-serif">"##
    );
    let _ = writeln!(
        svg,
        r##"  <rect width="{width}" height="{height}" fill="{}"/>"##,
        colors::CANVAS_BG
    );
    let _ = writeln!(
        svg,
        r##"  <text x="40" y="34" font-size="18" font-weight="700" fill="{}">{}</text>"##,
        colors::INK_PRIMARY,
        escape_xml(&plot.title)
    );
    let _ = writeln!(
        svg,
        r##"  <text x="40" y="54" font-size="12" fill="{}">{}</text>"##,
        colors::INK_MUTED,
        escape_xml(&plot.subtitle)
    );

    let _ = writeln!(svg, "  <defs>");
    let _ = writeln!(
        svg,
        r##"    <clipPath id="plot-clip"><rect x="{PLOT_X0:.2}" y="{PLOT_Y0:.2}" width="{plot_w:.2}" height="{PLOT_H:.2}"/></clipPath>"##
    );
    let _ = writeln!(svg, "  </defs>");
    let _ = writeln!(
        svg,
        r##"  <rect x="{PLOT_X0:.2}" y="{PLOT_Y0:.2}" width="{plot_w:.2}" height="{PLOT_H:.2}" fill="{}" stroke="{}"/>"##,
        colors::PLOT_BG,
        colors::BORDER
    );

    let _ = writeln!(svg, r##"  <g clip-path="url(#plot-clip)">"##);
    for &gx in &x_ticks {
        let (sx, _) = vp.px_xy(gx, y_min);
        let _ = writeln!(
            svg,
            r##"    <line x1="{sx:.2}" y1="{PLOT_Y0:.2}" x2="{sx:.2}" y2="{:.2}" stroke="{}" stroke-width="1"/>"##,
            PLOT_Y0 + PLOT_H,
            colors::GRID_LINE
        );
    }
    for &gy in &y_ticks {
        let (_, sy) = vp.px_xy(x_min, gy);
        let _ = writeln!(
            svg,
            r##"    <line x1="{PLOT_X0:.2}" y1="{sy:.2}" x2="{:.2}" y2="{sy:.2}" stroke="{}" stroke-width="1"/>"##,
            PLOT_X0 + plot_w,
            colors::GRID_LINE
        );
    }

    for layer in &plot.layers {
        for shape in &layer.shapes {
            match shape {
                PlotShape::Segment { start, end, role } => {
                    let (color, width, opacity, dash) = plot_stroke(*role, layer.style);
                    let (x1, y1) = vp.px(*start);
                    let (x2, y2) = vp.px(*end);
                    let mut attrs = format!(r##"stroke="{color}" stroke-width="{width:.2}""##);
                    if opacity < 0.999 {
                        let _ = write!(attrs, r##" stroke-opacity="{opacity:.2}""##);
                    }
                    if let Some(d) = dash {
                        let _ = write!(attrs, r##" stroke-dasharray="{d}""##);
                    }
                    let _ = writeln!(
                        svg,
                        r##"    <line x1="{x1:.2}" y1="{y1:.2}" x2="{x2:.2}" y2="{y2:.2}" {attrs}/>"##
                    );
                }
                PlotShape::Polyline { points, role } if points.len() >= 2 => {
                    let (color, width, opacity, dash) = plot_stroke(*role, layer.style);
                    let mut attrs = format!(r##"stroke="{color}" stroke-width="{width:.2}""##);
                    if opacity < 0.999 {
                        let _ = write!(attrs, r##" stroke-opacity="{opacity:.2}""##);
                    }
                    if let Some(d) = dash {
                        let _ = write!(attrs, r##" stroke-dasharray="{d}""##);
                    }
                    let pts: Vec<String> = points
                        .iter()
                        .map(|&p| {
                            let (x, y) = vp.px(p);
                            format!("{x:.2},{y:.2}")
                        })
                        .collect();
                    let _ = writeln!(
                        svg,
                        r##"    <polyline points="{}" fill="none" {attrs} stroke-linejoin="round" stroke-linecap="round"/>"##,
                        pts.join(" ")
                    );
                }
                PlotShape::Polygon { points, role } if points.len() >= 3 => {
                    let (color, width, opacity, dash) = plot_stroke(*role, layer.style);
                    let fill_opacity = if *role == StyleRole::Region {
                        let base = if layer.style.series_index.is_some() {
                            0.18
                        } else {
                            0.09
                        };
                        (base * opacity).clamp(0.03, 0.25)
                    } else {
                        (0.18 * opacity).clamp(0.03, 0.30)
                    };
                    let mut stroke_attr = String::new();
                    if width > 0.0 {
                        let _ = write!(
                            stroke_attr,
                            r##" stroke="{color}" stroke-width="{width:.2}""##
                        );
                        if opacity < 0.999 {
                            let _ = write!(stroke_attr, r##" stroke-opacity="{opacity:.2}""##);
                        }
                        if let Some(d) = dash {
                            let _ = write!(stroke_attr, r##" stroke-dasharray="{d}""##);
                        }
                    }
                    let pts: Vec<String> = points
                        .iter()
                        .map(|&p| {
                            let (x, y) = vp.px(p);
                            format!("{x:.2},{y:.2}")
                        })
                        .collect();
                    let _ = writeln!(
                        svg,
                        r##"    <polygon points="{}" fill="{color}" fill-opacity="{fill_opacity:.2}"{stroke_attr}/>"##,
                        pts.join(" ")
                    );
                }
                PlotShape::Marker {
                    point,
                    label: _,
                    role,
                } => {
                    let (color, _, opacity, _) = plot_stroke(*role, layer.style);
                    let (mx, my) = vp.px(*point);
                    let _ = writeln!(
                        svg,
                        r##"    <circle cx="{mx:.2}" cy="{my:.2}" r="3.6" fill="{color}" fill-opacity="{opacity:.2}" stroke="{}" stroke-width="1.2"/>"##,
                        colors::CANVAS_BG
                    );
                }
                PlotShape::Polyline { .. } | PlotShape::Polygon { .. } => {}
            }
        }
    }

    if plot.layers.is_empty() {
        let _ = writeln!(
            svg,
            r##"    <text x="{:.2}" y="{:.2}" text-anchor="middle" font-size="12" fill="{}">(empty plot)</text>"##,
            PLOT_X0 + plot_w / 2.0,
            PLOT_Y0 + PLOT_H / 2.0,
            colors::INK_MUTED
        );
    }

    write_placed_annotations_with_anchor_mark(
        &mut svg,
        &layout,
        Tier1Content::TitleOnly,
        BadgeAnchorMark::None,
        "    ",
    );
    let _ = writeln!(svg, "  </g>");

    if matches!(
        layout.tier,
        LayoutTier::LetterBadges | LayoutTier::DegradedBackstop
    ) {
        write_badge_key(
            &mut svg,
            PLOT_X0 + plot_w + 14.0,
            PLOT_X0 + plot_w + 26.0,
            PLOT_Y0,
            PLOT_H,
            width - 16.0,
            &layout,
        );
    }

    // Axis ticks outside the plot box
    for &gx in &x_ticks {
        let (sx, _) = vp.px_xy(gx, y_min);
        let text = format_tick(gx, x_step, &plot.x_axis.unit_suffix);
        let _ = writeln!(
            svg,
            r##"  <text x="{sx:.2}" y="{:.2}" text-anchor="middle" font-size="11" fill="{}">{}</text>"##,
            PLOT_Y0 + PLOT_H + 18.0,
            colors::STROKE_SECONDARY,
            escape_xml(&text)
        );
    }
    for &gy in &y_ticks {
        let (_, sy) = vp.px_xy(x_min, gy);
        let text = format_tick(gy, y_step, &plot.y_axis.unit_suffix);
        let _ = writeln!(
            svg,
            r##"  <text x="{:.2}" y="{:.2}" text-anchor="end" font-size="11" fill="{}">{}</text>"##,
            PLOT_X0 - 8.0,
            sy + 4.0,
            colors::STROKE_SECONDARY,
            escape_xml(&text)
        );
    }

    // Axis titles
    let _ = writeln!(
        svg,
        r##"  <text x="{:.2}" y="502" text-anchor="middle" font-size="12" font-weight="600" fill="{}">{}</text>"##,
        PLOT_X0 + plot_w / 2.0,
        colors::INK_LABEL,
        escape_xml(&plot.x_axis.label)
    );
    let _ = writeln!(
        svg,
        r##"  <text x="22" y="{:.2}" text-anchor="middle" font-size="12" font-weight="600" fill="{}" transform="rotate(-90 22 {:.2})">{}</text>"##,
        PLOT_Y0 + PLOT_H / 2.0,
        colors::INK_LABEL,
        PLOT_Y0 + PLOT_H / 2.0,
        escape_xml(&plot.y_axis.label)
    );

    // Bottom legend
    for (lx, ly, layer) in legend_items {
        let Some(label) = layer.legend_label.as_deref() else {
            continue;
        };
        let color = layer
            .style
            .series_index
            .map(palette_color)
            .unwrap_or(colors::INK_PRIMARY);
        let _ = writeln!(
            svg,
            r##"  <rect x="{lx:.2}" y="{:.2}" width="14" height="10" fill="{color}" fill-opacity="0.25" stroke="{color}" stroke-width="1.8"/>"##,
            ly - 9.0
        );
        let _ = writeln!(
            svg,
            r##"  <text x="{:.2}" y="{ly:.2}" font-size="11" fill="{}">{}</text>"##,
            lx + 20.0,
            colors::INK_BODY,
            escape_xml(label)
        );
    }

    let _ = writeln!(svg, "</svg>");
    let report = LayoutReport {
        tier: layout.tier,
        annotation_count: layout.placed.len(),
        overlap_count: layout.overlap_count,
        leader_box_overlaps: layout.leader_box_overlaps,
        leader_crossings: layout.leader_crossings,
    };
    (svg, report)
}

#[cfg(test)]
mod tests {
    use super::*;
    use bikegeo_core::{PlotAxisSpec, PlotLabel, PlotLayer};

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
                legend_label: Some(format!("Long Frame Comparison Label Number {i:02}")),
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
        // Six 40-char legend entries wrap to 3 rows (y=532, 550, 568) -> height > 560.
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
