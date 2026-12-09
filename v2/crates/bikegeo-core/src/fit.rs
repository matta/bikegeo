#![expect(
    missing_docs,
    clippy::missing_errors_doc,
    reason = "not yet documented"
)]

use crate::error::BikeError;
use crate::geometry::{Heading, Point, Vector, World};
use crate::load_state::LoadState;
use crate::measurement::Measurement;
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

    pub fn to_dynamic_point(self) -> Point<World> {
        let heading = Heading::<World>::new(self.brp_angle.to_ccw_heading());
        Point::origin() + Vector::along(heading, self.height)
    }

    /// Converts a dynamic BRP [`Measurement`] into polar posture coordinates.
    ///
    /// # Errors
    ///
    /// Returns [`BikeError::LoadStateMismatch`] when `brp` is not dynamic, or
    /// [`BikeError::InvalidInput`] if `brp` coincides with the BB origin.
    pub fn from_measurement(brp: &Measurement) -> Result<Self, BikeError> {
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
    FixedHands { grip: Point<World> },
}

/// Rider fit target: rear posture in biomechanical coordinates plus explicit hand relation.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct FitTarget {
    pub brp: BrpPosture,
    pub hands: HandRelation,
}

impl FitTarget {
    /// Constructs a whole-fit coupled target from dynamic BRP and grip [`Measurement`]s.
    ///
    /// # Errors
    ///
    /// Returns [`BikeError::LoadStateMismatch`] if either measurement is not dynamic.
    pub fn coupled_from_measurements(
        brp_m: &Measurement,
        grip_m: &Measurement,
    ) -> Result<Self, BikeError> {
        if grip_m.load_state() != LoadState::Dynamic {
            return Err(BikeError::LoadStateMismatch {
                expected: LoadState::Dynamic,
                actual: grip_m.load_state(),
            });
        }
        let brp = BrpPosture::from_measurement(brp_m)?;
        let distance = brp_m.point().distance_to(grip_m.point());
        let elevation_angle = brp_m.point().angle_to(grip_m.point()).deg();
        Ok(Self {
            brp,
            hands: HandRelation::CoupledToBrp {
                distance,
                elevation_angle,
            },
        })
    }

    /// Constructs a fixed-hands trial target from dynamic BRP and grip [`Measurement`]s.
    ///
    /// # Errors
    ///
    /// Returns [`BikeError::LoadStateMismatch`] if either measurement is not dynamic.
    pub fn fixed_from_measurements(
        brp_m: &Measurement,
        grip_m: &Measurement,
    ) -> Result<Self, BikeError> {
        if grip_m.load_state() != LoadState::Dynamic {
            return Err(BikeError::LoadStateMismatch {
                expected: LoadState::Dynamic,
                actual: grip_m.load_state(),
            });
        }
        let brp = BrpPosture::from_measurement(brp_m)?;
        Ok(Self {
            brp,
            hands: HandRelation::FixedHands {
                grip: grip_m.point(),
            },
        })
    }

    pub fn brp_point(self) -> Point<World> {
        self.brp.to_dynamic_point()
    }

    pub fn grip_point(self) -> Point<World> {
        match self.hands {
            HandRelation::CoupledToBrp {
                distance,
                elevation_angle,
            } => self.brp_point() + Vector::along(Heading::new(elevation_angle), distance),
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

    pub const fn with_hands(self, hands: HandRelation) -> Self {
        Self {
            brp: self.brp,
            hands,
        }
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
    pub fn normalized_radius(self, center: Point<World>, placed: Point<World>) -> f64 {
        let major_dir = Vector::along(self.major_axis_heading, Mm::from_const(1.0));
        let minor_dir = Vector::along(
            self.major_axis_heading.turn(Deg::from_const(-90.0)),
            Mm::from_const(1.0),
        );
        let d = placed - center;
        let minor = d.dot(minor_dir) / self.semi_minor.value();
        let major = d.dot(major_dir) / self.semi_major.value();
        minor.hypot(major)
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
    fn posture_and_fit_target_reject_static_measurements() {
        let brp_pt = Point::new(Mm::from_const(-220.0), Mm::from_const(720.0));
        let grip_pt = Point::new(Mm::from_const(450.0), Mm::from_const(740.0));
        let static_brp = Measurement::new("saddle", brp_pt, LoadState::Static).unwrap();
        let static_grip = Measurement::new("frame", grip_pt, LoadState::Static).unwrap();
        let dyn_brp = Measurement::new("saddle", brp_pt, LoadState::Dynamic).unwrap();
        let dyn_grip = Measurement::new("handlebar", grip_pt, LoadState::Dynamic).unwrap();

        let mismatch = BikeError::LoadStateMismatch {
            expected: LoadState::Dynamic,
            actual: LoadState::Static,
        };
        assert_eq!(
            BrpPosture::from_measurement(&static_brp).unwrap_err(),
            mismatch
        );
        assert_eq!(
            FitTarget::coupled_from_measurements(&static_brp, &dyn_grip).unwrap_err(),
            mismatch
        );
        assert_eq!(
            FitTarget::coupled_from_measurements(&dyn_brp, &static_grip).unwrap_err(),
            mismatch
        );
        assert_eq!(
            FitTarget::fixed_from_measurements(&static_brp, &dyn_grip).unwrap_err(),
            mismatch
        );
        assert_eq!(
            FitTarget::fixed_from_measurements(&dyn_brp, &static_grip).unwrap_err(),
            mismatch
        );

        assert!(FitTarget::coupled_from_measurements(&dyn_brp, &dyn_grip).is_ok());
        assert!(FitTarget::fixed_from_measurements(&dyn_brp, &dyn_grip).is_ok());
    }
}
