//! Overlay and sag-sensitivity plot SVG renderers.

use std::fmt::Write;

use bikegeo_core::{BrpAngle, OverlayScene, SagSensitivityScene};

use crate::colors::{self, palette_color};
use crate::common::{Viewport, escape_xml};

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
