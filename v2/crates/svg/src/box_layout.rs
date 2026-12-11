//! Width-constrained outer diagram box layout, two-pass optional Key column
//! negotiation, and shared legend flow/column layout + drawing.

use crate::colors;
use crate::drawable::{Drawable, obstacles_from_drawables};
use crate::label_layout::{
    Annotation, LayoutResult, LayoutTier, PxPoint, PxRect, Tier1Content, layout_badges,
    layout_labels_with_content,
};
use crate::style::{self, StrokeStyle};
use crate::svg_writer::{Fill, SvgWriter, TextAnchor};

// Standard outer framing margins and clearances shared across diagrams (px).
pub(crate) const DEFAULT_CANVAS_MARGIN: f64 = 40.0;
pub(crate) const DEFAULT_KEY_GAP: f64 = 26.0;
pub(crate) const DEFAULT_KEY_RIGHT_MARGIN: f64 = 16.0;
pub(crate) const KEY_DIVIDER_CLEARANCE: f64 = 12.0;
pub(crate) const KEY_MIN_DIVIDER_PAD: f64 = 4.0;
pub(crate) const PANEL_LABEL_INSET: f64 = 4.0;
pub(crate) const INSET_TITLE_CLEARANCE: f64 = 26.0;

// Shared legend swatch and item-layout metrics (px).
const SWATCH_W: f64 = 14.0;
const SWATCH_H: f64 = 10.0;
const SWATCH_LINE_LEN: f64 = 16.0;
const SWATCH_MID_X_OFFSET: f64 = 8.0;
const SWATCH_MID_Y_OFFSET: f64 = 4.0;
const SWATCH_BOX_TOP_OFFSET: f64 = 9.0;
const SWATCH_TEXT_GAP: f64 = 22.0;
const LEGEND_ITEM_GAP: f64 = 16.0;
const SWATCH_CIRCLE_RADIUS: f64 = 5.0;
const SWATCH_DOT_RADIUS: f64 = 3.5;
const SWATCH_ELLIPSE_DOT_RADIUS: f64 = 2.2;

// Side-column legend box spacing metrics (px).
const COLUMN_ROW_STEP: f64 = 22.0;
const COLUMN_HEADER_PAD: f64 = 12.0;
const COLUMN_HEADER_Y: f64 = 20.0;
const COLUMN_FIRST_ROW_Y: f64 = 42.0;
const COLUMN_TOP_CHROME: f64 = 34.0;
const COLUMN_BOTTOM_PAD: f64 = 14.0;

#[derive(Copy, Clone, Debug, PartialEq)]
pub(crate) struct Edges {
    pub top: f64,
    pub right: f64,
    pub bottom: f64,
    pub left: f64,
}

impl Edges {
    pub const fn uniform(v: f64) -> Self {
        Self {
            top: v,
            right: v,
            bottom: v,
            left: v,
        }
    }

    pub const fn new(top: f64, right: f64, bottom: f64, left: f64) -> Self {
        Self {
            top,
            right,
            bottom,
            left,
        }
    }
}

pub(crate) fn inset_rect(rect: PxRect, edges: Edges) -> PxRect {
    PxRect {
        left: rect.left + edges.left,
        top: rect.top + edges.top,
        right: (rect.right - edges.right).max(rect.left + edges.left),
        bottom: (rect.bottom - edges.bottom).max(rect.top + edges.top),
    }
}

pub(crate) fn split_right(rect: PxRect, right_w: f64, gap: f64) -> (PxRect, PxRect) {
    let right_left = (rect.right - right_w).max(rect.left);
    let left_rect = PxRect {
        left: rect.left,
        top: rect.top,
        right: (right_left - gap).max(rect.left),
        bottom: rect.bottom,
    };
    let right_rect = PxRect {
        left: right_left,
        top: rect.top,
        right: rect.right,
        bottom: rect.bottom,
    };
    (left_rect, right_rect)
}

#[derive(Copy, Clone, Debug, PartialEq)]
pub(crate) struct HeaderSpec {
    pub origin: PxPoint,
    pub subtitle_gap: f64,
}

impl HeaderSpec {
    pub const STANDARD: Self = Self {
        origin: PxPoint::new(DEFAULT_CANVAS_MARGIN, 34.0),
        subtitle_gap: 20.0,
    };
}

pub(crate) fn draw_header(w: &mut SvgWriter, spec: HeaderSpec, title: &str, subtitle: &str) {
    w.text(
        spec.origin,
        title,
        style::TITLE,
        colors::INK_PRIMARY,
        TextAnchor::Start,
    );
    w.text(
        PxPoint::new(spec.origin.x, spec.origin.y + spec.subtitle_gap),
        subtitle,
        style::SUBTITLE,
        colors::INK_MUTED,
        TextAnchor::Start,
    );
}

/// Fixed-canvas-width layout specification for a single primary diagram panel
/// with an optional right-hand Tier-2 Key sidebar.
#[derive(Copy, Clone, Debug, PartialEq)]
pub(crate) struct SinglePanelSpec {
    pub canvas_width: f64,
    pub left_gutter: f64,
    pub right_margin: f64,
    pub top_y: f64,
    pub plot_height: f64,
    pub key_width: f64,
    pub key_gap: f64,
    pub key_right_margin: f64,
}

impl SinglePanelSpec {
    pub const fn standard(
        canvas_width: f64,
        left_gutter: f64,
        top_y: f64,
        plot_height: f64,
        key_width: f64,
    ) -> Self {
        Self {
            canvas_width,
            left_gutter,
            right_margin: DEFAULT_CANVAS_MARGIN,
            top_y,
            plot_height,
            key_width,
            key_gap: DEFAULT_KEY_GAP,
            key_right_margin: DEFAULT_KEY_RIGHT_MARGIN,
        }
    }

    pub fn full_plot_rect(&self) -> PxRect {
        PxRect {
            left: self.left_gutter,
            top: self.top_y,
            right: self.canvas_width - self.right_margin,
            bottom: self.top_y + self.plot_height,
        }
    }

    /// Splits the fixed [`Self::canvas_width`] into `(narrow_plot_rect, divider_x, key_rect)`.
    pub fn narrow_plot_and_key(&self) -> (PxRect, f64, PxRect) {
        let right_edge = self.canvas_width - self.key_right_margin;
        let outer = PxRect {
            left: self.left_gutter,
            top: self.top_y,
            right: right_edge,
            bottom: self.top_y + self.plot_height,
        };
        let (narrow_plot, key_rect) = split_right(outer, self.key_width, self.key_gap);
        let divider_offset = (self.key_gap - KEY_DIVIDER_CLEARANCE).max(KEY_MIN_DIVIDER_PAD);
        let divider_x = (narrow_plot.right + divider_offset).min(key_rect.left);
        (narrow_plot, divider_x, key_rect)
    }
}

pub(crate) struct PanelLayout<V> {
    pub plot_rect: PxRect,
    pub key_column: Option<(f64, PxRect)>,
    pub viewport: V,
    pub drawables: Vec<Drawable>,
    pub label_layout: LayoutResult,
}

/// Executes single-pass layout in [`SinglePanelSpec::full_plot_rect`]; if Tier 1
/// direct placement overflows into letter badges, re-projects into
/// [`SinglePanelSpec::narrow_plot_and_key`] so the canvas width stays fixed.
pub(crate) fn layout_panel_with_optional_key<V>(
    spec: &SinglePanelSpec,
    tier1_content: Tier1Content,
    build: impl Fn(PxRect) -> (V, Vec<Drawable>, Vec<Annotation>),
) -> PanelLayout<V> {
    let full_rect = spec.full_plot_rect();
    let full_bounds = inset_rect(full_rect, Edges::uniform(PANEL_LABEL_INSET));
    let (full_vp, full_drawables, full_annotations) = build(full_rect);
    let full_obstacles = obstacles_from_drawables(&full_drawables);
    let full_layout = layout_labels_with_content(
        full_bounds,
        &full_obstacles,
        &full_annotations,
        tier1_content,
    );

    if matches!(
        full_layout.tier,
        LayoutTier::Empty | LayoutTier::DirectNearby
    ) {
        return PanelLayout {
            plot_rect: full_rect,
            key_column: None,
            viewport: full_vp,
            drawables: full_drawables,
            label_layout: full_layout,
        };
    }

    let (narrow_rect, divider_x, key_rect) = spec.narrow_plot_and_key();
    let narrow_bounds = inset_rect(narrow_rect, Edges::uniform(PANEL_LABEL_INSET));
    let (narrow_vp, narrow_drawables, narrow_annotations) = build(narrow_rect);
    let narrow_obstacles = obstacles_from_drawables(&narrow_drawables);
    let narrow_layout = layout_badges(narrow_bounds, &narrow_obstacles, &narrow_annotations);
    PanelLayout {
        plot_rect: narrow_rect,
        key_column: Some((divider_x, key_rect)),
        viewport: narrow_vp,
        drawables: narrow_drawables,
        label_layout: narrow_layout,
    }
}

/// Geometry specification for a scene with a side zoom inset and legend box.
///
/// Unlike single-panel diagrams, an active Tier-2 Key appends as a third
/// column to the right edge (`key_canvas_width`) so the primary bike view stays
/// wider than its zoom inset.
#[derive(Copy, Clone, Debug, PartialEq)]
pub(crate) struct InsetLayoutSpec {
    pub base_width: f64,
    pub key_canvas_width: f64,
    pub min_height: f64,
    pub main_rect: PxRect,
    pub inset_rect: PxRect,
    pub legend_top_y: f64,
    pub legend_min_height: f64,
    pub key_right_margin: f64,
}

impl InsetLayoutSpec {
    pub fn key_column(&self) -> (f64, PxRect) {
        let divider_x = self.base_width - self.key_right_margin;
        let key_rect = PxRect {
            left: self.base_width,
            top: self.main_rect.top,
            right: self.key_canvas_width - self.key_right_margin,
            bottom: self.main_rect.bottom,
        };
        (divider_x, key_rect)
    }
}

#[derive(Clone, Debug, PartialEq)]
pub(crate) enum LegendSwatch {
    Box {
        fill: Fill,
        stroke: Option<StrokeStyle>,
    },
    Ellipse {
        stroke: StrokeStyle,
        fill_opacity: Option<f64>,
        center_dot: Option<&'static str>,
    },
    Line(StrokeStyle),
    Circle(StrokeStyle),
    Dot(Fill),
}

#[derive(Clone, Debug, PartialEq)]
pub(crate) struct LegendEntry {
    pub label: String,
    pub swatch: LegendSwatch,
}

#[derive(Clone, Debug)]
pub(crate) struct FlowLegendLayout {
    pub items: Vec<(PxPoint, LegendEntry)>,
    pub bottom_y: f64,
}

pub(crate) fn layout_legend_flow(
    origin: PxPoint,
    max_x: f64,
    row_height: f64,
    bottom_pad: f64,
    entries: Vec<LegendEntry>,
) -> FlowLegendLayout {
    let mut x = origin.x;
    let mut y = origin.y;
    let mut max_y = origin.y;
    let mut items = Vec::with_capacity(entries.len());
    for entry in entries {
        let item_w = SWATCH_TEXT_GAP + style::LEGEND.measure(&entry.label).0 + LEGEND_ITEM_GAP;
        if x + item_w > max_x && x > origin.x {
            x = origin.x;
            y += row_height;
        }
        items.push((PxPoint::new(x, y), entry));
        max_y = max_y.max(y);
        x += item_w;
    }
    let bottom_y = if items.is_empty() {
        origin.y
    } else {
        max_y + bottom_pad
    };
    FlowLegendLayout { items, bottom_y }
}

#[derive(Clone, Debug)]
pub(crate) struct ColumnLegendLayout {
    pub box_rect: PxRect,
    pub header_pos: PxPoint,
    pub items: Vec<(PxPoint, LegendEntry)>,
}

pub(crate) fn layout_legend_column(
    origin: PxPoint,
    width: f64,
    min_height: f64,
    entries: Vec<LegendEntry>,
) -> ColumnLegendLayout {
    let height = (COLUMN_TOP_CHROME + (entries.len() as f64) * COLUMN_ROW_STEP + COLUMN_BOTTOM_PAD)
        .max(min_height);
    let items = entries
        .into_iter()
        .enumerate()
        .map(|(idx, entry)| {
            let row_y = origin.y + COLUMN_FIRST_ROW_Y + (idx as f64) * COLUMN_ROW_STEP;
            (PxPoint::new(origin.x + COLUMN_HEADER_PAD, row_y), entry)
        })
        .collect();
    ColumnLegendLayout {
        box_rect: PxRect {
            left: origin.x,
            top: origin.y,
            right: origin.x + width,
            bottom: origin.y + height,
        },
        header_pos: PxPoint::new(origin.x + COLUMN_HEADER_PAD, origin.y + COLUMN_HEADER_Y),
        items,
    }
}

fn draw_legend_swatch(w: &mut SvgWriter, origin: PxPoint, swatch: &LegendSwatch) {
    let cy = origin.y - SWATCH_MID_Y_OFFSET;
    let mid = PxPoint::new(origin.x + SWATCH_MID_X_OFFSET, cy);
    match swatch {
        LegendSwatch::Box { fill, stroke } => {
            let top = origin.y - SWATCH_BOX_TOP_OFFSET;
            let rect = PxRect {
                left: origin.x,
                top,
                right: origin.x + SWATCH_W,
                bottom: top + SWATCH_H,
            };
            w.rect(rect, Some(*fill), *stroke, None);
        }
        LegendSwatch::Ellipse {
            stroke,
            fill_opacity,
            center_dot,
        } => {
            w.swatch_ellipse(
                mid,
                fill_opacity.map(|op| Fill::new(stroke.color, op)),
                *stroke,
            );
            if let Some(dot_color) = center_dot {
                w.circle(
                    mid,
                    SWATCH_ELLIPSE_DOT_RADIUS,
                    Some(Fill::solid(dot_color)),
                    None,
                );
            }
        }
        LegendSwatch::Line(stroke) => {
            w.line(
                PxPoint::new(origin.x, cy),
                PxPoint::new(origin.x + SWATCH_LINE_LEN, cy),
                *stroke,
                false,
            );
        }
        LegendSwatch::Circle(stroke) => {
            w.circle(mid, SWATCH_CIRCLE_RADIUS, None, Some(*stroke));
        }
        LegendSwatch::Dot(fill) => {
            w.circle(
                mid,
                SWATCH_DOT_RADIUS,
                Some(*fill),
                Some(StrokeStyle::solid(
                    colors::CANVAS_BG,
                    style::STROKE_HAIRLINE,
                )),
            );
        }
    }
}

pub(crate) fn draw_legend_flow(w: &mut SvgWriter, layout: &FlowLegendLayout) {
    for (pos, entry) in &layout.items {
        draw_legend_swatch(w, *pos, &entry.swatch);
        w.text(
            PxPoint::new(pos.x + SWATCH_TEXT_GAP, pos.y),
            &entry.label,
            style::LEGEND,
            colors::INK_BODY,
            TextAnchor::Start,
        );
    }
}

pub(crate) fn draw_legend_column(w: &mut SvgWriter, layout: &ColumnLegendLayout) {
    w.rect(
        layout.box_rect,
        Some(Fill::solid(colors::CANVAS_BG)),
        Some(StrokeStyle::solid(colors::BORDER, style::STROKE_HAIRLINE)),
        None,
    );
    w.text(
        layout.header_pos,
        "Legend",
        style::LEGEND_HEADER,
        colors::INK_PRIMARY,
        TextAnchor::Start,
    );
    for (pos, entry) in &layout.items {
        draw_legend_swatch(w, *pos, &entry.swatch);
        w.text(
            PxPoint::new(pos.x + SWATCH_TEXT_GAP, pos.y),
            &entry.label,
            style::LEGEND,
            colors::INK_BODY,
            TextAnchor::Start,
        );
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn single_panel_spec_preserves_fixed_canvas_width_across_key_split() {
        let spec = SinglePanelSpec::standard(1000.0, 84.0, 76.0, 390.0, 294.0);
        let full = spec.full_plot_rect();
        assert_eq!(full.left, 84.0);
        assert_eq!(full.width(), 876.0);

        let (narrow, divider_x, key_rect) = spec.narrow_plot_and_key();
        assert_eq!(narrow.width(), 580.0);
        assert!(narrow.right < divider_x);
        assert!(divider_x < key_rect.left);
        assert_eq!(key_rect.right, spec.canvas_width - spec.key_right_margin);
    }

    #[test]
    fn layout_panel_keeps_sparse_single_pass_and_narrows_when_crowded() {
        let spec = SinglePanelSpec::standard(800.0, 40.0, 60.0, 360.0, 260.0);
        let sparse = layout_panel_with_optional_key(&spec, Tier1Content::TitleOnly, |rect| {
            (
                rect,
                Vec::new(),
                vec![Annotation {
                    anchor: rect.center(),
                    title: "Single".into(),
                    detail: None,
                    color: colors::INK_PRIMARY,
                    outward_hint: None,
                }],
            )
        });
        assert_eq!(sparse.label_layout.tier, LayoutTier::DirectNearby);
        assert!(sparse.key_column.is_none());
        assert_eq!(sparse.plot_rect, spec.full_plot_rect());

        let crowded = layout_panel_with_optional_key(&spec, Tier1Content::TitleOnly, |rect| {
            let anns = (0..10)
                .map(|i| Annotation {
                    anchor: PxPoint::new(rect.left + 120.0 + (i as f64) * 3.0, rect.top + 160.0),
                    title: format!("Crowded component annotation title {i:02}"),
                    detail: None,
                    color: colors::INK_PRIMARY,
                    outward_hint: Some(rect.center()),
                })
                .collect();
            (rect, Vec::new(), anns)
        });
        assert_eq!(crowded.label_layout.tier, LayoutTier::LetterBadges);
        assert!(crowded.key_column.is_some());
        assert_eq!(
            crowded.plot_rect.width(),
            spec.narrow_plot_and_key().0.width()
        );
    }

    #[test]
    fn flow_legend_wraps_rows_and_grows_bottom_y() {
        let entries: Vec<LegendEntry> = (0..6)
            .map(|i| LegendEntry {
                label: format!("Long Frame Comparison Legend Entry Number {i:02}"),
                swatch: LegendSwatch::Box {
                    fill: Fill::new(colors::SERIES_BLUE, style::FILL_SWATCH),
                    stroke: Some(StrokeStyle::solid(colors::SERIES_BLUE, style::STROKE_JOINT)),
                },
            })
            .collect();
        let flow = layout_legend_flow(PxPoint::new(84.0, 532.0), 960.0, 18.0, 24.0, entries);
        assert_eq!(flow.items.len(), 6);
        assert!(flow.bottom_y > 560.0);
        assert!(flow.items.last().unwrap().0.y > 532.0);
    }
}
