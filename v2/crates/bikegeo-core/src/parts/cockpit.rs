use crate::error::BikeError;
use crate::geometry::{DynamicWorld, PartLocal, Point, Vector};

/// Validated handlebar defined by its side-view `BarClamp -> HandGrip` vector
/// in `DynamicWorld` orientation (since `PartLocal`'s `+X` is horizontal forward when mounted).
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct Handlebar {
    clamp_to_grip: Vector<PartLocal>,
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

    pub const fn clamp_to_grip(self) -> Vector<PartLocal> {
        self.clamp_to_grip
    }

    pub fn grip_in_bar(self) -> Point<PartLocal> {
        Point::origin() + self.clamp_to_grip
    }
}
