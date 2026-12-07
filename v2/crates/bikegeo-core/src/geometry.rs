use std::marker::PhantomData;
use std::ops::{Add, Neg, Sub};

use crate::error::BikeError;
use crate::units::{Deg, LoadState, Mm};

// Phantom coordinate-space markers.
/// Coordinates local to one part or sub-body. Which part a value belongs to is
/// carried by its field or variable name, not by its type.
#[derive(Copy, Clone, Debug, PartialEq, Eq)]
pub struct PartLocal;
#[derive(Copy, Clone, Debug, PartialEq, Eq)]
pub struct StaticWorld;
#[derive(Copy, Clone, Debug, PartialEq, Eq)]
pub struct DynamicWorld;

/// World coordinate system bound to a physical `LoadState`.
pub trait WorldSpace: Copy {
    const LOAD_STATE: LoadState;
}

impl WorldSpace for StaticWorld {
    const LOAD_STATE: LoadState = LoadState::Static;
}

impl WorldSpace for DynamicWorld {
    const LOAD_STATE: LoadState = LoadState::Dynamic;
}

/// Absolute direction angle in degrees within coordinate space `S`
/// (`0°` along `+X`, `90°` along `+Y`, positive counter-clockwise).
#[derive(Debug)]
pub struct Heading<S> {
    deg: Deg,
    _space: PhantomData<S>,
}

impl<S> Copy for Heading<S> {}
impl<S> Clone for Heading<S> {
    #[inline]
    fn clone(&self) -> Self {
        *self
    }
}
impl<S> PartialEq for Heading<S> {
    #[inline]
    fn eq(&self, other: &Self) -> bool {
        self.deg == other.deg
    }
}

impl<S> Heading<S> {
    #[inline]
    pub const fn new(deg: Deg) -> Self {
        Self {
            deg,
            _space: PhantomData,
        }
    }

    #[inline]
    pub const fn deg(self) -> Deg {
        self.deg
    }

    #[inline]
    pub fn turn(self, delta: Deg) -> Self {
        Self::new(
            self.deg
                .checked_add(delta)
                .expect("Heading::turn overflowed to non-finite"),
        )
    }
}

impl<S> Sub for Heading<S> {
    type Output = Deg;
    #[inline]
    fn sub(self, other: Self) -> Deg {
        self.deg
            .checked_sub(other.deg)
            .expect("Heading::sub overflowed to non-finite")
    }
}

/// 2D position in millimeters within coordinate space `S`.
#[derive(Debug)]
pub struct Point<S> {
    x: f64,
    y: f64,
    _space: PhantomData<S>,
}

impl<S> Copy for Point<S> {}
impl<S> Clone for Point<S> {
    #[inline]
    fn clone(&self) -> Self {
        *self
    }
}
impl<S> PartialEq for Point<S> {
    #[inline]
    fn eq(&self, other: &Self) -> bool {
        self.x == other.x && self.y == other.y
    }
}

impl<S> Point<S> {
    #[inline]
    pub const fn new(x: Mm, y: Mm) -> Self {
        Self {
            x: x.value(),
            y: y.value(),
            _space: PhantomData,
        }
    }

    #[inline]
    pub const fn origin() -> Self {
        Self {
            x: 0.0,
            y: 0.0,
            _space: PhantomData,
        }
    }

    #[inline]
    pub const fn x(self) -> Mm {
        Mm::from_const(self.x)
    }

    #[inline]
    pub const fn y(self) -> Mm {
        Mm::from_const(self.y)
    }

    #[inline]
    pub fn distance_to(self, other: Self) -> Mm {
        (other - self).norm()
    }

    #[inline]
    pub fn vertical_offset_to(self, other: Self) -> Mm {
        Mm::try_new(other.y - self.y).expect("vertical_offset_to overflowed to non-finite")
    }

    #[inline]
    pub fn angle_to(self, other: Self) -> Heading<S> {
        let d = other - self;
        Heading::new(Deg::from_radians(d.dy.atan2(d.dx)))
    }

    #[inline]
    pub fn face(self, heading: Heading<S>) -> Pose<S> {
        Pose::new(self, heading)
    }
}

impl<S> Add<Vector<S>> for Point<S> {
    type Output = Self;
    #[inline]
    fn add(self, v: Vector<S>) -> Self {
        Self {
            x: self.x + v.dx,
            y: self.y + v.dy,
            _space: PhantomData,
        }
    }
}

impl<S> Sub for Point<S> {
    type Output = Vector<S>;
    #[inline]
    fn sub(self, other: Self) -> Vector<S> {
        Vector {
            dx: self.x - other.x,
            dy: self.y - other.y,
            _space: PhantomData,
        }
    }
}

/// 2D displacement vector in millimeters within coordinate space `S`.
#[derive(Debug)]
pub struct Vector<S> {
    dx: f64,
    dy: f64,
    _space: PhantomData<S>,
}

impl<S> Copy for Vector<S> {}
impl<S> Clone for Vector<S> {
    #[inline]
    fn clone(&self) -> Self {
        *self
    }
}
impl<S> PartialEq for Vector<S> {
    #[inline]
    fn eq(&self, other: &Self) -> bool {
        self.dx == other.dx && self.dy == other.dy
    }
}

impl<S> Vector<S> {
    #[inline]
    pub const fn new(dx: Mm, dy: Mm) -> Self {
        Self {
            dx: dx.value(),
            dy: dy.value(),
            _space: PhantomData,
        }
    }

    #[inline]
    pub fn along(heading: Heading<S>, length: Mm) -> Self {
        let (sin, cos) = heading.deg().sin_cos();
        let dx = length.value() * cos;
        let dy = length.value() * sin;
        assert!(
            dx.is_finite() && dy.is_finite(),
            "Vector::along overflowed to non-finite"
        );
        Self {
            dx,
            dy,
            _space: PhantomData,
        }
    }

    #[inline]
    pub const fn dx(self) -> Mm {
        Mm::from_const(self.dx)
    }

    #[inline]
    pub const fn dy(self) -> Mm {
        Mm::from_const(self.dy)
    }

    #[inline]
    pub fn norm(self) -> Mm {
        Mm::try_new(self.dx.hypot(self.dy)).expect("Vector::norm overflowed to non-finite")
    }

    #[inline]
    pub fn heading(self) -> Option<Heading<S>> {
        if self.dx == 0.0 && self.dy == 0.0 {
            None
        } else {
            Some(Heading::new(Deg::from_radians(self.dy.atan2(self.dx))))
        }
    }

    #[inline]
    pub fn try_scale(self, factor: f64) -> Result<Self, BikeError> {
        let dx = Mm::try_new(self.dx * factor)?;
        let dy = Mm::try_new(self.dy * factor)?;
        Ok(Self::new(dx, dy))
    }

    #[inline]
    pub fn scale(self, factor: f64) -> Self {
        self.try_scale(factor)
            .expect("Vector::scale produced non-finite component")
    }

    #[inline]
    pub fn dot(self, other: Self) -> f64 {
        self.dx * other.dx + self.dy * other.dy
    }

    #[inline]
    pub fn cross(self, other: Self) -> f64 {
        self.dx * other.dy - self.dy * other.dx
    }

    #[inline]
    pub fn rotate(self, delta: Deg) -> Self {
        let (sin, cos) = delta.sin_cos();
        Self {
            dx: self.dx * cos - self.dy * sin,
            dy: self.dx * sin + self.dy * cos,
            _space: PhantomData,
        }
    }

    /// Decomposes `self` as `a * dir(heading_a) + b * dir(heading_b)`.
    pub fn decompose_along(self, heading_a: Heading<S>, heading_b: Heading<S>) -> Option<(Mm, Mm)> {
        let dir_a = Self::along(heading_a, Mm::from_const(1.0));
        let dir_b = Self::along(heading_b, Mm::from_const(1.0));
        let den = dir_a.cross(dir_b);
        if den.abs() < 1e-12 {
            return None;
        }
        Some((
            Mm::try_new(self.cross(dir_b) / den).ok()?,
            Mm::try_new(dir_a.cross(self) / den).ok()?,
        ))
    }
}

impl<S> Add for Vector<S> {
    type Output = Self;
    #[inline]
    fn add(self, rhs: Self) -> Self {
        Self {
            dx: self.dx + rhs.dx,
            dy: self.dy + rhs.dy,
            _space: PhantomData,
        }
    }
}

impl<S> Sub for Vector<S> {
    type Output = Self;
    #[inline]
    fn sub(self, rhs: Self) -> Self {
        Self {
            dx: self.dx - rhs.dx,
            dy: self.dy - rhs.dy,
            _space: PhantomData,
        }
    }
}

impl<S> Neg for Vector<S> {
    type Output = Self;
    #[inline]
    fn neg(self) -> Self {
        Self {
            dx: -self.dx,
            dy: -self.dy,
            _space: PhantomData,
        }
    }
}

/// Oriented 2D pose (position + local `+X` heading) within coordinate space `S`.
#[derive(Debug)]
pub struct Pose<S> {
    origin: Point<S>,
    heading: Heading<S>,
}

impl<S> Copy for Pose<S> {}
impl<S> Clone for Pose<S> {
    #[inline]
    fn clone(&self) -> Self {
        *self
    }
}
impl<S> PartialEq for Pose<S> {
    #[inline]
    fn eq(&self, other: &Self) -> bool {
        self.origin == other.origin && self.heading == other.heading
    }
}

impl<S> Pose<S> {
    #[inline]
    pub const fn new(origin: Point<S>, heading: Heading<S>) -> Self {
        Self { origin, heading }
    }

    #[inline]
    pub const fn at_origin() -> Self {
        Self {
            origin: Point::origin(),
            heading: Heading::new(Deg::ZERO),
        }
    }

    #[inline]
    pub const fn origin(self) -> Point<S> {
        self.origin
    }

    #[inline]
    pub const fn heading(self) -> Heading<S> {
        self.heading
    }

    #[inline]
    pub fn advance(self, distance: Mm) -> Self {
        Self {
            origin: self.origin + Vector::along(self.heading, distance),
            heading: self.heading,
        }
    }

    #[inline]
    pub fn turn(self, delta: Deg) -> Self {
        Self {
            origin: self.origin,
            heading: self.heading.turn(delta),
        }
    }
}

/// Origin-free 2D rotation mapping vectors from `From` into `To`.
#[derive(Debug)]
pub struct Rotation<From, To> {
    cos: f64,
    sin: f64,
    _spaces: PhantomData<(From, To)>,
}

impl<From, To> Copy for Rotation<From, To> {}
impl<From, To> Clone for Rotation<From, To> {
    #[inline]
    fn clone(&self) -> Self {
        *self
    }
}
impl<From, To> PartialEq for Rotation<From, To> {
    #[inline]
    fn eq(&self, other: &Self) -> bool {
        self.cos == other.cos && self.sin == other.sin
    }
}

impl<From, To> Rotation<From, To> {
    #[inline]
    pub fn from_heading(heading_in_dst: Heading<To>) -> Self {
        let (sin, cos) = heading_in_dst.deg().sin_cos();
        Self {
            cos,
            sin,
            _spaces: PhantomData,
        }
    }

    #[inline]
    pub fn compose<Next>(self, outer: Rotation<To, Next>) -> Rotation<From, Next> {
        Rotation {
            cos: outer.cos * self.cos - outer.sin * self.sin,
            sin: outer.sin * self.cos + outer.cos * self.sin,
            _spaces: PhantomData,
        }
    }

    #[inline]
    pub fn inverse(self) -> Rotation<To, From> {
        Rotation {
            cos: self.cos,
            sin: -self.sin,
            _spaces: PhantomData,
        }
    }

    #[inline]
    pub fn apply_vector(self, v: Vector<From>) -> Vector<To> {
        Vector {
            dx: self.cos * v.dx - self.sin * v.dy,
            dy: self.sin * v.dx + self.cos * v.dy,
            _space: PhantomData,
        }
    }
}

/// Rigid 2D Euclidean transform mapping geometry from coordinate space `From` into `To`.
#[derive(Debug)]
pub struct Transform<From, To> {
    tx: f64,
    ty: f64,
    cos: f64,
    sin: f64,
    rot_deg: Deg,
    _spaces: PhantomData<(From, To)>,
}

impl<From, To> Copy for Transform<From, To> {}
impl<From, To> Clone for Transform<From, To> {
    #[inline]
    fn clone(&self) -> Self {
        *self
    }
}
impl<From, To> PartialEq for Transform<From, To> {
    #[inline]
    fn eq(&self, other: &Self) -> bool {
        self.tx == other.tx
            && self.ty == other.ty
            && self.cos == other.cos
            && self.sin == other.sin
            && self.rot_deg == other.rot_deg
    }
}

impl<From, To> Transform<From, To> {
    /// Constructs a rigid transform placing `From`'s origin and `+X` axis at `pose_in_dst`.
    pub fn from_origin_pose(pose_in_dst: Pose<To>) -> Self {
        let rot_deg = pose_in_dst.heading().deg();
        let (sin, cos) = rot_deg.sin_cos();
        Self {
            tx: pose_in_dst.origin().x,
            ty: pose_in_dst.origin().y,
            cos,
            sin,
            rot_deg,
            _spaces: PhantomData,
        }
    }

    /// Composes `self` (`From -> To`) followed by `outer` (`To -> Next`).
    pub fn compose<Next>(self, outer: Transform<To, Next>) -> Transform<From, Next> {
        Transform {
            tx: outer.tx + outer.cos * self.tx - outer.sin * self.ty,
            ty: outer.ty + outer.sin * self.tx + outer.cos * self.ty,
            cos: outer.cos * self.cos - outer.sin * self.sin,
            sin: outer.sin * self.cos + outer.cos * self.sin,
            rot_deg: self
                .rot_deg
                .checked_add(outer.rot_deg)
                .expect("Transform::compose rotation overflowed to non-finite"),
            _spaces: PhantomData,
        }
    }

    /// Returns the inverse transform mapping `To` back into `From`.
    pub fn inverse(self) -> Transform<To, From> {
        let inv_tx = -(self.cos * self.tx + self.sin * self.ty);
        let inv_ty = self.sin * self.tx - self.cos * self.ty;
        Transform {
            tx: inv_tx,
            ty: inv_ty,
            cos: self.cos,
            sin: -self.sin,
            rot_deg: -self.rot_deg,
            _spaces: PhantomData,
        }
    }

    #[inline]
    pub fn rotation(self) -> Rotation<From, To> {
        Rotation {
            cos: self.cos,
            sin: self.sin,
            _spaces: PhantomData,
        }
    }

    #[inline]
    pub fn apply_point(self, p: Point<From>) -> Point<To> {
        Point {
            x: self.tx + self.cos * p.x - self.sin * p.y,
            y: self.ty + self.sin * p.x + self.cos * p.y,
            _space: PhantomData,
        }
    }

    #[inline]
    pub fn apply_vector(self, v: Vector<From>) -> Vector<To> {
        Vector {
            dx: self.cos * v.dx - self.sin * v.dy,
            dy: self.sin * v.dx + self.cos * v.dy,
            _space: PhantomData,
        }
    }

    #[inline]
    pub fn apply_pose(self, p: Pose<From>) -> Pose<To> {
        Pose::new(
            self.apply_point(p.origin()),
            Heading::new(
                p.heading()
                    .deg()
                    .checked_add(self.rot_deg)
                    .expect("Transform::apply_pose rotation overflowed to non-finite"),
            ),
        )
    }

    #[inline]
    pub fn pose_in_dst(self) -> Pose<To> {
        Pose::new(
            Point::new(
                Mm::try_new(self.tx).expect("Transform tx must be finite"),
                Mm::try_new(self.ty).expect("Transform ty must be finite"),
            ),
            Heading::new(self.rot_deg),
        )
    }

    #[inline]
    pub fn heading_in_dst(self) -> Heading<To> {
        Heading::new(self.rot_deg)
    }
}

/// Length of the remaining leg of a right triangle given hypotenuse and other leg.
#[inline]
pub fn right_triangle_leg(hypotenuse: Mm, other_leg: Mm) -> Mm {
    let h = hypotenuse.value();
    let leg = other_leg.value();
    Mm::try_new((h * h - leg * leg).sqrt()).expect("right_triangle_leg produced non-finite length")
}

/// Perpendicular deflection over an orthogonal span at `angle` (`span * tan(angle)`).
#[inline]
pub fn deflection_over_span(span: Mm, angle: Deg) -> Mm {
    Mm::try_new(span.value() * angle.tan())
        .expect("deflection_over_span produced non-finite length")
}
