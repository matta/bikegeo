//! Deterministic, zero-dependency SVG renderer for `bikegeo-core` scene primitives.

#![expect(missing_docs, reason = "not yet documented")]

pub mod colors;
pub mod label_layout;

mod common;
mod features;
mod overlay;
mod scene;

pub use common::LayoutReport;
pub use features::{
    render_feature_view, render_feature_view_with_layout, render_ground_placement,
    render_ground_placement_with_layout, render_tree_placement, render_tree_placement_with_layout,
};
pub use label_layout::LayoutTier;
pub use overlay::{render_overlay_svg, render_sag_sensitivity_svg};
pub use scene::{render_scene, render_scene_with_layout};
