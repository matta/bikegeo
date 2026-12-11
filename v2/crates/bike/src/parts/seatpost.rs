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
use crate::geometry::{Heading, PartLocal, Point, Pose, Vector};
use crate::sketch::{PartSketch, Shape, StyleRole};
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
        if let Some(s) = sag {
            if total_length.checked_add(s.along_shaft)? <= Mm::ZERO {
                return Err(BikeError::InvalidInput(
                    "linkage post dynamic cradle axial position must be positive".into(),
                ));
            }
            setback.checked_add(s.rearward)?;
            Mm::try_new((-s.rearward.value()).hypot(s.along_shaft.value()))?;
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

    /// Seated linkage deflection distance along the sag vector, or `None` for a rigid post.
    pub fn sag_distance(&self) -> Option<Mm> {
        self.sag.map(|s| linkage_deflection(s).0)
    }

    /// Setback in the dynamic (seated) state (`setback` for rigid posts, `setback + sag.rearward`
    /// for linkage posts).
    #[expect(
        clippy::missing_panics_doc,
        reason = "setback + sag.rearward finiteness is validated in SeatpostSpec::new"
    )]
    pub fn dynamic_setback(&self) -> Mm {
        match self.sag {
            None => self.setback,
            Some(sag) => self
                .setback
                .checked_add(sag.rearward)
                .expect("validated dynamic setback is finite"),
        }
    }
}

fn linkage_deflection(sag: SeatpostSag) -> (Mm, Heading<PartLocal>) {
    // PartLocal has +X forward and +Y up the shaft.
    let delta = Vector::<PartLocal>::new(-sag.rearward, sag.along_shaft);
    let travel = delta.norm();
    let heading = delta
        .heading()
        .unwrap_or_else(|| Heading::new(Deg::from_const(90.0)));
    (travel, heading)
}

/// The post's shaft bottom and unloaded cradle as a single rigid link.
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

/// Features of a linkage seatpost's shaft link (shaft bottom plus linkage base
/// at the unloaded cradle position, heading along the deflection direction).
///
/// # Errors
///
/// Rejects rigid posts, which have no linkage deflection and assemble as one link.
pub fn shaft_features(spec: &SeatpostSpec) -> Result<Features, BikeError> {
    let sag = spec.sag.ok_or_else(|| {
        BikeError::InvalidInput("rigid seatpost does not split into shaft and cradle links".into())
    })?;
    let (sag_step, slide_heading) = linkage_deflection(sag);
    let up_shaft = Heading::new(Deg::from_const(90.0));
    Ok(Features::new(vec![
        Feature {
            name: FeatureName::SeatpostShaftBottom,
            pose: Pose::new(Point::origin(), up_shaft),
            kind: FeatureKind::SeatpostShaft {
                min_insertion: spec.min_insertion,
                max_insertion: spec.max_insertion,
            },
        },
        Feature {
            name: FeatureName::SeatpostLinkageBase,
            pose: Pose::new(Point::new(-spec.setback, spec.total_length), slide_heading),
            kind: FeatureKind::SeatpostLinkage { sag_step },
        },
    ]))
}

/// Features of a linkage seatpost's cradle link (slider oriented along the
/// deflection direction plus the rail cradle heading up the shaft).
///
/// # Errors
///
/// Rejects rigid posts, which have no linkage deflection and assemble as one link.
pub fn cradle_features(spec: &SeatpostSpec) -> Result<Features, BikeError> {
    let sag = spec.sag.ok_or_else(|| {
        BikeError::InvalidInput("rigid seatpost does not split into shaft and cradle links".into())
    })?;
    let (sag_step, slide_heading) = linkage_deflection(sag);
    let up_shaft = Heading::new(Deg::from_const(90.0));
    Ok(Features::new(vec![
        Feature {
            name: FeatureName::SeatpostLinkageSlider,
            pose: Pose::new(Point::origin(), slide_heading),
            kind: FeatureKind::SeatpostLinkageSlider { sag_step },
        },
        Feature {
            name: FeatureName::SeatpostCradle,
            pose: Pose::new(Point::origin(), up_shaft),
            kind: FeatureKind::RailCradle {
                clamp_length: spec.rail_clamp_length,
            },
        },
    ]))
}

/// Features of the clamp head link that mounts on this post's cradle.
///
/// Its origin is the tilt pivot, which is also the center of the rail
/// footprint. At zero tilt the rails point forward, perpendicular to the shaft.
/// Positive tilt raises the saddle nose. Positive rail offset slides the saddle
/// forward along the rails (`+X`) through the clamp.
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

/// Side-view outline of a single-link seatpost in `PartLocal` (`+Y` up shaft, `+X` forward).
pub fn sketch(spec: &SeatpostSpec) -> PartSketch {
    let mut shapes = shaft_outline_shapes(spec);
    let setback = spec.setback;
    let cradle = Point::new(-setback, spec.total_length);
    let neck_start_y =
        Mm::try_new((spec.total_length.value() - 15.0).max(spec.max_insertion.value()))
            .unwrap_or(spec.total_length);
    shapes.push(Shape::Segment {
        start: Point::new(Mm::ZERO, neck_start_y),
        end: cradle,
        role: StyleRole::PrimaryOutline,
    });
    shapes.push(Shape::Circle {
        center: cradle,
        radius: Mm::from_const(6.0),
        role: StyleRole::SecondaryDetail,
    });
    PartSketch::new(shapes)
}

/// Side-view outline of a linkage seatpost's shaft link.
///
/// # Errors
///
/// Rejects rigid posts, which have no linkage deflection and sketch as one link.
pub fn shaft_sketch(spec: &SeatpostSpec) -> Result<PartSketch, BikeError> {
    let _sag = spec.sag.ok_or_else(|| {
        BikeError::InvalidInput("rigid seatpost does not split into shaft and cradle links".into())
    })?;
    let mut shapes = shaft_outline_shapes(spec);
    let cradle = Point::new(-spec.setback, spec.total_length);
    let neck_start_y =
        Mm::try_new((spec.total_length.value() - 15.0).max(spec.max_insertion.value()))
            .unwrap_or(spec.total_length);
    shapes.push(Shape::Segment {
        start: Point::new(Mm::ZERO, neck_start_y),
        end: cradle,
        role: StyleRole::PrimaryOutline,
    });
    shapes.push(Shape::Circle {
        center: cradle,
        radius: Mm::from_const(5.0),
        role: StyleRole::SecondaryDetail,
    });
    Ok(PartSketch::new(shapes))
}

/// Side-view outline of a linkage seatpost's cradle link.
///
/// # Errors
///
/// Rejects rigid posts, which have no linkage deflection and sketch as one link.
pub fn cradle_sketch(spec: &SeatpostSpec) -> Result<PartSketch, BikeError> {
    let _sag = spec.sag.ok_or_else(|| {
        BikeError::InvalidInput("rigid seatpost does not split into shaft and cradle links".into())
    })?;
    let half_w = Mm::from_const(10.0);
    let half_h = Mm::from_const(8.0);
    Ok(PartSketch::new(vec![
        Shape::Polygon {
            points: vec![
                Point::new(-half_w, -half_h),
                Point::new(half_w, -half_h),
                Point::new(half_w, half_h),
                Point::new(-half_w, half_h),
            ],
            role: StyleRole::PrimaryOutline,
        },
        Shape::Circle {
            center: Point::origin(),
            radius: Mm::from_const(6.0),
            role: StyleRole::SecondaryDetail,
        },
    ]))
}

/// Side-view outline of the clamp head link that grips saddle rails.
pub fn clamp_head_sketch(spec: &SeatpostSpec) -> PartSketch {
    let half_len = spec
        .rail_clamp_length
        .checked_div(2.0)
        .unwrap_or(Mm::from_const(20.0));
    let half_h = Mm::from_const(6.0);
    PartSketch::new(vec![Shape::Polygon {
        points: vec![
            Point::new(-half_len, -half_h),
            Point::new(half_len, -half_h),
            Point::new(half_len, half_h),
            Point::new(-half_len, half_h),
        ],
        role: StyleRole::PrimaryOutline,
    }])
}

fn shaft_outline_shapes(spec: &SeatpostSpec) -> Vec<Shape<PartLocal>> {
    let half_w = Mm::from_const(13.6);
    let shaft_top_y =
        Mm::try_new((spec.total_length.value() - 15.0).max(spec.max_insertion.value()))
            .unwrap_or(spec.total_length);
    let tick_half_w = Mm::from_const(17.0);
    vec![
        Shape::Polygon {
            points: vec![
                Point::new(-half_w, Mm::ZERO),
                Point::new(half_w, Mm::ZERO),
                Point::new(half_w, shaft_top_y),
                Point::new(-half_w, shaft_top_y),
            ],
            role: StyleRole::PrimaryOutline,
        },
        Shape::Segment {
            start: Point::new(-tick_half_w, spec.min_insertion),
            end: Point::new(tick_half_w, spec.min_insertion),
            role: StyleRole::SecondaryDetail,
        },
        Shape::Segment {
            start: Point::new(-tick_half_w, spec.max_insertion),
            end: Point::new(tick_half_w, spec.max_insertion),
            role: StyleRole::SecondaryDetail,
        },
    ]
}

/// A seatpost spec wrapper carrying validated dimensions.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct Seatpost {
    spec: SeatpostSpec,
}

impl Seatpost {
    pub const fn from_spec(spec: SeatpostSpec) -> Self {
        Self { spec }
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
}

#[cfg(test)]
mod tests {
    use super::*;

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
    fn linkage_sag_distance_and_slider_pose_match_deflection_vector() {
        let spec = shockstop(-4.3, 5.5);
        let shaft = shaft_features(&spec).unwrap();
        let cradle = cradle_features(&spec).unwrap();
        let base = shaft.get(FeatureName::SeatpostLinkageBase).pose;
        let slider = cradle.get(FeatureName::SeatpostLinkageSlider).pose;
        assert_eq!(base.heading(), slider.heading());
        let expected_step = (-4.3_f64).hypot(5.5);
        assert!((spec.sag_distance().unwrap().value() - expected_step).abs() < 1e-12);
        let rigid = Seatpost::rigid(
            Mm::from_const(380.0),
            Mm::from_const(100.0),
            Mm::from_const(280.0),
            Mm::from_const(0.0),
            Mm::from_const(42.0),
        )
        .unwrap();
        assert_eq!(rigid.spec().sag_distance(), None);
        assert_eq!(rigid.spec().dynamic_setback(), Mm::ZERO);
        assert_eq!(spec.dynamic_setback(), Mm::from_const(12.5));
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
        assert!(
            SeatpostSpec::linkage(
                Mm::from_const(350.0),
                Mm::from_const(100.0),
                Mm::from_const(260.0),
                Mm::from_const(7.0),
                Mm::from_const(44.0),
                Mm::from_const(1.5e308),
                Mm::from_const(1.5e308),
            )
            .is_err()
        );
    }

    #[test]
    fn linkage_post_splits_into_shaft_and_cradle_with_sag_distance() {
        let rigid = SeatpostSpec::rigid(
            Mm::from_const(380.0),
            Mm::from_const(100.0),
            Mm::from_const(280.0),
            Mm::from_const(0.0),
            Mm::from_const(42.0),
        )
        .unwrap();
        assert_eq!(rigid.sag_distance(), None);
        assert!(shaft_features(&rigid).is_err());
        assert!(cradle_features(&rigid).is_err());

        let post = shockstop(-4.3, 5.5);
        let expected_travel = (-4.3_f64).hypot(5.5);
        let got_sag = post.sag_distance().unwrap();
        assert!((got_sag.value() - expected_travel).abs() < 1e-12);

        let shaft = shaft_features(&post).unwrap();
        let base = shaft.get(FeatureName::SeatpostLinkageBase);
        assert_eq!(
            base.pose.origin(),
            Point::new(Mm::from_const(-7.0), Mm::from_const(350.0))
        );
        assert_eq!(
            base.kind,
            FeatureKind::SeatpostLinkage { sag_step: got_sag }
        );

        let cradle = cradle_features(&post).unwrap();
        assert_eq!(
            cradle.get(FeatureName::SeatpostLinkageSlider).pose,
            Pose::new(Point::origin(), base.pose.heading())
        );
        assert_eq!(
            cradle.get(FeatureName::SeatpostCradle).pose,
            Pose::new(Point::origin(), Heading::new(Deg::from_const(90.0)))
        );

        let zero_sag = shockstop(0.0, 0.0);
        assert_eq!(zero_sag.sag_distance(), Some(Mm::ZERO));
        assert_eq!(
            shaft_features(&zero_sag)
                .unwrap()
                .get(FeatureName::SeatpostLinkageBase)
                .pose
                .heading(),
            Heading::new(Deg::from_const(90.0))
        );
    }

    #[test]
    fn sketches_match_clamp_length_and_reject_rigid_splits() {
        let rigid = SeatpostSpec::rigid(
            Mm::from_const(380.0),
            Mm::from_const(100.0),
            Mm::from_const(280.0),
            Mm::from_const(0.0),
            Mm::from_const(42.0),
        )
        .unwrap();
        assert!(!sketch(&rigid).is_empty());
        assert!(shaft_sketch(&rigid).is_err());
        assert!(cradle_sketch(&rigid).is_err());

        let clamp = clamp_head_sketch(&rigid);
        assert!(clamp.shapes().iter().any(|s| matches!(
            s,
            Shape::Polygon { points, .. }
                if points.first() == Some(&Point::new(Mm::from_const(-21.0), Mm::from_const(-6.0)))
                && points[1] == Point::new(Mm::from_const(21.0), Mm::from_const(-6.0))
        )));

        let linkage = shockstop(-4.3, 5.5);
        assert!(!shaft_sketch(&linkage).unwrap().is_empty());
        assert!(!cradle_sketch(&linkage).unwrap().is_empty());
    }
}
