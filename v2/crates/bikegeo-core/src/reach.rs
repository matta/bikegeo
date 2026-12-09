#![expect(
    missing_docs,
    clippy::missing_errors_doc,
    clippy::missing_panics_doc,
    reason = "not yet documented"
)]

use crate::bike::{Frameset, FrontAssembly, RearAssembly};
use crate::error::BikeError;
use crate::fit::{FitOutcome, FitTarget, GripOval};
use crate::geometry::{DynamicWorld, Heading, Point, Vector};
use crate::parts::{Handlebar, Saddle, Seatpost, Stem};
use crate::units::{BrpAngle, Deg, Mm};

/// Tolerance matching v1 `fitBoundTolMm` so analytical reachability agrees with
/// forward placement and discrete coverage at hardware limits.
pub const FIT_BOUND_TOL_MM: f64 = 1e-9;

/// Exact reachability of BRP on the fixed-height circle centered at BB.
#[derive(Copy, Clone, Debug, PartialEq)]
pub enum BrpArcReach {
    InRange {
        min_brp_angle: BrpAngle,
        max_brp_angle: BrpAngle,
    },
    HeightOutOfRange {
        miss: Mm,
    },
}

/// Exact 2D convex BRP parallelogram spanned by seatpost insertion and saddle rail offset.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct BrpParallelogram {
    origin: Point<DynamicWorld>,
    ins_heading: Heading<DynamicWorld>,
    rail_heading: Heading<DynamicWorld>,
    ins_range: (Mm, Mm),
    rail_range: (Mm, Mm),
    corners: [Point<DynamicWorld>; 4],
}

impl BrpParallelogram {
    pub fn new(
        frameset: &Frameset,
        post: Seatpost,
        saddle: Saddle,
        dynamic_rail_pitch: Deg,
    ) -> Result<Self, BikeError> {
        let rear = RearAssembly::new(*frameset, post, saddle, dynamic_rail_pitch)?;
        let basis = rear.brp_reach_basis();
        if (basis.corners[1] - basis.corners[0])
            .decompose_along(basis.ins_heading, basis.rail_heading)
            .is_none()
        {
            return Err(BikeError::InvalidInput(
                "saddle rail pitch is parallel to the seat axis".into(),
            ));
        }

        Ok(Self {
            origin: basis.origin,
            ins_heading: basis.ins_heading,
            rail_heading: basis.rail_heading,
            ins_range: basis.ins_range,
            rail_range: basis.rail_range,
            corners: basis.corners,
        })
    }

    pub const fn corners(&self) -> [Point<DynamicWorld>; 4] {
        self.corners
    }

    pub const fn insertion_range(&self) -> (Mm, Mm) {
        self.ins_range
    }

    pub const fn rail_range(&self) -> (Mm, Mm) {
        self.rail_range
    }

    pub fn solve_unclamped(&self, target: Point<DynamicWorld>) -> Option<(Mm, Mm)> {
        let (d_ins, d_rail) =
            (target - self.origin).decompose_along(self.ins_heading, self.rail_heading)?;
        Some((
            self.ins_range.0.checked_add(d_ins).ok()?,
            self.rail_range.0.checked_add(d_rail).ok()?,
        ))
    }

    pub fn solve_exact(&self, target: Point<DynamicWorld>) -> Option<(Mm, Mm)> {
        let (ins, rail) = self.solve_unclamped(target)?;
        if ins.value() >= self.ins_range.0.value() - FIT_BOUND_TOL_MM
            && ins.value() <= self.ins_range.1.value() + FIT_BOUND_TOL_MM
            && rail.value() >= self.rail_range.0.value() - FIT_BOUND_TOL_MM
            && rail.value() <= self.rail_range.1.value() + FIT_BOUND_TOL_MM
        {
            Some((
                ins.clamp(self.ins_range.0, self.ins_range.1),
                rail.clamp(self.rail_range.0, self.rail_range.1),
            ))
        } else {
            None
        }
    }

    pub fn contains(&self, target: Point<DynamicWorld>) -> bool {
        self.solve_exact(target).is_some()
    }

    fn contains_strict(&self, target: Point<DynamicWorld>) -> bool {
        let Some((ins, rail)) = self.solve_unclamped(target) else {
            return false;
        };
        ins >= self.ins_range.0
            && ins <= self.ins_range.1
            && rail >= self.rail_range.0
            && rail <= self.rail_range.1
    }

    /// Exact analytical intersection between the BRP parallelogram and the
    /// circle centered at BB of radius `height`.
    pub fn intersect_height(&self, height: Mm) -> BrpArcReach {
        let r = height.value();
        if r <= 0.0 {
            return BrpArcReach::HeightOutOfRange { miss: height };
        }
        let roundoff = 4.0 * (r - f64::from_bits(r.to_bits() - 1));
        let bb = Point::<DynamicWorld>::origin();
        let ref_heading = (self.corners[0] - bb)
            .heading()
            .unwrap_or_else(|| Heading::new(Deg::from_const(90.0)));

        let mut nearest = f64::INFINITY;
        let mut farthest = 0.0_f64;
        let mut crossings: Vec<f64> = Vec::new();
        let mut push_crossing = |radial: Vector<DynamicWorld>| {
            if let Some(h) = radial.heading() {
                crossings.push((h - ref_heading).wrapped().value());
            }
        };

        for i in 0..4 {
            let start = self.corners[i] - bb;
            let end = self.corners[(i + 1) % 4] - bb;
            let start_h = start.norm().value();
            let end_h = end.norm().value();
            farthest = farthest.max(start_h);
            let start_on = (start_h - r).abs() <= roundoff;
            let end_on = (end_h - r).abs() <= roundoff;
            if start_on {
                push_crossing(start);
            }
            let edge = end - start;
            let length = edge.norm().value();
            if length == 0.0 {
                nearest = nearest.min(start_h);
                continue;
            }
            let dir = edge.scale(1.0 / length);
            let proj = (-start).dot(dir);
            let closest = (start + dir.scale(proj.clamp(0.0, length))).norm().value();
            nearest = nearest.min(closest);

            if r < closest - roundoff || r > start_h.max(end_h) + roundoff {
                continue;
            }
            let line_dist = (start + dir.scale(proj)).norm().value();
            let mut push_interior = |along: f64| {
                if along > roundoff && along < length - roundoff {
                    push_crossing(start + dir.scale(along));
                }
            };
            if (r - line_dist).abs() <= roundoff {
                if !start_on && !end_on {
                    push_interior(proj);
                }
                continue;
            }
            match (start_on, end_on) {
                (true, true) => {}
                (true, false) => push_interior(2.0 * proj),
                (false, true) => push_interior(2.0 * proj - length),
                (false, false) => {
                    let half_chord = (r - line_dist).sqrt() * (r + line_dist).sqrt();
                    push_interior(proj - half_chord);
                    push_interior(proj + half_chord);
                }
            }
        }

        if self.contains_strict(bb) {
            nearest = 0.0;
        }
        if r < nearest - roundoff {
            return BrpArcReach::HeightOutOfRange {
                miss: Mm::try_new(r - nearest).expect("nearest is finite"),
            };
        }
        if r > farthest + roundoff {
            return BrpArcReach::HeightOutOfRange {
                miss: Mm::try_new(r - farthest).expect("farthest is finite"),
            };
        }

        crossings.sort_by(f64::total_cmp);
        crossings.dedup_by(|a, b| (*a - *b).abs() <= 1e-12);

        let mut front_delta = -180.0;
        let mut rear_delta = 180.0;
        let mut found_gap = false;
        if !crossings.is_empty() {
            for idx in 0..crossings.len() {
                let before = crossings[idx];
                let next = crossings[(idx + 1) % crossings.len()];
                let after = if idx + 1 == crossings.len() {
                    next + 360.0
                } else {
                    next
                };
                let mid_heading = ref_heading
                    .turn(Deg::try_new((before + after) / 2.0).expect("crossings are finite"));
                let midpoint = bb + Vector::along(mid_heading, height);
                if self.contains_strict(midpoint) {
                    continue;
                }
                if found_gap {
                    // Tangency/multi-gap fallback shouldn't happen on convex parallelograms;
                    // keep first interval defensively.
                    continue;
                }
                found_gap = true;
                front_delta = next;
                rear_delta = before;
                if rear_delta < front_delta {
                    rear_delta += 360.0;
                }
                if (front_delta + rear_delta) / 2.0 >= 180.0 {
                    front_delta -= 360.0;
                    rear_delta -= 360.0;
                }
            }
        }

        let min_heading = ref_heading
            .deg()
            .checked_add(Deg::try_new(front_delta).expect("front_delta is finite"))
            .expect("min_heading is finite");
        let max_heading = ref_heading
            .deg()
            .checked_add(Deg::try_new(rear_delta).expect("rear_delta is finite"))
            .expect("max_heading is finite");
        BrpArcReach::InRange {
            min_brp_angle: BrpAngle::from_ccw_heading(max_heading),
            max_brp_angle: BrpAngle::from_ccw_heading(min_heading),
        }
    }
}

/// Concrete front-cockpit selection reconstructing stem and spacer stack.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct CockpitSolution {
    pub stem: Stem,
    pub spacers: Mm,
    pub grip_oval_r: f64,
    pub placed_grip: Point<DynamicWorld>,
}

#[derive(Copy, Clone, Debug)]
struct NormalPt {
    minor: f64,
    major: f64,
}

#[derive(Copy, Clone, Debug)]
struct StemEntry {
    stem: Stem,
    base_grip: Point<DynamicWorld>,
    base_norm: NormalPt,
}

/// Exact front-cockpit reachability over discrete catalog stems and spacer steps.
#[derive(Clone, Debug)]
pub struct CockpitReach {
    bb: Point<DynamicWorld>,
    minor_per_mm: Vector<DynamicWorld>,
    major_per_mm: Vector<DynamicWorld>,
    spacer_heading: Heading<DynamicWorld>,
    spacer_per_mm: NormalPt,
    spacer_per_mm_sq: f64,
    spacer_step: Mm,
    max_spacers: Mm,
    last_spacer_idx: usize,
    stems: Vec<StemEntry>,
}

impl CockpitReach {
    pub fn new(
        frameset: &Frameset,
        handlebar: Handlebar,
        stems: &[Stem],
        spacer_step: Mm,
        grip_oval: GripOval,
    ) -> Result<Self, BikeError> {
        if stems.is_empty() {
            return Err(BikeError::InvalidInput(
                "cockpit reach requires at least one stem".into(),
            ));
        }
        if spacer_step <= Mm::ZERO {
            return Err(BikeError::InvalidInput(format!(
                "spacer step must be positive, got {spacer_step}"
            )));
        }
        if grip_oval.semi_minor <= Mm::ZERO || grip_oval.semi_major <= Mm::ZERO {
            return Err(BikeError::InvalidInput(
                "grip oval semi-axes must be positive".into(),
            ));
        }

        let max_spacers = frameset.max_spacers();
        let last_spacer_idx = if max_spacers == Mm::ZERO {
            0
        } else {
            let mut last =
                ((max_spacers.value() + FIT_BOUND_TOL_MM) / spacer_step.value()).floor() as usize;
            while last > 0
                && (last as f64) * spacer_step.value() > max_spacers.value() + FIT_BOUND_TOL_MM
            {
                last -= 1;
            }
            while ((last + 1) as f64) * spacer_step.value()
                <= max_spacers.value() + FIT_BOUND_TOL_MM
            {
                last += 1;
            }
            last
        };

        let bb = Point::<DynamicWorld>::origin();
        let major_per_mm = Vector::along(
            grip_oval.major_axis_heading,
            Mm::try_new(1.0 / grip_oval.semi_major.value())?,
        );
        let minor_per_mm = Vector::along(
            grip_oval.major_axis_heading.turn(Deg::from_const(-90.0)),
            Mm::try_new(1.0 / grip_oval.semi_minor.value())?,
        );
        let normalize = |v: Vector<DynamicWorld>| NormalPt {
            minor: v.dot(minor_per_mm),
            major: v.dot(major_per_mm),
        };

        let mut spacer_heading: Option<Heading<DynamicWorld>> = None;
        let mut entries = Vec::with_capacity(stems.len());
        for &stem in stems {
            let front = FrontAssembly::new(*frameset, stem, handlebar)?;
            let (base_grip, heading, _) = front.grip_segment();
            match spacer_heading {
                Some(first) => assert!(
                    (heading - first).wrapped().value().abs() < 1e-12,
                    "all stems on one frameset must share one steerer spacer heading"
                ),
                None => spacer_heading = Some(heading),
            }
            let base_norm = normalize(base_grip - bb);
            entries.push(StemEntry {
                stem,
                base_grip,
                base_norm,
            });
        }
        let spacer_heading = spacer_heading.expect("non-empty stems");
        let spacer_per_mm = normalize(Vector::along(spacer_heading, Mm::from_const(1.0)));
        let spacer_per_mm_sq =
            spacer_per_mm.minor * spacer_per_mm.minor + spacer_per_mm.major * spacer_per_mm.major;

        Ok(Self {
            bb,
            minor_per_mm,
            major_per_mm,
            spacer_heading,
            spacer_per_mm,
            spacer_per_mm_sq,
            spacer_step,
            max_spacers,
            last_spacer_idx,
            stems: entries,
        })
    }

    fn spacer_stack(&self, idx: usize) -> Mm {
        self.spacer_step
            .checked_mul(idx as f64)
            .map_or(self.max_spacers, |stack| stack.min(self.max_spacers))
    }

    /// Exact `[spacers = 0, spacers = max_spacers]` grip line segments in `DynamicWorld`.
    pub fn stem_segments(&self) -> Vec<(Stem, Point<DynamicWorld>, Point<DynamicWorld>)> {
        let top_offset = Vector::along(self.spacer_heading, self.max_spacers);
        self.stems
            .iter()
            .map(|e| (e.stem, e.base_grip, e.base_grip + top_offset))
            .collect()
    }

    /// Reconstructs the concrete stem and discrete spacer stack minimizing `grip_oval_r`.
    pub fn best_setup(&self, target_grip: Point<DynamicWorld>) -> CockpitSolution {
        let target_v = target_grip - self.bb;
        let target_norm = NormalPt {
            minor: target_v.dot(self.minor_per_mm),
            major: target_v.dot(self.major_per_mm),
        };

        let mut best: Option<(usize, usize, f64)> = None;
        for (i, entry) in self.stems.iter().enumerate() {
            let d_minor = entry.base_norm.minor - target_norm.minor;
            let d_major = entry.base_norm.major - target_norm.major;
            let ideal_mm = if self.spacer_per_mm_sq > 0.0 {
                -(d_minor * self.spacer_per_mm.minor + d_major * self.spacer_per_mm.major)
                    / self.spacer_per_mm_sq
            } else {
                0.0
            };
            let below_f = (ideal_mm / self.spacer_step.value()).floor();
            let below = if below_f.is_finite() && below_f >= 0.0 {
                (below_f as usize).min(self.last_spacer_idx)
            } else {
                0
            };
            let above = (below + 1).min(self.last_spacer_idx);

            for k in [below, above] {
                let stack = self.spacer_stack(k);
                let minor = d_minor + stack.value() * self.spacer_per_mm.minor;
                let major = d_major + stack.value() * self.spacer_per_mm.major;
                let r = minor.hypot(major);
                let better = match best {
                    None => true,
                    Some((_, _, best_r)) => r < best_r,
                };
                if better {
                    best = Some((i, k, r));
                }
            }
        }

        let (stem_idx, stack_idx, grip_oval_r) = best.expect("non-empty stems");
        let entry = self.stems[stem_idx];
        let spacers = self.spacer_stack(stack_idx);
        let placed_grip = entry.base_grip + Vector::along(self.spacer_heading, spacers);
        CockpitSolution {
            stem: entry.stem,
            spacers,
            grip_oval_r,
            placed_grip,
        }
    }

    pub fn hand_reachable(&self, target_grip: Point<DynamicWorld>) -> bool {
        self.best_setup(target_grip).grip_oval_r <= 1.0 + FIT_BOUND_TOL_MM
    }
}

/// Complete exact 2D reachability model for one frameset + cockpit option set.
#[derive(Clone, Debug)]
pub struct FramesetReach {
    frameset: Frameset,
    brp: BrpParallelogram,
    cockpit: CockpitReach,
}

impl FramesetReach {
    #[expect(
        clippy::too_many_arguments,
        reason = "each argument is a separate part or setting of the build being measured"
    )]
    pub fn new(
        frameset: Frameset,
        post: Seatpost,
        saddle: Saddle,
        dynamic_rail_pitch: Deg,
        handlebar: Handlebar,
        stems: &[Stem],
        spacer_step: Mm,
        grip_oval: GripOval,
    ) -> Result<Self, BikeError> {
        let brp = BrpParallelogram::new(&frameset, post, saddle, dynamic_rail_pitch)?;
        let cockpit = CockpitReach::new(&frameset, handlebar, stems, spacer_step, grip_oval)?;
        Ok(Self {
            frameset,
            brp,
            cockpit,
        })
    }

    pub const fn frameset(&self) -> &Frameset {
        &self.frameset
    }
    pub const fn brp(&self) -> &BrpParallelogram {
        &self.brp
    }
    pub const fn cockpit(&self) -> &CockpitReach {
        &self.cockpit
    }

    pub fn evaluate(&self, target: FitTarget) -> FitOutcome {
        let arc = self.brp.intersect_height(target.brp.height);
        let (min_sa, max_sa) = match arc {
            BrpArcReach::HeightOutOfRange { miss } => {
                return FitOutcome::BrpHeightOutOfRange { miss };
            }
            BrpArcReach::InRange {
                min_brp_angle,
                max_brp_angle,
            } => (min_brp_angle, max_brp_angle),
        };

        let brp_pt = target.brp_point();
        let Some((insertion, rail_offset)) = self.brp.solve_exact(brp_pt) else {
            let mid = (min_sa.value() + max_sa.value()) / 2.0;
            let wrapped_sa = mid
                + Deg::try_new(target.brp.brp_angle.value() - mid)
                    .expect("finite")
                    .wrapped()
                    .value();
            let angle_miss = if wrapped_sa < min_sa.value() {
                Deg::try_new(wrapped_sa - min_sa.value()).expect("finite")
            } else if wrapped_sa > max_sa.value() {
                Deg::try_new(wrapped_sa - max_sa.value()).expect("finite")
            } else {
                Deg::ZERO
            };
            let (raw_ins, raw_rail) = self
                .brp
                .solve_unclamped(brp_pt)
                .unwrap_or((self.brp.insertion_range().0, self.brp.rail_range().0));
            let (ins_min, ins_max) = self.brp.insertion_range();
            let (rail_min, rail_max) = self.brp.rail_range();
            return FitOutcome::RailLimit {
                angle_miss,
                clamped_insertion: raw_ins.clamp(ins_min, ins_max),
                clamped_rail_offset: raw_rail.clamp(rail_min, rail_max),
            };
        };

        let best = self.cockpit.best_setup(target.grip_point());
        if best.grip_oval_r <= 1.0 + FIT_BOUND_TOL_MM {
            FitOutcome::Reachable {
                insertion,
                rail_offset,
                spacers: best.spacers,
                stem_length: best.stem.length(),
                stem_angle: best.stem.angle(),
                grip_oval_r: best.grip_oval_r,
            }
        } else {
            FitOutcome::HandsOutOfRange {
                best_grip_oval_r: best.grip_oval_r,
                insertion,
                rail_offset,
            }
        }
    }

    /// Evaluates v1's 651-point hand neighborhood around `brp_pt`:
    /// `21` distances (`nominal_distance + [-10..=+10] mm`) × `31` elevation angles
    /// (`nominal_elevation + [-1.0°..=+2.0°]` in `0.1°` steps).
    pub fn count_passing_hands_in_v1_neighborhood(
        &self,
        brp_pt: Point<DynamicWorld>,
        nominal_distance: Mm,
        nominal_elevation: Deg,
    ) -> usize {
        let mut passing = 0;
        for d_mm in -10..=10 {
            let dist = nominal_distance
                .checked_add(Mm::try_new(d_mm as f64).expect("integer offset is finite"))
                .expect("neighborhood distance is finite");
            for tenth in -10..=20 {
                let elev = Heading::new(
                    nominal_elevation
                        .checked_add(
                            Deg::try_new(tenth as f64 / 10.0).expect("tenth offset is finite"),
                        )
                        .expect("neighborhood elevation is finite"),
                );
                let grip = brp_pt + Vector::along(elev, dist);
                if self.cockpit.hand_reachable(grip) {
                    passing += 1;
                }
            }
        }
        passing
    }
}
