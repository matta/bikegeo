#![expect(
    missing_docs,
    clippy::missing_errors_doc,
    reason = "not yet documented"
)]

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
use crate::reach::{BrpArcReach, BrpParallelogram, GripOval};
use crate::units::{BrpAngle, Deg, Mm};

/// Line segment connecting two frame/fork landmarks in [`World`].
pub type TubeSegment = (Point<World>, Point<World>);

/// Bottom bracket configuration swept by [`SagCurve::sweep`].
#[derive(Copy, Clone, Debug, PartialEq)]
pub enum BottomBracketSetting {
    Concentric,
    Eccentric { spindle_offset: Mm, angle: Deg },
}

/// One frame/fork option in a BB-anchored fit-envelope overlay.
#[derive(Clone, Debug)]
pub struct FrameOverlay {
    pub label: String,
    pub color_index: usize,
    pub brp_corners: [Point<World>; 4],
    pub brp_arc: BrpArcReach,
    pub stem_segments: Vec<TubeSegment>,
    pub anchor_tubes: Option<Vec<TubeSegment>>,
}

impl FrameOverlay {
    /// Extracts structural frame+fork tube segments relative to the dynamic BB spindle
    /// for reference silhouettes.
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
pub struct LandmarkMarker {
    pub label: String,
    pub point: Point<World>,
    pub brp_angle: BrpAngle,
}

/// Pure scene primitives for a BB-anchored multi-frame fit-envelope overlay.
#[derive(Clone, Debug)]
pub struct OverlayScene {
    pub title: String,
    pub load_state: LoadState,
    pub brp_height: Mm,
    pub frames: Vec<FrameOverlay>,
    pub landmarks: Vec<LandmarkMarker>,
    pub uncertainty_center: Point<World>,
    pub sigma_brp_x: Mm,
    pub sigma_brp_y: Mm,
    pub target_grip: Point<World>,
    pub grip_oval: GripOval,
}

/// One dynamic fork A2C sample along a frame's reachable BRP angle band.
#[derive(Copy, Clone, Debug)]
pub struct SagSample {
    pub dynamic_a2c: Mm,
    pub min_brp_angle: BrpAngle,
    pub max_brp_angle: BrpAngle,
}

/// Reachable BRP angle ribbon across dynamic fork A2C for one frame.
#[derive(Clone, Debug)]
pub struct SagCurve {
    pub label: String,
    pub color_index: usize,
    pub samples: Vec<SagSample>,
}

impl SagCurve {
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
        rake: Mm,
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
            let fork = ForkSpec::rigid(a2c, rake, steerer)?;
            let assembled = assemble_rear_frameset(&RearFramesetParts {
                frame,
                bottom_bracket: bb_spec,
                lower_cup,
                fork,
                rear_wheel: wheel,
                front_wheel: wheel,
                seatpost: post,
                saddle,
            })?;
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

/// Named fork dynamic A2C reference marker on the sag sensitivity chart.
#[derive(Clone, Debug)]
pub struct ForkMarker {
    pub label: String,
    pub dynamic_a2c: Mm,
}

/// Pure scene primitives for the fork-A2C / sag sensitivity ribbon chart.
#[derive(Clone, Debug)]
pub struct SagSensitivityScene {
    pub title: String,
    pub load_state: LoadState,
    pub brp_height: Mm,
    pub a2c_range: (Mm, Mm),
    pub target_angle_band: (BrpAngle, BrpAngle),
    pub curves: Vec<SagCurve>,
    pub fork_markers: Vec<ForkMarker>,
}

#[cfg(test)]
mod tests {
    use super::*;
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
            default_lower_cup: LowerCupSpec::new(LowerCupStandard::Ec44, Mm::from_const(12.0))
                .unwrap(),
            max_post_insertion: Some(Mm::from_const(290.0)),
            min_frame_insertion: Mm::ZERO,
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

    #[test]
    fn sag_curve_sweep_supports_eccentric_bb_and_validates_empty_samples() {
        let frame = test_frame();
        let cup = frame.chart().default_lower_cup;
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
}
