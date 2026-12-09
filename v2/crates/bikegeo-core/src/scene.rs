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
use crate::parts::{
    BottomBracketSpec, ForkSpec, FrameSpec, LowerCupSpec, SaddleSpec, SeatpostSpec, Steerer,
    WheelSpec,
};
use crate::reach::{BrpArcReach, BrpParallelogram, GripOval};
use crate::units::{BrpAngle, Deg, Mm};

/// Line segment connecting two frame/fork landmarks in [`World`].
pub type TubeSegment = (Point<World>, Point<World>);

/// One frame/fork option in a BB-anchored fit-envelope overlay.
#[derive(Clone, Debug)]
pub struct FrameOverlay {
    pub label: String,
    pub color_index: usize,
    pub brp_corners: [Point<World>; 4],
    pub brp_arc: BrpArcReach,
    pub stem_segments: Vec<(Point<World>, Point<World>)>,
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
    pub load_state_label: &'static str,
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
        bottom_bracket: BottomBracketSpec,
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
        let wheel = WheelSpec::new(wheel_radius)?;
        let mut samples = Vec::with_capacity(a2c_samples.len());
        for &a2c in a2c_samples {
            let fork = ForkSpec::rigid(a2c, rake, steerer)?;
            let assembled = assemble_rear_frameset(&RearFramesetParts {
                frame,
                bottom_bracket,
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
                None,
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
    pub brp_height: Mm,
    pub a2c_range: (Mm, Mm),
    pub target_angle_band: (BrpAngle, BrpAngle),
    pub curves: Vec<SagCurve>,
    pub fork_markers: Vec<ForkMarker>,
}
