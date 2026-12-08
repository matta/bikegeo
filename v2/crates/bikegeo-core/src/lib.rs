//! Pure, zero-I/O bicycle geometry, parts, fit-target, and kinematics core.
//!
//! Internal dependency order: each module uses only modules earlier in this list.
//!
//! 1. `error`
//! 2. `units`
//! 3. `provenance`
//! 4. `standards`
//! 5. `geometry`
//! 6. `tree` (generic kinematic tree; uses only `error`, `units`, `geometry`)
//! 7. `features`
//! 8. `mates`
//! 9. `parts`
//! 10. `assembly` (bike mating and assembly rules on top of `tree`)
//! 11. `fit`
//! 12. `bike`
//! 13. `reach`
//! 14. `scene`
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
mod provenance;
mod reach;
mod scene;
mod standards;
mod tree;
mod units;

pub use assembly::{
    Connection, ConnectionKind, FeatureAttachment, GroundPlacement, PartLink, build_bike_tree,
    feature_frame_name, place_on_ground,
};
pub use bike::{
    Build, BuildPlacement, BuildSettings, Frameset, FramesetPlacement, FrontAssembly,
    FrontPlacement, RearAssembly, RearPlacement, StaticTransfer,
};
pub use error::BikeError;
pub use features::{Feature, FeatureKind, FeatureName, Features};
pub use fit::{BrpPosture, FitOutcome, FitTarget, GripOval, HandRelation};
pub use geometry::{
    DynamicWorld, Heading, PartLocal, Point, Pose, Rotation, StaticWorld, Transform, Vector,
    WorldSpace, deflection_over_span, right_triangle_leg,
};
pub use mates::{BoundedSlide, DynamicAngleClamp, LoadDeflection, RigidMate, level_axles};
pub use parts::{
    Fork, ForkSag, ForkSpec, Frame, FrameChart, FrameSpec, Handlebar, HandlebarSpec, LowerBore,
    LowerCup, LowerCupSpec, LowerCupStandard, ReachDimension, Saddle, SaddleMeasurements,
    SaddleSpec, SeatTubeDimension, Seatpost, SeatpostSag, SeatpostSpec, Steerer, Stem, StemSpec,
    UpperHeadsetSpec, WheelSpec, check_cup_fits_bore, check_cup_takes_steerer, check_shis,
    fork_features, frame_features, handlebar_features, lower_cup_features, saddle_features,
    seatpost_clamp_head_features, seatpost_features, stem_features, upper_headset_features,
    wheel_features,
};
pub use provenance::{Provenance, SourceId, Sourced};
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
