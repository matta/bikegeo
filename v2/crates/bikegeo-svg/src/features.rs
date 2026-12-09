//! Part-local feature view and tree/ground frame placement SVG renderers.

use bikegeo_core::{
    FeatureKind, Features, GroundPlacement, Mm, PartLocal, Placement, Point, Transform, Tree,
};

use crate::box_layout::{
    DEFAULT_CANVAS_MARGIN, HeaderSpec, LegendEntry, LegendSwatch, SinglePanelSpec, draw_header,
    draw_legend_flow, layout_legend_flow, layout_panel_with_optional_key,
};
use crate::colors::{self, palette_color};
use crate::common::{
    DataBounds, LayoutReport, Viewport, draw_badge_key, draw_placed_annotations, normalize_zero,
};
use crate::drawable::{Drawable, draw_primitives};
use crate::label_layout::{Annotation, FillMode, PxPoint, PxRect, Tier1Content};
use crate::style::{self, StrokeStyle};
use crate::svg_writer::{Fill, PxSize, SvgWriter, TextAnchor};

const FEATURE_VIEW_SPEC: SinglePanelSpec =
    SinglePanelSpec::standard(1000.0, 40.0, 70.0, 410.0, 358.0);
const PLACEMENT_VIEW_SPEC: SinglePanelSpec =
    SinglePanelSpec::standard(1060.0, 40.0, 74.0, 490.0, 358.0);

const FEATURE_CANVAS_HEIGHT: f64 = 520.0;
const FEATURE_PAD_MM: f64 = 30.0;
const FEATURE_AXIS_PX: f64 = 48.0;

const PLACEMENT_MIN_HEIGHT: f64 = 620.0;
const PLACEMENT_PAD_MM: f64 = 45.0;
const PLACEMENT_AXIS_PX: f64 = 42.0;

const ARROW_PX: f64 = 18.0;
const GROUND_LABEL_Y_OFFSET: f64 = 15.0;
const GROUND_LABEL_BOX_TOP_GAP: f64 = 4.0;
const MIN_JOINT_CONNECTOR_PX: f64 = 1.0;
const LINK_POLYLINE_OPACITY: f64 = 0.45;

const PLACEMENT_LEGEND_TOP_GAP: f64 = 34.0;
const PLACEMENT_LEGEND_ROW_HEIGHT: f64 = 18.0;
const PLACEMENT_LEGEND_BOTTOM_PAD: f64 = 22.0;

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
    let (mut min_x, mut max_x, mut min_y, mut max_y) = (0.0_f64, 0.0_f64, 0.0_f64, 0.0_f64);
    for f in features.iter() {
        let p = f.pose.origin();
        min_x = min_x.min(p.x().value());
        max_x = max_x.max(p.x().value());
        min_y = min_y.min(p.y().value());
        max_y = max_y.max(p.y().value());
    }
    let world_bounds = DataBounds::from_extents(min_x, max_x, min_y, max_y).padded(FEATURE_PAD_MM);

    let panel =
        layout_panel_with_optional_key(&FEATURE_VIEW_SPEC, Tier1Content::TitleAndDetail, |rect| {
            let vp = Viewport::isotropic(rect, world_bounds);
            let mut drawables = vec![Drawable::OriginAxes {
                origin: vp.px_xy(0.0, 0.0),
                length_px: FEATURE_AXIS_PX,
                labeled: true,
            }];
            let center_hint = Some(vp.px_xy(world_bounds.x.center(), world_bounds.y.center()));
            let mut annotations = Vec::with_capacity(features.iter().count());
            for f in features.iter() {
                let p = f.pose.origin();
                let anchor = vp.px_xy(p.x().value(), p.y().value());
                let heading_deg = f.pose.heading().deg().value();
                drawables.push(Drawable::HeadingArrow {
                    base: anchor,
                    heading_deg,
                    length_px: ARROW_PX,
                    color: colors::INK_BODY,
                });
                drawables.push(Drawable::Circle {
                    center: anchor,
                    radius: style::MARKER_RADIUS_FEATURE,
                    fill: Some(Fill::solid(colors::SERIES_BLUE)),
                    stroke: None,
                    obstacle_fill: None,
                });
                let detail = format!(
                    "{} · ({:.1}, {:.1}) · {:.1}°",
                    feature_kind_label(f.kind),
                    normalize_zero(p.x().value()),
                    normalize_zero(p.y().value()),
                    normalize_zero(heading_deg),
                );
                annotations.push(Annotation {
                    anchor,
                    title: format!("{:?}", f.name),
                    detail: Some(detail),
                    color: colors::INK_PRIMARY,
                    outward_hint: center_hint,
                });
            }
            (vp, drawables, annotations)
        });

    let mut w = SvgWriter::new(PxSize::new(
        FEATURE_VIEW_SPEC.canvas_width,
        FEATURE_CANVAS_HEIGHT,
    ));
    draw_header(
        &mut w,
        HeaderSpec::STANDARD,
        title,
        "Space: PartLocal · Units: mm · arrows show each feature's +X heading",
    );
    w.defs(|w| w.clip_rect("feature-clip", panel.plot_rect));
    w.rect(
        panel.plot_rect,
        Some(Fill::solid(colors::PLOT_BG)),
        Some(StrokeStyle::solid(colors::BORDER, style::STROKE_HAIRLINE)),
        None,
    );
    w.clipped_group("feature-clip", |w| {
        draw_primitives(w, &panel.drawables);
        draw_placed_annotations(w, &panel.label_layout, Tier1Content::TitleAndDetail);
    });
    if let Some((divider_x, key_rect)) = panel.key_column {
        draw_badge_key(&mut w, divider_x, key_rect, &panel.label_layout);
    }

    (w.finish(), LayoutReport::from_layout(&panel.label_layout))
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
    let raw_bounds = DataBounds::from_extents(min_x, max_x, min_y, max_y);
    let world_bounds = raw_bounds.padded(PLACEMENT_PAD_MM);

    let panel = layout_panel_with_optional_key(
        &PLACEMENT_VIEW_SPEC,
        Tier1Content::TitleAndDetail,
        |rect| {
            let vp = Viewport::isotropic(rect, world_bounds);
            let mut drawables = Vec::new();

            if let Some([rear, front]) = ground_contacts {
                let ground_height = rear.y().value();
                let left_pt = vp.px_xy(raw_bounds.x.min, ground_height);
                let right_pt = vp.px_xy(raw_bounds.x.max, ground_height);
                drawables.push(Drawable::Line {
                    a: left_pt,
                    b: right_pt,
                    stroke: StrokeStyle::solid(colors::STROKE_SECONDARY, style::STROKE_REGION),
                    round_cap: false,
                    obstacle: true,
                });
                let ground_label = format!("ground (y = {ground_height:.1} mm)");
                let (gl_w, gl_h) = style::AXIS_TAG.measure(&ground_label);
                drawables.push(Drawable::TextTag {
                    pos: PxPoint::new(left_pt.x, left_pt.y + GROUND_LABEL_Y_OFFSET),
                    text: ground_label,
                    style: style::AXIS_TAG,
                    color: colors::INK_BODY,
                    anchor: TextAnchor::Start,
                    obstacle_box: Some(PxRect {
                        left: left_pt.x,
                        top: left_pt.y + GROUND_LABEL_BOX_TOP_GAP,
                        right: left_pt.x + gl_w,
                        bottom: left_pt.y + GROUND_LABEL_BOX_TOP_GAP + gl_h,
                    }),
                });
                for contact in [rear, front] {
                    drawables.push(Drawable::Circle {
                        center: vp.px_xy(contact.x().value(), contact.y().value()),
                        radius: style::MARKER_RADIUS_CONTACT,
                        fill: Some(Fill::solid(colors::INK_BODY)),
                        stroke: None,
                        obstacle_fill: Some(FillMode::Filled),
                    });
                }
            }
            for &(hub, radius, color) in &tires {
                drawables.push(Drawable::Circle {
                    center: vp.px_xy(hub.x().value(), hub.y().value()),
                    radius: radius * vp.scale(),
                    fill: None,
                    stroke: Some(StrokeStyle::solid(color, style::STROKE_JOINT)),
                    obstacle_fill: Some(FillMode::Hollow),
                });
            }

            drawables.push(Drawable::OriginAxes {
                origin: vp.px_xy(0.0, 0.0),
                length_px: PLACEMENT_AXIS_PX,
                labeled: true,
            });

            // Dashed connectors across joints whose parent and child frames are displaced.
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
                let a = vp.px_xy(p0.x().value(), p0.y().value());
                let b = vp.px_xy(p1.x().value(), p1.y().value());
                if a.dist(b) > MIN_JOINT_CONNECTOR_PX {
                    drawables.push(Drawable::Line {
                        a,
                        b,
                        stroke: StrokeStyle::solid(colors::STROKE_SECONDARY, style::STROKE_JOINT)
                            .with_dash(Some(style::DASH_MEDIUM)),
                        round_cap: false,
                        obstacle: true,
                    });
                }
            }

            let center_hint = Some(vp.px_xy(raw_bounds.x.center(), raw_bounds.y.center()));
            let mut annotations = Vec::new();
            for (link_idx, link) in tree.links().iter().enumerate() {
                let Some(link_in_view) = link_transform(link.name()) else {
                    continue;
                };
                let color = palette_color(link_idx);
                let frame_pts: Vec<_> = link
                    .frames()
                    .iter()
                    .map(|frame| {
                        let p = link_in_view.apply_point(frame.pose().origin());
                        vp.px_xy(p.x().value(), p.y().value())
                    })
                    .collect();
                if frame_pts.len() >= 2 {
                    drawables.push(Drawable::Polyline {
                        points: frame_pts,
                        stroke: StrokeStyle::solid(color, style::STROKE_EMPHASIS)
                            .with_opacity(LINK_POLYLINE_OPACITY),
                        rounded: false,
                        obstacle: true,
                    });
                }
                for frame in link.frames() {
                    let pose = link_in_view.apply_pose(frame.pose());
                    let p = pose.origin();
                    let anchor = vp.px_xy(p.x().value(), p.y().value());
                    let heading_deg = pose.heading().deg().value();
                    drawables.push(Drawable::HeadingArrow {
                        base: anchor,
                        heading_deg,
                        length_px: ARROW_PX,
                        color,
                    });
                    drawables.push(Drawable::Circle {
                        center: anchor,
                        radius: style::MARKER_RADIUS_FEATURE,
                        fill: Some(Fill::solid(color)),
                        stroke: None,
                        obstacle_fill: None,
                    });
                    annotations.push(Annotation {
                        anchor,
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
            (vp, drawables, annotations)
        },
    );

    let legend_entries: Vec<LegendEntry> = tree
        .links()
        .iter()
        .enumerate()
        .map(|(link_idx, link)| {
            let color = palette_color(link_idx);
            let label = if link.name() == tree.base_name() {
                format!("{} (base)", link.name())
            } else {
                link.name().to_owned()
            };
            LegendEntry {
                label,
                swatch: LegendSwatch::Box {
                    fill: Fill::solid(color),
                    stroke: None,
                },
            }
        })
        .collect();

    let legend = layout_legend_flow(
        PxPoint::new(
            PLACEMENT_VIEW_SPEC.left_gutter,
            panel.plot_rect.bottom + PLACEMENT_LEGEND_TOP_GAP,
        ),
        PLACEMENT_VIEW_SPEC.canvas_width - DEFAULT_CANVAS_MARGIN,
        PLACEMENT_LEGEND_ROW_HEIGHT,
        PLACEMENT_LEGEND_BOTTOM_PAD,
        legend_entries,
    );
    let height = PLACEMENT_MIN_HEIGHT.max(legend.bottom_y);

    let mut w = SvgWriter::new(PxSize::new(PLACEMENT_VIEW_SPEC.canvas_width, height));
    draw_header(&mut w, HeaderSpec::STANDARD, title, subtitle);
    w.defs(|w| w.clip_rect("placement-clip", panel.plot_rect));
    w.rect(
        panel.plot_rect,
        Some(Fill::solid(colors::PLOT_BG)),
        Some(StrokeStyle::solid(colors::BORDER, style::STROKE_HAIRLINE)),
        None,
    );
    w.clipped_group("placement-clip", |w| {
        draw_primitives(w, &panel.drawables);
        draw_placed_annotations(w, &panel.label_layout, Tier1Content::TitleAndDetail);
    });
    if let Some((divider_x, key_rect)) = panel.key_column {
        draw_badge_key(&mut w, divider_x, key_rect, &panel.label_layout);
    }
    draw_legend_flow(&mut w, &legend);

    (w.finish(), LayoutReport::from_layout(&panel.label_layout))
}
