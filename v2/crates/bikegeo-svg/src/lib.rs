//! Deterministic, zero-dependency SVG renderer for `bikegeo-core` scene primitives.

use std::fmt::Write;

use bikegeo_core::features::{FeatureKind, Features};
use bikegeo_core::geometry::{DynamicWorld, Point};
use bikegeo_core::scene::{OverlayScene, SagSensitivityScene};
use bikegeo_core::units::BrpAngle;

const PALETTE: [&str; 4] = ["#1f77b4", "#d95f02", "#1b9e77", "#7570b3"];

fn palette_color(idx: usize) -> &'static str {
    PALETTE[idx % PALETTE.len()]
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
    #[allow(clippy::too_many_arguments)]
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

    fn px(&self, pt: Point<DynamicWorld>) -> (f64, f64) {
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
        r##"  <rect width="1160" height="700" fill="#ffffff"/>"##
    );

    // Header
    let _ = writeln!(
        svg,
        r##"  <text x="36" y="34" font-size="18" font-weight="700" fill="#111827">{}</text>"##,
        escape_xml(&scene.title)
    );
    let _ = writeln!(
        svg,
        r##"  <text x="36" y="54" font-size="12" fill="#4b5563">State: {} · Units: mm / deg · BRP height R = {:.1} mm · Target HandGrip = ({:.1}, {:.1}) mm</text>"##,
        escape_xml(scene.load_state_label),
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
        r##"  <rect x="{:.2}" y="{:.2}" width="{:.2}" height="{:.2}" fill="#fafafa" stroke="#d1d5db"/>"##,
        full_vp.x0, full_vp.y0, full_vp.w, full_vp.h
    );
    let _ = writeln!(
        svg,
        r##"  <text x="{:.2}" y="{:.2}" font-size="12" font-weight="600" fill="#374151">BB-Anchored Whole-Bike Envelope (mm from BB)</text>"##,
        full_vp.x0 + 10.0,
        full_vp.y0 + 18.0
    );

    let _ = writeln!(
        svg,
        r##"  <rect x="{:.2}" y="{:.2}" width="{:.2}" height="{:.2}" fill="#fafafa" stroke="#d1d5db"/>"##,
        zoom_vp.x0, zoom_vp.y0, zoom_vp.w, zoom_vp.h
    );
    let _ = writeln!(
        svg,
        r##"  <text x="{:.2}" y="{:.2}" font-size="12" font-weight="600" fill="#374151">Zoomed BRP Parallelograms, Arc &amp; Trial Landmarks</text>"##,
        zoom_vp.x0 + 10.0,
        zoom_vp.y0 + 18.0
    );

    // Full-bike grid & BB origin
    let _ = writeln!(svg, r##"  <g clip-path="url(#full-clip)">"##);
    for gx in (-400..=700).step_by(200) {
        let (x, _) = full_vp.px_xy(gx as f64, 0.0);
        let _ = writeln!(
            svg,
            r##"    <line x1="{x:.2}" y1="{:.2}" x2="{x:.2}" y2="{:.2}" stroke="#e5e7eb" stroke-width="1"/>"##,
            full_vp.y0,
            full_vp.y0 + full_vp.h
        );
    }
    for gy in (0..=800).step_by(200) {
        let (_, y) = full_vp.px_xy(0.0, gy as f64);
        let _ = writeln!(
            svg,
            r##"    <line x1="{:.2}" y1="{y:.2}" x2="{:.2}" y2="{y:.2}" stroke="#e5e7eb" stroke-width="1"/>"##,
            full_vp.x0,
            full_vp.x0 + full_vp.w
        );
    }
    let (bb_x, bb_y) = full_vp.px_xy(0.0, 0.0);
    let _ = writeln!(
        svg,
        r##"    <circle cx="{bb_x:.2}" cy="{bb_y:.2}" r="4" fill="#111827"/>"##
    );
    let _ = writeln!(
        svg,
        r##"    <text x="{:.2}" y="{:.2}" font-size="11" fill="#111827">BB (0,0)</text>"##,
        bb_x + 7.0,
        bb_y + 14.0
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
                    r##"    <line x1="{ax:.2}" y1="{ay:.2}" x2="{bx:.2}" y2="{by:.2}" stroke="#9ca3af" stroke-width="2" stroke-dasharray="4 3"/>"##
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
        r##"    <ellipse cx="{gx:.2}" cy="{gy:.2}" rx="{oval_rx:.2}" ry="{oval_ry:.2}" transform="rotate({oval_rot_svg:.2} {gx:.2} {gy:.2})" fill="#111827" fill-opacity="0.08" stroke="#111827" stroke-width="1.5"/>"##
    );
    let _ = writeln!(
        svg,
        r##"    <circle cx="{gx:.2}" cy="{gy:.2}" r="3.5" fill="#111827"/>"##
    );
    let _ = writeln!(
        svg,
        r##"    <text x="{:.2}" y="{:.2}" font-size="11" font-weight="600" fill="#111827">Target HandGrip + Oval</text>"##,
        gx - 115.0,
        gy - 28.0
    );
    let _ = writeln!(
        svg,
        r##"    <text x="{:.2}" y="{:.2}" font-size="10" fill="#374151">({:.1}, {:.1}) mm</text>"##,
        gx - 115.0,
        gy - 15.0,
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
            r##"    <line x1="{x:.2}" y1="{:.2}" x2="{x:.2}" y2="{:.2}" stroke="#e5e7eb" stroke-width="1"/>"##,
            zoom_vp.y0,
            zoom_vp.y0 + zoom_vp.h
        );
    }
    let y_start = ((zoom_min_y - zoom_pad) / 10.0).floor() as i32 * 10;
    let y_end = ((zoom_max_y + zoom_pad) / 10.0).ceil() as i32 * 10;
    for gy_mm in (y_start..=y_end).step_by(10) {
        let (_, y) = zoom_vp.px_xy(0.0, gy_mm as f64);
        let _ = writeln!(
            svg,
            r##"    <line x1="{:.2}" y1="{y:.2}" x2="{:.2}" y2="{y:.2}" stroke="#e5e7eb" stroke-width="1"/>"##,
            zoom_vp.x0,
            zoom_vp.x0 + zoom_vp.w
        );
    }
    draw_brp_elements(&mut svg, scene, &zoom_vp, true);
    let _ = writeln!(svg, "  </g>");

    // Full viewport axis annotations
    for gx in [-400, -200, 0, 200, 400, 600] {
        let (x, _) = full_vp.px_xy(gx as f64, 0.0);
        let _ = writeln!(
            svg,
            r##"  <text x="{x:.2}" y="{:.2}" text-anchor="middle" font-size="10" fill="#6b7280">{gx}</text>"##,
            full_vp.y0 + full_vp.h + 15.0
        );
    }
    for gy in [0, 200, 400, 600, 800] {
        let (_, y) = full_vp.px_xy(0.0, gy as f64);
        let _ = writeln!(
            svg,
            r##"  <text x="{:.2}" y="{:.2}" text-anchor="end" font-size="10" fill="#6b7280">{gy}</text>"##,
            full_vp.x0 - 6.0,
            y + 3.5
        );
    }

    // Legend box (bottom right)
    let leg_x = 704.0;
    let leg_y = 446.0;
    let _ = writeln!(
        svg,
        r##"  <rect x="{leg_x:.2}" y="{leg_y:.2}" width="420" height="188" fill="#ffffff" stroke="#d1d5db"/>"##
    );
    let _ = writeln!(
        svg,
        r##"  <text x="{:.2}" y="{:.2}" font-size="12" font-weight="700" fill="#111827">Legend</text>"##,
        leg_x + 12.0,
        leg_y + 20.0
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
            r##"  <text x="{:.2}" y="{y:.2}" font-size="11" fill="#1f2937">{}</text>"##,
            leg_x + 34.0,
            escape_xml(&frame.label)
        );
    }
    let note_y = leg_y + 46.0 + (scene.frames.len() as f64) * 22.0;
    let _ = writeln!(
        svg,
        r##"  <line x1="{:.2}" y1="{:.2}" x2="{:.2}" y2="{:.2}" stroke="#111827" stroke-width="1.6" stroke-dasharray="5 3"/>"##,
        leg_x + 12.0,
        note_y - 4.0,
        leg_x + 28.0,
        note_y - 4.0
    );
    let _ = writeln!(
        svg,
        r##"  <text x="{:.2}" y="{note_y:.2}" font-size="11" fill="#4b5563">Constant BRP height arc (R = {:.1} mm)</text>"##,
        leg_x + 34.0,
        scene.brp_height.value()
    );
    let ell_y = note_y + 20.0;
    let _ = writeln!(
        svg,
        r##"  <ellipse cx="{:.2}" cy="{:.2}" rx="7" ry="4" fill="none" stroke="#dc2626" stroke-width="1.4" stroke-dasharray="3 2"/>"##,
        leg_x + 20.0,
        ell_y - 4.0
    );
    let _ = writeln!(
        svg,
        r##"  <text x="{:.2}" y="{ell_y:.2}" font-size="11" fill="#4b5563">1σ / 2σ survey BRP uncertainty (±{:.2}, ±{:.2} mm)</text>"##,
        leg_x + 34.0,
        scene.sigma_brp_x.value(),
        scene.sigma_brp_y.value()
    );
    let grip_y = ell_y + 20.0;
    let _ = writeln!(
        svg,
        r##"  <ellipse cx="{:.2}" cy="{:.2}" rx="7" ry="4" fill="#111827" fill-opacity="0.08" stroke="#111827" stroke-width="1.3"/>"##,
        leg_x + 20.0,
        grip_y - 4.0
    );
    let _ = writeln!(
        svg,
        r##"  <circle cx="{:.2}" cy="{:.2}" r="2.2" fill="#111827"/>"##,
        leg_x + 20.0,
        grip_y - 4.0
    );
    let _ = writeln!(
        svg,
        r##"  <text x="{:.2}" y="{grip_y:.2}" font-size="11" fill="#4b5563">Target HandGrip: ({:.1}, {:.1}) mm</text>"##,
        leg_x + 34.0,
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
        r##"    <polyline points="{}" fill="none" stroke="#111827" stroke-width="1.6" stroke-dasharray="5 3"/>"##,
        arc_pts.join(" ")
    );

    // 1σ and 2σ survey uncertainty ellipses around uncertainty_center
    let (ux, uy) = vp.px(scene.uncertainty_center);
    for (k, opacity) in [(2.0, "0.6"), (1.0, "0.95")] {
        let rx = scene.sigma_brp_x.value() * k * vp.scale;
        let ry = scene.sigma_brp_y.value() * k * vp.scale;
        let _ = writeln!(
            svg,
            r##"    <ellipse cx="{ux:.2}" cy="{uy:.2}" rx="{rx:.2}" ry="{ry:.2}" fill="none" stroke="#dc2626" stroke-opacity="{opacity}" stroke-width="1.4" stroke-dasharray="3 2"/>"##
        );
    }

    // Trial landmarks
    for (idx, lm) in scene.landmarks.iter().enumerate() {
        let (lx, ly) = vp.px(lm.point);
        let _ = writeln!(
            svg,
            r##"    <circle cx="{lx:.2}" cy="{ly:.2}" r="4.2" fill="#111827" stroke="#ffffff" stroke-width="1.2"/>"##
        );
        if draw_labels {
            let dy = if idx % 2 == 0 { -10.0 } else { 18.0 };
            let _ = writeln!(
                svg,
                r##"    <text x="{:.2}" y="{:.2}" font-size="11" font-weight="600" fill="#111827">{} ({:.2}°)</text>"##,
                lx + 8.0,
                ly + dy,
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
        r##"  <rect width="960" height="560" fill="#ffffff"/>"##
    );

    let _ = writeln!(
        svg,
        r##"  <text x="40" y="34" font-size="18" font-weight="700" fill="#111827">{}</text>"##,
        escape_xml(&scene.title)
    );
    let _ = writeln!(
        svg,
        r##"  <text x="40" y="54" font-size="12" fill="#4b5563">State: DynamicWorld · Units: mm / deg · Fixed BRP height = {:.1} mm</text>"##,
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
        r##"  <rect x="{plot_x0:.2}" y="{plot_y0:.2}" width="{plot_w:.2}" height="{plot_h:.2}" fill="#fafafa" stroke="#d1d5db"/>"##
    );

    // Y gridlines (0.5 deg steps)
    let mut y_tick = (y_min * 2.0).ceil() / 2.0;
    while y_tick <= y_max + 1e-6 {
        let (_, py) = to_px(min_a2c, y_tick);
        let _ = writeln!(
            svg,
            r##"  <line x1="{plot_x0:.2}" y1="{py:.2}" x2="{:.2}" y2="{py:.2}" stroke="#e5e7eb" stroke-width="1"/>"##,
            plot_x0 + plot_w
        );
        let _ = writeln!(
            svg,
            r##"  <text x="{:.2}" y="{:.2}" text-anchor="end" font-size="11" fill="#6b7280">{y_tick:.1}°</text>"##,
            plot_x0 - 8.0,
            py + 4.0
        );
        y_tick += 0.5;
    }

    // X gridlines (5 mm steps)
    let mut x_tick = (min_a2c / 5.0).ceil() * 5.0;
    while x_tick <= max_a2c + 1e-6 {
        let (px, _) = to_px(x_tick, y_min);
        let _ = writeln!(
            svg,
            r##"  <line x1="{px:.2}" y1="{plot_y0:.2}" x2="{px:.2}" y2="{:.2}" stroke="#e5e7eb" stroke-width="1"/>"##,
            plot_y0 + plot_h
        );
        let _ = writeln!(
            svg,
            r##"  <text x="{px:.2}" y="{:.2}" text-anchor="middle" font-size="11" fill="#6b7280">{x_tick:.0}</text>"##,
            plot_y0 + plot_h + 18.0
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
        r##"  <rect x="{plot_x0:.2}" y="{by_hi:.2}" width="{plot_w:.2}" height="{:.2}" fill="#111827" fill-opacity="0.09"/>"##,
        (by_lo - by_hi).max(1.0)
    );
    let _ = writeln!(
        svg,
        r##"  <line x1="{plot_x0:.2}" y1="{by_lo:.2}" x2="{:.2}" y2="{by_lo:.2}" stroke="#111827" stroke-width="1.3" stroke-dasharray="4 3"/>"##,
        plot_x0 + plot_w
    );
    let _ = writeln!(
        svg,
        r##"  <line x1="{plot_x0:.2}" y1="{by_hi:.2}" x2="{:.2}" y2="{by_hi:.2}" stroke="#111827" stroke-width="1.3" stroke-dasharray="4 3"/>"##,
        plot_x0 + plot_w
    );
    let _ = writeln!(
        svg,
        r##"  <text x="{:.2}" y="{:.2}" text-anchor="end" font-size="11" font-weight="600" fill="#111827">Target band 460–455 mm ({band_lo:.2}°–{band_hi:.2}°)</text>"##,
        plot_x0 + plot_w - 8.0,
        by_hi - 5.0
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
            r##"  <line x1="{mx:.2}" y1="{plot_y0:.2}" x2="{mx:.2}" y2="{:.2}" stroke="#6b7280" stroke-width="1.1" stroke-dasharray="3 3"/>"##,
            plot_y0 + plot_h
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
            r##"  <text x="{label_x:.2}" y="{label_y:.2}" font-size="10" fill="#374151" paint-order="stroke" stroke="#fafafa" stroke-width="3" stroke-linejoin="round">{}</text>"##,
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
        r##"  <text x="{:.2}" y="502" text-anchor="middle" font-size="12" font-weight="600" fill="#374151">Dynamic Fork Axle-to-Crown (mm)</text>"##,
        plot_x0 + plot_w / 2.0
    );
    let _ = writeln!(
        svg,
        r##"  <text x="24" y="{:.2}" text-anchor="middle" font-size="12" font-weight="600" fill="#374151" transform="rotate(-90 24 {:.2})">BRP Angle (° · slacker ↓ / steeper ↑)</text>"##,
        plot_y0 + plot_h / 2.0,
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
            r##"  <text x="{:.2}" y="{ly:.2}" font-size="11" fill="#1f2937">{}</text>"##,
            lx + 20.0,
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
        FeatureKind::UpperHeadset => "upper headset".to_string(),
        FeatureKind::LowerHeadsetBore { bore } => format!("lower headset bore, {bore:?}"),
    }
}

/// Renders one part's features in its own `PartLocal` space: the local axes at
/// the origin, and each feature as a dot with a heading arrow and a label.
pub fn render_feature_view(title: &str, features: &Features) -> String {
    const WIDTH: f64 = 900.0;
    const HEIGHT: f64 = 480.0;
    const PAD_MM: f64 = 30.0;
    const ARROW_PX: f64 = 36.0;
    // Room right of the plot for the labels of the rightmost features.
    const LABEL_PX: f64 = 380.0;

    let (mut min_x, mut max_x, mut min_y, mut max_y) = (0.0_f64, 0.0_f64, 0.0_f64, 0.0_f64);
    for f in features.iter() {
        let p = f.pose.origin();
        min_x = min_x.min(p.x().value());
        max_x = max_x.max(p.x().value());
        min_y = min_y.min(p.y().value());
        max_y = max_y.max(p.y().value());
    }
    let vp = Viewport::from_bounds(
        40.0,
        70.0,
        WIDTH - 80.0 - LABEL_PX,
        HEIGHT - 110.0,
        min_x - PAD_MM,
        max_x + PAD_MM,
        min_y - PAD_MM,
        max_y + PAD_MM,
    );

    let mut svg = String::with_capacity(4_096);
    let _ = writeln!(
        svg,
        r##"<svg xmlns="http://www.w3.org/2000/svg" width="{WIDTH}" height="{HEIGHT}" viewBox="0 0 {WIDTH} {HEIGHT}" font-family="ui-sans-serif, system-ui, -apple-system, sans-serif">"##
    );
    let _ = writeln!(
        svg,
        r##"  <rect width="{WIDTH}" height="{HEIGHT}" fill="#ffffff"/>"##
    );
    let _ = writeln!(
        svg,
        r##"  <text x="40" y="34" font-size="18" font-weight="700" fill="#111827">{}</text>"##,
        escape_xml(title)
    );
    let _ = writeln!(
        svg,
        r##"  <text x="40" y="54" font-size="12" fill="#4b5563">Space: PartLocal · Units: mm · arrows show each feature's +X heading</text>"##
    );

    // Local axes at the origin.
    let (ox, oy) = vp.px_xy(0.0, 0.0);
    for (dx, dy, label, color) in [(1.0, 0.0, "+X", "#b91c1c"), (0.0, 1.0, "+Y", "#15803d")] {
        let (ex, ey) = (ox + dx * ARROW_PX * 1.5, oy - dy * ARROW_PX * 1.5);
        let _ = writeln!(
            svg,
            r##"  <line x1="{ox:.2}" y1="{oy:.2}" x2="{ex:.2}" y2="{ey:.2}" stroke="{color}" stroke-width="1.5" stroke-dasharray="4 3"/>"##
        );
        let _ = writeln!(
            svg,
            r##"  <text x="{:.2}" y="{:.2}" font-size="11" fill="{color}">{label}</text>"##,
            ex + 4.0,
            ey - 4.0
        );
    }

    // Label boxes already drawn, as (left, top, right, bottom) in px.
    let mut placed: Vec<(f64, f64, f64, f64)> = Vec::new();
    for f in features.iter() {
        let p = f.pose.origin();
        let (x, y) = vp.px_xy(p.x().value(), p.y().value());
        let (s, c) = f.pose.heading().deg().sin_cos();
        let detail = format!(
            "{} · ({:.1}, {:.1}) · {:.1}°",
            feature_kind_label(f.kind),
            p.x().value(),
            p.y().value(),
            f.pose.heading().deg().value()
        );
        let (hx, hy) = (x + c * ARROW_PX, y - s * ARROW_PX);
        let _ = writeln!(
            svg,
            r##"  <line x1="{x:.2}" y1="{y:.2}" x2="{hx:.2}" y2="{hy:.2}" stroke="#1f2937" stroke-width="2"/>"##
        );
        let _ = writeln!(
            svg,
            r##"  <circle cx="{x:.2}" cy="{y:.2}" r="4" fill="#1f77b4"/>"##
        );
        // Labels sit below and right of the dot, starting past the arrow tip
        // when the arrow points down and right into them.
        let label_x = if c > 0.0 && s < 0.0 {
            hx + 8.0
        } else {
            x + 8.0
        };
        // A label that would overlap one already drawn moves down past it.
        // Each text line gets a box: about 7 px per character for the 12 px
        // bold name and 5.6 px for the 11 px detail, from cap height to
        // descenders.
        let name_w = 7.0 * format!("{:?}", f.name).len() as f64;
        let detail_w = 5.6 * detail.chars().count() as f64;
        let boxes = |top: f64| {
            [
                (label_x, top + 2.0, label_x + name_w, top + 15.0),
                (label_x, top + 17.0, label_x + detail_w, top + 29.0),
            ]
        };
        let hits = |a: &(f64, f64, f64, f64), b: &(f64, f64, f64, f64)| {
            a.0 < b.2 && b.0 < a.2 && a.1 < b.3 && b.1 < a.3
        };
        let mut top = y + 4.0;
        while let Some(&(_, _, _, bottom)) = placed
            .iter()
            .find(|p| boxes(top).iter().any(|b| hits(b, p)))
        {
            top = bottom + 2.0;
        }
        placed.extend(boxes(top));
        let (name_y, detail_y) = (top + 12.0, top + 26.0);
        let _ = writeln!(
            svg,
            r##"  <text x="{:.2}" y="{:.2}" font-size="12" font-weight="600" fill="#111827">{:?}</text>"##,
            label_x, name_y, f.name
        );
        let _ = writeln!(
            svg,
            r##"  <text x="{:.2}" y="{:.2}" font-size="11" fill="#4b5563">{}</text>"##,
            label_x,
            detail_y,
            escape_xml(&detail)
        );
    }

    let _ = writeln!(svg, "</svg>");
    svg
}
