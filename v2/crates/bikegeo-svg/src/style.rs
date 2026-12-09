//! Central typography tokens, stroke/fill design tokens, and semantic role
//! resolution shared across label layout, drawables, and SVG emission.

use bikegeo_core::{LayerStyle, StyleRole};

use crate::colors::{self, palette_color};

/// Estimates rendered sans-serif text dimensions `(width_px, height_px)` with safety padding.
pub fn measure_text(text: &str, font_size: f64, bold: bool) -> (f64, f64) {
    let weight = if bold { 1.07 } else { 1.0 };
    let units: f64 = text
        .chars()
        .map(|ch| match ch {
            'i' | 'l' | 'I' | '1' | '|' | '!' | '.' | ',' | ':' | ';' | '\'' => 0.28,
            'f' | 'j' | 'r' | 't' | '(' | ')' | '[' | ']' | '/' | '-' => 0.38,
            'm' | 'w' | 'M' | 'W' | '@' | '%' => 0.85,
            'A'..='Z' => 0.68,
            ' ' => 0.30,
            ch if ch.is_ascii() => 0.56,
            _ => 0.68,
        })
        .sum();
    let width = units * font_size * weight + 4.0;
    let height = font_size * 1.25;
    (width, height)
}

// Stroke widths (px) mapped onto diagram roles.
pub(crate) const STROKE_PILL_BORDER: f64 = 0.8;
pub(crate) const STROKE_HAIRLINE: f64 = 1.0;
pub(crate) const STROKE_LEADER: f64 = 1.1;
pub(crate) const STROKE_WORLD_AXES: f64 = 1.2;
pub(crate) const STROKE_LIGHT: f64 = 1.3;
pub(crate) const STROKE_LANDMARK: f64 = 1.4;
pub(crate) const STROKE_REGION: f64 = 1.5;
pub(crate) const STROKE_GROUND: f64 = 1.6;
pub(crate) const STROKE_JOINT: f64 = 1.8;
pub(crate) const STROKE_PRIMARY: f64 = 2.0;
pub(crate) const STROKE_EMPHASIS: f64 = 2.2;

// Dash-array tokens (px on / off).
pub(crate) const DASH_LONG: &str = "6 4";
pub(crate) const DASH_MEDIUM: &str = "5 3";
pub(crate) const DASH_AXIS: &str = "4 3";
pub(crate) const DASH_SHORT: &str = "3 2";

// Opacity & polygon fill budgets calibrated to avoid washing out overlaid lines.
pub(crate) const OPACITY_SECONDARY_SCALE: f64 = 0.72;
pub(crate) const OPACITY_MIN: f64 = 0.05;
pub(crate) const FILL_MIN: f64 = 0.03;
pub(crate) const FILL_SUBTLE: f64 = 0.08;
pub(crate) const FILL_NEUTRAL_BAND: f64 = 0.09;
pub(crate) const FILL_SOFT: f64 = 0.14;
pub(crate) const FILL_BAND: f64 = 0.18;
pub(crate) const FILL_SUBTLE_MAX: f64 = 0.20;
pub(crate) const FILL_BAND_MAX: f64 = 0.25;
pub(crate) const FILL_SOLID_MAX: f64 = 0.30;
pub(crate) const FILL_SWATCH: f64 = 0.25;
pub(crate) const FILL_SWATCH_MIN: f64 = 0.08;
pub(crate) const FILL_SWATCH_MAX: f64 = 0.35;
pub(crate) const FILL_ELLIPSE_SWATCH_MIN: f64 = 0.04;

// Semantic marker circle radii (px).
pub(crate) const MARKER_RADIUS_BADGE_ANCHOR: f64 = 2.2;
pub(crate) const MARKER_RADIUS_SMALL: f64 = 3.0;
pub(crate) const MARKER_RADIUS_FEATURE: f64 = 3.5;
pub(crate) const MARKER_RADIUS_JOINT: f64 = 3.6;
pub(crate) const MARKER_RADIUS_LANDMARK: f64 = 3.8;
pub(crate) const MARKER_RADIUS_CONTACT: f64 = 4.0;

/// Typography specification shared between label sizing (`label_layout`) and SVG emission.
#[derive(Copy, Clone, Debug, PartialEq)]
pub(crate) struct TextStyle {
    pub font_size: f64,
    pub weight: Option<u16>,
    pub baseline_offset: f64,
    pub pad_x: f64,
    pub pad_y: f64,
}

impl TextStyle {
    pub const fn new(
        font_size: f64,
        weight: Option<u16>,
        baseline_offset: f64,
        pad_x: f64,
        pad_y: f64,
    ) -> Self {
        Self {
            font_size,
            weight,
            baseline_offset,
            pad_x,
            pad_y,
        }
    }

    pub const fn plain(font_size: f64) -> Self {
        Self::new(font_size, None, 0.0, 0.0, 0.0)
    }

    pub const fn weighted(font_size: f64, weight: u16) -> Self {
        Self::new(font_size, Some(weight), 0.0, 0.0, 0.0)
    }

    pub fn is_bold(self) -> bool {
        self.weight.is_some_and(|w| w >= 600)
    }

    pub fn measure(self, text: &str) -> (f64, f64) {
        measure_text(text, self.font_size, self.is_bold())
    }

    pub fn measure_box(self, text: &str) -> (f64, f64) {
        let (tw, th) = self.measure(text);
        (tw + 2.0 * self.pad_x, th + 2.0 * self.pad_y)
    }

    pub fn centered_baseline(self, center_y: f64) -> f64 {
        center_y + self.baseline_offset
    }
}

pub(crate) const TITLE: TextStyle = TextStyle::weighted(18.0, 700);
pub(crate) const SUBTITLE: TextStyle = TextStyle::plain(12.0);
pub(crate) const PANEL_TITLE: TextStyle = TextStyle::weighted(12.0, 600);
pub(crate) const AXIS_TITLE: TextStyle = TextStyle::weighted(12.0, 600);
pub(crate) const WORLD_TICK: TextStyle = TextStyle::plain(10.0);
pub(crate) const PLOT_TICK: TextStyle = TextStyle::plain(11.0);
pub(crate) const AXIS_TAG: TextStyle = TextStyle::plain(11.0);
pub(crate) const LEGEND: TextStyle = TextStyle::plain(11.0);
pub(crate) const LEGEND_HEADER: TextStyle = TextStyle::weighted(12.0, 700);
pub(crate) const EMPTY_NOTE: TextStyle = TextStyle::plain(12.0);

pub(crate) const PILL_TITLE: TextStyle = TextStyle::new(11.0, Some(600), 3.8, 3.0, 2.0);
pub(crate) const PILL_TWO_LINE_TITLE: TextStyle = TextStyle::new(11.5, Some(600), 4.0, 4.0, 2.0);
pub(crate) const PILL_DETAIL: TextStyle = TextStyle::new(10.0, None, 0.0, 5.0, 4.0);
pub(crate) const BADGE: TextStyle = TextStyle::new(10.5, Some(700), 3.6, 0.0, 0.0);

pub(crate) const KEY_HEADER: TextStyle = TextStyle::weighted(12.0, 700);
pub(crate) const KEY_BADGE: TextStyle = TextStyle::weighted(9.5, 700);
pub(crate) const KEY_TITLE: TextStyle = TextStyle::weighted(10.5, 600);
pub(crate) const KEY_DETAIL: TextStyle = TextStyle::plain(9.5);
pub(crate) const KEY_SINGLE_LINE: TextStyle = TextStyle::plain(10.5);

/// Concrete SVG stroke parameters resolved from a [`StyleRole`] and [`LayerStyle`].
#[derive(Copy, Clone, Debug, PartialEq)]
pub(crate) struct StrokeStyle {
    pub color: &'static str,
    pub width: f64,
    pub opacity: f64,
    pub dash: Option<&'static str>,
}

impl StrokeStyle {
    pub const fn solid(color: &'static str, width: f64) -> Self {
        Self {
            color,
            width,
            opacity: 1.0,
            dash: None,
        }
    }

    pub const fn with_opacity(mut self, opacity: f64) -> Self {
        self.opacity = opacity;
        self
    }

    pub const fn with_dash(mut self, dash: Option<&'static str>) -> Self {
        self.dash = dash;
        self
    }
}

/// Whether styling is resolved for a 1:1 geometric [`crate::scene`] or an XY [`crate::plot`].
#[derive(Copy, Clone, Debug, PartialEq, Eq)]
pub(crate) enum StyleContext {
    Scene,
    Plot,
}

/// Resolves semantic role + layer style into concrete stroke parameters.
pub(crate) fn resolve_stroke(role: StyleRole, style: LayerStyle, ctx: StyleContext) -> StrokeStyle {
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
    let width = match (ctx, role) {
        (_, StyleRole::PrimaryOutline) => STROKE_PRIMARY,
        (_, StyleRole::Tire | StyleRole::Highlight) => STROKE_EMPHASIS,
        (_, StyleRole::SecondaryDetail | StyleRole::Reference | StyleRole::Guide) => STROKE_LIGHT,
        (_, StyleRole::Ground) => STROKE_GROUND,
        (_, StyleRole::Joint) => STROKE_JOINT,
        (_, StyleRole::Landmark | StyleRole::Uncertainty) => STROKE_LANDMARK,
        (StyleContext::Scene, StyleRole::Region) => STROKE_REGION,
        // Plot region bands are borderless shaded intervals beneath curves.
        (StyleContext::Plot, StyleRole::Region) => 0.0,
    };
    let opacity = match role {
        StyleRole::SecondaryDetail => {
            (OPACITY_SECONDARY_SCALE * style.opacity()).clamp(OPACITY_MIN, 1.0)
        }
        _ => style.opacity(),
    };
    let dash = match (ctx, role) {
        (_, StyleRole::Reference | StyleRole::Guide) => Some(DASH_MEDIUM),
        (_, StyleRole::Uncertainty) => Some(DASH_SHORT),
        (_, StyleRole::Ground | StyleRole::Joint | StyleRole::Landmark | StyleRole::Highlight) => {
            None
        }
        (StyleContext::Plot, StyleRole::Region) => None,
        (
            _,
            StyleRole::PrimaryOutline
            | StyleRole::SecondaryDetail
            | StyleRole::Tire
            | StyleRole::Region,
        ) => style.dashed.then_some(DASH_LONG),
    };
    StrokeStyle {
        color,
        width,
        opacity,
        dash,
    }
}

/// Resolves polygon/region fill opacity for a [`StyleRole`] and [`LayerStyle`].
pub(crate) fn region_fill_opacity(role: StyleRole, style: LayerStyle, ctx: StyleContext) -> f64 {
    let opacity = style.opacity();
    match ctx {
        StyleContext::Scene => {
            if role == StyleRole::Region {
                (FILL_SUBTLE * opacity).clamp(FILL_MIN, FILL_SUBTLE_MAX)
            } else {
                (FILL_SOFT * opacity).clamp(FILL_MIN, FILL_BAND_MAX)
            }
        }
        StyleContext::Plot => {
            if role == StyleRole::Region {
                let base = if style.series_index.is_some() {
                    FILL_BAND
                } else {
                    FILL_NEUTRAL_BAND
                };
                (base * opacity).clamp(FILL_MIN, FILL_BAND_MAX)
            } else {
                (FILL_BAND * opacity).clamp(FILL_MIN, FILL_SOLID_MAX)
            }
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn resolve_stroke_covers_scene_plot_series_neutral_opacity_and_dashes() {
        let s0 = LayerStyle::solid(0);
        let ghost = LayerStyle::ghost(1);
        let neutral = LayerStyle::neutral();

        let scene_region = resolve_stroke(StyleRole::Region, s0, StyleContext::Scene);
        assert_eq!(scene_region.width, STROKE_REGION);
        assert_eq!(scene_region.color, colors::SERIES_BLUE);
        assert_eq!(scene_region.dash, None);

        let plot_region = resolve_stroke(StyleRole::Region, ghost, StyleContext::Plot);
        assert_eq!(plot_region.width, 0.0);
        assert_eq!(plot_region.color, colors::SERIES_ORANGE);
        assert_eq!(plot_region.dash, None);

        let neutral_outline =
            resolve_stroke(StyleRole::PrimaryOutline, neutral, StyleContext::Scene);
        assert_eq!(neutral_outline.color, colors::INK_PRIMARY);
        assert_eq!(neutral_outline.width, STROKE_PRIMARY);
        assert_eq!(neutral_outline.dash, None);

        let ghost_outline = resolve_stroke(StyleRole::PrimaryOutline, ghost, StyleContext::Scene);
        assert_eq!(ghost_outline.dash, Some(DASH_LONG));
        assert!((ghost_outline.opacity - 0.55).abs() < 1e-12);

        let dim = LayerStyle::new(None, 0.01, false).unwrap();
        let secondary = resolve_stroke(StyleRole::SecondaryDetail, dim, StyleContext::Scene);
        assert_eq!(secondary.color, colors::STROKE_SUBTLE);
        assert_eq!(secondary.opacity, OPACITY_MIN);

        let full_secondary = resolve_stroke(StyleRole::SecondaryDetail, s0, StyleContext::Plot);
        assert_eq!(full_secondary.color, colors::SERIES_BLUE);
        assert!((full_secondary.opacity - OPACITY_SECONDARY_SCALE).abs() < 1e-12);

        assert_eq!(
            resolve_stroke(StyleRole::Reference, neutral, StyleContext::Plot).dash,
            Some(DASH_MEDIUM)
        );
        assert_eq!(
            resolve_stroke(StyleRole::Guide, neutral, StyleContext::Scene).dash,
            Some(DASH_MEDIUM)
        );
        assert_eq!(
            resolve_stroke(StyleRole::Uncertainty, ghost, StyleContext::Scene).dash,
            Some(DASH_SHORT)
        );
        assert_eq!(
            resolve_stroke(StyleRole::Joint, ghost, StyleContext::Scene).dash,
            None
        );
    }

    #[test]
    fn region_fill_opacity_resolves_contexts_roles_series_and_clamps() {
        let s0 = LayerStyle::solid(0);
        let ghost = LayerStyle::ghost(0);
        let neutral = LayerStyle::neutral();
        let min_style = LayerStyle::new(Some(0), 0.01, false).unwrap();

        assert!(
            (region_fill_opacity(StyleRole::Region, s0, StyleContext::Scene) - FILL_SUBTLE).abs()
                < 1e-12
        );
        assert!(
            (region_fill_opacity(StyleRole::PrimaryOutline, s0, StyleContext::Scene) - FILL_SOFT)
                .abs()
                < 1e-12
        );

        assert!(
            (region_fill_opacity(StyleRole::Region, s0, StyleContext::Plot) - FILL_BAND).abs()
                < 1e-12
        );
        assert!(
            (region_fill_opacity(StyleRole::Region, neutral, StyleContext::Plot)
                - FILL_NEUTRAL_BAND)
                .abs()
                < 1e-12
        );
        assert!(
            (region_fill_opacity(StyleRole::Region, ghost, StyleContext::Plot)
                - FILL_BAND * ghost.opacity())
            .abs()
                < 1e-12
        );
        assert!(
            (region_fill_opacity(StyleRole::PrimaryOutline, s0, StyleContext::Plot) - FILL_BAND)
                .abs()
                < 1e-12
        );
        assert_eq!(
            region_fill_opacity(StyleRole::Region, min_style, StyleContext::Scene),
            FILL_MIN
        );
        assert_eq!(
            region_fill_opacity(StyleRole::Region, min_style, StyleContext::Plot),
            FILL_MIN
        );
    }
}
