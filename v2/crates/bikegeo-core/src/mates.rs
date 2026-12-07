//! Audited mechanical mates bridging parts, forward placement, and reach geometry.

use crate::error::BikeError;
use crate::geometry::{
    DynamicWorld, FrameLocal, Heading, Point, Pose, Transform, WorldSpace,
};
use crate::units::{Deg, LoadState, Mm};

/// Physical direction a 1-DoF slide moves relative to its mating feature.
#[derive(Copy, Clone, Debug, PartialEq, Eq)]
pub enum SlideDirection {
    /// Slides down into a tube (opposite the tube's outward `+X` axis).
    DownIntoTube,
    /// Slides up along a tube (with the tube's outward `+X` axis).
    UpAlongTube,
    /// Slides rearward along saddle rails (opposite forward `+X`).
    RearwardAlongRail,
}

impl SlideDirection {
    const fn sign(self) -> f64 {
        match self {
            Self::UpAlongTube => 1.0,
            Self::DownIntoTube | Self::RearwardAlongRail => -1.0,
        }
    }
}

/// Validated 1-DoF bounded slide mate shared by placement bounds and exact reach axes.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct BoundedSlide {
    field: &'static str,
    min: Mm,
    max: Mm,
    direction: SlideDirection,
}

impl BoundedSlide {
    pub fn new(
        field: &'static str,
        min: Mm,
        max: Mm,
        direction: SlideDirection,
    ) -> Result<Self, BikeError> {
        if !min.is_finite() || !max.is_finite() {
            return Err(BikeError::InvalidInput(format!(
                "{field} slide bounds must be finite"
            )));
        }
        if min.0 > max.0 {
            return Err(BikeError::InvalidInput(format!(
                "{field} has empty slide range [{min}, {max}]"
            )));
        }
        Ok(Self {
            field,
            min,
            max,
            direction,
        })
    }

    pub const fn min(self) -> Mm {
        self.min
    }

    pub const fn max(self) -> Mm {
        self.max
    }

    pub const fn range(self) -> (Mm, Mm) {
        (self.min, self.max)
    }

    pub const fn direction(self) -> SlideDirection {
        self.direction
    }

    pub fn check(self, value: Mm) -> Result<Mm, BikeError> {
        if !value.is_finite() || value.0 < self.min.0 || value.0 > self.max.0 {
            return Err(BikeError::OutOfBounds {
                field: self.field,
                value: value.0,
                min: self.min.0,
                max: self.max.0,
            });
        }
        Ok(value)
    }

    pub fn transform<From, To>(self, value: Mm) -> Result<Transform<From, To>, BikeError> {
        let checked = self.check(value)?;
        let offset = Mm(self.direction.sign() * checked.0);
        Ok(Transform::from_origin_pose(Pose::new(
            Point::new(offset, Mm::ZERO),
            Heading::new(Deg::ZERO),
        )))
    }

    /// Returns the world heading along which increasing `value` translates downstream points.
    pub fn heading_in<From, W>(self, upstream: Transform<From, W>) -> Heading<W> {
        let axis = upstream.heading_in_dst();
        if self.direction.sign() >= 0.0 {
            axis
        } else {
            axis.turn(Deg(180.0))
        }
    }
}

/// Load-state deflection on a rigid part (fork/seatpost sag or pivoting suspension stem).
#[derive(Copy, Clone, Debug, PartialEq)]
pub enum LoadDeflection {
    Rigid,
    Translate {
        static_xy: (Mm, Mm),
        dynamic_xy: (Mm, Mm),
    },
    Pivot {
        pivot_from_bore: Mm,
        static_angle: Deg,
        dynamic_angle: Deg,
    },
}

impl LoadDeflection {
    pub fn transform<From, To>(self, state: LoadState) -> Transform<From, To> {
        match self {
            Self::Rigid => Transform::from_origin_pose(Pose::at_origin()),
            Self::Translate {
                static_xy,
                dynamic_xy,
            } => {
                let (x, y) = match state {
                    LoadState::Static => static_xy,
                    LoadState::Dynamic => dynamic_xy,
                };
                Transform::from_origin_pose(Pose::new(Point::new(x, y), Heading::new(Deg::ZERO)))
            }
            Self::Pivot {
                pivot_from_bore,
                static_angle,
                dynamic_angle,
            } => {
                let angle = match state {
                    LoadState::Static => static_angle,
                    LoadState::Dynamic => dynamic_angle,
                };
                Transform::from_origin_pose(
                    Pose::at_origin()
                        .advance(Mm(-pivot_from_bore.0))
                        .turn(angle)
                        .advance(pivot_from_bore),
                )
            }
        }
    }
}

/// Revolute clamp bolted once so the downstream feature meets `target_in_dynamic`,
/// then moves rigidly with the upstream part between `DynamicWorld` and `StaticWorld`.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct DynamicAngleClamp {
    target_in_dynamic: Heading<DynamicWorld>,
    locked_turn: Deg,
}

impl DynamicAngleClamp {
    pub fn solve<From>(
        upstream_in_dynamic: Transform<From, DynamicWorld>,
        target_in_dynamic: Heading<DynamicWorld>,
    ) -> Result<Self, BikeError> {
        if !target_in_dynamic.deg().is_finite() {
            return Err(BikeError::InvalidInput(
                "dynamic clamp target heading must be finite".into(),
            ));
        }
        let locked_turn = target_in_dynamic.deg() - upstream_in_dynamic.heading_in_dst().deg();
        Ok(Self {
            target_in_dynamic,
            locked_turn,
        })
    }

    pub const fn target_in_dynamic(self) -> Heading<DynamicWorld> {
        self.target_in_dynamic
    }

    pub const fn locked_turn(self) -> Deg {
        self.locked_turn
    }

    pub fn transform<From, To>(self) -> Transform<From, To> {
        Transform::from_origin_pose(Pose::at_origin().turn(self.locked_turn))
    }
}

/// Closed-loop ground mate: levels `rear_axle -> front_axle` horizontally around BB `(0, 0)`
/// and places both tire contact patches plumb down by `wheel_radius`.
pub fn level_axles<W: WorldSpace>(
    rear_axle_in_frame: Point<FrameLocal>,
    front_axle_in_frame: Point<FrameLocal>,
    wheel_radius: Mm,
) -> (Transform<FrameLocal, W>, Pose<W>, Pose<W>) {
    let pitch = Deg(0.0) - rear_axle_in_frame.angle_to(front_axle_in_frame).deg();
    let frame_to_world: Transform<FrameLocal, W> =
        Transform::from_origin_pose(Pose::new(Point::origin(), Heading::new(pitch)));
    let rear_axle = frame_to_world.apply_point(rear_axle_in_frame);
    let front_axle = frame_to_world.apply_point(front_axle_in_frame);
    let plumb_down = Heading::<W>::new(Deg(-90.0));
    let rear_tire_contact = rear_axle.face(plumb_down).advance(wheel_radius);
    let front_tire_contact = front_axle.face(plumb_down).advance(wheel_radius);
    (frame_to_world, rear_tire_contact, front_tire_contact)
}
