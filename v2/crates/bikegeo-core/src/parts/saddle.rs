//! Saddle: rails clamped by a seatpost cradle, under the rider's sit bones.
//!
//! `PartLocal` origin is the rail center, with `+X` forward along the rails and
//! `+Y` up. The BRP and the sit bones sit at measured offsets from it.

use crate::error::BikeError;
use crate::features::{Feature, FeatureKind, FeatureName, Features};
use crate::geometry::{Heading, PartLocal, Point, Pose};
use crate::provenance::Sourced;
use crate::units::{Deg, Mm};

/// A saddle's measurements. `nose_x` and `tail_x` are fore-aft along the
/// rails; `level_rail_pitch` is the rail pitch at which the saddle top is level.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct SaddleMeasurements {
    pub rail_center_to_brp: Sourced<Mm>,
    pub rail_center_to_sit_bones: Sourced<Mm>,
    pub rail_to_brp_height: Sourced<Mm>,
    pub sit_bones_elevation: Sourced<Mm>,
    pub rail_length: Sourced<Mm>,
    pub nose_x: Sourced<Mm>,
    pub tail_x: Sourced<Mm>,
    pub level_rail_pitch: Sourced<Deg>,
}

/// Validated [`SaddleMeasurements`].
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct SaddleSpec {
    m: SaddleMeasurements,
}

impl SaddleSpec {
    pub fn new(m: SaddleMeasurements) -> Result<Self, BikeError> {
        if !m.rail_center_to_brp.value.is_finite()
            || !m.rail_center_to_sit_bones.value.is_finite()
            || !m.rail_to_brp_height.value.is_finite()
            || m.rail_to_brp_height.value.0 < 0.0
            || !m.sit_bones_elevation.value.is_finite()
            || !m.rail_length.value.is_finite()
            || m.rail_length.value.0 <= 0.0
            || !m.nose_x.value.is_finite()
            || !m.tail_x.value.is_finite()
            || m.nose_x.value.0 <= m.tail_x.value.0
            || !m.level_rail_pitch.value.is_finite()
        {
            return Err(BikeError::InvalidInput("invalid saddle dimensions".into()));
        }
        Ok(Self { m })
    }

    pub const fn measurements(&self) -> SaddleMeasurements {
        self.m
    }
}

/// Saddle dimensions, every value
/// [`Provenance::Assumed`](crate::provenance::Provenance::Assumed). Shorthand
/// for tests and hand-built saddles; catalog saddles use [`SaddleMeasurements`].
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

impl SaddleDimensions {
    pub fn measurements(self) -> SaddleMeasurements {
        let a = Sourced::assumed;
        SaddleMeasurements {
            rail_center_to_brp: a(self.rail_center_to_brp),
            rail_center_to_sit_bones: a(self.rail_center_to_sit_bones),
            rail_to_brp_height: a(self.rail_to_brp_height),
            sit_bones_elevation: a(self.sit_bones_elevation),
            rail_length: a(self.rail_length),
            nose_x: a(self.nose_x),
            tail_x: a(self.tail_x),
            level_rail_pitch: Sourced::assumed(self.level_rail_pitch),
        }
    }
}

/// The saddle's rails, BRP, and sit bones.
pub fn features(spec: &SaddleSpec) -> Features {
    let spec = &spec.m;
    let at = |x: Mm, y: Mm| Pose::new(Point::new(x, y), Heading::new(Deg::ZERO));
    let brp_height = spec.rail_to_brp_height.value;
    Features::new(vec![
        Feature {
            name: FeatureName::SaddleRails,
            pose: Pose::at_origin(),
            kind: FeatureKind::SaddleRails {
                rail_length: spec.rail_length.value,
            },
        },
        Feature {
            name: FeatureName::Brp,
            pose: at(spec.rail_center_to_brp.value, brp_height),
            kind: FeatureKind::Landmark,
        },
        Feature {
            name: FeatureName::SitBones,
            pose: at(
                spec.rail_center_to_sit_bones.value,
                brp_height + spec.sit_bones_elevation.value,
            ),
            kind: FeatureKind::Landmark,
        },
    ])
}

/// A saddle as today's assembly code uses it, built from [`features`].
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct Saddle {
    spec: SaddleSpec,
    brp: Point<PartLocal>,
    sit_bones: Point<PartLocal>,
}

impl Saddle {
    pub fn from_spec(spec: SaddleSpec) -> Self {
        let f = features(&spec);
        Self {
            spec,
            brp: f.get(FeatureName::Brp).pose.origin(),
            sit_bones: f.get(FeatureName::SitBones).pose.origin(),
        }
    }

    /// A saddle whose values are all
    /// [`Provenance::Assumed`](crate::provenance::Provenance::Assumed).
    pub fn new(dims: SaddleDimensions) -> Result<Self, BikeError> {
        Ok(Self::from_spec(SaddleSpec::new(dims.measurements())?))
    }

    pub const fn spec(&self) -> SaddleSpec {
        self.spec
    }
    pub const fn brp(&self) -> Point<PartLocal> {
        self.brp
    }
    pub const fn sit_bones(&self) -> Point<PartLocal> {
        self.sit_bones
    }
    pub const fn rail_length(&self) -> Mm {
        self.spec.m.rail_length.value
    }
    pub const fn level_rail_pitch(&self) -> Deg {
        self.spec.m.level_rail_pitch.value
    }

    pub fn rail_offset_limit(&self, clamp_length: Mm) -> Result<Mm, BikeError> {
        let rail_length = self.rail_length();
        let limit = (rail_length.0 - clamp_length.0) / 2.0;
        if !limit.is_finite() || limit < 0.0 {
            return Err(BikeError::InvalidInput(format!(
                "seatpost clamp length ({clamp_length}) exceeds saddle rail length ({rail_length})"
            )));
        }
        Ok(Mm(limit))
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn sqlab() -> SaddleDimensions {
        SaddleDimensions {
            rail_center_to_brp: Mm(20.0),
            rail_center_to_sit_bones: Mm(-47.0),
            rail_to_brp_height: Mm(37.25),
            sit_bones_elevation: Mm(12.75),
            rail_length: Mm(60.0),
            nose_x: Mm(148.0),
            tail_x: Mm(-127.0),
            level_rail_pitch: Deg(5.0),
        }
    }

    #[test]
    fn sit_bones_sit_their_elevation_above_the_brp() {
        let f = features(&SaddleSpec::new(sqlab().measurements()).unwrap());
        assert_eq!(
            f.get(FeatureName::Brp).pose.origin(),
            Point::new(Mm(20.0), Mm(37.25))
        );
        assert_eq!(
            f.get(FeatureName::SitBones).pose.origin(),
            Point::new(Mm(-47.0), Mm(50.0))
        );
    }

    #[test]
    fn rail_offset_limit_is_half_the_spare_rail() {
        let saddle = Saddle::new(sqlab()).unwrap();
        assert_eq!(saddle.rail_offset_limit(Mm(44.0)).unwrap(), Mm(8.0));
        assert!(saddle.rail_offset_limit(Mm(61.0)).is_err());
    }

    #[test]
    fn invalid_values_are_rejected() {
        let mut d = sqlab();
        d.nose_x = Mm(-200.0);
        assert!(Saddle::new(d).is_err());
        let mut d = sqlab();
        d.rail_length = Mm(0.0);
        assert!(Saddle::new(d).is_err());
        let mut d = sqlab();
        d.rail_to_brp_height = Mm(-1.0);
        assert!(Saddle::new(d).is_err());
    }
}
