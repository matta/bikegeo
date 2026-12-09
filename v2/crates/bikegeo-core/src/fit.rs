#![expect(
    missing_docs,
    clippy::missing_errors_doc,
    reason = "not yet documented"
)]

use crate::error::BikeError;
use crate::geometry::{Heading, PlacedPoint, Point, Vector, World};
use crate::load_state::LoadState;
use crate::units::{BrpAngle, Deg, Mm};

/// Biomechanical BRP target around BB in frame-chart angle convention.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct BrpPosture {
    pub height: Mm,
    pub brp_angle: BrpAngle,
}

impl BrpPosture {
    pub fn new(height: Mm, brp_angle: BrpAngle) -> Result<Self, BikeError> {
        if height <= Mm::ZERO {
            return Err(BikeError::InvalidInput(format!(
                "BRP height must be positive, got {height}"
            )));
        }
        Ok(Self { height, brp_angle })
    }

    pub fn to_dynamic_point(self) -> PlacedPoint {
        let heading = Heading::<World>::new(self.brp_angle.to_ccw_heading());
        PlacedPoint::new(
            Point::origin() + Vector::along(heading, self.height),
            LoadState::Dynamic,
        )
    }

    /// Converts a dynamic BRP [`PlacedPoint`] into polar posture coordinates.
    ///
    /// # Errors
    ///
    /// Returns [`BikeError::LoadStateMismatch`] when `brp` is not dynamic, or
    /// [`BikeError::InvalidInput`] if `brp` coincides with the BB origin.
    pub fn from_point(brp: PlacedPoint) -> Result<Self, BikeError> {
        if brp.load_state() != LoadState::Dynamic {
            return Err(BikeError::LoadStateMismatch {
                expected: LoadState::Dynamic,
                actual: brp.load_state(),
            });
        }
        let origin = Point::<World>::origin();
        let point = brp.point();
        let height = origin.distance_to(point);
        if height <= Mm::ZERO {
            return Err(BikeError::InvalidInput(
                "BRP point cannot coincide with BB origin".into(),
            ));
        }
        let heading = origin.angle_to(point);
        Ok(Self {
            height,
            brp_angle: BrpAngle::from_ccw_heading(heading.deg()),
        })
    }
}

/// Explicit experiment choice for how `HandGrip` relates to `BRP`.
#[derive(Copy, Clone, Debug, PartialEq)]
pub enum HandRelation {
    /// Hands move rigidly with BRP (whole-fit comparison).
    CoupledToBrp { distance: Mm, elevation_angle: Deg },
    /// Hands stay pinned in dynamic [`World`] (saddle-only fixed-stem trial).
    FixedHands { grip: PlacedPoint },
}

/// Rider fit target: rear posture in biomechanical coordinates plus explicit hand relation.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct FitTarget {
    brp: BrpPosture,
    hands: HandRelation,
}

impl FitTarget {
    /// Constructs a fit target from a rear posture and hand relation.
    ///
    /// # Errors
    ///
    /// Returns [`BikeError::LoadStateMismatch`] if `hands` is [`HandRelation::FixedHands`]
    /// with a non-dynamic grip point.
    pub fn new(brp: BrpPosture, hands: HandRelation) -> Result<Self, BikeError> {
        if let HandRelation::FixedHands { grip } = hands
            && grip.load_state() != LoadState::Dynamic
        {
            return Err(BikeError::LoadStateMismatch {
                expected: LoadState::Dynamic,
                actual: grip.load_state(),
            });
        }
        Ok(Self { brp, hands })
    }

    pub const fn brp(self) -> BrpPosture {
        self.brp
    }

    pub const fn hands(self) -> HandRelation {
        self.hands
    }

    /// Constructs a whole-fit coupled target from dynamic BRP and grip [`PlacedPoint`]s.
    ///
    /// # Errors
    ///
    /// Returns [`BikeError::LoadStateMismatch`] if either point is not dynamic.
    pub fn coupled_from_points(brp: PlacedPoint, grip: PlacedPoint) -> Result<Self, BikeError> {
        if grip.load_state() != LoadState::Dynamic {
            return Err(BikeError::LoadStateMismatch {
                expected: LoadState::Dynamic,
                actual: grip.load_state(),
            });
        }
        let posture = BrpPosture::from_point(brp)?;
        let distance = brp.point().distance_to(grip.point());
        let elevation_angle = brp.point().angle_to(grip.point()).deg();
        Self::new(
            posture,
            HandRelation::CoupledToBrp {
                distance,
                elevation_angle,
            },
        )
    }

    /// Constructs a fixed-hands trial target from dynamic BRP and grip [`PlacedPoint`]s.
    ///
    /// # Errors
    ///
    /// Returns [`BikeError::LoadStateMismatch`] if either point is not dynamic.
    pub fn fixed_from_points(brp: PlacedPoint, grip: PlacedPoint) -> Result<Self, BikeError> {
        let posture = BrpPosture::from_point(brp)?;
        Self::new(posture, HandRelation::FixedHands { grip })
    }

    pub fn brp_point(self) -> PlacedPoint {
        self.brp.to_dynamic_point()
    }

    pub fn grip_point(self) -> PlacedPoint {
        match self.hands {
            HandRelation::CoupledToBrp {
                distance,
                elevation_angle,
            } => PlacedPoint::new(
                self.brp_point().point() + Vector::along(Heading::new(elevation_angle), distance),
                LoadState::Dynamic,
            ),
            HandRelation::FixedHands { grip } => grip,
        }
    }

    /// Shifts BRP angle (`+` steeper/forward, `-` slacker/rearward)
    /// while honoring `HandRelation` automatically.
    pub fn shift_brp_angle(self, delta: Deg) -> Self {
        Self {
            brp: BrpPosture {
                height: self.brp.height,
                brp_angle: self.brp.brp_angle.shift(delta),
            },
            hands: self.hands,
        }
    }

    pub fn shift_brp_height(self, delta: Mm) -> Result<Self, BikeError> {
        let height = self.brp.height.checked_add(delta)?;
        let brp = BrpPosture::new(height, self.brp.brp_angle)?;
        Ok(Self {
            brp,
            hands: self.hands,
        })
    }

    /// Replaces the hand relation while preserving the rear posture.
    ///
    /// # Errors
    ///
    /// Returns [`BikeError::LoadStateMismatch`] if `hands` is [`HandRelation::FixedHands`]
    /// with a non-dynamic grip point.
    pub fn with_hands(self, hands: HandRelation) -> Result<Self, BikeError> {
        Self::new(self.brp, hands)
    }
}

/// Elliptical HandGrip acceptance region centered on the target HandGrip.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct GripOval {
    pub semi_minor: Mm,
    pub semi_major: Mm,
    pub major_axis_heading: Heading<World>,
}

impl GripOval {
    /// Computes normalized elliptical distance from dynamic `center` to dynamic `placed`.
    ///
    /// # Errors
    ///
    /// Returns [`BikeError::LoadStateMismatch`] if either point is not dynamic.
    pub fn normalized_radius(
        self,
        center: PlacedPoint,
        placed: PlacedPoint,
    ) -> Result<f64, BikeError> {
        for point in [center, placed] {
            if point.load_state() != LoadState::Dynamic {
                return Err(BikeError::LoadStateMismatch {
                    expected: LoadState::Dynamic,
                    actual: point.load_state(),
                });
            }
        }
        let major_dir = Vector::along(self.major_axis_heading, Mm::from_const(1.0));
        let minor_dir = Vector::along(
            self.major_axis_heading.turn(Deg::from_const(-90.0)),
            Mm::from_const(1.0),
        );
        let d = placed.point() - center.point();
        let minor = d.dot(minor_dir) / self.semi_minor.value();
        let major = d.dot(major_dir) / self.semi_major.value();
        Ok(minor.hypot(major))
    }
}

/// Outcome of fitting a build to a `FitTarget`.
#[derive(Clone, Debug, PartialEq)]
pub enum FitOutcome {
    Reachable {
        insertion: Mm,
        rail_offset: Mm,
        spacers: Mm,
        stem_length: Mm,
        stem_angle: Deg,
        grip_oval_r: f64,
    },
    BrpHeightOutOfRange {
        miss: Mm,
    },
    RailLimit {
        /// Signed BRP-angle miss (`target_brp_angle - nearest_brp_angle`):
        /// positive when target is steeper than the steepest reachable angle,
        /// negative when target is slacker than the slackest reachable angle.
        angle_miss: Deg,
        clamped_insertion: Mm,
        clamped_rail_offset: Mm,
    },
    HandsOutOfRange {
        best_grip_oval_r: f64,
        insertion: Mm,
        rail_offset: Mm,
    },
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn posture_and_fit_target_reject_static_points() {
        let brp_pt = Point::new(Mm::from_const(-220.0), Mm::from_const(720.0));
        let grip_pt = Point::new(Mm::from_const(450.0), Mm::from_const(740.0));
        let static_brp = PlacedPoint::new(brp_pt, LoadState::Static);
        let static_grip = PlacedPoint::new(grip_pt, LoadState::Static);
        let dyn_brp = PlacedPoint::new(brp_pt, LoadState::Dynamic);
        let dyn_grip = PlacedPoint::new(grip_pt, LoadState::Dynamic);

        let mismatch = BikeError::LoadStateMismatch {
            expected: LoadState::Dynamic,
            actual: LoadState::Static,
        };
        assert_eq!(BrpPosture::from_point(static_brp).unwrap_err(), mismatch);
        assert_eq!(
            FitTarget::coupled_from_points(static_brp, dyn_grip).unwrap_err(),
            mismatch
        );
        assert_eq!(
            FitTarget::coupled_from_points(dyn_brp, static_grip).unwrap_err(),
            mismatch
        );
        assert_eq!(
            FitTarget::fixed_from_points(static_brp, dyn_grip).unwrap_err(),
            mismatch
        );
        assert_eq!(
            FitTarget::fixed_from_points(dyn_brp, static_grip).unwrap_err(),
            mismatch
        );

        let coupled = FitTarget::coupled_from_points(dyn_brp, dyn_grip).unwrap();
        assert!(FitTarget::fixed_from_points(dyn_brp, dyn_grip).is_ok());

        let posture = BrpPosture::from_point(dyn_brp).unwrap();
        assert_eq!(
            FitTarget::new(posture, HandRelation::FixedHands { grip: static_grip }).unwrap_err(),
            mismatch
        );
        assert_eq!(
            coupled
                .with_hands(HandRelation::FixedHands { grip: static_grip })
                .unwrap_err(),
            mismatch
        );
        assert!(FitTarget::new(posture, HandRelation::FixedHands { grip: dyn_grip }).is_ok());

        let oval = GripOval {
            semi_minor: Mm::from_const(10.0),
            semi_major: Mm::from_const(20.0),
            major_axis_heading: Heading::new(Deg::ZERO),
        };
        assert_eq!(
            oval.normalized_radius(static_grip, dyn_grip).unwrap_err(),
            mismatch
        );
        assert_eq!(
            oval.normalized_radius(dyn_grip, static_grip).unwrap_err(),
            mismatch
        );
        assert_eq!(oval.normalized_radius(dyn_grip, dyn_grip).unwrap(), 0.0);
    }
}
