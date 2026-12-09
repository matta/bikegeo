//! Geometry-aware 2D label placement with automatic Tier 1 → Tier 2 → Tier 4 progression.
//!
//! All coordinates and dimensions in this module are in SVG pixels (`+X` right,
//! `+Y` down). Callers project their geometry into pixel space as [`Obstacle`]s
//! and supply [`Annotation`] anchors; [`layout_labels`] then chooses the
//! highest-clarity tier that fits every annotation cleanly:
//!
//! 1. **Tier 1 (`DirectNearby`):** Full-text labels placed immediately next to
//!    their anchors (with no leader when hugging the anchor, or a short leader
//!    stub) with zero geometry or label overlaps.
//! 2. **Tier 2 (`LetterBadges`):** Compact `A`–`Z` circular badges placed nearby
//!    in scan order with zero overlaps, paired with a separate Key.
//! 3. **Tier 3 (deferred):** Perimeter-rail badge parking is intentionally
//!    deferred unless a real diagram saturates Tier 2.
//! 4. **Tier 4 (`DegradedBackstop`):** Minimum-penalty placement when Tier 2
//!    cannot avoid overlap (for example, adversarial fuzz inputs); never panics
//!    or drops annotations, and reports exact overlap counts so tests fail closed.

use std::cmp::Ordering;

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
    if radius <= 1e-6 || sweep_rad.abs() <= 1e-6 {
        return Vec::new();
    }
    let steps = ((sweep_rad.abs() / (10.0_f64.to_radians())).ceil() as usize).max(2);
    let mut out = Vec::with_capacity(steps);
    let mut prev = PxPoint::new(
        center.x + radius * start_rad.cos(),
        center.y + radius * start_rad.sin(),
    );
    for i in 1..=steps {
        let angle = start_rad + sweep_rad * (i as f64 / steps as f64);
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

/// Estimates rendered sans-serif text dimensions `(width_px, height_px)` with safety padding.
pub fn measure_text(text: &str, font_size: f64, bold: bool) -> (f64, f64) {
    let weight = if bold { 1.07 } else { 1.0 };
    let units: f64 = text
        .chars()
        .map(|ch| match ch {
            'i' | 'l' | 'I' | '1' | '|' | '!' | '.' | ',' | ':' | ';' | '\'' => 0.28,
            'f' | 'j' | 'r' | 't' | '(' | ')' | '[' | ']' | '/' | '-' => 0.38,
            'm' | 'w' | 'M' | 'W' | '@' | '%' => 0.85,
            'A'..='Z' => 0.68,
            ' ' => 0.30,
            ch if ch.is_ascii() => 0.56,
            _ => 0.68,
        })
        .sum();
    let width = units * font_size * weight + 4.0;
    let height = font_size * 1.25;
    (width, height)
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
    /// Leader endpoint on `box_rect`, or `None` when the box hugs `anchor` directly.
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
    /// Number of pairwise leader-line crossings among placed annotations.
    pub leader_crossings: usize,
}

/// Places all `annotations` inside `bounds` avoiding `obstacles`, trying Tier 1 (`DirectNearby`)
/// first and falling back to Tier 2 (`LetterBadges`) and Tier 4 (`DegradedBackstop`).
pub fn layout_labels(
    bounds: PxRect,
    obstacles: &[Obstacle],
    annotations: &[Annotation],
) -> LayoutResult {
    if annotations.is_empty() {
        return LayoutResult {
            tier: LayoutTier::Empty,
            placed: Vec::new(),
            overlap_count: 0,
            leader_crossings: 0,
        };
    }

    if let Some(direct) = try_tier1_direct(bounds, obstacles, annotations) {
        return direct;
    }

    layout_badges(bounds, obstacles, annotations)
}

/// Forces Tier 2 (`LetterBadges`) with Tier 4 (`DegradedBackstop`) fallback, bypassing Tier 1.
pub fn layout_badges(
    bounds: PxRect,
    obstacles: &[Obstacle],
    annotations: &[Annotation],
) -> LayoutResult {
    if annotations.is_empty() {
        return LayoutResult {
            tier: LayoutTier::Empty,
            placed: Vec::new(),
            overlap_count: 0,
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
            let badge = badge_label(badge_idx);
            let width = if badge.len() <= 1 { 20.0 } else { 26.0 };
            let height = 20.0;
            let ring_radii = [7.0, 22.0, 38.0, 56.0, 78.0, 104.0, 136.0, 174.0, 216.0];
            let candidates =
                generate_ring_candidates(bounds, obstacles, ann, width, height, 3.0, &ring_radii);
            CandidateItem {
                orig_idx,
                badge: Some(badge),
                width,
                height,
                candidates,
            }
        })
        .collect();

    if let Some(mut placed) = solve_clean_mrv(annotations, &items, obstacles) {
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
            leader_crossings,
        };
    }

    solve_degraded_backstop(bounds, obstacles, annotations, &items, &order)
}

struct CandidateItem {
    orig_idx: usize,
    badge: Option<String>,
    width: f64,
    height: f64,
    candidates: Vec<CandidateBox>,
}

#[derive(Copy, Clone)]
struct CandidateBox {
    rect: PxRect,
    base_cost: f64,
}

fn try_tier1_direct(
    bounds: PxRect,
    obstacles: &[Obstacle],
    annotations: &[Annotation],
) -> Option<LayoutResult> {
    let ring_radii = [8.0, 24.0, 44.0, 68.0, 96.0];
    let mut items = Vec::with_capacity(annotations.len());
    for (idx, ann) in annotations.iter().enumerate() {
        let (tw, th) = measure_text(&ann.title, 11.0, true);
        let width = tw + 6.0;
        let height = th + 4.0;
        let candidates =
            generate_ring_candidates(bounds, obstacles, ann, width, height, 4.0, &ring_radii);
        if candidates.is_empty() {
            return None;
        }
        items.push(CandidateItem {
            orig_idx: idx,
            badge: None,
            width,
            height,
            candidates,
        });
    }

    let mut placed = solve_clean_mrv(annotations, &items, obstacles)?;
    placed.sort_by_key(|p| p.index);
    let leader_crossings = count_leader_crossings(&placed);
    Some(LayoutResult {
        tier: LayoutTier::DirectNearby,
        placed,
        overlap_count: 0,
        leader_crossings,
    })
}

fn generate_ring_candidates(
    bounds: PxRect,
    obstacles: &[Obstacle],
    ann: &Annotation,
    width: f64,
    height: f64,
    clearance: f64,
    ring_radii: &[f64],
) -> Vec<CandidateBox> {
    let hw = width / 2.0;
    let hh = height / 2.0;
    let mut out = Vec::new();
    for (ring_idx, &ring_dist) in ring_radii.iter().enumerate() {
        let n_angles = if ring_idx == 0 { 8 } else { 16 };
        for step in 0..n_angles {
            let angle = (step as f64) * std::f64::consts::TAU / (n_angles as f64);
            let (sin, cos) = angle.sin_cos();
            // Place the box perimeter at distance `ring_dist` along `angle`, ensuring a wide
            // text box cannot graze the anchor when extending sideways.
            let t_box = (hw / cos.abs().max(1e-6)).min(hh / sin.abs().max(1e-6));
            let center = PxPoint::new(
                ann.anchor.x + cos * (ring_dist + t_box),
                ann.anchor.y + sin * (ring_dist + t_box),
            );
            let rect = PxRect::from_center_size(center, width, height);
            if !bounds.contains_rect(rect) {
                continue;
            }
            if obstacles
                .iter()
                .any(|obs| rect_intersects_obstacle(rect, obs, clearance))
            {
                continue;
            }
            let base_cost = candidate_base_cost(ann, rect, obstacles);
            out.push(CandidateBox { rect, base_cost });
        }
    }
    out.sort_by(|a, b| a.base_cost.total_cmp(&b.base_cost));
    out
}

fn leader_endpoint(anchor: PxPoint, rect: PxRect) -> Option<PxPoint> {
    let closest = rect.closest_point(anchor);
    if anchor.dist(closest) > 14.0 {
        Some(closest)
    } else {
        None
    }
}

fn candidate_base_cost(ann: &Annotation, rect: PxRect, obstacles: &[Obstacle]) -> f64 {
    let closest = rect.closest_point(ann.anchor);
    let edge_dist = ann.anchor.dist(closest);
    let leader_penalty = if edge_dist > 14.0 { 18.0 } else { 0.0 };
    let obs_crossings = if edge_dist > 14.0 {
        obstacles
            .iter()
            .filter(|obs| leader_crosses_obstacle(ann.anchor, closest, obs))
            .count() as f64
    } else {
        0.0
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
            (1.0 - (hx * bx + hy * by)) * 12.0
        } else {
            0.0
        }
    } else {
        0.0
    };
    edge_dist + leader_penalty + 25.0 * obs_crossings + outward_penalty
}

fn candidate_interaction_cost(
    anchor: PxPoint,
    cand: CandidateBox,
    others: &[Option<(PxPoint, PxRect)>],
    skip_idx: usize,
) -> Option<f64> {
    let box_pad = cand.rect.expand(2.0);
    let my_end = leader_endpoint(anchor, cand.rect);
    let mut crossing_cost = 0.0;
    for (j, slot) in others.iter().enumerate() {
        if j == skip_idx {
            continue;
        }
        let Some((other_anchor, other_rect)) = *slot else {
            continue;
        };
        if box_pad.intersects(other_rect) {
            return None;
        }
        if let (Some(e1), Some(e2)) = (my_end, leader_endpoint(other_anchor, other_rect))
            && segments_properly_cross(anchor, e1, other_anchor, e2)
        {
            crossing_cost += 400.0;
        }
    }
    Some(cand.base_cost + crossing_cost)
}

fn solve_clean_mrv(
    annotations: &[Annotation],
    items: &[CandidateItem],
    _obstacles: &[Obstacle],
) -> Option<Vec<PlacedAnnotation>> {
    let n = items.len();
    let mut chosen: Vec<Option<(PxPoint, PxRect)>> = vec![None; n];
    let mut chosen_cands: Vec<Option<usize>> = vec![None; n];

    for _ in 0..n {
        // Pick the unplaced item with the fewest remaining collision-free candidates (MRV).
        let mut best_slot = None;
        let mut best_valid_count = usize::MAX;
        let mut best_cand_idx = 0;

        for (slot_idx, item) in items.iter().enumerate() {
            if chosen[slot_idx].is_some() {
                continue;
            }
            let anchor = annotations[item.orig_idx].anchor;
            let mut valid_count = 0usize;
            let mut first_valid = None;
            let mut first_cost = f64::INFINITY;
            for (c_idx, &cand) in item.candidates.iter().enumerate() {
                if let Some(cost) = candidate_interaction_cost(anchor, cand, &chosen, slot_idx) {
                    valid_count += 1;
                    if cost < first_cost {
                        first_cost = cost;
                        first_valid = Some(c_idx);
                    }
                }
            }
            let cand_idx = first_valid?;
            if valid_count < best_valid_count
                || (valid_count == best_valid_count
                    && best_slot.is_some_and(|prev| slot_idx < prev))
            {
                best_valid_count = valid_count;
                best_slot = Some(slot_idx);
                best_cand_idx = cand_idx;
            }
        }

        let slot = best_slot?;
        let anchor = annotations[items[slot].orig_idx].anchor;
        chosen[slot] = Some((anchor, items[slot].candidates[best_cand_idx].rect));
        chosen_cands[slot] = Some(best_cand_idx);
    }

    // 1-opt local refinement passes to untangle any crossing leaders or tighten distances.
    for _pass in 0..3 {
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
                chosen_cands[slot_idx] = Some(best_idx);
                chosen[slot_idx] = Some((anchor, item.candidates[best_idx].rect));
                improved = true;
            }
        }
        if !improved {
            break;
        }
    }

    let mut out = Vec::with_capacity(n);
    for (slot_idx, item) in items.iter().enumerate() {
        let ann = &annotations[item.orig_idx];
        let (_, rect) = chosen[slot_idx]?;
        out.push(PlacedAnnotation {
            index: item.orig_idx,
            badge: item.badge.clone(),
            anchor: ann.anchor,
            box_rect: rect,
            leader_end: leader_endpoint(ann.anchor, rect),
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
    let mut chosen: Vec<Option<(PxPoint, PxRect)>> = vec![None; n];

    // Greedily keep any clean candidates first so easy badges stay untouched.
    for (slot_idx, item) in items.iter().enumerate() {
        let anchor = annotations[item.orig_idx].anchor;
        for &cand in &item.candidates {
            if candidate_interaction_cost(anchor, cand, &chosen, slot_idx).is_some() {
                chosen[slot_idx] = Some((anchor, cand.rect));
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
        for ring_dist in [7.0, 22.0, 38.0, 56.0, 80.0, 110.0, 150.0] {
            for step in 0..12 {
                let angle = (step as f64) * std::f64::consts::TAU / 12.0;
                let (sin, cos) = angle.sin_cos();
                let center = PxPoint::new(
                    ann.anchor.x + cos * (ring_dist + item.width * 0.5),
                    ann.anchor.y + sin * (ring_dist + item.height * 0.5),
                );
                candidates.push(clamp_rect_inside(bounds, center, item.width, item.height));
            }
        }
        for gy in 0..8 {
            for gx in 0..8 {
                let tx = (gx as f64 + 0.5) / 8.0;
                let ty = (gy as f64 + 0.5) / 8.0;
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
                            .is_some_and(|(_, r)| r.expand(1.0).intersects(rect))
                })
                .count() as f64;
            let obs_hits = obstacles
                .iter()
                .filter(|obs| rect_intersects_obstacle(rect, obs, 2.0))
                .count() as f64;
            let my_end = leader_endpoint(ann.anchor, rect);
            let leader_hits = if let Some(e1) = my_end {
                chosen
                    .iter()
                    .enumerate()
                    .filter(|(j, slot)| {
                        *j != slot_idx
                            && slot.as_ref().is_some_and(|&(a2, r2)| {
                                leader_endpoint(a2, r2).is_some_and(|e2| {
                                    segments_properly_cross(ann.anchor, e1, a2, e2)
                                })
                            })
                    })
                    .count() as f64
            } else {
                0.0
            };
            let dist = ann.anchor.dist(rect.closest_point(ann.anchor));
            let cost = badge_hits * 10_000.0 + obs_hits * 500.0 + leader_hits * 200.0 + dist;
            if cost.total_cmp(&best_cost) == Ordering::Less {
                best_cost = cost;
                best_rect = rect;
            }
        }
        chosen[slot_idx] = Some((ann.anchor, best_rect));
    }

    let mut placed = Vec::with_capacity(n);
    for (slot_idx, item) in items.iter().enumerate() {
        let ann = &annotations[item.orig_idx];
        let rect = chosen[slot_idx]
            .map(|(_, r)| r)
            .unwrap_or_else(|| clamp_rect_inside(bounds, ann.anchor, item.width, item.height));
        placed.push(PlacedAnnotation {
            index: item.orig_idx,
            badge: item.badge.clone(),
            anchor: ann.anchor,
            box_rect: rect,
            leader_end: leader_endpoint(ann.anchor, rect),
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
    let leader_crossings = count_leader_crossings(&placed);
    let tier = if overlap_count == 0 {
        LayoutTier::LetterBadges
    } else {
        LayoutTier::DegradedBackstop
    };
    LayoutResult {
        tier,
        placed,
        overlap_count,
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
        assert_eq!(res.placed.len(), 3);
        assert_eq!(count_overlaps(&res.placed, &obstacles, 4.0), 0);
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
        assert_eq!(count_overlaps(&res.placed, &obstacles, 3.0), 0);
        for (i, p) in res.placed.iter().enumerate() {
            assert_eq!(p.badge.as_deref(), Some(badge_label(i).as_str()));
        }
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
}
