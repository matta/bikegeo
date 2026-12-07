use crate::error::BikeError;
use crate::geometry::{
    ForkLocal, FrameLocal, Heading, LowerHeadsetLocal, Point, Pose, Rotation, SeatTubeCollar,
    SeatpostLocal, SteererLocal, Transform, deflection_over_span, right_triangle_leg,
};
use crate::units::{Deg, Mm};

#[derive(Copy, Clone, Debug, PartialEq, Eq)]
pub enum LowerBore {
    Pressed34,
    Pressed44,
    Pressed56,
    Integrated42,
    Integrated52,
}

#[derive(Copy, Clone, Debug, PartialEq, Eq)]
pub enum Steerer {
    Straight118,
    Tapered,
}

#[derive(Copy, Clone, Debug, PartialEq, Eq)]
pub enum LowerCupStandard {
    Ec34,
    Ec44,
    Zs44,
    Zs56,
    Is42,
    Is52,
}

#[derive(Copy, Clone, Debug, PartialEq)]
pub struct LowerCup {
    pub standard: LowerCupStandard,
    pub stack: Mm,
}

impl LowerCup {
    pub fn new(standard: LowerCupStandard, stack: Mm) -> Result<Self, BikeError> {
        if !stack.is_finite() {
            return Err(BikeError::InvalidInput(format!(
                "lower cup stack must be finite, got {stack}"
            )));
        }
        match standard {
            LowerCupStandard::Ec34 | LowerCupStandard::Ec44 if stack.0 <= 0.0 => {
                return Err(BikeError::InvalidInput(format!(
                    "{standard:?} external lower cup must have positive stack, got {stack}"
                )));
            }
            LowerCupStandard::Zs44
            | LowerCupStandard::Zs56
            | LowerCupStandard::Is42
            | LowerCupStandard::Is52
                if stack.0 < 0.0 =>
            {
                return Err(BikeError::InvalidInput(format!(
                    "{standard:?} lower cup must have non-negative stack, got {stack}"
                )));
            }
            _ => {}
        }
        Ok(Self { standard, stack })
    }

    pub fn fork_in_lower_headset(self) -> Transform<ForkLocal, LowerHeadsetLocal> {
        Transform::from_origin_pose(Pose::at_origin().advance(self.stack))
    }
}

pub fn check_shis(bore: LowerBore, cup: LowerCup, steerer: Steerer) -> Result<(), BikeError> {
    LowerCup::new(cup.standard, cup.stack)?;
    let cup_bore = match cup.standard {
        LowerCupStandard::Ec34 => LowerBore::Pressed34,
        LowerCupStandard::Ec44 | LowerCupStandard::Zs44 => LowerBore::Pressed44,
        LowerCupStandard::Zs56 => LowerBore::Pressed56,
        LowerCupStandard::Is42 => LowerBore::Integrated42,
        LowerCupStandard::Is52 => LowerBore::Integrated52,
    };
    if cup_bore != bore {
        return Err(BikeError::IncompatibleHeadset(format!(
            "{:?} lower cup requires {:?} bore, got {:?}",
            cup.standard, cup_bore, bore
        )));
    }
    if steerer == Steerer::Tapered
        && !matches!(
            cup.standard,
            LowerCupStandard::Ec44 | LowerCupStandard::Zs56 | LowerCupStandard::Is52
        )
    {
        return Err(BikeError::IncompatibleHeadset(format!(
            "{:?} lower cup does not accept a tapered steerer",
            cup.standard
        )));
    }
    Ok(())
}

#[derive(Copy, Clone, Debug, PartialEq)]
pub struct FrameDimensions {
    pub reach: Mm,
    pub stack: Mm,
    pub head_tube_angle: Deg,
    pub seat_tube_angle: Deg,
    pub head_tube_length: Mm,
    pub seat_tube_length: Mm,
    pub bb_drop: Mm,
    pub chainstay: Mm,
    pub lower_bore: LowerBore,
    pub default_lower_cup: LowerCup,
    pub max_post_insertion: Option<Mm>,
    pub min_frame_insertion: Mm,
}

impl FrameDimensions {
    /// Derives reach from an effective top tube, stack, and seat tube angle.
    pub fn reach_from_effective_top_tube(
        effective_top_tube: Mm,
        stack: Mm,
        seat_tube_angle: Deg,
    ) -> Mm {
        effective_top_tube - deflection_over_span(stack, Deg(90.0 - seat_tube_angle.0))
    }
}

/// Validated bare bicycle frame in `FrameLocal` (`BB` at `(0, 0)`, `+X` forward, `+Y` up).
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct Frame {
    dims: FrameDimensions,
    allowed_insertion: (Mm, Mm),
    rear_axle: Point<FrameLocal>,
    seat_axis: Pose<FrameLocal>,
    seat_tube_top: Point<FrameLocal>,
    head_tube_top: Pose<FrameLocal>,
    head_tube_bottom: Pose<FrameLocal>,
    steerer_in_frame: Transform<SteererLocal, FrameLocal>,
    lower_headset_in_frame: Transform<LowerHeadsetLocal, FrameLocal>,
    collar_in_frame: Transform<SeatTubeCollar, FrameLocal>,
}

const FRAME_INSERTION_CUSHION: Mm = Mm(20.0);

impl Frame {
    pub fn new(dims: FrameDimensions) -> Result<Self, BikeError> {
        if !dims.reach.is_finite() || dims.reach.0 <= 0.0 {
            return Err(BikeError::InvalidInput(format!(
                "frame reach must be positive, got {}",
                dims.reach
            )));
        }
        if !dims.stack.is_finite() || dims.stack.0 <= 0.0 {
            return Err(BikeError::InvalidInput(format!(
                "frame stack must be positive, got {}",
                dims.stack
            )));
        }
        if !dims.head_tube_angle.is_finite()
            || dims.head_tube_angle.0 <= 0.0
            || dims.head_tube_angle.0 >= 180.0
        {
            return Err(BikeError::InvalidInput(format!(
                "head tube angle must be in (0°, 180°), got {}",
                dims.head_tube_angle
            )));
        }
        if !dims.seat_tube_angle.is_finite()
            || dims.seat_tube_angle.0 <= 0.0
            || dims.seat_tube_angle.0 >= 180.0
        {
            return Err(BikeError::InvalidInput(format!(
                "seat tube angle must be in (0°, 180°), got {}",
                dims.seat_tube_angle
            )));
        }
        if !dims.head_tube_length.is_finite() || dims.head_tube_length.0 <= 0.0 {
            return Err(BikeError::InvalidInput(format!(
                "head tube length must be positive, got {}",
                dims.head_tube_length
            )));
        }
        if !dims.bb_drop.is_finite()
            || !dims.chainstay.is_finite()
            || dims.chainstay.0 <= dims.bb_drop.0.abs()
        {
            return Err(BikeError::InvalidInput(format!(
                "chainstay ({}) must exceed |bb_drop| ({})",
                dims.chainstay, dims.bb_drop
            )));
        }
        if !dims.seat_tube_length.is_finite() || dims.seat_tube_length.0 <= 0.0 {
            return Err(BikeError::InvalidInput(format!(
                "seat tube length must be positive, got {}",
                dims.seat_tube_length
            )));
        }
        if !dims.min_frame_insertion.is_finite() || dims.min_frame_insertion.0 < 0.0 {
            return Err(BikeError::InvalidInput(format!(
                "min_frame_insertion must be non-negative, got {}",
                dims.min_frame_insertion
            )));
        }
        // Validate default cup fits frame bore (basis/tapered check).
        check_shis(dims.lower_bore, dims.default_lower_cup, Steerer::Straight118)?;

        let frame_cap = match dims.max_post_insertion {
            Some(cap) => {
                if !cap.is_finite() || cap.0 <= 0.0 {
                    return Err(BikeError::InvalidInput(format!(
                        "max_post_insertion must be positive, got {cap}"
                    )));
                }
                cap
            }
            None => dims.seat_tube_length - FRAME_INSERTION_CUSHION,
        };
        if frame_cap.0 < dims.min_frame_insertion.0 {
            return Err(BikeError::InvalidInput(format!(
                "frame allows no insertion: min {} > max {}",
                dims.min_frame_insertion, frame_cap
            )));
        }

        let rear_x = -right_triangle_leg(dims.chainstay, dims.bb_drop);
        let rear_axle = Point::new(rear_x, dims.bb_drop);

        let head_tube_top = Pose::new(
            Point::new(dims.reach, dims.stack),
            Heading::new(Deg(180.0) - dims.head_tube_angle),
        );
        let head_tube_bottom = head_tube_top.turn(Deg(180.0)).advance(dims.head_tube_length);

        let seat_axis = Pose::at_origin().turn(Deg(180.0) - dims.seat_tube_angle);
        let seat_tube_top = seat_axis.advance(dims.seat_tube_length);

        Ok(Self {
            dims,
            allowed_insertion: (dims.min_frame_insertion, frame_cap),
            rear_axle,
            seat_axis,
            seat_tube_top: seat_tube_top.origin(),
            head_tube_top,
            head_tube_bottom,
            steerer_in_frame: Transform::from_origin_pose(head_tube_top),
            lower_headset_in_frame: Transform::from_origin_pose(head_tube_bottom),
            collar_in_frame: Transform::from_origin_pose(seat_tube_top),
        })
    }

    pub const fn dimensions(&self) -> FrameDimensions {
        self.dims
    }
    pub const fn lower_bore(&self) -> LowerBore {
        self.dims.lower_bore
    }
    pub const fn default_lower_cup(&self) -> LowerCup {
        self.dims.default_lower_cup
    }
    pub const fn allowed_insertion(&self) -> (Mm, Mm) {
        self.allowed_insertion
    }
    pub const fn rear_axle(&self) -> Point<FrameLocal> {
        self.rear_axle
    }
    pub const fn seat_axis(&self) -> Pose<FrameLocal> {
        self.seat_axis
    }
    pub const fn seat_tube_top(&self) -> Point<FrameLocal> {
        self.seat_tube_top
    }
    pub const fn head_tube_top(&self) -> Pose<FrameLocal> {
        self.head_tube_top
    }
    pub const fn head_tube_bottom(&self) -> Pose<FrameLocal> {
        self.head_tube_bottom
    }
    pub const fn steerer_in_frame(&self) -> Transform<SteererLocal, FrameLocal> {
        self.steerer_in_frame
    }
    pub const fn lower_headset_in_frame(&self) -> Transform<LowerHeadsetLocal, FrameLocal> {
        self.lower_headset_in_frame
    }
    pub const fn collar_in_frame(&self) -> Transform<SeatTubeCollar, FrameLocal> {
        self.collar_in_frame
    }

    /// Rotation carrying `SeatpostLocal` vectors into `FrameLocal`.
    /// A seatpost slides along the seat axis without turning (`0°` turn in collar).
    pub fn post_rotation_in_frame(&self) -> Rotation<SeatpostLocal, FrameLocal> {
        let post_in_collar: Rotation<SeatpostLocal, SeatTubeCollar> =
            Rotation::from_heading(Heading::new(Deg::ZERO));
        post_in_collar.compose(self.collar_in_frame.rotation())
    }
}
