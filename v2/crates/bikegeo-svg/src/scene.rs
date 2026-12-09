//! Generic 2D world-space [`Scene`] SVG renderer with automated label placement.

use std::fmt::Write;

use bikegeo_core::{LayerStyle, Mm, Point, Scene, SceneInset, SceneLayer, Shape, StyleRole, World};

use crate::colors::{self, palette_color};
use crate::common::{
    LayoutReport, Viewport, escape_xml, grid_ticks, nice_step, normalize_zero, write_badge_key,
    write_placed_annotations,
};
use crate::label_layout::{
    Annotation, FillMode, LayoutResult, LayoutTier, Obstacle, PxPoint, PxRect, Tier1Content,
    arc_obstacles, badge_label, layout_badges, layout_labels,
};

fn scene_stroke(
    role: StyleRole,
    style: LayerStyle,
) -> (&'static str, f64, f64, Option<&'static str>) {
    let series = style.series_index.map(palette_color);
    let color = match role {
        StyleRole::PrimaryOutline | StyleRole::Tire => series.unwrap_or(colors::INK_PRIMARY),
        StyleRole::SecondaryDetail => series.unwrap_or(colors::STROKE_SUBTLE),
        StyleRole::Reference | StyleRole::Guide | StyleRole::Ground => colors::STROKE_SECONDARY,
        StyleRole::Joint | StyleRole::Landmark => colors::INK_PRIMARY,
        StyleRole::Highlight | StyleRole::Uncertainty => colors::UNCERTAINTY,
        StyleRole::Region => series.unwrap_or(colors::INK_PRIMARY),
    };
    let width = match role {
        StyleRole::PrimaryOutline => 2.0,
        StyleRole::Tire | StyleRole::Highlight => 2.2,
        StyleRole::SecondaryDetail | StyleRole::Reference | StyleRole::Guide => 1.3,
        StyleRole::Ground => 1.6,
        StyleRole::Joint => 1.8,
        StyleRole::Landmark | StyleRole::Uncertainty => 1.4,
        StyleRole::Region => 1.5,
    };
    let opacity = match role {
        StyleRole::SecondaryDetail => (0.72 * style.opacity()).clamp(0.05, 1.0),
        _ => style.opacity(),
    };
    let dash = match role {
        StyleRole::Reference | StyleRole::Guide => Some("5 3"),
        StyleRole::Uncertainty => Some("3 2"),
        StyleRole::Ground | StyleRole::Joint | StyleRole::Landmark | StyleRole::Highlight => None,
        StyleRole::PrimaryOutline
        | StyleRole::SecondaryDetail
        | StyleRole::Tire
        | StyleRole::Region => {
            if style.dashed {
                Some("6 4")
            } else {
                None
            }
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
            Shape::Circle { center, .. }
            | Shape::Arc { center, .. }
            | Shape::Ellipse { center, .. } => return Some(*center),
            Shape::Marker { point, .. } => return Some(*point),
            Shape::Segment { start, end, .. } => return Some(*start + (*end - *start).scale(0.5)),
            _ => {}
        }
    }
    None
}

fn viewport_cull_bounds(vp: &Viewport) -> (f64, f64, f64, f64) {
    let scale = vp.scale.max(1e-9);
    let pad = 4.0 / scale;
    let half_w = (vp.w / 2.0) / scale;
    let half_h = (vp.h / 2.0) / scale;
    (
        vp.world_cx - half_w - pad,
        vp.world_cx + half_w + pad,
        vp.world_cy - half_h - pad,
        vp.world_cy + half_h + pad,
    )
}

fn shape_intersects_world_bounds(
    shape: &Shape<World>,
    min_x: f64,
    max_x: f64,
    min_y: f64,
    max_y: f64,
) -> bool {
    let (s_min_x, s_max_x, s_min_y, s_max_y) = match shape {
        Shape::Segment { start, end, .. } => (
            start.x().value().min(end.x().value()),
            start.x().value().max(end.x().value()),
            start.y().value().min(end.y().value()),
            start.y().value().max(end.y().value()),
        ),
        Shape::Polyline { points, .. } | Shape::Polygon { points, .. } => {
            let Some((&first, rest)) = points.split_first() else {
                return false;
            };
            let mut lx = first.x().value();
            let mut hx = lx;
            let mut ly = first.y().value();
            let mut hy = ly;
            for &pt in rest {
                let x = pt.x().value();
                let y = pt.y().value();
                lx = lx.min(x);
                hx = hx.max(x);
                ly = ly.min(y);
                hy = hy.max(y);
            }
            (lx, hx, ly, hy)
        }
        Shape::Circle { center, radius, .. } | Shape::Arc { center, radius, .. } => {
            let cx = center.x().value();
            let cy = center.y().value();
            let r = radius.value().abs();
            (cx - r, cx + r, cy - r, cy + r)
        }
        Shape::Ellipse {
            center,
            semi_major,
            semi_minor,
            major_axis_angle,
            ..
        } => {
            let cx = center.x().value();
            let cy = center.y().value();
            let a = semi_major.value().abs();
            let b = semi_minor.value().abs();
            let (sin_t, cos_t) = major_axis_angle.value().to_radians().sin_cos();
            let half_w = (a * cos_t).hypot(b * sin_t);
            let half_h = (a * sin_t).hypot(b * cos_t);
            (cx - half_w, cx + half_w, cy - half_h, cy + half_h)
        }
        Shape::Marker { point, .. } => {
            let x = point.x().value();
            let y = point.y().value();
            (x, x, y, y)
        }
    };
    s_max_x >= min_x && s_min_x <= max_x && s_max_y >= min_y && s_min_y <= max_y
}

fn collect_scene_obstacles(
    scene: &Scene,
    vp: &Viewport,
    cull_bounds: Option<(f64, f64, f64, f64)>,
) -> Vec<Obstacle> {
    let px_pt = |pt: Point<World>| -> PxPoint {
        let (x, y) = vp.px(pt);
        PxPoint::new(x, y)
    };
    let mut obstacles = Vec::new();
    for layer in &scene.layers {
        for shape in &layer.shapes {
            if let Some((cmin_x, cmax_x, cmin_y, cmax_y)) = cull_bounds
                && !shape_intersects_world_bounds(shape, cmin_x, cmax_x, cmin_y, cmax_y)
            {
                continue;
            }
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
                Shape::Ellipse {
                    center,
                    semi_major,
                    semi_minor,
                    major_axis_angle,
                    role,
                } => {
                    const STEPS: usize = 24;
                    let (_, width, _, _) = scene_stroke(*role, layer.style);
                    let cx = center.x().value();
                    let cy = center.y().value();
                    let a = semi_major.value().abs();
                    let b = semi_minor.value().abs();
                    let (sin_t, cos_t) = major_axis_angle.value().to_radians().sin_cos();
                    let vertices = (0..STEPS)
                        .map(|i| {
                            let t = (i as f64) * std::f64::consts::TAU / (STEPS as f64);
                            let lx = a * t.cos();
                            let ly = b * t.sin();
                            let wx = cx + lx * cos_t - ly * sin_t;
                            let wy = cy + lx * sin_t + ly * cos_t;
                            let (px, py) = vp.px_xy(wx, wy);
                            PxPoint::new(px, py)
                        })
                        .collect();
                    obstacles.push(Obstacle::Polygon {
                        vertices,
                        stroke_half_width: width / 2.0,
                        fill: if *role == StyleRole::Region {
                            FillMode::Filled
                        } else {
                            FillMode::Hollow
                        },
                    });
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
    if let Some(inset) = &scene.inset {
        return render_scene_with_inset(scene, inset);
    }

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

    let (min_x, max_x, min_y, max_y) = match scene.view_bounds {
        Some(bounds) => (
            bounds.min().x().value(),
            bounds.max().x().value(),
            bounds.min().y().value(),
            bounds.max().y().value(),
        ),
        None => match scene.bounds() {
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
        },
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
    let full_cull = scene.view_bounds.map(|_| viewport_cull_bounds(&full_vp));
    let full_obstacles = collect_scene_obstacles(scene, &full_vp, full_cull);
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
        let narrow_cull = scene.view_bounds.map(|_| viewport_cull_bounds(&narrow_vp));
        let narrow_obstacles = collect_scene_obstacles(scene, &narrow_vp, narrow_cull);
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
    let grid_step = nice_step(
        (vis_max_x - vis_min_x).max(vis_max_y - vis_min_y) / 6.0,
        1.0,
    );
    let x_ticks = grid_ticks(vis_min_x, vis_max_x, grid_step);
    let y_ticks = grid_ticks(vis_min_y, vis_max_y, grid_step);

    let _ = writeln!(svg, r##"  <g clip-path="url(#scene-clip)">"##);
    write_grid_and_origin(
        &mut svg, &vp, &x_ticks, &y_ticks, vis_min_x, vis_max_x, vis_min_y, vis_max_y,
    );
    let main_cull = scene.view_bounds.map(|_| viewport_cull_bounds(&vp));
    write_world_shapes(&mut svg, scene, &vp, main_cull);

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
    write_world_axis_ticks(&mut svg, &vp, &x_ticks, &y_ticks);

    // Bottom color legend only when series colors are unambiguous (<= PALETTE.len()).
    if !promote_legend_layers {
        let mut legend_x = PLOT_X0;
        let mut legend_y = PLOT_Y0 + PLOT_H + 40.0;
        let max_legend_x = WIDTH - 40.0;
        for layer in &scene.layers {
            let Some(label) = layer.legend_label.as_deref() else {
                continue;
            };
            let item_w = 38.0 + (label.chars().count() as f64) * 6.8;
            if legend_x + item_w > max_legend_x && legend_x > PLOT_X0 {
                legend_x = PLOT_X0;
                legend_y += 20.0;
            }
            write_layer_legend_swatch(&mut svg, legend_x, legend_y, layer);
            let _ = writeln!(
                svg,
                r##"  <text x="{:.2}" y="{legend_y:.2}" font-size="11" fill="{}">{}</text>"##,
                legend_x + 22.0,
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

fn worst_tier(a: LayoutTier, b: LayoutTier) -> LayoutTier {
    let rank = |t: LayoutTier| match t {
        LayoutTier::Empty => 0,
        LayoutTier::DirectNearby => 1,
        LayoutTier::LetterBadges => 2,
        LayoutTier::DegradedBackstop => 3,
    };
    if rank(a) >= rank(b) { a } else { b }
}

fn render_scene_with_inset(scene: &Scene, inset: &SceneInset) -> (String, LayoutReport) {
    const BASE_WIDTH: f64 = 1160.0;
    const HEIGHT: f64 = 700.0;
    const MAIN_X0: f64 = 52.0;
    const MAIN_Y0: f64 = 74.0;
    const MAIN_W: f64 = 612.0;
    const MAIN_H: f64 = 560.0;
    const INSET_X0: f64 = 704.0;
    const INSET_Y0: f64 = 74.0;
    const INSET_W: f64 = 420.0;
    const INSET_H: f64 = 356.0;
    const LEG_X: f64 = 704.0;
    const LEG_Y: f64 = 446.0;
    const LEG_W: f64 = 420.0;

    let (min_x, max_x, min_y, max_y) = match scene.view_bounds {
        Some(bounds) => (
            bounds.min().x().value(),
            bounds.max().x().value(),
            bounds.min().y().value(),
            bounds.max().y().value(),
        ),
        None => match scene.bounds() {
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
        },
    };

    let main_vp =
        Viewport::from_bounds(MAIN_X0, MAIN_Y0, MAIN_W, MAIN_H, min_x, max_x, min_y, max_y);
    let main_bounds = PxRect {
        left: MAIN_X0 + 4.0,
        top: MAIN_Y0 + 4.0,
        right: MAIN_X0 + MAIN_W - 4.0,
        bottom: MAIN_Y0 + MAIN_H - 4.0,
    };
    let main_cull = scene.view_bounds.map(|_| viewport_cull_bounds(&main_vp));
    let main_obstacles = collect_scene_obstacles(scene, &main_vp, main_cull);
    let main_annotations = build_scene_annotations(scene, &main_vp, false);
    let main_layout = layout_labels(main_bounds, &main_obstacles, &main_annotations);

    let imin_pt = inset.bounds.min();
    let imax_pt = inset.bounds.max();
    let inset_vp = Viewport::from_bounds(
        INSET_X0,
        INSET_Y0,
        INSET_W,
        INSET_H,
        imin_pt.x().value(),
        imax_pt.x().value(),
        imin_pt.y().value(),
        imax_pt.y().value(),
    );
    let inset_bounds_rect = PxRect {
        left: INSET_X0 + 4.0,
        top: INSET_Y0 + 26.0,
        right: INSET_X0 + INSET_W - 4.0,
        bottom: INSET_Y0 + INSET_H - 4.0,
    };
    let inset_center = PxPoint::new(INSET_X0 + INSET_W / 2.0, INSET_Y0 + INSET_H / 2.0);
    let inset_cull = Some(viewport_cull_bounds(&inset_vp));
    let inset_obstacles = collect_scene_obstacles(scene, &inset_vp, inset_cull);
    let inset_annotations: Vec<Annotation> = inset
        .labels
        .iter()
        .map(|label| {
            let (px, py) = inset_vp.px(label.point);
            let (color, _, _, _) = scene_stroke(label.role, LayerStyle::neutral());
            Annotation {
                anchor: PxPoint::new(px, py),
                title: label.text.clone(),
                detail: None,
                color,
                outward_hint: Some(inset_center),
            }
        })
        .collect();
    let mut inset_layout = layout_labels(inset_bounds_rect, &inset_obstacles, &inset_annotations);

    let main_has_badges = matches!(
        main_layout.tier,
        LayoutTier::LetterBadges | LayoutTier::DegradedBackstop
    );
    let inset_has_badges = matches!(
        inset_layout.tier,
        LayoutTier::LetterBadges | LayoutTier::DegradedBackstop
    );
    if main_has_badges && inset_has_badges {
        let mut next_idx = main_layout
            .placed
            .iter()
            .filter(|item| item.badge.is_some())
            .count();
        for item in &mut inset_layout.placed {
            if item.badge.is_some() {
                item.badge = Some(badge_label(next_idx));
                next_idx += 1;
            }
        }
    }
    let has_badges = main_has_badges || inset_has_badges;
    let width = if has_badges { 1400.0 } else { BASE_WIDTH };

    let legend_layers: Vec<&SceneLayer> = scene
        .layers
        .iter()
        .filter(|layer| layer.legend_label.is_some())
        .collect();
    let leg_h = (34.0 + (legend_layers.len() as f64) * 22.0 + 14.0).max(188.0);
    let height = HEIGHT.max(LEG_Y + leg_h + 24.0);

    let mut svg = String::with_capacity(16_384);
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
        r##"  <text x="36" y="34" font-size="18" font-weight="700" fill="{}">{}</text>"##,
        colors::INK_PRIMARY,
        escape_xml(&scene.title)
    );
    let _ = writeln!(
        svg,
        r##"  <text x="36" y="54" font-size="12" fill="{}">{}</text>"##,
        colors::INK_MUTED,
        escape_xml(&scene.subtitle)
    );

    let _ = writeln!(svg, "  <defs>");
    let _ = writeln!(
        svg,
        r##"    <clipPath id="scene-clip"><rect x="{MAIN_X0:.2}" y="{MAIN_Y0:.2}" width="{MAIN_W:.2}" height="{MAIN_H:.2}"/></clipPath>"##
    );
    let _ = writeln!(
        svg,
        r##"    <clipPath id="inset-clip"><rect x="{INSET_X0:.2}" y="{INSET_Y0:.2}" width="{INSET_W:.2}" height="{INSET_H:.2}"/></clipPath>"##
    );
    let _ = writeln!(svg, "  </defs>");

    let _ = writeln!(
        svg,
        r##"  <rect x="{MAIN_X0:.2}" y="{MAIN_Y0:.2}" width="{MAIN_W:.2}" height="{MAIN_H:.2}" fill="{}" stroke="{}"/>"##,
        colors::PLOT_BG,
        colors::BORDER
    );
    let _ = writeln!(
        svg,
        r##"  <rect x="{INSET_X0:.2}" y="{INSET_Y0:.2}" width="{INSET_W:.2}" height="{INSET_H:.2}" fill="{}" stroke="{}"/>"##,
        colors::PLOT_BG,
        colors::BORDER
    );

    // Main panel
    let vis_min_x = main_vp.world_cx - (main_vp.w / 2.0) / main_vp.scale;
    let vis_max_x = main_vp.world_cx + (main_vp.w / 2.0) / main_vp.scale;
    let vis_min_y = main_vp.world_cy - (main_vp.h / 2.0) / main_vp.scale;
    let vis_max_y = main_vp.world_cy + (main_vp.h / 2.0) / main_vp.scale;
    let main_step = nice_step(
        (vis_max_x - vis_min_x).max(vis_max_y - vis_min_y) / 7.0,
        1.0,
    );
    let main_x_ticks = grid_ticks(vis_min_x, vis_max_x, main_step);
    let main_y_ticks = grid_ticks(vis_min_y, vis_max_y, main_step);

    let _ = writeln!(svg, r##"  <g clip-path="url(#scene-clip)">"##);
    write_grid_and_origin(
        &mut svg,
        &main_vp,
        &main_x_ticks,
        &main_y_ticks,
        vis_min_x,
        vis_max_x,
        vis_min_y,
        vis_max_y,
    );
    write_world_shapes(&mut svg, scene, &main_vp, main_cull);
    write_placed_annotations(&mut svg, &main_layout, Tier1Content::TitleOnly, "    ");
    let _ = writeln!(svg, "  </g>");
    write_world_axis_ticks(&mut svg, &main_vp, &main_x_ticks, &main_y_ticks);

    // Inset panel
    let ivis_min_x = inset_vp.world_cx - (inset_vp.w / 2.0) / inset_vp.scale;
    let ivis_max_x = inset_vp.world_cx + (inset_vp.w / 2.0) / inset_vp.scale;
    let ivis_min_y = inset_vp.world_cy - (inset_vp.h / 2.0) / inset_vp.scale;
    let ivis_max_y = inset_vp.world_cy + (inset_vp.h / 2.0) / inset_vp.scale;
    let inset_step = nice_step(
        (ivis_max_x - ivis_min_x).max(ivis_max_y - ivis_min_y) / 7.0,
        1.0,
    );
    let inset_x_ticks = grid_ticks(ivis_min_x, ivis_max_x, inset_step);
    let inset_y_ticks = grid_ticks(ivis_min_y, ivis_max_y, inset_step);

    let _ = writeln!(svg, r##"  <g clip-path="url(#inset-clip)">"##);
    write_grid_and_origin(
        &mut svg,
        &inset_vp,
        &inset_x_ticks,
        &inset_y_ticks,
        ivis_min_x,
        ivis_max_x,
        ivis_min_y,
        ivis_max_y,
    );
    write_world_shapes(&mut svg, scene, &inset_vp, inset_cull);
    write_placed_annotations(&mut svg, &inset_layout, Tier1Content::TitleOnly, "    ");
    let _ = writeln!(svg, "  </g>");
    let _ = writeln!(
        svg,
        r##"  <text x="{:.2}" y="{:.2}" font-size="12" font-weight="600" fill="{}">{}</text>"##,
        INSET_X0 + 10.0,
        INSET_Y0 + 18.0,
        colors::INK_LABEL,
        escape_xml(&inset.title)
    );

    // Legend box below inset
    let _ = writeln!(
        svg,
        r##"  <rect x="{LEG_X:.2}" y="{LEG_Y:.2}" width="{LEG_W:.2}" height="{leg_h:.2}" fill="{}" stroke="{}"/>"##,
        colors::CANVAS_BG,
        colors::BORDER
    );
    let _ = writeln!(
        svg,
        r##"  <text x="{:.2}" y="{:.2}" font-size="12" font-weight="700" fill="{}">Legend</text>"##,
        LEG_X + 12.0,
        LEG_Y + 20.0,
        colors::INK_PRIMARY
    );
    for (idx, layer) in legend_layers.iter().enumerate() {
        let Some(label) = layer.legend_label.as_deref() else {
            continue;
        };
        let y = LEG_Y + 42.0 + (idx as f64) * 22.0;
        write_layer_legend_swatch(&mut svg, LEG_X + 12.0, y, layer);
        let _ = writeln!(
            svg,
            r##"  <text x="{:.2}" y="{y:.2}" font-size="11" fill="{}">{}</text>"##,
            LEG_X + 34.0,
            colors::INK_BODY,
            escape_xml(label)
        );
    }

    if has_badges {
        let mut combined_placed: Vec<_> = main_layout
            .placed
            .iter()
            .filter(|item| item.badge.is_some())
            .cloned()
            .collect();
        combined_placed.extend(
            inset_layout
                .placed
                .iter()
                .filter(|item| item.badge.is_some())
                .cloned(),
        );
        let combined = LayoutResult {
            tier: worst_tier(main_layout.tier, inset_layout.tier),
            placed: combined_placed,
            overlap_count: main_layout.overlap_count + inset_layout.overlap_count,
            leader_box_overlaps: main_layout.leader_box_overlaps + inset_layout.leader_box_overlaps,
            leader_crossings: main_layout.leader_crossings + inset_layout.leader_crossings,
        };
        write_badge_key(
            &mut svg,
            BASE_WIDTH - 16.0,
            BASE_WIDTH,
            MAIN_Y0,
            MAIN_H,
            width - 16.0,
            &combined,
        );
    }

    let _ = writeln!(svg, "</svg>");
    let report = LayoutReport {
        tier: worst_tier(main_layout.tier, inset_layout.tier),
        annotation_count: main_layout.placed.len() + inset_layout.placed.len(),
        overlap_count: main_layout.overlap_count + inset_layout.overlap_count,
        leader_box_overlaps: main_layout.leader_box_overlaps + inset_layout.leader_box_overlaps,
        leader_crossings: main_layout.leader_crossings + inset_layout.leader_crossings,
    };
    (svg, report)
}

fn write_layer_legend_swatch(svg: &mut String, x: f64, baseline_y: f64, layer: &SceneLayer) {
    let cy = baseline_y - 4.0;
    if let Some(Shape::Polygon { role, .. }) = layer
        .shapes
        .iter()
        .find(|s| matches!(s, Shape::Polygon { .. }))
    {
        let (color, width, opacity, dash) = scene_stroke(*role, layer.style);
        let attrs = format_stroke_attrs(color, width.min(1.8), opacity, dash);
        let fill_op = (0.25 * opacity).clamp(0.08, 0.35);
        let _ = writeln!(
            svg,
            r##"  <rect x="{x:.2}" y="{:.2}" width="14" height="10" fill="{color}" fill-opacity="{fill_op:.2}" {attrs}/>"##,
            baseline_y - 9.0
        );
        return;
    }
    if let Some(Shape::Ellipse { role, .. }) = layer
        .shapes
        .iter()
        .find(|s| matches!(s, Shape::Ellipse { .. }))
    {
        let (color, width, opacity, dash) = scene_stroke(*role, layer.style);
        let attrs = format_stroke_attrs(color, width.min(1.5), opacity, dash);
        let fill_attr = if *role == StyleRole::Region {
            format!(
                r##"fill="{color}" fill-opacity="{:.2}""##,
                (0.08 * opacity).clamp(0.04, 0.20)
            )
        } else {
            String::from(r##"fill="none""##)
        };
        let cx = x + 8.0;
        let _ = writeln!(
            svg,
            r##"  <ellipse cx="{cx:.2}" cy="{cy:.2}" rx="7" ry="4" {fill_attr} {attrs}/>"##
        );
        if let Some(Shape::Marker { role: m_role, .. }) = layer
            .shapes
            .iter()
            .find(|s| matches!(s, Shape::Marker { .. }))
        {
            let (m_color, _, _, _) = scene_stroke(*m_role, layer.style);
            let _ = writeln!(
                svg,
                r##"  <circle cx="{cx:.2}" cy="{cy:.2}" r="2.2" fill="{m_color}"/>"##
            );
        }
        return;
    }
    if let Some(role) = layer.shapes.iter().find_map(|s| match s {
        Shape::Arc { role, .. } | Shape::Segment { role, .. } | Shape::Polyline { role, .. } => {
            Some(*role)
        }
        _ => None,
    }) {
        let (color, width, opacity, dash) = scene_stroke(role, layer.style);
        let attrs = format_stroke_attrs(color, width.max(1.5), opacity, dash);
        let _ = writeln!(
            svg,
            r##"  <line x1="{x:.2}" y1="{cy:.2}" x2="{:.2}" y2="{cy:.2}" {attrs}/>"##,
            x + 16.0
        );
        return;
    }
    if let Some(Shape::Circle { role, .. }) = layer
        .shapes
        .iter()
        .find(|s| matches!(s, Shape::Circle { .. }))
    {
        let (color, width, opacity, dash) = scene_stroke(*role, layer.style);
        let attrs = format_stroke_attrs(color, width.min(1.8), opacity, dash);
        let _ = writeln!(
            svg,
            r##"  <circle cx="{:.2}" cy="{cy:.2}" r="5" fill="none" {attrs}/>"##,
            x + 8.0
        );
        return;
    }
    let color = layer
        .style
        .series_index
        .map(palette_color)
        .unwrap_or(colors::INK_PRIMARY);
    let _ = writeln!(
        svg,
        r##"  <circle cx="{:.2}" cy="{cy:.2}" r="3.2" fill="{color}"/>"##,
        x + 8.0
    );
}

#[expect(
    clippy::too_many_arguments,
    reason = "viewport bounds and ticks are independent coordinates"
)]
fn write_grid_and_origin(
    svg: &mut String,
    vp: &Viewport,
    x_ticks: &[f64],
    y_ticks: &[f64],
    vis_min_x: f64,
    vis_max_x: f64,
    vis_min_y: f64,
    vis_max_y: f64,
) {
    for &gx in x_ticks {
        let (sx, _) = vp.px_xy(gx, 0.0);
        let _ = writeln!(
            svg,
            r##"    <line x1="{sx:.2}" y1="{:.2}" x2="{sx:.2}" y2="{:.2}" stroke="{}" stroke-width="1"/>"##,
            vp.y0,
            vp.y0 + vp.h,
            colors::GRID_LINE
        );
    }
    for &gy in y_ticks {
        let (_, sy) = vp.px_xy(0.0, gy);
        let _ = writeln!(
            svg,
            r##"    <line x1="{:.2}" y1="{sy:.2}" x2="{:.2}" y2="{sy:.2}" stroke="{}" stroke-width="1"/>"##,
            vp.x0,
            vp.x0 + vp.w,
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
}

fn write_world_axis_ticks(svg: &mut String, vp: &Viewport, x_ticks: &[f64], y_ticks: &[f64]) {
    for &gx in x_ticks {
        let (sx, _) = vp.px_xy(gx, 0.0);
        let tick = normalize_zero(gx);
        let _ = writeln!(
            svg,
            r##"  <text x="{sx:.2}" y="{:.2}" text-anchor="middle" font-size="10" fill="{}">{tick:.0}</text>"##,
            vp.y0 + vp.h + 15.0,
            colors::STROKE_SECONDARY
        );
    }
    for &gy in y_ticks {
        let (_, sy) = vp.px_xy(0.0, gy);
        let tick = normalize_zero(gy);
        let _ = writeln!(
            svg,
            r##"  <text x="{:.2}" y="{:.2}" text-anchor="end" font-size="10" fill="{}">{tick:.0}</text>"##,
            vp.x0 - 6.0,
            sy + 3.5,
            colors::STROKE_SECONDARY
        );
    }
}

fn write_world_shapes(
    svg: &mut String,
    scene: &Scene,
    vp: &Viewport,
    cull_bounds: Option<(f64, f64, f64, f64)>,
) {
    for layer in &scene.layers {
        for shape in &layer.shapes {
            if let Some((cmin_x, cmax_x, cmin_y, cmax_y)) = cull_bounds
                && !shape_intersects_world_bounds(shape, cmin_x, cmax_x, cmin_y, cmax_y)
            {
                continue;
            }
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
                    let fill_opacity = if *role == StyleRole::Region {
                        (0.08 * layer.style.opacity()).clamp(0.03, 0.20)
                    } else {
                        (0.14 * layer.style.opacity()).clamp(0.03, 0.25)
                    };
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
                Shape::Ellipse {
                    center,
                    semi_major,
                    semi_minor,
                    major_axis_angle,
                    role,
                } => {
                    let (color, width, opacity, dash) = scene_stroke(*role, layer.style);
                    let attrs = format_stroke_attrs(color, width, opacity, dash);
                    let (cx, cy) = vp.px(*center);
                    let rx = semi_major.value().abs() * vp.scale;
                    let ry = semi_minor.value().abs() * vp.scale;
                    let fill_attr = if *role == StyleRole::Region {
                        let fill_opacity = (0.08 * layer.style.opacity()).clamp(0.03, 0.20);
                        format!(r##"fill="{color}" fill-opacity="{fill_opacity:.2}""##)
                    } else {
                        String::from(r##"fill="none""##)
                    };
                    let rot_svg = normalize_zero(-major_axis_angle.value());
                    let transform_attr = if rot_svg.abs() > 1e-6 {
                        format!(r##" transform="rotate({rot_svg:.2} {cx:.2} {cy:.2})""##)
                    } else {
                        String::new()
                    };
                    let _ = writeln!(
                        svg,
                        r##"    <ellipse cx="{cx:.2}" cy="{cy:.2}" rx="{rx:.2}" ry="{ry:.2}"{transform_attr} {fill_attr} {attrs}/>"##
                    );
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

    #[test]
    fn render_scene_handles_ellipses_explicit_bounds_and_inset() {
        let mut scene = Scene::new(
            "Inset + Ellipses",
            "two-panel layout",
            vec![
                SceneLayer {
                    name: "series".into(),
                    legend_label: Some("Primary".into()),
                    style: LayerStyle::solid(0),
                    shapes: vec![Shape::Polygon {
                        points: vec![
                            Point::new(Mm::from_const(-230.0), Mm::from_const(700.0)),
                            Point::new(Mm::from_const(-200.0), Mm::from_const(705.0)),
                            Point::new(Mm::from_const(-210.0), Mm::from_const(745.0)),
                        ],
                        role: StyleRole::PrimaryOutline,
                    }],
                    labels: Vec::new(),
                },
                SceneLayer {
                    name: "arc".into(),
                    legend_label: Some("Arc Note".into()),
                    style: LayerStyle::neutral(),
                    shapes: vec![Shape::Arc {
                        center: Point::origin(),
                        radius: Mm::from_const(750.0),
                        start_angle: Deg::from_const(100.0),
                        sweep_angle: Deg::from_const(12.0),
                        role: StyleRole::Reference,
                    }],
                    labels: Vec::new(),
                },
                SceneLayer {
                    name: "uncertainty".into(),
                    legend_label: Some("Uncertainty".into()),
                    style: LayerStyle::neutral(),
                    shapes: vec![Shape::Ellipse {
                        center: Point::new(Mm::from_const(-210.0), Mm::from_const(720.0)),
                        semi_major: Mm::from_const(4.0),
                        semi_minor: Mm::from_const(2.5),
                        major_axis_angle: Deg::ZERO,
                        role: StyleRole::Uncertainty,
                    }],
                    labels: Vec::new(),
                },
                SceneLayer {
                    name: "grip".into(),
                    legend_label: Some("Grip Region".into()),
                    style: LayerStyle::neutral(),
                    shapes: vec![
                        Shape::Ellipse {
                            center: Point::new(Mm::from_const(450.0), Mm::from_const(740.0)),
                            semi_major: Mm::from_const(15.0),
                            semi_minor: Mm::from_const(10.0),
                            major_axis_angle: Deg::from_const(24.0),
                            role: StyleRole::Region,
                        },
                        Shape::Marker {
                            point: Point::new(Mm::from_const(450.0), Mm::from_const(740.0)),
                            label: None,
                            role: StyleRole::Landmark,
                        },
                    ],
                    labels: Vec::new(),
                },
            ],
        );
        scene.view_bounds = Some(
            bikegeo_core::WorldBounds::new(
                Point::new(Mm::from_const(-500.0), Mm::from_const(-50.0)),
                Point::new(Mm::from_const(700.0), Mm::from_const(850.0)),
            )
            .unwrap(),
        );
        scene.inset = Some(SceneInset {
            title: "Zoomed Detail".into(),
            bounds: bikegeo_core::WorldBounds::new(
                Point::new(Mm::from_const(-250.0), Mm::from_const(690.0)),
                Point::new(Mm::from_const(-170.0), Mm::from_const(750.0)),
            )
            .unwrap(),
            labels: vec![SceneLabel {
                point: Point::new(Mm::from_const(-210.0), Mm::from_const(720.0)),
                text: "460mm (73.33°)".into(),
                role: StyleRole::Landmark,
            }],
        });

        let (svg, report) = render_scene_with_layout(&scene);
        assert!(svg.starts_with("<svg "));
        assert!(svg.trim_end().ends_with("</svg>"));
        assert!(!svg.contains("NaN"));
        assert!(!svg.contains("inf"));
        assert!(svg.contains("<ellipse "));
        assert!(svg.contains("rotate(-24.00 "));
        assert!(svg.contains("Zoomed Detail"));
        assert!(svg.contains("460mm (73.33°)"));
        assert!(svg.contains("Arc Note"));
        assert!(svg.contains("Uncertainty"));
        assert!(svg.contains("Grip Region"));
        assert!(svg.contains(r#"rx="7" ry="4" fill="none""#));
        assert!(svg.contains(r#"rx="7" ry="4" fill="#));
        assert_eq!(report.overlap_count, 0);
        assert_eq!(report.leader_box_overlaps, 0);
        assert_ne!(report.tier, LayoutTier::DegradedBackstop);
    }

    #[test]
    fn render_scene_with_inset_mixed_tier_key_omits_direct_labels_and_has_no_question_marks() {
        let mut labels = Vec::new();
        for i in 0..8 {
            labels.push(SceneLabel {
                point: Point::new(
                    Mm::from_const(-210.0 + (i as f64) * 1.0),
                    Mm::from_const(720.0),
                ),
                text: format!("Crowded inset landmark component description {i:02}"),
                role: StyleRole::Landmark,
            });
        }
        let mut scene = Scene::new(
            "Mixed Tier Inset",
            "main DirectNearby, inset LetterBadges",
            vec![SceneLayer {
                name: "main_pt".into(),
                legend_label: None,
                style: LayerStyle::neutral(),
                shapes: vec![Shape::Marker {
                    point: Point::new(Mm::from_const(450.0), Mm::from_const(200.0)),
                    label: Some("Main Only".into()),
                    role: StyleRole::Landmark,
                }],
                labels: Vec::new(),
            }],
        );
        scene.view_bounds = Some(
            bikegeo_core::WorldBounds::new(
                Point::new(Mm::from_const(-400.0), Mm::from_const(-50.0)),
                Point::new(Mm::from_const(600.0), Mm::from_const(850.0)),
            )
            .unwrap(),
        );
        scene.inset = Some(SceneInset {
            title: "Zoom".into(),
            bounds: bikegeo_core::WorldBounds::new(
                Point::new(Mm::from_const(-230.0), Mm::from_const(700.0)),
                Point::new(Mm::from_const(-180.0), Mm::from_const(740.0)),
            )
            .unwrap(),
            labels,
        });

        let (svg, report) = render_scene_with_layout(&scene);
        assert_eq!(report.tier, LayoutTier::LetterBadges);
        assert_eq!(report.overlap_count, 0);
        assert_eq!(report.leader_box_overlaps, 0);
        assert!(!svg.contains(">?<"), "unexpected ? badge in key:\n{svg}");
        let key_section = svg.split(">Key<").nth(1).expect("expected Key section");
        assert!(!key_section.contains("Main Only"));
        assert!(key_section.contains("Crowded inset landmark component description 00"));
    }

    #[test]
    fn render_scene_with_inset_both_badged_assigns_unique_badge_letters() {
        let mut main_labels = Vec::new();
        for i in 0..8 {
            main_labels.push(SceneLabel {
                point: Point::new(
                    Mm::from_const(490.0),
                    Mm::from_const(200.0 + (i as f64) * 20.0),
                ),
                text: format!("upper_headset_and_steerer_clamp_very_long_component_name_{i:02}"),
                role: StyleRole::Landmark,
            });
        }
        let mut inset_labels = Vec::new();
        for i in 0..8 {
            inset_labels.push(SceneLabel {
                point: Point::new(
                    Mm::from_const(-210.0 + (i as f64) * 1.0),
                    Mm::from_const(720.0),
                ),
                text: format!("Inset crowded landmark component description {i:02}"),
                role: StyleRole::Landmark,
            });
        }
        let mut scene = Scene::new(
            "Both Badged",
            "two badged panels",
            vec![SceneLayer {
                name: "main".into(),
                legend_label: None,
                style: LayerStyle::neutral(),
                shapes: vec![Shape::Polygon {
                    points: vec![
                        Point::new(Mm::from_const(-350.0), Mm::from_const(0.0)),
                        Point::new(Mm::from_const(450.0), Mm::from_const(0.0)),
                        Point::new(Mm::from_const(450.0), Mm::from_const(600.0)),
                        Point::new(Mm::from_const(-350.0), Mm::from_const(600.0)),
                    ],
                    role: StyleRole::Region,
                }],
                labels: main_labels,
            }],
        );
        scene.view_bounds = Some(
            bikegeo_core::WorldBounds::new(
                Point::new(Mm::from_const(-400.0), Mm::from_const(-50.0)),
                Point::new(Mm::from_const(600.0), Mm::from_const(850.0)),
            )
            .unwrap(),
        );
        scene.inset = Some(SceneInset {
            title: "Zoom".into(),
            bounds: bikegeo_core::WorldBounds::new(
                Point::new(Mm::from_const(-230.0), Mm::from_const(700.0)),
                Point::new(Mm::from_const(-180.0), Mm::from_const(740.0)),
            )
            .unwrap(),
            labels: inset_labels,
        });

        let (svg, report) = render_scene_with_layout(&scene);
        assert_eq!(report.tier, LayoutTier::LetterBadges);
        assert_eq!(report.overlap_count, 0);
        assert_eq!(report.leader_box_overlaps, 0);
        assert!(!svg.contains(">?<"));
        // Letters A..P (8 main + 8 inset = 16 unique badges) must appear in the Key without duplicates.
        let key_section = svg.split(">Key<").nth(1).expect("expected Key section");
        for letter in 'A'..='P' {
            let needle = format!(">{letter}</text>");
            assert_eq!(
                key_section.matches(&needle).count(),
                1,
                "expected badge {letter} exactly once in Key"
            );
        }
        // Inset SVG badges in the drawing must use I..P (re-numbered after main's A..H).
        let inset_section = svg
            .split(r#"clip-path="url(#inset-clip)""#)
            .nth(1)
            .expect("expected inset clip group")
            .split("</g>")
            .next()
            .unwrap();
        assert!(inset_section.contains(">I</text>"));
        assert!(!inset_section.contains(">A</text>"));
    }

    #[test]
    fn render_scene_with_inset_culls_offscreen_shapes() {
        let mut scene = Scene::new(
            "Cull Test",
            "inset culls far geometry",
            vec![
                SceneLayer {
                    name: "far".into(),
                    legend_label: None,
                    style: LayerStyle::solid(0),
                    shapes: vec![
                        Shape::Segment {
                            start: Point::new(Mm::from_const(400.0), Mm::from_const(100.0)),
                            end: Point::new(Mm::from_const(450.0), Mm::from_const(150.0)),
                            role: StyleRole::PrimaryOutline,
                        },
                        Shape::Ellipse {
                            center: Point::new(Mm::from_const(450.0), Mm::from_const(740.0)),
                            semi_major: Mm::from_const(15.0),
                            semi_minor: Mm::from_const(10.0),
                            major_axis_angle: Deg::ZERO,
                            role: StyleRole::Region,
                        },
                    ],
                    labels: Vec::new(),
                },
                SceneLayer {
                    name: "near".into(),
                    legend_label: None,
                    style: LayerStyle::solid(1),
                    shapes: vec![Shape::Polygon {
                        points: vec![
                            Point::new(Mm::from_const(-220.0), Mm::from_const(710.0)),
                            Point::new(Mm::from_const(-200.0), Mm::from_const(710.0)),
                            Point::new(Mm::from_const(-210.0), Mm::from_const(730.0)),
                        ],
                        role: StyleRole::PrimaryOutline,
                    }],
                    labels: Vec::new(),
                },
            ],
        );
        scene.inset = Some(SceneInset {
            title: "Zoom".into(),
            bounds: bikegeo_core::WorldBounds::new(
                Point::new(Mm::from_const(-240.0), Mm::from_const(690.0)),
                Point::new(Mm::from_const(-180.0), Mm::from_const(750.0)),
            )
            .unwrap(),
            labels: Vec::new(),
        });

        let (svg, _) = render_scene_with_layout(&scene);
        let inset_section = svg
            .split(r#"clip-path="url(#inset-clip)""#)
            .nth(1)
            .unwrap()
            .split("</g>")
            .next()
            .unwrap();
        assert!(inset_section.contains("<polygon "));
        assert!(!inset_section.contains("<ellipse "));
        assert!(!inset_section.contains("stroke=\"#004488\""));
    }
}
