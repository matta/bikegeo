//! Seatpost: a shaft that slides into the seat tube, topped by a rail cradle.
//!
//! `PartLocal` origin is the bottom of the shaft on its axis, with `+Y` up the
//! shaft and `+X` forward, square to it. The cradle sits the post's total
//! length up the shaft and its setback rearward of it. Both features head up
//! the shaft, as the frame's collar does.

#![expect(
    missing_docs,
    clippy::missing_errors_doc,
    reason = "not yet documented"
)]

use crate::error::BikeError;
use crate::features::{Feature, FeatureKind, FeatureName, Features};
use crate::geometry::{Heading, PartLocal, Point, Pose, Transform, Vector};
use crate::mates::LoadDeflection;
use crate::units::{Deg, Mm};

/// How a linkage post's cradle moves from static to seated.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct SeatpostSag {
    pub along_shaft: Mm,
    pub rearward: Mm,
}

/// A seatpost's dimensions and optional linkage sag step. `sag` is `None` for a
/// rigid post.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct SeatpostSpec {
    total_length: Mm,
    min_insertion: Mm,
    max_insertion: Mm,
    setback: Mm,
    rail_clamp_length: Mm,
    sag: Option<SeatpostSag>,
}

impl SeatpostSpec {
    pub fn rigid(
        total_length: Mm,
        min_insertion: Mm,
        max_insertion: Mm,
        setback: Mm,
        rail_clamp_length: Mm,
    ) -> Result<Self, BikeError> {
        Self::new(
            total_length,
            min_insertion,
            max_insertion,
            setback,
            rail_clamp_length,
            None,
        )
    }

    /// A linkage post; `setback` is its static setback.
    pub fn linkage(
        total_length: Mm,
        min_insertion: Mm,
        max_insertion: Mm,
        setback: Mm,
        rail_clamp_length: Mm,
        sag_along_shaft: Mm,
        sag_rearward: Mm,
    ) -> Result<Self, BikeError> {
        Self::new(
            total_length,
            min_insertion,
            max_insertion,
            setback,
            rail_clamp_length,
            Some(SeatpostSag {
                along_shaft: sag_along_shaft,
                rearward: sag_rearward,
            }),
        )
    }

    fn new(
        total_length: Mm,
        min_insertion: Mm,
        max_insertion: Mm,
        setback: Mm,
        rail_clamp_length: Mm,
        sag: Option<SeatpostSag>,
    ) -> Result<Self, BikeError> {
        if !(Mm::ZERO < min_insertion
            && min_insertion <= max_insertion
            && max_insertion < total_length)
        {
            return Err(BikeError::InvalidInput(format!(
                "seatpost needs 0 < min ({min_insertion}) <= max ({max_insertion}) < total ({total_length})"
            )));
        }
        if setback < Mm::ZERO {
            return Err(BikeError::InvalidInput(format!(
                "seatpost setback must be non-negative, got {setback}"
            )));
        }
        if rail_clamp_length <= Mm::ZERO {
            return Err(BikeError::InvalidInput(format!(
                "seatpost clamp length must be positive, got {rail_clamp_length}"
            )));
        }
        if let Some(s) = sag
            && total_length.checked_add(s.along_shaft)? <= Mm::ZERO
        {
            return Err(BikeError::InvalidInput(
                "linkage post dynamic cradle axial position must be positive".into(),
            ));
        }
        Ok(Self {
            total_length,
            min_insertion,
            max_insertion,
            setback,
            rail_clamp_length,
            sag,
        })
    }

    pub const fn total_length(&self) -> Mm {
        self.total_length
    }
    pub const fn min_insertion(&self) -> Mm {
        self.min_insertion
    }
    pub const fn max_insertion(&self) -> Mm {
        self.max_insertion
    }
    pub const fn setback(&self) -> Mm {
        self.setback
    }
    pub const fn rail_clamp_length(&self) -> Mm {
        self.rail_clamp_length
    }
    /// The linkage's sag step, or `None` for a rigid post.
    pub const fn sag(&self) -> Option<SeatpostSag> {
        self.sag
    }
}

/// The post's shaft bottom and unloaded cradle.
/// Positive insertion moves the shaft bottom deeper into the seat tube.
pub fn features(spec: &SeatpostSpec) -> Features {
    let up_shaft = Heading::new(Deg::from_const(90.0));
    Features::new(vec![
        Feature {
            name: FeatureName::SeatpostShaftBottom,
            pose: Pose::new(Point::origin(), up_shaft),
            kind: FeatureKind::SeatpostShaft {
                min_insertion: spec.min_insertion,
                max_insertion: spec.max_insertion,
            },
        },
        Feature {
            name: FeatureName::SeatpostCradle,
            pose: Pose::new(Point::new(-spec.setback, spec.total_length), up_shaft),
            kind: FeatureKind::RailCradle {
                clamp_length: spec.rail_clamp_length,
            },
        },
    ])
}

/// Features of the clamp head link that mounts on this post's cradle.
///
/// Its origin is the tilt pivot, which is also the center of the rail
/// footprint. At zero tilt the rails point forward, perpendicular to the shaft.
/// Positive tilt raises the saddle nose. Positive rail offset slides the saddle
/// rearward along the rails through the clamp.
pub fn clamp_head_features(spec: &SeatpostSpec) -> Features {
    Features::new(vec![
        Feature {
            name: FeatureName::SaddleClampHeadPivot,
            pose: Pose::at_origin().turn(Deg::from_const(90.0)),
            kind: FeatureKind::ClampHeadPivot,
        },
        Feature {
            name: FeatureName::SaddleRailClamp,
            pose: Pose::at_origin(),
            kind: FeatureKind::RailClamp {
                clamp_length: spec.rail_clamp_length,
            },
        },
    ])
}

/// A seatpost as today's assembly code uses it, built from [`features`].
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct Seatpost {
    spec: SeatpostSpec,
    cradle_deflection: LoadDeflection<PartLocal, PartLocal>,
}

impl Seatpost {
    /// `cradle_deflection` is in the shaft bottom's frame (`+X` up the shaft,
    /// `+Y` rearward), which the insertion slide places at the collar.
    pub fn from_spec(spec: SeatpostSpec) -> Self {
        let f = features(&spec);
        let shaft_bottom = Transform::<PartLocal, PartLocal>::from_origin_pose(
            f.get(FeatureName::SeatpostShaftBottom).pose,
        );
        let cradle = shaft_bottom
            .inverse()
            .apply_point(f.get(FeatureName::SeatpostCradle).pose.origin());
        let cradle_deflection = match spec.sag {
            None => LoadDeflection::rigid(cradle),
            Some(s) => {
                LoadDeflection::translate(cradle, cradle + Vector::new(s.along_shaft, s.rearward))
            }
        };
        Self {
            spec,
            cradle_deflection,
        }
    }

    pub fn rigid(
        total_length: Mm,
        min_insertion: Mm,
        max_insertion: Mm,
        setback: Mm,
        rail_clamp_length: Mm,
    ) -> Result<Self, BikeError> {
        Ok(Self::from_spec(SeatpostSpec::rigid(
            total_length,
            min_insertion,
            max_insertion,
            setback,
            rail_clamp_length,
        )?))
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
        Ok(Self::from_spec(SeatpostSpec::linkage(
            total_length,
            min_insertion,
            max_insertion,
            static_setback,
            rail_clamp_length,
            sag_along_shaft,
            sag_rearward,
        )?))
    }

    pub const fn spec(self) -> SeatpostSpec {
        self.spec
    }
    pub const fn total_length(self) -> Mm {
        self.spec.total_length
    }
    pub const fn insertion_limits(self) -> (Mm, Mm) {
        (self.spec.min_insertion, self.spec.max_insertion)
    }
    pub const fn rail_clamp_length(self) -> Mm {
        self.spec.rail_clamp_length
    }
    pub const fn cradle_deflection(self) -> LoadDeflection<PartLocal, PartLocal> {
        self.cradle_deflection
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::units::LoadState;

    fn shockstop(along: f64, rearward: f64) -> SeatpostSpec {
        SeatpostSpec::linkage(
            Mm::from_const(350.0),
            Mm::from_const(100.0),
            Mm::from_const(260.0),
            Mm::from_const(7.0),
            Mm::from_const(44.0),
            Mm::try_new(along).unwrap(),
            Mm::try_new(rearward).unwrap(),
        )
        .unwrap()
    }

    #[test]
    fn cradle_sits_total_length_up_and_setback_rearward() {
        let f = features(&shockstop(-4.3, 5.5));
        assert_eq!(
            f.get(FeatureName::SeatpostCradle).pose.origin(),
            Point::new(Mm::from_const(-7.0), Mm::from_const(350.0))
        );
        assert_eq!(
            f.get(FeatureName::SeatpostShaftBottom).pose.origin(),
            Point::origin()
        );
    }

    #[test]
    fn features_ignore_sag() {
        assert_eq!(
            features(&shockstop(-4.3, 5.5)),
            features(&shockstop(-8.0, 10.0))
        );
    }

    #[test]
    fn seated_cradle_moves_by_the_sag_step() {
        let post = Seatpost::from_spec(shockstop(-4.3, 5.5));
        // In the shaft bottom's frame: `+X` up the shaft, `+Y` rearward.
        let seated = post.cradle_deflection().origin(LoadState::Dynamic);
        assert!((seated.x().value() - (350.0 - 4.3)).abs() < 1e-12);
        assert!((seated.y().value() - (7.0 + 5.5)).abs() < 1e-12);
        let rigid = Seatpost::rigid(
            Mm::from_const(380.0),
            Mm::from_const(100.0),
            Mm::from_const(280.0),
            Mm::from_const(0.0),
            Mm::from_const(42.0),
        )
        .unwrap();
        assert_eq!(
            rigid.cradle_deflection().origin(LoadState::Dynamic),
            rigid.cradle_deflection().origin(LoadState::Static)
        );
    }

    #[test]
    fn invalid_values_are_rejected() {
        let rigid = |total: f64, min: f64, max: f64, setback: f64, clamp: f64| {
            SeatpostSpec::rigid(
                Mm::try_new(total).unwrap(),
                Mm::try_new(min).unwrap(),
                Mm::try_new(max).unwrap(),
                Mm::try_new(setback).unwrap(),
                Mm::try_new(clamp).unwrap(),
            )
        };
        assert!(rigid(350.0, 0.0, 260.0, 7.0, 44.0).is_err());
        assert!(rigid(350.0, 270.0, 260.0, 7.0, 44.0).is_err());
        assert!(rigid(350.0, 100.0, 350.0, 7.0, 44.0).is_err());
        assert!(rigid(350.0, 100.0, 260.0, -1.0, 44.0).is_err());
        assert!(rigid(350.0, 100.0, 260.0, 7.0, 0.0).is_err());
        assert!(
            SeatpostSpec::linkage(
                Mm::from_const(350.0),
                Mm::from_const(100.0),
                Mm::from_const(260.0),
                Mm::from_const(7.0),
                Mm::from_const(44.0),
                Mm::from_const(-400.0),
                Mm::from_const(0.0),
            )
            .is_err()
        );
    }
}
