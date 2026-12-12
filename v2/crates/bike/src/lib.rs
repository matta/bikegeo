//! Pure, zero-I/O bicycle geometry, parts, fit-target, and assembly core.
//!
//! Every calculation and diagram primitive lives in the two-dimensional side
//! view (the bicycle's plane of symmetry). This crate owns Layer 1 parametric
//! part specs, features, and sketches plus Layer 2 mating rules, two-wheel
//! ground leveling, inverse kinematics, exact 2D reachability, and generic
//! [`Scene`] / [`Plot`] primitives—with zero file I/O, zero provenance, and
//! zero rider preferences or acceptance tolerances.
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
//! 5. `geometry` (bike world space, [`PlacedPoint`], [`PlacedVector`], and re-exports from `kinematics`)
//! 6. `features`
//! 7. `sketch`
//! 8. `plot`
//! 9. `parts`
//! 10. `assembly` (bike mating and assembly rules on top of `kinematics`)
//! 11. `reach` (tree-derived exact 2D reachability geometry)
//! 12. `fit` (spindle-relative fit targets and tree-based inverse kinematics)
//! 13. `view`
//! 14. `comparison`

mod assembly;
mod comparison;
mod error;
mod features;
mod fit;
mod geometry;
mod load_state;
mod parts;
mod plot;
mod reach;
mod sketch;
mod standards;
mod units;
mod view;

pub use assembly::{
    AssembledBike, BikeLoad, BikeParts, Connection, FeatureAttachment, FitFrame, GroundPlacement,
    HandlingMetrics, PartLink, RearFramesetParts, assemble_bike, assemble_rear_frameset,
    bike_sketches, build_bike_tree, feature_frame_name, fit_frame, handling_metrics,
    neutral_configuration, place_on_ground, rear_frameset_sketches, transfer, transfer_vector,
};
pub use comparison::{
    BottomBracketSetting, FitEnvelopeOverlay, ForkReference, FrameEnvelope, SagCurve, SagSample,
    SagSensitivity, TrialLandmark, TubeSegment, fit_envelope_overlay_view, sag_sensitivity_plot,
};
pub use error::{BikeError, IncompatibleParts};
pub use features::{EccentricRotationLimits, Feature, FeatureKind, FeatureName, Features};
pub use fit::{
    BrpPosture, ClampedRearStep, ClampedSetup, CockpitParts, CockpitSpacerStep, CockpitSweep,
    CockpitSweepIter, FitGoals, FitOutcome, FitSetup, FitTarget, HandRelation, JointMargin,
    RearFitGoals, RearFitOutcome, RearFitStep, RearJointSettings, SetupMeasurements, fit,
    fit_cockpit, fit_rear, sweep_cockpit,
};
pub use geometry::{
    Heading, PartLocal, PlacedPoint, PlacedVector, Point, Pose, Rotation, Transform, Vector, World,
    deflection_over_span, right_triangle_leg,
};
pub use kinematics::{
    Attachment, Configuration, Joint, JointMotion, JointRole, JointValue, KinematicsError, Link,
    Load, Placement, SlideDirection, Tree, build_tree, export_urdf, place, urdf_frame_link_name,
};
pub use load_state::LoadState;
pub use parts::{
    BottomBracketSpec, Fork, ForkSpec, Frame, FrameChart, FrameSpec, Handlebar, HandlebarSpec,
    LowerBore, LowerCup, LowerCupSpec, LowerCupStandard, ReachDimension, Saddle,
    SaddleMeasurements, SaddleSpec, SeatTubeDimension, Seatpost, SeatpostSag, SeatpostSpec,
    Steerer, Stem, StemSpec, UpperHeadsetSpec, WheelSpec, bottom_bracket_features,
    bottom_bracket_sketch, check_cup_fits_bore, check_cup_takes_steerer, check_shis,
    fork_crown_features, fork_crown_sketch, fork_features, fork_lowers_features,
    fork_lowers_sketch, fork_sketch, frame_features, frame_sketch, handlebar_features,
    handlebar_sketch, lower_cup_features, lower_cup_sketch, saddle_features, saddle_sketch,
    seatpost_clamp_head_features, seatpost_clamp_head_sketch, seatpost_cradle_features,
    seatpost_cradle_sketch, seatpost_features, seatpost_shaft_features, seatpost_shaft_sketch,
    seatpost_sketch, stem_features, stem_sketch, upper_headset_features, upper_headset_sketch,
    wheel_features, wheel_sketch,
};
pub use plot::{Plot, PlotAxisSpec, PlotLabel, PlotLayer, PlotPoint, PlotShape};
pub use reach::{
    BrpArcReach, BrpParallelogram, CockpitReach, CockpitStemAxis, CockpitStep,
    FIT_ANGLE_TOLERANCE_DEG, FIT_BOUND_TOLERANCE_MM, MIN_SPACER_STEP,
};
pub use sketch::{LayerStyle, LinkSketches, PartSketch, Shape, StyleRole};
pub use units::{BrpAngle, Deg, Mm, SagPct};
pub use view::{
    ComparisonOverlay, DynamicBikeOverlayEntry, ExplodeOptions, FitTargetOverlay, OverlayAlignment,
    PlacementOverlayEntry, Scene, SceneInset, SceneLabel, SceneLayer, StaticBikeOverlayEntry,
    TargetEllipse, ViewRegion, WorldBounds, assembled_view, compare_bikes_view,
    eccentric_bb_range_overlay, exploded_view, placement_overlay_view, static_dynamic_overlay,
    subtree_view,
};
