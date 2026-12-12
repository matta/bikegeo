//! Upper headset: seated on top of the head tube, spacing the stem above it
//! along the steering axis.
//!
//! `PartLocal` origin is where the upper headset meets the head tube's top
//! face, on the steering axis, with `+Y` up the steering axis and `+X` forward,
//! square to it. Its top seat sits `stack` above the origin. Both features head
//! up the steering axis, matching the frame's head tube top and the stem's
//! steerer clamp.

#![expect(
    missing_docs,
    clippy::missing_errors_doc,
    reason = "not yet documented"
)]

use crate::error::BikeError;
use crate::features::{Feature, FeatureKind, FeatureName, Features};
use crate::geometry::{Heading, PartLocal, Point, Pose};
use crate::sketch::{PartSketch, Shape, StyleRole};
use crate::units::{Deg, Mm};

/// An upper headset's physical stack above the head tube.
///
/// Maximum spacer stack is intentionally excluded from this Layer-1 spec and
/// supplied as an explicit assembly/fit parameter to [`features`], keeping the
/// part record free of rider or scenario budgets.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct UpperHeadsetSpec {
    stack: Mm,
}

impl UpperHeadsetSpec {
    pub fn new(stack: Mm) -> Result<Self, BikeError> {
        if stack < Mm::ZERO {
            return Err(BikeError::InvalidInput(format!(
                "upper headset stack must be non-negative, got {}",
                stack
            )));
        }
        Ok(Self { stack })
    }

    pub const fn stack(&self) -> Mm {
        self.stack
    }
}

/// Canonical `(UpperHeadsetHeadTubeSeat, UpperHeadsetTop)` poses in `PartLocal`,
/// validating `max_spacers` identically to [`features`].
pub(crate) fn feature_poses(
    spec: &UpperHeadsetSpec,
    max_spacers: Mm,
) -> Result<(Pose<PartLocal>, Pose<PartLocal>), BikeError> {
    if max_spacers < Mm::ZERO {
        return Err(BikeError::InvalidInput(format!(
            "max spacers must be non-negative, got {max_spacers}"
        )));
    }
    let up_axis = Heading::new(Deg::from_const(90.0));
    Ok((
        Pose::<PartLocal>::new(Point::origin(), up_axis),
        Pose::<PartLocal>::new(Point::new(Mm::ZERO, spec.stack), up_axis),
    ))
}

/// The upper headset's seat on the head tube and its top spacer seat allowing
/// up to `max_spacers`.
///
/// # Errors
///
/// Rejects negative `max_spacers`.
pub fn features(spec: &UpperHeadsetSpec, max_spacers: Mm) -> Result<Features, BikeError> {
    let (seat_pose, top_pose) = feature_poses(spec, max_spacers)?;
    Ok(Features::new(vec![
        Feature {
            name: FeatureName::UpperHeadsetHeadTubeSeat,
            pose: seat_pose,
            kind: FeatureKind::UpperHeadsetCup,
        },
        Feature {
            name: FeatureName::UpperHeadsetTop,
            pose: top_pose,
            kind: FeatureKind::SpacerStack { max_spacers },
        },
    ]))
}

/// Side-view outline of the upper headset cup in `PartLocal` (`+Y` up steering axis).
pub fn sketch(spec: &UpperHeadsetSpec) -> PartSketch {
    let half_width = Mm::from_const(22.0);
    let cup_height = if spec.stack > Mm::ZERO {
        spec.stack
    } else {
        Mm::from_const(2.0)
    };
    PartSketch::new(vec![
        Shape::Polygon {
            points: vec![
                Point::new(-half_width, Mm::ZERO),
                Point::new(half_width, Mm::ZERO),
                Point::new(half_width, cup_height),
                Point::new(-half_width, cup_height),
            ],
            role: StyleRole::PrimaryOutline,
        },
        Shape::Segment {
            start: Point::origin(),
            end: Point::new(Mm::ZERO, spec.stack),
            role: StyleRole::Reference,
        },
    ])
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn rejects_negative_stack_or_max_spacers() {
        assert!(matches!(
            UpperHeadsetSpec::new(Mm::from_const(-1.0)),
            Err(BikeError::InvalidInput(_))
        ));
        let spec = UpperHeadsetSpec::new(Mm::from_const(6.0)).unwrap();
        assert!(matches!(
            features(&spec, Mm::from_const(-1.0)),
            Err(BikeError::InvalidInput(msg)) if msg.contains("max spacers")
        ));
    }

    #[test]
    fn zero_stack_and_zero_spacers_are_allowed() {
        let spec = UpperHeadsetSpec::new(Mm::ZERO).expect("zero stack is valid");
        let f = features(&spec, Mm::ZERO).expect("zero spacers are valid");
        assert_eq!(
            f.get(FeatureName::UpperHeadsetTop).pose.origin(),
            Point::origin()
        );
        assert_eq!(
            f.get(FeatureName::UpperHeadsetTop).kind,
            FeatureKind::SpacerStack {
                max_spacers: Mm::ZERO
            }
        );
    }

    #[test]
    fn top_seat_sits_stack_above_head_tube_seat_heading_up_steerer() {
        let spec = UpperHeadsetSpec::new(Mm::from_const(6.0)).expect("spec is valid");
        let f = features(&spec, Mm::from_const(40.0)).expect("max spacers are valid");
        let bottom = f.get(FeatureName::UpperHeadsetHeadTubeSeat);
        let top = f.get(FeatureName::UpperHeadsetTop);
        assert_eq!(bottom.pose.origin(), Point::origin());
        assert_eq!(bottom.pose.heading().deg(), Deg::from_const(90.0));
        assert_eq!(top.pose.origin(), Point::new(Mm::ZERO, Mm::from_const(6.0)));
        assert_eq!(top.pose.heading().deg(), Deg::from_const(90.0));
        assert_eq!(
            top.kind,
            FeatureKind::SpacerStack {
                max_spacers: Mm::from_const(40.0)
            }
        );
    }

    #[test]
    fn sketch_spans_upper_stack() {
        let spec = UpperHeadsetSpec::new(Mm::from_const(6.0)).unwrap();
        let sk = sketch(&spec);
        assert!(sk.shapes().iter().any(|s| matches!(
            s,
            Shape::Segment { start, end, .. }
                if *start == Point::origin() && *end == Point::new(Mm::ZERO, Mm::from_const(6.0))
        )));
    }
}
