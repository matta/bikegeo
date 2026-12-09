//! Shared SVG viewport projection, axis range types, tick formatting,
//! label annotation drawing, and badge Key emission across diagram types.

use bikegeo_core::{PlotPoint, Point, World};

use crate::colors;
use crate::label_layout::{LayoutResult, LayoutTier, PxPoint, PxRect, Tier1Content};
use crate::style::{self, StrokeStyle};
use crate::svg_writer::{Fill, SvgWriter, TextAnchor};

// Leader-pointer geometry (px).
const LEADER_CHEVRON_LEN: f64 = 4.8;
const LEADER_CHEVRON_HALF_W: f64 = 2.8;
const LEADER_STOP_SHORT_WITH_DOT: f64 = 5.5;
const LEADER_STOP_SHORT_NO_DOT: f64 = 3.0;

// Direct-nearby label pill styling & baseline placement (px).
const PILL_CORNER_RADIUS: f64 = 3.0;
const PILL_BG_OPACITY: f64 = 0.90;
const PILL_TWO_LINE_TITLE_Y: f64 = 14.5;
const PILL_TWO_LINE_DETAIL_Y: f64 = 28.0;

// Tier-2 right-hand Key column layout metrics (px).
const KEY_HEADER_Y_OFFSET: f64 = 14.0;
const KEY_FIRST_ROW_Y_OFFSET: f64 = 36.0;
const KEY_SINGLE_BADGE_X: f64 = 8.0;
const KEY_WIDE_BADGE_X: f64 = 11.0;
const KEY_SINGLE_TEXT_X: f64 = 24.0;
const KEY_WIDE_TEXT_X: f64 = 28.0;
const KEY_MIN_TEXT_W: f64 = 80.0;
const KEY_SINGLE_BADGE_R: f64 = 8.2;
const KEY_WIDE_BADGE_R: f64 = 10.8;
const KEY_BADGE_CY_OFFSET: f64 = 3.5;
const KEY_DETAIL_LINE_GAP: f64 = 12.0;
const KEY_TWO_LINE_MAX_STEP: f64 = 34.0;
const KEY_ONE_LINE_MAX_STEP: f64 = 28.0;
const KEY_TWO_LINE_CHROME: f64 = 44.0;
const KEY_ONE_LINE_CHROME: f64 = 36.0;

// Outer world-space axis tick label offsets relative to the plot box edges (px).
const WORLD_TICK_X_OFFSET: f64 = 15.0;
const WORLD_TICK_Y_GAP: f64 = 6.0;
const WORLD_TICK_Y_BASELINE: f64 = 3.5;
const CULL_PAD_PX: f64 = 4.0;
const MAX_GRID_TICKS: usize = 256;
const COARSENED_TICK_DIVISOR: f64 = 8.0;

/// Closed numeric interval along a single chart or world axis.
#[derive(Copy, Clone, Debug, PartialEq)]
pub(crate) struct AxisRange {
    pub min: f64,
    pub max: f64,
}

impl AxisRange {
    pub const fn new(min: f64, max: f64) -> Self {
        Self { min, max }
    }

    pub fn half_span(self) -> f64 {
        self.max / 2.0 - self.min / 2.0
    }

    pub fn center(self) -> f64 {
        self.min / 2.0 + self.max / 2.0
    }

    pub fn padded(self, pad: f64) -> Self {
        Self {
            min: (self.min - pad).clamp(-f64::MAX, f64::MAX),
            max: (self.max + pad).clamp(-f64::MAX, f64::MAX),
        }
    }

    pub fn contains(self, v: f64) -> bool {
        self.min <= v && v <= self.max
    }

    pub fn overlaps(self, other: Self) -> bool {
        self.max >= other.min && self.min <= other.max
    }
}

/// 2D axis-aligned extent in world (`mm`) or plot data coordinates.
#[derive(Copy, Clone, Debug, PartialEq)]
pub(crate) struct DataBounds {
    pub x: AxisRange,
    pub y: AxisRange,
}

impl DataBounds {
    pub const fn new(x: AxisRange, y: AxisRange) -> Self {
        Self { x, y }
    }

    pub const fn from_extents(min_x: f64, max_x: f64, min_y: f64, max_y: f64) -> Self {
        Self {
            x: AxisRange::new(min_x, max_x),
            y: AxisRange::new(min_y, max_y),
        }
    }

    pub fn padded(self, pad: f64) -> Self {
        Self {
            x: self.x.padded(pad),
            y: self.y.padded(pad),
        }
    }

    pub fn contains(self, x: f64, y: f64) -> bool {
        self.x.contains(x) && self.y.contains(y)
    }

    pub fn overlaps(self, other: Self) -> bool {
        self.x.overlaps(other.x) && self.y.overlaps(other.y)
    }
}

pub(crate) fn normalize_zero(v: f64) -> f64 {
    if v.abs() < 1e-9 { 0.0 } else { v }
}

pub(crate) fn nice_step(raw_step: f64, min_step: f64) -> f64 {
    let min_step = if min_step.is_finite() && min_step > 0.0 {
        min_step
    } else {
        1e-6
    };
    let raw = if raw_step.is_finite() && raw_step > 0.0 {
        raw_step.max(min_step)
    } else {
        min_step
    };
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
    let step = nice * pow10;
    if step.is_finite() && step > 0.0 {
        step
    } else {
        raw
    }
}

pub(crate) fn resolve_grid_step(range: AxisRange, step: f64) -> f64 {
    if !range.min.is_finite()
        || !range.max.is_finite()
        || !step.is_finite()
        || step <= 0.0
        || range.max < range.min
    {
        return step;
    }
    let half_span = range.half_span();
    if (half_span / step) * 2.0 + 1.0 > MAX_GRID_TICKS as f64 {
        nice_step(half_span * (2.0 / COARSENED_TICK_DIVISOR), step)
    } else {
        step
    }
}

pub(crate) fn grid_ticks(range: AxisRange, step: f64) -> Vec<f64> {
    if !range.min.is_finite()
        || !range.max.is_finite()
        || !step.is_finite()
        || step <= 0.0
        || range.max < range.min
    {
        return Vec::new();
    }
    let step = resolve_grid_step(range, step);
    let tol = step * 1e-9;
    let start_idx = ((range.min - tol).max(-f64::MAX) / step).ceil() + 0.0;
    let end_idx = ((range.max + tol).min(f64::MAX) / step).floor() + 0.0;
    if !start_idx.is_finite() || !end_idx.is_finite() || end_idx < start_idx {
        return Vec::new();
    }
    let count_f = end_idx - start_idx + 1.0;
    if count_f > MAX_GRID_TICKS as f64 {
        return Vec::new();
    }
    let count = count_f as usize;
    let mut out = Vec::with_capacity(count);
    for i in 0..count {
        let v = (start_idx + i as f64) * step;
        if !v.is_finite() || v > range.max + tol || out.last().copied() == Some(v) {
            continue;
        }
        out.push(v);
    }
    out
}

pub(crate) fn decimal_places_for_step(step: f64) -> usize {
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

/// Unified 2D linear viewport mapping [`DataBounds`] into an SVG panel [`PxRect`].
///
/// Supports both isotropic 1:1 `mm × mm` geometry ([`Viewport::isotropic`]) and
/// independent-axis XY plots ([`Viewport::anisotropic`]).
#[derive(Copy, Clone, Debug)]
pub(crate) struct Viewport {
    rect: PxRect,
    world_cx: f64,
    world_cy: f64,
    scale_x: f64,
    scale_y: f64,
}

impl Viewport {
    pub(crate) fn isotropic(rect: PxRect, bounds: DataBounds) -> Self {
        let half_span_x = bounds.x.half_span().max(0.5);
        let half_span_y = bounds.y.half_span().max(0.5);
        let scale = ((rect.width() / 2.0) / half_span_x).min((rect.height() / 2.0) / half_span_y);
        Self {
            rect,
            world_cx: bounds.x.center(),
            world_cy: bounds.y.center(),
            scale_x: scale,
            scale_y: scale,
        }
    }

    pub(crate) fn anisotropic(rect: PxRect, bounds: DataBounds) -> Self {
        let half_span_x = bounds.x.half_span().max(0.5e-9);
        let half_span_y = bounds.y.half_span().max(0.5e-9);
        Self {
            rect,
            world_cx: bounds.x.center(),
            world_cy: bounds.y.center(),
            scale_x: (rect.width() / 2.0) / half_span_x,
            scale_y: (rect.height() / 2.0) / half_span_y,
        }
    }

    pub(crate) fn rect(&self) -> PxRect {
        self.rect
    }

    pub(crate) fn scale(&self) -> f64 {
        self.scale_x
    }

    pub(crate) fn px_xy(&self, wx: f64, wy: f64) -> PxPoint {
        let dx = wx - self.world_cx;
        let scaled_x = if dx.is_finite() {
            dx * self.scale_x
        } else {
            (wx * 0.5 - self.world_cx * 0.5) * self.scale_x * 2.0
        };
        let dy = wy - self.world_cy;
        let scaled_y = if dy.is_finite() {
            dy * self.scale_y
        } else {
            (wy * 0.5 - self.world_cy * 0.5) * self.scale_y * 2.0
        };
        let sx = self.rect.left + self.rect.width() / 2.0 + scaled_x;
        let sy = self.rect.top + self.rect.height() / 2.0 - scaled_y;
        PxPoint::new(sx, sy)
    }

    pub(crate) fn px_world(&self, pt: Point<World>) -> PxPoint {
        self.px_xy(pt.x().value(), pt.y().value())
    }

    pub(crate) fn px_plot(&self, pt: PlotPoint) -> PxPoint {
        self.px_xy(pt.x(), pt.y())
    }

    pub(crate) fn visible_bounds(&self) -> DataBounds {
        let half_w = if self.scale_x > 0.0 && self.scale_x.is_finite() {
            (self.rect.width() / 2.0) / self.scale_x
        } else {
            0.0
        };
        let half_h = if self.scale_y > 0.0 && self.scale_y.is_finite() {
            (self.rect.height() / 2.0) / self.scale_y
        } else {
            0.0
        };
        DataBounds::from_extents(
            (self.world_cx - half_w).clamp(-f64::MAX, f64::MAX),
            (self.world_cx + half_w).clamp(-f64::MAX, f64::MAX),
            (self.world_cy - half_h).clamp(-f64::MAX, f64::MAX),
            (self.world_cy + half_h).clamp(-f64::MAX, f64::MAX),
        )
    }

    pub(crate) fn cull_bounds(&self) -> DataBounds {
        let vis = self.visible_bounds();
        let pad_x = if self.scale_x > 0.0 && self.scale_x.is_finite() {
            CULL_PAD_PX / self.scale_x
        } else {
            0.0
        };
        let pad_y = if self.scale_y > 0.0 && self.scale_y.is_finite() {
            CULL_PAD_PX / self.scale_y
        } else {
            0.0
        };
        DataBounds::new(vis.x.padded(pad_x), vis.y.padded(pad_y))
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

impl LayoutReport {
    pub(crate) fn from_layout(layout: &LayoutResult) -> Self {
        Self {
            tier: layout.tier,
            annotation_count: layout.placed.len(),
            overlap_count: layout.overlap_count,
            leader_box_overlaps: layout.leader_box_overlaps,
            leader_crossings: layout.leader_crossings,
        }
    }
}

#[derive(Copy, Clone, Debug, PartialEq, Eq)]
pub(crate) enum BadgeAnchorMark {
    Dot,
    None,
}

fn draw_leader_pointer_with_gap(
    w: &mut SvgWriter,
    start: PxPoint,
    anchor: PxPoint,
    stop_short_px: f64,
) {
    let dx = anchor.x - start.x;
    let dy = anchor.y - start.y;
    let dist = dx.hypot(dy);
    if dist < 1e-6 {
        return;
    }
    let leader_stroke = StrokeStyle::solid(colors::STROKE_SECONDARY, style::STROKE_LEADER);
    if dist <= stop_short_px + LEADER_CHEVRON_LEN {
        w.line(start, anchor, leader_stroke, true);
        return;
    }

    let (ux, uy) = (dx / dist, dy / dist);
    let (px, py) = (-uy, ux);
    let tip = PxPoint::new(anchor.x - ux * stop_short_px, anchor.y - uy * stop_short_px);
    let base = PxPoint::new(
        tip.x - ux * LEADER_CHEVRON_LEN,
        tip.y - uy * LEADER_CHEVRON_LEN,
    );
    let left = PxPoint::new(
        base.x + px * LEADER_CHEVRON_HALF_W,
        base.y + py * LEADER_CHEVRON_HALF_W,
    );
    let right = PxPoint::new(
        base.x - px * LEADER_CHEVRON_HALF_W,
        base.y - py * LEADER_CHEVRON_HALF_W,
    );

    w.line(start, tip, leader_stroke, true);
    w.polyline(&[left, tip, right], leader_stroke, true);
}

pub(crate) fn draw_grid_lines(w: &mut SvgWriter, vp: &Viewport, x_ticks: &[f64], y_ticks: &[f64]) {
    let rect = vp.rect();
    let grid_stroke = StrokeStyle::solid(colors::GRID_LINE, style::STROKE_HAIRLINE);
    for &gx in x_ticks {
        let p = vp.px_xy(gx, 0.0);
        w.line(
            PxPoint::new(p.x, rect.top),
            PxPoint::new(p.x, rect.bottom),
            grid_stroke,
            false,
        );
    }
    for &gy in y_ticks {
        let p = vp.px_xy(0.0, gy);
        w.line(
            PxPoint::new(rect.left, p.y),
            PxPoint::new(rect.right, p.y),
            grid_stroke,
            false,
        );
    }
}

pub(crate) fn draw_world_axis_ticks(
    w: &mut SvgWriter,
    vp: &Viewport,
    x_ticks: &[f64],
    y_ticks: &[f64],
) {
    let rect = vp.rect();
    for &gx in x_ticks {
        let p = vp.px_xy(gx, 0.0);
        let tick = normalize_zero(gx);
        w.text(
            PxPoint::new(p.x, rect.bottom + WORLD_TICK_X_OFFSET),
            &format!("{tick:.0}"),
            style::WORLD_TICK,
            colors::STROKE_SECONDARY,
            TextAnchor::Middle,
        );
    }
    for &gy in y_ticks {
        let p = vp.px_xy(0.0, gy);
        let tick = normalize_zero(gy);
        w.text(
            PxPoint::new(rect.left - WORLD_TICK_Y_GAP, p.y + WORLD_TICK_Y_BASELINE),
            &format!("{tick:.0}"),
            style::WORLD_TICK,
            colors::STROKE_SECONDARY,
            TextAnchor::End,
        );
    }
}

pub(crate) fn draw_placed_annotations(
    w: &mut SvgWriter,
    layout: &LayoutResult,
    tier1_content: Tier1Content,
) {
    draw_placed_annotations_with_anchor_mark(w, layout, tier1_content, BadgeAnchorMark::Dot);
}

pub(crate) fn draw_placed_annotations_with_anchor_mark(
    w: &mut SvgWriter,
    layout: &LayoutResult,
    tier1_content: Tier1Content,
    badge_anchor: BadgeAnchorMark,
) {
    let stop_short_px = match badge_anchor {
        BadgeAnchorMark::Dot => LEADER_STOP_SHORT_WITH_DOT,
        BadgeAnchorMark::None => LEADER_STOP_SHORT_NO_DOT,
    };
    // Draw all leader stubs first, then label pills or badges on top.
    for item in &layout.placed {
        if let Some(end) = item.leader_end {
            draw_leader_pointer_with_gap(w, end, item.anchor, stop_short_px);
            if badge_anchor == BadgeAnchorMark::Dot && item.badge.is_some() {
                w.circle(
                    item.anchor,
                    style::MARKER_RADIUS_BADGE_ANCHOR,
                    Some(Fill::solid(item.color)),
                    None,
                );
            }
        }
    }
    for item in &layout.placed {
        let c = item.box_rect.center();
        if let Some(letter) = &item.badge {
            let r = crate::label_layout::badge_circle_radius(letter);
            w.circle(
                c,
                r,
                Some(Fill::solid(colors::CANVAS_BG)),
                Some(StrokeStyle::solid(item.color, style::STROKE_JOINT)),
            );
            w.text(
                PxPoint::new(c.x, style::BADGE.centered_baseline(c.y)),
                letter,
                style::BADGE,
                item.color,
                TextAnchor::Middle,
            );
        } else {
            w.rect(
                item.box_rect,
                Some(Fill::new(colors::CANVAS_BG, PILL_BG_OPACITY)),
                Some(StrokeStyle::solid(
                    colors::BORDER,
                    style::STROKE_PILL_BORDER,
                )),
                Some(PILL_CORNER_RADIUS),
            );
            match (tier1_content, item.detail.as_deref()) {
                (Tier1Content::TitleAndDetail, Some(detail)) => {
                    w.text(
                        PxPoint::new(c.x, item.box_rect.top + PILL_TWO_LINE_TITLE_Y),
                        &item.title,
                        style::PILL_TWO_LINE_TITLE,
                        item.color,
                        TextAnchor::Middle,
                    );
                    w.text(
                        PxPoint::new(c.x, item.box_rect.top + PILL_TWO_LINE_DETAIL_Y),
                        detail,
                        style::PILL_DETAIL,
                        colors::INK_MUTED,
                        TextAnchor::Middle,
                    );
                }
                (Tier1Content::TitleAndDetail, None) => {
                    w.text(
                        PxPoint::new(c.x, style::PILL_TWO_LINE_TITLE.centered_baseline(c.y)),
                        &item.title,
                        style::PILL_TWO_LINE_TITLE,
                        item.color,
                        TextAnchor::Middle,
                    );
                }
                (Tier1Content::TitleOnly, _) => {
                    w.text(
                        PxPoint::new(c.x, style::PILL_TITLE.centered_baseline(c.y)),
                        &item.title,
                        style::PILL_TITLE,
                        item.color,
                        TextAnchor::Middle,
                    );
                }
            }
        }
    }
}

pub(crate) fn draw_badge_key(
    w: &mut SvgWriter,
    divider_x: f64,
    key_rect: PxRect,
    layout: &LayoutResult,
) {
    w.line(
        PxPoint::new(divider_x, key_rect.top),
        PxPoint::new(divider_x, key_rect.bottom),
        StrokeStyle::solid(colors::GRID_LINE, style::STROKE_HAIRLINE),
        false,
    );
    w.text(
        PxPoint::new(key_rect.left, key_rect.top + KEY_HEADER_Y_OFFSET),
        "Key",
        style::KEY_HEADER,
        colors::INK_PRIMARY,
        TextAnchor::Start,
    );
    let has_wide = layout
        .placed
        .iter()
        .any(|i| i.badge.as_deref().is_some_and(|b| b.len() > 1));
    let badge_cx = key_rect.left
        + if has_wide {
            KEY_WIDE_BADGE_X
        } else {
            KEY_SINGLE_BADGE_X
        };
    let text_x = key_rect.left
        + if has_wide {
            KEY_WIDE_TEXT_X
        } else {
            KEY_SINGLE_TEXT_X
        };
    let avail_text_w = (key_rect.right - text_x).max(KEY_MIN_TEXT_W);
    let two_line = layout.placed.iter().any(|item| {
        item.detail.as_ref().is_some_and(|d| {
            style::KEY_SINGLE_LINE
                .measure(&format!("{} · {d}", item.title))
                .0
                > avail_text_w
        })
    });
    let n_items = layout.placed.len().max(1) as f64;
    let plot_h = key_rect.height();
    let row_step = if two_line {
        ((plot_h - KEY_TWO_LINE_CHROME) / n_items).min(KEY_TWO_LINE_MAX_STEP)
    } else {
        ((plot_h - KEY_ONE_LINE_CHROME) / n_items).min(KEY_ONE_LINE_MAX_STEP)
    };
    for (idx, item) in layout.placed.iter().enumerate() {
        let row_y = key_rect.top + KEY_FIRST_ROW_Y_OFFSET + (idx as f64) * row_step;
        let letter = item.badge.as_deref().unwrap_or("?");
        let r = if letter.len() <= 1 {
            KEY_SINGLE_BADGE_R
        } else {
            KEY_WIDE_BADGE_R
        };
        w.circle(
            PxPoint::new(badge_cx, row_y - KEY_BADGE_CY_OFFSET),
            r,
            Some(Fill::solid(colors::CANVAS_BG)),
            Some(StrokeStyle::solid(item.color, style::STROKE_GROUND)),
        );
        w.text(
            PxPoint::new(badge_cx, row_y),
            letter,
            style::KEY_BADGE,
            item.color,
            TextAnchor::Middle,
        );
        if two_line {
            w.text(
                PxPoint::new(text_x, row_y),
                &item.title,
                style::KEY_TITLE,
                item.color,
                TextAnchor::Start,
            );
            if let Some(detail) = &item.detail {
                w.text(
                    PxPoint::new(text_x, row_y + KEY_DETAIL_LINE_GAP),
                    detail,
                    style::KEY_DETAIL,
                    colors::INK_MUTED,
                    TextAnchor::Start,
                );
            }
        } else {
            let entry = match &item.detail {
                Some(d) => format!("{} · {d}", item.title),
                None => item.title.clone(),
            };
            w.text(
                PxPoint::new(text_x, row_y),
                &entry,
                style::KEY_SINGLE_LINE,
                colors::INK_BODY,
                TextAnchor::Start,
            );
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn axis_range_and_data_bounds_compute_spans_centers_padding_and_overlaps() {
        let r = AxisRange::new(10.0, 30.0);
        assert_eq!(r.half_span(), 10.0);
        assert_eq!(r.center(), 20.0);
        assert_eq!(r.padded(5.0), AxisRange::new(5.0, 35.0));
        assert!(r.contains(10.0));
        assert!(r.contains(25.0));
        assert!(!r.contains(31.0));
        assert!(r.overlaps(AxisRange::new(30.0, 40.0)));
        assert!(!r.overlaps(AxisRange::new(31.0, 40.0)));

        let b = DataBounds::from_extents(-10.0, 10.0, 0.0, 100.0);
        assert!(b.contains(0.0, 50.0));
        assert!(!b.contains(11.0, 50.0));
        assert!(b.overlaps(DataBounds::from_extents(5.0, 20.0, 90.0, 110.0)));
        assert!(!b.overlaps(DataBounds::from_extents(5.0, 20.0, 101.0, 110.0)));
    }

    #[test]
    fn leader_pointer_stops_short_with_open_chevron_and_guards_short_segments() {
        let mut normal = SvgWriter::fragment();
        draw_leader_pointer_with_gap(
            &mut normal,
            PxPoint::new(100.0, 100.0),
            PxPoint::new(130.0, 100.0),
            LEADER_STOP_SHORT_WITH_DOT,
        );
        let normal_svg = normal.into_string();
        assert!(normal_svg.contains(r#"x1="100.00" y1="100.00" x2="124.50" y2="100.00""#));
        assert!(normal_svg.contains(
            r#"<polyline points="119.70,102.80 124.50,100.00 119.70,97.20" fill="none""#
        ));

        let mut short = SvgWriter::fragment();
        draw_leader_pointer_with_gap(
            &mut short,
            PxPoint::new(100.0, 100.0),
            PxPoint::new(108.0, 100.0),
            LEADER_STOP_SHORT_WITH_DOT,
        );
        let short_svg = short.into_string();
        assert!(short_svg.contains(r#"<line x1="100.00" y1="100.00" x2="108.00" y2="100.00""#));
        assert!(!short_svg.contains("<polyline"));

        let mut zero = SvgWriter::fragment();
        draw_leader_pointer_with_gap(
            &mut zero,
            PxPoint::new(100.0, 100.0),
            PxPoint::new(100.0, 100.0),
            LEADER_STOP_SHORT_WITH_DOT,
        );
        assert!(zero.into_string().is_empty());
    }

    #[test]
    fn grid_ticks_respects_fine_scale_bounds_without_overshoot() {
        let t1 = grid_ticks(AxisRange::new(0.0, 3.5e-6), 1e-6);
        assert_eq!(t1.len(), 4);
        assert!(t1.iter().all(|v| (0.0..=3.5e-6 + 1e-15).contains(v)));
        assert!((t1[3] - 3e-6).abs() < 1e-18);

        let t2 = grid_ticks(AxisRange::new(0.0, 3e-6), 5e-7);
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

        let mut with_dot = SvgWriter::fragment();
        draw_placed_annotations_with_anchor_mark(
            &mut with_dot,
            &result,
            Tier1Content::TitleOnly,
            BadgeAnchorMark::Dot,
        );
        let with_dot_svg = with_dot.into_string();
        assert!(with_dot_svg.contains(r#"r="2.20""#));
        assert!(with_dot_svg.contains(r#"x2="124.50" y2="100.00""#));

        let mut no_dot = SvgWriter::fragment();
        draw_placed_annotations_with_anchor_mark(
            &mut no_dot,
            &result,
            Tier1Content::TitleOnly,
            BadgeAnchorMark::None,
        );
        let no_dot_svg = no_dot.into_string();
        assert!(!no_dot_svg.contains(r#"r="2.20""#));
        assert!(no_dot_svg.contains(r#"x2="127.00" y2="100.00""#));
    }

    #[test]
    fn draw_badge_key_selects_single_line_or_two_line_using_single_line_font() {
        use crate::label_layout::{LayoutTier, PlacedAnnotation, PxRect};

        let key_rect = PxRect {
            left: 600.0,
            top: 80.0,
            right: 958.0,
            bottom: 500.0,
        };
        let avail_text_w =
            (key_rect.right - (key_rect.left + KEY_SINGLE_TEXT_X)).max(KEY_MIN_TEXT_W);
        let detail = "(-204.0, 643.5) · 122.0°";
        let title = "clamp_head.saddle_clamp_head_pivot";
        let combined = format!("{title} · {detail}");
        assert!(style::KEY_SINGLE_LINE.measure(&combined).0 <= avail_text_w);
        assert!(style::KEY_TITLE.measure(&combined).0 > avail_text_w);

        let single_layout = LayoutResult {
            tier: LayoutTier::LetterBadges,
            placed: vec![PlacedAnnotation {
                index: 0,
                badge: Some("A".into()),
                anchor: PxPoint::new(100.0, 100.0),
                box_rect: PxRect::from_center_size(PxPoint::new(100.0, 100.0), 20.0, 20.0),
                leader_end: None,
                title: title.into(),
                detail: Some(detail.into()),
                color: colors::INK_PRIMARY,
            }],
            overlap_count: 0,
            leader_box_overlaps: 0,
            leader_crossings: 0,
        };
        let mut single_w = SvgWriter::fragment();
        draw_badge_key(&mut single_w, 588.0, key_rect, &single_layout);
        let single_svg = single_w.into_string();
        assert!(single_svg.contains(&format!("{title} · {detail}")));

        let long_detail = "(-204.0, 643.5) · extra long coordinate suffix that overflows";
        assert!(
            style::KEY_SINGLE_LINE
                .measure(&format!("{title} · {long_detail}"))
                .0
                > avail_text_w
        );
        let two_line_layout = LayoutResult {
            placed: vec![PlacedAnnotation {
                detail: Some(long_detail.into()),
                ..single_layout.placed[0].clone()
            }],
            ..single_layout
        };
        let mut two_w = SvgWriter::fragment();
        draw_badge_key(&mut two_w, 588.0, key_rect, &two_line_layout);
        let two_svg = two_w.into_string();
        assert!(!two_svg.contains(&format!("{title} · {long_detail}")));
        assert!(two_svg.contains(title));
        assert!(two_svg.contains(long_detail));
    }

    #[test]
    fn grid_ticks_coarsens_dense_step_and_handles_extreme_finite_ranges() {
        let ticks = grid_ticks(AxisRange::new(0.0, 1000.0), 1.0);
        assert!(!ticks.is_empty());
        assert!(ticks.len() <= MAX_GRID_TICKS);
        assert!(ticks.windows(2).all(|w| w[0] < w[1]));
        assert!(ticks.iter().all(|v| (0.0..=1000.0).contains(v)));

        let high = AxisRange::new(1e308, 1.5e308);
        assert!(high.center().is_finite());
        assert!((high.center() - 1.25e308).abs() <= 1e295);
        assert!(high.half_span().is_finite());

        let wide = AxisRange::new(-1e308, 1e308);
        assert_eq!(wide.center(), 0.0);
        assert_eq!(wide.half_span(), 1e308);
        assert!(wide.padded(1e308 * 0.12).min.is_finite());
        assert!(wide.padded(1e308 * 0.12).max.is_finite());

        let rect = PxRect {
            left: 10.0,
            top: 10.0,
            right: 410.0,
            bottom: 410.0,
        };
        for r in [high, wide] {
            let bounds = DataBounds::new(r, AxisRange::new(0.0, 10.0));
            let vp = Viewport::anisotropic(rect, bounds);
            let p_min = vp.px_xy(r.min, 0.0);
            let p_max = vp.px_xy(r.max, 10.0);
            assert!(p_min.x.is_finite() && p_min.y.is_finite());
            assert!(p_max.x.is_finite() && p_max.y.is_finite());
            let step = resolve_grid_step(r, nice_step(r.half_span() * 0.25, 1e-6));
            let t = grid_ticks(r, step);
            assert!(!t.is_empty());
            assert!(t.iter().all(|v| v.is_finite()));
        }
    }
}
