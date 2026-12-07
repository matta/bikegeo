use crate::error::BikeError;
use crate::geometry::{DynamicWorld, Heading, Point, Vector};
use crate::units::{BrpAngle, Deg, Mm};

/// Biomechanical BRP target around BB in frame-chart angle convention.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct BrpPosture {
    pub height: Mm,
    pub brp_angle: BrpAngle,
}

impl BrpPosture {
    pub fn new(height: Mm, brp_angle: BrpAngle) -> Result<Self, BikeError> {
        if !height.is_finite() || height.0 <= 0.0 {
            return Err(BikeError::InvalidInput(format!(
                "BRP height must be positive, got {height}"
            )));
        }
        if !brp_angle.is_finite() {
            return Err(BikeError::InvalidInput(format!(
                "BRP angle must be finite, got {brp_angle}"
            )));
        }
        Ok(Self { height, brp_angle })
    }

    pub fn to_dynamic_point(self) -> Point<DynamicWorld> {
        let heading = Heading::<DynamicWorld>::new(self.brp_angle.to_ccw_heading());
        Point::origin() + Vector::along(heading, self.height)
    }

    pub fn from_dynamic_point(point: Point<DynamicWorld>) -> Result<Self, BikeError> {
        if !point.is_finite() {
            return Err(BikeError::InvalidInput(
                "BRP point must be finite".into(),
            ));
        }
        let origin = Point::<DynamicWorld>::origin();
        let height = origin.distance_to(point);
        if height.0 <= 0.0 {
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
    /// Hands stay pinned in `DynamicWorld` (saddle-only fixed-stem trial).
    FixedHands { grip: Point<DynamicWorld> },
}

/// Rider fit target: rear posture in biomechanical coordinates plus explicit hand relation.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct FitTarget {
    pub brp: BrpPosture,
    pub hands: HandRelation,
}

impl FitTarget {
    pub fn coupled_from_points(
        brp_pt: Point<DynamicWorld>,
        grip_pt: Point<DynamicWorld>,
    ) -> Result<Self, BikeError> {
        let brp = BrpPosture::from_dynamic_point(brp_pt)?;
        if !grip_pt.is_finite() {
            return Err(BikeError::InvalidInput(
                "HandGrip point must be finite".into(),
            ));
        }
        let distance = brp_pt.distance_to(grip_pt);
        let elevation_angle = brp_pt.angle_to(grip_pt).deg();
        Ok(Self {
            brp,
            hands: HandRelation::CoupledToBrp {
                distance,
                elevation_angle,
            },
        })
    }

    pub fn fixed_from_points(
        brp_pt: Point<DynamicWorld>,
        grip_pt: Point<DynamicWorld>,
    ) -> Result<Self, BikeError> {
        let brp = BrpPosture::from_dynamic_point(brp_pt)?;
        if !grip_pt.is_finite() {
            return Err(BikeError::InvalidInput(
                "HandGrip point must be finite".into(),
            ));
        }
        Ok(Self {
            brp,
            hands: HandRelation::FixedHands { grip: grip_pt },
        })
    }

    pub fn brp_point(self) -> Point<DynamicWorld> {
        self.brp.to_dynamic_point()
    }

    pub fn grip_point(self) -> Point<DynamicWorld> {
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
        let brp = BrpPosture::new(self.brp.height + delta, self.brp.brp_angle)?;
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
    pub major_axis_heading: Heading<DynamicWorld>,
}

impl GripOval {
    pub fn normalized_radius(self, center: Point<DynamicWorld>, placed: Point<DynamicWorld>) -> f64 {
        let major_dir = Vector::along(self.major_axis_heading, Mm(1.0));
        let minor_dir = Vector::along(self.major_axis_heading.turn(Deg(-90.0)), Mm(1.0));
        let d = placed - center;
        let minor = d.dot(minor_dir) / self.semi_minor.0;
        let major = d.dot(major_dir) / self.semi_major.0;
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
