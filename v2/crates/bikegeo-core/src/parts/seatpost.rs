use crate::error::BikeError;
use crate::geometry::{PartLocal, Point};
use crate::mates::LoadDeflection;
use crate::units::Mm;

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

    pub fn cradle_deflection(self) -> LoadDeflection<PartLocal, PartLocal> {
        match self {
            Seatpost::Rigid {
                total_length,
                setback,
                ..
            } => LoadDeflection::rigid(Point::new(total_length, setback)),
            Seatpost::Linkage {
                total_length,
                static_setback,
                sag_along_shaft,
                sag_rearward,
                ..
            } => LoadDeflection::translate(
                Point::new(total_length, static_setback),
                Point::new(
                    total_length + sag_along_shaft,
                    static_setback + sag_rearward,
                ),
            ),
        }
    }
}
