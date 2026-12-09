//! Generic 2D world-space [`Scene`] SVG renderer with automated label placement.

use std::fmt::Write;

use bikegeo_core::{LayerStyle, Mm, Point, Scene, Shape, StyleRole, World};

use crate::colors::{self, palette_color};
use crate::common::{
    LayoutReport, Viewport, escape_xml, normalize_zero, write_badge_key, write_placed_annotations,
};
use crate::label_layout::{
    Annotation, FillMode, LayoutResult, LayoutTier, Obstacle, PxPoint, PxRect, Tier1Content,
    arc_obstacles, layout_badges, layout_labels,
};

fn nice_grid_step(span: f64) -> f64 {
    let raw = (span / 6.0).max(1.0);
    let pow10 = 10.0_f64.powf(raw.log10().floor());
    let norm = raw / pow10;
    let nice = if norm <= 1.0 {
        1.0
    } else if norm <= 2.0 {
        2.0
    } else if norm <= 5.0 {
        5.0
    } else {
        10.0
    };
    nice * pow10
}

fn grid_ticks(vis_min: f64, vis_max: f64, step: f64) -> Vec<f64> {
    if !vis_min.is_finite()
        || !vis_max.is_finite()
        || !step.is_finite()
        || step <= 0.0
        || vis_max < vis_min
    {
        return Vec::new();
    }
    let start_idx = (vis_min / step).ceil();
    let end_idx = ((vis_max + 1e-6) / step).floor();
    if !start_idx.is_finite() || !end_idx.is_finite() || end_idx < start_idx {
        return Vec::new();
    }
    let count_f = end_idx - start_idx + 1.0;
    if count_f > 256.0 {
        return Vec::new();
    }
    let count = count_f as usize;
    let mut out = Vec::with_capacity(count);
    for i in 0..count {
        let v = (start_idx + i as f64) * step;
        if !v.is_finite() || v > vis_max + 1e-6 || out.last().copied() == Some(v) {
            continue;
        }
        out.push(v);
    }
    out
}

fn scene_stroke(
    role: StyleRole,
    style: LayerStyle,
) -> (&'static str, f64, f64, Option<&'static str>) {
    let series = style.series_index.map(palette_color);
    let color = match role {
        StyleRole::PrimaryOutline | StyleRole::Tire => series.unwrap_or(colors::INK_PRIMARY),
        StyleRole::SecondaryDetail => series.unwrap_or(colors::STROKE_SUBTLE),
        StyleRole::Reference | StyleRole::Guide | StyleRole::Ground => colors::STROKE_SECONDARY,
        StyleRole::Joint => colors::INK_PRIMARY,
        StyleRole::Landmark => colors::INK_PRIMARY,
        StyleRole::Highlight => colors::UNCERTAINTY,
    };
    let width = match role {
        StyleRole::PrimaryOutline => 2.0,
        StyleRole::Tire => 2.2,
        StyleRole::SecondaryDetail | StyleRole::Reference | StyleRole::Guide => 1.3,
        StyleRole::Ground => 1.6,
        StyleRole::Joint => 1.8,
        StyleRole::Landmark => 1.4,
        StyleRole::Highlight => 2.2,
    };
    let opacity = match role {
        StyleRole::SecondaryDetail => (0.72 * style.opacity()).clamp(0.05, 1.0),
        _ => style.opacity(),
    };
    let dash = match role {
        StyleRole::Reference | StyleRole::Guide => Some("5 3"),
        StyleRole::Ground | StyleRole::Joint | StyleRole::Landmark | StyleRole::Highlight => None,
        StyleRole::PrimaryOutline | StyleRole::SecondaryDetail | StyleRole::Tire => {
            if style.dashed { Some("6 4") } else { None }
        }
    };
    (color, width, opacity, dash)
}

fn format_stroke_attrs(color: &str, width: f64, opacity: f64, dash: Option<&str>) -> String {
    let mut attrs = format!(r##"stroke="{color}" stroke-width="{width:.2}""##);
    if opacity < 0.999 {
        let _ = write!(attrs, r##" stroke-opacity="{opacity:.2}""##);
    }
    if let Some(d) = dash {
        let _ = write!(attrs, r##" stroke-dasharray="{d}""##);
    }
    attrs
}

fn representative_world_anchor(shapes: &[Shape<World>]) -> Option<Point<World>> {
    // Prefer the top of a wheel tire so wheel labels sit near open air above/around the tire.
    for shape in shapes {
        if let Shape::Circle {
            center,
            radius,
            role: StyleRole::Tire,
        } = shape
            && let Ok(y) = center.y().checked_add(*radius)
        {
            return Some(Point::new(center.x(), y));
        }
    }

    // Otherwise anchor at the midpoint of the longest primary outline segment or polyline edge,
    // or at the centroid of a polygon body if one of its edges is longest overall.
    let mut best_seg: Option<(f64, Point<World>)> = None;
    let mut consider_seg = |len: f64, anchor: Point<World>| {
        if best_seg.is_none_or(|(best_len, _)| len > best_len) {
            best_seg = Some((len, anchor));
        }
    };
    for shape in shapes {
        match shape {
            Shape::Segment {
                start,
                end,
                role: StyleRole::PrimaryOutline,
            } => consider_seg(
                start.distance_to(*end).value(),
                *start + (*end - *start).scale(0.5),
            ),
            Shape::Polyline {
                points,
                role: StyleRole::PrimaryOutline,
            } => {
                for pair in points.windows(2) {
                    consider_seg(
                        pair[0].distance_to(pair[1]).value(),
                        pair[0] + (pair[1] - pair[0]).scale(0.5),
                    );
                }
            }
            Shape::Polygon {
                points,
                role: StyleRole::PrimaryOutline,
            } if !points.is_empty() => {
                let mut max_edge = 0.0_f64;
                for i in 0..points.len() {
                    let a = points[i];
                    let b = points[(i + 1) % points.len()];
                    max_edge = max_edge.max(a.distance_to(b).value());
                }
                let n = points.len() as f64;
                let sx: f64 = points.iter().map(|p| p.x().value()).sum();
                let sy: f64 = points.iter().map(|p| p.y().value()).sum();
                if let (Ok(mx), Ok(my)) = (Mm::try_new(sx / n), Mm::try_new(sy / n)) {
                    consider_seg(max_edge, Point::new(mx, my));
                }
            }
            _ => {}
        }
    }
    if let Some((_, mid)) = best_seg {
        return Some(mid);
    }

    // Fall back to polygon centroid, circle/arc center, marker, or any segment.
    for shape in shapes {
        match shape {
            Shape::Polygon { points, .. } if !points.is_empty() => {
                let n = points.len() as f64;
                let sx: f64 = points.iter().map(|p| p.x().value()).sum();
                let sy: f64 = points.iter().map(|p| p.y().value()).sum();
                if let (Ok(mx), Ok(my)) = (Mm::try_new(sx / n), Mm::try_new(sy / n)) {
                    return Some(Point::new(mx, my));
                }
            }
            Shape::Circle { center, .. } | Shape::Arc { center, .. } => return Some(*center),
            Shape::Marker { point, .. } => return Some(*point),
            Shape::Segment { start, end, .. } => return Some(*start + (*end - *start).scale(0.5)),
            _ => {}
        }
    }
    None
}

fn collect_scene_obstacles(scene: &Scene, vp: &Viewport) -> Vec<Obstacle> {
    let px_pt = |pt: Point<World>| -> PxPoint {
        let (x, y) = vp.px(pt);
        PxPoint::new(x, y)
    };
    let mut obstacles = Vec::new();
    for layer in &scene.layers {
        for shape in &layer.shapes {
            match shape {
                Shape::Segment { start, end, role } => {
                    let (_, width, _, _) = scene_stroke(*role, layer.style);
                    obstacles.push(Obstacle::Segment {
                        a: px_pt(*start),
                        b: px_pt(*end),
                        half_width: width / 2.0,
                    });
                }
                Shape::Polyline { points, role } if points.len() >= 2 => {
                    let (_, width, _, _) = scene_stroke(*role, layer.style);
                    for pair in points.windows(2) {
                        obstacles.push(Obstacle::Segment {
                            a: px_pt(pair[0]),
                            b: px_pt(pair[1]),
                            half_width: width / 2.0,
                        });
                    }
                }
                Shape::Polygon { points, role } if points.len() >= 3 => {
                    let (_, width, _, _) = scene_stroke(*role, layer.style);
                    obstacles.push(Obstacle::Polygon {
                        vertices: points.iter().map(|&p| px_pt(p)).collect(),
                        stroke_half_width: width / 2.0,
                        fill: FillMode::Filled,
                    });
                }
                Shape::Circle {
                    center,
                    radius,
                    role,
                } => {
                    let (_, width, _, _) = scene_stroke(*role, layer.style);
                    obstacles.push(Obstacle::Circle {
                        center: px_pt(*center),
                        radius: radius.value().abs() * vp.scale,
                        stroke_half_width: width / 2.0,
                        fill: FillMode::Hollow,
                    });
                }
                Shape::Arc {
                    center,
                    radius,
                    start_angle,
                    sweep_angle,
                    role,
                } => {
                    let (_, width, _, _) = scene_stroke(*role, layer.style);
                    let r_px = radius.value().abs() * vp.scale;
                    let sweep = sweep_angle.value();
                    if sweep.abs() >= 360.0 - 1e-6 {
                        obstacles.push(Obstacle::Circle {
                            center: px_pt(*center),
                            radius: r_px,
                            stroke_half_width: width / 2.0,
                            fill: FillMode::Hollow,
                        });
                    } else {
                        obstacles.extend(arc_obstacles(
                            px_pt(*center),
                            r_px,
                            -start_angle.value().to_radians(),
                            -sweep.to_radians(),
                            width / 2.0,
                        ));
                    }
                }
                Shape::Marker { point, .. } => {
                    obstacles.push(Obstacle::Circle {
                        center: px_pt(*point),
                        radius: 4.0,
                        stroke_half_width: 0.0,
                        fill: FillMode::Filled,
                    });
                }
                Shape::Polyline { .. } | Shape::Polygon { .. } => {}
            }
        }
    }
    obstacles
}

fn build_scene_annotations(
    scene: &Scene,
    vp: &Viewport,
    promote_legend_layers: bool,
) -> Vec<Annotation> {
    let px_pt = |pt: Point<World>| -> PxPoint {
        let (x, y) = vp.px(pt);
        PxPoint::new(x, y)
    };
    let drawing_center = scene.bounds().map(|(min_pt, max_pt)| {
        let cx = (min_pt.x().value() + max_pt.x().value()) / 2.0;
        let cy = (min_pt.y().value() + max_pt.y().value()) / 2.0;
        let (px, py) = vp.px_xy(cx, cy);
        PxPoint::new(px, py)
    });

    let mut annotations = Vec::new();
    for layer in &scene.layers {
        if promote_legend_layers
            && let Some(legend) = &layer.legend_label
            && let Some(world_anchor) = representative_world_anchor(&layer.shapes)
        {
            let color = layer
                .style
                .series_index
                .map(palette_color)
                .unwrap_or(colors::INK_PRIMARY);
            annotations.push(Annotation {
                anchor: px_pt(world_anchor),
                title: legend.clone(),
                detail: None,
                color,
                outward_hint: drawing_center,
            });
        }
        for shape in &layer.shapes {
            if let Shape::Marker {
                point,
                label: Some(text),
                role,
            } = shape
            {
                let (color, _, _, _) = scene_stroke(*role, layer.style);
                let detail = Some(format!(
                    "({:.1}, {:.1}) mm",
                    normalize_zero(point.x().value()),
                    normalize_zero(point.y().value())
                ));
                annotations.push(Annotation {
                    anchor: px_pt(*point),
                    title: text.clone(),
                    detail,
                    color,
                    outward_hint: drawing_center,
                });
            }
        }
        for label in &layer.labels {
            let (color, _, _, _) = scene_stroke(label.role, layer.style);
            let detail = Some(format!(
                "({:.1}, {:.1}) mm",
                normalize_zero(label.point.x().value()),
                normalize_zero(label.point.y().value())
            ));
            annotations.push(Annotation {
                anchor: px_pt(label.point),
                title: label.text.clone(),
                detail,
                color,
                outward_hint: drawing_center,
            });
        }
    }
    annotations
}

/// Renders a generic 2D [`Scene`] to a deterministic, self-contained SVG string.
///
/// Uses the shared geometry-aware 4-tier [`crate::label_layout`] engine to place all
/// labels nearby without overlapping physical geometry (Tier 1), switching to
/// compact lettered badges (`A`–`Z`) plus a right-hand Key (Tier 2) when local
/// space around tight clusters or many parts saturates.
pub fn render_scene(scene: &Scene) -> String {
    render_scene_with_layout(scene).0
}

/// Renders a generic 2D [`Scene`] and returns the resulting [`LayoutReport`].
pub fn render_scene_with_layout(scene: &Scene) -> (String, LayoutReport) {
    const WIDTH: f64 = 1060.0;
    const HEIGHT: f64 = 700.0;
    const PLOT_X0: f64 = 56.0;
    const PLOT_Y0: f64 = 74.0;
    const FULL_PLOT_W: f64 = 964.0;
    const KEY_PLOT_W: f64 = 704.0;
    const PLOT_H: f64 = 516.0;

    let legend_count = scene
        .layers
        .iter()
        .filter(|layer| layer.legend_label.is_some())
        .count();
    let promote_legend_layers = legend_count > colors::PALETTE.len();

    let (min_x, max_x, min_y, max_y) = match scene.bounds() {
        Some((min_pt, max_pt)) => {
            let lx = min_pt.x().value();
            let hx = max_pt.x().value();
            let ly = min_pt.y().value();
            let hy = max_pt.y().value();
            let span = (hx - lx).max(hy - ly).max(20.0);
            let pad = (span * 0.08).max(24.0);
            (lx - pad, hx + pad, ly - pad, hy + pad)
        }
        None => (-100.0, 100.0, -100.0, 100.0),
    };

    let full_vp = Viewport::from_bounds(
        PLOT_X0,
        PLOT_Y0,
        FULL_PLOT_W,
        PLOT_H,
        min_x,
        max_x,
        min_y,
        max_y,
    );
    let full_bounds = PxRect {
        left: PLOT_X0 + 4.0,
        top: PLOT_Y0 + 4.0,
        right: PLOT_X0 + FULL_PLOT_W - 4.0,
        bottom: PLOT_Y0 + PLOT_H - 4.0,
    };
    let full_obstacles = collect_scene_obstacles(scene, &full_vp);
    let full_annotations = build_scene_annotations(scene, &full_vp, promote_legend_layers);
    let full_layout = layout_labels(full_bounds, &full_obstacles, &full_annotations);

    let (plot_w, vp, layout): (f64, Viewport, LayoutResult) = if matches!(
        full_layout.tier,
        LayoutTier::Empty | LayoutTier::DirectNearby
    ) {
        (FULL_PLOT_W, full_vp, full_layout)
    } else {
        let narrow_vp = Viewport::from_bounds(
            PLOT_X0, PLOT_Y0, KEY_PLOT_W, PLOT_H, min_x, max_x, min_y, max_y,
        );
        let narrow_bounds = PxRect {
            left: PLOT_X0 + 4.0,
            top: PLOT_Y0 + 4.0,
            right: PLOT_X0 + KEY_PLOT_W - 4.0,
            bottom: PLOT_Y0 + PLOT_H - 4.0,
        };
        let narrow_obstacles = collect_scene_obstacles(scene, &narrow_vp);
        let narrow_annotations = build_scene_annotations(scene, &narrow_vp, promote_legend_layers);
        let narrow_layout = layout_badges(narrow_bounds, &narrow_obstacles, &narrow_annotations);
        (KEY_PLOT_W, narrow_vp, narrow_layout)
    };

    let mut svg = String::with_capacity(12_288);
    let _ = writeln!(
        svg,
        r##"<svg xmlns="http://www.w3.org/2000/svg" width="{WIDTH}" height="{HEIGHT}" viewBox="0 0 {WIDTH} {HEIGHT}" font-family="ui-sans-serif, system-ui, -apple-system, sans-serif">"##
    );
    let _ = writeln!(
        svg,
        r##"  <rect width="{WIDTH}" height="{HEIGHT}" fill="{}"/>"##,
        colors::CANVAS_BG
    );
    let _ = writeln!(
        svg,
        r##"  <text x="40" y="34" font-size="18" font-weight="700" fill="{}">{}</text>"##,
        colors::INK_PRIMARY,
        escape_xml(&scene.title)
    );
    let _ = writeln!(
        svg,
        r##"  <text x="40" y="54" font-size="12" fill="{}">{}</text>"##,
        colors::INK_MUTED,
        escape_xml(&scene.subtitle)
    );

    let _ = writeln!(svg, "  <defs>");
    let _ = writeln!(
        svg,
        r##"    <clipPath id="scene-clip"><rect x="{PLOT_X0:.2}" y="{PLOT_Y0:.2}" width="{plot_w:.2}" height="{PLOT_H:.2}"/></clipPath>"##
    );
    let _ = writeln!(svg, "  </defs>");
    let _ = writeln!(
        svg,
        r##"  <rect x="{PLOT_X0:.2}" y="{PLOT_Y0:.2}" width="{plot_w:.2}" height="{PLOT_H:.2}" fill="{}" stroke="{}"/>"##,
        colors::PLOT_BG,
        colors::BORDER
    );

    // Compute visible world bounds inside the plot box so gridlines cover the whole panel.
    let vis_min_x = vp.world_cx - (vp.w / 2.0) / vp.scale;
    let vis_max_x = vp.world_cx + (vp.w / 2.0) / vp.scale;
    let vis_min_y = vp.world_cy - (vp.h / 2.0) / vp.scale;
    let vis_max_y = vp.world_cy + (vp.h / 2.0) / vp.scale;
    let grid_step = nice_grid_step((vis_max_x - vis_min_x).max(vis_max_y - vis_min_y));
    let x_ticks = grid_ticks(vis_min_x, vis_max_x, grid_step);
    let y_ticks = grid_ticks(vis_min_y, vis_max_y, grid_step);

    let _ = writeln!(svg, r##"  <g clip-path="url(#scene-clip)">"##);
    for &gx in &x_ticks {
        let (sx, _) = vp.px_xy(gx, 0.0);
        let _ = writeln!(
            svg,
            r##"    <line x1="{sx:.2}" y1="{PLOT_Y0:.2}" x2="{sx:.2}" y2="{:.2}" stroke="{}" stroke-width="1"/>"##,
            PLOT_Y0 + PLOT_H,
            colors::GRID_LINE
        );
    }
    for &gy in &y_ticks {
        let (_, sy) = vp.px_xy(0.0, gy);
        let _ = writeln!(
            svg,
            r##"    <line x1="{PLOT_X0:.2}" y1="{sy:.2}" x2="{:.2}" y2="{sy:.2}" stroke="{}" stroke-width="1"/>"##,
            PLOT_X0 + plot_w,
            colors::GRID_LINE
        );
    }

    if vis_min_x <= 0.0 && 0.0 <= vis_max_x && vis_min_y <= 0.0 && 0.0 <= vis_max_y {
        let (ox, oy) = vp.px_xy(0.0, 0.0);
        let _ = writeln!(
            svg,
            r##"    <line x1="{ox:.2}" y1="{oy:.2}" x2="{:.2}" y2="{oy:.2}" stroke="{}" stroke-width="1.2" stroke-dasharray="3 2"/>"##,
            ox + 28.0,
            colors::AXIS_X
        );
        let _ = writeln!(
            svg,
            r##"    <line x1="{ox:.2}" y1="{oy:.2}" x2="{ox:.2}" y2="{:.2}" stroke="{}" stroke-width="1.2" stroke-dasharray="3 2"/>"##,
            oy - 28.0,
            colors::AXIS_Y
        );
    }

    for layer in &scene.layers {
        for shape in &layer.shapes {
            match shape {
                Shape::Segment { start, end, role } => {
                    let (color, width, opacity, dash) = scene_stroke(*role, layer.style);
                    let attrs = format_stroke_attrs(color, width, opacity, dash);
                    let (x1, y1) = vp.px(*start);
                    let (x2, y2) = vp.px(*end);
                    let _ = writeln!(
                        svg,
                        r##"    <line x1="{x1:.2}" y1="{y1:.2}" x2="{x2:.2}" y2="{y2:.2}" {attrs} stroke-linecap="round"/>"##
                    );
                }
                Shape::Polyline { points, role } if points.len() >= 2 => {
                    let (color, width, opacity, dash) = scene_stroke(*role, layer.style);
                    let attrs = format_stroke_attrs(color, width, opacity, dash);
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
                Shape::Polygon { points, role } if points.len() >= 3 => {
                    let (color, width, opacity, dash) = scene_stroke(*role, layer.style);
                    let attrs = format_stroke_attrs(color, width, opacity, dash);
                    let fill_opacity = (0.14 * layer.style.opacity()).clamp(0.03, 0.25);
                    let pts: Vec<String> = points
                        .iter()
                        .map(|&p| {
                            let (x, y) = vp.px(p);
                            format!("{x:.2},{y:.2}")
                        })
                        .collect();
                    let _ = writeln!(
                        svg,
                        r##"    <polygon points="{}" fill="{color}" fill-opacity="{fill_opacity:.2}" {attrs} stroke-linejoin="round"/>"##,
                        pts.join(" ")
                    );
                }
                Shape::Circle {
                    center,
                    radius,
                    role,
                } => {
                    let (color, width, opacity, dash) = scene_stroke(*role, layer.style);
                    let attrs = format_stroke_attrs(color, width, opacity, dash);
                    let (cx, cy) = vp.px(*center);
                    let r_px = radius.value().abs() * vp.scale;
                    let _ = writeln!(
                        svg,
                        r##"    <circle cx="{cx:.2}" cy="{cy:.2}" r="{r_px:.2}" fill="none" {attrs}/>"##
                    );
                }
                Shape::Arc {
                    center,
                    radius,
                    start_angle,
                    sweep_angle,
                    role,
                } => {
                    let (color, width, opacity, dash) = scene_stroke(*role, layer.style);
                    let attrs = format_stroke_attrs(color, width, opacity, dash);
                    let r = radius.value().abs();
                    let sweep = sweep_angle.value();
                    if sweep.abs() >= 360.0 - 1e-6 {
                        let (cx, cy) = vp.px(*center);
                        let r_px = r * vp.scale;
                        let _ = writeln!(
                            svg,
                            r##"    <circle cx="{cx:.2}" cy="{cy:.2}" r="{r_px:.2}" fill="none" {attrs}/>"##
                        );
                    } else if sweep.abs() > 1e-9 && r > 1e-9 {
                        let a0 = start_angle.value().to_radians();
                        let a1 = (start_angle.value() + sweep).to_radians();
                        let (x0, y0) = vp.px_xy(
                            center.x().value() + r * a0.cos(),
                            center.y().value() + r * a0.sin(),
                        );
                        let (x1, y1) = vp.px_xy(
                            center.x().value() + r * a1.cos(),
                            center.y().value() + r * a1.sin(),
                        );
                        let r_px = r * vp.scale;
                        let large_arc = i32::from(sweep.abs() > 180.0);
                        // Math angles run CCW (+Y up); SVG Y points down, so CCW sweeps need sweep-flag=0.
                        let sweep_flag = i32::from(sweep < 0.0);
                        let _ = writeln!(
                            svg,
                            r##"    <path d="M {x0:.2} {y0:.2} A {r_px:.2} {r_px:.2} 0 {large_arc} {sweep_flag} {x1:.2} {y1:.2}" fill="none" {attrs} stroke-linecap="round"/>"##
                        );
                    }
                }
                Shape::Marker {
                    point,
                    label: _,
                    role,
                } => {
                    let (color, _, opacity, _) = scene_stroke(*role, layer.style);
                    let (mx, my) = vp.px(*point);
                    match role {
                        StyleRole::Joint => {
                            let _ = writeln!(
                                svg,
                                r##"    <circle cx="{mx:.2}" cy="{my:.2}" r="3.6" fill="{}" stroke="{color}" stroke-width="1.8" stroke-opacity="{opacity:.2}"/>"##,
                                colors::CANVAS_BG
                            );
                        }
                        StyleRole::Landmark | StyleRole::Highlight => {
                            let _ = writeln!(
                                svg,
                                r##"    <circle cx="{mx:.2}" cy="{my:.2}" r="3.8" fill="{color}" fill-opacity="{opacity:.2}" stroke="{}" stroke-width="1.2"/>"##,
                                colors::CANVAS_BG
                            );
                        }
                        _ => {
                            let _ = writeln!(
                                svg,
                                r##"    <circle cx="{mx:.2}" cy="{my:.2}" r="3.0" fill="{color}" fill-opacity="{opacity:.2}"/>"##
                            );
                        }
                    }
                }
                Shape::Polyline { .. } | Shape::Polygon { .. } => {}
            }
        }
    }

    if scene.layers.is_empty() {
        let _ = writeln!(
            svg,
            r##"    <text x="{:.2}" y="{:.2}" text-anchor="middle" font-size="12" fill="{}">(empty scene)</text>"##,
            PLOT_X0 + plot_w / 2.0,
            PLOT_Y0 + PLOT_H / 2.0,
            colors::INK_MUTED
        );
    }

    write_placed_annotations(&mut svg, &layout, Tier1Content::TitleOnly, "    ");
    let _ = writeln!(svg, "  </g>");

    // Render the Key column when Tier 2 / Tier 4 letter badges are active.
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
            WIDTH - 16.0,
            &layout,
        );
    }

    // Axis ticks outside the plot border.
    for &gx in &x_ticks {
        let (sx, _) = vp.px_xy(gx, 0.0);
        let tick = normalize_zero(gx);
        let _ = writeln!(
            svg,
            r##"  <text x="{sx:.2}" y="{:.2}" text-anchor="middle" font-size="10" fill="{}">{tick:.0}</text>"##,
            PLOT_Y0 + PLOT_H + 15.0,
            colors::STROKE_SECONDARY
        );
    }
    for &gy in &y_ticks {
        let (_, sy) = vp.px_xy(0.0, gy);
        let tick = normalize_zero(gy);
        let _ = writeln!(
            svg,
            r##"  <text x="{:.2}" y="{:.2}" text-anchor="end" font-size="10" fill="{}">{tick:.0}</text>"##,
            PLOT_X0 - 6.0,
            sy + 3.5,
            colors::STROKE_SECONDARY
        );
    }

    // Bottom color legend only when series colors are unambiguous (<= PALETTE.len()).
    if !promote_legend_layers {
        let mut legend_x = PLOT_X0;
        let mut legend_y = PLOT_Y0 + PLOT_H + 40.0;
        let max_legend_x = WIDTH - 40.0;
        for layer in &scene.layers {
            let Some(label) = layer.legend_label.as_deref() else {
                continue;
            };
            let item_w = 34.0 + (label.chars().count() as f64) * 6.8;
            if legend_x + item_w > max_legend_x && legend_x > PLOT_X0 {
                legend_x = PLOT_X0;
                legend_y += 20.0;
            }
            let color = layer
                .style
                .series_index
                .map(palette_color)
                .unwrap_or(colors::INK_PRIMARY);
            let dash_attr = if layer.style.dashed {
                r##" stroke-dasharray="3 2""##
            } else {
                ""
            };
            let _ = writeln!(
                svg,
                r##"  <rect x="{legend_x:.2}" y="{:.2}" width="12" height="10" fill="{color}" fill-opacity="{:.2}" stroke="{color}" stroke-width="1.4"{dash_attr}/>"##,
                legend_y - 9.0,
                (0.30 * layer.style.opacity()).clamp(0.08, 0.35)
            );
            let _ = writeln!(
                svg,
                r##"  <text x="{:.2}" y="{legend_y:.2}" font-size="11" fill="{}">{}</text>"##,
                legend_x + 17.0,
                colors::INK_BODY,
                escape_xml(label)
            );
            legend_x += item_w;
        }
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
    use bikegeo_core::{Deg, SceneLabel, SceneLayer};

    #[test]
    fn render_scene_handles_empty_scene_and_all_shape_variants() {
        let empty = render_scene(&Scene::new("Empty", "no layers", Vec::new()));
        assert!(empty.starts_with("<svg "));
        assert!(empty.trim_end().ends_with("</svg>"));
        assert!(empty.contains("(empty scene)"));
        assert!(!empty.contains("NaN"));
        assert!(!empty.contains("inf"));

        let scene = Scene::new(
            "Primitives",
            "all shape variants",
            vec![
                SceneLayer {
                    name: "ghost".into(),
                    legend_label: Some("Ghost Layer".into()),
                    style: LayerStyle::ghost(0),
                    shapes: vec![
                        Shape::Segment {
                            start: Point::origin(),
                            end: Point::new(Mm::from_const(100.0), Mm::from_const(40.0)),
                            role: StyleRole::PrimaryOutline,
                        },
                        Shape::Arc {
                            center: Point::origin(),
                            radius: Mm::from_const(30.0),
                            start_angle: Deg::from_const(10.0),
                            sweep_angle: Deg::from_const(220.0),
                            role: StyleRole::Highlight,
                        },
                        Shape::Arc {
                            center: Point::new(Mm::from_const(50.0), Mm::ZERO),
                            radius: Mm::from_const(20.0),
                            start_angle: Deg::from_const(45.0),
                            sweep_angle: Deg::from_const(-60.0),
                            role: StyleRole::Reference,
                        },
                        Shape::Arc {
                            center: Point::new(Mm::from_const(-40.0), Mm::ZERO),
                            radius: Mm::from_const(12.0),
                            start_angle: Deg::ZERO,
                            sweep_angle: Deg::from_const(360.0),
                            role: StyleRole::SecondaryDetail,
                        },
                    ],
                    labels: vec![SceneLabel {
                        point: Point::new(Mm::from_const(100.0), Mm::from_const(40.0)),
                        text: "End".into(),
                        role: StyleRole::Landmark,
                    }],
                },
                SceneLayer {
                    name: "solid".into(),
                    legend_label: Some("Solid Layer".into()),
                    style: LayerStyle::solid(1),
                    shapes: vec![
                        Shape::Polyline {
                            points: vec![
                                Point::new(Mm::from_const(-20.0), Mm::ZERO),
                                Point::new(Mm::ZERO, Mm::from_const(30.0)),
                                Point::new(Mm::from_const(20.0), Mm::ZERO),
                            ],
                            role: StyleRole::PrimaryOutline,
                        },
                        Shape::Polygon {
                            points: vec![
                                Point::new(Mm::from_const(10.0), Mm::from_const(10.0)),
                                Point::new(Mm::from_const(30.0), Mm::from_const(10.0)),
                                Point::new(Mm::from_const(20.0), Mm::from_const(25.0)),
                            ],
                            role: StyleRole::PrimaryOutline,
                        },
                        Shape::Circle {
                            center: Point::origin(),
                            radius: Mm::from_const(50.0),
                            role: StyleRole::Tire,
                        },
                        Shape::Marker {
                            point: Point::origin(),
                            label: Some("Pivot".into()),
                            role: StyleRole::Joint,
                        },
                    ],
                    labels: Vec::new(),
                },
            ],
        );

        let (svg, report) = render_scene_with_layout(&scene);
        assert!(svg.starts_with("<svg "));
        assert!(svg.trim_end().ends_with("</svg>"));
        assert!(!svg.contains("NaN"));
        assert!(!svg.contains("inf"));
        assert!(svg.contains("Ghost Layer"));
        assert!(svg.contains("Solid Layer"));
        assert!(svg.contains(" 0 1 0 "));
        assert!(svg.contains(" 0 0 1 "));
        assert!(svg.contains("Pivot"));
        assert!(svg.contains("End"));
        assert_eq!(report.tier, LayoutTier::DirectNearby);
        assert_eq!(report.overlap_count, 0);
        assert_eq!(report.annotation_count, 2);
    }

    #[test]
    fn render_scene_terminates_on_extreme_coordinate_magnitudes() {
        let base = 1e18_f64;
        let scene = Scene::new(
            "Extreme",
            "ulp test",
            vec![SceneLayer {
                name: "far".into(),
                legend_label: None,
                style: LayerStyle::neutral(),
                shapes: vec![Shape::Segment {
                    start: Point::new(Mm::from_const(base), Mm::from_const(base)),
                    end: Point::new(Mm::from_const(base + 100.0), Mm::from_const(base + 100.0)),
                    role: StyleRole::PrimaryOutline,
                }],
                labels: Vec::new(),
            }],
        );
        let svg = render_scene(&scene);
        assert!(svg.starts_with("<svg "));
        assert!(svg.trim_end().ends_with("</svg>"));
        assert!(!svg.contains("NaN"));
        assert!(!svg.contains("inf"));
    }
}
