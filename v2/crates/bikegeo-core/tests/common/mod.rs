//! Test-only part builders whose values are all assumed.
use bikegeo_core::parts::{
    Frame, FrameChart, FrameSpec, LowerBore, LowerCupSpec, LowerCupStandard, ReachDimension,
    Saddle, SaddleMeasurements, SaddleSpec, SeatTubeDimension,
};
use bikegeo_core::provenance::Sourced;
use bikegeo_core::units::{Deg, Mm};

/// A frame chart with the given reach, stack, and angles; the rest are fixed
/// test values that a test may override field by field.
pub fn assumed_chart(reach: f64, stack: f64, hta: f64, sta: f64) -> FrameChart {
    let mm = |v| Sourced::assumed(Mm::try_new(v).unwrap());
    let deg = |v| Sourced::assumed(Deg::try_new(v).unwrap());
    FrameChart {
        reach: ReachDimension::Reach(mm(reach)),
        stack: mm(stack),
        head_tube_angle: deg(hta),
        seat_tube_angle: deg(sta),
        head_tube_length: mm(120.0),
        seat_tube: SeatTubeDimension::Length(mm(490.0)),
        bb_drop: mm(70.0),
        chainstay: mm(445.0),
        lower_bore: LowerBore::Pressed44,
        default_lower_cup: LowerCupSpec::new(LowerCupStandard::Ec44, mm(12.0)).unwrap(),
        max_post_insertion: Some(mm(290.0)),
        min_frame_insertion: mm(0.0),
    }
}

pub fn frame(chart: FrameChart) -> Frame {
    Frame::from_spec(FrameSpec::new(chart).unwrap())
}

/// The SQlab 610's catalog measurements.
pub fn sqlab_saddle() -> Saddle {
    let mm = |v| Sourced::assumed(Mm::try_new(v).unwrap());
    Saddle::from_spec(
        SaddleSpec::new(SaddleMeasurements {
            rail_center_to_brp: mm(20.0),
            rail_center_to_sit_bones: mm(-47.0),
            rail_to_brp_height: mm(37.25),
            sit_bones_elevation: mm(12.75),
            rail_length: mm(60.0),
            nose_x: mm(148.0),
            tail_x: mm(-127.0),
            level_rail_pitch: Sourced::assumed(Deg::from_const(5.0)),
        })
        .unwrap(),
    )
}
