//! Pure, zero-I/O bicycle geometry, parts, fit-target, and assembly core.
//!
//! Domain-agnostic planar units, geometry, and the kinematic tree live in the
//! [`kinematics`] crate beneath this crate.
//!
//! Internal dependency order: each module uses only modules earlier in this list
//! (and `kinematics`).
//!
//! 1. `load_state`
//! 2. `error`
//! 3. `units` (bike units + re-exports from `kinematics`)
//! 4. `standards`
//! 5. `geometry` (bike world space + re-exports from `kinematics`)
//! 6. `measurement` (load-tagged point and vector measurements)
//! 7. `features`
//! 8. `mates`
//! 9. `parts`
//! 10. `assembly` (bike mating and assembly rules on top of `kinematics`)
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
mod load_state;
mod mates;
mod measurement;
mod parts;
mod reach;
mod scene;
mod standards;
mod units;

pub use assembly::{
    BikeLoad, Connection, FeatureAttachment, FitFrame, GroundPlacement, PartLink, build_bike_tree,
    feature_frame_name, fit_frame, place_on_ground, transfer, transfer_vector,
};
pub use bike::{
    Build, BuildPlacement, BuildSettings, Frameset, FramesetPlacement, FrontAssembly,
    FrontPlacement, RearAssembly, RearPlacement,
};
pub use error::BikeError;
pub use features::{EccentricRotationLimits, Feature, FeatureKind, FeatureName, Features};
pub use fit::{BrpPosture, FitOutcome, FitTarget, GripOval, HandRelation};
pub use geometry::{
    Heading, PartLocal, Point, Pose, Rotation, Transform, Vector, World, deflection_over_span,
    right_triangle_leg,
};
pub use kinematics::{
    Attachment, Configuration, Joint, JointMotion, JointRole, JointValue, KinematicsError, Link,
    Load, Placement, Tree, build_tree, export_urdf, place, urdf_frame_link_name,
};
pub use load_state::LoadState;
pub use mates::{BoundedSlide, DynamicAngleClamp, LoadDeflection, RigidMate, level_axles};
pub use measurement::{Measurement, VectorMeasurement};
pub use parts::{
    BottomBracketSpec, Fork, ForkSag, ForkSpec, Frame, FrameChart, FrameSpec, Handlebar,
    HandlebarSpec, LowerBore, LowerCup, LowerCupSpec, LowerCupStandard, ReachDimension, Saddle,
    SaddleMeasurements, SaddleSpec, SeatTubeDimension, Seatpost, SeatpostSag, SeatpostSpec,
    Steerer, Stem, StemSpec, UpperHeadsetSpec, WheelSpec, bottom_bracket_features,
    check_cup_fits_bore, check_cup_takes_steerer, check_shis, fork_crown_features, fork_features,
    fork_lowers_features, frame_features, handlebar_features, lower_cup_features, saddle_features,
    seatpost_clamp_head_features, seatpost_cradle_features, seatpost_features,
    seatpost_shaft_features, stem_features, upper_headset_features, wheel_features,
};
pub use reach::{
    BrpArcReach, BrpParallelogram, CockpitReach, CockpitSolution, FIT_BOUND_TOL_MM, FramesetReach,
};
pub use scene::{
    ForkMarker, FrameOverlay, LandmarkMarker, OverlayScene, SagCurve, SagSample,
    SagSensitivityScene,
};
pub use units::{BrpAngle, Deg, Mm, SagPct};
