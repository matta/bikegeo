//! Deterministic, zero-dependency SVG renderer for `bike` [`bike::Scene`] and
//! [`bike::Plot`] primitives.
//!
//! Provides box layout, collision-free label placement, and a 4-color CVD-safe
//! palette with no domain math, catalog loading, or scenario logic.

pub mod colors;
pub mod label_layout;

mod box_layout;
mod common;
mod drawable;
mod features;
mod plot;
mod scene;
mod style;
mod svg_writer;

pub use common::LayoutReport;
pub use features::{
    render_feature_view, render_feature_view_with_layout, render_ground_placement,
    render_ground_placement_with_layout, render_tree_placement, render_tree_placement_with_layout,
};
pub use label_layout::LayoutTier;
pub use plot::{render_plot, render_plot_with_layout};
pub use scene::{render_scene, render_scene_with_layout};
