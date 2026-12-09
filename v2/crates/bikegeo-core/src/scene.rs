#![expect(
    missing_docs,
    clippy::missing_errors_doc,
    reason = "not yet documented"
)]

use crate::bike::Frameset;
use crate::error::BikeError;
use crate::fit::GripOval;
use crate::geometry::{DynamicWorld, Point};
use crate::parts::{Fork, Frame, LowerCup, Saddle, Seatpost, Steerer};
use crate::reach::{BrpArcReach, BrpParallelogram};
use crate::units::{BrpAngle, Deg, Mm};

/// One frame/fork option in a BB-anchored fit-envelope overlay.
#[derive(Clone, Debug)]
pub struct FrameOverlay {
    pub label: String,
    pub color_index: usize,
    pub brp_corners: [Point<DynamicWorld>; 4],
    pub brp_arc: BrpArcReach,
    pub stem_segments: Vec<(Point<DynamicWorld>, Point<DynamicWorld>)>,
    pub anchor_tubes: Option<Vec<(Point<DynamicWorld>, Point<DynamicWorld>)>>,
}

impl FrameOverlay {
    /// Extracts structural frame+fork tube segments in `DynamicWorld` for reference silhouettes.
    pub fn tubes_from_frameset(
        frameset: &Frameset,
    ) -> Vec<(Point<DynamicWorld>, Point<DynamicWorld>)> {
        let p = frameset.place_dynamic();
        vec![
            (p.rear_axle.origin(), p.bb.origin()),
            (p.bb.origin(), p.seat_tube_top.origin()),
            (p.rear_axle.origin(), p.seat_tube_top.origin()),
            (p.head_tube_top.origin(), p.head_tube_bottom.origin()),
            (p.lower_cup_bottom.origin(), p.front_axle.origin()),
        ]
    }
}

/// Ridden trial landmark plotted on the BRP fit-envelope overlay.
#[derive(Clone, Debug)]
pub struct LandmarkMarker {
    pub label: String,
    pub point: Point<DynamicWorld>,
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
    pub uncertainty_center: Point<DynamicWorld>,
    pub sigma_brp_x: Mm,
    pub sigma_brp_y: Mm,
    pub target_grip: Point<DynamicWorld>,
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
        frame: Frame,
        lower_cup: LowerCup,
        upper_stack: Mm,
        max_spacers: Mm,
        rake: Mm,
        steerer: Steerer,
        wheel_radius: Mm,
        post: Seatpost,
        saddle: Saddle,
        dynamic_rail_pitch: Deg,
        brp_height: Mm,
        a2c_samples: &[Mm],
    ) -> Result<Self, BikeError> {
        let mut samples = Vec::with_capacity(a2c_samples.len());
        for &a2c in a2c_samples {
            let fork = Fork::rigid(a2c, rake, steerer)?;
            let fs = Frameset::mate(
                frame,
                lower_cup,
                upper_stack,
                max_spacers,
                fork,
                wheel_radius,
            )?;
            let para = BrpParallelogram::new(&fs, post, saddle, dynamic_rail_pitch)?;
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
