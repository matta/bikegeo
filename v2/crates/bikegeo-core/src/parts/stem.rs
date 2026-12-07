//! Stem: a steerer clamp and a handlebar clamp joined by an extension.
//!
//! `PartLocal` origin is the bottom of the steerer clamp on the steerer axis,
//! with `+Y` up the steerer and `+X` forward, square to it. The bar clamp sits
//! half the clamp height up the steerer, then `length` along a direction
//! `angle` from `+X`: a 0° stem points straight forward, square to the
//! steerer, and a positive angle rises. The steerer clamp heads up the
//! steerer, as the frame's head tube top does.

use crate::error::BikeError;
use crate::features::{Feature, FeatureKind, FeatureName, Features};
use crate::geometry::{Heading, PartLocal, Point, Pose, Transform};
use crate::mates::RigidMate;
use crate::provenance::Sourced;
use crate::units::{Deg, Mm};

/// A stem's parameters as published or assumed.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct StemSpec {
    clamp_height: Sourced<Mm>,
    length: Sourced<Mm>,
    angle: Sourced<Deg>,
}

impl StemSpec {
    pub fn new(
        clamp_height: Sourced<Mm>,
        length: Sourced<Mm>,
        angle: Sourced<Deg>,
    ) -> Result<Self, BikeError> {
        if clamp_height.value <= Mm::ZERO {
            return Err(BikeError::InvalidInput(format!(
                "stem clamp height must be positive, got {}",
                clamp_height.value
            )));
        }
        if length.value <= Mm::ZERO {
            return Err(BikeError::InvalidInput(format!(
                "stem length must be positive, got {}",
                length.value
            )));
        }
        Ok(Self {
            clamp_height,
            length,
            angle,
        })
    }

    pub const fn clamp_height(&self) -> Sourced<Mm> {
        self.clamp_height
    }
    pub const fn length(&self) -> Sourced<Mm> {
        self.length
    }
    pub const fn angle(&self) -> Sourced<Deg> {
        self.angle
    }
}

/// The stem's steerer clamp bottom and top, and its bar clamp.
pub fn features(spec: &StemSpec) -> Features {
    let clamp_height = spec.clamp_height.value;
    let bar_clamp = Pose::<PartLocal>::new(
        Point::new(Mm::ZERO, clamp_height.checked_div(2.0).expect("finite")),
        Heading::new(spec.angle.value),
    )
    .advance(spec.length.value);
    Features::new(vec![
        Feature {
            name: FeatureName::SteererClampBottom,
            pose: Pose::new(Point::origin(), Heading::new(Deg::from_const(90.0))),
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

/// A stem as today's assembly code uses it, built from [`features`].
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct Stem {
    spec: StemSpec,
    extension_mate: RigidMate<PartLocal, PartLocal>,
}

impl Stem {
    /// `extension_mate` places the bar clamp in the steerer clamp's frame,
    /// which the spacer slide places on the steerer.
    pub fn from_spec(spec: StemSpec) -> Self {
        let f = features(&spec);
        let steerer_clamp = Transform::<PartLocal, PartLocal>::from_origin_pose(
            f.get(FeatureName::SteererClampBottom).pose,
        );
        let bar_clamp = steerer_clamp
            .inverse()
            .apply_pose(f.get(FeatureName::BarClamp).pose);
        Self {
            spec,
            extension_mate: RigidMate::from_origin_pose(bar_clamp),
        }
    }

    /// A stem whose values are all [`Provenance::Assumed`](crate::provenance::Provenance::Assumed).
    pub fn new(clamp_height: Mm, length: Mm, angle: Deg) -> Result<Self, BikeError> {
        Ok(Self::from_spec(StemSpec::new(
            Sourced::assumed(clamp_height),
            Sourced::assumed(length),
            Sourced::assumed(angle),
        )?))
    }

    pub const fn spec(self) -> StemSpec {
        self.spec
    }
    pub const fn clamp_height(self) -> Mm {
        self.spec.clamp_height.value
    }
    pub const fn length(self) -> Mm {
        self.spec.length.value
    }
    pub const fn angle(self) -> Deg {
        self.spec.angle.value
    }

    pub const fn extension_mate(self) -> RigidMate<PartLocal, PartLocal> {
        self.extension_mate
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn spec(length: f64, angle: f64) -> StemSpec {
        StemSpec::new(
            Sourced::assumed(Mm::from_const(40.0)),
            Sourced::assumed(Mm::try_new(length).unwrap()),
            Sourced::assumed(Deg::try_new(angle).unwrap()),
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
    fn extension_mate_keeps_the_steerer_clamp_frame() {
        // In the steerer clamp's frame `+X` is up the steerer and `+Y` rearward.
        let mate = Stem::new(
            Mm::from_const(40.0),
            Mm::from_const(80.0),
            Deg::from_const(0.0),
        )
        .unwrap()
        .extension_mate();
        let bar = mate.transform().pose_in_dst();
        assert!((bar.origin().x().value() - 20.0).abs() < 1e-12);
        assert!((bar.origin().y().value() + 80.0).abs() < 1e-12);
        assert!((bar.heading().deg().value() + 90.0).abs() < 1e-12);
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
        let ok = Sourced::assumed(Mm::from_const(40.0));
        let angle = Sourced::assumed(Deg::from_const(0.0));
        assert!(StemSpec::new(Sourced::assumed(Mm::from_const(0.0)), ok, angle).is_err());
        assert!(StemSpec::new(ok, Sourced::assumed(Mm::from_const(-1.0)), angle).is_err());
        assert!(Deg::try_new(f64::NAN).is_err());
    }
}
