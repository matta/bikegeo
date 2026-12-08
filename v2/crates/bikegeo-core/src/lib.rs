//! Pure, zero-I/O bicycle geometry, parts, fit-target, and kinematics core.
//!
//! Internal dependency order: each module uses only modules earlier in this list.
//!
//! 1. `error`
//! 2. `units`
//! 3. `standards`
//! 4. `geometry`
//! 5. `tree` (generic kinematic tree; uses only `error`, `units`, `geometry`)
//! 6. `features`
//! 7. `mates`
//! 8. `parts`
//! 9. `assembly` (bike mating and assembly rules on top of `tree`)
//! 10. `fit`
//! 11. `bike`
//! 12. `reach`
//! 13. `scene`
//!
//! The planned next-phase architecture (parts with features, assemblies, placements) is in
//! `docs/V2_CHARTER.md` section 6.

mod assembly;
mod bike;
mod error;
mod features;
mod fit;
mod geometry;
mod mates;
mod parts;
mod reach;
mod scene;
mod standards;
mod tree;
mod units;

pub use assembly::{
    Connection, ConnectionKind, FeatureAttachment, FitFrame, GroundPlacement, PartLink,
    build_bike_tree, feature_frame_name, fit_frame, place_on_ground,
};
pub use bike::{
    Build, BuildPlacement, BuildSettings, Frameset, FramesetPlacement, FrontAssembly,
    FrontPlacement, RearAssembly, RearPlacement, StaticTransfer,
};
pub use error::BikeError;
pub use features::{EccentricRotationLimits, Feature, FeatureKind, FeatureName, Features};
pub use fit::{BrpPosture, FitOutcome, FitTarget, GripOval, HandRelation};
pub use geometry::{
    DynamicWorld, Heading, PartLocal, Point, Pose, Rotation, StaticWorld, Transform, Vector,
    WorldSpace, deflection_over_span, right_triangle_leg,
};
pub use mates::{BoundedSlide, DynamicAngleClamp, LoadDeflection, RigidMate, level_axles};
pub use parts::{
    BottomBracketSpec, Fork, ForkSag, ForkSpec, Frame, FrameChart, FrameSpec, Handlebar,
    HandlebarSpec, LowerBore, LowerCup, LowerCupSpec, LowerCupStandard, ReachDimension, Saddle,
    SaddleMeasurements, SaddleSpec, SeatTubeDimension, Seatpost, SeatpostSag, SeatpostSpec,
    Steerer, Stem, StemSpec, UpperHeadsetSpec, WheelSpec, bottom_bracket_features,
    check_cup_fits_bore, check_cup_takes_steerer, check_shis, fork_features, frame_features,
    handlebar_features, lower_cup_features, saddle_features, seatpost_clamp_head_features,
    seatpost_features, stem_features, upper_headset_features, wheel_features,
};
pub use reach::{
    BrpArcReach, BrpParallelogram, CockpitReach, CockpitSolution, FIT_BOUND_TOL_MM, FramesetReach,
};
pub use scene::{
    ForkMarker, FrameOverlay, LandmarkMarker, OverlayScene, SagCurve, SagSample,
    SagSensitivityScene,
};
pub use tree::{
    Attachment, Configuration, Joint, JointMotion, JointValue, Link, Placement, Tree, build_tree,
    place,
};
pub use units::{BrpAngle, Deg, LoadState, Mm, SagPct};
