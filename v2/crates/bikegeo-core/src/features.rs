//! Named feature frames on a part, in the part's own local space.
//!
//! A part's features are where other parts attach to it and where fit
//! landmarks sit. Each [`Feature`] has a [`FeatureName`] saying which feature
//! of the part it is, a pose in `PartLocal`, and a [`FeatureKind`] saying what
//! kind of interface it is, carrying that interface's data. Kind and data share
//! one enum so a kind can never carry another kind's data.
//!
//! Every part kind returns the same [`Features`] list, so assembly, rendering,
//! and export walk all parts the same way. Features never depend on load or on
//! any adjustment setting; they describe the part itself.

#![expect(
    missing_docs,
    clippy::missing_panics_doc,
    reason = "not yet documented"
)]

use crate::error::BikeError;
use crate::geometry::{Heading, PartLocal, Pose};
use crate::standards::{LowerBore, LowerCupStandard, Steerer};
use crate::units::{Deg, Mm};

/// Which feature of a part this is.
#[derive(Copy, Clone, Debug, PartialEq, Eq, Hash)]
pub enum FeatureName {
    /// Frame: the rear axle, `+X` forward.
    RearAxle,
    /// Bottom bracket shell center at the frame origin. Its forward `+X`
    /// sets the zero angle for either kind of bottom bracket.
    BbShell,
    /// Mounting center of the bottom bracket insert. It coincides with
    /// [`Self::BbShell`] when installed and is the pivot for eccentric adjustment.
    BbShellSeat,
    /// Crank spindle center. It shares the pose of [`Self::BbShellSeat`] in a
    /// concentric bottom bracket. In an eccentric bottom bracket, it is offset
    /// along the shell seat's `+X` and shares its heading.
    BbSpindle,
    /// Frame: the BB shell center, `+X` up the seat tube axis.
    SeatTubeAxis,
    /// Frame: the top of the seat tube, `+X` up the seat tube axis.
    Collar,
    /// Frame: the top of the head tube, `+X` up the steering axis.
    HeadTubeTop,
    /// Frame: the bottom of the head tube, `+X` down the steering axis.
    HeadTubeBottom,
    /// Fork: the crown race on the steering axis, `+X` down the steering axis.
    CrownRace,
    /// Fork (suspension upper body): stanchion slide axis at the crown race,
    /// `+X` down the steering axis.
    ForkStanchions,
    /// Fork (suspension lower body): slider origin at full extension,
    /// `+X` down the steering axis.
    ForkLowers,
    /// Fork: the front axle, unloaded, `+X` down the steering axis.
    FrontAxle,
    /// Wheel: the hub center. Heading is immaterial to the circular tire.
    WheelHub,
    /// Seatpost: the bottom of the shaft, `+X` up the shaft.
    SeatpostShaftBottom,
    /// Seatpost (linkage shaft): mount at the unloaded cradle position,
    /// `+X` along the deflection direction.
    SeatpostLinkageBase,
    /// Seatpost (linkage cradle): slider at its origin, `+X` along the
    /// deflection direction.
    SeatpostLinkageSlider,
    /// Seatpost: the rail cradle, unloaded, `+X` up the shaft.
    SeatpostCradle,
    /// Clamp head: tilt pivot, `+X` up the shaft at zero tilt.
    SaddleClampHeadPivot,
    /// Clamp head: center of the rail footprint, `+X` forward along the rails.
    SaddleRailClamp,
    /// Saddle: the rail center, `+X` forward along the rails.
    SaddleRails,
    /// Saddle: the saddle reference point (BRP), `+X` forward along the rails.
    Brp,
    /// Saddle: where the sit bones rest, `+X` forward along the rails.
    SitBones,
    /// Handlebar: the clamp section's center, `+X` horizontal forward when mounted.
    HandlebarClamp,
    /// Handlebar: the center of the hand grip, `+X` horizontal forward when mounted.
    HandGrip,
    /// Lower cup: where it meets the head tube's bottom face, `+X` down the steering axis.
    LowerCupHeadTubeSeat,
    /// Lower cup: where the fork's crown race seats, `+X` down the steering axis.
    LowerCupCrownRaceSeat,
    /// Upper headset: where it meets the head tube's top face, `+X` up the steering axis.
    UpperHeadsetHeadTubeSeat,
    /// Upper headset: where spacers or the stem seat above it, `+X` up the steering axis.
    UpperHeadsetTop,
    /// Stem: the bottom of the steerer clamp, on the steerer axis, `+X` up the steerer.
    SteererClampBottom,
    /// Stem: the top of the steerer clamp, on the steerer axis, `+X` up the steerer.
    SteererClampTop,
    /// Stem: the handlebar clamp center, `+X` along the stem's extension.
    BarClamp,
}

/// Inclusive adjustment range for an eccentric bottom bracket insert.
///
/// Angles increase counterclockwise from the frame shell's `+X`. For travel
/// across 180°, use a continuous range such as [160°, 200°].
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct EccentricRotationLimits {
    min: Deg,
    max: Deg,
}

impl EccentricRotationLimits {
    /// Defines the insert's allowed adjustment angles.
    ///
    /// # Errors
    ///
    /// Rejects inverted limits or more than a full turn of travel.
    pub fn new(min: Deg, max: Deg) -> Result<Self, BikeError> {
        if min > max || max.checked_sub(min)? > Deg::from_const(360.0) {
            return Err(BikeError::InvalidInput(format!(
                "invalid bottom bracket rotation limits [{min}, {max}]"
            )));
        }
        Ok(Self { min, max })
    }

    pub const fn bounds(self) -> (Deg, Deg) {
        (self.min, self.max)
    }
}

/// What kind of interface a feature is, with that interface's data.
#[derive(Copy, Clone, Debug, PartialEq)]
pub enum FeatureKind {
    /// Holds a wheel axle.
    Axle,
    /// Mates with [`Self::BbShellSeat`] for either kind of bottom bracket.
    BbShell,
    /// Mounts a bottom bracket in the frame shell. An eccentric insert carries
    /// its rotation limits. A concentric insert mounts fixed and carries none.
    BbShellSeat {
        rotation_limits: Option<EccentricRotationLimits>,
    },
    /// Crank spindle center, the datum for fit coordinates.
    BbSpindle,
    /// Mounts on an axle and carries the distance from the hub to the tire tread.
    WheelHub { radius: Mm },
    /// A named reference frame for reading or measuring geometry; nothing attaches to it.
    Landmark,
    /// Takes a seatpost, inserted between these depths below its pose.
    SeatTubeBore {
        min_insertion: Mm,
        max_insertion: Mm,
    },
    /// Slides into a seat tube bore, inserted between these depths above its pose.
    SeatpostShaft {
        min_insertion: Mm,
        max_insertion: Mm,
    },
    /// Clamps saddle rails over this length.
    RailCradle { clamp_length: Mm },
    /// Turns on the seatpost cradle to set saddle tilt.
    ClampHeadPivot,
    /// Grips the rails over this length, centered at the feature origin.
    RailClamp { clamp_length: Mm },
    /// Marked clamping section, centered at the feature origin.
    SaddleRails { rail_length: Mm },
    /// The section of a handlebar a stem's bar clamp grips.
    ClampedBar,
    /// Fits a head tube's lower bore, as a cup of this standard.
    LowerCupInBore { standard: LowerCupStandard },
    /// Holds a fork's crown race, as a cup of this standard.
    CrownRaceSeat { standard: LowerCupStandard },
    /// Seats on a lower headset cup, with a steerer of this standard above it.
    CrownRace { steerer: Steerer },
    /// Suspension fork stanchions sliding up to `travel` under load.
    ForkStanchions { travel: Mm },
    /// Suspension fork lowers riding on [`Self::ForkStanchions`].
    ForkLowers { travel: Mm },
    /// Linkage seatpost base deflecting along its modeled static-to-seated `sag_step` chord.
    SeatpostLinkage {
        sag_step: Mm,
        slide_heading: Heading<PartLocal>,
    },
    /// Linkage seatpost cradle riding on [`Self::SeatpostLinkage`].
    SeatpostLinkageSlider {
        sag_step: Mm,
        slide_heading: Heading<PartLocal>,
    },
    /// Seats an upper headset around the steerer.
    UpperHeadset,
    /// Fits a head tube's top face around the steerer.
    UpperHeadsetCup,
    /// Supports up to `max_spacers` of steerer spacers beneath a stem.
    SpacerStack { max_spacers: Mm },
    /// Takes a lower headset cup of this bore.
    LowerHeadsetBore { bore: LowerBore },
    /// Clamps around a steerer tube; occupies `clamp_height` of steerer above its pose.
    SteererClamp { clamp_height: Mm },
    /// Clamps a handlebar.
    BarClamp,
    /// Seats spacers or a top cap above it, around the steerer.
    SpacerSeat,
}

#[derive(Copy, Clone, Debug, PartialEq)]
pub struct Feature {
    pub name: FeatureName,
    pub pose: Pose<PartLocal>,
    pub kind: FeatureKind,
}

/// One part's features, each name at most once.
#[derive(Clone, Debug, PartialEq)]
pub struct Features(Vec<Feature>);

impl Features {
    /// Panics on a repeated name: a part's `features` function produced it, which is a bug.
    pub fn new(features: Vec<Feature>) -> Self {
        for (i, f) in features.iter().enumerate() {
            assert!(
                features[..i].iter().all(|g| g.name != f.name),
                "feature {:?} listed twice",
                f.name
            );
        }
        Self(features)
    }

    /// Returns `None` when this part has no such feature, for callers that
    /// take the name from input and must report a miss rather than panic.
    pub fn find(&self, name: FeatureName) -> Option<&Feature> {
        self.0.iter().find(|f| f.name == name)
    }

    /// Panics if this part has no such feature: asking a part kind for a
    /// feature it does not have is a bug in the caller.
    pub fn get(&self, name: FeatureName) -> &Feature {
        self.find(name)
            .unwrap_or_else(|| panic!("part has no feature {name:?}"))
    }

    pub fn iter(&self) -> impl Iterator<Item = &Feature> {
        self.0.iter()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn feature(name: FeatureName) -> Feature {
        Feature {
            name,
            pose: Pose::at_origin(),
            kind: FeatureKind::BarClamp,
        }
    }

    #[test]
    fn get_finds_a_feature_by_name() {
        let features = Features::new(vec![
            feature(FeatureName::SteererClampBottom),
            feature(FeatureName::BarClamp),
        ]);
        assert_eq!(
            features.get(FeatureName::BarClamp).name,
            FeatureName::BarClamp
        );
        assert_eq!(features.iter().count(), 2);
    }

    #[test]
    #[should_panic(expected = "listed twice")]
    fn repeated_name_panics() {
        Features::new(vec![
            feature(FeatureName::BarClamp),
            feature(FeatureName::BarClamp),
        ]);
    }

    #[test]
    #[should_panic(expected = "no feature")]
    fn missing_feature_panics() {
        Features::new(vec![feature(FeatureName::BarClamp)]).get(FeatureName::SteererClampBottom);
    }
}
