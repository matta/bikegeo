//! Saddle: rails clamped by a seatpost cradle, under the rider's sit bones.
//!
//! `PartLocal` origin is the rail center, with `+X` forward along the rails and
//! `+Y` up. The BRP and the sit bones sit at measured offsets from it.

#![expect(
    missing_docs,
    clippy::missing_errors_doc,
    clippy::missing_panics_doc,
    reason = "not yet documented"
)]

use crate::error::BikeError;
use crate::features::{Feature, FeatureKind, FeatureName, Features};
use crate::geometry::{Heading, PartLocal, Point, Pose};
use crate::units::{Deg, Mm};

/// A saddle's measurements. `nose_x` and `tail_x` are fore-aft along the
/// rails; `level_rail_pitch` is the rail pitch at which the saddle top is level.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct SaddleMeasurements {
    pub rail_center_to_brp: Mm,
    pub rail_center_to_sit_bones: Mm,
    pub rail_to_brp_height: Mm,
    pub sit_bones_elevation: Mm,
    pub rail_length: Mm,
    pub nose_x: Mm,
    pub tail_x: Mm,
    pub level_rail_pitch: Deg,
}

/// Validated [`SaddleMeasurements`].
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct SaddleSpec {
    m: SaddleMeasurements,
}

impl SaddleSpec {
    pub fn new(m: SaddleMeasurements) -> Result<Self, BikeError> {
        if m.rail_to_brp_height < Mm::ZERO || m.rail_length <= Mm::ZERO || m.nose_x <= m.tail_x {
            return Err(BikeError::InvalidInput("invalid saddle dimensions".into()));
        }
        m.rail_to_brp_height.checked_add(m.sit_bones_elevation)?;
        Ok(Self { m })
    }

    pub const fn measurements(&self) -> SaddleMeasurements {
        self.m
    }
}

/// The saddle's rails, BRP, and sit bones.
pub fn features(spec: &SaddleSpec) -> Features {
    let spec = &spec.m;
    let at = |x: Mm, y: Mm| Pose::new(Point::new(x, y), Heading::new(Deg::ZERO));
    let brp_height = spec.rail_to_brp_height;
    Features::new(vec![
        Feature {
            name: FeatureName::SaddleRails,
            pose: Pose::at_origin(),
            kind: FeatureKind::SaddleRails {
                rail_length: spec.rail_length,
            },
        },
        Feature {
            name: FeatureName::Brp,
            pose: at(spec.rail_center_to_brp, brp_height),
            kind: FeatureKind::Landmark,
        },
        Feature {
            name: FeatureName::SitBones,
            pose: at(
                spec.rail_center_to_sit_bones,
                brp_height
                    .checked_add(spec.sit_bones_elevation)
                    .expect("validated saddle sit bones height is finite"),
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
        self.spec.m.rail_length
    }
    pub const fn level_rail_pitch(&self) -> Deg {
        self.spec.m.level_rail_pitch
    }

    pub fn rail_offset_limit(&self, clamp_length: Mm) -> Result<Mm, BikeError> {
        rail_offset_limit(self.rail_length(), clamp_length)
    }
}

/// Travel to either side of center keeps the clamp inside the rail markings.
pub(crate) fn rail_offset_limit(rail_length: Mm, clamp_length: Mm) -> Result<Mm, BikeError> {
    if rail_length <= Mm::ZERO || clamp_length <= Mm::ZERO {
        return Err(BikeError::InvalidInput(format!(
            "rail length ({rail_length}) and clamp length ({clamp_length}) must be positive"
        )));
    }
    if clamp_length > rail_length {
        return Err(BikeError::InvalidInput(format!(
            "seatpost clamp length ({clamp_length}) exceeds saddle rail length ({rail_length})"
        )));
    }
    Ok(rail_length.checked_sub(clamp_length)?.checked_div(2.0)?)
}

#[cfg(test)]
mod tests {
    use super::*;

    fn sqlab() -> SaddleMeasurements {
        SaddleMeasurements {
            rail_center_to_brp: Mm::from_const(20.0),
            rail_center_to_sit_bones: Mm::from_const(-47.0),
            rail_to_brp_height: Mm::from_const(37.25),
            sit_bones_elevation: Mm::from_const(12.75),
            rail_length: Mm::from_const(60.0),
            nose_x: Mm::from_const(148.0),
            tail_x: Mm::from_const(-127.0),
            level_rail_pitch: Deg::from_const(5.0),
        }
    }

    #[test]
    fn sit_bones_sit_their_elevation_above_the_brp() {
        let f = features(&SaddleSpec::new(sqlab()).unwrap());
        assert_eq!(
            f.get(FeatureName::Brp).pose.origin(),
            Point::new(Mm::from_const(20.0), Mm::from_const(37.25))
        );
        assert_eq!(
            f.get(FeatureName::SitBones).pose.origin(),
            Point::new(Mm::from_const(-47.0), Mm::from_const(50.0))
        );
    }

    #[test]
    fn rail_offset_limit_is_half_the_spare_rail() {
        let saddle = Saddle::from_spec(SaddleSpec::new(sqlab()).unwrap());
        assert_eq!(
            saddle.rail_offset_limit(Mm::from_const(44.0)).unwrap(),
            Mm::from_const(8.0)
        );
        assert_eq!(
            saddle.rail_offset_limit(Mm::from_const(60.0)).unwrap(),
            Mm::ZERO
        );
        assert!(saddle.rail_offset_limit(Mm::from_const(61.0)).is_err());
        assert!(saddle.rail_offset_limit(Mm::ZERO).is_err());
        assert!(saddle.rail_offset_limit(Mm::from_const(-10.0)).is_err());
    }

    #[test]
    fn invalid_values_are_rejected() {
        let mut m = sqlab();
        m.nose_x = Mm::from_const(-200.0);
        assert!(SaddleSpec::new(m).is_err());
        let mut m = sqlab();
        m.rail_length = Mm::from_const(0.0);
        assert!(SaddleSpec::new(m).is_err());
        let mut m = sqlab();
        m.rail_to_brp_height = Mm::from_const(-1.0);
        assert!(SaddleSpec::new(m).is_err());
    }
}
