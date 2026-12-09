//! Shared pixel-space intermediate representation (`Drawable`) unifying
//! obstacle extraction for `label_layout` with SVG rendering through [`SvgWriter`].

use crate::colors;
use crate::label_layout::{FillMode, Obstacle, PxPoint, PxRect, arc_obstacles};
use crate::style::{self, StrokeStyle, TextStyle};
use crate::svg_writer::{Fill, SvgWriter, TextAnchor};

const ELLIPSE_OBSTACLE_STEPS: usize = 24;
const MIN_SEGMENT_OBSTACLE_HALF_WIDTH: f64 = 0.5;
const FULL_CIRCLE_SWEEP_TOL_DEG: f64 = 1e-6;

// Heading-arrow dimensions & obstacle envelope (px).
const ARROW_HEAD_LEN: f64 = 6.5;
const ARROW_HEAD_HALF_W: f64 = 3.2;
const ARROW_SHAFT_WIDTH: f64 = 1.8;
const ARROW_OBSTACLE_RADIUS: f64 = 3.5;

// Coordinate-origin axes styling & label-box avoidance footprint (px).
const AXIS_LABELED_WIDTH: f64 = 1.5;
const AXIS_TAG_OFFSET_X: f64 = 4.0;
const AXIS_TAG_OFFSET_Y: f64 = 4.0;
const AXIS_OBSTACLE_HALF_WIDTH: f64 = 1.0;
const AXIS_TAG_OBSTACLE_OFFSET_X: f64 = 2.0;
const AXIS_TAG_OBSTACLE_WIDTH: f64 = 20.0;
const AXIS_TAG_OBSTACLE_HEIGHT: f64 = 14.0;

/// A projected pixel-space geometric primitive that owns both its rendering
/// instructions and (optionally) its obstacle footprint for label placement.
#[derive(Clone, Debug)]
pub(crate) enum Drawable {
    Line {
        a: PxPoint,
        b: PxPoint,
        stroke: StrokeStyle,
        round_cap: bool,
        obstacle: bool,
    },
    Polyline {
        points: Vec<PxPoint>,
        stroke: StrokeStyle,
        rounded: bool,
        obstacle: bool,
    },
    Polygon {
        points: Vec<PxPoint>,
        fill: Fill,
        stroke: Option<StrokeStyle>,
        round_join: bool,
        obstacle: bool,
    },
    Circle {
        center: PxPoint,
        radius: f64,
        fill: Option<Fill>,
        stroke: Option<StrokeStyle>,
        obstacle_fill: Option<FillMode>,
    },
    Arc {
        center: PxPoint,
        radius: f64,
        /// Start angle in degrees counter-clockwise from `+X` (world/math convention).
        start_deg: f64,
        /// Sweep angle in degrees counter-clockwise (world/math convention).
        sweep_deg: f64,
        stroke: StrokeStyle,
    },
    Ellipse {
        center: PxPoint,
        rx: f64,
        ry: f64,
        /// Major axis angle in degrees counter-clockwise from `+X` (world/math convention).
        major_axis_deg: f64,
        fill: Option<Fill>,
        stroke: StrokeStyle,
        obstacle_fill: FillMode,
    },
    HeadingArrow {
        base: PxPoint,
        heading_deg: f64,
        length_px: f64,
        color: &'static str,
    },
    OriginAxes {
        origin: PxPoint,
        length_px: f64,
        labeled: bool,
    },
    TextTag {
        pos: PxPoint,
        text: String,
        style: TextStyle,
        color: &'static str,
        anchor: TextAnchor,
        obstacle_box: Option<PxRect>,
    },
}

fn rect_polygon_obstacle(rect: PxRect) -> Obstacle {
    Obstacle::Polygon {
        vertices: vec![
            PxPoint::new(rect.left, rect.top),
            PxPoint::new(rect.right, rect.top),
            PxPoint::new(rect.right, rect.bottom),
            PxPoint::new(rect.left, rect.bottom),
        ],
        stroke_half_width: 0.0,
        fill: FillMode::Filled,
    }
}

/// Extracts [`label_layout::Obstacle`]s directly from a slice of pixel-space [`Drawable`]s,
/// guaranteeing label avoidance sees the exact geometry that gets drawn.
pub(crate) fn obstacles_from_drawables(drawables: &[Drawable]) -> Vec<Obstacle> {
    let mut obstacles = Vec::new();
    for item in drawables {
        match item {
            Drawable::Line {
                a,
                b,
                stroke,
                obstacle: true,
                ..
            } if stroke.width > 0.0 && stroke.opacity > 0.0 => {
                obstacles.push(Obstacle::Segment {
                    a: *a,
                    b: *b,
                    half_width: (stroke.width / 2.0).max(MIN_SEGMENT_OBSTACLE_HALF_WIDTH),
                });
            }
            Drawable::Polyline {
                points,
                stroke,
                obstacle: true,
                ..
            } if points.len() >= 2 && stroke.width > 0.0 && stroke.opacity > 0.0 => {
                let half_width = (stroke.width / 2.0).max(MIN_SEGMENT_OBSTACLE_HALF_WIDTH);
                for pair in points.windows(2) {
                    obstacles.push(Obstacle::Segment {
                        a: pair[0],
                        b: pair[1],
                        half_width,
                    });
                }
            }
            Drawable::Polygon {
                points,
                fill,
                stroke,
                obstacle: true,
                ..
            } if points.len() >= 3
                && (fill.opacity > 0.0
                    || stroke.is_some_and(|s| s.width > 0.0 && s.opacity > 0.0)) =>
            {
                obstacles.push(Obstacle::Polygon {
                    vertices: points.clone(),
                    stroke_half_width: stroke
                        .filter(|s| s.width > 0.0 && s.opacity > 0.0)
                        .map(|s| s.width / 2.0)
                        .unwrap_or(0.0),
                    fill: FillMode::Filled,
                });
            }
            Drawable::Circle {
                center,
                radius,
                fill,
                stroke,
                obstacle_fill: Some(fill_mode),
            } if fill.is_some_and(|f| f.opacity > 0.0)
                || stroke.is_some_and(|s| s.width > 0.0 && s.opacity > 0.0) =>
            {
                obstacles.push(Obstacle::Circle {
                    center: *center,
                    radius: *radius,
                    stroke_half_width: stroke
                        .filter(|s| s.width > 0.0 && s.opacity > 0.0)
                        .map(|s| s.width / 2.0)
                        .unwrap_or(0.0),
                    fill: *fill_mode,
                });
            }
            Drawable::Arc {
                center,
                radius,
                start_deg,
                sweep_deg,
                stroke,
            } if stroke.width > 0.0 && stroke.opacity > 0.0 => {
                if sweep_deg.abs() >= 360.0 - FULL_CIRCLE_SWEEP_TOL_DEG {
                    obstacles.push(Obstacle::Circle {
                        center: *center,
                        radius: *radius,
                        stroke_half_width: stroke.width / 2.0,
                        fill: FillMode::Hollow,
                    });
                } else {
                    // Math angles run CCW (+Y up); SVG +Y runs down, so negate angles.
                    obstacles.extend(arc_obstacles(
                        *center,
                        *radius,
                        -start_deg.to_radians(),
                        -sweep_deg.to_radians(),
                        stroke.width / 2.0,
                    ));
                }
            }
            Drawable::Ellipse {
                center,
                rx,
                ry,
                major_axis_deg,
                fill,
                stroke,
                obstacle_fill,
            } if fill.is_some_and(|f| f.opacity > 0.0)
                || (stroke.width > 0.0 && stroke.opacity > 0.0) =>
            {
                let (sin_t, cos_t) = major_axis_deg.to_radians().sin_cos();
                let vertices = (0..ELLIPSE_OBSTACLE_STEPS)
                    .map(|i| {
                        let t =
                            (i as f64) * std::f64::consts::TAU / (ELLIPSE_OBSTACLE_STEPS as f64);
                        let lx = rx * t.cos();
                        let ly = ry * t.sin();
                        let px = center.x + (lx * cos_t - ly * sin_t);
                        let py = center.y - (lx * sin_t + ly * cos_t);
                        PxPoint::new(px, py)
                    })
                    .collect();
                obstacles.push(Obstacle::Polygon {
                    vertices,
                    stroke_half_width: if stroke.width > 0.0 && stroke.opacity > 0.0 {
                        stroke.width / 2.0
                    } else {
                        0.0
                    },
                    fill: *obstacle_fill,
                });
            }
            Drawable::HeadingArrow {
                base,
                heading_deg,
                length_px,
                ..
            } => {
                let rad = heading_deg.to_radians();
                let tip = PxPoint::new(
                    base.x + rad.cos() * length_px,
                    base.y - rad.sin() * length_px,
                );
                obstacles.push(Obstacle::Segment {
                    a: *base,
                    b: tip,
                    half_width: ARROW_OBSTACLE_RADIUS,
                });
                obstacles.push(Obstacle::Circle {
                    center: *base,
                    radius: ARROW_OBSTACLE_RADIUS,
                    stroke_half_width: 0.0,
                    fill: FillMode::Filled,
                });
            }
            Drawable::OriginAxes {
                origin,
                length_px,
                labeled: true,
            } => {
                let x_end = PxPoint::new(origin.x + length_px, origin.y);
                let y_end = PxPoint::new(origin.x, origin.y - length_px);
                obstacles.push(Obstacle::Segment {
                    a: *origin,
                    b: x_end,
                    half_width: AXIS_OBSTACLE_HALF_WIDTH,
                });
                obstacles.push(Obstacle::Segment {
                    a: *origin,
                    b: y_end,
                    half_width: AXIS_OBSTACLE_HALF_WIDTH,
                });
                obstacles.push(rect_polygon_obstacle(PxRect {
                    left: x_end.x + AXIS_TAG_OBSTACLE_OFFSET_X,
                    top: x_end.y - AXIS_TAG_OBSTACLE_HEIGHT,
                    right: x_end.x + AXIS_TAG_OBSTACLE_OFFSET_X + AXIS_TAG_OBSTACLE_WIDTH,
                    bottom: x_end.y,
                }));
                obstacles.push(rect_polygon_obstacle(PxRect {
                    left: y_end.x + AXIS_TAG_OBSTACLE_OFFSET_X,
                    top: y_end.y - AXIS_TAG_OBSTACLE_HEIGHT,
                    right: y_end.x + AXIS_TAG_OBSTACLE_OFFSET_X + AXIS_TAG_OBSTACLE_WIDTH,
                    bottom: y_end.y,
                }));
            }
            Drawable::TextTag {
                obstacle_box: Some(rect),
                ..
            } => {
                obstacles.push(rect_polygon_obstacle(*rect));
            }
            Drawable::Line { .. }
            | Drawable::Polyline { .. }
            | Drawable::Polygon { .. }
            | Drawable::Circle { .. }
            | Drawable::Arc { .. }
            | Drawable::Ellipse { .. }
            | Drawable::OriginAxes { labeled: false, .. }
            | Drawable::TextTag {
                obstacle_box: None, ..
            } => {}
        }
    }
    obstacles
}

/// Emits every [`Drawable`] primitive into an [`SvgWriter`] in slice order.
pub(crate) fn draw_primitives(w: &mut SvgWriter, drawables: &[Drawable]) {
    for item in drawables {
        match item {
            Drawable::Line {
                a,
                b,
                stroke,
                round_cap,
                ..
            } => w.line(*a, *b, *stroke, *round_cap),
            Drawable::Polyline {
                points,
                stroke,
                rounded,
                ..
            } => w.polyline(points, *stroke, *rounded),
            Drawable::Polygon {
                points,
                fill,
                stroke,
                round_join,
                ..
            } => w.polygon(points, *fill, *stroke, *round_join),
            Drawable::Circle {
                center,
                radius,
                fill,
                stroke,
                ..
            } => w.circle(*center, *radius, *fill, *stroke),
            Drawable::Arc {
                center,
                radius,
                start_deg,
                sweep_deg,
                stroke,
            } => {
                if sweep_deg.abs() >= 360.0 - FULL_CIRCLE_SWEEP_TOL_DEG {
                    w.circle(*center, *radius, None, Some(*stroke));
                } else if sweep_deg.abs() > 1e-9 && *radius > 1e-9 {
                    let a0 = start_deg.to_radians();
                    let a1 = (start_deg + sweep_deg).to_radians();
                    let start =
                        PxPoint::new(center.x + radius * a0.cos(), center.y - radius * a0.sin());
                    let end =
                        PxPoint::new(center.x + radius * a1.cos(), center.y - radius * a1.sin());
                    let large_arc = sweep_deg.abs() > 180.0;
                    // Math angles run CCW (+Y up); SVG Y points down, so CCW sweeps need sweep-flag=0.
                    let sweep_flag = *sweep_deg < 0.0;
                    w.arc_path(start, end, *radius, large_arc, sweep_flag, *stroke);
                }
            }
            Drawable::Ellipse {
                center,
                rx,
                ry,
                major_axis_deg,
                fill,
                stroke,
                ..
            } => {
                let rot_svg = crate::common::normalize_zero(-*major_axis_deg);
                w.ellipse(*center, *rx, *ry, rot_svg, *fill, *stroke);
            }
            Drawable::HeadingArrow {
                base,
                heading_deg,
                length_px,
                color,
            } => {
                let rad = heading_deg.to_radians();
                let (dx, dy) = (rad.cos(), -rad.sin());
                let (px, py) = (-dy, dx);
                let tip = PxPoint::new(base.x + dx * length_px, base.y + dy * length_px);
                let head_base =
                    PxPoint::new(tip.x - dx * ARROW_HEAD_LEN, tip.y - dy * ARROW_HEAD_LEN);
                let left = PxPoint::new(
                    head_base.x + px * ARROW_HEAD_HALF_W,
                    head_base.y + py * ARROW_HEAD_HALF_W,
                );
                let right = PxPoint::new(
                    head_base.x - px * ARROW_HEAD_HALF_W,
                    head_base.y - py * ARROW_HEAD_HALF_W,
                );
                w.line(
                    *base,
                    head_base,
                    StrokeStyle::solid(color, ARROW_SHAFT_WIDTH),
                    false,
                );
                w.polygon(&[tip, left, right], Fill::solid(color), None, false);
            }
            Drawable::OriginAxes {
                origin,
                length_px,
                labeled,
            } => {
                let (width, dash) = if *labeled {
                    (AXIS_LABELED_WIDTH, style::DASH_AXIS)
                } else {
                    (style::STROKE_WORLD_AXES, style::DASH_SHORT)
                };
                for (dx, dy, tag, color) in [
                    (1.0, 0.0, "+X", colors::AXIS_X),
                    (0.0, 1.0, "+Y", colors::AXIS_Y),
                ] {
                    let end = PxPoint::new(origin.x + dx * length_px, origin.y - dy * length_px);
                    w.line(
                        *origin,
                        end,
                        StrokeStyle::solid(color, width).with_dash(Some(dash)),
                        false,
                    );
                    if *labeled {
                        w.text(
                            PxPoint::new(end.x + AXIS_TAG_OFFSET_X, end.y - AXIS_TAG_OFFSET_Y),
                            tag,
                            style::AXIS_TAG,
                            color,
                            TextAnchor::Start,
                        );
                    }
                }
            }
            Drawable::TextTag {
                pos,
                text,
                style,
                color,
                anchor,
                ..
            } => w.text(*pos, text, *style, color, *anchor),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn obstacles_match_enabled_drawables_and_skip_unmarked_regions() {
        let pt = PxPoint::new(100.0, 100.0);
        let drawables = vec![
            Drawable::Line {
                a: PxPoint::new(0.0, 0.0),
                b: PxPoint::new(20.0, 0.0),
                stroke: StrokeStyle::solid(colors::INK_PRIMARY, 2.0),
                round_cap: false,
                obstacle: true,
            },
            Drawable::Polygon {
                points: vec![
                    PxPoint::new(0.0, 0.0),
                    PxPoint::new(10.0, 0.0),
                    PxPoint::new(10.0, 10.0),
                ],
                fill: Fill::new(colors::SERIES_BLUE, 0.18),
                stroke: None,
                round_join: false,
                obstacle: false,
            },
            Drawable::Arc {
                center: pt,
                radius: 40.0,
                start_deg: 0.0,
                sweep_deg: 360.0,
                stroke: StrokeStyle::solid(colors::INK_PRIMARY, 1.6),
            },
            Drawable::Arc {
                center: pt,
                radius: 30.0,
                start_deg: 0.0,
                sweep_deg: 90.0,
                stroke: StrokeStyle::solid(colors::INK_PRIMARY, 1.6),
            },
            Drawable::OriginAxes {
                origin: pt,
                length_px: 30.0,
                labeled: false,
            },
        ];

        let obstacles = obstacles_from_drawables(&drawables);
        // 1 line + 1 full-arc Circle + partial-arc segments; skipped polygon & unlabeled axes.
        assert!(matches!(obstacles[0], Obstacle::Segment { .. }));
        assert!(matches!(
            obstacles[1],
            Obstacle::Circle {
                fill: FillMode::Hollow,
                ..
            }
        ));
        assert!(obstacles.len() >= 3);

        let mut w = SvgWriter::fragment();
        draw_primitives(&mut w, &drawables);
        let svg = w.into_string();
        assert!(svg.contains("<line "));
        assert!(svg.contains("<polygon "));
        assert!(svg.contains("<circle "));
        assert!(svg.contains(r#"<path d="M 130.00 100.00 A 30.00 30.00 0 0 0 100.00 70.00""#));
    }

    #[test]
    fn drawables_cover_all_variants_for_obstacles_and_svg_emission() {
        let poly_pts = vec![
            PxPoint::new(10.0, 10.0),
            PxPoint::new(40.0, 10.0),
            PxPoint::new(25.0, 30.0),
        ];
        let tag_box = PxRect {
            left: 5.0,
            top: 80.0,
            right: 55.0,
            bottom: 94.0,
        };
        let drawables = vec![
            Drawable::Line {
                a: PxPoint::new(0.0, 0.0),
                b: PxPoint::new(20.0, 0.0),
                stroke: StrokeStyle::solid(colors::INK_PRIMARY, 2.0),
                round_cap: true,
                obstacle: false,
            },
            Drawable::Polyline {
                points: vec![
                    PxPoint::new(0.0, 10.0),
                    PxPoint::new(10.0, 20.0),
                    PxPoint::new(20.0, 10.0),
                ],
                stroke: StrokeStyle::solid(colors::SERIES_ORANGE, 1.5),
                rounded: true,
                obstacle: true,
            },
            Drawable::Polygon {
                points: poly_pts,
                fill: Fill::new(colors::SERIES_TEAL, 0.14),
                stroke: Some(StrokeStyle::solid(colors::SERIES_TEAL, 1.5)),
                round_join: true,
                obstacle: true,
            },
            Drawable::Circle {
                center: PxPoint::new(50.0, 50.0),
                radius: 4.0,
                fill: Some(Fill::solid(colors::SERIES_MAGENTA)),
                stroke: None,
                obstacle_fill: Some(FillMode::Filled),
            },
            Drawable::Arc {
                center: PxPoint::new(60.0, 60.0),
                radius: 20.0,
                start_deg: 0.0,
                sweep_deg: -210.0,
                stroke: StrokeStyle::solid(colors::INK_PRIMARY, 1.3)
                    .with_dash(Some(style::DASH_MEDIUM)),
            },
            Drawable::Ellipse {
                center: PxPoint::new(100.0, 100.0),
                rx: 25.0,
                ry: 12.0,
                major_axis_deg: 24.0,
                fill: None,
                stroke: StrokeStyle::solid(colors::UNCERTAINTY, 1.4)
                    .with_dash(Some(style::DASH_SHORT)),
                obstacle_fill: FillMode::Hollow,
            },
            Drawable::HeadingArrow {
                base: PxPoint::new(80.0, 40.0),
                heading_deg: 90.0,
                length_px: 18.0,
                color: colors::INK_BODY,
            },
            Drawable::OriginAxes {
                origin: PxPoint::new(120.0, 120.0),
                length_px: 32.0,
                labeled: true,
            },
            Drawable::TextTag {
                pos: PxPoint::new(5.0, 91.0),
                text: "ground".into(),
                style: style::AXIS_TAG,
                color: colors::INK_BODY,
                anchor: TextAnchor::Start,
                obstacle_box: Some(tag_box),
            },
        ];

        let obstacles = obstacles_from_drawables(&drawables);
        // Polyline (2 segs) + Polygon + Circle + Arc (>4 segs) + Ellipse (hollow Polygon)
        // + HeadingArrow (seg + cap circle) + OriginAxes (2 segs + 2 label boxes) + TextTag (1 box).
        assert!(obstacles.iter().any(|o| matches!(
            o,
            Obstacle::Polygon {
                fill: FillMode::Filled,
                ..
            }
        )));
        assert!(obstacles.iter().any(|o| matches!(
            o,
            Obstacle::Polygon {
                fill: FillMode::Hollow,
                ..
            }
        )));
        assert!(obstacles.iter().any(|o| matches!(
            o,
            Obstacle::Circle {
                fill: FillMode::Filled,
                ..
            }
        )));
        assert!(obstacles.len() >= 12);

        let mut w = SvgWriter::fragment();
        draw_primitives(&mut w, &drawables);
        let svg = w.into_string();
        assert!(svg.contains("<polyline "));
        assert!(svg.contains("stroke-linejoin=\"round\""));
        assert!(svg.contains("<circle "));
        // Negative >180 deg clockwise sweep maps to large-arc=1, sweep-flag=1.
        assert!(svg.contains("A 20.00 20.00 0 1 1"));
        assert!(svg.contains(r#"<ellipse cx="100.00" cy="100.00" rx="25.00" ry="12.00" transform="rotate(-24.00 100.00 100.00)""#));
        assert!(svg.contains(">+X</text>"));
        assert!(svg.contains(">+Y</text>"));
        assert!(svg.contains(">ground</text>"));
    }

    #[test]
    fn zero_width_strokes_omit_both_svg_elements_and_obstacles() {
        use crate::style::{StyleContext, resolve_stroke};
        use bikegeo_core::{LayerStyle, StyleRole};

        let zero_stroke =
            resolve_stroke(StyleRole::Region, LayerStyle::solid(0), StyleContext::Plot);
        assert_eq!(zero_stroke.width, 0.0);

        let drawables = vec![
            Drawable::Line {
                a: PxPoint::new(10.0, 10.0),
                b: PxPoint::new(90.0, 10.0),
                stroke: zero_stroke,
                round_cap: false,
                obstacle: true,
            },
            Drawable::Polyline {
                points: vec![
                    PxPoint::new(10.0, 20.0),
                    PxPoint::new(50.0, 30.0),
                    PxPoint::new(90.0, 20.0),
                ],
                stroke: zero_stroke,
                rounded: false,
                obstacle: true,
            },
            Drawable::Arc {
                center: PxPoint::new(50.0, 50.0),
                radius: 20.0,
                start_deg: 0.0,
                sweep_deg: 90.0,
                stroke: zero_stroke,
            },
        ];

        assert!(obstacles_from_drawables(&drawables).is_empty());

        let mut w = SvgWriter::fragment();
        draw_primitives(&mut w, &drawables);
        assert!(w.into_string().is_empty());
    }
}
