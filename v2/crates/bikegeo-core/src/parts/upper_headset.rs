//! Upper headset: seated on top of the head tube, spacing the stem above it
//! along the steering axis.
//!
//! `PartLocal` origin is where the upper headset meets the head tube's top
//! face, on the steering axis, with `+Y` up the steering axis and `+X` forward,
//! square to it. Its top seat sits `stack` above the origin. Both features head
//! up the steering axis, matching the frame's head tube top and the stem's
//! steerer clamp.

use crate::error::BikeError;
use crate::features::{Feature, FeatureKind, FeatureName, Features};
use crate::geometry::{Heading, PartLocal, Point, Pose};
use crate::provenance::Sourced;
use crate::units::{Deg, Mm};

/// An upper headset's stack above the head tube and maximum allowed spacer stack.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct UpperHeadsetSpec {
    stack: Sourced<Mm>,
    max_spacers: Sourced<Mm>,
}

impl UpperHeadsetSpec {
    pub fn new(stack: Sourced<Mm>, max_spacers: Sourced<Mm>) -> Result<Self, BikeError> {
        if stack.value < Mm::ZERO {
            return Err(BikeError::InvalidInput(format!(
                "upper headset stack must be non-negative, got {}",
                stack.value
            )));
        }
        if max_spacers.value < Mm::ZERO {
            return Err(BikeError::InvalidInput(format!(
                "max spacers must be non-negative, got {}",
                max_spacers.value
            )));
        }
        Ok(Self { stack, max_spacers })
    }

    pub const fn stack(&self) -> Sourced<Mm> {
        self.stack
    }

    pub const fn max_spacers(&self) -> Sourced<Mm> {
        self.max_spacers
    }
}

/// The upper headset's seat on the head tube and its top spacer seat.
pub fn features(spec: &UpperHeadsetSpec) -> Features {
    let up_axis = Heading::new(Deg::from_const(90.0));
    Features::new(vec![
        Feature {
            name: FeatureName::UpperHeadsetHeadTubeSeat,
            pose: Pose::<PartLocal>::new(Point::origin(), up_axis),
            kind: FeatureKind::UpperHeadsetCup,
        },
        Feature {
            name: FeatureName::UpperHeadsetTop,
            pose: Pose::<PartLocal>::new(Point::new(Mm::ZERO, spec.stack.value), up_axis),
            kind: FeatureKind::SpacerStack {
                max_spacers: spec.max_spacers.value,
            },
        },
    ])
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn rejects_negative_stack_or_max_spacers() {
        assert!(matches!(
            UpperHeadsetSpec::new(
                Sourced::assumed(Mm::from_const(-1.0)),
                Sourced::assumed(Mm::from_const(40.0)),
            ),
            Err(BikeError::InvalidInput(_))
        ));
        assert!(matches!(
            UpperHeadsetSpec::new(
                Sourced::assumed(Mm::from_const(6.0)),
                Sourced::assumed(Mm::from_const(-1.0)),
            ),
            Err(BikeError::InvalidInput(_))
        ));
    }

    #[test]
    fn zero_stack_and_zero_spacers_are_allowed() {
        let spec = UpperHeadsetSpec::new(Sourced::assumed(Mm::ZERO), Sourced::assumed(Mm::ZERO))
            .expect("zero stack and spacers are valid");
        let f = features(&spec);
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
        let spec = UpperHeadsetSpec::new(
            Sourced::assumed(Mm::from_const(6.0)),
            Sourced::assumed(Mm::from_const(40.0)),
        )
        .expect("spec is valid");
        let f = features(&spec);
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
}
