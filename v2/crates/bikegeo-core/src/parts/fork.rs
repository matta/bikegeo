//! Fork: a steerer and crown race above a front axle, rigid or suspended.
//!
//! `PartLocal` origin is the crown race on the steering axis, with `+X` down
//! the steering axis toward the axle and `+Y` forward. The front axle sits the
//! static axle-to-crown down the axis and the rake forward of it.

#![expect(
    missing_docs,
    clippy::missing_errors_doc,
    clippy::missing_panics_doc,
    reason = "not yet documented"
)]

use crate::error::BikeError;
use crate::features::{Feature, FeatureKind, FeatureName, Features};
use crate::geometry::{Heading, Point, Pose};
use crate::sketch::{PartSketch, Shape, StyleRole};
use crate::standards::Steerer;
use crate::units::{Deg, Mm, SagPct};

/// A suspension fork's travel and the seated sag to load it with.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct ForkSag {
    pub travel: Mm,
    pub sag: SagPct,
}

/// A fork's dimensions and optional suspension travel and sag. `sag` is `None`
/// for a rigid fork.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct ForkSpec {
    static_a2c: Mm,
    rake: Mm,
    steerer: Steerer,
    sag: Option<ForkSag>,
}

impl ForkSpec {
    pub fn rigid(static_a2c: Mm, rake: Mm, steerer: Steerer) -> Result<Self, BikeError> {
        Self::new(static_a2c, rake, steerer, None)
    }

    pub fn suspension(
        static_a2c: Mm,
        rake: Mm,
        travel: Mm,
        sag: SagPct,
        steerer: Steerer,
    ) -> Result<Self, BikeError> {
        Self::new(static_a2c, rake, steerer, Some(ForkSag { travel, sag }))
    }

    fn new(
        static_a2c: Mm,
        rake: Mm,
        steerer: Steerer,
        sag: Option<ForkSag>,
    ) -> Result<Self, BikeError> {
        if static_a2c <= Mm::ZERO {
            return Err(BikeError::InvalidInput(format!(
                "fork static A2C must be positive, got {static_a2c}"
            )));
        }
        if let Some(s) = sag {
            if s.travel <= Mm::ZERO {
                return Err(BikeError::InvalidInput(format!(
                    "suspension fork travel must be positive, got {}",
                    s.travel
                )));
            }
            let full_compression_a2c = static_a2c.checked_sub(s.travel)?;
            if full_compression_a2c <= Mm::ZERO {
                return Err(BikeError::InvalidInput(format!(
                    "fork full-compression A2C must be positive, got {full_compression_a2c}"
                )));
            }
        }
        let spec = Self {
            static_a2c,
            rake,
            steerer,
            sag,
        };
        let dyn_a2c = spec.try_dynamic_a2c()?;
        if dyn_a2c <= Mm::ZERO {
            return Err(BikeError::InvalidInput(format!(
                "fork dynamic A2C must be positive, got {dyn_a2c}"
            )));
        }
        Ok(spec)
    }

    pub const fn static_a2c(&self) -> Mm {
        self.static_a2c
    }
    pub const fn rake(&self) -> Mm {
        self.rake
    }
    pub const fn steerer(&self) -> Steerer {
        self.steerer
    }
    /// Travel and sag, or `None` for a rigid fork.
    pub const fn sag(&self) -> Option<ForkSag> {
        self.sag
    }

    fn try_dynamic_a2c(&self) -> Result<Mm, BikeError> {
        match self.sag {
            None => Ok(self.static_a2c),
            Some(s) => {
                let sagged = s.travel.checked_mul(s.sag.fraction())?;
                Ok(self.static_a2c.checked_sub(sagged)?)
            }
        }
    }

    /// Axle-to-crown with the rider seated: static less the sagged travel.
    pub fn dynamic_a2c(&self) -> Mm {
        self.try_dynamic_a2c()
            .expect("validated fork dynamic A2C is finite")
    }

    /// Seated stanchion compression distance, or `None` for a rigid fork.
    pub fn sag_distance(&self) -> Option<Mm> {
        self.sag.map(|s| {
            s.travel
                .checked_mul(s.sag.fraction())
                .expect("validated fork sag distance is finite")
        })
    }
}

/// The fork's crown race and unloaded front axle as a single rigid link.
pub fn features(spec: &ForkSpec) -> Features {
    Features::new(vec![
        Feature {
            name: FeatureName::CrownRace,
            pose: Pose::at_origin(),
            kind: FeatureKind::CrownRace {
                steerer: spec.steerer,
            },
        },
        Feature {
            name: FeatureName::FrontAxle,
            pose: Pose::new(
                Point::new(spec.static_a2c, spec.rake),
                Heading::new(Deg::ZERO),
            ),
            kind: FeatureKind::Axle,
        },
    ])
}

/// Side-view outline of a single-link fork in `PartLocal` (`+X` down steering axis, `+Y` forward).
pub fn sketch(spec: &ForkSpec) -> PartSketch {
    let shoulder_x = Mm::try_new((spec.static_a2c.value() * 0.25).min(35.0)).unwrap_or(Mm::ZERO);
    let axle = Point::new(spec.static_a2c, spec.rake);
    PartSketch::new(vec![
        Shape::Segment {
            start: Point::new(Mm::ZERO, Mm::from_const(-14.0)),
            end: Point::new(Mm::ZERO, Mm::from_const(14.0)),
            role: StyleRole::PrimaryOutline,
        },
        Shape::Segment {
            start: Point::new(Mm::from_const(-25.0), Mm::ZERO),
            end: Point::origin(),
            role: StyleRole::SecondaryDetail,
        },
        Shape::Polyline {
            points: vec![Point::origin(), Point::new(shoulder_x, Mm::ZERO), axle],
            role: StyleRole::PrimaryOutline,
        },
        Shape::Circle {
            center: axle,
            radius: Mm::from_const(8.0),
            role: StyleRole::SecondaryDetail,
        },
    ])
}

fn suspension_sketch_extents(spec: &ForkSpec, travel_mm: f64) -> (Mm, Mm) {
    let a2c = spec.static_a2c.value();
    let lowers_top_x = (travel_mm + 15.0).min(a2c * 0.55);
    let stanchion_len = (lowers_top_x + 25.0).min(a2c * 0.85);
    (
        Mm::try_new(stanchion_len).unwrap_or(spec.static_a2c),
        Mm::try_new(lowers_top_x).unwrap_or(Mm::ZERO),
    )
}

/// Side-view outline of a suspension fork's upper crown and stanchions link.
///
/// # Errors
///
/// Rejects rigid forks, which have no suspension travel and sketch as one link.
pub fn crown_sketch(spec: &ForkSpec) -> Result<PartSketch, BikeError> {
    let sag = spec.sag.ok_or_else(|| {
        BikeError::InvalidInput("rigid fork does not split into crown and lowers links".into())
    })?;
    let (stanchion_len, _) = suspension_sketch_extents(spec, sag.travel.value());
    let leg_half_w = Mm::from_const(8.0);
    Ok(PartSketch::new(vec![
        Shape::Segment {
            start: Point::new(Mm::ZERO, Mm::from_const(-16.0)),
            end: Point::new(Mm::ZERO, Mm::from_const(16.0)),
            role: StyleRole::PrimaryOutline,
        },
        Shape::Segment {
            start: Point::new(Mm::from_const(-25.0), Mm::ZERO),
            end: Point::origin(),
            role: StyleRole::SecondaryDetail,
        },
        Shape::Segment {
            start: Point::new(Mm::ZERO, -leg_half_w),
            end: Point::new(stanchion_len, -leg_half_w),
            role: StyleRole::PrimaryOutline,
        },
        Shape::Segment {
            start: Point::new(Mm::ZERO, leg_half_w),
            end: Point::new(stanchion_len, leg_half_w),
            role: StyleRole::PrimaryOutline,
        },
        Shape::Segment {
            start: Point::origin(),
            end: Point::new(stanchion_len, Mm::ZERO),
            role: StyleRole::Reference,
        },
    ]))
}

/// Side-view outline of a suspension fork's lowers link from arch to front axle.
///
/// # Errors
///
/// Rejects rigid forks, which have no suspension travel and sketch as one link.
pub fn lowers_sketch(spec: &ForkSpec) -> Result<PartSketch, BikeError> {
    let sag = spec.sag.ok_or_else(|| {
        BikeError::InvalidInput("rigid fork does not split into crown and lowers links".into())
    })?;
    let (_, lowers_top_x) = suspension_sketch_extents(spec, sag.travel.value());
    let leg_half_w = Mm::from_const(11.0);
    let axle = Point::new(spec.static_a2c, spec.rake);
    Ok(PartSketch::new(vec![
        Shape::Segment {
            start: Point::new(lowers_top_x, -leg_half_w),
            end: Point::new(lowers_top_x, leg_half_w),
            role: StyleRole::PrimaryOutline,
        },
        Shape::Segment {
            start: Point::new(lowers_top_x, -leg_half_w),
            end: axle,
            role: StyleRole::PrimaryOutline,
        },
        Shape::Segment {
            start: Point::new(lowers_top_x, leg_half_w),
            end: axle,
            role: StyleRole::PrimaryOutline,
        },
        Shape::Circle {
            center: axle,
            radius: Mm::from_const(8.0),
            role: StyleRole::SecondaryDetail,
        },
        Shape::Marker {
            point: axle,
            label: None,
            role: StyleRole::Landmark,
        },
    ]))
}

/// Features of a suspension fork's upper crown/stanchions link.
///
/// # Errors
///
/// Rejects rigid forks, which have no suspension travel and assemble as one link.
pub fn crown_features(spec: &ForkSpec) -> Result<Features, BikeError> {
    let sag = spec.sag.ok_or_else(|| {
        BikeError::InvalidInput("rigid fork does not split into crown and lowers links".into())
    })?;
    Ok(Features::new(vec![
        Feature {
            name: FeatureName::CrownRace,
            pose: Pose::at_origin(),
            kind: FeatureKind::CrownRace {
                steerer: spec.steerer,
            },
        },
        Feature {
            name: FeatureName::ForkStanchions,
            pose: Pose::at_origin(),
            kind: FeatureKind::ForkStanchions { travel: sag.travel },
        },
    ]))
}

/// Features of a suspension fork's lowers link (slider origin at full extension
/// plus the unloaded front axle).
///
/// # Errors
///
/// Rejects rigid forks, which have no suspension travel and assemble as one link.
pub fn lowers_features(spec: &ForkSpec) -> Result<Features, BikeError> {
    let sag = spec.sag.ok_or_else(|| {
        BikeError::InvalidInput("rigid fork does not split into crown and lowers links".into())
    })?;
    Ok(Features::new(vec![
        Feature {
            name: FeatureName::ForkLowers,
            pose: Pose::at_origin(),
            kind: FeatureKind::ForkLowers { travel: sag.travel },
        },
        Feature {
            name: FeatureName::FrontAxle,
            pose: Pose::new(
                Point::new(spec.static_a2c, spec.rake),
                Heading::new(Deg::ZERO),
            ),
            kind: FeatureKind::Axle,
        },
    ]))
}

/// A fork spec wrapper carrying validated dimensions.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct Fork {
    spec: ForkSpec,
}

impl Fork {
    pub fn from_spec(spec: ForkSpec) -> Self {
        Self { spec }
    }

    pub fn rigid(static_a2c: Mm, rake: Mm, steerer: Steerer) -> Result<Self, BikeError> {
        Ok(Self::from_spec(ForkSpec::rigid(static_a2c, rake, steerer)?))
    }

    pub fn suspension(
        static_a2c: Mm,
        rake: Mm,
        travel: Mm,
        sag: SagPct,
        steerer: Steerer,
    ) -> Result<Self, BikeError> {
        Ok(Self::from_spec(ForkSpec::suspension(
            static_a2c, rake, travel, sag, steerer,
        )?))
    }

    pub const fn spec(self) -> ForkSpec {
        self.spec
    }
    pub const fn steerer(self) -> Steerer {
        self.spec.steerer
    }
    pub const fn rake(self) -> Mm {
        self.spec.rake
    }
    pub const fn static_a2c(self) -> Mm {
        self.spec.static_a2c
    }
    pub fn dynamic_a2c(self) -> Mm {
        self.spec.dynamic_a2c()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn sid(sag: f64) -> ForkSpec {
        ForkSpec::suspension(
            Mm::from_const(514.5),
            Mm::from_const(44.0),
            Mm::from_const(110.0),
            SagPct::new(sag).unwrap(),
            Steerer::Tapered,
        )
        .unwrap()
    }

    #[test]
    fn front_axle_sits_static_a2c_down_and_rake_forward() {
        let axle = features(&sid(15.0))
            .get(FeatureName::FrontAxle)
            .pose
            .origin();
        assert_eq!(
            axle,
            Point::new(Mm::from_const(514.5), Mm::from_const(44.0))
        );
    }

    #[test]
    fn features_ignore_sag() {
        assert_eq!(features(&sid(15.0)), features(&sid(30.0)));
    }

    #[test]
    fn seated_a2c_shortens_by_sagged_travel() {
        let fork = Fork::from_spec(sid(20.0));
        assert_eq!(fork.dynamic_a2c(), Mm::from_const(514.5 - 22.0));
        assert_eq!(fork.spec().sag_distance(), Some(Mm::from_const(22.0)));
        let rigid = Fork::rigid(
            Mm::from_const(490.0),
            Mm::from_const(44.0),
            Steerer::Tapered,
        )
        .unwrap();
        assert_eq!(rigid.dynamic_a2c(), rigid.static_a2c());
        assert_eq!(rigid.spec().sag_distance(), None);
    }

    #[test]
    fn invalid_values_are_rejected() {
        assert!(
            ForkSpec::rigid(Mm::from_const(0.0), Mm::from_const(44.0), Steerer::Tapered).is_err()
        );
        assert!(Mm::try_new(f64::NAN).is_err());
        let full_sag = SagPct::new(100.0).unwrap();
        assert!(
            ForkSpec::suspension(
                Mm::from_const(100.0),
                Mm::from_const(44.0),
                Mm::from_const(110.0),
                full_sag,
                Steerer::Tapered
            )
            .is_err()
        );
        let sag = SagPct::new(15.0).unwrap();
        assert!(
            ForkSpec::suspension(
                Mm::from_const(500.0),
                Mm::from_const(44.0),
                Mm::from_const(0.0),
                sag,
                Steerer::Tapered
            )
            .is_err()
        );
        // Full compression beyond crown (travel >= static_a2c) must be rejected even if dynamic sag stays positive.
        assert!(
            ForkSpec::suspension(
                Mm::from_const(100.0),
                Mm::from_const(44.0),
                Mm::from_const(110.0),
                SagPct::new(20.0).unwrap(),
                Steerer::Tapered
            )
            .is_err()
        );
        assert!(
            ForkSpec::suspension(
                Mm::from_const(110.0),
                Mm::from_const(44.0),
                Mm::from_const(110.0),
                SagPct::new(20.0).unwrap(),
                Steerer::Tapered
            )
            .is_err()
        );
    }

    #[test]
    fn suspension_fork_splits_into_crown_and_lowers_with_sag_distance() {
        let rigid = ForkSpec::rigid(
            Mm::from_const(490.0),
            Mm::from_const(44.0),
            Steerer::Tapered,
        )
        .unwrap();
        assert_eq!(rigid.sag_distance(), None);
        assert!(crown_features(&rigid).is_err());
        assert!(lowers_features(&rigid).is_err());

        let spec = sid(20.0);
        assert_eq!(spec.sag_distance(), Some(Mm::from_const(22.0)));
        let crown = crown_features(&spec).unwrap();
        assert_eq!(
            crown.get(FeatureName::CrownRace).kind,
            FeatureKind::CrownRace {
                steerer: Steerer::Tapered
            }
        );
        assert_eq!(
            crown.get(FeatureName::ForkStanchions).kind,
            FeatureKind::ForkStanchions {
                travel: Mm::from_const(110.0)
            }
        );
        let lowers = lowers_features(&spec).unwrap();
        assert_eq!(
            lowers.get(FeatureName::ForkLowers).kind,
            FeatureKind::ForkLowers {
                travel: Mm::from_const(110.0)
            }
        );
        assert_eq!(
            lowers.get(FeatureName::FrontAxle).pose.origin(),
            Point::new(Mm::from_const(514.5), Mm::from_const(44.0))
        );
    }

    #[test]
    fn sketches_reach_front_axle_and_reject_rigid_splits() {
        let rigid = ForkSpec::rigid(
            Mm::from_const(490.0),
            Mm::from_const(44.0),
            Steerer::Tapered,
        )
        .unwrap();
        assert!(crown_sketch(&rigid).is_err());
        assert!(lowers_sketch(&rigid).is_err());

        let rigid_sk = sketch(&rigid);
        let rigid_axle = Point::new(Mm::from_const(490.0), Mm::from_const(44.0));
        assert!(rigid_sk.shapes().iter().any(|s| matches!(
            s,
            Shape::Polyline { points, .. } if points.last() == Some(&rigid_axle)
        )));

        let susp = sid(15.0);
        assert!(!crown_sketch(&susp).unwrap().is_empty());
        let lowers_sk = lowers_sketch(&susp).unwrap();
        let susp_axle = Point::new(Mm::from_const(514.5), Mm::from_const(44.0));
        assert!(lowers_sk.shapes().iter().any(|s| matches!(
            s,
            Shape::Circle { center, .. } if *center == susp_axle
        )));
    }

    #[test]
    fn suspension_fork_sketch_stanchions_overlap_lowers_across_extreme_travel_ratios() {
        for (a2c, travel) in [(514.5, 110.0), (400.0, 200.0), (10.0, 9.0)] {
            let spec = ForkSpec::suspension(
                Mm::from_const(a2c),
                Mm::from_const(44.0),
                Mm::from_const(travel),
                SagPct::new(20.0).unwrap(),
                Steerer::Tapered,
            )
            .unwrap();
            let crown = crown_sketch(&spec).unwrap();
            let lowers = lowers_sketch(&spec).unwrap();
            let Shape::Segment {
                end: stanchion_end, ..
            } = crown.shapes()[4]
            else {
                panic!("expected reference stanchion axis segment");
            };
            let Shape::Segment {
                start: lowers_top, ..
            } = lowers.shapes()[0]
            else {
                panic!("expected lowers top arch segment");
            };
            assert!(lowers_top.x() < stanchion_end.x());
            assert!(stanchion_end.x() < spec.static_a2c);
        }
    }
}
