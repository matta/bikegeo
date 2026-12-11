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

use crate::error::{BikeError, IncompatibleParts};
use crate::features::{Feature, FeatureKind, FeatureName, Features};
use crate::geometry::{Heading, PartLocal, Point, Pose};
use crate::sketch::{PartSketch, Shape, StyleRole};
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

    /// Rail pitch required so the saddle top sits at `top_pitch` (positive nose-up).
    pub fn rail_pitch_for_top_pitch(&self, top_pitch: Deg) -> Result<Deg, BikeError> {
        Ok(self.m.level_rail_pitch.checked_add(top_pitch)?)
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

/// Side-view outline of the saddle in `PartLocal` (rail center at `(0, 0)`, `+X` forward, `+Y` up).
pub fn sketch(spec: &SaddleSpec) -> PartSketch {
    let f = features(spec);
    let m = &spec.m;
    let brp = f.get(FeatureName::Brp).pose.origin();
    let sit_bones = f.get(FeatureName::SitBones).pose.origin();
    let half_rail = m.rail_length.checked_div(2.0).unwrap_or(Mm::ZERO);
    let nose_y = Mm::try_new((brp.y().value() - 4.0).max(10.0)).unwrap_or(brp.y());
    let tail_strut_x = m.tail_x.checked_mul(0.75).unwrap_or(m.tail_x);
    let nose_strut_x = m.nose_x.checked_mul(0.65).unwrap_or(m.nose_x);
    let tick = Mm::from_const(3.0);

    PartSketch::new(vec![
        Shape::Segment {
            start: Point::new(-half_rail, Mm::ZERO),
            end: Point::new(half_rail, Mm::ZERO),
            role: StyleRole::PrimaryOutline,
        },
        Shape::Segment {
            start: Point::new(-half_rail, -tick),
            end: Point::new(-half_rail, tick),
            role: StyleRole::SecondaryDetail,
        },
        Shape::Segment {
            start: Point::new(half_rail, -tick),
            end: Point::new(half_rail, tick),
            role: StyleRole::SecondaryDetail,
        },
        Shape::Segment {
            start: Point::new(-half_rail, Mm::ZERO),
            end: Point::new(tail_strut_x, sit_bones.y()),
            role: StyleRole::SecondaryDetail,
        },
        Shape::Segment {
            start: Point::new(half_rail, Mm::ZERO),
            end: Point::new(nose_strut_x, nose_y),
            role: StyleRole::SecondaryDetail,
        },
        Shape::Polyline {
            points: vec![
                Point::new(m.tail_x, sit_bones.y()),
                sit_bones,
                brp,
                Point::new(m.nose_x, nose_y),
            ],
            role: StyleRole::PrimaryOutline,
        },
        Shape::Marker {
            point: brp,
            label: Some("BRP".into()),
            role: StyleRole::Landmark,
        },
        Shape::Marker {
            point: sit_bones,
            label: None,
            role: StyleRole::Landmark,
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
        return Err(BikeError::IncompatibleParts(
            IncompatibleParts::ClampOnSaddleRails {
                clamp_length,
                rail_length,
            },
        ));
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
        assert_eq!(
            saddle.rail_offset_limit(Mm::from_const(61.0)).unwrap_err(),
            BikeError::IncompatibleParts(IncompatibleParts::ClampOnSaddleRails {
                clamp_length: Mm::from_const(61.0),
                rail_length: Mm::from_const(60.0),
            })
        );
        assert!(matches!(
            saddle.rail_offset_limit(Mm::ZERO).unwrap_err(),
            BikeError::InvalidInput(_)
        ));
        assert!(matches!(
            saddle.rail_offset_limit(Mm::from_const(-10.0)).unwrap_err(),
            BikeError::InvalidInput(_)
        ));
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

    #[test]
    fn rail_pitch_for_top_pitch_shifts_level_rail_pitch_and_rejects_overflow() {
        let spec = SaddleSpec::new(sqlab()).unwrap();
        assert_eq!(
            spec.rail_pitch_for_top_pitch(Deg::ZERO).unwrap(),
            Deg::from_const(5.0)
        );
        assert_eq!(
            spec.rail_pitch_for_top_pitch(Deg::from_const(2.5)).unwrap(),
            Deg::from_const(7.5)
        );
        assert_eq!(
            spec.rail_pitch_for_top_pitch(Deg::from_const(-5.0))
                .unwrap(),
            Deg::ZERO
        );
        let mut huge = sqlab();
        huge.level_rail_pitch = Deg::from_const(1e308);
        let huge_spec = SaddleSpec::new(huge).unwrap();
        assert!(
            huge_spec
                .rail_pitch_for_top_pitch(Deg::from_const(1e308))
                .is_err()
        );
    }

    #[test]
    fn sketch_spans_rail_length_and_top_hits_brp_and_sit_bones() {
        let spec = SaddleSpec::new(sqlab()).unwrap();
        let f = features(&spec);
        let brp = f.get(FeatureName::Brp).pose.origin();
        let sit_bones = f.get(FeatureName::SitBones).pose.origin();
        let sk = sketch(&spec);
        assert!(sk.shapes().iter().any(|s| matches!(
            s,
            Shape::Segment { start, end, .. }
                if *start == Point::new(Mm::from_const(-30.0), Mm::ZERO)
                && *end == Point::new(Mm::from_const(30.0), Mm::ZERO)
        )));
        assert!(sk.shapes().iter().any(|s| matches!(
            s,
            Shape::Polyline { points, .. }
                if points.contains(&brp) && points.contains(&sit_bones)
        )));
    }
}
