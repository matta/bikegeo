//! Generic 2D world-space [`Scene`] SVG renderer with automated label placement.

use bikegeo_core::{LayerStyle, Mm, Point, Scene, SceneInset, SceneLayer, Shape, StyleRole, World};

use crate::box_layout::{
    ColumnLegendLayout, DEFAULT_CANVAS_MARGIN, Edges, FlowLegendLayout, HeaderSpec,
    INSET_TITLE_CLEARANCE, InsetLayoutSpec, LegendEntry, LegendSwatch, PANEL_LABEL_INSET,
    PanelLayout, SinglePanelSpec, draw_header, draw_legend_column, draw_legend_flow, inset_rect,
    layout_legend_column, layout_legend_flow, layout_panel_with_optional_key,
};
use crate::colors::{self, palette_color};
use crate::common::{
    AxisRange, DataBounds, LayoutReport, Viewport, draw_badge_key, draw_grid_lines,
    draw_placed_annotations, draw_world_axis_ticks, grid_ticks, nice_step, normalize_zero,
};
use crate::drawable::{Drawable, draw_primitives, obstacles_from_drawables};
use crate::label_layout::{
    Annotation, FillMode, LayoutResult, LayoutTier, PxPoint, PxRect, Tier1Content, layout_labels,
    layout_labels_with_badge_offset,
};
use crate::style::{self, StrokeStyle, StyleContext, region_fill_opacity, resolve_stroke};
use crate::svg_writer::{Fill, PxSize, SvgWriter, TextAnchor};

const SCENE_PANEL_SPEC: SinglePanelSpec =
    SinglePanelSpec::standard(1060.0, 56.0, 74.0, 516.0, 258.0);

const INSET_SPEC: InsetLayoutSpec = InsetLayoutSpec {
    base_width: 1160.0,
    key_canvas_width: 1400.0,
    min_height: 700.0,
    main_rect: PxRect {
        left: 52.0,
        top: 74.0,
        right: 664.0,
        bottom: 634.0,
    },
    inset_rect: PxRect {
        left: 704.0,
        top: 74.0,
        right: 1124.0,
        bottom: 430.0,
    },
    legend_top_y: 446.0,
    legend_min_height: 188.0,
    key_right_margin: 16.0,
};

const SCENE_MIN_HEIGHT: f64 = 700.0;
const MIN_WORLD_SPAN_MM: f64 = 20.0;
const MIN_WORLD_PAD_MM: f64 = 24.0;
const AUTO_BOUNDS_PAD_FRAC: f64 = 0.08;
const EMPTY_WORLD_EXTENT_MM: f64 = 100.0;
const SCENE_ORIGIN_AXIS_PX: f64 = 28.0;
const SCENE_GRID_DIVISOR: f64 = 6.0;
const INSET_GRID_DIVISOR: f64 = 7.0;
const GRID_MIN_STEP_MM: f64 = 1.0;
const SCENE_LEGEND_TOP_GAP: f64 = 40.0;
const SCENE_LEGEND_ROW_HEIGHT: f64 = 20.0;
const LEGEND_BOTTOM_PAD: f64 = 24.0;
const INSET_TITLE_OFFSET_X: f64 = 10.0;
const INSET_TITLE_OFFSET_Y: f64 = 18.0;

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
            | Shape::Ellipse { center, .. }
            | Shape::Marker { point: center, .. } => return Some(*center),
            Shape::Segment { start, end, .. } => return Some(*start + (*end - *start).scale(0.5)),
            Shape::Polyline { points, .. } if !points.is_empty() => return Some(points[0]),
            _ => {}
        }
    }
    None
}

fn shape_intersects_bounds(shape: &Shape<World>, bounds: DataBounds) -> bool {
    let shape_bounds = match shape {
        Shape::Segment { start, end, .. } => DataBounds::from_extents(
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
            DataBounds::from_extents(lx, hx, ly, hy)
        }
        Shape::Circle { center, radius, .. } | Shape::Arc { center, radius, .. } => {
            let cx = center.x().value();
            let cy = center.y().value();
            let r = radius.value().abs();
            DataBounds::from_extents(cx - r, cx + r, cy - r, cy + r)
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
            DataBounds::from_extents(cx - half_w, cx + half_w, cy - half_h, cy + half_h)
        }
        Shape::Marker { point, .. } => {
            let x = point.x().value();
            let y = point.y().value();
            DataBounds::from_extents(x, x, y, y)
        }
    };
    shape_bounds.overlaps(bounds)
}

fn scene_world_bounds(scene: &Scene) -> DataBounds {
    match scene.view_bounds {
        Some(bounds) => DataBounds::from_extents(
            bounds.min().x().value(),
            bounds.max().x().value(),
            bounds.min().y().value(),
            bounds.max().y().value(),
        ),
        None => match scene.bounds() {
            Some((min_pt, max_pt)) => {
                let raw = DataBounds::from_extents(
                    min_pt.x().value(),
                    max_pt.x().value(),
                    min_pt.y().value(),
                    max_pt.y().value(),
                );
                let half_span = raw
                    .x
                    .half_span()
                    .max(raw.y.half_span())
                    .max(MIN_WORLD_SPAN_MM / 2.0);
                raw.padded((half_span * (2.0 * AUTO_BOUNDS_PAD_FRAC)).max(MIN_WORLD_PAD_MM))
            }
            None => DataBounds::from_extents(
                -EMPTY_WORLD_EXTENT_MM,
                EMPTY_WORLD_EXTENT_MM,
                -EMPTY_WORLD_EXTENT_MM,
                EMPTY_WORLD_EXTENT_MM,
            ),
        },
    }
}

fn project_scene_drawables(
    scene: &Scene,
    vp: &Viewport,
    cull_bounds: Option<DataBounds>,
) -> Vec<Drawable> {
    let mut drawables = Vec::new();
    if vp.visible_bounds().contains(0.0, 0.0) {
        drawables.push(Drawable::OriginAxes {
            origin: vp.px_xy(0.0, 0.0),
            length_px: SCENE_ORIGIN_AXIS_PX,
            labeled: false,
        });
    }

    for layer in &scene.layers {
        for shape in &layer.shapes {
            if let Some(cull) = cull_bounds
                && !shape_intersects_bounds(shape, cull)
            {
                continue;
            }
            match shape {
                Shape::Segment { start, end, role } => {
                    drawables.push(Drawable::Line {
                        a: vp.px_world(*start),
                        b: vp.px_world(*end),
                        stroke: resolve_stroke(*role, layer.style, StyleContext::Scene),
                        round_cap: true,
                        obstacle: true,
                    });
                }
                Shape::Polyline { points, role } if points.len() >= 2 => {
                    drawables.push(Drawable::Polyline {
                        points: points.iter().map(|&p| vp.px_world(p)).collect(),
                        stroke: resolve_stroke(*role, layer.style, StyleContext::Scene),
                        rounded: true,
                        obstacle: true,
                    });
                }
                Shape::Polygon { points, role } if points.len() >= 3 => {
                    let st = resolve_stroke(*role, layer.style, StyleContext::Scene);
                    let fill_opacity = region_fill_opacity(*role, layer.style, StyleContext::Scene);
                    drawables.push(Drawable::Polygon {
                        points: points.iter().map(|&p| vp.px_world(p)).collect(),
                        fill: Fill::new(st.color, fill_opacity),
                        stroke: Some(st),
                        round_join: true,
                        obstacle: true,
                    });
                }
                Shape::Circle {
                    center,
                    radius,
                    role,
                } => {
                    drawables.push(Drawable::Circle {
                        center: vp.px_world(*center),
                        radius: radius.value().abs() * vp.scale(),
                        fill: None,
                        stroke: Some(resolve_stroke(*role, layer.style, StyleContext::Scene)),
                        obstacle_fill: Some(FillMode::Hollow),
                    });
                }
                Shape::Arc {
                    center,
                    radius,
                    start_angle,
                    sweep_angle,
                    role,
                } => {
                    drawables.push(Drawable::Arc {
                        center: vp.px_world(*center),
                        radius: radius.value().abs() * vp.scale(),
                        start_deg: start_angle.value(),
                        sweep_deg: sweep_angle.value(),
                        stroke: resolve_stroke(*role, layer.style, StyleContext::Scene),
                    });
                }
                Shape::Ellipse {
                    center,
                    semi_major,
                    semi_minor,
                    major_axis_angle,
                    role,
                } => {
                    let st = resolve_stroke(*role, layer.style, StyleContext::Scene);
                    let fill = (*role == StyleRole::Region).then_some(Fill::new(
                        st.color,
                        region_fill_opacity(*role, layer.style, StyleContext::Scene),
                    ));
                    drawables.push(Drawable::Ellipse {
                        center: vp.px_world(*center),
                        rx: semi_major.value().abs() * vp.scale(),
                        ry: semi_minor.value().abs() * vp.scale(),
                        major_axis_deg: major_axis_angle.value(),
                        fill,
                        stroke: st,
                        obstacle_fill: if *role == StyleRole::Region {
                            FillMode::Filled
                        } else {
                            FillMode::Hollow
                        },
                    });
                }
                Shape::Marker { point, role, .. } => {
                    let st = resolve_stroke(*role, layer.style, StyleContext::Scene);
                    let (radius, fill, stroke) = match role {
                        StyleRole::Joint => (
                            style::MARKER_RADIUS_JOINT,
                            Some(Fill::solid(colors::CANVAS_BG)),
                            Some(
                                StrokeStyle::solid(st.color, style::STROKE_JOINT)
                                    .with_opacity(st.opacity),
                            ),
                        ),
                        StyleRole::Landmark | StyleRole::Highlight => (
                            style::MARKER_RADIUS_LANDMARK,
                            Some(Fill::new(st.color, st.opacity)),
                            Some(StrokeStyle::solid(
                                colors::CANVAS_BG,
                                style::STROKE_WORLD_AXES,
                            )),
                        ),
                        _ => (
                            style::MARKER_RADIUS_SMALL,
                            Some(Fill::new(st.color, st.opacity)),
                            None,
                        ),
                    };
                    drawables.push(Drawable::Circle {
                        center: vp.px_world(*point),
                        radius,
                        fill,
                        stroke,
                        obstacle_fill: Some(FillMode::Filled),
                    });
                }
                Shape::Polyline { .. } | Shape::Polygon { .. } => {}
            }
        }
    }
    drawables
}

fn scene_annotations(
    scene: &Scene,
    vp: &Viewport,
    promote_legend_layers: bool,
    cull_bounds: Option<DataBounds>,
) -> Vec<Annotation> {
    let drawing_center = scene.bounds().map(|(min_pt, max_pt)| {
        let cx = AxisRange::new(min_pt.x().value(), max_pt.x().value()).center();
        let cy = AxisRange::new(min_pt.y().value(), max_pt.y().value()).center();
        vp.px_xy(cx, cy)
    });
    let in_bounds = |pt: Point<World>| {
        cull_bounds.is_none_or(|cull| cull.contains(pt.x().value(), pt.y().value()))
    };

    let mut annotations = Vec::new();
    for layer in &scene.layers {
        if promote_legend_layers
            && let Some(legend) = &layer.legend_label
            && let Some(world_anchor) = representative_world_anchor(&layer.shapes)
            && in_bounds(world_anchor)
        {
            let color = layer
                .style
                .series_index
                .map(palette_color)
                .unwrap_or(colors::INK_PRIMARY);
            annotations.push(Annotation {
                anchor: vp.px_world(world_anchor),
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
                && in_bounds(*point)
            {
                let st = resolve_stroke(*role, layer.style, StyleContext::Scene);
                let detail = Some(format!(
                    "({:.1}, {:.1}) mm",
                    normalize_zero(point.x().value()),
                    normalize_zero(point.y().value())
                ));
                annotations.push(Annotation {
                    anchor: vp.px_world(*point),
                    title: text.clone(),
                    detail,
                    color: st.color,
                    outward_hint: drawing_center,
                });
            }
        }
        for label in &layer.labels {
            if !in_bounds(label.point) {
                continue;
            }
            let st = resolve_stroke(label.role, layer.style, StyleContext::Scene);
            let detail = Some(format!(
                "({:.1}, {:.1}) mm",
                normalize_zero(label.point.x().value()),
                normalize_zero(label.point.y().value())
            ));
            annotations.push(Annotation {
                anchor: vp.px_world(label.point),
                title: label.text.clone(),
                detail,
                color: st.color,
                outward_hint: drawing_center,
            });
        }
    }
    annotations
}

fn layer_legend_swatch(layer: &SceneLayer) -> LegendSwatch {
    if let Some(Shape::Polygon { role, .. }) = layer
        .shapes
        .iter()
        .find(|s| matches!(s, Shape::Polygon { .. }))
    {
        let st = resolve_stroke(*role, layer.style, StyleContext::Scene);
        return LegendSwatch::Box {
            fill: Fill::new(
                st.color,
                (style::FILL_SWATCH * st.opacity)
                    .clamp(style::FILL_SWATCH_MIN, style::FILL_SWATCH_MAX),
            ),
            stroke: Some(StrokeStyle {
                width: st.width.min(style::STROKE_JOINT),
                ..st
            }),
        };
    }
    if let Some(Shape::Ellipse { role, .. }) = layer
        .shapes
        .iter()
        .find(|s| matches!(s, Shape::Ellipse { .. }))
    {
        let st = resolve_stroke(*role, layer.style, StyleContext::Scene);
        let center_dot = layer.shapes.iter().find_map(|s| match s {
            Shape::Marker { role: m_role, .. } => {
                Some(resolve_stroke(*m_role, layer.style, StyleContext::Scene).color)
            }
            _ => None,
        });
        return LegendSwatch::Ellipse {
            stroke: StrokeStyle {
                width: st.width.min(style::STROKE_REGION),
                ..st
            },
            fill_opacity: (*role == StyleRole::Region).then_some(
                (style::FILL_SUBTLE * st.opacity)
                    .clamp(style::FILL_ELLIPSE_SWATCH_MIN, style::FILL_SUBTLE_MAX),
            ),
            center_dot,
        };
    }
    if let Some(role) = layer.shapes.iter().find_map(|s| match s {
        Shape::Arc { role, .. } | Shape::Segment { role, .. } | Shape::Polyline { role, .. } => {
            Some(*role)
        }
        _ => None,
    }) {
        let st = resolve_stroke(role, layer.style, StyleContext::Scene);
        return LegendSwatch::Line(StrokeStyle {
            width: st.width.max(style::STROKE_REGION),
            ..st
        });
    }
    if let Some(Shape::Circle { role, .. }) = layer
        .shapes
        .iter()
        .find(|s| matches!(s, Shape::Circle { .. }))
    {
        let st = resolve_stroke(*role, layer.style, StyleContext::Scene);
        return LegendSwatch::Circle(StrokeStyle {
            width: st.width.min(style::STROKE_JOINT),
            ..st
        });
    }
    if let Some(Shape::Marker { role, .. }) = layer
        .shapes
        .iter()
        .find(|s| matches!(s, Shape::Marker { .. }))
    {
        let st = resolve_stroke(*role, layer.style, StyleContext::Scene);
        return LegendSwatch::Dot(Fill::new(st.color, st.opacity));
    }
    let color = layer
        .style
        .series_index
        .map(palette_color)
        .unwrap_or(colors::INK_PRIMARY);
    LegendSwatch::Line(
        StrokeStyle::solid(color, style::STROKE_PRIMARY).with_opacity(layer.style.opacity()),
    )
}

fn scene_legend_entries(scene: &Scene) -> Vec<LegendEntry> {
    scene
        .layers
        .iter()
        .filter_map(|layer| {
            layer.legend_label.as_ref().map(|label| LegendEntry {
                label: label.clone(),
                swatch: layer_legend_swatch(layer),
            })
        })
        .collect()
}

struct SingleScenePlan<'a> {
    scene: &'a Scene,
    size: PxSize,
    panel: PanelLayout<Viewport>,
    x_ticks: Vec<f64>,
    y_ticks: Vec<f64>,
    legend: Option<FlowLegendLayout>,
    report: LayoutReport,
}

struct InsetScenePlan<'a> {
    scene: &'a Scene,
    inset: &'a SceneInset,
    size: PxSize,
    main_vp: Viewport,
    main_drawables: Vec<Drawable>,
    main_layout: LayoutResult,
    main_x_ticks: Vec<f64>,
    main_y_ticks: Vec<f64>,
    inset_vp: Viewport,
    inset_drawables: Vec<Drawable>,
    inset_layout: LayoutResult,
    inset_x_ticks: Vec<f64>,
    inset_y_ticks: Vec<f64>,
    legend: ColumnLegendLayout,
    key_layout: Option<LayoutResult>,
    report: LayoutReport,
}

enum ScenePlan<'a> {
    Single(Box<SingleScenePlan<'a>>),
    Inset(Box<InsetScenePlan<'a>>),
}

impl ScenePlan<'_> {
    fn report(&self) -> LayoutReport {
        match self {
            Self::Single(p) => p.report,
            Self::Inset(p) => p.report,
        }
    }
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
    let plan = plan_scene(scene);
    (emit_scene(&plan), plan.report())
}

fn plan_scene(scene: &Scene) -> ScenePlan<'_> {
    if let Some(inset) = &scene.inset {
        return ScenePlan::Inset(Box::new(plan_scene_with_inset(scene, inset)));
    }

    let legend_entries = scene_legend_entries(scene);
    let promote_legend_layers = legend_entries.len() > colors::PALETTE.len();
    let world_bounds = scene_world_bounds(scene);

    let panel =
        layout_panel_with_optional_key(&SCENE_PANEL_SPEC, Tier1Content::TitleOnly, |rect| {
            let vp = Viewport::isotropic(rect, world_bounds);
            let cull = scene.view_bounds.map(|_| vp.cull_bounds());
            let drawables = project_scene_drawables(scene, &vp, cull);
            let annotations = scene_annotations(scene, &vp, promote_legend_layers, cull);
            (vp, drawables, annotations)
        });

    let legend = if promote_legend_layers {
        None
    } else {
        Some(layout_legend_flow(
            PxPoint::new(
                SCENE_PANEL_SPEC.left_gutter,
                panel.plot_rect.bottom + SCENE_LEGEND_TOP_GAP,
            ),
            SCENE_PANEL_SPEC.canvas_width - DEFAULT_CANVAS_MARGIN,
            SCENE_LEGEND_ROW_HEIGHT,
            LEGEND_BOTTOM_PAD,
            legend_entries,
        ))
    };
    let height = legend
        .as_ref()
        .map_or(SCENE_MIN_HEIGHT, |l| SCENE_MIN_HEIGHT.max(l.bottom_y));

    let vis = panel.viewport.visible_bounds();
    let grid_step = nice_step(
        vis.x.half_span().max(vis.y.half_span()) * (2.0 / SCENE_GRID_DIVISOR),
        GRID_MIN_STEP_MM,
    );
    let x_ticks = grid_ticks(vis.x, grid_step);
    let y_ticks = grid_ticks(vis.y, grid_step);
    let report = LayoutReport::from_layout(&panel.label_layout);

    ScenePlan::Single(Box::new(SingleScenePlan {
        scene,
        size: PxSize::new(SCENE_PANEL_SPEC.canvas_width, height),
        panel,
        x_ticks,
        y_ticks,
        legend,
        report,
    }))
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

fn world_panel_ticks(vp: &Viewport, divisor: f64) -> (Vec<f64>, Vec<f64>) {
    let vis = vp.visible_bounds();
    let step = nice_step(
        vis.x.half_span().max(vis.y.half_span()) * (2.0 / divisor),
        GRID_MIN_STEP_MM,
    );
    (grid_ticks(vis.x, step), grid_ticks(vis.y, step))
}

fn plan_scene_with_inset<'a>(scene: &'a Scene, inset: &'a SceneInset) -> InsetScenePlan<'a> {
    let world_bounds = scene_world_bounds(scene);
    let main_vp = Viewport::isotropic(INSET_SPEC.main_rect, world_bounds);
    let main_bounds = inset_rect(INSET_SPEC.main_rect, Edges::uniform(PANEL_LABEL_INSET));
    let main_cull = scene.view_bounds.map(|_| main_vp.cull_bounds());
    let main_drawables = project_scene_drawables(scene, &main_vp, main_cull);
    let main_obstacles = obstacles_from_drawables(&main_drawables);
    let main_annotations = scene_annotations(scene, &main_vp, false, main_cull);
    let main_layout = layout_labels(main_bounds, &main_obstacles, &main_annotations);

    let imin_pt = inset.bounds.min();
    let imax_pt = inset.bounds.max();
    let inset_world_bounds = DataBounds::from_extents(
        imin_pt.x().value(),
        imax_pt.x().value(),
        imin_pt.y().value(),
        imax_pt.y().value(),
    );
    let inset_vp = Viewport::isotropic(INSET_SPEC.inset_rect, inset_world_bounds);
    let inset_bounds = inset_rect(
        INSET_SPEC.inset_rect,
        Edges::new(
            INSET_TITLE_CLEARANCE,
            PANEL_LABEL_INSET,
            PANEL_LABEL_INSET,
            PANEL_LABEL_INSET,
        ),
    );
    let inset_center = INSET_SPEC.inset_rect.center();
    let inset_cull = inset_vp.cull_bounds();
    let inset_drawables = project_scene_drawables(scene, &inset_vp, Some(inset_cull));
    let inset_obstacles = obstacles_from_drawables(&inset_drawables);
    let inset_annotations: Vec<Annotation> = inset
        .labels
        .iter()
        .filter(|label| inset_cull.contains(label.point.x().value(), label.point.y().value()))
        .map(|label| {
            let st = resolve_stroke(label.role, LayerStyle::neutral(), StyleContext::Scene);
            Annotation {
                anchor: inset_vp.px_world(label.point),
                title: label.text.clone(),
                detail: None,
                color: st.color,
                outward_hint: Some(inset_center),
            }
        })
        .collect();
    let main_badge_count = main_layout
        .placed
        .iter()
        .filter(|item| item.badge.is_some())
        .count();
    let inset_layout = layout_labels_with_badge_offset(
        inset_bounds,
        &inset_obstacles,
        &inset_annotations,
        Tier1Content::TitleOnly,
        main_badge_count,
    );

    let main_has_badges = matches!(
        main_layout.tier,
        LayoutTier::LetterBadges | LayoutTier::DegradedBackstop
    );
    let inset_has_badges = matches!(
        inset_layout.tier,
        LayoutTier::LetterBadges | LayoutTier::DegradedBackstop
    );
    let has_badges = main_has_badges || inset_has_badges;
    let width = if has_badges {
        INSET_SPEC.key_canvas_width
    } else {
        INSET_SPEC.base_width
    };

    let legend = layout_legend_column(
        PxPoint::new(INSET_SPEC.inset_rect.left, INSET_SPEC.legend_top_y),
        INSET_SPEC.inset_rect.width(),
        INSET_SPEC.legend_min_height,
        scene_legend_entries(scene),
    );
    let height = INSET_SPEC
        .min_height
        .max(legend.box_rect.bottom + LEGEND_BOTTOM_PAD);

    let (main_x_ticks, main_y_ticks) = world_panel_ticks(&main_vp, INSET_GRID_DIVISOR);
    let (inset_x_ticks, inset_y_ticks) = world_panel_ticks(&inset_vp, INSET_GRID_DIVISOR);

    let key_layout = has_badges.then(|| {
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
        LayoutResult {
            tier: worst_tier(main_layout.tier, inset_layout.tier),
            placed: combined_placed,
            overlap_count: main_layout.overlap_count + inset_layout.overlap_count,
            leader_box_overlaps: main_layout.leader_box_overlaps + inset_layout.leader_box_overlaps,
            leader_crossings: main_layout.leader_crossings + inset_layout.leader_crossings,
        }
    });

    let report = LayoutReport {
        tier: worst_tier(main_layout.tier, inset_layout.tier),
        annotation_count: main_layout.placed.len() + inset_layout.placed.len(),
        overlap_count: main_layout.overlap_count + inset_layout.overlap_count,
        leader_box_overlaps: main_layout.leader_box_overlaps + inset_layout.leader_box_overlaps,
        leader_crossings: main_layout.leader_crossings + inset_layout.leader_crossings,
    };

    InsetScenePlan {
        scene,
        inset,
        size: PxSize::new(width, height),
        main_vp,
        main_drawables,
        main_layout,
        main_x_ticks,
        main_y_ticks,
        inset_vp,
        inset_drawables,
        inset_layout,
        inset_x_ticks,
        inset_y_ticks,
        legend,
        key_layout,
        report,
    }
}

fn emit_scene(plan: &ScenePlan<'_>) -> String {
    match plan {
        ScenePlan::Single(p) => emit_single_scene(p),
        ScenePlan::Inset(p) => emit_inset_scene(p),
    }
}

fn emit_single_scene(plan: &SingleScenePlan<'_>) -> String {
    let mut w = SvgWriter::new(plan.size);
    draw_header(
        &mut w,
        HeaderSpec::STANDARD,
        &plan.scene.title,
        &plan.scene.subtitle,
    );
    w.defs(|w| w.clip_rect("scene-clip", plan.panel.plot_rect));
    w.rect(
        plan.panel.plot_rect,
        Some(Fill::solid(colors::PLOT_BG)),
        Some(StrokeStyle::solid(colors::BORDER, style::STROKE_HAIRLINE)),
        None,
    );

    w.clipped_group("scene-clip", |w| {
        draw_grid_lines(w, &plan.panel.viewport, &plan.x_ticks, &plan.y_ticks);
        draw_primitives(w, &plan.panel.drawables);
        if plan.scene.layers.is_empty() {
            w.text(
                plan.panel.plot_rect.center(),
                "(empty scene)",
                style::EMPTY_NOTE,
                colors::INK_MUTED,
                TextAnchor::Middle,
            );
        }
        draw_placed_annotations(w, &plan.panel.label_layout, Tier1Content::TitleOnly);
    });

    if let Some((divider_x, key_rect)) = plan.panel.key_column {
        draw_badge_key(&mut w, divider_x, key_rect, &plan.panel.label_layout);
    }

    draw_world_axis_ticks(&mut w, &plan.panel.viewport, &plan.x_ticks, &plan.y_ticks);
    if let Some(ref flow) = plan.legend {
        draw_legend_flow(&mut w, flow);
    }
    w.finish()
}

fn emit_inset_scene(plan: &InsetScenePlan<'_>) -> String {
    let mut w = SvgWriter::new(plan.size);
    draw_header(
        &mut w,
        HeaderSpec::STANDARD,
        &plan.scene.title,
        &plan.scene.subtitle,
    );
    w.defs(|w| {
        w.clip_rect("scene-clip", INSET_SPEC.main_rect);
        w.clip_rect("inset-clip", INSET_SPEC.inset_rect);
    });
    let border = StrokeStyle::solid(colors::BORDER, style::STROKE_HAIRLINE);
    w.rect(
        INSET_SPEC.main_rect,
        Some(Fill::solid(colors::PLOT_BG)),
        Some(border),
        None,
    );
    w.rect(
        INSET_SPEC.inset_rect,
        Some(Fill::solid(colors::PLOT_BG)),
        Some(border),
        None,
    );

    w.clipped_group("scene-clip", |w| {
        draw_grid_lines(w, &plan.main_vp, &plan.main_x_ticks, &plan.main_y_ticks);
        draw_primitives(w, &plan.main_drawables);
        draw_placed_annotations(w, &plan.main_layout, Tier1Content::TitleOnly);
    });
    draw_world_axis_ticks(
        &mut w,
        &plan.main_vp,
        &plan.main_x_ticks,
        &plan.main_y_ticks,
    );

    w.clipped_group("inset-clip", |w| {
        draw_grid_lines(w, &plan.inset_vp, &plan.inset_x_ticks, &plan.inset_y_ticks);
        draw_primitives(w, &plan.inset_drawables);
        draw_placed_annotations(w, &plan.inset_layout, Tier1Content::TitleOnly);
    });
    w.text(
        PxPoint::new(
            INSET_SPEC.inset_rect.left + INSET_TITLE_OFFSET_X,
            INSET_SPEC.inset_rect.top + INSET_TITLE_OFFSET_Y,
        ),
        &plan.inset.title,
        style::PANEL_TITLE,
        colors::INK_LABEL,
        TextAnchor::Start,
    );

    draw_legend_column(&mut w, &plan.legend);

    if let Some(ref key_layout) = plan.key_layout {
        let (divider_x, key_rect) = INSET_SPEC.key_column();
        draw_badge_key(&mut w, divider_x, key_rect, key_layout);
    }

    w.finish()
}

#[cfg(test)]
mod tests {
    use super::*;
    use bikegeo_core::{Deg, SceneLabel, SceneLayer};

    #[test]
    fn plan_scene_handles_empty_scene_and_all_shape_variants() {
        let empty = Scene::new("Empty", "no layers", Vec::new());
        let ScenePlan::Single(empty_plan) = plan_scene(&empty) else {
            panic!("expected single scene plan");
        };
        assert!(empty_plan.scene.layers.is_empty());
        assert_eq!(empty_plan.report.tier, LayoutTier::Empty);
        let empty_svg = emit_single_scene(&empty_plan);
        assert!(empty_svg.starts_with("<svg "));
        assert!(empty_svg.trim_end().ends_with("</svg>"));
        assert!(empty_svg.contains("(empty scene)"));
        assert!(!empty_svg.contains("NaN"));
        assert!(!empty_svg.contains("inf"));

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

        let ScenePlan::Single(plan) = plan_scene(&scene) else {
            panic!("expected single scene plan");
        };
        assert_eq!(plan.report.tier, LayoutTier::DirectNearby);
        assert_eq!(plan.report.overlap_count, 0);
        assert_eq!(plan.report.annotation_count, 2);

        // Projected drawables preserve all variants and arc sweep directions cleanly.
        assert!(
            plan.panel
                .drawables
                .iter()
                .any(|d| matches!(d, Drawable::OriginAxes { .. }))
        );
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
                .any(|d| matches!(d, Drawable::Polygon { .. }))
        );
        assert!(plan.panel.drawables.iter().any(|d| matches!(
            d,
            Drawable::Arc { sweep_deg, .. } if (*sweep_deg - 220.0).abs() < 1e-6
        )));
        assert!(plan.panel.drawables.iter().any(|d| matches!(
            d,
            Drawable::Arc { sweep_deg, .. } if (*sweep_deg + 60.0).abs() < 1e-6
        )));
        assert!(plan.panel.drawables.iter().any(|d| matches!(
            d,
            Drawable::Arc { sweep_deg, .. } if (*sweep_deg - 360.0).abs() < 1e-6
        )));

        let legend = plan.legend.as_ref().expect("expected bottom legend");
        let legend_labels: Vec<&str> = legend.items.iter().map(|(_, e)| e.label.as_str()).collect();
        assert_eq!(legend_labels, vec!["Ghost Layer", "Solid Layer"]);

        let placed_titles: Vec<&str> = plan
            .panel
            .label_layout
            .placed
            .iter()
            .map(|p| p.title.as_str())
            .collect();
        assert!(placed_titles.contains(&"Pivot"));
        assert!(placed_titles.contains(&"End"));

        let svg = emit_single_scene(&plan);
        assert!(svg.starts_with("<svg "));
        assert!(svg.trim_end().ends_with("</svg>"));
        assert!(!svg.contains("NaN"));
        assert!(!svg.contains("inf"));
    }

    #[test]
    fn plan_scene_terminates_on_extreme_coordinate_magnitudes() {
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
        let plan = plan_scene(&scene);
        let ScenePlan::Single(ref p) = plan else {
            panic!("expected single scene plan");
        };
        assert!(p.size.width.is_finite() && p.size.height.is_finite());
        assert!(p.x_ticks.iter().all(|v| v.is_finite()));
        assert!(p.y_ticks.iter().all(|v| v.is_finite()));
        let svg = emit_scene(&plan);
        assert!(svg.starts_with("<svg "));
        assert!(svg.trim_end().ends_with("</svg>"));
        assert!(!svg.contains("NaN"));
        assert!(!svg.contains("inf"));
    }

    #[test]
    fn plan_scene_handles_ellipses_explicit_bounds_and_inset() {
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

        let ScenePlan::Inset(plan) = plan_scene(&scene) else {
            panic!("expected inset scene plan");
        };
        assert_eq!(plan.inset.title, "Zoomed Detail");
        assert!(plan.main_drawables.iter().any(|d| matches!(
            d,
            Drawable::Ellipse {
                major_axis_deg,
                obstacle_fill: FillMode::Filled,
                ..
            } if (*major_axis_deg - 24.0).abs() < 1e-6
        )));
        assert_eq!(plan.inset_layout.placed.len(), 1);
        assert_eq!(plan.inset_layout.placed[0].title, "460mm (73.33°)");

        let legend_map: Vec<(&str, &LegendSwatch)> = plan
            .legend
            .items
            .iter()
            .map(|(_, entry)| (entry.label.as_str(), &entry.swatch))
            .collect();
        assert!(
            legend_map
                .iter()
                .any(|(l, s)| { *l == "Arc Note" && matches!(s, LegendSwatch::Line(_)) })
        );
        assert!(legend_map.iter().any(|(l, s)| {
            *l == "Uncertainty"
                && matches!(
                    s,
                    LegendSwatch::Ellipse {
                        fill_opacity: None,
                        center_dot: None,
                        ..
                    }
                )
        }));
        assert!(legend_map.iter().any(|(l, s)| {
            *l == "Grip Region"
                && matches!(
                    s,
                    LegendSwatch::Ellipse {
                        fill_opacity: Some(_),
                        center_dot: Some(_),
                        ..
                    }
                )
        }));

        assert_eq!(plan.report.overlap_count, 0);
        assert_eq!(plan.report.leader_box_overlaps, 0);
        assert_ne!(plan.report.tier, LayoutTier::DegradedBackstop);
    }

    #[test]
    fn plan_scene_with_inset_mixed_tier_key_omits_direct_labels_and_has_no_question_marks() {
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

        let ScenePlan::Inset(plan) = plan_scene(&scene) else {
            panic!("expected inset scene plan");
        };
        assert_eq!(plan.main_layout.tier, LayoutTier::DirectNearby);
        assert_eq!(plan.inset_layout.tier, LayoutTier::LetterBadges);
        assert_eq!(plan.report.tier, LayoutTier::LetterBadges);
        assert_eq!(plan.report.overlap_count, 0);
        assert_eq!(plan.report.leader_box_overlaps, 0);

        let key = plan
            .key_layout
            .as_ref()
            .expect("expected combined Key layout");
        assert!(key.placed.iter().all(|item| item.badge.is_some()));
        assert!(!key.placed.iter().any(|item| item.title == "Main Only"));
        assert!(
            key.placed
                .iter()
                .any(|item| item.title == "Crowded inset landmark component description 00")
        );
    }

    #[test]
    fn plan_scene_with_inset_both_badged_assigns_unique_badge_letters() {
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

        let ScenePlan::Inset(plan) = plan_scene(&scene) else {
            panic!("expected inset scene plan");
        };
        assert_eq!(plan.main_layout.tier, LayoutTier::LetterBadges);
        assert_eq!(plan.inset_layout.tier, LayoutTier::LetterBadges);
        assert_eq!(plan.report.overlap_count, 0);
        assert_eq!(plan.report.leader_box_overlaps, 0);

        let main_badges: Vec<&str> = plan
            .main_layout
            .placed
            .iter()
            .map(|item| item.badge.as_deref().expect("main badge"))
            .collect();
        let inset_badges: Vec<&str> = plan
            .inset_layout
            .placed
            .iter()
            .map(|item| item.badge.as_deref().expect("inset badge"))
            .collect();
        let expected_main: Vec<String> = ('A'..='H').map(String::from).collect();
        let expected_inset: Vec<String> = ('I'..='P').map(String::from).collect();
        assert_eq!(main_badges, expected_main);
        assert_eq!(inset_badges, expected_inset);

        let key = plan
            .key_layout
            .as_ref()
            .expect("expected combined Key layout");
        let key_badges: Vec<&str> = key
            .placed
            .iter()
            .map(|item| item.badge.as_deref().expect("key badge"))
            .collect();
        let expected_all: Vec<String> = ('A'..='P').map(String::from).collect();
        assert_eq!(key_badges, expected_all);
    }

    #[test]
    fn plan_scene_with_inset_culls_offscreen_shapes() {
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

        let ScenePlan::Inset(plan) = plan_scene(&scene) else {
            panic!("expected inset scene plan");
        };
        assert!(
            plan.inset_drawables
                .iter()
                .any(|d| matches!(d, Drawable::Polygon { .. }))
        );
        assert!(
            !plan
                .inset_drawables
                .iter()
                .any(|d| matches!(d, Drawable::Ellipse { .. } | Drawable::Line { .. }))
        );
    }

    #[test]
    fn plan_scene_culls_offscreen_annotations_under_explicit_bounds() {
        let mut scene = Scene::new(
            "Zoomed View",
            "offscreen annotation culling",
            vec![SceneLayer {
                name: "points".into(),
                legend_label: None,
                style: LayerStyle::solid(0),
                shapes: vec![
                    Shape::Marker {
                        point: Point::new(Mm::from_const(50.0), Mm::from_const(50.0)),
                        label: Some("in_view".into()),
                        role: StyleRole::Landmark,
                    },
                    Shape::Marker {
                        point: Point::new(Mm::from_const(5000.0), Mm::from_const(5000.0)),
                        label: Some("far_offscreen".into()),
                        role: StyleRole::Landmark,
                    },
                ],
                labels: vec![SceneLabel {
                    point: Point::new(Mm::from_const(-5000.0), Mm::from_const(-5000.0)),
                    text: "far_label".into(),
                    role: StyleRole::Landmark,
                }],
            }],
        );
        scene.view_bounds = Some(
            bikegeo_core::WorldBounds::new(
                Point::new(Mm::from_const(0.0), Mm::from_const(0.0)),
                Point::new(Mm::from_const(100.0), Mm::from_const(100.0)),
            )
            .unwrap(),
        );
        scene.inset = Some(SceneInset {
            title: "Tight Inset".into(),
            bounds: bikegeo_core::WorldBounds::new(
                Point::new(Mm::from_const(40.0), Mm::from_const(40.0)),
                Point::new(Mm::from_const(60.0), Mm::from_const(60.0)),
            )
            .unwrap(),
            labels: vec![
                SceneLabel {
                    point: Point::new(Mm::from_const(50.0), Mm::from_const(50.0)),
                    text: "inset_in".into(),
                    role: StyleRole::Landmark,
                },
                SceneLabel {
                    point: Point::new(Mm::from_const(1000.0), Mm::from_const(1000.0)),
                    text: "inset_offscreen".into(),
                    role: StyleRole::Landmark,
                },
            ],
        });

        let ScenePlan::Inset(plan) = plan_scene(&scene) else {
            panic!("expected inset plan");
        };
        assert_eq!(plan.main_layout.tier, LayoutTier::DirectNearby);
        assert_eq!(plan.main_layout.placed.len(), 1);
        assert_eq!(plan.main_layout.placed[0].title, "in_view");
        assert_eq!(plan.inset_layout.tier, LayoutTier::DirectNearby);
        assert_eq!(plan.inset_layout.placed.len(), 1);
        assert_eq!(plan.inset_layout.placed[0].title, "inset_in");

        let mut single = scene;
        single.inset = None;
        let ScenePlan::Single(single_plan) = plan_scene(&single) else {
            panic!("expected single plan");
        };
        assert_eq!(single_plan.report.tier, LayoutTier::DirectNearby);
        assert_eq!(single_plan.report.annotation_count, 1);
    }

    #[test]
    fn plan_scene_with_inset_sizes_wide_badges_across_z_to_aa_boundary() {
        let mut main_labels = Vec::new();
        for i in 0..24 {
            let col = i % 4;
            let row = i / 4;
            main_labels.push(SceneLabel {
                point: Point::new(
                    Mm::from_const(-250.0 + (col as f64) * 220.0),
                    Mm::from_const(60.0 + (row as f64) * 120.0),
                ),
                text: format!(
                    "very_long_crowded_main_landmark_description_name_for_badge_test_{i:02}"
                ),
                role: StyleRole::Landmark,
            });
        }
        let mut inset_labels = Vec::new();
        for i in 0..4 {
            inset_labels.push(SceneLabel {
                point: Point::new(
                    Mm::from_const(-210.0 + (i as f64) * 1.5),
                    Mm::from_const(720.0),
                ),
                text: format!("Inset crowded landmark component description {i:02}"),
                role: StyleRole::Landmark,
            });
        }
        let mut scene = Scene::new(
            "Wide Inset Badges",
            "crosses Z -> AA",
            vec![SceneLayer {
                name: "main".into(),
                legend_label: None,
                style: LayerStyle::neutral(),
                shapes: Vec::new(),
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

        let ScenePlan::Inset(plan) = plan_scene(&scene) else {
            panic!("expected inset plan");
        };
        assert_eq!(plan.main_layout.tier, LayoutTier::LetterBadges);
        assert_eq!(plan.inset_layout.tier, LayoutTier::LetterBadges);
        assert_eq!(plan.report.overlap_count, 0);
        assert_eq!(plan.report.leader_box_overlaps, 0);

        let inset_badges: Vec<&str> = plan
            .inset_layout
            .placed
            .iter()
            .map(|item| item.badge.as_deref().expect("inset badge"))
            .collect();
        assert_eq!(inset_badges, vec!["Y", "Z", "AA", "AB"]);

        for item in &plan.inset_layout.placed {
            let badge = item.badge.as_deref().unwrap();
            if badge.len() > 1 {
                assert!(
                    item.box_rect.width() >= 26.0 && item.box_rect.height() >= 26.0,
                    "wide badge {badge} kept narrow box {:?}",
                    item.box_rect
                );
                if let Some(end) = item.leader_end {
                    let dist = end.dist(item.box_rect.center());
                    assert!(
                        dist >= 11.4,
                        "wide badge {badge} leader_end too close to center: {dist:.2} px"
                    );
                }
            }
        }
    }

    #[test]
    fn render_scene_handles_extreme_finite_world_bounds_without_non_finite_svg() {
        let mut scene = Scene::new(
            "Extreme Scene",
            "1e308 bounds",
            vec![SceneLayer {
                name: "pts".into(),
                legend_label: None,
                style: LayerStyle::solid(0),
                shapes: vec![Shape::Marker {
                    point: Point::new(Mm::from_const(1.25e308), Mm::from_const(1.25e308)),
                    label: Some("center".into()),
                    role: StyleRole::Landmark,
                }],
                labels: Vec::new(),
            }],
        );
        scene.view_bounds = Some(
            bikegeo_core::WorldBounds::new(
                Point::new(Mm::from_const(1e308), Mm::from_const(1e308)),
                Point::new(Mm::from_const(1.5e308), Mm::from_const(1.5e308)),
            )
            .unwrap(),
        );
        let svg = render_scene(&scene);
        assert!(!svg.contains("NaN"));
        assert!(!svg.contains("inf"));
    }
}
