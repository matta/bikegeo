use crate::error::BikeError;
use crate::geometry::{ForkAxleLocal, ForkLocal, Point};
use crate::mates::LoadDeflection;
use crate::parts::frame::Steerer;
use crate::units::{Mm, SagPct};

/// Physical bicycle fork: either rigid or suspension with seated sag.
#[derive(Copy, Clone, Debug, PartialEq)]
pub enum Fork {
    Rigid {
        static_a2c: Mm,
        rake: Mm,
        steerer: Steerer,
    },
    Suspension {
        static_a2c: Mm,
        rake: Mm,
        travel: Mm,
        sag: SagPct,
        steerer: Steerer,
    },
}

impl Fork {
    pub fn rigid(static_a2c: Mm, rake: Mm, steerer: Steerer) -> Result<Self, BikeError> {
        if !static_a2c.is_finite() || static_a2c.0 <= 0.0 {
            return Err(BikeError::InvalidInput(format!(
                "fork static A2C must be positive, got {static_a2c}"
            )));
        }
        if !rake.is_finite() {
            return Err(BikeError::InvalidInput(format!(
                "fork rake must be finite, got {rake}"
            )));
        }
        Ok(Self::Rigid {
            static_a2c,
            rake,
            steerer,
        })
    }

    pub fn suspension(
        static_a2c: Mm,
        rake: Mm,
        travel: Mm,
        sag: SagPct,
        steerer: Steerer,
    ) -> Result<Self, BikeError> {
        if !static_a2c.is_finite() || static_a2c.0 <= 0.0 {
            return Err(BikeError::InvalidInput(format!(
                "fork static A2C must be positive, got {static_a2c}"
            )));
        }
        if !travel.is_finite() || travel.0 <= 0.0 {
            return Err(BikeError::InvalidInput(format!(
                "suspension fork travel must be positive, got {travel}"
            )));
        }
        if !rake.is_finite() {
            return Err(BikeError::InvalidInput(format!(
                "fork rake must be finite, got {rake}"
            )));
        }
        let dyn_a2c = static_a2c.0 - travel.0 * sag.fraction();
        if !dyn_a2c.is_finite() || dyn_a2c <= 0.0 {
            return Err(BikeError::InvalidInput(format!(
                "fork dynamic A2C must be positive, got {dyn_a2c} mm"
            )));
        }
        Ok(Self::Suspension {
            static_a2c,
            rake,
            travel,
            sag,
            steerer,
        })
    }

    pub fn steerer(self) -> Steerer {
        match self {
            Fork::Rigid { steerer, .. } | Fork::Suspension { steerer, .. } => steerer,
        }
    }

    pub fn rake(self) -> Mm {
        match self {
            Fork::Rigid { rake, .. } | Fork::Suspension { rake, .. } => rake,
        }
    }

    pub fn static_a2c(self) -> Mm {
        match self {
            Fork::Rigid { static_a2c, .. } | Fork::Suspension { static_a2c, .. } => static_a2c,
        }
    }

    pub fn dynamic_a2c(self) -> Mm {
        match self {
            Fork::Rigid { static_a2c, .. } => static_a2c,
            Fork::Suspension {
                static_a2c,
                travel,
                sag,
                ..
            } => Mm(static_a2c.0 - travel.0 * sag.fraction()),
        }
    }

    pub fn axle_deflection(self) -> LoadDeflection<ForkAxleLocal, ForkLocal> {
        let rake = self.rake();
        match self {
            Fork::Rigid { static_a2c, .. } => LoadDeflection::rigid(Point::new(static_a2c, rake)),
            Fork::Suspension { static_a2c, .. } => LoadDeflection::translate(
                Point::new(static_a2c, rake),
                Point::new(self.dynamic_a2c(), rake),
            ),
        }
    }
}
