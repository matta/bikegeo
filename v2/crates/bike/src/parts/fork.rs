//! Fork: a steerer and crown race above a front axle, rigid or suspended.
//!
//! `PartLocal` origin is the crown race on the steering axis, with `+X` down
//! the steering axis toward the axle and `+Y` forward. The front axle sits the
//! unloaded axle-to-crown down the axis and the offset forward of it.

#![expect(
    missing_docs,
    clippy::missing_errors_doc,
    reason = "not yet documented"
)]

use crate::error::BikeError;
use crate::features::{Feature, FeatureKind, FeatureName, Features};
use crate::geometry::{Heading, Point, Pose};
use crate::sketch::{PartSketch, Shape, StyleRole};
use crate::standards::Steerer;
use crate::units::{Deg, Mm, SagPct};

/// A fork's unloaded dimensions and optional suspension travel. `travel` is
/// `None` for a rigid fork.
///
/// Suspension sag is intentionally absent here: sag is a load/scenario setting
/// supplied when constructing [`crate::BikeLoad`], so one physical fork model is
/// one catalog item regardless of sag percentage.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct ForkSpec {
    axle_to_crown: Mm,
    offset: Mm,
    steerer: Steerer,
    travel: Option<Mm>,
}

impl ForkSpec {
    pub fn rigid(axle_to_crown: Mm, offset: Mm, steerer: Steerer) -> Result<Self, BikeError> {
        Self::new(axle_to_crown, offset, steerer, None)
    }

    pub fn suspension(
        axle_to_crown: Mm,
        offset: Mm,
        travel: Mm,
        steerer: Steerer,
    ) -> Result<Self, BikeError> {
        Self::new(axle_to_crown, offset, steerer, Some(travel))
    }

    fn new(
        axle_to_crown: Mm,
        offset: Mm,
        steerer: Steerer,
        travel: Option<Mm>,
    ) -> Result<Self, BikeError> {
        if axle_to_crown <= Mm::ZERO {
            return Err(BikeError::InvalidInput(format!(
                "fork axle-to-crown must be positive, got {axle_to_crown}"
            )));
        }
        if let Some(travel) = travel {
            if travel <= Mm::ZERO {
                return Err(BikeError::InvalidInput(format!(
                    "suspension fork travel must be positive, got {travel}"
                )));
            }
            let full_compression_a2c = axle_to_crown.checked_sub(travel)?;
            if full_compression_a2c <= Mm::ZERO {
                return Err(BikeError::InvalidInput(format!(
                    "fork full-compression A2C must be positive, got {full_compression_a2c}"
                )));
            }
        }
        Ok(Self {
            axle_to_crown,
            offset,
            steerer,
            travel,
        })
    }

    pub const fn axle_to_crown(&self) -> Mm {
        self.axle_to_crown
    }
    pub const fn offset(&self) -> Mm {
        self.offset
    }
    pub const fn steerer(&self) -> Steerer {
        self.steerer
    }
    /// Suspension travel, or `None` for a rigid fork.
    pub const fn travel(&self) -> Option<Mm> {
        self.travel
    }

    /// Seated stanchion compression distance for `sag`, or `None` for a rigid fork.
    ///
    /// Rejects `Some(sag)` on a rigid fork or `None` on a suspension fork.
    pub fn sag_distance(&self, sag: Option<SagPct>) -> Result<Option<Mm>, BikeError> {
        match (self.travel, sag) {
            (None, None) => Ok(None),
            (None, Some(sag)) => Err(BikeError::InvalidInput(format!(
                "rigid fork cannot take sag ({sag})"
            ))),
            (Some(_), None) => Err(BikeError::InvalidInput(
                "suspension fork requires fork sag".into(),
            )),
            (Some(travel), Some(sag)) => Ok(Some(travel.checked_mul(sag.fraction())?)),
        }
    }

    /// Axle-to-crown with the rider seated: unloaded length less the sagged travel.
    ///
    /// Rejects `Some(sag)` on a rigid fork or `None` on a suspension fork.
    pub fn dynamic_axle_to_crown(&self, sag: Option<SagPct>) -> Result<Mm, BikeError> {
        match self.sag_distance(sag)? {
            None => Ok(self.axle_to_crown),
            Some(sagged) => {
                let dynamic = self.axle_to_crown.checked_sub(sagged)?;
                if dynamic <= Mm::ZERO {
                    return Err(BikeError::InvalidInput(format!(
                        "fork dynamic axle-to-crown must be positive, got {dynamic}"
                    )));
                }
                Ok(dynamic)
            }
        }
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
                Point::new(spec.axle_to_crown, spec.offset),
                Heading::new(Deg::ZERO),
            ),
            kind: FeatureKind::Axle,
        },
    ])
}

/// Side-view outline of a single-link fork in `PartLocal` (`+X` down steering axis, `+Y` forward).
pub fn sketch(spec: &ForkSpec) -> PartSketch {
    let shoulder_x = Mm::try_new((spec.axle_to_crown.value() * 0.25).min(35.0)).unwrap_or(Mm::ZERO);
    let axle = Point::new(spec.axle_to_crown, spec.offset);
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
    let a2c = spec.axle_to_crown.value();
    let lowers_top_x = (travel_mm + 15.0).min(a2c * 0.55);
    let stanchion_len = (lowers_top_x + 25.0).min(a2c * 0.85);
    (
        Mm::try_new(stanchion_len).unwrap_or(spec.axle_to_crown),
        Mm::try_new(lowers_top_x).unwrap_or(Mm::ZERO),
    )
}

/// Side-view outline of a suspension fork's upper crown and stanchions link.
///
/// # Errors
///
/// Rejects rigid forks, which have no suspension travel and sketch as one link.
pub fn crown_sketch(spec: &ForkSpec) -> Result<PartSketch, BikeError> {
    let travel = spec.travel.ok_or_else(|| {
        BikeError::InvalidInput("rigid fork does not split into crown and lowers links".into())
    })?;
    let (stanchion_len, _) = suspension_sketch_extents(spec, travel.value());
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
    let travel = spec.travel.ok_or_else(|| {
        BikeError::InvalidInput("rigid fork does not split into crown and lowers links".into())
    })?;
    let (_, lowers_top_x) = suspension_sketch_extents(spec, travel.value());
    let leg_half_w = Mm::from_const(11.0);
    let axle = Point::new(spec.axle_to_crown, spec.offset);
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
    let travel = spec.travel.ok_or_else(|| {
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
            kind: FeatureKind::ForkStanchions { travel },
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
    let travel = spec.travel.ok_or_else(|| {
        BikeError::InvalidInput("rigid fork does not split into crown and lowers links".into())
    })?;
    Ok(Features::new(vec![
        Feature {
            name: FeatureName::ForkLowers,
            pose: Pose::at_origin(),
            kind: FeatureKind::ForkLowers { travel },
        },
        Feature {
            name: FeatureName::FrontAxle,
            pose: Pose::new(
                Point::new(spec.axle_to_crown, spec.offset),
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

    pub fn rigid(axle_to_crown: Mm, offset: Mm, steerer: Steerer) -> Result<Self, BikeError> {
        Ok(Self::from_spec(ForkSpec::rigid(
            axle_to_crown,
            offset,
            steerer,
        )?))
    }

    pub fn suspension(
        axle_to_crown: Mm,
        offset: Mm,
        travel: Mm,
        steerer: Steerer,
    ) -> Result<Self, BikeError> {
        Ok(Self::from_spec(ForkSpec::suspension(
            axle_to_crown,
            offset,
            travel,
            steerer,
        )?))
    }

    pub const fn spec(self) -> ForkSpec {
        self.spec
    }
    pub const fn steerer(self) -> Steerer {
        self.spec.steerer
    }
    pub const fn offset(self) -> Mm {
        self.spec.offset
    }
    pub const fn axle_to_crown(self) -> Mm {
        self.spec.axle_to_crown
    }
    pub const fn travel(self) -> Option<Mm> {
        self.spec.travel
    }
    pub fn sag_distance(self, sag: Option<SagPct>) -> Result<Option<Mm>, BikeError> {
        self.spec.sag_distance(sag)
    }
    pub fn dynamic_axle_to_crown(self, sag: Option<SagPct>) -> Result<Mm, BikeError> {
        self.spec.dynamic_axle_to_crown(sag)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn sid() -> ForkSpec {
        ForkSpec::suspension(
            Mm::from_const(514.5),
            Mm::from_const(44.0),
            Mm::from_const(110.0),
            Steerer::Tapered,
        )
        .unwrap()
    }

    fn rigid_fork() -> ForkSpec {
        ForkSpec::rigid(
            Mm::from_const(490.0),
            Mm::from_const(44.0),
            Steerer::Tapered,
        )
        .unwrap()
    }

    #[test]
    fn front_axle_sits_axle_to_crown_down_and_offset_forward() {
        let axle = features(&sid()).get(FeatureName::FrontAxle).pose.origin();
        assert_eq!(
            axle,
            Point::new(Mm::from_const(514.5), Mm::from_const(44.0))
        );
    }

    #[test]
    fn seated_axle_to_crown_shortens_by_sagged_travel() {
        let fork = Fork::from_spec(sid());
        let sag_20 = Some(SagPct::new(20.0).unwrap());
        assert_eq!(
            fork.dynamic_axle_to_crown(sag_20).unwrap(),
            Mm::from_const(514.5 - 22.0)
        );
        assert_eq!(
            fork.sag_distance(sag_20).unwrap(),
            Some(Mm::from_const(22.0))
        );
        let rigid = Fork::from_spec(rigid_fork());
        assert_eq!(
            rigid.dynamic_axle_to_crown(None).unwrap(),
            rigid.axle_to_crown()
        );
        assert_eq!(rigid.sag_distance(None).unwrap(), None);
    }

    #[test]
    fn mismatched_sag_and_fork_kind_are_rejected() {
        let sag = SagPct::new(15.0).unwrap();
        let rigid = rigid_fork();
        assert!(matches!(
            rigid.sag_distance(Some(sag)).unwrap_err(),
            BikeError::InvalidInput(_)
        ));
        assert!(matches!(
            rigid.dynamic_axle_to_crown(Some(sag)).unwrap_err(),
            BikeError::InvalidInput(_)
        ));

        let susp = sid();
        assert!(matches!(
            susp.sag_distance(None).unwrap_err(),
            BikeError::InvalidInput(_)
        ));
        assert!(matches!(
            susp.dynamic_axle_to_crown(None).unwrap_err(),
            BikeError::InvalidInput(_)
        ));
    }

    #[test]
    fn invalid_values_are_rejected() {
        assert!(
            ForkSpec::rigid(Mm::from_const(0.0), Mm::from_const(44.0), Steerer::Tapered).is_err()
        );
        assert!(Mm::try_new(f64::NAN).is_err());
        assert!(
            ForkSpec::suspension(
                Mm::from_const(500.0),
                Mm::from_const(44.0),
                Mm::from_const(0.0),
                Steerer::Tapered
            )
            .is_err()
        );
        // Full compression beyond crown (travel >= axle_to_crown) must be rejected.
        assert!(
            ForkSpec::suspension(
                Mm::from_const(100.0),
                Mm::from_const(44.0),
                Mm::from_const(110.0),
                Steerer::Tapered
            )
            .is_err()
        );
        assert!(
            ForkSpec::suspension(
                Mm::from_const(110.0),
                Mm::from_const(44.0),
                Mm::from_const(110.0),
                Steerer::Tapered
            )
            .is_err()
        );
    }

    #[test]
    fn suspension_fork_splits_into_crown_and_lowers_with_sag_distance() {
        let rigid = rigid_fork();
        assert_eq!(rigid.travel(), None);
        assert_eq!(rigid.sag_distance(None).unwrap(), None);
        assert!(crown_features(&rigid).is_err());
        assert!(lowers_features(&rigid).is_err());

        let spec = sid();
        assert_eq!(spec.travel(), Some(Mm::from_const(110.0)));
        assert_eq!(
            spec.sag_distance(Some(SagPct::new(20.0).unwrap())).unwrap(),
            Some(Mm::from_const(22.0))
        );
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
        let rigid = rigid_fork();
        assert!(crown_sketch(&rigid).is_err());
        assert!(lowers_sketch(&rigid).is_err());

        let rigid_sk = sketch(&rigid);
        let rigid_axle = Point::new(Mm::from_const(490.0), Mm::from_const(44.0));
        assert!(rigid_sk.shapes().iter().any(|s| matches!(
            s,
            Shape::Polyline { points, .. } if points.last() == Some(&rigid_axle)
        )));

        let susp = sid();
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
            assert!(stanchion_end.x() < spec.axle_to_crown);
        }
    }
}
