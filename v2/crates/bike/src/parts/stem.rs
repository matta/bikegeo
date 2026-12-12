//! Stem: a steerer clamp and a handlebar clamp joined by an extension.
//!
//! `PartLocal` origin is the bottom of the steerer clamp on the steerer axis,
//! with `+Y` up the steerer and `+X` forward, square to it. The bar clamp sits
//! half the clamp height up the steerer, then `length` along a direction
//! `angle` from `+X`: a 0° stem points straight forward, square to the
//! steerer, and a positive angle rises. The steerer clamp heads up the
//! steerer, as the frame's head tube top does.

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

/// A stem's steerer-clamp height, extension length, and angle.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct StemSpec {
    clamp_height: Mm,
    length: Mm,
    angle: Deg,
}

impl StemSpec {
    pub fn new(clamp_height: Mm, length: Mm, angle: Deg) -> Result<Self, BikeError> {
        if clamp_height <= Mm::ZERO {
            return Err(BikeError::InvalidInput(format!(
                "stem clamp height must be positive, got {}",
                clamp_height
            )));
        }
        if length <= Mm::ZERO {
            return Err(BikeError::InvalidInput(format!(
                "stem length must be positive, got {}",
                length
            )));
        }
        Ok(Self {
            clamp_height,
            length,
            angle,
        })
    }

    pub const fn clamp_height(&self) -> Mm {
        self.clamp_height
    }
    pub const fn length(&self) -> Mm {
        self.length
    }
    pub const fn angle(&self) -> Deg {
        self.angle
    }
}

/// Canonical `(SteererClampBottom, BarClamp)` poses in `PartLocal`.
pub(crate) fn feature_poses(spec: &StemSpec) -> (Pose<PartLocal>, Pose<PartLocal>) {
    let steerer_clamp_bottom = Pose::new(Point::origin(), Heading::new(Deg::from_const(90.0)));
    let bar_clamp = Pose::<PartLocal>::new(
        Point::new(
            Mm::ZERO,
            spec.clamp_height.checked_div(2.0).expect("finite"),
        ),
        Heading::new(spec.angle),
    )
    .advance(spec.length);
    (steerer_clamp_bottom, bar_clamp)
}

/// The stem's steerer clamp bottom and top, and its bar clamp.
pub fn features(spec: &StemSpec) -> Features {
    let clamp_height = spec.clamp_height;
    let (steerer_clamp_bottom, bar_clamp) = feature_poses(spec);
    Features::new(vec![
        Feature {
            name: FeatureName::SteererClampBottom,
            pose: steerer_clamp_bottom,
            kind: FeatureKind::SteererClamp { clamp_height },
        },
        Feature {
            name: FeatureName::SteererClampTop,
            pose: Pose::new(
                Point::new(Mm::ZERO, clamp_height),
                Heading::new(Deg::from_const(90.0)),
            ),
            kind: FeatureKind::SpacerSeat,
        },
        Feature {
            name: FeatureName::BarClamp,
            pose: bar_clamp,
            kind: FeatureKind::BarClamp,
        },
    ])
}

/// Side-view outline of the stem in `PartLocal` (steerer clamp bottom at `(0, 0)`, `+Y` up steerer).
pub fn sketch(spec: &StemSpec) -> PartSketch {
    let clamp_half_w = Mm::from_const(16.0);
    let mid_steerer = Point::new(
        Mm::ZERO,
        spec.clamp_height.checked_div(2.0).unwrap_or(Mm::ZERO),
    );
    let bar_clamp = features(spec).get(FeatureName::BarClamp).pose.origin();
    let heading = mid_steerer.angle_to(bar_clamp);
    let normal = Vector::along(heading.turn(Deg::from_const(90.0)), Mm::from_const(8.0));

    PartSketch::new(vec![
        Shape::Polygon {
            points: vec![
                Point::new(-clamp_half_w, Mm::ZERO),
                Point::new(clamp_half_w, Mm::ZERO),
                Point::new(clamp_half_w, spec.clamp_height),
                Point::new(-clamp_half_w, spec.clamp_height),
            ],
            role: StyleRole::PrimaryOutline,
        },
        Shape::Polygon {
            points: vec![
                mid_steerer + (-normal),
                bar_clamp + (-normal),
                bar_clamp + normal,
                mid_steerer + normal,
            ],
            role: StyleRole::PrimaryOutline,
        },
        Shape::Circle {
            center: bar_clamp,
            radius: Mm::from_const(15.9),
            role: StyleRole::PrimaryOutline,
        },
    ])
}

/// A stem spec wrapper carrying validated clamp height, extension length, and angle.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct Stem {
    spec: StemSpec,
}

impl Stem {
    pub const fn from_spec(spec: StemSpec) -> Self {
        Self { spec }
    }

    pub fn new(clamp_height: Mm, length: Mm, angle: Deg) -> Result<Self, BikeError> {
        Ok(Self::from_spec(StemSpec::new(clamp_height, length, angle)?))
    }

    pub const fn spec(self) -> StemSpec {
        self.spec
    }
    pub const fn clamp_height(self) -> Mm {
        self.spec.clamp_height
    }
    pub const fn length(self) -> Mm {
        self.spec.length
    }
    pub const fn angle(self) -> Deg {
        self.spec.angle
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn spec(length: f64, angle: f64) -> StemSpec {
        StemSpec::new(
            Mm::from_const(40.0),
            Mm::try_new(length).unwrap(),
            Deg::try_new(angle).unwrap(),
        )
        .unwrap()
    }

    #[test]
    fn zero_degree_stem_points_square_to_the_steerer() {
        let bar = features(&spec(80.0, 0.0)).get(FeatureName::BarClamp).pose;
        assert!((bar.origin().x().value() - 80.0).abs() < 1e-12);
        assert!((bar.origin().y().value() - 20.0).abs() < 1e-12);
        assert!(bar.heading().deg().value().abs() < 1e-12);
    }

    #[test]
    fn steerer_clamp_carries_its_clamp_height() {
        let f = features(&spec(80.0, 6.0));
        let clamp = f.get(FeatureName::SteererClampBottom);
        assert_eq!(clamp.pose.origin(), Point::origin());
        assert_eq!(
            clamp.kind,
            FeatureKind::SteererClamp {
                clamp_height: Mm::from_const(40.0)
            }
        );
    }

    #[test]
    fn steerer_clamp_top_sits_the_clamp_height_above_the_bottom() {
        let f = features(&spec(80.0, 6.0));
        let bottom = f.get(FeatureName::SteererClampBottom).pose;
        let top = f.get(FeatureName::SteererClampTop).pose;
        assert_eq!(top.origin(), Point::new(Mm::ZERO, Mm::from_const(40.0)));
        assert_eq!(top.heading(), bottom.heading());
        assert_eq!(
            f.get(FeatureName::SteererClampTop).kind,
            FeatureKind::SpacerSeat
        );
    }

    #[test]
    fn invalid_values_are_rejected() {
        let ok = Mm::from_const(40.0);
        let angle = Deg::from_const(0.0);
        assert!(StemSpec::new(Mm::from_const(0.0), ok, angle).is_err());
        assert!(StemSpec::new(ok, Mm::from_const(-1.0), angle).is_err());
        assert!(Deg::try_new(f64::NAN).is_err());
    }

    #[test]
    fn sketch_places_bar_clamp_circle_at_bar_clamp_feature() {
        let s = spec(80.0, 6.0);
        let bar_clamp = features(&s).get(FeatureName::BarClamp).pose.origin();
        let sk = sketch(&s);
        assert!(sk.shapes().iter().any(|shape| matches!(
            shape,
            Shape::Circle { center, .. } if *center == bar_clamp
        )));
    }
}
