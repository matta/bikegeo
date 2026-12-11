//! Comparison chart builders converting bike-fit envelopes and fork-sag sweeps
//! into generic [`Scene`] and [`Plot`] representations.

use crate::assembly::{
    GroundPlacement, RearFramesetParts, assemble_rear_frameset, find_unique_feature_link, fit_frame,
};
use crate::error::BikeError;
use crate::features::FeatureName;
use crate::geometry::{Point, World};
use crate::load_state::LoadState;
use crate::parts::{
    BottomBracketSpec, ForkSpec, FrameSpec, LowerCupSpec, SaddleSpec, SeatpostSpec, Steerer,
    WheelSpec,
};
use crate::plot::{Plot, PlotAxisSpec, PlotLabel, PlotLayer, PlotPoint, PlotShape};
use crate::reach::{BrpArcReach, BrpParallelogram};
use crate::sketch::{LayerStyle, Shape, StyleRole};
use crate::units::{BrpAngle, Deg, Mm};
use crate::view::{Scene, SceneInset, SceneLabel, SceneLayer, TargetEllipse, WorldBounds};

/// Line segment connecting two frame/fork landmarks in [`World`].
pub type TubeSegment = (Point<World>, Point<World>);

/// Bottom bracket configuration swept by [`SagCurve::sweep`].
#[derive(Copy, Clone, Debug, PartialEq)]
pub enum BottomBracketSetting {
    /// Standard concentric bottom bracket fixed at the frame shell.
    Concentric,
    /// Eccentric bottom bracket offset by `spindle_offset` at `angle`.
    Eccentric {
        /// Radial offset between shell center and crank spindle.
        spindle_offset: Mm,
        /// Eccentric insert rotation angle in degrees.
        angle: Deg,
    },
}

/// One frame/fork option in a BB-anchored fit-envelope overlay.
#[derive(Clone, Debug)]
pub struct FrameEnvelope {
    /// Human-readable series label displayed in the overlay legend.
    pub label: String,
    /// Categorical palette index assigned to this frame's envelope.
    pub color_index: usize,
    /// Four ordered vertices of the reachable BRP parallelogram in [`World`].
    pub brp_corners: [Point<World>; 4],
    /// Achievable hand-grip segments across catalog stems and spacer stacks.
    pub stem_segments: Vec<TubeSegment>,
    /// Optional reference frame/fork tube silhouette segments.
    pub anchor_tubes: Option<Vec<TubeSegment>>,
}

impl FrameEnvelope {
    /// Extracts structural frame and fork tube segments relative to the dynamic BB spindle
    /// for reference silhouettes.
    ///
    /// # Errors
    ///
    /// Returns [`BikeError::LoadStateMismatch`] if `placement` is not in [`LoadState::Dynamic`],
    /// or [`BikeError::InvalidInput`] if any expected frame or fork landmark feature is missing.
    pub fn tubes_from_placement(
        placement: &GroundPlacement,
    ) -> Result<Vec<TubeSegment>, BikeError> {
        let fit = fit_frame(placement)?;
        let tree = placement.tree();
        let pt = |feature: FeatureName| -> Result<Point<World>, BikeError> {
            let link = find_unique_feature_link(tree, feature)?;
            let world_pt = placement.feature_point(link, feature)?;
            let offset = fit.offset_to(world_pt)?.vector();
            Ok(Point::origin() + offset)
        };
        let rear_axle = pt(FeatureName::RearAxle)?;
        let bb = pt(FeatureName::BbShell)?;
        let seat_tube_top = pt(FeatureName::Collar)?;
        let head_tube_top = pt(FeatureName::HeadTubeTop)?;
        let head_tube_bottom = pt(FeatureName::HeadTubeBottom)?;
        let lower_cup_bottom = pt(FeatureName::LowerCupCrownRaceSeat)?;
        let front_axle = pt(FeatureName::FrontAxle)?;
        Ok(vec![
            (rear_axle, bb),
            (bb, seat_tube_top),
            (rear_axle, seat_tube_top),
            (head_tube_top, head_tube_bottom),
            (lower_cup_bottom, front_axle),
        ])
    }
}

/// Ridden trial landmark plotted on the BRP fit-envelope overlay.
#[derive(Clone, Debug)]
pub struct TrialLandmark {
    /// Short label identifying the ride trial.
    pub label: String,
    /// Spindle-relative BRP position in [`World`].
    pub point: Point<World>,
    /// BRP angle at this trial landmark.
    pub brp_angle: BrpAngle,
}

/// Domain inputs for a BB-anchored multi-frame fit-envelope overlay.
#[derive(Clone, Debug)]
pub struct FitEnvelopeOverlay {
    /// Primary diagram title.
    pub title: String,
    /// Load state in which all envelope coordinates hold.
    pub load_state: LoadState,
    /// Constant BB-to-BRP radial height arc plotted across the envelopes.
    pub brp_height: Mm,
    /// Frame envelopes overlaid on the shared canvas.
    pub frames: Vec<FrameEnvelope>,
    /// Trial landmarks plotted inside the zoomed BRP region.
    pub landmarks: Vec<TrialLandmark>,
    /// Center of the survey BRP uncertainty ellipse in [`World`].
    pub uncertainty_center: Point<World>,
    /// Horizontal 1σ BRP survey uncertainty in millimeters.
    pub sigma_brp_x: Mm,
    /// Vertical 1σ BRP survey uncertainty in millimeters.
    pub sigma_brp_y: Mm,
    /// Target hand-grip coordinate in [`World`].
    pub target_grip: Point<World>,
    /// Optional elliptical hand-grip acceptance region around `target_grip`.
    pub grip_ellipse: Option<TargetEllipse>,
}

/// One dynamic fork axle-to-crown sample along a frame's reachable BRP angle band.
#[derive(Copy, Clone, Debug)]
pub struct SagSample {
    /// Dynamic (sagged) fork axle-to-crown length in millimeters.
    pub dynamic_a2c: Mm,
    /// Slackest reachable BRP angle at `brp_height`.
    pub min_brp_angle: BrpAngle,
    /// Steepest reachable BRP angle at `brp_height`.
    pub max_brp_angle: BrpAngle,
}

/// Reachable BRP angle ribbon across dynamic fork axle-to-crown for one frame.
#[derive(Clone, Debug)]
pub struct SagCurve {
    /// Human-readable frame label shown in the legend.
    pub label: String,
    /// Categorical palette index assigned to this frame's ribbon.
    pub color_index: usize,
    /// Ordered samples across dynamic fork axle-to-crown.
    pub samples: Vec<SagSample>,
}

impl SagCurve {
    /// Sweeps `a2c_samples` for a single rear frameset and records the reachable BRP angle
    /// interval at `brp_height` for each fork length that intersects that height.
    ///
    /// # Errors
    ///
    /// Returns [`BikeError::InvalidInput`] if `brp_height <= 0`, `bottom_bracket` is invalid,
    /// or assembling/evaluating any sample fails.
    #[expect(
        clippy::too_many_arguments,
        reason = "each argument is a separate part or setting of the swept build"
    )]
    pub fn sweep(
        label: impl Into<String>,
        color_index: usize,
        frame: FrameSpec,
        bottom_bracket: BottomBracketSetting,
        lower_cup: LowerCupSpec,
        offset: Mm,
        steerer: Steerer,
        wheel_radius: Mm,
        post: SeatpostSpec,
        saddle: SaddleSpec,
        dynamic_rail_pitch: Deg,
        brp_height: Mm,
        a2c_samples: &[Mm],
    ) -> Result<Self, BikeError> {
        if brp_height <= Mm::ZERO {
            return Err(BikeError::InvalidInput(format!(
                "BRP height must be positive, got {brp_height}"
            )));
        }
        let (bb_spec, bb_angle) = match bottom_bracket {
            BottomBracketSetting::Concentric => (BottomBracketSpec::concentric(), None),
            BottomBracketSetting::Eccentric {
                spindle_offset,
                angle,
            } => (
                BottomBracketSpec::eccentric(spindle_offset, angle, angle)?,
                Some(angle),
            ),
        };
        let wheel = WheelSpec::new(wheel_radius)?;
        let mut samples = Vec::with_capacity(a2c_samples.len());
        for &a2c in a2c_samples {
            let fork = ForkSpec::rigid(a2c, offset, steerer)?;
            let assembled = assemble_rear_frameset(
                &RearFramesetParts {
                    frame,
                    bottom_bracket: bb_spec,
                    lower_cup,
                    fork,
                    rear_wheel: wheel,
                    front_wheel: wheel,
                    seatpost: post,
                    saddle,
                },
                None,
            )?;
            let para = BrpParallelogram::from_tree(
                &assembled.tree,
                &assembled.dynamic_load,
                dynamic_rail_pitch,
                bb_angle,
            )?;
            if let BrpArcReach::InRange {
                min_brp_angle,
                max_brp_angle,
            } = para.intersect_height(brp_height)
            {
                samples.push(SagSample {
                    dynamic_a2c: a2c,
                    min_brp_angle,
                    max_brp_angle,
                });
            }
        }
        Ok(Self {
            label: label.into(),
            color_index,
            samples,
        })
    }
}

/// Named fork dynamic axle-to-crown reference marker on the sag sensitivity chart.
#[derive(Clone, Debug)]
pub struct ForkReference {
    /// Human-readable fork specification label.
    pub label: String,
    /// Dynamic (sagged) axle-to-crown length in millimeters.
    pub dynamic_a2c: Mm,
}

/// Domain inputs for the fork axle-to-crown / sag sensitivity ribbon chart.
#[derive(Clone, Debug)]
pub struct SagSensitivity {
    /// Primary chart title.
    pub title: String,
    /// Load state in which all samples hold.
    pub load_state: LoadState,
    /// Fixed BB-to-BRP radial height used to compute the curves.
    pub brp_height: Mm,
    /// Inclusive `(min, max)` dynamic axle-to-crown range on the horizontal axis.
    pub a2c_range: (Mm, Mm),
    /// Human-readable description for the shaded `target_angle_band`.
    pub target_band_label: String,
    /// Target BRP angle interval highlighted across the chart.
    pub target_angle_band: (BrpAngle, BrpAngle),
    /// Per-frame reachable BRP angle ribbons.
    pub curves: Vec<SagCurve>,
    /// Vertical reference markers for concrete fork builds.
    pub fork_markers: Vec<ForkReference>,
}

/// Translates a [`FitEnvelopeOverlay`] into a generic 2D [`Scene`] with a zoomed BRP inset.
///
/// # Errors
///
/// Returns [`BikeError::InvalidInput`] if `overlay.frames` is empty, `brp_height`,
/// `sigma_brp_x`, or `sigma_brp_y` are non-positive, or `grip_ellipse` is invalid.
pub fn fit_envelope_overlay_view(overlay: &FitEnvelopeOverlay) -> Result<Scene, BikeError> {
    if overlay.frames.is_empty() {
        return Err(BikeError::InvalidInput(
            "fit envelope overlay requires at least one frame".into(),
        ));
    }
    if overlay.brp_height <= Mm::ZERO {
        return Err(BikeError::InvalidInput(format!(
            "BRP height must be positive, got {}",
            overlay.brp_height
        )));
    }
    if overlay.sigma_brp_x <= Mm::ZERO || overlay.sigma_brp_y <= Mm::ZERO {
        return Err(BikeError::InvalidInput(format!(
            "survey BRP sigmas must be positive, got ({}, {})",
            overlay.sigma_brp_x, overlay.sigma_brp_y
        )));
    }
    if let Some(ellipse) = overlay.grip_ellipse {
        ellipse.validate()?;
    }

    let subtitle = format!(
        "State: {} · Units: mm / deg · BRP height R = {:.1} mm · Target HandGrip = ({:.1}, {:.1}) mm",
        overlay.load_state.label(),
        overlay.brp_height.value(),
        overlay.target_grip.x().value(),
        overlay.target_grip.y().value(),
    );

    let mut layers = Vec::new();

    let anchor_shapes: Vec<Shape<World>> = overlay
        .frames
        .iter()
        .filter_map(|f| f.anchor_tubes.as_ref())
        .flat_map(|tubes| tubes.iter())
        .map(|&(start, end)| Shape::Segment {
            start,
            end,
            role: StyleRole::SecondaryDetail,
        })
        .collect();
    if !anchor_shapes.is_empty() {
        layers.push(SceneLayer {
            name: "anchor_tubes".into(),
            legend_label: None,
            style: LayerStyle::new(None, 1.0, true)?,
            shapes: anchor_shapes,
            labels: Vec::new(),
        });
    }

    layers.push(SceneLayer {
        name: "bb_origin".into(),
        legend_label: None,
        style: LayerStyle::neutral(),
        shapes: vec![Shape::Marker {
            point: Point::origin(),
            label: Some("BB (0,0)".into()),
            role: StyleRole::Landmark,
        }],
        labels: Vec::new(),
    });

    for (idx, frame) in overlay.frames.iter().enumerate() {
        if !frame.stem_segments.is_empty() {
            layers.push(SceneLayer {
                name: format!("frame_{idx}_stems"),
                legend_label: None,
                style: LayerStyle::new(Some(frame.color_index), 0.45, false)?,
                shapes: frame
                    .stem_segments
                    .iter()
                    .map(|&(start, end)| Shape::Segment {
                        start,
                        end,
                        role: StyleRole::SecondaryDetail,
                    })
                    .collect(),
                labels: Vec::new(),
            });
        }
        layers.push(SceneLayer {
            name: format!("frame_{idx}_brp"),
            legend_label: Some(frame.label.clone()),
            style: LayerStyle::solid(frame.color_index),
            shapes: vec![Shape::Polygon {
                points: frame.brp_corners.to_vec(),
                role: StyleRole::PrimaryOutline,
            }],
            labels: Vec::new(),
        });
    }

    layers.push(SceneLayer {
        name: "brp_arc".into(),
        legend_label: Some(format!(
            "Constant BRP height arc (R = {:.1} mm)",
            overlay.brp_height.value()
        )),
        style: LayerStyle::neutral(),
        shapes: vec![Shape::Arc {
            center: Point::origin(),
            radius: overlay.brp_height,
            start_angle: BrpAngle::from_const(78.0).to_ccw_heading(),
            sweep_angle: Deg::from_const(10.0),
            role: StyleRole::Reference,
        }],
        labels: Vec::new(),
    });

    layers.push(SceneLayer {
        name: "uncertainty_2sigma".into(),
        legend_label: None,
        style: LayerStyle::new(None, 0.60, true)?,
        shapes: vec![Shape::Ellipse {
            center: overlay.uncertainty_center,
            semi_major: Mm::try_new(overlay.sigma_brp_x.value() * 2.0)?,
            semi_minor: Mm::try_new(overlay.sigma_brp_y.value() * 2.0)?,
            major_axis_angle: Deg::ZERO,
            role: StyleRole::Uncertainty,
        }],
        labels: Vec::new(),
    });
    layers.push(SceneLayer {
        name: "uncertainty_1sigma".into(),
        legend_label: Some(format!(
            "1σ / 2σ survey BRP uncertainty (±{:.2}, ±{:.2} mm)",
            overlay.sigma_brp_x.value(),
            overlay.sigma_brp_y.value()
        )),
        style: LayerStyle::new(None, 0.95, true)?,
        shapes: vec![Shape::Ellipse {
            center: overlay.uncertainty_center,
            semi_major: overlay.sigma_brp_x,
            semi_minor: overlay.sigma_brp_y,
            major_axis_angle: Deg::ZERO,
            role: StyleRole::Uncertainty,
        }],
        labels: Vec::new(),
    });

    let mut target_grip_shapes = Vec::new();
    if let Some(ellipse) = overlay.grip_ellipse {
        target_grip_shapes.push(Shape::Ellipse {
            center: overlay.target_grip,
            semi_major: ellipse.semi_major,
            semi_minor: ellipse.semi_minor,
            major_axis_angle: ellipse.major_axis_heading.deg(),
            role: StyleRole::Region,
        });
    }
    target_grip_shapes.push(Shape::Marker {
        point: overlay.target_grip,
        label: Some(format!(
            "Target HandGrip ({:.1}, {:.1}) mm",
            overlay.target_grip.x().value(),
            overlay.target_grip.y().value(),
        )),
        role: StyleRole::Landmark,
    });
    layers.push(SceneLayer {
        name: "target_grip".into(),
        legend_label: Some(format!(
            "Target HandGrip: ({:.1}, {:.1}) mm",
            overlay.target_grip.x().value(),
            overlay.target_grip.y().value()
        )),
        style: LayerStyle::neutral(),
        shapes: target_grip_shapes,
        labels: Vec::new(),
    });

    if !overlay.landmarks.is_empty() {
        layers.push(SceneLayer {
            name: "landmarks".into(),
            legend_label: None,
            style: LayerStyle::neutral(),
            shapes: overlay
                .landmarks
                .iter()
                .map(|lm| Shape::Marker {
                    point: lm.point,
                    label: None,
                    role: StyleRole::Landmark,
                })
                .collect(),
            labels: Vec::new(),
        });
    }

    let mut zoom_min_x = overlay.uncertainty_center.x().value();
    let mut zoom_max_x = overlay.uncertainty_center.x().value();
    let mut zoom_min_y = overlay.uncertainty_center.y().value();
    let mut zoom_max_y = overlay.uncertainty_center.y().value();
    for frame in &overlay.frames {
        for corner in frame.brp_corners {
            zoom_min_x = zoom_min_x.min(corner.x().value());
            zoom_max_x = zoom_max_x.max(corner.x().value());
            zoom_min_y = zoom_min_y.min(corner.y().value());
            zoom_max_y = zoom_max_y.max(corner.y().value());
        }
    }
    for lm in &overlay.landmarks {
        zoom_min_x = zoom_min_x.min(lm.point.x().value());
        zoom_max_x = zoom_max_x.max(lm.point.x().value());
        zoom_min_y = zoom_min_y.min(lm.point.y().value());
        zoom_max_y = zoom_max_y.max(lm.point.y().value());
    }
    let zoom_pad = 24.0;
    let inset_bounds = WorldBounds::new(
        Point::new(
            Mm::try_new(zoom_min_x - zoom_pad)?,
            Mm::try_new(zoom_min_y - zoom_pad)?,
        ),
        Point::new(
            Mm::try_new(zoom_max_x + zoom_pad)?,
            Mm::try_new(zoom_max_y + zoom_pad)?,
        ),
    )?;
    let inset_labels = overlay
        .landmarks
        .iter()
        .map(|lm| SceneLabel {
            point: lm.point,
            text: format!("{} ({:.2}°)", lm.label, lm.brp_angle.value()),
            role: StyleRole::Landmark,
        })
        .collect();

    let mut scene = Scene::new(overlay.title.clone(), subtitle, layers);
    scene.view_bounds = Some(WorldBounds::new(
        Point::new(Mm::from_const(-520.0), Mm::from_const(-40.0)),
        Point::new(Mm::from_const(780.0), Mm::from_const(860.0)),
    )?);
    scene.inset = Some(SceneInset {
        title: "Zoomed BRP Parallelograms, Arc & Trial Landmarks".into(),
        bounds: inset_bounds,
        labels: inset_labels,
    });

    Ok(scene)
}

/// Translates a [`SagSensitivity`] specification into a generic XY [`Plot`].
///
/// # Errors
///
/// Returns [`BikeError::InvalidInput`] if `brp_height <= 0`, `a2c_range` does not
/// satisfy `min < max`, or any coordinate is non-finite.
pub fn sag_sensitivity_plot(sensitivity: &SagSensitivity) -> Result<Plot, BikeError> {
    if sensitivity.brp_height <= Mm::ZERO {
        return Err(BikeError::InvalidInput(format!(
            "BRP height must be positive, got {}",
            sensitivity.brp_height
        )));
    }
    let min_a2c = sensitivity.a2c_range.0.value();
    let max_a2c = sensitivity.a2c_range.1.value();
    if min_a2c >= max_a2c {
        return Err(BikeError::InvalidInput(format!(
            "a2c_range must satisfy min < max, got ({min_a2c}, {max_a2c})"
        )));
    }

    let band_lo = sensitivity
        .target_angle_band
        .0
        .value()
        .min(sensitivity.target_angle_band.1.value());
    let band_hi = sensitivity
        .target_angle_band
        .0
        .value()
        .max(sensitivity.target_angle_band.1.value());
    let mut min_sa = band_lo;
    let mut max_sa = band_hi;
    for curve in &sensitivity.curves {
        for sample in &curve.samples {
            min_sa = min_sa.min(sample.min_brp_angle.value());
            max_sa = max_sa.max(sample.max_brp_angle.value());
        }
    }
    let y_min = (min_sa - 0.35).floor();
    let y_max = (max_sa + 0.35).ceil();

    let a2c_span = max_a2c - min_a2c;
    let x_axis = PlotAxisSpec::new(
        "Dynamic Fork Axle-to-Crown (mm)",
        "",
        Some((min_a2c, max_a2c)),
        (a2c_span >= 10.0).then_some(5.0),
    )?;
    let y_axis = PlotAxisSpec::new(
        "BRP Angle (° · slacker ↓ / steeper ↑)",
        "°",
        Some((y_min, y_max)),
        Some(0.5),
    )?;
    let subtitle = format!(
        "State: {} · Units: mm / deg · Fixed BRP height = {:.1} mm",
        sensitivity.load_state.label(),
        sensitivity.brp_height.value(),
    );

    let mut layers = Vec::with_capacity(sensitivity.curves.len() + 2);

    layers.push(PlotLayer {
        name: "target_band".into(),
        legend_label: None,
        style: LayerStyle::neutral(),
        shapes: vec![
            PlotShape::Polygon {
                points: vec![
                    PlotPoint::new(min_a2c, band_lo)?,
                    PlotPoint::new(max_a2c, band_lo)?,
                    PlotPoint::new(max_a2c, band_hi)?,
                    PlotPoint::new(min_a2c, band_hi)?,
                ],
                role: StyleRole::Region,
            },
            PlotShape::Segment {
                start: PlotPoint::new(min_a2c, band_lo)?,
                end: PlotPoint::new(max_a2c, band_lo)?,
                role: StyleRole::Reference,
            },
            PlotShape::Segment {
                start: PlotPoint::new(min_a2c, band_hi)?,
                end: PlotPoint::new(max_a2c, band_hi)?,
                role: StyleRole::Reference,
            },
        ],
        labels: vec![PlotLabel {
            point: PlotPoint::new(max_a2c - a2c_span * 0.0375, band_hi)?,
            text: format!(
                "{} ({band_lo:.2}°–{band_hi:.2}°)",
                sensitivity.target_band_label
            ),
            role: StyleRole::Landmark,
        }],
    });

    let mut visible_forks: Vec<&ForkReference> = sensitivity
        .fork_markers
        .iter()
        .filter(|m| {
            let x = m.dynamic_a2c.value();
            x >= min_a2c && x <= max_a2c
        })
        .collect();
    visible_forks.sort_by_key(|a| a.dynamic_a2c);
    if !visible_forks.is_empty() {
        let mut shapes = Vec::with_capacity(visible_forks.len());
        let mut labels = Vec::with_capacity(visible_forks.len());
        for fork in visible_forks {
            let x = fork.dynamic_a2c.value();
            shapes.push(PlotShape::Segment {
                start: PlotPoint::new(x, y_min)?,
                end: PlotPoint::new(x, y_max)?,
                role: StyleRole::Guide,
            });
            labels.push(PlotLabel {
                point: PlotPoint::new(x, y_max - 0.15)?,
                text: fork.label.clone(),
                role: StyleRole::Reference,
            });
        }
        layers.push(PlotLayer {
            name: "fork_references".into(),
            legend_label: None,
            style: LayerStyle::neutral(),
            shapes,
            labels,
        });
    }

    for (idx, curve) in sensitivity.curves.iter().enumerate() {
        if curve.samples.is_empty() {
            continue;
        }
        if curve.samples.len() == 1 {
            let sample = curve.samples[0];
            let x = sample.dynamic_a2c.value();
            let lo = sample.min_brp_angle.value();
            let hi = sample.max_brp_angle.value();
            let top_pt = PlotPoint::new(x, hi)?;
            let bot_pt = PlotPoint::new(x, lo)?;
            let shapes = if (hi - lo).abs() > 1e-12 {
                vec![
                    PlotShape::Segment {
                        start: bot_pt,
                        end: top_pt,
                        role: StyleRole::PrimaryOutline,
                    },
                    PlotShape::Marker {
                        point: top_pt,
                        label: None,
                        role: StyleRole::PrimaryOutline,
                    },
                    PlotShape::Marker {
                        point: bot_pt,
                        label: None,
                        role: StyleRole::PrimaryOutline,
                    },
                ]
            } else {
                vec![PlotShape::Marker {
                    point: top_pt,
                    label: None,
                    role: StyleRole::PrimaryOutline,
                }]
            };
            layers.push(PlotLayer {
                name: format!("curve_{idx}"),
                legend_label: Some(curve.label.clone()),
                style: LayerStyle::solid(curve.color_index),
                shapes,
                labels: Vec::new(),
            });
            continue;
        }
        let mut top_pts = Vec::with_capacity(curve.samples.len());
        let mut bot_pts = Vec::with_capacity(curve.samples.len());
        for sample in &curve.samples {
            top_pts.push(PlotPoint::new(
                sample.dynamic_a2c.value(),
                sample.max_brp_angle.value(),
            )?);
            bot_pts.push(PlotPoint::new(
                sample.dynamic_a2c.value(),
                sample.min_brp_angle.value(),
            )?);
        }
        let mut ribbon_pts = Vec::with_capacity(curve.samples.len() * 2);
        ribbon_pts.extend(top_pts.iter().copied());
        ribbon_pts.extend(bot_pts.iter().rev().copied());
        layers.push(PlotLayer {
            name: format!("curve_{idx}"),
            legend_label: Some(curve.label.clone()),
            style: LayerStyle::solid(curve.color_index),
            shapes: vec![
                PlotShape::Polygon {
                    points: ribbon_pts,
                    role: StyleRole::Region,
                },
                PlotShape::Polyline {
                    points: top_pts,
                    role: StyleRole::PrimaryOutline,
                },
                PlotShape::Polyline {
                    points: bot_pts,
                    role: StyleRole::PrimaryOutline,
                },
            ],
            labels: Vec::new(),
        });
    }

    Ok(Plot::new(
        sensitivity.title.clone(),
        subtitle,
        x_axis,
        y_axis,
        layers,
    ))
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::geometry::Heading;
    use crate::parts::{
        FrameChart, LowerBore, LowerCupStandard, ReachDimension, SaddleMeasurements,
        SeatTubeDimension,
    };

    fn test_frame() -> FrameSpec {
        FrameSpec::new(FrameChart {
            reach: ReachDimension::Reach(Mm::from_const(430.0)),
            stack: Mm::from_const(635.0),
            head_tube_angle: Deg::from_const(68.0),
            seat_tube_angle: Deg::from_const(74.0),
            head_tube_length: Mm::from_const(120.0),
            seat_tube: SeatTubeDimension::Length(Mm::from_const(490.0)),
            bb_drop: Mm::from_const(70.0),
            chainstay: Mm::from_const(445.0),
            lower_bore: LowerBore::Pressed44,
            min_post_insertion: Mm::ZERO,
            max_post_insertion: Mm::from_const(290.0),
        })
        .unwrap()
    }

    fn test_post() -> SeatpostSpec {
        SeatpostSpec::rigid(
            Mm::from_const(380.0),
            Mm::from_const(100.0),
            Mm::from_const(280.0),
            Mm::ZERO,
            Mm::from_const(42.0),
        )
        .unwrap()
    }

    fn test_saddle() -> SaddleSpec {
        SaddleSpec::new(SaddleMeasurements {
            rail_center_to_brp: Mm::from_const(20.0),
            rail_center_to_sit_bones: Mm::from_const(-47.0),
            rail_to_brp_height: Mm::from_const(37.25),
            sit_bones_elevation: Mm::from_const(12.75),
            rail_length: Mm::from_const(60.0),
            nose_x: Mm::from_const(148.0),
            tail_x: Mm::from_const(-127.0),
            level_rail_pitch: Deg::from_const(5.0),
        })
        .unwrap()
    }

    fn sample_overlay() -> FitEnvelopeOverlay {
        FitEnvelopeOverlay {
            title: "Test Overlay".into(),
            load_state: LoadState::Dynamic,
            brp_height: Mm::from_const(750.0),
            frames: vec![FrameEnvelope {
                label: "Frame A".into(),
                color_index: 0,
                brp_corners: [
                    Point::new(Mm::from_const(-230.0), Mm::from_const(700.0)),
                    Point::new(Mm::from_const(-200.0), Mm::from_const(705.0)),
                    Point::new(Mm::from_const(-210.0), Mm::from_const(745.0)),
                    Point::new(Mm::from_const(-240.0), Mm::from_const(740.0)),
                ],
                stem_segments: vec![(
                    Point::new(Mm::from_const(400.0), Mm::from_const(710.0)),
                    Point::new(Mm::from_const(390.0), Mm::from_const(740.0)),
                )],
                anchor_tubes: None,
            }],
            landmarks: vec![TrialLandmark {
                label: "460mm".into(),
                point: Point::new(Mm::from_const(-215.0), Mm::from_const(718.0)),
                brp_angle: BrpAngle::from_const(73.33),
            }],
            uncertainty_center: Point::new(Mm::from_const(-215.0), Mm::from_const(718.0)),
            sigma_brp_x: Mm::from_const(2.9),
            sigma_brp_y: Mm::from_const(1.8),
            target_grip: Point::new(Mm::from_const(450.0), Mm::from_const(740.0)),
            grip_ellipse: Some(TargetEllipse {
                semi_minor: Mm::from_const(10.0),
                semi_major: Mm::from_const(15.0),
                major_axis_heading: Heading::new(Deg::from_const(24.0)),
            }),
        }
    }

    #[test]
    fn sag_curve_sweep_supports_eccentric_bb_and_validates_empty_samples() {
        let frame = test_frame();
        let cup = LowerCupSpec::new(LowerCupStandard::Ec44, Mm::from_const(12.0)).unwrap();
        let post = test_post();
        let saddle = test_saddle();
        let a2c = [Mm::from_const(485.0), Mm::from_const(495.0)];

        let conc = SagCurve::sweep(
            "concentric",
            0,
            frame,
            BottomBracketSetting::Concentric,
            cup,
            Mm::from_const(44.0),
            Steerer::Tapered,
            Mm::from_const(372.0),
            post,
            saddle,
            Deg::from_const(5.0),
            Mm::from_const(740.0),
            &a2c,
        )
        .unwrap();
        let ecc = SagCurve::sweep(
            "eccentric",
            1,
            frame,
            BottomBracketSetting::Eccentric {
                spindle_offset: Mm::from_const(8.5),
                angle: Deg::from_const(30.0),
            },
            cup,
            Mm::from_const(44.0),
            Steerer::Tapered,
            Mm::from_const(372.0),
            post,
            saddle,
            Deg::from_const(5.0),
            Mm::from_const(740.0),
            &a2c,
        )
        .unwrap();

        assert_eq!(conc.samples.len(), 2);
        assert_eq!(ecc.samples.len(), 2);
        assert!(
            (conc.samples[0].min_brp_angle.value() - ecc.samples[0].min_brp_angle.value()).abs()
                > 0.1
        );

        // Invalid BB offset and non-positive BRP height must fail even when a2c_samples is empty.
        assert!(matches!(
            SagCurve::sweep(
                "bad_bb",
                0,
                frame,
                BottomBracketSetting::Eccentric {
                    spindle_offset: Mm::ZERO,
                    angle: Deg::ZERO,
                },
                cup,
                Mm::from_const(44.0),
                Steerer::Tapered,
                Mm::from_const(372.0),
                post,
                saddle,
                Deg::from_const(5.0),
                Mm::from_const(740.0),
                &[],
            )
            .unwrap_err(),
            BikeError::InvalidInput(_)
        ));
        assert!(matches!(
            SagCurve::sweep(
                "bad_brp_height",
                0,
                frame,
                BottomBracketSetting::Concentric,
                cup,
                Mm::from_const(44.0),
                Steerer::Tapered,
                Mm::from_const(372.0),
                post,
                saddle,
                Deg::from_const(5.0),
                Mm::ZERO,
                &[],
            )
            .unwrap_err(),
            BikeError::InvalidInput(_)
        ));
    }

    #[test]
    fn fit_envelope_overlay_view_validates_inputs_and_builds_inset_scene() {
        let valid = sample_overlay();
        let scene = fit_envelope_overlay_view(&valid).unwrap();
        assert!(scene.view_bounds.is_some());
        let inset = scene.inset.as_ref().unwrap();
        assert_eq!(inset.labels.len(), 1);
        assert!(inset.bounds.min().x().value() < -240.0);
        assert!(inset.bounds.max().x().value() > -200.0);
        assert_eq!(
            scene
                .layers
                .iter()
                .filter(|l| l.legend_label.is_some())
                .count(),
            4
        );
        assert!(scene.layers.iter().any(|l| matches!(
            l.shapes.first(),
            Some(Shape::Arc {
                radius,
                sweep_angle,
                ..
            }) if *radius == Mm::from_const(750.0) && *sweep_angle == Deg::from_const(10.0)
        )));

        let mut bad = valid.clone();
        bad.frames.clear();
        assert!(matches!(
            fit_envelope_overlay_view(&bad),
            Err(BikeError::InvalidInput(_))
        ));

        let mut bad = valid.clone();
        bad.brp_height = Mm::ZERO;
        assert!(matches!(
            fit_envelope_overlay_view(&bad),
            Err(BikeError::InvalidInput(_))
        ));

        let mut bad = valid.clone();
        bad.sigma_brp_x = Mm::ZERO;
        assert!(matches!(
            fit_envelope_overlay_view(&bad),
            Err(BikeError::InvalidInput(_))
        ));

        let mut bad = valid.clone();
        bad.grip_ellipse.as_mut().unwrap().semi_minor = Mm::ZERO;
        assert!(matches!(
            fit_envelope_overlay_view(&bad),
            Err(BikeError::InvalidInput(_))
        ));

        let mut without_ellipse = valid;
        without_ellipse.grip_ellipse = None;
        let scene_no_ellipse = fit_envelope_overlay_view(&without_ellipse).unwrap();
        let target_layer = scene_no_ellipse
            .layers
            .iter()
            .find(|l| l.name == "target_grip")
            .unwrap();
        assert_eq!(target_layer.shapes.len(), 1);
        assert!(matches!(target_layer.shapes[0], Shape::Marker { .. }));
    }

    #[test]
    fn sag_sensitivity_plot_validates_inputs_and_builds_ribbons() {
        let valid = SagSensitivity {
            title: "Sag Sensitivity".into(),
            load_state: LoadState::Dynamic,
            brp_height: Mm::from_const(754.1),
            a2c_range: (Mm::from_const(475.0), Mm::from_const(515.0)),
            target_band_label: "Target band 460–455 mm".into(),
            target_angle_band: (BrpAngle::from_const(73.33), BrpAngle::from_const(73.71)),
            curves: vec![SagCurve {
                label: "Frame A".into(),
                color_index: 0,
                samples: vec![
                    SagSample {
                        dynamic_a2c: Mm::from_const(480.0),
                        min_brp_angle: BrpAngle::from_const(73.0),
                        max_brp_angle: BrpAngle::from_const(74.5),
                    },
                    SagSample {
                        dynamic_a2c: Mm::from_const(500.0),
                        min_brp_angle: BrpAngle::from_const(72.1),
                        max_brp_angle: BrpAngle::from_const(73.6),
                    },
                ],
            }],
            fork_markers: vec![
                ForkReference {
                    label: "Outside".into(),
                    dynamic_a2c: Mm::from_const(460.0),
                },
                ForkReference {
                    label: "Inside".into(),
                    dynamic_a2c: Mm::from_const(490.0),
                },
            ],
        };

        let plot = sag_sensitivity_plot(&valid).unwrap();
        assert_eq!(plot.x_axis.bounds(), Some((475.0, 515.0)));
        assert_eq!(plot.y_axis.unit_suffix, "°");
        let fork_layer = plot
            .layers
            .iter()
            .find(|l| l.name == "fork_references")
            .unwrap();
        assert_eq!(fork_layer.shapes.len(), 1);
        assert_eq!(fork_layer.labels[0].text, "Inside");

        let curve_layer = plot.layers.iter().find(|l| l.name == "curve_0").unwrap();
        assert!(matches!(
            &curve_layer.shapes[0],
            PlotShape::Polygon { points, role: StyleRole::Region } if points.len() == 4
        ));

        let mut bad = valid.clone();
        bad.brp_height = Mm::ZERO;
        assert!(matches!(
            sag_sensitivity_plot(&bad),
            Err(BikeError::InvalidInput(_))
        ));

        let mut bad = valid;
        bad.a2c_range = (Mm::from_const(515.0), Mm::from_const(475.0));
        assert!(matches!(
            sag_sensitivity_plot(&bad),
            Err(BikeError::InvalidInput(_))
        ));
    }

    #[test]
    fn sag_sensitivity_plot_keeps_narrow_target_label_inside_bounds_and_draws_single_samples() {
        let sag = SagSensitivity {
            title: "Narrow + Single Sample".into(),
            load_state: LoadState::Dynamic,
            brp_height: Mm::from_const(754.1),
            a2c_range: (Mm::from_const(490.0), Mm::from_const(490.5)),
            target_band_label: "Target".into(),
            target_angle_band: (BrpAngle::from_const(73.33), BrpAngle::from_const(73.71)),
            curves: vec![SagCurve {
                label: "Single Point".into(),
                color_index: 0,
                samples: vec![SagSample {
                    dynamic_a2c: Mm::from_const(490.25),
                    min_brp_angle: BrpAngle::from_const(73.1),
                    max_brp_angle: BrpAngle::from_const(74.2),
                }],
            }],
            fork_markers: Vec::new(),
        };

        let plot = sag_sensitivity_plot(&sag).unwrap();
        assert_eq!(plot.x_axis.tick_step(), None);
        let band_layer = plot
            .layers
            .iter()
            .find(|l| l.name == "target_band")
            .unwrap();
        let label_x = band_layer.labels[0].point.x();
        assert!(
            label_x > 490.0 && label_x < 490.5,
            "expected target_band label inside (490.0, 490.5), got {label_x}"
        );

        let curve_layer = plot.layers.iter().find(|l| l.name == "curve_0").unwrap();
        assert_eq!(curve_layer.legend_label.as_deref(), Some("Single Point"));
        assert!(matches!(
            curve_layer.shapes.first(),
            Some(PlotShape::Segment { start, end, role: StyleRole::PrimaryOutline })
                if (start.x() - 490.25).abs() < 1e-12 && (end.x() - 490.25).abs() < 1e-12
        ));
    }
}
