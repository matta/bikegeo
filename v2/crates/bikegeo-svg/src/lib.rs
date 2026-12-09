//! Deterministic, zero-dependency SVG renderer for `bikegeo-core` scene primitives.

#![expect(missing_docs, reason = "not yet documented")]

pub mod label_layout;

pub use label_layout::LayoutTier;

use label_layout::{
    Annotation, FillMode, LayoutResult, Obstacle, PxPoint, PxRect, Tier1Content, arc_obstacles,
    layout_badges, layout_labels, layout_labels_with_content, measure_text,
};
use std::fmt::Write;

use bikegeo_core::GroundPlacement;
use bikegeo_core::{BrpAngle, Mm};
use bikegeo_core::{FeatureKind, Features};
use bikegeo_core::{LayerStyle, Scene, Shape, StyleRole};
use bikegeo_core::{OverlayScene, SagSensitivityScene};
use bikegeo_core::{PartLocal, Point, Transform, World};
use bikegeo_core::{Placement, Tree};

/// Shared color scheme for every generated SVG so plots, feature views, and
/// placement diagrams use one consistent palette and neutral hierarchy.
///
/// Every text, series, and accent color meets WCAG 2.1 AA (≥ 4.5:1) against
/// both `CANVAS_BG` and `PLOT_BG`, `STROKE_SUBTLE` meets WCAG 2.1 non-text
/// contrast (≥ 3.0:1), and `PALETTE` is verified in unit tests for pairwise
/// separation under normal vision, deuteranopia, protanopia, and tritanopia.
pub mod colors {
    // Surfaces & decorative structural lines
    pub const CANVAS_BG: &str = "#ffffff";
    pub const PLOT_BG: &str = "#fafafa";
    pub const GRID_LINE: &str = "#e5e7eb";
    pub const BORDER: &str = "#d1d5db";
    pub const LEADER_LINE: &str = "#d1d5db";

    // Typography & neutral strokes (darkest to lightest; all text inks ≥ 4.5:1)
    pub const INK_PRIMARY: &str = "#111827";
    pub const INK_BODY: &str = "#1f2937";
    pub const INK_LABEL: &str = "#374151";
    pub const INK_MUTED: &str = "#4b5563";
    pub const STROKE_SECONDARY: &str = "#6b7280";
    /// Secondary graphical stroke (e.g. reference frame tubes): ≥ 3.0:1 on `PLOT_BG`.
    pub const STROKE_SUBTLE: &str = "#737b87";

    // Semantic accents (coordinate axes carry +X/+Y labels; uncertainty is dashed)
    pub const AXIS_X: &str = "#b91c1c";
    pub const AXIS_Y: &str = "#15803d";
    pub const UNCERTAINTY: &str = "#dc2626";

    // Categorical series / link palette (Okabe-Ito / Paul Tol derived; ≥ 4.5:1
    // for text on both white and plot backgrounds, separated under CVD)
    pub const SERIES_BLUE: &str = "#004488";
    pub const SERIES_ORANGE: &str = "#b84a00";
    pub const SERIES_TEAL: &str = "#008060";
    pub const SERIES_MAGENTA: &str = "#992266";
    pub const PALETTE: [&str; 4] = [SERIES_BLUE, SERIES_ORANGE, SERIES_TEAL, SERIES_MAGENTA];
}

fn palette_color(idx: usize) -> &'static str {
    colors::PALETTE[idx % colors::PALETTE.len()]
}

fn escape_xml(s: &str) -> String {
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

#[derive(Copy, Clone)]
struct Viewport {
    x0: f64,
    y0: f64,
    w: f64,
    h: f64,
    world_cx: f64,
    world_cy: f64,
    scale: f64,
}

impl Viewport {
    #[expect(
        clippy::too_many_arguments,
        reason = "the drawing bounds and canvas size are independent scalar coordinates"
    )]
    fn from_bounds(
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

    fn px(&self, pt: Point<World>) -> (f64, f64) {
        self.px_xy(pt.x().value(), pt.y().value())
    }

    fn px_xy(&self, wx: f64, wy: f64) -> (f64, f64) {
        let sx = self.x0 + self.w / 2.0 + (wx - self.world_cx) * self.scale;
        let sy = self.y0 + self.h / 2.0 - (wy - self.world_cy) * self.scale;
        (sx, sy)
    }
}

/// Renders a BB-anchored multi-frame fit-envelope overlay with a zoomed BRP inset.
pub fn render_overlay_svg(scene: &OverlayScene) -> String {
    let mut svg = String::with_capacity(16_384);
    let _ = writeln!(
        svg,
        r##"<svg xmlns="http://www.w3.org/2000/svg" width="1160" height="700" viewBox="0 0 1160 700" font-family="ui-sans-serif, system-ui, -apple-system, sans-serif">"##
    );
    let _ = writeln!(
        svg,
        r##"  <rect width="1160" height="700" fill="{}"/>"##,
        colors::CANVAS_BG
    );

    // Header
    let _ = writeln!(
        svg,
        r##"  <text x="36" y="34" font-size="18" font-weight="700" fill="{}">{}</text>"##,
        colors::INK_PRIMARY,
        escape_xml(&scene.title)
    );
    let _ = writeln!(
        svg,
        r##"  <text x="36" y="54" font-size="12" fill="{}">State: {} · Units: mm / deg · BRP height R = {:.1} mm · Target HandGrip = ({:.1}, {:.1}) mm</text>"##,
        colors::INK_MUTED,
        scene.load_state.label(),
        scene.brp_height.value(),
        scene.target_grip.x().value(),
        scene.target_grip.y().value()
    );

    // Left full-bike viewport + right zoomed BRP viewport
    let full_vp = Viewport::from_bounds(44.0, 74.0, 620.0, 560.0, -520.0, 780.0, -40.0, 860.0);

    let mut zoom_min_x = scene.uncertainty_center.x().value();
    let mut zoom_max_x = scene.uncertainty_center.x().value();
    let mut zoom_min_y = scene.uncertainty_center.y().value();
    let mut zoom_max_y = scene.uncertainty_center.y().value();
    for f in &scene.frames {
        for c in f.brp_corners {
            zoom_min_x = zoom_min_x.min(c.x().value());
            zoom_max_x = zoom_max_x.max(c.x().value());
            zoom_min_y = zoom_min_y.min(c.y().value());
            zoom_max_y = zoom_max_y.max(c.y().value());
        }
    }
    for lm in &scene.landmarks {
        zoom_min_x = zoom_min_x.min(lm.point.x().value());
        zoom_max_x = zoom_max_x.max(lm.point.x().value());
        zoom_min_y = zoom_min_y.min(lm.point.y().value());
        zoom_max_y = zoom_max_y.max(lm.point.y().value());
    }
    let zoom_pad = 18.0;
    let zoom_vp = Viewport::from_bounds(
        704.0,
        74.0,
        420.0,
        356.0,
        zoom_min_x - zoom_pad,
        zoom_max_x + zoom_pad,
        zoom_min_y - zoom_pad,
        zoom_max_y + zoom_pad,
    );

    // ClipPaths
    let _ = writeln!(svg, "  <defs>");
    let _ = writeln!(
        svg,
        r##"    <clipPath id="full-clip"><rect x="{:.2}" y="{:.2}" width="{:.2}" height="{:.2}"/></clipPath>"##,
        full_vp.x0, full_vp.y0, full_vp.w, full_vp.h
    );
    let _ = writeln!(
        svg,
        r##"    <clipPath id="zoom-clip"><rect x="{:.2}" y="{:.2}" width="{:.2}" height="{:.2}"/></clipPath>"##,
        zoom_vp.x0, zoom_vp.y0, zoom_vp.w, zoom_vp.h
    );
    let _ = writeln!(svg, "  </defs>");

    // Panel frames & titles
    let _ = writeln!(
        svg,
        r##"  <rect x="{:.2}" y="{:.2}" width="{:.2}" height="{:.2}" fill="{}" stroke="{}"/>"##,
        full_vp.x0,
        full_vp.y0,
        full_vp.w,
        full_vp.h,
        colors::PLOT_BG,
        colors::BORDER
    );
    let _ = writeln!(
        svg,
        r##"  <text x="{:.2}" y="{:.2}" font-size="12" font-weight="600" fill="{}">BB-Anchored Whole-Bike Envelope (mm from BB)</text>"##,
        full_vp.x0 + 10.0,
        full_vp.y0 + 18.0,
        colors::INK_LABEL
    );

    let _ = writeln!(
        svg,
        r##"  <rect x="{:.2}" y="{:.2}" width="{:.2}" height="{:.2}" fill="{}" stroke="{}"/>"##,
        zoom_vp.x0,
        zoom_vp.y0,
        zoom_vp.w,
        zoom_vp.h,
        colors::PLOT_BG,
        colors::BORDER
    );
    let _ = writeln!(
        svg,
        r##"  <text x="{:.2}" y="{:.2}" font-size="12" font-weight="600" fill="{}">Zoomed BRP Parallelograms, Arc &amp; Trial Landmarks</text>"##,
        zoom_vp.x0 + 10.0,
        zoom_vp.y0 + 18.0,
        colors::INK_LABEL
    );

    // Full-bike grid & BB origin
    let _ = writeln!(svg, r##"  <g clip-path="url(#full-clip)">"##);
    for gx in (-400..=700).step_by(200) {
        let (x, _) = full_vp.px_xy(gx as f64, 0.0);
        let _ = writeln!(
            svg,
            r##"    <line x1="{x:.2}" y1="{:.2}" x2="{x:.2}" y2="{:.2}" stroke="{}" stroke-width="1"/>"##,
            full_vp.y0,
            full_vp.y0 + full_vp.h,
            colors::GRID_LINE
        );
    }
    for gy in (0..=800).step_by(200) {
        let (_, y) = full_vp.px_xy(0.0, gy as f64);
        let _ = writeln!(
            svg,
            r##"    <line x1="{:.2}" y1="{y:.2}" x2="{:.2}" y2="{y:.2}" stroke="{}" stroke-width="1"/>"##,
            full_vp.x0,
            full_vp.x0 + full_vp.w,
            colors::GRID_LINE
        );
    }
    let (bb_x, bb_y) = full_vp.px_xy(0.0, 0.0);
    let _ = writeln!(
        svg,
        r##"    <circle cx="{bb_x:.2}" cy="{bb_y:.2}" r="4" fill="{}"/>"##,
        colors::INK_PRIMARY
    );
    let _ = writeln!(
        svg,
        r##"    <text x="{:.2}" y="{:.2}" font-size="11" fill="{}">BB (0,0)</text>"##,
        bb_x + 7.0,
        bb_y + 14.0,
        colors::INK_PRIMARY
    );

    // Anchor tubes & stem reach segments & target hand oval in full view
    for frame in &scene.frames {
        let color = palette_color(frame.color_index);
        if let Some(tubes) = &frame.anchor_tubes {
            for &(a, b) in tubes {
                let (ax, ay) = full_vp.px(a);
                let (bx, by) = full_vp.px(b);
                let _ = writeln!(
                    svg,
                    r##"    <line x1="{ax:.2}" y1="{ay:.2}" x2="{bx:.2}" y2="{by:.2}" stroke="{}" stroke-width="2" stroke-dasharray="4 3"/>"##,
                    colors::STROKE_SUBTLE
                );
            }
        }
        for &(a, b) in &frame.stem_segments {
            let (ax, ay) = full_vp.px(a);
            let (bx, by) = full_vp.px(b);
            let _ = writeln!(
                svg,
                r##"    <line x1="{ax:.2}" y1="{ay:.2}" x2="{bx:.2}" y2="{by:.2}" stroke="{color}" stroke-width="1.2" stroke-opacity="0.32"/>"##
            );
        }
    }

    // Target HandGrip + acceptance GripOval in full view
    let (gx, gy) = full_vp.px(scene.target_grip);
    let oval_rx = scene.grip_oval.semi_major.value() * full_vp.scale;
    let oval_ry = scene.grip_oval.semi_minor.value() * full_vp.scale;
    // SVG Y is downward, so CCW math heading rotates clockwise by -heading in SVG coords.
    let oval_rot_svg = -scene.grip_oval.major_axis_heading.deg().value();
    let _ = writeln!(
        svg,
        r##"    <ellipse cx="{gx:.2}" cy="{gy:.2}" rx="{oval_rx:.2}" ry="{oval_ry:.2}" transform="rotate({oval_rot_svg:.2} {gx:.2} {gy:.2})" fill="{}" fill-opacity="0.08" stroke="{}" stroke-width="1.5"/>"##,
        colors::INK_PRIMARY,
        colors::INK_PRIMARY
    );
    let _ = writeln!(
        svg,
        r##"    <circle cx="{gx:.2}" cy="{gy:.2}" r="3.5" fill="{}"/>"##,
        colors::INK_PRIMARY
    );
    let _ = writeln!(
        svg,
        r##"    <text x="{:.2}" y="{:.2}" font-size="11" font-weight="600" fill="{}">Target HandGrip + Oval</text>"##,
        gx - 115.0,
        gy - 28.0,
        colors::INK_PRIMARY
    );
    let _ = writeln!(
        svg,
        r##"    <text x="{:.2}" y="{:.2}" font-size="10" fill="{}">({:.1}, {:.1}) mm</text>"##,
        gx - 115.0,
        gy - 15.0,
        colors::INK_LABEL,
        scene.target_grip.x().value(),
        scene.target_grip.y().value()
    );

    draw_brp_elements(&mut svg, scene, &full_vp, false);
    let _ = writeln!(svg, "  </g>");

    // Zoomed panel grid & BRP elements
    let _ = writeln!(svg, r##"  <g clip-path="url(#zoom-clip)">"##);
    let x_start = ((zoom_min_x - zoom_pad) / 10.0).floor() as i32 * 10;
    let x_end = ((zoom_max_x + zoom_pad) / 10.0).ceil() as i32 * 10;
    for gx_mm in (x_start..=x_end).step_by(10) {
        let (x, _) = zoom_vp.px_xy(gx_mm as f64, 0.0);
        let _ = writeln!(
            svg,
            r##"    <line x1="{x:.2}" y1="{:.2}" x2="{x:.2}" y2="{:.2}" stroke="{}" stroke-width="1"/>"##,
            zoom_vp.y0,
            zoom_vp.y0 + zoom_vp.h,
            colors::GRID_LINE
        );
    }
    let y_start = ((zoom_min_y - zoom_pad) / 10.0).floor() as i32 * 10;
    let y_end = ((zoom_max_y + zoom_pad) / 10.0).ceil() as i32 * 10;
    for gy_mm in (y_start..=y_end).step_by(10) {
        let (_, y) = zoom_vp.px_xy(0.0, gy_mm as f64);
        let _ = writeln!(
            svg,
            r##"    <line x1="{:.2}" y1="{y:.2}" x2="{:.2}" y2="{y:.2}" stroke="{}" stroke-width="1"/>"##,
            zoom_vp.x0,
            zoom_vp.x0 + zoom_vp.w,
            colors::GRID_LINE
        );
    }
    draw_brp_elements(&mut svg, scene, &zoom_vp, true);
    let _ = writeln!(svg, "  </g>");

    // Full viewport axis annotations
    for gx in [-400, -200, 0, 200, 400, 600] {
        let (x, _) = full_vp.px_xy(gx as f64, 0.0);
        let _ = writeln!(
            svg,
            r##"  <text x="{x:.2}" y="{:.2}" text-anchor="middle" font-size="10" fill="{}">{gx}</text>"##,
            full_vp.y0 + full_vp.h + 15.0,
            colors::STROKE_SECONDARY
        );
    }
    for gy in [0, 200, 400, 600, 800] {
        let (_, y) = full_vp.px_xy(0.0, gy as f64);
        let _ = writeln!(
            svg,
            r##"  <text x="{:.2}" y="{:.2}" text-anchor="end" font-size="10" fill="{}">{gy}</text>"##,
            full_vp.x0 - 6.0,
            y + 3.5,
            colors::STROKE_SECONDARY
        );
    }

    // Legend box (bottom right)
    let leg_x = 704.0;
    let leg_y = 446.0;
    let _ = writeln!(
        svg,
        r##"  <rect x="{leg_x:.2}" y="{leg_y:.2}" width="420" height="188" fill="{}" stroke="{}"/>"##,
        colors::CANVAS_BG,
        colors::BORDER
    );
    let _ = writeln!(
        svg,
        r##"  <text x="{:.2}" y="{:.2}" font-size="12" font-weight="700" fill="{}">Legend</text>"##,
        leg_x + 12.0,
        leg_y + 20.0,
        colors::INK_PRIMARY
    );
    for (idx, frame) in scene.frames.iter().enumerate() {
        let y = leg_y + 42.0 + (idx as f64) * 22.0;
        let color = palette_color(frame.color_index);
        let _ = writeln!(
            svg,
            r##"  <rect x="{:.2}" y="{:.2}" width="14" height="10" fill="{color}" fill-opacity="0.25" stroke="{color}" stroke-width="1.8"/>"##,
            leg_x + 12.0,
            y - 9.0
        );
        let _ = writeln!(
            svg,
            r##"  <text x="{:.2}" y="{y:.2}" font-size="11" fill="{}">{}</text>"##,
            leg_x + 34.0,
            colors::INK_BODY,
            escape_xml(&frame.label)
        );
    }
    let note_y = leg_y + 46.0 + (scene.frames.len() as f64) * 22.0;
    let _ = writeln!(
        svg,
        r##"  <line x1="{:.2}" y1="{:.2}" x2="{:.2}" y2="{:.2}" stroke="{}" stroke-width="1.6" stroke-dasharray="5 3"/>"##,
        leg_x + 12.0,
        note_y - 4.0,
        leg_x + 28.0,
        note_y - 4.0,
        colors::INK_PRIMARY
    );
    let _ = writeln!(
        svg,
        r##"  <text x="{:.2}" y="{note_y:.2}" font-size="11" fill="{}">Constant BRP height arc (R = {:.1} mm)</text>"##,
        leg_x + 34.0,
        colors::INK_MUTED,
        scene.brp_height.value()
    );
    let ell_y = note_y + 20.0;
    let _ = writeln!(
        svg,
        r##"  <ellipse cx="{:.2}" cy="{:.2}" rx="7" ry="4" fill="none" stroke="{}" stroke-width="1.4" stroke-dasharray="3 2"/>"##,
        leg_x + 20.0,
        ell_y - 4.0,
        colors::UNCERTAINTY
    );
    let _ = writeln!(
        svg,
        r##"  <text x="{:.2}" y="{ell_y:.2}" font-size="11" fill="{}">1σ / 2σ survey BRP uncertainty (±{:.2}, ±{:.2} mm)</text>"##,
        leg_x + 34.0,
        colors::INK_MUTED,
        scene.sigma_brp_x.value(),
        scene.sigma_brp_y.value()
    );
    let grip_y = ell_y + 20.0;
    let _ = writeln!(
        svg,
        r##"  <ellipse cx="{:.2}" cy="{:.2}" rx="7" ry="4" fill="{}" fill-opacity="0.08" stroke="{}" stroke-width="1.3"/>"##,
        leg_x + 20.0,
        grip_y - 4.0,
        colors::INK_PRIMARY,
        colors::INK_PRIMARY
    );
    let _ = writeln!(
        svg,
        r##"  <circle cx="{:.2}" cy="{:.2}" r="2.2" fill="{}"/>"##,
        leg_x + 20.0,
        grip_y - 4.0,
        colors::INK_PRIMARY
    );
    let _ = writeln!(
        svg,
        r##"  <text x="{:.2}" y="{grip_y:.2}" font-size="11" fill="{}">Target HandGrip: ({:.1}, {:.1}) mm</text>"##,
        leg_x + 34.0,
        colors::INK_MUTED,
        scene.target_grip.x().value(),
        scene.target_grip.y().value()
    );

    let _ = writeln!(svg, "</svg>");
    svg
}

fn draw_brp_elements(svg: &mut String, scene: &OverlayScene, vp: &Viewport, draw_labels: bool) {
    // BRP parallelograms
    for frame in &scene.frames {
        let color = palette_color(frame.color_index);
        let pts: Vec<String> = frame
            .brp_corners
            .iter()
            .map(|&p| {
                let (x, y) = vp.px(p);
                format!("{x:.2},{y:.2}")
            })
            .collect();
        let _ = writeln!(
            svg,
            r##"    <polygon points="{}" fill="{color}" fill-opacity="0.18" stroke="{color}" stroke-width="2"/>"##,
            pts.join(" ")
        );
    }

    // Constant-height BRP arc across [68°..78°] BRP angle
    let mut arc_pts = Vec::new();
    for step in 0..=80 {
        let sa = BrpAngle::try_new(68.0 + (step as f64) * 0.125).expect("step is finite");
        let h = sa.to_ccw_heading().to_radians();
        let wx = scene.brp_height.value() * h.cos();
        let wy = scene.brp_height.value() * h.sin();
        let (px, py) = vp.px_xy(wx, wy);
        arc_pts.push(format!("{px:.2},{py:.2}"));
    }
    let _ = writeln!(
        svg,
        r##"    <polyline points="{}" fill="none" stroke="{}" stroke-width="1.6" stroke-dasharray="5 3"/>"##,
        arc_pts.join(" "),
        colors::INK_PRIMARY
    );

    // 1σ and 2σ survey uncertainty ellipses around uncertainty_center
    let (ux, uy) = vp.px(scene.uncertainty_center);
    for (k, opacity) in [(2.0, "0.6"), (1.0, "0.95")] {
        let rx = scene.sigma_brp_x.value() * k * vp.scale;
        let ry = scene.sigma_brp_y.value() * k * vp.scale;
        let _ = writeln!(
            svg,
            r##"    <ellipse cx="{ux:.2}" cy="{uy:.2}" rx="{rx:.2}" ry="{ry:.2}" fill="none" stroke="{}" stroke-opacity="{opacity}" stroke-width="1.4" stroke-dasharray="3 2"/>"##,
            colors::UNCERTAINTY
        );
    }

    // Trial landmarks
    for (idx, lm) in scene.landmarks.iter().enumerate() {
        let (lx, ly) = vp.px(lm.point);
        let _ = writeln!(
            svg,
            r##"    <circle cx="{lx:.2}" cy="{ly:.2}" r="4.2" fill="{}" stroke="{}" stroke-width="1.2"/>"##,
            colors::INK_PRIMARY,
            colors::CANVAS_BG
        );
        if draw_labels {
            let dy = if idx % 2 == 0 { -10.0 } else { 18.0 };
            let _ = writeln!(
                svg,
                r##"    <text x="{:.2}" y="{:.2}" font-size="11" font-weight="600" fill="{}">{} ({:.2}°)</text>"##,
                lx + 8.0,
                ly + dy,
                colors::INK_PRIMARY,
                escape_xml(&lm.label),
                lm.brp_angle.value()
            );
        }
    }
}

/// Renders a fork-A2C / sag sensitivity chart showing reachable BRP angles.
pub fn render_sag_sensitivity_svg(scene: &SagSensitivityScene) -> String {
    let mut svg = String::with_capacity(12_288);
    let _ = writeln!(
        svg,
        r##"<svg xmlns="http://www.w3.org/2000/svg" width="960" height="560" viewBox="0 0 960 560" font-family="ui-sans-serif, system-ui, -apple-system, sans-serif">"##
    );
    let _ = writeln!(
        svg,
        r##"  <rect width="960" height="560" fill="{}"/>"##,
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
        r##"  <text x="40" y="54" font-size="12" fill="{}">State: {} · Units: mm / deg · Fixed BRP height = {:.1} mm</text>"##,
        colors::INK_MUTED,
        scene.load_state.label(),
        scene.brp_height.value()
    );

    let plot_x0 = 84.0;
    let plot_y0 = 76.0;
    let plot_w = 820.0;
    let plot_h = 390.0;

    let min_a2c = scene.a2c_range.0.value();
    let max_a2c = scene.a2c_range.1.value();

    let mut min_sa = scene
        .target_angle_band
        .0
        .value()
        .min(scene.target_angle_band.1.value());
    let mut max_sa = scene
        .target_angle_band
        .0
        .value()
        .max(scene.target_angle_band.1.value());
    for c in &scene.curves {
        for s in &c.samples {
            min_sa = min_sa.min(s.min_brp_angle.value());
            max_sa = max_sa.max(s.max_brp_angle.value());
        }
    }
    let y_min = (min_sa - 0.35).floor();
    let y_max = (max_sa + 0.35).ceil();

    let to_px = |a2c: f64, sa: f64| -> (f64, f64) {
        let tx = (a2c - min_a2c) / (max_a2c - min_a2c).max(1.0);
        let ty = (sa - y_min) / (y_max - y_min).max(0.1);
        (plot_x0 + tx * plot_w, plot_y0 + plot_h - ty * plot_h)
    };

    let _ = writeln!(
        svg,
        r##"  <rect x="{plot_x0:.2}" y="{plot_y0:.2}" width="{plot_w:.2}" height="{plot_h:.2}" fill="{}" stroke="{}"/>"##,
        colors::PLOT_BG,
        colors::BORDER
    );

    // Y gridlines (0.5 deg steps)
    let mut y_tick = (y_min * 2.0).ceil() / 2.0;
    while y_tick <= y_max + 1e-6 {
        let (_, py) = to_px(min_a2c, y_tick);
        let _ = writeln!(
            svg,
            r##"  <line x1="{plot_x0:.2}" y1="{py:.2}" x2="{:.2}" y2="{py:.2}" stroke="{}" stroke-width="1"/>"##,
            plot_x0 + plot_w,
            colors::GRID_LINE
        );
        let _ = writeln!(
            svg,
            r##"  <text x="{:.2}" y="{:.2}" text-anchor="end" font-size="11" fill="{}">{y_tick:.1}°</text>"##,
            plot_x0 - 8.0,
            py + 4.0,
            colors::STROKE_SECONDARY
        );
        y_tick += 0.5;
    }

    // X gridlines (5 mm steps)
    let mut x_tick = (min_a2c / 5.0).ceil() * 5.0;
    while x_tick <= max_a2c + 1e-6 {
        let (px, _) = to_px(x_tick, y_min);
        let _ = writeln!(
            svg,
            r##"  <line x1="{px:.2}" y1="{plot_y0:.2}" x2="{px:.2}" y2="{:.2}" stroke="{}" stroke-width="1"/>"##,
            plot_y0 + plot_h,
            colors::GRID_LINE
        );
        let _ = writeln!(
            svg,
            r##"  <text x="{px:.2}" y="{:.2}" text-anchor="middle" font-size="11" fill="{}">{x_tick:.0}</text>"##,
            plot_y0 + plot_h + 18.0,
            colors::STROKE_SECONDARY
        );
        x_tick += 5.0;
    }

    // Target BRP-angle band (460 mm to 455 mm)
    let band_lo = scene
        .target_angle_band
        .0
        .value()
        .min(scene.target_angle_band.1.value());
    let band_hi = scene
        .target_angle_band
        .0
        .value()
        .max(scene.target_angle_band.1.value());
    let (_, by_hi) = to_px(min_a2c, band_hi);
    let (_, by_lo) = to_px(min_a2c, band_lo);
    let _ = writeln!(
        svg,
        r##"  <rect x="{plot_x0:.2}" y="{by_hi:.2}" width="{plot_w:.2}" height="{:.2}" fill="{}" fill-opacity="0.09"/>"##,
        (by_lo - by_hi).max(1.0),
        colors::INK_PRIMARY
    );
    let _ = writeln!(
        svg,
        r##"  <line x1="{plot_x0:.2}" y1="{by_lo:.2}" x2="{:.2}" y2="{by_lo:.2}" stroke="{}" stroke-width="1.3" stroke-dasharray="4 3"/>"##,
        plot_x0 + plot_w,
        colors::INK_PRIMARY
    );
    let _ = writeln!(
        svg,
        r##"  <line x1="{plot_x0:.2}" y1="{by_hi:.2}" x2="{:.2}" y2="{by_hi:.2}" stroke="{}" stroke-width="1.3" stroke-dasharray="4 3"/>"##,
        plot_x0 + plot_w,
        colors::INK_PRIMARY
    );
    let _ = writeln!(
        svg,
        r##"  <text x="{:.2}" y="{:.2}" text-anchor="end" font-size="11" font-weight="600" fill="{}">Target band 460–455 mm ({band_lo:.2}°–{band_hi:.2}°)</text>"##,
        plot_x0 + plot_w - 8.0,
        by_hi - 5.0,
        colors::INK_PRIMARY
    );

    // Fork dynamic A2C vertical markers (greedy lane-packing avoids horizontal collisions)
    let mut visible_markers: Vec<(f64, &str)> = scene
        .fork_markers
        .iter()
        .filter(|m| m.dynamic_a2c.value() >= min_a2c && m.dynamic_a2c.value() <= max_a2c)
        .map(|m| (to_px(m.dynamic_a2c.value(), y_min).0, m.label.as_str()))
        .collect();
    visible_markers.sort_by(|a, b| a.0.total_cmp(&b.0));

    let mut lane_end_x: Vec<f64> = Vec::new();
    for (mx, label) in visible_markers {
        let _ = writeln!(
            svg,
            r##"  <line x1="{mx:.2}" y1="{plot_y0:.2}" x2="{mx:.2}" y2="{:.2}" stroke="{}" stroke-width="1.1" stroke-dasharray="3 3"/>"##,
            plot_y0 + plot_h,
            colors::STROKE_SECONDARY
        );
        let label_x = mx + 4.0;
        let est_w = (label.chars().count() as f64) * 6.5 + 10.0;
        let lane = lane_end_x
            .iter()
            .position(|&end_x| end_x <= label_x)
            .unwrap_or_else(|| {
                lane_end_x.push(0.0);
                lane_end_x.len() - 1
            });
        lane_end_x[lane] = label_x + est_w;
        let label_y = plot_y0 + 16.0 + (lane as f64) * 14.0;
        let _ = writeln!(
            svg,
            r##"  <text x="{label_x:.2}" y="{label_y:.2}" font-size="10" fill="{}" paint-order="stroke" stroke="{}" stroke-width="3" stroke-linejoin="round">{}</text>"##,
            colors::INK_LABEL,
            colors::PLOT_BG,
            escape_xml(label)
        );
    }

    // Frame reachable ribbons
    for curve in &scene.curves {
        if curve.samples.is_empty() {
            continue;
        }
        let color = palette_color(curve.color_index);
        let mut poly_pts = Vec::with_capacity(curve.samples.len() * 2);
        let mut top_pts = Vec::with_capacity(curve.samples.len());
        let mut bot_pts = Vec::with_capacity(curve.samples.len());
        for s in &curve.samples {
            let (tx, ty) = to_px(s.dynamic_a2c.value(), s.max_brp_angle.value());
            let (bx, by) = to_px(s.dynamic_a2c.value(), s.min_brp_angle.value());
            top_pts.push(format!("{tx:.2},{ty:.2}"));
            bot_pts.push(format!("{bx:.2},{by:.2}"));
            poly_pts.push(format!("{tx:.2},{ty:.2}"));
        }
        for p in bot_pts.iter().rev() {
            poly_pts.push(p.clone());
        }
        let _ = writeln!(
            svg,
            r##"  <polygon points="{}" fill="{color}" fill-opacity="0.18"/>"##,
            poly_pts.join(" ")
        );
        let _ = writeln!(
            svg,
            r##"  <polyline points="{}" fill="none" stroke="{color}" stroke-width="2"/>"##,
            top_pts.join(" ")
        );
        let _ = writeln!(
            svg,
            r##"  <polyline points="{}" fill="none" stroke="{color}" stroke-width="2"/>"##,
            bot_pts.join(" ")
        );
    }

    // Axis titles & legend
    let _ = writeln!(
        svg,
        r##"  <text x="{:.2}" y="502" text-anchor="middle" font-size="12" font-weight="600" fill="{}">Dynamic Fork Axle-to-Crown (mm)</text>"##,
        plot_x0 + plot_w / 2.0,
        colors::INK_LABEL
    );
    let _ = writeln!(
        svg,
        r##"  <text x="24" y="{:.2}" text-anchor="middle" font-size="12" font-weight="600" fill="{}" transform="rotate(-90 24 {:.2})">BRP Angle (° · slacker ↓ / steeper ↑)</text>"##,
        plot_y0 + plot_h / 2.0,
        colors::INK_LABEL,
        plot_y0 + plot_h / 2.0
    );

    for (idx, curve) in scene.curves.iter().enumerate() {
        let lx = plot_x0 + (idx as f64) * 280.0;
        let ly = 532.0;
        let color = palette_color(curve.color_index);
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
            escape_xml(&curve.label)
        );
    }

    let _ = writeln!(svg, "</svg>");
    svg
}

fn feature_kind_label(kind: FeatureKind) -> String {
    match kind {
        FeatureKind::SteererClamp { clamp_height } => {
            format!("steerer clamp, {:.1} mm tall", clamp_height.value())
        }
        FeatureKind::BarClamp => "bar clamp".to_string(),
        FeatureKind::SpacerSeat => "spacer seat".to_string(),
        FeatureKind::Axle => "axle".to_string(),
        FeatureKind::BbShell => "bottom bracket shell".to_string(),
        FeatureKind::BbShellSeat {
            rotation_limits: None,
        } => "concentric bottom bracket shell seat".to_string(),
        FeatureKind::BbShellSeat {
            rotation_limits: Some(limits),
        } => {
            let (min_rotation, max_rotation) = limits.bounds();
            format!("eccentric shell seat, rotation {min_rotation} to {max_rotation}")
        }
        FeatureKind::BbSpindle => "crank spindle".to_string(),
        FeatureKind::WheelHub { radius } => {
            format!("wheel hub, {:.1} mm tire radius", radius.value())
        }
        FeatureKind::Landmark => "landmark".to_string(),
        FeatureKind::SeatTubeBore {
            min_insertion,
            max_insertion,
        } => format!(
            "seat tube bore, insert {:.0}-{:.0} mm",
            min_insertion.value(),
            max_insertion.value()
        ),
        FeatureKind::SeatpostShaft {
            min_insertion,
            max_insertion,
        } => format!(
            "seatpost shaft, insert {:.0}-{:.0} mm",
            min_insertion.value(),
            max_insertion.value()
        ),
        FeatureKind::RailCradle { clamp_length } => {
            format!("rail cradle, {:.0} mm clamp", clamp_length.value())
        }
        FeatureKind::ClampHeadPivot => "clamp head pivot".to_string(),
        FeatureKind::RailClamp { clamp_length } => {
            format!("rail clamp, {:.0} mm", clamp_length.value())
        }
        FeatureKind::SaddleRails { rail_length } => {
            format!("saddle rails, {:.0} mm", rail_length.value())
        }
        FeatureKind::ClampedBar => "clamped bar".to_string(),
        FeatureKind::LowerCupInBore { standard } => format!("{standard:?} cup in head tube bore"),
        FeatureKind::CrownRaceSeat { standard } => format!("{standard:?} crown race seat"),
        FeatureKind::CrownRace { steerer } => format!("crown race, {steerer:?} steerer"),
        FeatureKind::ForkStanchions { travel } => {
            format!("fork stanchions, {:.0} mm travel", travel.value())
        }
        FeatureKind::ForkLowers { travel } => {
            format!("fork lowers, {:.0} mm travel", travel.value())
        }
        FeatureKind::SeatpostLinkage { sag_step } => {
            format!("seatpost linkage, {:.1} mm sag step", sag_step.value())
        }
        FeatureKind::SeatpostLinkageSlider { .. } => "seatpost linkage slider".to_string(),
        FeatureKind::UpperHeadset => "upper headset".to_string(),
        FeatureKind::UpperHeadsetCup => "upper headset cup".to_string(),
        FeatureKind::SpacerStack { max_spacers } => {
            format!("spacer stack, up to {:.0} mm", max_spacers.value())
        }
        FeatureKind::LowerHeadsetBore { bore } => format!("lower headset bore, {bore:?}"),
    }
}

/// Draws a short pose-heading indicator (shaft + filled triangular arrowhead)
/// starting at `(x, y)` in SVG pixel coordinates, where `heading_deg` runs
/// counterclockwise from `+X` (math coordinates, Y up).
fn write_heading_arrow(
    svg: &mut String,
    x: f64,
    y: f64,
    heading_deg: f64,
    length_px: f64,
    color: &str,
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
        r##"  <line x1="{x:.2}" y1="{y:.2}" x2="{base_x:.2}" y2="{base_y:.2}" stroke="{color}" stroke-width="1.8"/>"##
    );
    let _ = writeln!(
        svg,
        r##"  <polygon points="{tip_x:.2},{tip_y:.2} {left_x:.2},{left_y:.2} {right_x:.2},{right_y:.2}" fill="{color}"/>"##
    );
}

fn heading_arrow_obstacles(x: f64, y: f64, heading_deg: f64, length_px: f64) -> [Obstacle; 2] {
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

fn axis_obstacles(ox: f64, oy: f64, axis_px: f64) -> Vec<Obstacle> {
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

fn write_placed_annotations(
    svg: &mut String,
    layout: &LayoutResult,
    tier1_content: Tier1Content,
    indent: &str,
) {
    // Draw all leader stubs first, then label pills or badges on top.
    for item in &layout.placed {
        if let Some(end) = item.leader_end {
            let _ = writeln!(
                svg,
                r##"{indent}<line x1="{:.2}" y1="{:.2}" x2="{:.2}" y2="{:.2}" stroke="{}" stroke-width="1.1"/>"##,
                item.anchor.x,
                item.anchor.y,
                end.x,
                end.y,
                colors::STROKE_SECONDARY
            );
            if item.badge.is_some() {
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
            let r = if letter.len() <= 1 { 9.0 } else { 11.5 };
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

fn write_badge_key(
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
    let avail_text_w = (key_right - (key_x + 24.0)).max(80.0);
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
        let _ = writeln!(
            svg,
            r##"  <circle cx="{:.2}" cy="{:.2}" r="8.2" fill="{}" stroke="{}" stroke-width="1.6"/>"##,
            key_x + 8.0,
            row_y - 3.5,
            colors::CANVAS_BG,
            item.color
        );
        let _ = writeln!(
            svg,
            r##"  <text x="{:.2}" y="{:.2}" text-anchor="middle" font-size="9.5" font-weight="700" fill="{}">{}</text>"##,
            key_x + 8.0,
            row_y,
            item.color,
            escape_xml(letter)
        );
        if two_line {
            let _ = writeln!(
                svg,
                r##"  <text x="{:.2}" y="{row_y:.2}" font-size="10.5" font-weight="600" fill="{}">{}</text>"##,
                key_x + 24.0,
                item.color,
                escape_xml(&item.title)
            );
            if let Some(detail) = &item.detail {
                let _ = writeln!(
                    svg,
                    r##"  <text x="{:.2}" y="{:.2}" font-size="9.5" fill="{}">{}</text>"##,
                    key_x + 24.0,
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
                r##"  <text x="{:.2}" y="{row_y:.2}" font-size="10.5" fill="{}">{}</text>"##,
                key_x + 24.0,
                colors::INK_BODY,
                escape_xml(&entry)
            );
        }
    }
}

fn heading_arrow_obstacles(x: f64, y: f64, heading_deg: f64, length_px: f64) -> [Obstacle; 2] {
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

fn axis_obstacles(ox: f64, oy: f64, axis_px: f64) -> Vec<Obstacle> {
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

fn write_placed_annotations(
    svg: &mut String,
    layout: &LayoutResult,
    tier1_content: Tier1Content,
    indent: &str,
) {
    // Draw all leader stubs first, then label pills or badges on top.
    for item in &layout.placed {
        if let Some(end) = item.leader_end {
            let _ = writeln!(
                svg,
                r##"{indent}<line x1="{:.2}" y1="{:.2}" x2="{:.2}" y2="{:.2}" stroke="{}" stroke-width="1.1"/>"##,
                item.anchor.x,
                item.anchor.y,
                end.x,
                end.y,
                colors::STROKE_SECONDARY
            );
            if item.badge.is_some() {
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
            let r = if letter.len() <= 1 { 9.0 } else { 11.5 };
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

fn write_badge_key(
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
    let avail_text_w = (key_right - (key_x + 24.0)).max(80.0);
    let two_line = layout.placed.iter().any(|item| {
        item.detail
            .as_ref()
            .is_some_and(|d| measure_text(&format!("{} · {d}", item.title), 10.5, false).0 > avail_text_w)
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
        let _ = writeln!(
            svg,
            r##"  <circle cx="{:.2}" cy="{:.2}" r="8.2" fill="{}" stroke="{}" stroke-width="1.6"/>"##,
            key_x + 8.0,
            row_y - 3.5,
            colors::CANVAS_BG,
            item.color
        );
        let _ = writeln!(
            svg,
            r##"  <text x="{:.2}" y="{:.2}" text-anchor="middle" font-size="9.5" font-weight="700" fill="{}">{}</text>"##,
            key_x + 8.0,
            row_y,
            item.color,
            escape_xml(letter)
        );
        if two_line {
            let _ = writeln!(
                svg,
                r##"  <text x="{:.2}" y="{row_y:.2}" font-size="10.5" font-weight="600" fill="{}">{}</text>"##,
                key_x + 24.0,
                item.color,
                escape_xml(&item.title)
            );
            if let Some(detail) = &item.detail {
                let _ = writeln!(
                    svg,
                    r##"  <text x="{:.2}" y="{:.2}" font-size="9.5" fill="{}">{}</text>"##,
                    key_x + 24.0,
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
                r##"  <text x="{:.2}" y="{row_y:.2}" font-size="10.5" fill="{}">{}</text>"##,
                key_x + 24.0,
                colors::INK_BODY,
                escape_xml(&entry)
            );
        }
    }
}

/// Renders one part's features in its own `PartLocal` space: the local axes at
/// the origin, and each feature as a dot with a heading arrow and a label
/// placed via the shared [`label_layout`] engine.
pub fn render_feature_view(title: &str, features: &Features) -> String {
    render_feature_view_with_layout(title, features).0
}

/// Renders one part's features in `PartLocal` space and returns the [`LayoutReport`].
pub fn render_feature_view_with_layout(title: &str, features: &Features) -> (String, LayoutReport) {
    const WIDTH: f64 = 1000.0;
    const HEIGHT: f64 = 520.0;
    const PLOT_X0: f64 = 40.0;
    const PLOT_Y0: f64 = 70.0;
    const FULL_PLOT_W: f64 = 920.0;
    const KEY_PLOT_W: f64 = 560.0;
    const PLOT_H: f64 = 410.0;
    const PAD_MM: f64 = 30.0;
    const ARROW_PX: f64 = 18.0;
    const AXIS_PX: f64 = 48.0;

    let (mut min_x, mut max_x, mut min_y, mut max_y) = (0.0_f64, 0.0_f64, 0.0_f64, 0.0_f64);
    for f in features.iter() {
        let p = f.pose.origin();
        min_x = min_x.min(p.x().value());
        max_x = max_x.max(p.x().value());
        min_y = min_y.min(p.y().value());
        max_y = max_y.max(p.y().value());
    }
    let world_cx = (min_x + max_x) / 2.0;
    let world_cy = (min_y + max_y) / 2.0;

    let build_inputs = |vp: &Viewport| -> (Vec<Obstacle>, Vec<Annotation>) {
        let (ox, oy) = vp.px_xy(0.0, 0.0);
        let mut obstacles = axis_obstacles(ox, oy, AXIS_PX);
        let (cx, cy) = vp.px_xy(world_cx, world_cy);
        let center_hint = Some(PxPoint::new(cx, cy));
        let mut annotations = Vec::with_capacity(features.iter().count());
        for f in features.iter() {
            let p = f.pose.origin();
            let (x, y) = vp.px_xy(p.x().value(), p.y().value());
            let heading_deg = f.pose.heading().deg().value();
            obstacles.extend(heading_arrow_obstacles(x, y, heading_deg, ARROW_PX));
            let detail = format!(
                "{} · ({:.1}, {:.1}) · {:.1}°",
                feature_kind_label(f.kind),
                normalize_zero(p.x().value()),
                normalize_zero(p.y().value()),
                normalize_zero(heading_deg),
            );
            annotations.push(Annotation {
                anchor: PxPoint::new(x, y),
                title: format!("{:?}", f.name),
                detail: Some(detail),
                color: colors::INK_PRIMARY,
                outward_hint: center_hint,
            });
        }
        (obstacles, annotations)
    };

    let full_vp = Viewport::from_bounds(
        PLOT_X0,
        PLOT_Y0,
        FULL_PLOT_W,
        PLOT_H,
        min_x - PAD_MM,
        max_x + PAD_MM,
        min_y - PAD_MM,
        max_y + PAD_MM,
    );
    let full_bounds = PxRect {
        left: PLOT_X0 + 4.0,
        top: PLOT_Y0 + 4.0,
        right: PLOT_X0 + FULL_PLOT_W - 4.0,
        bottom: PLOT_Y0 + PLOT_H - 4.0,
    };
    let (full_obstacles, full_annotations) = build_inputs(&full_vp);
    let full_layout = layout_labels_with_content(
        full_bounds,
        &full_obstacles,
        &full_annotations,
        Tier1Content::TitleAndDetail,
    );

    let (plot_w, vp, layout): (f64, Viewport, LayoutResult) = if matches!(
        full_layout.tier,
        LayoutTier::Empty | LayoutTier::DirectNearby
    ) {
        (FULL_PLOT_W, full_vp, full_layout)
    } else {
        let narrow_vp = Viewport::from_bounds(
            PLOT_X0,
            PLOT_Y0,
            KEY_PLOT_W,
            PLOT_H,
            min_x - PAD_MM,
            max_x + PAD_MM,
            min_y - PAD_MM,
            max_y + PAD_MM,
        );
        let narrow_bounds = PxRect {
            left: PLOT_X0 + 4.0,
            top: PLOT_Y0 + 4.0,
            right: PLOT_X0 + KEY_PLOT_W - 4.0,
            bottom: PLOT_Y0 + PLOT_H - 4.0,
        };
        let (narrow_obstacles, narrow_annotations) = build_inputs(&narrow_vp);
        let narrow_layout = layout_badges(narrow_bounds, &narrow_obstacles, &narrow_annotations);
        (KEY_PLOT_W, narrow_vp, narrow_layout)
    };

    let mut svg = String::with_capacity(6_144);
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
        escape_xml(title)
    );
    let _ = writeln!(
        svg,
        r##"  <text x="40" y="54" font-size="12" fill="{}">Space: PartLocal · Units: mm · arrows show each feature's +X heading</text>"##,
        colors::INK_MUTED
    );
    let _ = writeln!(svg, "  <defs>");
    let _ = writeln!(
        svg,
        r##"    <clipPath id="feature-clip"><rect x="{PLOT_X0:.2}" y="{PLOT_Y0:.2}" width="{plot_w:.2}" height="{PLOT_H:.2}"/></clipPath>"##
    );
    let _ = writeln!(svg, "  </defs>");
    let _ = writeln!(
        svg,
        r##"  <rect x="{PLOT_X0:.2}" y="{PLOT_Y0:.2}" width="{plot_w:.2}" height="{PLOT_H:.2}" fill="{}" stroke="{}"/>"##,
        colors::PLOT_BG,
        colors::BORDER
    );

    let _ = writeln!(svg, r##"  <g clip-path="url(#feature-clip)">"##);
    // Local axes at the origin.
    let (ox, oy) = vp.px_xy(0.0, 0.0);
    for (dx, dy, label, color) in [
        (1.0, 0.0, "+X", colors::AXIS_X),
        (0.0, 1.0, "+Y", colors::AXIS_Y),
    ] {
        let (ex, ey) = (ox + dx * AXIS_PX, oy - dy * AXIS_PX);
        let _ = writeln!(
            svg,
            r##"    <line x1="{ox:.2}" y1="{oy:.2}" x2="{ex:.2}" y2="{ey:.2}" stroke="{color}" stroke-width="1.5" stroke-dasharray="4 3"/>"##
        );
        let _ = writeln!(
            svg,
            r##"    <text x="{:.2}" y="{:.2}" font-size="11" fill="{color}">{label}</text>"##,
            ex + 4.0,
            ey - 4.0
        );
    }

    for f in features.iter() {
        let p = f.pose.origin();
        let (x, y) = vp.px_xy(p.x().value(), p.y().value());
        let heading_deg = f.pose.heading().deg().value();
        write_heading_arrow(&mut svg, x, y, heading_deg, ARROW_PX, colors::INK_BODY);
        let _ = writeln!(
            svg,
            r##"    <circle cx="{x:.2}" cy="{y:.2}" r="3.5" fill="{}"/>"##,
            colors::SERIES_BLUE
        );
    }

    write_placed_annotations(&mut svg, &layout, Tier1Content::TitleAndDetail, "    ");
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
            WIDTH - 16.0,
            &layout,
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

/// Renders a placed kinematic [`Tree`] in its base link's frame.
///
/// Draws each link in its own color with its frames connected in order, dashed
/// lines across non-zero joint displacements (such as prismatic slides), short
/// heading arrows for every placed frame's `+X`, and labels placed via the
/// shared [`label_layout`] engine (nearby in Tier 1, or lettered badges plus a
/// right-hand Key in Tier 2).
pub fn render_tree_placement<Data>(
    title: &str,
    subtitle: &str,
    tree: &Tree<Data>,
    placement: &Placement,
) -> String {
    render_tree_placement_with_layout(title, subtitle, tree, placement).0
}

/// Renders a placed kinematic [`Tree`] in its base link's frame and returns its [`LayoutReport`].
pub fn render_tree_placement_with_layout<Data>(
    title: &str,
    subtitle: &str,
    tree: &Tree<Data>,
    placement: &Placement,
) -> (String, LayoutReport) {
    render_placed_frames_with_layout(
        title,
        subtitle,
        tree,
        |link| placement.link_in_base(link),
        |_| None,
        None,
    )
}

/// Draws the leveled frames, tire outlines, and their contacts with the ground.
pub fn render_ground_placement(
    title: &str,
    subtitle: &str,
    tree: &Tree<FeatureKind>,
    placement: &GroundPlacement,
) -> String {
    render_ground_placement_with_layout(title, subtitle, tree, placement).0
}

/// Draws the leveled frames, tire outlines, and ground contacts, returning the [`LayoutReport`].
pub fn render_ground_placement_with_layout(
    title: &str,
    subtitle: &str,
    tree: &Tree<FeatureKind>,
    placement: &GroundPlacement,
) -> (String, LayoutReport) {
    render_placed_frames_with_layout(
        title,
        subtitle,
        tree,
        |link| placement.link_in_world(link),
        |kind| match *kind {
            FeatureKind::WheelHub { radius } => Some(radius),
            _ => None,
        },
        Some([
            placement.rear_tire_contact().point(),
            placement.front_tire_contact().point(),
        ]),
    )
}

fn render_placed_frames_with_layout<Data, Space>(
    title: &str,
    subtitle: &str,
    tree: &Tree<Data>,
    link_transform: impl Fn(&str) -> Option<Transform<PartLocal, Space>>,
    tire_radius: impl Fn(&Data) -> Option<Mm>,
    ground_contacts: Option<[Point<Space>; 2]>,
) -> (String, LayoutReport) {
    const WIDTH: f64 = 1060.0;
    const HEIGHT: f64 = 620.0;
    const PLOT_X0: f64 = 40.0;
    const PLOT_Y0: f64 = 74.0;
    const FULL_PLOT_W: f64 = 980.0;
    const KEY_PLOT_W: f64 = 620.0;
    const PLOT_H: f64 = 490.0;
    const PAD_MM: f64 = 45.0;
    const ARROW_PX: f64 = 18.0;
    const AXIS_PX: f64 = 42.0;

    let (mut min_x, mut max_x, mut min_y, mut max_y) = (0.0_f64, 0.0_f64, 0.0_f64, 0.0_f64);
    let mut tires = Vec::new();
    for (link_idx, link) in tree.links().iter().enumerate() {
        let Some(link_in_view) = link_transform(link.name()) else {
            continue;
        };
        for frame in link.frames() {
            let center = link_in_view.apply_point(frame.pose().origin());
            let radius = tire_radius(frame.data()).map(Mm::value).unwrap_or(0.0);
            min_x = min_x.min(center.x().value() - radius);
            max_x = max_x.max(center.x().value() + radius);
            min_y = min_y.min(center.y().value() - radius);
            max_y = max_y.max(center.y().value() + radius);
            if radius > 0.0 {
                tires.push((center, radius, palette_color(link_idx)));
            }
        }
    }
    let world_cx = (min_x + max_x) / 2.0;
    let world_cy = (min_y + max_y) / 2.0;

    let build_inputs = |vp: &Viewport| -> (Vec<Obstacle>, Vec<Annotation>) {
        let (ox, oy) = vp.px_xy(0.0, 0.0);
        let mut obstacles = axis_obstacles(ox, oy, AXIS_PX);

        if let Some([rear, front]) = ground_contacts {
            let ground_height = rear.y().value();
            let (left, ground_y) = vp.px_xy(min_x, ground_height);
            let (right, _) = vp.px_xy(max_x, ground_height);
            obstacles.push(Obstacle::Segment {
                a: PxPoint::new(left, ground_y),
                b: PxPoint::new(right, ground_y),
                half_width: 1.0,
            });
            let ground_label = format!("ground (y = {ground_height:.1} mm)");
            let (gl_w, gl_h) = measure_text(&ground_label, 11.0, false);
            obstacles.push(Obstacle::Polygon {
                vertices: vec![
                    PxPoint::new(left, ground_y + 4.0),
                    PxPoint::new(left + gl_w, ground_y + 4.0),
                    PxPoint::new(left + gl_w, ground_y + 4.0 + gl_h),
                    PxPoint::new(left, ground_y + 4.0 + gl_h),
                ],
                stroke_half_width: 0.0,
                fill: FillMode::Filled,
            });
            for contact in [rear, front] {
                let (px, py) = vp.px_xy(contact.x().value(), contact.y().value());
                obstacles.push(Obstacle::Circle {
                    center: PxPoint::new(px, py),
                    radius: 4.0,
                    stroke_half_width: 0.0,
                    fill: FillMode::Filled,
                });
            }
        }
        for &(hub, radius, _) in &tires {
            let (px, py) = vp.px_xy(hub.x().value(), hub.y().value());
            obstacles.push(Obstacle::Circle {
                center: PxPoint::new(px, py),
                radius: radius * vp.scale,
                stroke_half_width: 0.9,
                fill: FillMode::Hollow,
            });
        }
        for joint in tree.joints() {
            let (Some(parent_tf), Some(child_tf)) = (
                link_transform(&joint.parent().link),
                link_transform(&joint.child().link),
            ) else {
                continue;
            };
            let (Some(parent_link), Some(child_link)) = (
                tree.link(&joint.parent().link),
                tree.link(&joint.child().link),
            ) else {
                continue;
            };
            let (Some(pf), Some(cf)) = (
                parent_link.frame(&joint.parent().frame),
                child_link.frame(&joint.child().frame),
            ) else {
                continue;
            };
            let p0 = parent_tf.apply_pose(pf.pose()).origin();
            let p1 = child_tf.apply_pose(cf.pose()).origin();
            let (x0, y0) = vp.px_xy(p0.x().value(), p0.y().value());
            let (x1, y1) = vp.px_xy(p1.x().value(), p1.y().value());
            if (x1 - x0).hypot(y1 - y0) > 1.0 {
                obstacles.push(Obstacle::Segment {
                    a: PxPoint::new(x0, y0),
                    b: PxPoint::new(x1, y1),
                    half_width: 0.9,
                });
            }
        }

        let (cx, cy) = vp.px_xy(world_cx, world_cy);
        let center_hint = Some(PxPoint::new(cx, cy));
        let mut annotations = Vec::new();
        for (link_idx, link) in tree.links().iter().enumerate() {
            let Some(link_in_view) = link_transform(link.name()) else {
                continue;
            };
            let color = palette_color(link_idx);
            let frame_pts: Vec<PxPoint> = link
                .frames()
                .iter()
                .map(|frame| {
                    let p = link_in_view.apply_point(frame.pose().origin());
                    let (x, y) = vp.px_xy(p.x().value(), p.y().value());
                    PxPoint::new(x, y)
                })
                .collect();
            for pair in frame_pts.windows(2) {
                obstacles.push(Obstacle::Segment {
                    a: pair[0],
                    b: pair[1],
                    half_width: 1.1,
                });
            }
            for frame in link.frames() {
                let pose = link_in_view.apply_pose(frame.pose());
                let p = pose.origin();
                let (px, py) = vp.px_xy(p.x().value(), p.y().value());
                let heading_deg = pose.heading().deg().value();
                obstacles.extend(heading_arrow_obstacles(px, py, heading_deg, ARROW_PX));
                annotations.push(Annotation {
                    anchor: PxPoint::new(px, py),
                    title: format!("{}.{}", link.name(), frame.name()),
                    detail: Some(format!(
                        "({:.1}, {:.1}) · {:.1}°",
                        normalize_zero(p.x().value()),
                        normalize_zero(p.y().value()),
                        normalize_zero(heading_deg),
                    )),
                    color,
                    outward_hint: center_hint,
                });
            }
        }
        (obstacles, annotations)
    };

    let full_vp = Viewport::from_bounds(
        PLOT_X0,
        PLOT_Y0,
        FULL_PLOT_W,
        PLOT_H,
        min_x - PAD_MM,
        max_x + PAD_MM,
        min_y - PAD_MM,
        max_y + PAD_MM,
    );
    let full_bounds = PxRect {
        left: PLOT_X0 + 4.0,
        top: PLOT_Y0 + 4.0,
        right: PLOT_X0 + FULL_PLOT_W - 4.0,
        bottom: PLOT_Y0 + PLOT_H - 4.0,
    };
    let (full_obstacles, full_annotations) = build_inputs(&full_vp);
    let full_layout = layout_labels(full_bounds, &full_obstacles, &full_annotations);

    let (plot_w, vp, layout): (f64, Viewport, LayoutResult) = if matches!(
        full_layout.tier,
        LayoutTier::Empty | LayoutTier::DirectNearby
    ) {
        (FULL_PLOT_W, full_vp, full_layout)
    } else {
        let narrow_vp = Viewport::from_bounds(
            PLOT_X0,
            PLOT_Y0,
            KEY_PLOT_W,
            PLOT_H,
            min_x - PAD_MM,
            max_x + PAD_MM,
            min_y - PAD_MM,
            max_y + PAD_MM,
        );
        let narrow_bounds = PxRect {
            left: PLOT_X0 + 4.0,
            top: PLOT_Y0 + 4.0,
            right: PLOT_X0 + KEY_PLOT_W - 4.0,
            bottom: PLOT_Y0 + PLOT_H - 4.0,
        };
        let (narrow_obstacles, narrow_annotations) = build_inputs(&narrow_vp);
        let narrow_layout = layout_badges(narrow_bounds, &narrow_obstacles, &narrow_annotations);
        (KEY_PLOT_W, narrow_vp, narrow_layout)
    };

    let mut svg = String::with_capacity(8_192);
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
        escape_xml(title)
    );
    let _ = writeln!(
        svg,
        r##"  <text x="40" y="54" font-size="12" fill="{}">{}</text>"##,
        colors::INK_MUTED,
        escape_xml(subtitle)
    );
    let _ = writeln!(svg, "  <defs>");
    let _ = writeln!(
        svg,
        r##"    <clipPath id="placement-clip"><rect x="{PLOT_X0:.2}" y="{PLOT_Y0:.2}" width="{plot_w:.2}" height="{PLOT_H:.2}"/></clipPath>"##
    );
    let _ = writeln!(svg, "  </defs>");
    let _ = writeln!(
        svg,
        r##"  <rect x="{PLOT_X0:.2}" y="{PLOT_Y0:.2}" width="{plot_w:.2}" height="{PLOT_H:.2}" fill="{}" stroke="{}"/>"##,
        colors::PLOT_BG,
        colors::BORDER
    );

    let _ = writeln!(svg, r##"  <g clip-path="url(#placement-clip)">"##);
    if let Some([rear, front]) = ground_contacts {
        let ground_height = rear.y().value();
        let (left, ground_y) = vp.px_xy(min_x, ground_height);
        let (right, _) = vp.px_xy(max_x, ground_height);
        let _ = writeln!(
            svg,
            r##"    <line x1="{left:.2}" y1="{ground_y:.2}" x2="{right:.2}" y2="{ground_y:.2}" stroke="{}" stroke-width="1.5"/>"##,
            colors::STROKE_SECONDARY
        );
        let _ = writeln!(
            svg,
            r##"    <text x="{left:.2}" y="{:.2}" font-size="11" fill="{}">ground (y = {ground_height:.1} mm)</text>"##,
            ground_y + 15.0,
            colors::INK_BODY
        );
        for contact in [rear, front] {
            let (px, py) = vp.px_xy(contact.x().value(), contact.y().value());
            let _ = writeln!(
                svg,
                r##"    <circle cx="{px:.2}" cy="{py:.2}" r="4" fill="{}"/>"##,
                colors::INK_BODY
            );
        }
    }
    for (hub, radius, color) in tires {
        let (px, py) = vp.px_xy(hub.x().value(), hub.y().value());
        let _ = writeln!(
            svg,
            r##"    <circle cx="{px:.2}" cy="{py:.2}" r="{:.2}" fill="none" stroke="{color}" stroke-width="1.8"/>"##,
            radius * vp.scale
        );
    }

    // Coordinate axes at the BB shell or sub-tree origin.
    let (ox, oy) = vp.px_xy(0.0, 0.0);
    for (dx, dy, label, color) in [
        (1.0, 0.0, "+X", colors::AXIS_X),
        (0.0, 1.0, "+Y", colors::AXIS_Y),
    ] {
        let (ex, ey) = (ox + dx * AXIS_PX, oy - dy * AXIS_PX);
        let _ = writeln!(
            svg,
            r##"    <line x1="{ox:.2}" y1="{oy:.2}" x2="{ex:.2}" y2="{ey:.2}" stroke="{color}" stroke-width="1.5" stroke-dasharray="4 3"/>"##
        );
        let _ = writeln!(
            svg,
            r##"    <text x="{:.2}" y="{:.2}" font-size="11" fill="{color}">{label}</text>"##,
            ex + 4.0,
            ey - 4.0
        );
    }

    // Dashed connectors across joints whose parent and child frames are displaced (slides).
    for joint in tree.joints() {
        let (Some(parent_tf), Some(child_tf)) = (
            link_transform(&joint.parent().link),
            link_transform(&joint.child().link),
        ) else {
            continue;
        };
        let (Some(parent_link), Some(child_link)) = (
            tree.link(&joint.parent().link),
            tree.link(&joint.child().link),
        ) else {
            continue;
        };
        let (Some(pf), Some(cf)) = (
            parent_link.frame(&joint.parent().frame),
            child_link.frame(&joint.child().frame),
        ) else {
            continue;
        };
        let p0 = parent_tf.apply_pose(pf.pose()).origin();
        let p1 = child_tf.apply_pose(cf.pose()).origin();
        let (x0, y0) = vp.px_xy(p0.x().value(), p0.y().value());
        let (x1, y1) = vp.px_xy(p1.x().value(), p1.y().value());
        if (x1 - x0).hypot(y1 - y0) > 1.0 {
            let _ = writeln!(
                svg,
                r##"    <line x1="{x0:.2}" y1="{y0:.2}" x2="{x1:.2}" y2="{y1:.2}" stroke="{}" stroke-width="1.8" stroke-dasharray="5 3"/>"##,
                colors::STROKE_SECONDARY
            );
        }
    }

    // Draw link skeletons, heading arrows, and frame dots.
    for (link_idx, link) in tree.links().iter().enumerate() {
        let Some(link_in_view) = link_transform(link.name()) else {
            continue;
        };
        let color = palette_color(link_idx);
        let pts: Vec<String> = link
            .frames()
            .iter()
            .map(|frame| {
                let p = link_in_view.apply_point(frame.pose().origin());
                let (x, y) = vp.px_xy(p.x().value(), p.y().value());
                format!("{x:.2},{y:.2}")
            })
            .collect();
        if pts.len() >= 2 {
            let _ = writeln!(
                svg,
                r##"    <polyline points="{}" fill="none" stroke="{color}" stroke-width="2.2" stroke-opacity="0.45"/>"##,
                pts.join(" ")
            );
        }

        for frame in link.frames() {
            let pose = link_in_view.apply_pose(frame.pose());
            let p = pose.origin();
            let (x, y) = vp.px_xy(p.x().value(), p.y().value());
            write_heading_arrow(
                &mut svg,
                x,
                y,
                pose.heading().deg().value(),
                ARROW_PX,
                color,
            );
            let _ = writeln!(
                svg,
                r##"    <circle cx="{x:.2}" cy="{y:.2}" r="3.5" fill="{color}"/>"##
            );
        }
    }

    write_placed_annotations(&mut svg, &layout, Tier1Content::TitleOnly, "    ");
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
            WIDTH - 16.0,
            &layout,
        );
    }

    // Legend along the bottom.
    let legend_y = HEIGHT - 22.0;
    let mut legend_x = 40.0;
    for (link_idx, link) in tree.links().iter().enumerate() {
        let color = palette_color(link_idx);
        let label = if link.name() == tree.base_name() {
            format!("{} (base)", link.name())
        } else {
            link.name().to_owned()
        };
        let _ = writeln!(
            svg,
            r##"  <rect x="{legend_x:.2}" y="{:.2}" width="12" height="10" fill="{color}"/>"##,
            legend_y - 9.0
        );
        let _ = writeln!(
            svg,
            r##"  <text x="{:.2}" y="{legend_y:.2}" font-size="11" fill="{}">{}</text>"##,
            legend_x + 17.0,
            colors::INK_BODY,
            escape_xml(&label)
        );
        legend_x += 36.0 + (label.len() as f64) * 7.2;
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

/// Summary of automated label placement for one rendered [`Scene`].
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

fn normalize_zero(v: f64) -> f64 {
    if v.abs() < 1e-9 { 0.0 } else { v }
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
/// Uses the shared geometry-aware 4-tier [`label_layout`] engine to place all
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

    let _ = writeln!(svg, r##"  <g clip-path="url(#scene-clip)">"##);
    let mut gx = (vis_min_x / grid_step).ceil() * grid_step;
    while gx <= vis_max_x + 1e-6 {
        let (sx, _) = vp.px_xy(gx, 0.0);
        let _ = writeln!(
            svg,
            r##"    <line x1="{sx:.2}" y1="{PLOT_Y0:.2}" x2="{sx:.2}" y2="{:.2}" stroke="{}" stroke-width="1"/>"##,
            PLOT_Y0 + PLOT_H,
            colors::GRID_LINE
        );
        gx += grid_step;
    }
    let mut gy = (vis_min_y / grid_step).ceil() * grid_step;
    while gy <= vis_max_y + 1e-6 {
        let (_, sy) = vp.px_xy(0.0, gy);
        let _ = writeln!(
            svg,
            r##"    <line x1="{PLOT_X0:.2}" y1="{sy:.2}" x2="{:.2}" y2="{sy:.2}" stroke="{}" stroke-width="1"/>"##,
            PLOT_X0 + plot_w,
            colors::GRID_LINE
        );
        gy += grid_step;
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
    let mut gx = (vis_min_x / grid_step).ceil() * grid_step;
    while gx <= vis_max_x + 1e-6 {
        let (sx, _) = vp.px_xy(gx, 0.0);
        let tick = normalize_zero(gx);
        let _ = writeln!(
            svg,
            r##"  <text x="{sx:.2}" y="{:.2}" text-anchor="middle" font-size="10" fill="{}">{tick:.0}</text>"##,
            PLOT_Y0 + PLOT_H + 15.0,
            colors::STROKE_SECONDARY
        );
        gx += grid_step;
    }
    let mut gy = (vis_min_y / grid_step).ceil() * grid_step;
    while gy <= vis_max_y + 1e-6 {
        let (_, sy) = vp.px_xy(0.0, gy);
        let tick = normalize_zero(gy);
        let _ = writeln!(
            svg,
            r##"  <text x="{:.2}" y="{:.2}" text-anchor="end" font-size="10" fill="{}">{tick:.0}</text>"##,
            PLOT_X0 - 6.0,
            sy + 3.5,
            colors::STROKE_SECONDARY
        );
        gy += grid_step;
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
    use super::colors;
    use super::{LayoutTier, render_scene, render_scene_with_layout};
    use bikegeo_core::{
        Deg, LayerStyle, Mm, Point, Scene, SceneLabel, SceneLayer, Shape, StyleRole,
    };

    fn linearize_channel(hex: &str) -> f64 {
        let c = u8::from_str_radix(hex, 16).expect("valid hex channel") as f64 / 255.0;
        if c <= 0.04045 {
            c / 12.92
        } else {
            ((c + 0.055) / 1.055).powf(2.4)
        }
    }

    fn hex_to_linear_rgb(hex: &str) -> [f64; 3] {
        let h = hex.strip_prefix('#').expect("hex starts with #");
        [
            linearize_channel(&h[0..2]),
            linearize_channel(&h[2..4]),
            linearize_channel(&h[4..6]),
        ]
    }

    fn relative_luminance(hex: &str) -> f64 {
        let [r, g, b] = hex_to_linear_rgb(hex);
        0.2126 * r + 0.7152 * g + 0.0722 * b
    }

    fn contrast_ratio(a: &str, b: &str) -> f64 {
        let la = relative_luminance(a);
        let lb = relative_luminance(b);
        (la.max(lb) + 0.05) / (la.min(lb) + 0.05)
    }

    fn linear_rgb_to_lab(rgb: [f64; 3]) -> [f64; 3] {
        let [r, g, b] = rgb.map(|c| c.clamp(0.0, 1.0));
        let x = (0.4124564 * r + 0.3575761 * g + 0.1804375 * b) / 0.95047;
        let y = 0.2126729 * r + 0.7151522 * g + 0.0721750 * b;
        let z = (0.0193339 * r + 0.1191920 * g + 0.9503041 * b) / 1.08883;
        let f = |t: f64| {
            if t > 0.008856 {
                t.cbrt()
            } else {
                7.787 * t + 16.0 / 116.0
            }
        };
        let (fx, fy, fz) = (f(x), f(y), f(z));
        [116.0 * fy - 16.0, 500.0 * (fx - fy), 200.0 * (fy - fz)]
    }

    fn simulate_cvd(hex: &str, matrix: [[f64; 3]; 3]) -> [f64; 3] {
        let rgb = hex_to_linear_rgb(hex);
        [
            matrix[0][0] * rgb[0] + matrix[0][1] * rgb[1] + matrix[0][2] * rgb[2],
            matrix[1][0] * rgb[0] + matrix[1][1] * rgb[1] + matrix[1][2] * rgb[2],
            matrix[2][0] * rgb[0] + matrix[2][1] * rgb[1] + matrix[2][2] * rgb[2],
        ]
    }

    fn delta_e(a: &str, b: &str, matrix: [[f64; 3]; 3]) -> f64 {
        let la = linear_rgb_to_lab(simulate_cvd(a, matrix));
        let lb = linear_rgb_to_lab(simulate_cvd(b, matrix));
        ((la[0] - lb[0]).powi(2) + (la[1] - lb[1]).powi(2) + (la[2] - lb[2]).powi(2)).sqrt()
    }

    #[test]
    fn text_and_series_colors_meet_wcag_aa_contrast() {
        let text_colors = [
            ("INK_PRIMARY", colors::INK_PRIMARY),
            ("INK_BODY", colors::INK_BODY),
            ("INK_LABEL", colors::INK_LABEL),
            ("INK_MUTED", colors::INK_MUTED),
            ("STROKE_SECONDARY", colors::STROKE_SECONDARY),
            ("AXIS_X", colors::AXIS_X),
            ("AXIS_Y", colors::AXIS_Y),
            ("UNCERTAINTY", colors::UNCERTAINTY),
            ("SERIES_BLUE", colors::SERIES_BLUE),
            ("SERIES_ORANGE", colors::SERIES_ORANGE),
            ("SERIES_TEAL", colors::SERIES_TEAL),
            ("SERIES_MAGENTA", colors::SERIES_MAGENTA),
        ];
        for (name, color) in text_colors {
            for (bg_name, bg) in [
                ("CANVAS_BG", colors::CANVAS_BG),
                ("PLOT_BG", colors::PLOT_BG),
            ] {
                let ratio = contrast_ratio(color, bg);
                assert!(
                    ratio >= 4.5,
                    "{name} ({color}) contrast vs {bg_name} ({bg}) is {ratio:.2}:1, below 4.5:1"
                );
            }
        }
        for (bg_name, bg) in [
            ("CANVAS_BG", colors::CANVAS_BG),
            ("PLOT_BG", colors::PLOT_BG),
        ] {
            let ratio = contrast_ratio(colors::STROKE_SUBTLE, bg);
            assert!(
                ratio >= 3.0,
                "STROKE_SUBTLE contrast vs {bg_name} is {ratio:.2}:1, below 3.0:1"
            );
        }
    }

    #[test]
    fn categorical_palette_stays_distinct_under_color_vision_deficiency() {
        // Viénot et al. (1999) linear-RGB simulation matrices.
        let vision_modes: [(&str, [[f64; 3]; 3]); 4] = [
            (
                "normal",
                [[1.0, 0.0, 0.0], [0.0, 1.0, 0.0], [0.0, 0.0, 1.0]],
            ),
            (
                "deuteranopia",
                [
                    [0.29031, 0.70969, 0.0],
                    [0.29031, 0.70969, 0.0],
                    [-0.02197, 0.02197, 1.0],
                ],
            ),
            (
                "protanopia",
                [
                    [0.10889, 0.89111, 0.0],
                    [0.10889, 0.89111, 0.0],
                    [0.00447, -0.00447, 1.0],
                ],
            ),
            (
                "tritanopia",
                [
                    [1.0, 0.15236, -0.15236],
                    [0.0, 0.86717, 0.13283],
                    [0.0, 0.86717, 0.13283],
                ],
            ),
        ];
        for (mode, matrix) in vision_modes {
            for i in 0..colors::PALETTE.len() {
                for j in (i + 1)..colors::PALETTE.len() {
                    let de = delta_e(colors::PALETTE[i], colors::PALETTE[j], matrix);
                    assert!(
                        de >= 10.0,
                        "palette[{i}] ({}) vs palette[{j}] ({}) too close under {mode}: dE = {de:.1}",
                        colors::PALETTE[i],
                        colors::PALETTE[j]
                    );
                }
            }
        }
    }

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
}
