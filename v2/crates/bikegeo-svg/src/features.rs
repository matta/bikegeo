//! Part-local feature view and tree/ground frame placement SVG renderers.

use std::fmt::Write;

use bikegeo_core::{
    FeatureKind, Features, GroundPlacement, Mm, PartLocal, Placement, Point, Transform, Tree,
};

use crate::colors::{self, palette_color};
use crate::common::{
    LayoutReport, Viewport, axis_obstacles, escape_xml, heading_arrow_obstacles, normalize_zero,
    write_badge_key, write_heading_arrow, write_placed_annotations,
};
use crate::label_layout::{
    Annotation, FillMode, LayoutResult, LayoutTier, Obstacle, PxPoint, PxRect, Tier1Content,
    layout_badges, layout_labels_with_content, measure_text,
};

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

/// Renders one part's features in its own `PartLocal` space: the local axes at
/// the origin, and each feature as a dot with a heading arrow and a label
/// placed via the shared [`crate::label_layout`] engine.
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
        write_heading_arrow(
            &mut svg,
            x,
            y,
            heading_deg,
            ARROW_PX,
            colors::INK_BODY,
            "    ",
        );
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
/// shared [`crate::label_layout`] engine (nearby in Tier 1, or lettered badges plus a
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
pub fn render_ground_placement(title: &str, subtitle: &str, placement: &GroundPlacement) -> String {
    render_ground_placement_with_layout(title, subtitle, placement).0
}

/// Draws the leveled frames, tire outlines, and ground contacts, returning the [`LayoutReport`].
pub fn render_ground_placement_with_layout(
    title: &str,
    subtitle: &str,
    placement: &GroundPlacement,
) -> (String, LayoutReport) {
    render_placed_frames_with_layout(
        title,
        subtitle,
        placement.tree(),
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
                "    ",
            );
            let _ = writeln!(
                svg,
                r##"    <circle cx="{x:.2}" cy="{y:.2}" r="3.5" fill="{color}"/>"##
            );
        }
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
