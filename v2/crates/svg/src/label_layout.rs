//! Geometry-aware 2D label placement with automatic Tier 1 → Tier 2 → Tier 4 progression.
//!
//! All coordinates and dimensions in this module are in SVG pixels (`+X` right,
//! `+Y` down). Callers project their geometry into pixel space as [`Obstacle`]s
//! and supply [`Annotation`] anchors; [`layout_labels`] then chooses the
//! highest-clarity tier that fits every annotation cleanly:
//!
//! 1. **Tier 1 (`DirectNearby`):** Full-text labels placed immediately next to
//!    their anchors, always connected by a leader line to `anchor`, with zero
//!    geometry or label overlaps.
//! 2. **Tier 2 (`LetterBadges`):** Compact `A`–`Z` circular badges placed nearby
//!    in scan order with zero overlaps, paired with a separate Key.
//! 3. **Tier 3 (deferred):** Perimeter-rail badge parking is intentionally
//!    deferred unless a real diagram saturates Tier 2.
//! 4. **Tier 4 (`DegradedBackstop`):** Minimum-penalty placement when Tier 2
//!    cannot avoid overlap (for example, adversarial fuzz inputs); never panics
//!    or drops annotations, and reports exact overlap counts so tests fail closed.

use std::cmp::Ordering;

pub use crate::style::measure_text;

// Tier-1 direct pill placement geometry (px). Concentric steps stay tight to
// keep callouts visually attached to their anchors before escalating to Tier-2 badges.
const TIER1_RING_RADII: [f64; 6] = [22.0, 32.0, 46.0, 64.0, 84.0, 106.0];
const TIER1_OBSTACLE_CLEARANCE: f64 = 4.0;

// Tier-2 letter-badge sizing and outer search rings (px). Smaller circular footprints
// allow more rings out to 204 px before falling back to Tier-4 backstop.
const BADGE_SINGLE_CHAR_RADIUS: f64 = 9.0;
const BADGE_WIDE_RADIUS: f64 = 11.5;
const BADGE_SINGLE_CHAR_BOX_SIZE: f64 = 20.0;
const BADGE_WIDE_BOX_SIZE: f64 = 26.0;
const BADGE_RING_RADII: [f64; 9] = [18.0, 28.0, 42.0, 58.0, 78.0, 102.0, 132.0, 166.0, 204.0];
const BADGE_OBSTACLE_CLEARANCE: f64 = 3.0;

// Angular sampling around each anchor and minimum leader visibility gap (px).
const RING_CANDIDATE_ANGLES: usize = 16;
const LEADER_MIN_STUB_GAP: f64 = 1.0;

// Candidate base-cost weights: strongly prefer leaders that stay away from unrelated
// geometry while allowing short exits across local strokes near the anchor itself.
const LOCAL_ANCHOR_OBSTACLE_RADIUS: f64 = 12.0;
const FOREIGN_OBSTACLE_CROSSING_WEIGHT: f64 = 85.0;
const LOCAL_OBSTACLE_CROSSING_WEIGHT: f64 = 4.0;
const OUTWARD_HINT_WEIGHT: f64 = 12.0;

// Pairwise placement constraints and soft crossing penalties in clean MRV search.
const INTER_BOX_GAP: f64 = 3.0;
const LEADER_BOX_CLEARANCE: f64 = 2.0;
const COINCIDENT_ANCHOR_TOL_PX: f64 = 2.0;
const LEADER_CROSSING_PENALTY: f64 = 1500.0;
const PARALLEL_STUB_DOT_THRESHOLD: f64 = 0.96;
const PARALLEL_STUB_PENALTY: f64 = 400.0;

// Bounded search and local-improvement pass caps keep worst-case renders deterministic and fast.
const MRV_MAX_DFS_NODES: usize = 256;
const MRV_MAX_BRANCH_CANDIDATES: usize = 6;
const ONE_OPT_MAX_PASSES: usize = 4;
const TWO_OPT_MAX_PASSES: usize = 2;
const TWO_OPT_CANDIDATE_CAP: usize = 16;

// Tier-4 degraded-backstop grid/ring fallback and lexicographic violation weights.
const BACKSTOP_RING_RADII: [f64; 7] = [7.0, 22.0, 38.0, 56.0, 80.0, 110.0, 150.0];
const BACKSTOP_RING_ANGLES: usize = 12;
const BACKSTOP_GRID_STEPS: usize = 8;
const BACKSTOP_BOX_MARGIN: f64 = 1.0;
const BACKSTOP_OBSTACLE_CLEARANCE: f64 = 2.0;
const BACKSTOP_BADGE_OVERLAP_WEIGHT: f64 = 10_000.0;
const BACKSTOP_LEADER_BOX_WEIGHT: f64 = 2_500.0;
const BACKSTOP_ANCHOR_HIT_WEIGHT: f64 = 2_500.0;
const BACKSTOP_OBSTACLE_HIT_WEIGHT: f64 = 500.0;
const BACKSTOP_LEADER_CROSS_WEIGHT: f64 = 200.0;

/// 2D point in SVG pixel coordinates (`+X` right, `+Y` down).
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct PxPoint {
    /// Horizontal pixel coordinate.
    pub x: f64,
    /// Vertical pixel coordinate.
    pub y: f64,
}

impl PxPoint {
    /// Creates a pixel-space point at `(x, y)`.
    pub const fn new(x: f64, y: f64) -> Self {
        Self { x, y }
    }

    /// Euclidean distance in pixels from `self` to `other`.
    pub fn dist(self, other: Self) -> f64 {
        (self.x - other.x).hypot(self.y - other.y)
    }
}

/// Axis-aligned rectangle in SVG pixel coordinates.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct PxRect {
    /// Left edge (`min x`).
    pub left: f64,
    /// Top edge (`min y`).
    pub top: f64,
    /// Right edge (`max x`).
    pub right: f64,
    /// Bottom edge (`max y`).
    pub bottom: f64,
}

impl PxRect {
    /// Builds a rectangle centered at `center` with size `(width, height)`.
    pub fn from_center_size(center: PxPoint, width: f64, height: f64) -> Self {
        let hw = width / 2.0;
        let hh = height / 2.0;
        Self {
            left: center.x - hw,
            top: center.y - hh,
            right: center.x + hw,
            bottom: center.y + hh,
        }
    }

    /// Rectangle width in pixels.
    pub fn width(self) -> f64 {
        self.right - self.left
    }

    /// Rectangle height in pixels.
    pub fn height(self) -> f64 {
        self.bottom - self.top
    }

    /// Center point of this rectangle.
    pub fn center(self) -> PxPoint {
        PxPoint::new(
            (self.left + self.right) / 2.0,
            (self.top + self.bottom) / 2.0,
        )
    }

    /// Returns a copy expanded outward on all four sides by `margin`.
    pub fn expand(self, margin: f64) -> Self {
        Self {
            left: self.left - margin,
            top: self.top - margin,
            right: self.right + margin,
            bottom: self.bottom + margin,
        }
    }

    /// Returns `true` if `pt` lies inside or on the boundary of `self`.
    pub fn contains_point(self, pt: PxPoint) -> bool {
        pt.x >= self.left && pt.x <= self.right && pt.y >= self.top && pt.y <= self.bottom
    }

    /// Returns `true` if `other` lies completely inside `self`.
    pub fn contains_rect(self, other: Self) -> bool {
        other.left >= self.left
            && other.right <= self.right
            && other.top >= self.top
            && other.bottom <= self.bottom
    }

    /// Returns `true` if `self` and `other` overlap with positive or touching area.
    pub fn intersects(self, other: Self) -> bool {
        self.left <= other.right
            && other.left <= self.right
            && self.top <= other.bottom
            && other.top <= self.bottom
    }

    /// Returns the point inside or on the boundary of `self` nearest to `pt`.
    pub fn closest_point(self, pt: PxPoint) -> PxPoint {
        PxPoint::new(
            pt.x.clamp(self.left, self.right),
            pt.y.clamp(self.top, self.bottom),
        )
    }

    fn corners(self) -> [PxPoint; 4] {
        [
            PxPoint::new(self.left, self.top),
            PxPoint::new(self.right, self.top),
            PxPoint::new(self.right, self.bottom),
            PxPoint::new(self.left, self.bottom),
        ]
    }
}

/// Whether a closed obstacle blocks only its boundary stroke or its interior as well.
#[derive(Copy, Clone, Debug, PartialEq, Eq)]
pub enum FillMode {
    /// Only the perimeter stroke blocks labels (such as wheel tires and rims).
    Hollow,
    /// Both perimeter and interior block labels (such as marker dots and solid bodies).
    Filled,
}

/// Physical geometry obstacle in SVG pixel space that placed labels must avoid.
#[derive(Clone, Debug, PartialEq)]
pub enum Obstacle {
    /// Line segment with half-stroke width.
    Segment {
        /// First endpoint.
        a: PxPoint,
        /// Second endpoint.
        b: PxPoint,
        /// Half of the rendered stroke width in pixels.
        half_width: f64,
    },
    /// Circle or hollow ring.
    Circle {
        /// Center in pixel coordinates.
        center: PxPoint,
        /// Radius in pixels.
        radius: f64,
        /// Half of the rendered stroke width in pixels.
        stroke_half_width: f64,
        /// Whether the interior disk is filled or open.
        fill: FillMode,
    },
    /// Closed polygon or polyline barrier.
    Polygon {
        /// Ordered polygon vertices in pixel coordinates.
        vertices: Vec<PxPoint>,
        /// Half of the rendered stroke width in pixels.
        stroke_half_width: f64,
        /// Whether the polygon interior blocks labels.
        fill: FillMode,
    },
}

/// Approximates a circular arc in SVG pixel coordinates as short [`Obstacle::Segment`]s.
///
/// `start_rad` and `sweep_rad` follow SVG pixel orientation (`+X` right, `+Y` down).
pub fn arc_obstacles(
    center: PxPoint,
    radius: f64,
    start_rad: f64,
    sweep_rad: f64,
    half_width: f64,
) -> Vec<Obstacle> {
    if !center.x.is_finite()
        || !center.y.is_finite()
        || !radius.is_finite()
        || !start_rad.is_finite()
        || !sweep_rad.is_finite()
        || !half_width.is_finite()
        || radius <= 1e-6
        || sweep_rad.abs() <= 1e-6
        || half_width < 0.0
    {
        return Vec::new();
    }
    let clamped_sweep = sweep_rad.clamp(-std::f64::consts::TAU, std::f64::consts::TAU);
    let steps = ((clamped_sweep.abs() / (10.0_f64.to_radians())).ceil() as usize).clamp(2, 36);
    let mut out = Vec::with_capacity(steps);
    let mut prev = PxPoint::new(
        center.x + radius * start_rad.cos(),
        center.y + radius * start_rad.sin(),
    );
    for i in 1..=steps {
        let angle = start_rad + clamped_sweep * (i as f64 / steps as f64);
        let next = PxPoint::new(
            center.x + radius * angle.cos(),
            center.y + radius * angle.sin(),
        );
        out.push(Obstacle::Segment {
            a: prev,
            b: next,
            half_width,
        });
        prev = next;
    }
    out
}

/// Returns `true` when `rect` expanded by `clearance` intersects `obstacle`.
pub fn rect_intersects_obstacle(rect: PxRect, obstacle: &Obstacle, clearance: f64) -> bool {
    match obstacle {
        Obstacle::Segment { a, b, half_width } => {
            let expanded = rect.expand(clearance + half_width);
            segment_intersects_rect(*a, *b, expanded)
        }
        Obstacle::Circle {
            center,
            radius,
            stroke_half_width,
            fill,
        } => {
            let expanded = rect.expand(clearance + stroke_half_width);
            let min_dist = center.dist(expanded.closest_point(*center));
            match fill {
                FillMode::Filled => min_dist <= *radius,
                FillMode::Hollow => {
                    let max_dist = expanded
                        .corners()
                        .into_iter()
                        .map(|corner| center.dist(corner))
                        .fold(0.0_f64, f64::max);
                    min_dist <= *radius && max_dist >= *radius
                }
            }
        }
        Obstacle::Polygon {
            vertices,
            stroke_half_width,
            fill,
        } => {
            if vertices.len() < 2 {
                return false;
            }
            let expanded = rect.expand(clearance + stroke_half_width);
            let edge_count = if vertices.len() == 2 {
                1
            } else {
                vertices.len()
            };
            for i in 0..edge_count {
                let a = vertices[i];
                let b = vertices[(i + 1) % vertices.len()];
                if segment_intersects_rect(a, b, expanded) {
                    return true;
                }
            }
            if *fill == FillMode::Filled && vertices.len() >= 3 {
                if vertices.iter().any(|&v| expanded.contains_point(v)) {
                    return true;
                }
                if point_in_polygon(expanded.center(), vertices)
                    || expanded
                        .corners()
                        .into_iter()
                        .any(|c| point_in_polygon(c, vertices))
                {
                    return true;
                }
            }
            false
        }
    }
}

fn point_to_obstacle_dist(pt: PxPoint, obstacle: &Obstacle) -> f64 {
    match obstacle {
        Obstacle::Segment { a, b, half_width } => {
            (point_to_segment_dist(pt, *a, *b) - *half_width).max(0.0)
        }
        Obstacle::Circle {
            center,
            radius,
            stroke_half_width,
            fill,
        } => match fill {
            FillMode::Filled => (pt.dist(*center) - (*radius + *stroke_half_width)).max(0.0),
            FillMode::Hollow => ((pt.dist(*center) - *radius).abs() - *stroke_half_width).max(0.0),
        },
        Obstacle::Polygon {
            vertices,
            stroke_half_width,
            fill,
        } => {
            if vertices.len() < 2 {
                return f64::INFINITY;
            }
            if *fill == FillMode::Filled && vertices.len() >= 3 && point_in_polygon(pt, vertices) {
                return 0.0;
            }
            let edge_count = if vertices.len() == 2 {
                1
            } else {
                vertices.len()
            };
            let mut min_edge_dist = f64::INFINITY;
            for i in 0..edge_count {
                let a = vertices[i];
                let b = vertices[(i + 1) % vertices.len()];
                min_edge_dist = min_edge_dist.min(point_to_segment_dist(pt, a, b));
            }
            (min_edge_dist - *stroke_half_width).max(0.0)
        }
    }
}

fn orient(a: PxPoint, b: PxPoint, c: PxPoint) -> f64 {
    (b.x - a.x) * (c.y - a.y) - (b.y - a.y) * (c.x - a.x)
}

fn on_collinear_segment(a: PxPoint, b: PxPoint, c: PxPoint) -> bool {
    const EPS: f64 = 1e-9;
    c.x >= a.x.min(b.x) - EPS
        && c.x <= a.x.max(b.x) + EPS
        && c.y >= a.y.min(b.y) - EPS
        && c.y <= a.y.max(b.y) + EPS
}

fn segments_intersect_inclusive(a1: PxPoint, a2: PxPoint, b1: PxPoint, b2: PxPoint) -> bool {
    if a1.x.max(a2.x) < b1.x.min(b2.x)
        || b1.x.max(b2.x) < a1.x.min(a2.x)
        || a1.y.max(a2.y) < b1.y.min(b2.y)
        || b1.y.max(b2.y) < a1.y.min(a2.y)
    {
        return false;
    }
    let o1 = orient(a1, a2, b1);
    let o2 = orient(a1, a2, b2);
    let o3 = orient(b1, b2, a1);
    let o4 = orient(b1, b2, a2);
    const EPS: f64 = 1e-9;
    if ((o1 > EPS && o2 < -EPS) || (o1 < -EPS && o2 > EPS))
        && ((o3 > EPS && o4 < -EPS) || (o3 < -EPS && o4 > EPS))
    {
        return true;
    }
    (o1.abs() <= EPS && on_collinear_segment(a1, a2, b1))
        || (o2.abs() <= EPS && on_collinear_segment(a1, a2, b2))
        || (o3.abs() <= EPS && on_collinear_segment(b1, b2, a1))
        || (o4.abs() <= EPS && on_collinear_segment(b1, b2, a2))
}

/// Returns `true` when open interiors of segments `(a1, a2)` and `(b1, b2)` strictly cross.
fn segments_properly_cross(a1: PxPoint, a2: PxPoint, b1: PxPoint, b2: PxPoint) -> bool {
    const EPS: f64 = 1e-6;
    let o1 = orient(a1, a2, b1);
    let o2 = orient(a1, a2, b2);
    let o3 = orient(b1, b2, a1);
    let o4 = orient(b1, b2, a2);
    ((o1 > EPS && o2 < -EPS) || (o1 < -EPS && o2 > EPS))
        && ((o3 > EPS && o4 < -EPS) || (o3 < -EPS && o4 > EPS))
}

fn segment_intersects_rect(a: PxPoint, b: PxPoint, rect: PxRect) -> bool {
    if a.x.max(b.x) < rect.left
        || a.x.min(b.x) > rect.right
        || a.y.max(b.y) < rect.top
        || a.y.min(b.y) > rect.bottom
    {
        return false;
    }
    if rect.contains_point(a) || rect.contains_point(b) {
        return true;
    }
    let [tl, tr, br, bl] = rect.corners();
    segments_intersect_inclusive(a, b, tl, tr)
        || segments_intersect_inclusive(a, b, tr, br)
        || segments_intersect_inclusive(a, b, br, bl)
        || segments_intersect_inclusive(a, b, bl, tl)
}

fn point_in_polygon(pt: PxPoint, vertices: &[PxPoint]) -> bool {
    let mut inside = false;
    let n = vertices.len();
    for i in 0..n {
        let a = vertices[i];
        let b = vertices[(i + 1) % n];
        let crosses_y = (a.y > pt.y) != (b.y > pt.y);
        if crosses_y {
            let x_cross = a.x + (pt.y - a.y) * (b.x - a.x) / (b.y - a.y);
            if pt.x < x_cross {
                inside = !inside;
            }
        }
    }
    inside
}

fn point_to_segment_dist(pt: PxPoint, a: PxPoint, b: PxPoint) -> f64 {
    let dx = b.x - a.x;
    let dy = b.y - a.y;
    let len_sq = dx * dx + dy * dy;
    if len_sq <= 1e-12 {
        return pt.dist(a);
    }
    let t = (((pt.x - a.x) * dx + (pt.y - a.y) * dy) / len_sq).clamp(0.0, 1.0);
    pt.dist(PxPoint::new(a.x + t * dx, a.y + t * dy))
}

fn leader_crosses_obstacle(anchor: PxPoint, end: PxPoint, obstacle: &Obstacle) -> bool {
    const ANCHOR_EXEMPT_PX: f64 = 6.0;
    let len = anchor.dist(end);
    if len <= ANCHOR_EXEMPT_PX + 1.0 {
        return false;
    }
    let t = ANCHOR_EXEMPT_PX / len;
    let start = PxPoint::new(
        anchor.x + (end.x - anchor.x) * t,
        anchor.y + (end.y - anchor.y) * t,
    );
    match obstacle {
        Obstacle::Segment { a, b, .. } => segments_intersect_inclusive(start, end, *a, *b),
        Obstacle::Circle {
            center,
            radius,
            stroke_half_width,
            fill,
        } => {
            let min_d = point_to_segment_dist(*center, start, end);
            match fill {
                FillMode::Filled => min_d <= *radius + *stroke_half_width,
                FillMode::Hollow => {
                    let max_d = start.dist(*center).max(end.dist(*center));
                    min_d <= *radius + *stroke_half_width && max_d >= *radius - *stroke_half_width
                }
            }
        }
        Obstacle::Polygon {
            vertices,
            fill,
            stroke_half_width: _,
        } => {
            if vertices.len() < 2 {
                return false;
            }
            let edge_count = if vertices.len() == 2 {
                1
            } else {
                vertices.len()
            };
            for i in 0..edge_count {
                let a = vertices[i];
                let b = vertices[(i + 1) % vertices.len()];
                if segments_intersect_inclusive(start, end, a, b) {
                    return true;
                }
            }
            *fill == FillMode::Filled
                && vertices.len() >= 3
                && (point_in_polygon(start, vertices) || point_in_polygon(end, vertices))
        }
    }
}

/// Converts a zero-based badge index into uppercase Excel-style letters (`A`..`Z`, `AA`, ...).
pub fn badge_label(mut index: usize) -> String {
    let mut chars = Vec::new();
    loop {
        let rem = index % 26;
        chars.push((b'A' + rem as u8) as char);
        if index < 26 {
            break;
        }
        index = index / 26 - 1;
    }
    chars.into_iter().rev().collect()
}

/// Input annotation to be placed cleanly in SVG pixel space.
#[derive(Clone, Debug, PartialEq)]
pub struct Annotation {
    /// Physical anchor position on the drawing in pixel coordinates.
    pub anchor: PxPoint,
    /// Concise primary label (displayed on the diagram in Tier 1 and in the Key in Tier 2).
    pub title: String,
    /// Optional extra coordinates or details placed in the Tier 2 Key.
    pub detail: Option<String>,
    /// Hex stroke/accent color for the label or badge.
    pub color: &'static str,
    /// Optional point away from which labels are preferred to extend (e.g. drawing centroid).
    pub outward_hint: Option<PxPoint>,
}

/// Which placement tier succeeded across all annotations in the diagram.
#[derive(Copy, Clone, Debug, PartialEq, Eq)]
pub enum LayoutTier {
    /// Diagram had no annotations to place.
    Empty,
    /// Tier 1: every full-text label placed nearby with zero overlaps.
    DirectNearby,
    /// Tier 2: every compact `A`–`Z` badge placed nearby with zero overlaps (paired with Key).
    LetterBadges,
    /// Tier 4: minimum-penalty backstop when Tier 2 could not place every badge overlap-free.
    DegradedBackstop,
}

/// Solved screen placement for one [`Annotation`].
#[derive(Clone, Debug, PartialEq)]
pub struct PlacedAnnotation {
    /// Index of the source [`Annotation`] in the input slice.
    pub index: usize,
    /// Assigned badge letters (`A`, `B`, ...) in Tier 2 / Tier 4, or `None` in Tier 1.
    pub badge: Option<String>,
    /// Physical anchor on the drawing.
    pub anchor: PxPoint,
    /// Final bounding box in pixel coordinates.
    pub box_rect: PxRect,
    /// Leader endpoint on `box_rect` connecting `anchor` to the box, or `None` when
    /// `anchor` lies within `1.0 px` of `box_rect` (such as inside a Tier 4 backstop box).
    pub leader_end: Option<PxPoint>,
    /// Primary label text.
    pub title: String,
    /// Optional detail string for Key rendering.
    pub detail: Option<String>,
    /// Stroke/accent color.
    pub color: &'static str,
}

/// Complete placement result returned by [`layout_labels`] and [`layout_badges`].
#[derive(Clone, Debug, PartialEq)]
pub struct LayoutResult {
    /// Selected placement tier.
    pub tier: LayoutTier,
    /// Placed annotations, sorted deterministically by badge/order.
    pub placed: Vec<PlacedAnnotation>,
    /// Total pairwise label-label plus label-obstacle intersections (always `0` outside Tier 4).
    pub overlap_count: usize,
    /// Number of placed label boxes intersected by another annotation's leader segment (always `0` outside Tier 4).
    pub leader_box_overlaps: usize,
    /// Number of pairwise leader-line crossings among placed annotations.
    pub leader_crossings: usize,
}

/// Controls what text content Tier 1 (`DirectNearby`) places inside on-diagram pills.
#[derive(Copy, Clone, Debug, PartialEq, Eq)]
pub enum Tier1Content {
    /// Render only [`Annotation::title`] inside Tier 1 pills; keep [`Annotation::detail`] for the Tier 2 Key.
    TitleOnly,
    /// Render [`Annotation::title`] and optional [`Annotation::detail`] as a two-line Tier 1 pill when it fits.
    TitleAndDetail,
}

/// Places all `annotations` inside `bounds` avoiding `obstacles`, trying Tier 1 (`DirectNearby`)
/// with `TitleOnly` labels first and falling back to Tier 2 (`LetterBadges`) and Tier 4 (`DegradedBackstop`).
pub fn layout_labels(
    bounds: PxRect,
    obstacles: &[Obstacle],
    annotations: &[Annotation],
) -> LayoutResult {
    layout_labels_with_content(bounds, obstacles, annotations, Tier1Content::TitleOnly)
}

/// Places all `annotations` inside `bounds` avoiding `obstacles`, trying Tier 1 (`DirectNearby`)
/// sized according to `tier1_content` first and falling back to Tier 2 (`LetterBadges`) and Tier 4
/// (`DegradedBackstop`).
pub fn layout_labels_with_content(
    bounds: PxRect,
    obstacles: &[Obstacle],
    annotations: &[Annotation],
    tier1_content: Tier1Content,
) -> LayoutResult {
    layout_labels_with_badge_offset(bounds, obstacles, annotations, tier1_content, 0)
}

/// Like [`layout_labels_with_content`], but starts Tier 2/4 badge numbering at `badge_start_index`
/// so multi-panel diagrams (such as main + inset views) allocate wide `AA`+ boxes during placement.
pub(crate) fn layout_labels_with_badge_offset(
    bounds: PxRect,
    obstacles: &[Obstacle],
    annotations: &[Annotation],
    tier1_content: Tier1Content,
    badge_start_index: usize,
) -> LayoutResult {
    if annotations.is_empty() {
        return LayoutResult {
            tier: LayoutTier::Empty,
            placed: Vec::new(),
            overlap_count: 0,
            leader_box_overlaps: 0,
            leader_crossings: 0,
        };
    }

    if let Some(direct) = try_tier1_direct(bounds, obstacles, annotations, tier1_content) {
        return direct;
    }

    layout_badges_from(bounds, obstacles, annotations, badge_start_index)
}

/// Returns the visual SVG radius (px) for single- vs. multi-character circular badges.
pub(crate) fn badge_circle_radius(badge: &str) -> f64 {
    if badge.len() <= 1 {
        BADGE_SINGLE_CHAR_RADIUS
    } else {
        BADGE_WIDE_RADIUS
    }
}

/// Places all `annotations` inside `bounds` avoiding `obstacles`, forcing Tier 2
/// (`LetterBadges`) with Tier 4 (`DegradedBackstop`) fallback and bypassing Tier 1.
pub fn layout_badges(
    bounds: PxRect,
    obstacles: &[Obstacle],
    annotations: &[Annotation],
) -> LayoutResult {
    layout_badges_from(bounds, obstacles, annotations, 0)
}

pub(crate) fn layout_badges_from(
    bounds: PxRect,
    obstacles: &[Obstacle],
    annotations: &[Annotation],
    start_index: usize,
) -> LayoutResult {
    if annotations.is_empty() {
        return LayoutResult {
            tier: LayoutTier::Empty,
            placed: Vec::new(),
            overlap_count: 0,
            leader_box_overlaps: 0,
            leader_crossings: 0,
        };
    }

    let mut order: Vec<usize> = (0..annotations.len()).collect();
    order.sort_by(|&a, &b| {
        annotations[a]
            .anchor
            .x
            .total_cmp(&annotations[b].anchor.x)
            .then_with(|| annotations[a].anchor.y.total_cmp(&annotations[b].anchor.y))
            .then_with(|| a.cmp(&b))
    });

    let items: Vec<CandidateItem> = order
        .iter()
        .enumerate()
        .map(|(badge_idx, &orig_idx)| {
            let ann = &annotations[orig_idx];
            let badge = badge_label(start_index + badge_idx);
            let r = badge_circle_radius(&badge);
            let size = if badge.len() <= 1 {
                BADGE_SINGLE_CHAR_BOX_SIZE
            } else {
                BADGE_WIDE_BOX_SIZE
            };
            let width = size;
            let height = size;
            let candidates = generate_ring_candidates(
                bounds,
                obstacles,
                ann,
                RingSpec {
                    width,
                    height,
                    clearance: BADGE_OBSTACLE_CLEARANCE,
                    ring_radii: &BADGE_RING_RADII,
                    badge_radius: Some(r),
                },
            );
            CandidateItem {
                orig_idx,
                badge: Some(badge),
                badge_radius: Some(r),
                width,
                height,
                candidates,
            }
        })
        .collect();

    if let Some(mut placed) = solve_clean_mrv(annotations, &items) {
        placed.sort_by_key(|p| {
            order
                .iter()
                .position(|&idx| idx == p.index)
                .unwrap_or(p.index)
        });
        let leader_crossings = count_leader_crossings(&placed);
        return LayoutResult {
            tier: LayoutTier::LetterBadges,
            placed,
            overlap_count: 0,
            leader_box_overlaps: 0,
            leader_crossings,
        };
    }

    solve_degraded_backstop(bounds, obstacles, annotations, &items, &order)
}

struct CandidateItem {
    orig_idx: usize,
    badge: Option<String>,
    badge_radius: Option<f64>,
    width: f64,
    height: f64,
    candidates: Vec<CandidateBox>,
}

#[derive(Copy, Clone)]
struct CandidateBox {
    rect: PxRect,
    leader_end: Option<PxPoint>,
    base_cost: f64,
}

fn try_tier1_direct(
    bounds: PxRect,
    obstacles: &[Obstacle],
    annotations: &[Annotation],
    tier1_content: Tier1Content,
) -> Option<LayoutResult> {
    let mut items = Vec::with_capacity(annotations.len());
    for (idx, ann) in annotations.iter().enumerate() {
        let (width, height) = match (tier1_content, ann.detail.as_deref()) {
            (Tier1Content::TitleOnly, _) => crate::style::PILL_TITLE.measure_box(&ann.title),
            (Tier1Content::TitleAndDetail, Some(detail)) => {
                let (tw, th) = crate::style::PILL_TWO_LINE_TITLE.measure(&ann.title);
                let (dw, dh) = crate::style::PILL_DETAIL.measure(detail);
                (
                    tw.max(dw) + 2.0 * crate::style::PILL_DETAIL.pad_x,
                    th + dh + 2.0 * crate::style::PILL_DETAIL.pad_y,
                )
            }
            (Tier1Content::TitleAndDetail, None) => {
                crate::style::PILL_TWO_LINE_TITLE.measure_box(&ann.title)
            }
        };
        let candidates = generate_ring_candidates(
            bounds,
            obstacles,
            ann,
            RingSpec {
                width,
                height,
                clearance: TIER1_OBSTACLE_CLEARANCE,
                ring_radii: &TIER1_RING_RADII,
                badge_radius: None,
            },
        );
        if candidates.is_empty() {
            return None;
        }
        items.push(CandidateItem {
            orig_idx: idx,
            badge: None,
            badge_radius: None,
            width,
            height,
            candidates,
        });
    }

    let mut placed = solve_clean_mrv(annotations, &items)?;
    placed.sort_by_key(|p| p.index);
    let leader_crossings = count_leader_crossings(&placed);
    Some(LayoutResult {
        tier: LayoutTier::DirectNearby,
        placed,
        overlap_count: 0,
        leader_box_overlaps: 0,
        leader_crossings,
    })
}

struct RingSpec<'a> {
    width: f64,
    height: f64,
    clearance: f64,
    ring_radii: &'a [f64],
    badge_radius: Option<f64>,
}

fn generate_ring_candidates(
    bounds: PxRect,
    obstacles: &[Obstacle],
    ann: &Annotation,
    spec: RingSpec<'_>,
) -> Vec<CandidateBox> {
    let hw = spec.width / 2.0;
    let hh = spec.height / 2.0;
    let mut out = Vec::new();
    for &ring_dist in spec.ring_radii {
        for step in 0..RING_CANDIDATE_ANGLES {
            let angle = (step as f64) * std::f64::consts::TAU / (RING_CANDIDATE_ANGLES as f64);
            let (sin, cos) = angle.sin_cos();
            // Offset by half-extents toward the quadrant (or cardinal edge when axis-aligned) so
            // the nearest edge or corner lies at exact Euclidean distance `ring_dist` along
            // `angle`, keeping diagonal leaders full-length even on wide label pills.
            let offset_x = if cos.abs() < 1e-6 {
                0.0
            } else {
                cos.signum() * hw
            };
            let offset_y = if sin.abs() < 1e-6 {
                0.0
            } else {
                sin.signum() * hh
            };
            let center = PxPoint::new(
                ann.anchor.x + cos * ring_dist + offset_x,
                ann.anchor.y + sin * ring_dist + offset_y,
            );
            let rect = PxRect::from_center_size(center, spec.width, spec.height);
            if !bounds.contains_rect(rect) {
                continue;
            }
            if obstacles
                .iter()
                .any(|obs| rect_intersects_obstacle(rect, obs, spec.clearance))
            {
                continue;
            }
            let leader_end = leader_endpoint(ann.anchor, rect, spec.badge_radius);
            let base_cost = candidate_base_cost(ann, rect, obstacles, leader_end);
            out.push(CandidateBox {
                rect,
                leader_end,
                base_cost,
            });
        }
    }
    out.sort_by(|a, b| a.base_cost.total_cmp(&b.base_cost));
    out
}

fn leader_endpoint(anchor: PxPoint, rect: PxRect, badge_radius: Option<f64>) -> Option<PxPoint> {
    if let Some(r) = badge_radius {
        let c = rect.center();
        let d = anchor.dist(c);
        return if d > r + LEADER_MIN_STUB_GAP {
            Some(PxPoint::new(
                c.x - (c.x - anchor.x) / d * r,
                c.y - (c.y - anchor.y) / d * r,
            ))
        } else {
            None
        };
    }
    let closest = rect.closest_point(anchor);
    if anchor.dist(closest) > LEADER_MIN_STUB_GAP {
        Some(closest)
    } else {
        None
    }
}

fn candidate_base_cost(
    ann: &Annotation,
    rect: PxRect,
    obstacles: &[Obstacle],
    leader_end: Option<PxPoint>,
) -> f64 {
    let edge_dist = leader_end.map_or_else(
        || ann.anchor.dist(rect.closest_point(ann.anchor)),
        |end| ann.anchor.dist(end),
    );
    let (foreign_crossings, local_crossings) = if let Some(end) = leader_end {
        let mut foreign = 0.0;
        let mut local = 0.0;
        for obs in obstacles {
            if leader_crosses_obstacle(ann.anchor, end, obs) {
                if point_to_obstacle_dist(ann.anchor, obs) <= LOCAL_ANCHOR_OBSTACLE_RADIUS {
                    local += 1.0;
                } else {
                    foreign += 1.0;
                }
            }
        }
        (foreign, local)
    } else {
        (0.0, 0.0)
    };
    let outward_penalty = if let Some(hint) = ann.outward_hint {
        let hint_len = ann.anchor.dist(hint);
        let box_center = rect.center();
        let dir_len = ann.anchor.dist(box_center);
        if hint_len > 1e-6 && dir_len > 1e-6 {
            let hx = (ann.anchor.x - hint.x) / hint_len;
            let hy = (ann.anchor.y - hint.y) / hint_len;
            let bx = (box_center.x - ann.anchor.x) / dir_len;
            let by = (box_center.y - ann.anchor.y) / dir_len;
            // Dot product = +1 when extending away from hint, -1 when extending inward.
            (1.0 - (hx * bx + hy * by)) * OUTWARD_HINT_WEIGHT
        } else {
            0.0
        }
    } else {
        0.0
    };
    edge_dist
        + FOREIGN_OBSTACLE_CROSSING_WEIGHT * foreign_crossings
        + LOCAL_OBSTACLE_CROSSING_WEIGHT * local_crossings
        + outward_penalty
}

fn candidate_interaction_cost(
    anchor: PxPoint,
    cand: CandidateBox,
    others: &[Option<(PxPoint, PxRect, Option<PxPoint>)>],
    skip_idx: usize,
) -> Option<f64> {
    let box_pad = cand.rect.expand(INTER_BOX_GAP);
    let my_end = cand.leader_end;
    let mut crossing_cost = 0.0;
    for (j, slot) in others.iter().enumerate() {
        if j == skip_idx {
            continue;
        }
        let Some((other_anchor, other_rect, other_end)) = *slot else {
            continue;
        };
        if box_pad.intersects(other_rect) {
            return None;
        }
        if box_pad.contains_point(other_anchor)
            || other_rect.expand(INTER_BOX_GAP).contains_point(anchor)
        {
            return None;
        }
        if let Some(e1) = my_end
            && segment_intersects_rect(anchor, e1, other_rect.expand(LEADER_BOX_CLEARANCE))
        {
            return None;
        }
        if let Some(e2) = other_end
            && segment_intersects_rect(other_anchor, e2, cand.rect.expand(LEADER_BOX_CLEARANCE))
        {
            return None;
        }
        if let (Some(e1), Some(e2)) = (my_end, other_end) {
            if anchor.dist(other_anchor) > COINCIDENT_ANCHOR_TOL_PX {
                if segments_properly_cross(anchor, e1, other_anchor, e2)
                    || segments_intersect_inclusive(anchor, e1, other_anchor, e2)
                {
                    crossing_cost += LEADER_CROSSING_PENALTY;
                }
            } else {
                let len1 = anchor.dist(e1);
                let len2 = other_anchor.dist(e2);
                if len1 > 1e-6 && len2 > 1e-6 {
                    let dot = ((e1.x - anchor.x) * (e2.x - other_anchor.x)
                        + (e1.y - anchor.y) * (e2.y - other_anchor.y))
                        / (len1 * len2);
                    if dot > PARALLEL_STUB_DOT_THRESHOLD {
                        crossing_cost += PARALLEL_STUB_PENALTY;
                    }
                }
            }
        }
    }
    Some(cand.base_cost + crossing_cost)
}

struct DfsContext<'a> {
    annotations: &'a [Annotation],
    items: &'a [CandidateItem],
    nodes_visited: usize,
}

fn search_mrv(
    ctx: &mut DfsContext<'_>,
    chosen: &mut [Option<(PxPoint, PxRect, Option<PxPoint>)>],
    chosen_cands: &mut [Option<usize>],
) -> bool {
    if chosen_cands.iter().all(Option::is_some) {
        return true;
    }
    if ctx.nodes_visited >= MRV_MAX_DFS_NODES {
        return false;
    }
    ctx.nodes_visited += 1;

    // Pick the unplaced item with the fewest remaining collision-free candidates (MRV).
    let mut best_slot = None;
    let mut best_valid: Vec<(f64, usize)> = Vec::new();
    for (slot_idx, item) in ctx.items.iter().enumerate() {
        if chosen[slot_idx].is_some() {
            continue;
        }
        let anchor = ctx.annotations[item.orig_idx].anchor;
        let mut valid: Vec<(f64, usize)> = item
            .candidates
            .iter()
            .enumerate()
            .filter_map(|(c_idx, &cand)| {
                candidate_interaction_cost(anchor, cand, chosen, slot_idx).map(|cost| (cost, c_idx))
            })
            .collect();
        if valid.is_empty() {
            return false;
        }
        valid.sort_by(|a, b| a.0.total_cmp(&b.0).then_with(|| a.1.cmp(&b.1)));
        if best_slot.is_none() || valid.len() < best_valid.len() {
            best_slot = Some(slot_idx);
            best_valid = valid;
        }
    }

    let Some(slot) = best_slot else {
        return true;
    };
    let anchor = ctx.annotations[ctx.items[slot].orig_idx].anchor;
    for (_, cand_idx) in best_valid.into_iter().take(MRV_MAX_BRANCH_CANDIDATES) {
        let cand = ctx.items[slot].candidates[cand_idx];
        chosen[slot] = Some((anchor, cand.rect, cand.leader_end));
        chosen_cands[slot] = Some(cand_idx);
        if search_mrv(ctx, chosen, chosen_cands) {
            return true;
        }
        chosen[slot] = None;
        chosen_cands[slot] = None;
    }
    false
}

fn solve_clean_mrv(
    annotations: &[Annotation],
    items: &[CandidateItem],
) -> Option<Vec<PlacedAnnotation>> {
    let n = items.len();
    let mut chosen: Vec<Option<(PxPoint, PxRect, Option<PxPoint>)>> = vec![None; n];
    let mut chosen_cands: Vec<Option<usize>> = vec![None; n];

    let mut ctx = DfsContext {
        annotations,
        items,
        nodes_visited: 0,
    };
    if !search_mrv(&mut ctx, &mut chosen, &mut chosen_cands) {
        return None;
    }

    // 1-opt local refinement passes to untangle any crossing leaders or tighten distances.
    for _pass in 0..ONE_OPT_MAX_PASSES {
        let mut improved = false;
        for (slot_idx, item) in items.iter().enumerate() {
            let anchor = annotations[item.orig_idx].anchor;
            let cur_idx = chosen_cands[slot_idx]?;
            let mut best_idx = cur_idx;
            let mut best_cost =
                candidate_interaction_cost(anchor, item.candidates[cur_idx], &chosen, slot_idx)
                    .unwrap_or(f64::INFINITY);
            for (c_idx, &cand) in item.candidates.iter().enumerate() {
                if let Some(cost) = candidate_interaction_cost(anchor, cand, &chosen, slot_idx)
                    && cost + 1e-6 < best_cost
                {
                    best_cost = cost;
                    best_idx = c_idx;
                }
            }
            if best_idx != cur_idx {
                let best_cand = item.candidates[best_idx];
                chosen_cands[slot_idx] = Some(best_idx);
                chosen[slot_idx] = Some((anchor, best_cand.rect, best_cand.leader_end));
                improved = true;
            }
        }
        if !improved {
            break;
        }
    }

    // Lightweight 2-opt pairwise untangler for any remaining crossing leader pair.
    for _pass in 0..TWO_OPT_MAX_PASSES {
        let mut improved = false;
        for i in 0..n {
            for j in (i + 1)..n {
                let Some((a_i, _, Some(e_i))) = chosen[i] else {
                    continue;
                };
                let Some((a_j, _, Some(e_j))) = chosen[j] else {
                    continue;
                };
                if !segments_properly_cross(a_i, e_i, a_j, e_j) {
                    continue;
                }

                let saved_i = chosen[i];
                let saved_j = chosen[j];
                let orig_ci = chosen_cands[i]?;
                let orig_cj = chosen_cands[j]?;

                chosen[i] = None;
                chosen[j] = None;
                let orig_cost_i =
                    candidate_interaction_cost(a_i, items[i].candidates[orig_ci], &chosen, i)
                        .unwrap_or(f64::INFINITY);
                chosen[i] = saved_i;
                let orig_cost_j =
                    candidate_interaction_cost(a_j, items[j].candidates[orig_cj], &chosen, j)
                        .unwrap_or(f64::INFINITY);
                chosen[i] = None;

                let mut best_pair: Option<(usize, usize)> = None;
                let mut best_pair_cost = orig_cost_i + orig_cost_j;
                for (ci, &cand_i) in items[i]
                    .candidates
                    .iter()
                    .enumerate()
                    .take(TWO_OPT_CANDIDATE_CAP)
                {
                    let Some(cost_i) = candidate_interaction_cost(a_i, cand_i, &chosen, i) else {
                        continue;
                    };
                    if cost_i >= best_pair_cost {
                        continue;
                    }
                    chosen[i] = Some((a_i, cand_i.rect, cand_i.leader_end));
                    for (cj, &cand_j) in items[j]
                        .candidates
                        .iter()
                        .enumerate()
                        .take(TWO_OPT_CANDIDATE_CAP)
                    {
                        if let Some(cost_j) = candidate_interaction_cost(a_j, cand_j, &chosen, j)
                            && cost_i + cost_j + 1e-6 < best_pair_cost
                        {
                            best_pair_cost = cost_i + cost_j;
                            best_pair = Some((ci, cj));
                        }
                    }
                    chosen[i] = None;
                }

                if let Some((new_ci, new_cj)) = best_pair {
                    let ci_box = items[i].candidates[new_ci];
                    let cj_box = items[j].candidates[new_cj];
                    chosen_cands[i] = Some(new_ci);
                    chosen_cands[j] = Some(new_cj);
                    chosen[i] = Some((a_i, ci_box.rect, ci_box.leader_end));
                    chosen[j] = Some((a_j, cj_box.rect, cj_box.leader_end));
                    improved = true;
                } else {
                    chosen[i] = saved_i;
                    chosen[j] = saved_j;
                }
            }
        }
        if !improved {
            break;
        }
    }

    let mut out = Vec::with_capacity(n);
    for (slot_idx, item) in items.iter().enumerate() {
        let ann = &annotations[item.orig_idx];
        let (_, rect, leader_end) = chosen[slot_idx]?;
        out.push(PlacedAnnotation {
            index: item.orig_idx,
            badge: item.badge.clone(),
            anchor: ann.anchor,
            box_rect: rect,
            leader_end,
            title: ann.title.clone(),
            detail: ann.detail.clone(),
            color: ann.color,
        });
    }
    Some(out)
}

fn clamp_rect_inside(bounds: PxRect, center: PxPoint, width: f64, height: f64) -> PxRect {
    let min_cx = bounds.left + width / 2.0;
    let max_cx = bounds.right - width / 2.0;
    let min_cy = bounds.top + height / 2.0;
    let max_cy = bounds.bottom - height / 2.0;
    let cx = if min_cx <= max_cx {
        center.x.clamp(min_cx, max_cx)
    } else {
        bounds.center().x
    };
    let cy = if min_cy <= max_cy {
        center.y.clamp(min_cy, max_cy)
    } else {
        bounds.center().y
    };
    PxRect::from_center_size(PxPoint::new(cx, cy), width, height)
}

fn solve_degraded_backstop(
    bounds: PxRect,
    obstacles: &[Obstacle],
    annotations: &[Annotation],
    items: &[CandidateItem],
    order: &[usize],
) -> LayoutResult {
    let n = items.len();
    let mut chosen: Vec<Option<(PxPoint, PxRect, Option<PxPoint>)>> = vec![None; n];

    // Greedily keep any clean candidates first so easy badges stay untouched.
    for (slot_idx, item) in items.iter().enumerate() {
        let anchor = annotations[item.orig_idx].anchor;
        for &cand in &item.candidates {
            if candidate_interaction_cost(anchor, cand, &chosen, slot_idx).is_some() {
                chosen[slot_idx] = Some((anchor, cand.rect, cand.leader_end));
                break;
            }
        }
    }

    // Place remaining items at minimum-penalty spots (avoiding other badges first, obstacles second).
    for (slot_idx, item) in items.iter().enumerate() {
        if chosen[slot_idx].is_some() {
            continue;
        }
        let ann = &annotations[item.orig_idx];
        let mut candidates: Vec<PxRect> = item.candidates.iter().map(|c| c.rect).collect();
        for ring_dist in BACKSTOP_RING_RADII {
            for step in 0..BACKSTOP_RING_ANGLES {
                let angle = (step as f64) * std::f64::consts::TAU / (BACKSTOP_RING_ANGLES as f64);
                let (sin, cos) = angle.sin_cos();
                let center = PxPoint::new(
                    ann.anchor.x + cos * (ring_dist + item.width * 0.5),
                    ann.anchor.y + sin * (ring_dist + item.height * 0.5),
                );
                candidates.push(clamp_rect_inside(bounds, center, item.width, item.height));
            }
        }
        for gy in 0..BACKSTOP_GRID_STEPS {
            for gx in 0..BACKSTOP_GRID_STEPS {
                let tx = (gx as f64 + 0.5) / (BACKSTOP_GRID_STEPS as f64);
                let ty = (gy as f64 + 0.5) / (BACKSTOP_GRID_STEPS as f64);
                let center = PxPoint::new(
                    bounds.left + bounds.width() * tx,
                    bounds.top + bounds.height() * ty,
                );
                candidates.push(clamp_rect_inside(bounds, center, item.width, item.height));
            }
        }

        let mut best_rect = clamp_rect_inside(bounds, ann.anchor, item.width, item.height);
        let mut best_cost = f64::INFINITY;
        for rect in candidates {
            let badge_hits = chosen
                .iter()
                .enumerate()
                .filter(|(j, slot)| {
                    *j != slot_idx
                        && slot
                            .as_ref()
                            .is_some_and(|(_, r, _)| r.expand(BACKSTOP_BOX_MARGIN).intersects(rect))
                })
                .count() as f64;
            let obs_hits = obstacles
                .iter()
                .filter(|obs| rect_intersects_obstacle(rect, obs, BACKSTOP_OBSTACLE_CLEARANCE))
                .count() as f64;
            let my_end = leader_endpoint(ann.anchor, rect, item.badge_radius);
            let leader_hits = if let Some(e1) = my_end {
                chosen
                    .iter()
                    .enumerate()
                    .filter(|(j, slot)| {
                        *j != slot_idx
                            && slot.as_ref().is_some_and(|&(a2, _, e2_opt)| {
                                e2_opt.is_some_and(|e2| {
                                    segments_properly_cross(ann.anchor, e1, a2, e2)
                                })
                            })
                    })
                    .count() as f64
            } else {
                0.0
            };
            let leader_box_hits = {
                let mut lb_hits = 0usize;
                if let Some(e1) = my_end {
                    for (j, slot) in chosen.iter().enumerate() {
                        if j == slot_idx {
                            continue;
                        }
                        if let Some((_, r2, _)) = slot
                            && segment_intersects_rect(
                                ann.anchor,
                                e1,
                                r2.expand(BACKSTOP_BOX_MARGIN),
                            )
                        {
                            lb_hits += 1;
                        }
                    }
                }
                let rect_pad = rect.expand(BACKSTOP_BOX_MARGIN);
                for (j, slot) in chosen.iter().enumerate() {
                    if j == slot_idx {
                        continue;
                    }
                    if let Some(&(a2, _, Some(e2))) = slot.as_ref()
                        && segment_intersects_rect(a2, e2, rect_pad)
                    {
                        lb_hits += 1;
                    }
                }
                lb_hits as f64
            };
            let anchor_hits = {
                let rect_pad = rect.expand(BACKSTOP_BOX_MARGIN);
                chosen
                    .iter()
                    .enumerate()
                    .filter(|(j, slot)| {
                        *j != slot_idx
                            && slot
                                .as_ref()
                                .is_some_and(|&(a2, _, _)| rect_pad.contains_point(a2))
                    })
                    .count() as f64
            };
            let self_anchor_hit = if rect.expand(BACKSTOP_BOX_MARGIN).contains_point(ann.anchor) {
                1.0
            } else {
                0.0
            };
            let dist = ann.anchor.dist(rect.closest_point(ann.anchor));
            let cost = badge_hits * BACKSTOP_BADGE_OVERLAP_WEIGHT
                + leader_box_hits * BACKSTOP_LEADER_BOX_WEIGHT
                + (anchor_hits + self_anchor_hit) * BACKSTOP_ANCHOR_HIT_WEIGHT
                + obs_hits * BACKSTOP_OBSTACLE_HIT_WEIGHT
                + leader_hits * BACKSTOP_LEADER_CROSS_WEIGHT
                + dist;
            if cost.total_cmp(&best_cost) == Ordering::Less {
                best_cost = cost;
                best_rect = rect;
            }
        }
        chosen[slot_idx] = Some((
            ann.anchor,
            best_rect,
            leader_endpoint(ann.anchor, best_rect, item.badge_radius),
        ));
    }

    let mut placed = Vec::with_capacity(n);
    for (slot_idx, item) in items.iter().enumerate() {
        let ann = &annotations[item.orig_idx];
        let rect = chosen[slot_idx]
            .map(|(_, r, _)| r)
            .unwrap_or_else(|| clamp_rect_inside(bounds, ann.anchor, item.width, item.height));
        placed.push(PlacedAnnotation {
            index: item.orig_idx,
            badge: item.badge.clone(),
            anchor: ann.anchor,
            box_rect: rect,
            leader_end: leader_endpoint(ann.anchor, rect, item.badge_radius),
            title: ann.title.clone(),
            detail: ann.detail.clone(),
            color: ann.color,
        });
    }
    placed.sort_by_key(|p| {
        order
            .iter()
            .position(|&idx| idx == p.index)
            .unwrap_or(p.index)
    });

    let overlap_count = count_overlaps(&placed, obstacles, 0.0);
    let leader_box_overlaps = count_leader_box_overlaps(&placed, 0.0);
    let leader_crossings = count_leader_crossings(&placed);
    LayoutResult {
        tier: LayoutTier::DegradedBackstop,
        placed,
        overlap_count,
        leader_box_overlaps,
        leader_crossings,
    }
}

/// Counts exact pairwise label-label overlaps plus label-obstacle overlaps.
pub fn count_overlaps(
    placed: &[PlacedAnnotation],
    obstacles: &[Obstacle],
    clearance: f64,
) -> usize {
    let mut hits = 0usize;
    for i in 0..placed.len() {
        for j in (i + 1)..placed.len() {
            if placed[i].box_rect.intersects(placed[j].box_rect) {
                hits += 1;
            }
        }
        for obs in obstacles {
            if rect_intersects_obstacle(placed[i].box_rect, obs, clearance) {
                hits += 1;
            }
        }
    }
    hits
}

/// Counts ordered pairs `(i, j)` with `i != j` where `placed[i]`'s leader segment intersects
/// `placed[j].box_rect` expanded by `clearance`.
pub fn count_leader_box_overlaps(placed: &[PlacedAnnotation], clearance: f64) -> usize {
    let mut hits = 0usize;
    for (i, leader_item) in placed.iter().enumerate() {
        let Some(end) = leader_item.leader_end else {
            continue;
        };
        for (j, box_item) in placed.iter().enumerate() {
            if i == j {
                continue;
            }
            if segment_intersects_rect(leader_item.anchor, end, box_item.box_rect.expand(clearance))
            {
                hits += 1;
            }
        }
    }
    hits
}

fn count_leader_crossings(placed: &[PlacedAnnotation]) -> usize {
    let mut count = 0usize;
    for i in 0..placed.len() {
        let Some(e1) = placed[i].leader_end else {
            continue;
        };
        for j in (i + 1)..placed.len() {
            let Some(e2) = placed[j].leader_end else {
                continue;
            };
            if segments_properly_cross(placed[i].anchor, e1, placed[j].anchor, e2) {
                count += 1;
            }
        }
    }
    count
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn badge_label_formats_uppercase_alphabet_sequence() {
        assert_eq!(badge_label(0), "A");
        assert_eq!(badge_label(25), "Z");
        assert_eq!(badge_label(26), "AA");
        assert_eq!(badge_label(27), "AB");
    }

    #[test]
    fn rect_obstacle_collision_handles_segment_hollow_and_filled_circles_and_polygons() {
        let rect = PxRect::from_center_size(PxPoint::new(100.0, 100.0), 20.0, 20.0);

        let seg_hit = Obstacle::Segment {
            a: PxPoint::new(80.0, 100.0),
            b: PxPoint::new(120.0, 100.0),
            half_width: 1.0,
        };
        let seg_miss = Obstacle::Segment {
            a: PxPoint::new(80.0, 130.0),
            b: PxPoint::new(120.0, 130.0),
            half_width: 1.0,
        };
        assert!(rect_intersects_obstacle(rect, &seg_hit, 2.0));
        assert!(!rect_intersects_obstacle(rect, &seg_miss, 2.0));

        // Hollow outer circle (like a bicycle tire): interior away from the rim is free.
        let hollow_ring = Obstacle::Circle {
            center: PxPoint::new(100.0, 100.0),
            radius: 100.0,
            stroke_half_width: 1.5,
            fill: FillMode::Hollow,
        };
        assert!(!rect_intersects_obstacle(rect, &hollow_ring, 2.0));
        let on_rim = PxRect::from_center_size(PxPoint::new(200.0, 100.0), 16.0, 16.0);
        assert!(rect_intersects_obstacle(on_rim, &hollow_ring, 2.0));

        let filled_disk = Obstacle::Circle {
            center: PxPoint::new(100.0, 100.0),
            radius: 100.0,
            stroke_half_width: 1.0,
            fill: FillMode::Filled,
        };
        assert!(rect_intersects_obstacle(rect, &filled_disk, 2.0));

        let poly = Obstacle::Polygon {
            vertices: vec![
                PxPoint::new(60.0, 60.0),
                PxPoint::new(140.0, 60.0),
                PxPoint::new(140.0, 140.0),
                PxPoint::new(60.0, 140.0),
            ],
            stroke_half_width: 1.0,
            fill: FillMode::Filled,
        };
        assert!(rect_intersects_obstacle(rect, &poly, 2.0));
    }

    #[test]
    fn sparse_annotations_stay_in_tier1_without_overlaps() {
        let bounds = PxRect {
            left: 50.0,
            top: 50.0,
            right: 900.0,
            bottom: 600.0,
        };
        let obstacles = vec![Obstacle::Segment {
            a: PxPoint::new(200.0, 300.0),
            b: PxPoint::new(600.0, 300.0),
            half_width: 2.0,
        }];
        let annotations = vec![
            Annotation {
                anchor: PxPoint::new(250.0, 300.0),
                title: "RearAxle".into(),
                detail: None,
                color: "#111827",
                outward_hint: Some(PxPoint::new(400.0, 300.0)),
            },
            Annotation {
                anchor: PxPoint::new(400.0, 300.0),
                title: "BbShell".into(),
                detail: None,
                color: "#111827",
                outward_hint: None,
            },
            Annotation {
                anchor: PxPoint::new(560.0, 300.0),
                title: "FrontAxle".into(),
                detail: None,
                color: "#111827",
                outward_hint: Some(PxPoint::new(400.0, 300.0)),
            },
        ];

        let res = layout_labels(bounds, &obstacles, &annotations);
        assert_eq!(res.tier, LayoutTier::DirectNearby);
        assert_eq!(res.overlap_count, 0);
        assert_eq!(res.leader_box_overlaps, 0);
        assert_eq!(res.placed.len(), 3);
        assert_eq!(count_overlaps(&res.placed, &obstacles, 4.0), 0);
        assert_eq!(count_leader_box_overlaps(&res.placed, 2.0), 0);
        assert!(res.placed.iter().all(|p| {
            p.leader_end
                .is_some_and(|end| p.anchor.dist(end) >= 22.0 - 1e-6)
        }));
    }

    #[test]
    fn crowded_long_labels_fall_back_to_tier2_letter_badges() {
        let bounds = PxRect {
            left: 0.0,
            top: 0.0,
            right: 400.0,
            bottom: 400.0,
        };
        // Dense vertical bar with 8 wide annotations packed into a small cluster so full text
        // cannot fit cleanly, while compact A..H badges fit cleanly around the cluster.
        let obstacles = vec![Obstacle::Polygon {
            vertices: vec![
                PxPoint::new(190.0, 175.0),
                PxPoint::new(210.0, 175.0),
                PxPoint::new(210.0, 225.0),
                PxPoint::new(190.0, 225.0),
            ],
            stroke_half_width: 1.0,
            fill: FillMode::Filled,
        }];
        let annotations: Vec<Annotation> = (0..8)
            .map(|i| Annotation {
                anchor: PxPoint::new(200.0, 185.0 + (i as f64) * 4.0),
                title: format!("upper_headset_long_component_name_{i}"),
                detail: None,
                color: "#004488",
                outward_hint: Some(PxPoint::new(200.0, 200.0)),
            })
            .collect();

        let res = layout_labels(bounds, &obstacles, &annotations);
        assert_eq!(res.tier, LayoutTier::LetterBadges);
        assert_eq!(res.overlap_count, 0);
        assert_eq!(res.leader_box_overlaps, 0);
        assert_eq!(count_overlaps(&res.placed, &obstacles, 3.0), 0);
        assert_eq!(count_leader_box_overlaps(&res.placed, 2.0), 0);
        assert!(res.placed.iter().all(|p| {
            p.leader_end
                .is_some_and(|end| p.anchor.dist(end) >= 18.0 - 1e-6)
        }));
        for (i, p) in res.placed.iter().enumerate() {
            assert_eq!(p.badge.as_deref(), Some(badge_label(i).as_str()));
        }
    }

    #[test]
    fn coincident_anchors_fan_out_without_leader_box_overlaps() {
        let bounds = PxRect {
            left: 0.0,
            top: 0.0,
            right: 500.0,
            bottom: 400.0,
        };
        let obstacles = vec![Obstacle::Segment {
            a: PxPoint::new(120.0, 200.0),
            b: PxPoint::new(280.0, 200.0),
            half_width: 2.0,
        }];
        let annotations = vec![
            Annotation {
                anchor: PxPoint::new(200.0, 200.0),
                title: "saddle_tilt".into(),
                detail: None,
                color: "#111827",
                outward_hint: None,
            },
            Annotation {
                anchor: PxPoint::new(200.0, 200.0),
                title: "rail_offset".into(),
                detail: None,
                color: "#111827",
                outward_hint: None,
            },
            Annotation {
                anchor: PxPoint::new(200.0, 200.0),
                title: "clamp_head".into(),
                detail: None,
                color: "#b84a00",
                outward_hint: None,
            },
        ];

        let res = layout_labels(bounds, &obstacles, &annotations);
        assert_eq!(res.tier, LayoutTier::DirectNearby);
        assert_eq!(res.overlap_count, 0);
        assert_eq!(res.leader_box_overlaps, 0);
        assert_eq!(count_leader_box_overlaps(&res.placed, 2.0), 0);
        assert!(res.placed.iter().all(|p| p.leader_end.is_some()));
    }

    #[test]
    fn nearby_labels_never_obscure_each_others_leaders() {
        let bounds = PxRect {
            left: 0.0,
            top: 0.0,
            right: 500.0,
            bottom: 400.0,
        };
        let obstacles = vec![Obstacle::Polygon {
            vertices: vec![
                PxPoint::new(80.0, 208.0),
                PxPoint::new(340.0, 208.0),
                PxPoint::new(340.0, 240.0),
                PxPoint::new(80.0, 240.0),
            ],
            stroke_half_width: 1.0,
            fill: FillMode::Filled,
        }];
        let annotations = vec![
            Annotation {
                anchor: PxPoint::new(200.0, 200.0),
                title: "saddle".into(),
                detail: None,
                color: "#008060",
                outward_hint: None,
            },
            Annotation {
                anchor: PxPoint::new(218.0, 200.0),
                title: "BRP".into(),
                detail: None,
                color: "#111827",
                outward_hint: None,
            },
        ];

        let res = layout_labels(bounds, &obstacles, &annotations);
        assert_eq!(res.tier, LayoutTier::DirectNearby);
        assert_eq!(res.overlap_count, 0);
        assert_eq!(res.leader_box_overlaps, 0);
        assert_eq!(count_leader_box_overlaps(&res.placed, 2.0), 0);
        assert!(res.placed.iter().all(|p| p.leader_end.is_some()));
    }

    #[test]
    fn title_and_detail_tier1_sizes_two_line_boxes_and_falls_back_when_crowded() {
        let bounds = PxRect {
            left: 0.0,
            top: 0.0,
            right: 800.0,
            bottom: 450.0,
        };
        let sparse = vec![
            Annotation {
                anchor: PxPoint::new(220.0, 220.0),
                title: "BbShell".into(),
                detail: Some("bottom bracket shell · (0.0, 0.0) · 0.0°".into()),
                color: "#111827",
                outward_hint: Some(PxPoint::new(350.0, 220.0)),
            },
            Annotation {
                anchor: PxPoint::new(500.0, 220.0),
                title: "HeadTubeTop".into(),
                detail: Some("upper headset · (446.1, 631.0) · 110.0°".into()),
                color: "#111827",
                outward_hint: Some(PxPoint::new(350.0, 220.0)),
            },
        ];

        let sparse_res =
            layout_labels_with_content(bounds, &[], &sparse, Tier1Content::TitleAndDetail);
        assert_eq!(sparse_res.tier, LayoutTier::DirectNearby);
        assert_eq!(sparse_res.overlap_count, 0);
        assert_eq!(sparse_res.leader_box_overlaps, 0);
        assert!(sparse_res.placed.iter().all(|p| p.leader_end.is_some()));
        assert!(
            sparse_res
                .placed
                .iter()
                .all(|p| p.box_rect.height() >= 28.0)
        );

        let cramped_bounds = PxRect {
            left: 0.0,
            top: 0.0,
            right: 420.0,
            bottom: 320.0,
        };
        let crowded: Vec<Annotation> = (0..6)
            .map(|i| Annotation {
                anchor: PxPoint::new(210.0, 150.0 + (i as f64) * 5.0),
                title: format!("Feature_{i}"),
                detail: Some(
                    "concentric bottom bracket shell seat with very long descriptive string · (123.4, 567.8) · 290.0°"
                        .into(),
                ),
                color: "#004488",
                outward_hint: Some(PxPoint::new(210.0, 160.0)),
            })
            .collect();

        let crowded_res =
            layout_labels_with_content(cramped_bounds, &[], &crowded, Tier1Content::TitleAndDetail);
        assert_eq!(crowded_res.tier, LayoutTier::LetterBadges);
        assert_eq!(crowded_res.overlap_count, 0);
        assert_eq!(crowded_res.leader_box_overlaps, 0);
    }

    #[test]
    fn wide_two_line_pill_preserves_full_leader_length_on_diagonals() {
        let bounds = PxRect {
            left: 0.0,
            top: 0.0,
            right: 480.0,
            bottom: 320.0,
        };
        let origin = PxPoint::new(200.0, 160.0);
        let obstacles = vec![
            Obstacle::Segment {
                a: origin,
                b: PxPoint::new(260.0, 160.0),
                half_width: 4.0,
            },
            Obstacle::Segment {
                a: origin,
                b: PxPoint::new(200.0, 100.0),
                half_width: 4.0,
            },
        ];
        let anns = vec![Annotation {
            anchor: origin,
            title: "HandlebarClamp".into(),
            detail: Some("clamped bar · (0.0, 0.0) · 0.0°".into()),
            color: "#113355",
            outward_hint: None,
        }];
        let res =
            layout_labels_with_content(bounds, &obstacles, &anns, Tier1Content::TitleAndDetail);
        assert_eq!(res.tier, LayoutTier::DirectNearby);
        assert_eq!(res.overlap_count, 0);
        assert_eq!(res.leader_box_overlaps, 0);
        let placed = &res.placed[0];
        let end = placed.leader_end.expect("Tier 1 label keeps a leader");
        assert!(
            placed.anchor.dist(end) >= 22.0 - 1e-6,
            "expected leader length >= 22 px, got {:.2}",
            placed.anchor.dist(end)
        );
    }

    #[test]
    fn impossible_tiny_box_triggers_tier4_backstop_without_panicking() {
        let bounds = PxRect {
            left: 0.0,
            top: 0.0,
            right: 45.0,
            bottom: 45.0,
        };
        let annotations: Vec<Annotation> = (0..12)
            .map(|i| Annotation {
                anchor: PxPoint::new(22.0, 22.0),
                title: format!("label_{i}"),
                detail: None,
                color: "#111827",
                outward_hint: None,
            })
            .collect();

        let res = layout_labels(bounds, &[], &annotations);
        assert_eq!(res.tier, LayoutTier::DegradedBackstop);
        assert_eq!(res.placed.len(), 12);
        assert!(res.overlap_count > 0);
        for p in &res.placed {
            assert!(bounds.contains_rect(p.box_rect));
        }
    }

    #[test]
    fn arc_obstacles_handles_non_finite_and_multi_turn_sweeps() {
        let center = PxPoint::new(100.0, 100.0);
        assert!(arc_obstacles(center, 25.0, 0.0, f64::NAN, 1.5).is_empty());
        assert!(arc_obstacles(center, 25.0, 0.0, f64::INFINITY, 1.5).is_empty());
        assert!(arc_obstacles(center, 25.0, f64::NEG_INFINITY, 1.0, 1.5).is_empty());
        assert!(arc_obstacles(center, 25.0, 0.0, 1.0, -0.5).is_empty());

        let multi = arc_obstacles(center, 25.0, 0.0, 1e12, 1.5);
        assert_eq!(multi.len(), 36);
        let neg_multi = arc_obstacles(center, 25.0, 0.5, -10.0 * std::f64::consts::TAU, 1.5);
        assert_eq!(neg_multi.len(), 36);
        let quarter = arc_obstacles(center, 25.0, 0.0, std::f64::consts::FRAC_PI_2, 1.5);
        assert_eq!(quarter.len(), 9);
    }

    #[test]
    fn badge_radial_leader_avoids_neighboring_badge_box() {
        let bounds = PxRect {
            left: 0.0,
            top: 0.0,
            right: 400.0,
            bottom: 400.0,
        };
        let annotations = vec![
            Annotation {
                anchor: PxPoint::new(120.0, 120.0),
                title: "first_item".into(),
                detail: None,
                color: "#004488",
                outward_hint: None,
            },
            Annotation {
                anchor: PxPoint::new(122.0, 120.0),
                title: "second_item".into(),
                detail: None,
                color: "#b84a00",
                outward_hint: None,
            },
        ];
        let res = layout_badges(bounds, &[], &annotations);
        assert_eq!(res.tier, LayoutTier::LetterBadges);
        assert_eq!(res.leader_box_overlaps, 0);
        assert_eq!(count_leader_box_overlaps(&res.placed, 2.0), 0);
        for p in &res.placed {
            let letter = p.badge.as_deref().unwrap();
            let r = badge_circle_radius(letter);
            let end = p.leader_end.unwrap();
            let center = p.box_rect.center();
            assert!(
                (end.dist(center) - r).abs() < 1e-6,
                "expected badge leader_end on circle perimeter r={r}, got {:.4}",
                end.dist(center)
            );
            assert!(
                p.anchor.dist(end) >= 18.0 - 1e-6,
                "expected badge leader length >= 18 px, got {:.2}",
                p.anchor.dist(end)
            );
        }
    }

    #[test]
    fn backstop_never_falsely_promotes_to_tier2_letter_badges() {
        let bounds = PxRect {
            left: 375.0,
            top: 275.0,
            right: 425.0,
            bottom: 325.0,
        };
        let annotations = vec![Annotation {
            anchor: PxPoint::new(400.0, 300.0),
            title: "only_label".into(),
            detail: None,
            color: "#111827",
            outward_hint: None,
        }];
        let res = layout_labels(bounds, &[], &annotations);
        assert_eq!(res.tier, LayoutTier::DegradedBackstop);
    }

    #[test]
    fn tiny_bounds_smaller_than_badge_stays_in_degraded_backstop() {
        let bounds = PxRect {
            left: 0.0,
            top: 0.0,
            right: 10.0,
            bottom: 10.0,
        };
        let annotations = vec![
            Annotation {
                anchor: PxPoint::new(5.0, 5.0),
                title: "alpha".into(),
                detail: None,
                color: "#111827",
                outward_hint: None,
            },
            Annotation {
                anchor: PxPoint::new(5.0, 5.0),
                title: "beta".into(),
                detail: None,
                color: "#004488",
                outward_hint: None,
            },
        ];
        let res = layout_labels(bounds, &[], &annotations);
        assert_eq!(res.tier, LayoutTier::DegradedBackstop);
        assert_eq!(res.placed.len(), 2);
    }
}
