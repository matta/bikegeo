//! Audited, coordinate-typed mechanical mates bridging parts, placement, and reach.

use std::marker::PhantomData;

use crate::error::BikeError;
use crate::geometry::{
    DynamicWorld, FrameLocal, Heading, Point, Pose, Rotation, Transform, Vector, WorldSpace,
};
use crate::units::{Deg, LoadState, Mm};

/// Validated rigid transform mate fixing `<From, To>` coordinate spaces at construction.
#[derive(Debug)]
pub struct RigidMate<From, To> {
    transform: Transform<From, To>,
}

impl<From, To> Copy for RigidMate<From, To> {}
impl<From, To> Clone for RigidMate<From, To> {
    #[inline]
    fn clone(&self) -> Self {
        *self
    }
}
impl<From, To> PartialEq for RigidMate<From, To> {
    #[inline]
    fn eq(&self, other: &Self) -> bool {
        self.transform == other.transform
    }
}

impl<From, To> RigidMate<From, To> {
    pub fn from_origin_pose(pose_in_dst: Pose<To>) -> Self {
        Self {
            transform: Transform::from_origin_pose(pose_in_dst),
        }
    }

    pub fn advance_along_x(offset: Mm) -> Self {
        Self::from_origin_pose(Pose::at_origin().advance(offset))
    }

    pub const fn transform(self) -> Transform<From, To> {
        self.transform
    }

    pub fn rotation(self) -> Rotation<From, To> {
        self.transform.rotation()
    }

    pub fn compose<Next>(self, outer: RigidMate<To, Next>) -> RigidMate<From, Next> {
        RigidMate {
            transform: self.transform.compose(outer.transform),
        }
    }
}

/// Direction a 1-DoF slide translates downstream geometry along its local `X` axis.
#[derive(Copy, Clone, Debug, PartialEq, Eq)]
pub enum SlideDirection {
    /// Positive `value` translates along `+X`.
    PositiveX,
    /// Positive `value` translates along `-X`.
    NegativeX,
}

impl SlideDirection {
    const fn sign(self) -> f64 {
        match self {
            Self::PositiveX => 1.0,
            Self::NegativeX => -1.0,
        }
    }
}

/// Validated 1-DoF bounded slide mate fixing its `<From, To>` coordinate spaces at construction.
#[derive(Debug)]
pub struct BoundedSlide<From, To> {
    field: &'static str,
    min: Mm,
    max: Mm,
    direction: SlideDirection,
    _spaces: PhantomData<(From, To)>,
}

impl<From, To> Copy for BoundedSlide<From, To> {}
impl<From, To> Clone for BoundedSlide<From, To> {
    #[inline]
    fn clone(&self) -> Self {
        *self
    }
}
impl<From, To> PartialEq for BoundedSlide<From, To> {
    #[inline]
    fn eq(&self, other: &Self) -> bool {
        self.field == other.field
            && self.min == other.min
            && self.max == other.max
            && self.direction == other.direction
    }
}

impl<From, To> BoundedSlide<From, To> {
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
            _spaces: PhantomData,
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

    pub fn transform(self, value: Mm) -> Result<Transform<From, To>, BikeError> {
        let checked = self.check(value)?;
        let offset = Mm(self.direction.sign() * checked.0);
        Ok(Transform::from_origin_pose(Pose::new(
            Point::new(offset, Mm::ZERO),
            Heading::new(Deg::ZERO),
        )))
    }

    /// Returns the world heading along which increasing `value` translates downstream points.
    pub fn heading_in<W>(self, upstream: Transform<To, W>) -> Heading<W> {
        let axis = upstream.heading_in_dst();
        match self.direction {
            SlideDirection::PositiveX => axis,
            SlideDirection::NegativeX => axis.turn(Deg(180.0)),
        }
    }

    /// Rotation carrying vectors from `From` into `W` across a pure-translation slide.
    pub fn rotation_in<W>(upstream: Transform<To, W>) -> Rotation<From, W> {
        Rotation::<From, To>::from_heading(Heading::new(Deg::ZERO)).compose(upstream.rotation())
    }
}

/// Load-state deflection placing coordinate space `From` at `Static` or `Dynamic` origin in `To`.
#[derive(Debug)]
pub struct LoadDeflection<From, To> {
    static_origin: Point<To>,
    dynamic_origin: Point<To>,
    _spaces: PhantomData<(From, To)>,
}

impl<From, To> Copy for LoadDeflection<From, To> {}
impl<From, To> Clone for LoadDeflection<From, To> {
    #[inline]
    fn clone(&self) -> Self {
        *self
    }
}
impl<From, To> PartialEq for LoadDeflection<From, To> {
    #[inline]
    fn eq(&self, other: &Self) -> bool {
        self.static_origin == other.static_origin && self.dynamic_origin == other.dynamic_origin
    }
}

impl<From, To> LoadDeflection<From, To> {
    pub const fn rigid(origin: Point<To>) -> Self {
        Self {
            static_origin: origin,
            dynamic_origin: origin,
            _spaces: PhantomData,
        }
    }

    pub const fn translate(static_origin: Point<To>, dynamic_origin: Point<To>) -> Self {
        Self {
            static_origin,
            dynamic_origin,
            _spaces: PhantomData,
        }
    }

    pub const fn origin(self, state: LoadState) -> Point<To> {
        match state {
            LoadState::Static => self.static_origin,
            LoadState::Dynamic => self.dynamic_origin,
        }
    }

    pub fn delta(self) -> Vector<To> {
        self.dynamic_origin - self.static_origin
    }

    pub fn transform(self, state: LoadState) -> Transform<From, To> {
        Transform::from_origin_pose(Pose::new(self.origin(state), Heading::new(Deg::ZERO)))
    }
}

/// Revolute clamp bolted once so space `From` meets `target_in_dynamic` relative to `To`,
/// then rides rigidly with `To` between `DynamicWorld` and `StaticWorld`.
#[derive(Debug)]
pub struct DynamicAngleClamp<From, To> {
    target_in_dynamic: Heading<DynamicWorld>,
    locked_turn: Deg,
    _spaces: PhantomData<(From, To)>,
}

impl<From, To> Copy for DynamicAngleClamp<From, To> {}
impl<From, To> Clone for DynamicAngleClamp<From, To> {
    #[inline]
    fn clone(&self) -> Self {
        *self
    }
}
impl<From, To> PartialEq for DynamicAngleClamp<From, To> {
    #[inline]
    fn eq(&self, other: &Self) -> bool {
        self.target_in_dynamic == other.target_in_dynamic && self.locked_turn == other.locked_turn
    }
}

impl<From, To> DynamicAngleClamp<From, To> {
    pub fn solve(
        upstream_in_dynamic: Transform<To, DynamicWorld>,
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
            _spaces: PhantomData,
        })
    }

    pub const fn target_in_dynamic(self) -> Heading<DynamicWorld> {
        self.target_in_dynamic
    }

    pub const fn locked_turn(self) -> Deg {
        self.locked_turn
    }

    pub fn transform(self) -> Transform<From, To> {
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
