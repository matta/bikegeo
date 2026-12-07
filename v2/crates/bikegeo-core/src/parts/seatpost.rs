use crate::error::BikeError;
use crate::geometry::{
    Heading, Point, Pose, RailClampLocal, SaddleLocal, SeatpostCradle, SeatpostLocal, Transform,
    Vector,
};
use crate::units::{Deg, LoadState, Mm};

/// Physical seatpost: either rigid or a parallelogram linkage post.
#[derive(Copy, Clone, Debug, PartialEq)]
pub enum Seatpost {
    Rigid {
        total_length: Mm,
        min_insertion: Mm,
        max_insertion: Mm,
        setback: Mm,
        rail_clamp_length: Mm,
    },
    Linkage {
        total_length: Mm,
        min_insertion: Mm,
        max_insertion: Mm,
        static_setback: Mm,
        rail_clamp_length: Mm,
        sag_along_shaft: Mm,
        sag_rearward: Mm,
    },
}

fn validate_post_shaft(
    total_length: Mm,
    min_insertion: Mm,
    max_insertion: Mm,
    setback: Mm,
    rail_clamp_length: Mm,
) -> Result<(), BikeError> {
    if !total_length.is_finite() || !min_insertion.is_finite() || !max_insertion.is_finite() {
        return Err(BikeError::InvalidInput(
            "seatpost length and insertion limits must be finite".into(),
        ));
    }
    if !(0.0 < min_insertion.0
        && min_insertion.0 <= max_insertion.0
        && max_insertion.0 < total_length.0)
    {
        return Err(BikeError::InvalidInput(format!(
            "seatpost needs 0 < min ({min_insertion}) <= max ({max_insertion}) < total ({total_length})"
        )));
    }
    if !setback.is_finite() || setback.0 < 0.0 {
        return Err(BikeError::InvalidInput(format!(
            "seatpost setback must be non-negative, got {setback}"
        )));
    }
    if !rail_clamp_length.is_finite() || rail_clamp_length.0 <= 0.0 {
        return Err(BikeError::InvalidInput(format!(
            "seatpost clamp length must be positive, got {rail_clamp_length}"
        )));
    }
    Ok(())
}

impl Seatpost {
    pub fn rigid(
        total_length: Mm,
        min_insertion: Mm,
        max_insertion: Mm,
        setback: Mm,
        rail_clamp_length: Mm,
    ) -> Result<Self, BikeError> {
        validate_post_shaft(
            total_length,
            min_insertion,
            max_insertion,
            setback,
            rail_clamp_length,
        )?;
        Ok(Self::Rigid {
            total_length,
            min_insertion,
            max_insertion,
            setback,
            rail_clamp_length,
        })
    }

    pub fn linkage(
        total_length: Mm,
        min_insertion: Mm,
        max_insertion: Mm,
        static_setback: Mm,
        rail_clamp_length: Mm,
        sag_along_shaft: Mm,
        sag_rearward: Mm,
    ) -> Result<Self, BikeError> {
        validate_post_shaft(
            total_length,
            min_insertion,
            max_insertion,
            static_setback,
            rail_clamp_length,
        )?;
        if !sag_along_shaft.is_finite() || !sag_rearward.is_finite() {
            return Err(BikeError::InvalidInput(
                "linkage post sag step must be finite".into(),
            ));
        }
        if total_length.0 + sag_along_shaft.0 <= 0.0 {
            return Err(BikeError::InvalidInput(
                "linkage post dynamic cradle axial position must be positive".into(),
            ));
        }
        Ok(Self::Linkage {
            total_length,
            min_insertion,
            max_insertion,
            static_setback,
            rail_clamp_length,
            sag_along_shaft,
            sag_rearward,
        })
    }

    pub fn total_length(self) -> Mm {
        match self {
            Seatpost::Rigid { total_length, .. } | Seatpost::Linkage { total_length, .. } => {
                total_length
            }
        }
    }

    pub fn insertion_limits(self) -> (Mm, Mm) {
        match self {
            Seatpost::Rigid {
                min_insertion,
                max_insertion,
                ..
            }
            | Seatpost::Linkage {
                min_insertion,
                max_insertion,
                ..
            } => (min_insertion, max_insertion),
        }
    }

    pub fn rail_clamp_length(self) -> Mm {
        match self {
            Seatpost::Rigid {
                rail_clamp_length, ..
            }
            | Seatpost::Linkage {
                rail_clamp_length, ..
            } => rail_clamp_length,
        }
    }

    pub fn sag_step(self) -> Vector<SeatpostLocal> {
        match self {
            Seatpost::Rigid { .. } => Vector::new(Mm::ZERO, Mm::ZERO),
            Seatpost::Linkage {
                sag_along_shaft,
                sag_rearward,
                ..
            } => Vector::new(sag_along_shaft, sag_rearward),
        }
    }

    pub fn cradle_in_post(self, state: LoadState) -> Transform<SeatpostCradle, SeatpostLocal> {
        let base = match self {
            Seatpost::Rigid {
                total_length,
                setback,
                ..
            } => Point::new(total_length, setback),
            Seatpost::Linkage {
                total_length,
                static_setback,
                ..
            } => Point::new(total_length, static_setback),
        };
        let origin = match state {
            LoadState::Static => base,
            LoadState::Dynamic => base + self.sag_step(),
        };
        Transform::from_origin_pose(Pose::new(origin, Heading::new(Deg::ZERO)))
    }
}

/// Computes `rail_offset` transform in `RailClampLocal` (positive `rail_offset` moves saddle rearward).
pub(crate) fn saddle_in_rail_clamp(rail_offset: Mm) -> Transform<SaddleLocal, RailClampLocal> {
    Transform::from_origin_pose(Pose::new(
        Point::new(-rail_offset, Mm::ZERO),
        Heading::new(Deg::ZERO),
    ))
}
