use crate::error::BikeError;
use crate::geometry::{
    DynamicWorld, HandlebarLocal, Point, Pose, SaddleLocal, SpacerMountLocal, StemLocal, Vector,
};
use crate::mates::RigidMate;
use crate::units::{Deg, Mm};

#[derive(Copy, Clone, Debug, PartialEq)]
pub struct SaddleDimensions {
    pub rail_center_to_brp: Mm,
    pub rail_center_to_sit_bones: Mm,
    pub rail_to_brp_height: Mm,
    pub sit_bones_elevation: Mm,
    pub rail_length: Mm,
    pub nose_x: Mm,
    pub tail_x: Mm,
    pub level_rail_pitch: Deg,
}

#[derive(Copy, Clone, Debug, PartialEq)]
pub struct Saddle {
    dims: SaddleDimensions,
    brp: Point<SaddleLocal>,
    sit_bones: Point<SaddleLocal>,
}

impl Saddle {
    pub fn new(dims: SaddleDimensions) -> Result<Self, BikeError> {
        if !dims.rail_center_to_brp.is_finite()
            || !dims.rail_center_to_sit_bones.is_finite()
            || !dims.rail_to_brp_height.is_finite()
            || dims.rail_to_brp_height.0 < 0.0
            || !dims.sit_bones_elevation.is_finite()
            || !dims.rail_length.is_finite()
            || dims.rail_length.0 <= 0.0
            || !dims.nose_x.is_finite()
            || !dims.tail_x.is_finite()
            || dims.nose_x.0 <= dims.tail_x.0
            || !dims.level_rail_pitch.is_finite()
        {
            return Err(BikeError::InvalidInput(
                "invalid saddle dimensions".into(),
            ));
        }
        let brp = Point::new(dims.rail_center_to_brp, dims.rail_to_brp_height);
        let sit_bones = Point::new(
            dims.rail_center_to_sit_bones,
            dims.rail_to_brp_height + dims.sit_bones_elevation,
        );
        Ok(Self {
            dims,
            brp,
            sit_bones,
        })
    }

    pub const fn brp(&self) -> Point<SaddleLocal> {
        self.brp
    }
    pub const fn sit_bones(&self) -> Point<SaddleLocal> {
        self.sit_bones
    }
    pub const fn rail_length(&self) -> Mm {
        self.dims.rail_length
    }
    pub const fn level_rail_pitch(&self) -> Deg {
        self.dims.level_rail_pitch
    }
    pub const fn dimensions(&self) -> SaddleDimensions {
        self.dims
    }

    pub fn rail_offset_limit(&self, clamp_length: Mm) -> Result<Mm, BikeError> {
        let limit = (self.dims.rail_length.0 - clamp_length.0) / 2.0;
        if !limit.is_finite() || limit < 0.0 {
            return Err(BikeError::InvalidInput(format!(
                "seatpost clamp length ({clamp_length}) exceeds saddle rail length ({})",
                self.dims.rail_length
            )));
        }
        Ok(Mm(limit))
    }
}

#[derive(Copy, Clone, Debug, PartialEq)]
pub struct Stem {
    clamp_height: Mm,
    length: Mm,
    angle: Deg,
}

impl Stem {
    pub fn new(clamp_height: Mm, length: Mm, angle: Deg) -> Result<Self, BikeError> {
        if !clamp_height.is_finite() || clamp_height.0 <= 0.0 {
            return Err(BikeError::InvalidInput(format!(
                "stem clamp height must be positive, got {clamp_height}"
            )));
        }
        if !length.is_finite() || length.0 <= 0.0 {
            return Err(BikeError::InvalidInput(format!(
                "stem length must be positive, got {length}"
            )));
        }
        if !angle.is_finite() {
            return Err(BikeError::InvalidInput(format!(
                "stem angle must be finite, got {angle}"
            )));
        }
        Ok(Self {
            clamp_height,
            length,
            angle,
        })
    }

    pub const fn clamp_height(self) -> Mm {
        self.clamp_height
    }
    pub const fn length(self) -> Mm {
        self.length
    }
    pub const fn angle(self) -> Deg {
        self.angle
    }

    pub fn extension_mate(self) -> RigidMate<StemLocal, SpacerMountLocal> {
        RigidMate::from_origin_pose(
            Pose::at_origin()
                .advance(Mm(self.clamp_height.0 / 2.0))
                .turn(Deg(-90.0) + self.angle)
                .advance(self.length),
        )
    }
}

/// Validated handlebar defined by its side-view `BarClamp -> HandGrip` vector
/// in `DynamicWorld` orientation (since `HandlebarLocal`'s `+X` is horizontal forward when mounted).
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct Handlebar {
    clamp_to_grip: Vector<HandlebarLocal>,
}

impl Handlebar {
    pub fn from_dynamic_vector(clamp_to_grip: Vector<DynamicWorld>) -> Result<Self, BikeError> {
        if !clamp_to_grip.is_finite() {
            return Err(BikeError::InvalidInput(
                "handlebar clamp-to-grip vector must be finite".into(),
            ));
        }
        Ok(Self {
            clamp_to_grip: Vector::new(clamp_to_grip.dx(), clamp_to_grip.dy()),
        })
    }

    pub const fn clamp_to_grip(self) -> Vector<HandlebarLocal> {
        self.clamp_to_grip
    }

    pub fn grip_in_bar(self) -> Point<HandlebarLocal> {
        Point::origin() + self.clamp_to_grip
    }
}
