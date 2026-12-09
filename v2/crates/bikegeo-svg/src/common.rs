//! Shared SVG formatting, viewport projection, heading/axis helpers, and label
//! annotation rendering primitives used across all SVG diagram types.

use std::fmt::Write;

use bikegeo_core::{Point, World};

use crate::colors;
use crate::label_layout::{
    self, FillMode, LayoutResult, LayoutTier, Obstacle, PxPoint, Tier1Content, measure_text,
};

pub(crate) fn escape_xml(s: &str) -> String {
    let mut out = String::with_capacity(s.len());
    for ch in s.chars() {
        match ch {
            '&' => out.push_str("&amp;"),
            '<' => out.push_str("&lt;"),
            '>' => out.push_str("&gt;"),
            '"' => out.push_str("&quot;"),
            '\'' => out.push_str("&apos;"),
            _ => out.push(ch),
        }
    }
    out
}

pub(crate) fn normalize_zero(v: f64) -> f64 {
    if v.abs() < 1e-9 { 0.0 } else { v }
}

pub(crate) fn nice_step(raw_step: f64, min_step: f64) -> f64 {
    let raw = raw_step.max(min_step);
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

pub(crate) fn grid_ticks(vis_min: f64, vis_max: f64, step: f64) -> Vec<f64> {
    if !vis_min.is_finite()
        || !vis_max.is_finite()
        || !step.is_finite()
        || step <= 0.0
        || vis_max < vis_min
    {
        return Vec::new();
    }
    let tol = step * 1e-9;
    let start_idx = ((vis_min - tol) / step).ceil() + 0.0;
    let end_idx = ((vis_max + tol) / step).floor() + 0.0;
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
        if !v.is_finite() || v > vis_max + tol || out.last().copied() == Some(v) {
            continue;
        }
        out.push(v);
    }
    out
}

#[derive(Copy, Clone)]
pub(crate) struct Viewport {
    pub(crate) x0: f64,
    pub(crate) y0: f64,
    pub(crate) w: f64,
    pub(crate) h: f64,
    pub(crate) world_cx: f64,
    pub(crate) world_cy: f64,
    pub(crate) scale: f64,
}

impl Viewport {
    #[expect(
        clippy::too_many_arguments,
        reason = "the drawing bounds and canvas size are independent scalar coordinates"
    )]
    pub(crate) fn from_bounds(
        x0: f64,
        y0: f64,
        w: f64,
        h: f64,
        min_x: f64,
        max_x: f64,
        min_y: f64,
        max_y: f64,
    ) -> Self {
        let span_x = (max_x - min_x).max(1.0);
        let span_y = (max_y - min_y).max(1.0);
        let scale = (w / span_x).min(h / span_y);
        Self {
            x0,
            y0,
            w,
            h,
            world_cx: (min_x + max_x) / 2.0,
            world_cy: (min_y + max_y) / 2.0,
            scale,
        }
    }

    pub(crate) fn px(&self, pt: Point<World>) -> (f64, f64) {
        self.px_xy(pt.x().value(), pt.y().value())
    }

    pub(crate) fn px_xy(&self, wx: f64, wy: f64) -> (f64, f64) {
        let sx = self.x0 + self.w / 2.0 + (wx - self.world_cx) * self.scale;
        let sy = self.y0 + self.h / 2.0 - (wy - self.world_cy) * self.scale;
        (sx, sy)
    }
}

/// Summary of automated label placement for a rendered SVG diagram.
#[derive(Copy, Clone, Debug, PartialEq, Eq)]
pub struct LayoutReport {
    /// Placement tier chosen for the diagram.
    pub tier: LayoutTier,
    /// Number of placed annotations (excluding bottom color legend entries).
    pub annotation_count: usize,
    /// Total label-label and label-obstacle intersections (`0` outside Tier 4).
    pub overlap_count: usize,
    /// Number of placed label boxes intersected by another annotation's leader segment (`0` outside Tier 4).
    pub leader_box_overlaps: usize,
    /// Number of pairwise leader-line crossings.
    pub leader_crossings: usize,
}

/// Draws a short pose-heading indicator (shaft + filled triangular arrowhead)
/// starting at `(x, y)` in SVG pixel coordinates, where `heading_deg` runs
/// counterclockwise from `+X` (math coordinates, Y up).
pub(crate) fn write_heading_arrow(
    svg: &mut String,
    x: f64,
    y: f64,
    heading_deg: f64,
    length_px: f64,
    color: &str,
    indent: &str,
) {
    const HEAD_LEN: f64 = 6.5;
    const HEAD_HALF_W: f64 = 3.2;

    let rad = heading_deg.to_radians();
    // Unit direction in SVG pixel space (+X right, +Y down).
    let (dx, dy) = (rad.cos(), -rad.sin());
    // Perpendicular unit vector.
    let (px, py) = (-dy, dx);

    let tip_x = x + dx * length_px;
    let tip_y = y + dy * length_px;
    let base_x = tip_x - dx * HEAD_LEN;
    let base_y = tip_y - dy * HEAD_LEN;
    let left_x = base_x + px * HEAD_HALF_W;
    let left_y = base_y + py * HEAD_HALF_W;
    let right_x = base_x - px * HEAD_HALF_W;
    let right_y = base_y - py * HEAD_HALF_W;

    let _ = writeln!(
        svg,
        r##"{indent}<line x1="{x:.2}" y1="{y:.2}" x2="{base_x:.2}" y2="{base_y:.2}" stroke="{color}" stroke-width="1.8"/>"##
    );
    let _ = writeln!(
        svg,
        r##"{indent}<polygon points="{tip_x:.2},{tip_y:.2} {left_x:.2},{left_y:.2} {right_x:.2},{right_y:.2}" fill="{color}"/>"##
    );
}

pub(crate) fn heading_arrow_obstacles(
    x: f64,
    y: f64,
    heading_deg: f64,
    length_px: f64,
) -> [Obstacle; 2] {
    let rad = heading_deg.to_radians();
    let tip = PxPoint::new(x + rad.cos() * length_px, y - rad.sin() * length_px);
    let base = PxPoint::new(x, y);
    [
        Obstacle::Segment {
            a: base,
            b: tip,
            half_width: 3.5,
        },
        Obstacle::Circle {
            center: base,
            radius: 3.5,
            stroke_half_width: 0.0,
            fill: FillMode::Filled,
        },
    ]
}

pub(crate) fn axis_obstacles(ox: f64, oy: f64, axis_px: f64) -> Vec<Obstacle> {
    let origin = PxPoint::new(ox, oy);
    let x_end = PxPoint::new(ox + axis_px, oy);
    let y_end = PxPoint::new(ox, oy - axis_px);
    let label_box = |left: f64, top: f64, right: f64, bottom: f64| Obstacle::Polygon {
        vertices: vec![
            PxPoint::new(left, top),
            PxPoint::new(right, top),
            PxPoint::new(right, bottom),
            PxPoint::new(left, bottom),
        ],
        stroke_half_width: 0.0,
        fill: FillMode::Filled,
    };
    vec![
        Obstacle::Segment {
            a: origin,
            b: x_end,
            half_width: 1.0,
        },
        Obstacle::Segment {
            a: origin,
            b: y_end,
            half_width: 1.0,
        },
        label_box(x_end.x + 2.0, x_end.y - 14.0, x_end.x + 22.0, x_end.y),
        label_box(y_end.x + 2.0, y_end.y - 14.0, y_end.x + 22.0, y_end.y),
    ]
}

#[derive(Copy, Clone, Debug, PartialEq, Eq)]
pub(crate) enum BadgeAnchorMark {
    Dot,
    None,
}

fn write_leader_pointer_with_gap(
    svg: &mut String,
    start: PxPoint,
    anchor: PxPoint,
    stop_short_px: f64,
    indent: &str,
) {
    const CHEVRON_LEN: f64 = 4.8;
    const CHEVRON_HALF_W: f64 = 2.8;

    let dx = anchor.x - start.x;
    let dy = anchor.y - start.y;
    let dist = dx.hypot(dy);
    if dist < 1e-6 {
        return;
    }
    if dist <= stop_short_px + CHEVRON_LEN {
        let _ = writeln!(
            svg,
            r##"{indent}<line x1="{:.2}" y1="{:.2}" x2="{:.2}" y2="{:.2}" stroke="{}" stroke-width="1.1" stroke-linecap="round"/>"##,
            start.x,
            start.y,
            anchor.x,
            anchor.y,
            colors::STROKE_SECONDARY
        );
        return;
    }

    let (ux, uy) = (dx / dist, dy / dist);
    let (px, py) = (-uy, ux);
    let tip_x = anchor.x - ux * stop_short_px;
    let tip_y = anchor.y - uy * stop_short_px;
    let base_x = tip_x - ux * CHEVRON_LEN;
    let base_y = tip_y - uy * CHEVRON_LEN;
    let left_x = base_x + px * CHEVRON_HALF_W;
    let left_y = base_y + py * CHEVRON_HALF_W;
    let right_x = base_x - px * CHEVRON_HALF_W;
    let right_y = base_y - py * CHEVRON_HALF_W;

    let _ = writeln!(
        svg,
        r##"{indent}<line x1="{:.2}" y1="{:.2}" x2="{tip_x:.2}" y2="{tip_y:.2}" stroke="{}" stroke-width="1.1" stroke-linecap="round"/>"##,
        start.x,
        start.y,
        colors::STROKE_SECONDARY
    );
    let _ = writeln!(
        svg,
        r##"{indent}<polyline points="{left_x:.2},{left_y:.2} {tip_x:.2},{tip_y:.2} {right_x:.2},{right_y:.2}" fill="none" stroke="{}" stroke-width="1.1" stroke-linecap="round" stroke-linejoin="round"/>"##,
        colors::STROKE_SECONDARY
    );
}

pub(crate) fn write_placed_annotations(
    svg: &mut String,
    layout: &LayoutResult,
    tier1_content: Tier1Content,
    indent: &str,
) {
    write_placed_annotations_with_anchor_mark(
        svg,
        layout,
        tier1_content,
        BadgeAnchorMark::Dot,
        indent,
    );
}

pub(crate) fn write_placed_annotations_with_anchor_mark(
    svg: &mut String,
    layout: &LayoutResult,
    tier1_content: Tier1Content,
    badge_anchor: BadgeAnchorMark,
    indent: &str,
) {
    let stop_short_px = match badge_anchor {
        BadgeAnchorMark::Dot => 5.5,
        BadgeAnchorMark::None => 3.0,
    };
    // Draw all leader stubs first, then label pills or badges on top.
    for item in &layout.placed {
        if let Some(end) = item.leader_end {
            write_leader_pointer_with_gap(svg, end, item.anchor, stop_short_px, indent);
            if badge_anchor == BadgeAnchorMark::Dot && item.badge.is_some() {
                let _ = writeln!(
                    svg,
                    r##"{indent}<circle cx="{:.2}" cy="{:.2}" r="2.2" fill="{}"/>"##,
                    item.anchor.x, item.anchor.y, item.color
                );
            }
        }
    }
    for item in &layout.placed {
        let c = item.box_rect.center();
        if let Some(letter) = &item.badge {
            let r = label_layout::badge_circle_radius(letter);
            let _ = writeln!(
                svg,
                r##"{indent}<circle cx="{:.2}" cy="{:.2}" r="{r:.1}" fill="{}" stroke="{}" stroke-width="1.8"/>"##,
                c.x,
                c.y,
                colors::CANVAS_BG,
                item.color
            );
            let _ = writeln!(
                svg,
                r##"{indent}<text x="{:.2}" y="{:.2}" text-anchor="middle" font-size="10.5" font-weight="700" fill="{}">{}</text>"##,
                c.x,
                c.y + 3.6,
                item.color,
                escape_xml(letter)
            );
        } else {
            let _ = writeln!(
                svg,
                r##"{indent}<rect x="{:.2}" y="{:.2}" width="{:.2}" height="{:.2}" rx="3" fill="{}" fill-opacity="0.90" stroke="{}" stroke-width="0.8"/>"##,
                item.box_rect.left,
                item.box_rect.top,
                item.box_rect.width(),
                item.box_rect.height(),
                colors::CANVAS_BG,
                colors::BORDER
            );
            match (tier1_content, item.detail.as_deref()) {
                (Tier1Content::TitleAndDetail, Some(detail)) => {
                    let title_y = item.box_rect.top + 14.5;
                    let detail_y = item.box_rect.top + 28.0;
                    let _ = writeln!(
                        svg,
                        r##"{indent}<text x="{:.2}" y="{title_y:.2}" text-anchor="middle" font-size="11.5" font-weight="600" fill="{}">{}</text>"##,
                        c.x,
                        item.color,
                        escape_xml(&item.title)
                    );
                    let _ = writeln!(
                        svg,
                        r##"{indent}<text x="{:.2}" y="{detail_y:.2}" text-anchor="middle" font-size="10" fill="{}">{}</text>"##,
                        c.x,
                        colors::INK_MUTED,
                        escape_xml(detail)
                    );
                }
                (Tier1Content::TitleAndDetail, None) => {
                    let _ = writeln!(
                        svg,
                        r##"{indent}<text x="{:.2}" y="{:.2}" text-anchor="middle" font-size="11.5" font-weight="600" fill="{}">{}</text>"##,
                        c.x,
                        c.y + 4.0,
                        item.color,
                        escape_xml(&item.title)
                    );
                }
                (Tier1Content::TitleOnly, _) => {
                    let _ = writeln!(
                        svg,
                        r##"{indent}<text x="{:.2}" y="{:.2}" text-anchor="middle" font-size="11" font-weight="600" fill="{}">{}</text>"##,
                        c.x,
                        c.y + 3.8,
                        item.color,
                        escape_xml(&item.title)
                    );
                }
            }
        }
    }
}

pub(crate) fn write_badge_key(
    svg: &mut String,
    divider_x: f64,
    key_x: f64,
    plot_y0: f64,
    plot_h: f64,
    key_right: f64,
    layout: &LayoutResult,
) {
    let _ = writeln!(
        svg,
        r##"  <line x1="{divider_x:.2}" y1="{plot_y0:.2}" x2="{divider_x:.2}" y2="{:.2}" stroke="{}" stroke-width="1"/>"##,
        plot_y0 + plot_h,
        colors::GRID_LINE
    );
    let _ = writeln!(
        svg,
        r##"  <text x="{key_x:.2}" y="{:.2}" font-size="12" font-weight="700" fill="{}">Key</text>"##,
        plot_y0 + 14.0,
        colors::INK_PRIMARY
    );
    let has_wide = layout
        .placed
        .iter()
        .any(|i| i.badge.as_deref().is_some_and(|b| b.len() > 1));
    let badge_cx = key_x + if has_wide { 11.0 } else { 8.0 };
    let text_x = key_x + if has_wide { 28.0 } else { 24.0 };
    let avail_text_w = (key_right - text_x).max(80.0);
    let two_line = layout.placed.iter().any(|item| {
        item.detail.as_ref().is_some_and(|d| {
            measure_text(&format!("{} · {d}", item.title), 10.5, false).0 > avail_text_w
        })
    });
    let n_items = layout.placed.len().max(1) as f64;
    let row_step = if two_line {
        ((plot_h - 44.0) / n_items).min(34.0)
    } else {
        ((plot_h - 36.0) / n_items).min(28.0)
    };
    for (idx, item) in layout.placed.iter().enumerate() {
        let row_y = plot_y0 + 36.0 + (idx as f64) * row_step;
        let letter = item.badge.as_deref().unwrap_or("?");
        let r = if letter.len() <= 1 { 8.2 } else { 10.8 };
        let _ = writeln!(
            svg,
            r##"  <circle cx="{badge_cx:.2}" cy="{:.2}" r="{r:.1}" fill="{}" stroke="{}" stroke-width="1.6"/>"##,
            row_y - 3.5,
            colors::CANVAS_BG,
            item.color
        );
        let _ = writeln!(
            svg,
            r##"  <text x="{badge_cx:.2}" y="{:.2}" text-anchor="middle" font-size="9.5" font-weight="700" fill="{}">{}</text>"##,
            row_y,
            item.color,
            escape_xml(letter)
        );
        if two_line {
            let _ = writeln!(
                svg,
                r##"  <text x="{text_x:.2}" y="{row_y:.2}" font-size="10.5" font-weight="600" fill="{}">{}</text>"##,
                item.color,
                escape_xml(&item.title)
            );
            if let Some(detail) = &item.detail {
                let _ = writeln!(
                    svg,
                    r##"  <text x="{text_x:.2}" y="{:.2}" font-size="9.5" fill="{}">{}</text>"##,
                    row_y + 12.0,
                    colors::INK_MUTED,
                    escape_xml(detail)
                );
            }
        } else {
            let entry = match &item.detail {
                Some(d) => format!("{} · {d}", item.title),
                None => item.title.clone(),
            };
            let _ = writeln!(
                svg,
                r##"  <text x="{text_x:.2}" y="{row_y:.2}" font-size="10.5" fill="{}">{}</text>"##,
                colors::INK_BODY,
                escape_xml(&entry)
            );
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn leader_pointer_stops_short_with_open_chevron_and_guards_short_segments() {
        let mut normal = String::new();
        write_leader_pointer_with_gap(
            &mut normal,
            PxPoint::new(100.0, 100.0),
            PxPoint::new(130.0, 100.0),
            5.5,
            "  ",
        );
        assert!(normal.contains(r#"x1="100.00" y1="100.00" x2="124.50" y2="100.00""#));
        assert!(normal.contains(
            r#"<polyline points="119.70,102.80 124.50,100.00 119.70,97.20" fill="none""#
        ));

        let mut short = String::new();
        write_leader_pointer_with_gap(
            &mut short,
            PxPoint::new(100.0, 100.0),
            PxPoint::new(108.0, 100.0),
            5.5,
            "  ",
        );
        assert!(short.contains(r#"<line x1="100.00" y1="100.00" x2="108.00" y2="100.00""#));
        assert!(!short.contains("<polyline"));

        let mut zero = String::new();
        write_leader_pointer_with_gap(
            &mut zero,
            PxPoint::new(100.0, 100.0),
            PxPoint::new(100.0, 100.0),
            5.5,
            "  ",
        );
        assert!(zero.is_empty());
    }

    #[test]
    fn grid_ticks_respects_fine_scale_bounds_without_overshoot() {
        let t1 = grid_ticks(0.0, 3.5e-6, 1e-6);
        assert_eq!(t1.len(), 4);
        assert!(t1.iter().all(|v| (0.0..=3.5e-6 + 1e-15).contains(v)));
        assert!((t1[3] - 3e-6).abs() < 1e-18);

        let t2 = grid_ticks(0.0, 3e-6, 5e-7);
        assert_eq!(t2.len(), 7);
        assert!(t2.iter().all(|v| (0.0..=3e-6 + 1e-15).contains(v)));
        assert!((t2[6] - 3e-6).abs() < 1e-18);
    }

    #[test]
    fn badge_anchor_mark_controls_dot_and_leader_stop_gap() {
        use crate::label_layout::{LayoutTier, PlacedAnnotation, PxRect};
        let result = LayoutResult {
            tier: LayoutTier::LetterBadges,
            placed: vec![PlacedAnnotation {
                index: 0,
                badge: Some("A".into()),
                anchor: PxPoint::new(130.0, 100.0),
                box_rect: PxRect::from_center_size(PxPoint::new(90.0, 100.0), 18.0, 18.0),
                leader_end: Some(PxPoint::new(100.0, 100.0)),
                title: "Item".into(),
                detail: None,
                color: colors::INK_PRIMARY,
            }],
            overlap_count: 0,
            leader_box_overlaps: 0,
            leader_crossings: 0,
        };

        let mut with_dot = String::new();
        write_placed_annotations_with_anchor_mark(
            &mut with_dot,
            &result,
            Tier1Content::TitleOnly,
            BadgeAnchorMark::Dot,
            "  ",
        );
        assert!(with_dot.contains(r#"r="2.2""#));
        assert!(with_dot.contains(r#"x2="124.50" y2="100.00""#));

        let mut no_dot = String::new();
        write_placed_annotations_with_anchor_mark(
            &mut no_dot,
            &result,
            Tier1Content::TitleOnly,
            BadgeAnchorMark::None,
            "  ",
        );
        assert!(!no_dot.contains(r#"r="2.2""#));
        assert!(no_dot.contains(r#"x2="127.00" y2="100.00""#));
    }
}
