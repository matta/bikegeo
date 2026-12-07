use crate::bike::{Frameset, front_grip_in_dynamic, rear_brp_in_dynamic};
use crate::error::BikeError;
use crate::fit::{FitOutcome, FitTarget, GripOval};
use crate::geometry::{DynamicWorld, Heading, Point, Vector};
use crate::parts::{Handlebar, Saddle, Seatpost, Stem};
use crate::units::{Deg, EffectiveSeatAngle, Mm};

/// Tolerance matching v1 `fitBoundTolMm` so analytical reachability agrees with
/// forward placement and discrete coverage at hardware limits.
pub const FIT_BOUND_TOL_MM: f64 = 1e-9;

/// Exact reachability of BRP on the fixed-height circle centered at BB.
#[derive(Copy, Clone, Debug, PartialEq)]
pub enum BrpArcReach {
    InRange {
        min_seat_angle: EffectiveSeatAngle,
        max_seat_angle: EffectiveSeatAngle,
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
        if !dynamic_rail_pitch.is_finite() {
            return Err(BikeError::InvalidInput(
                "dynamic rail pitch must be finite".into(),
            ));
        }
        let (frame_min_ins, frame_max_ins) = frameset.frame().allowed_insertion();
        let (post_min_ins, post_max_ins) = post.insertion_limits();
        let min_ins = Mm(frame_min_ins.0.max(post_min_ins.0));
        let max_ins = Mm(frame_max_ins.0.min(post_max_ins.0));
        if min_ins.0 > max_ins.0 {
            return Err(BikeError::InvalidInput(format!(
                "frame and seatpost have no overlapping insertion range [{min_ins}, {max_ins}]"
            )));
        }
        let rail_limit = saddle.rail_offset_limit(post.rail_clamp_length())?;
        let rail_range = (-rail_limit, rail_limit);

        let c0 = rear_brp_in_dynamic(frameset, post, saddle, dynamic_rail_pitch, min_ins, -rail_limit);
        let c1 = rear_brp_in_dynamic(frameset, post, saddle, dynamic_rail_pitch, max_ins, -rail_limit);
        let c2 = rear_brp_in_dynamic(frameset, post, saddle, dynamic_rail_pitch, max_ins, rail_limit);
        let c3 = rear_brp_in_dynamic(frameset, post, saddle, dynamic_rail_pitch, min_ins, rail_limit);

        let dyn_fs = frameset.place_dynamic();
        // Increasing insertion moves the seatpost down the seat tube;
        // increasing rail_offset slides the saddle rearward along the rails.
        let ins_heading = dyn_fs.seat_axis.turn(Deg(180.0)).heading();
        let rail_heading = Heading::<DynamicWorld>::new(dynamic_rail_pitch + Deg(180.0));
        if (c1 - c0)
            .decompose_along(ins_heading, rail_heading)
            .is_none()
        {
            return Err(BikeError::InvalidInput(
                "saddle rail pitch is parallel to the seat axis".into(),
            ));
        }

        Ok(Self {
            origin: c0,
            ins_heading,
            rail_heading,
            ins_range: (min_ins, max_ins),
            rail_range,
            corners: [c0, c1, c2, c3],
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
        let (d_ins, d_rail) = (target - self.origin).decompose_along(self.ins_heading, self.rail_heading)?;
        Some((self.ins_range.0 + d_ins, self.rail_range.0 + d_rail))
    }

    pub fn solve_exact(&self, target: Point<DynamicWorld>) -> Option<(Mm, Mm)> {
        let (ins, rail) = self.solve_unclamped(target)?;
        if ins.0 >= self.ins_range.0.0 - FIT_BOUND_TOL_MM
            && ins.0 <= self.ins_range.1.0 + FIT_BOUND_TOL_MM
            && rail.0 >= self.rail_range.0.0 - FIT_BOUND_TOL_MM
            && rail.0 <= self.rail_range.1.0 + FIT_BOUND_TOL_MM
        {
            Some((
                Mm(ins.0.clamp(self.ins_range.0.0, self.ins_range.1.0)),
                Mm(rail.0.clamp(self.rail_range.0.0, self.rail_range.1.0)),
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
        ins.0 >= self.ins_range.0.0
            && ins.0 <= self.ins_range.1.0
            && rail.0 >= self.rail_range.0.0
            && rail.0 <= self.rail_range.1.0
    }

    /// Exact analytical intersection between the BRP parallelogram and the
    /// circle centered at BB of radius `height`.
    pub fn intersect_height(&self, height: Mm) -> BrpArcReach {
        let r = height.0;
        if !r.is_finite() || r <= 0.0 {
            return BrpArcReach::HeightOutOfRange { miss: height };
        }
        let roundoff = 4.0 * (r - f64::from_bits(r.to_bits() - 1));
        let bb = Point::<DynamicWorld>::origin();
        let ref_heading = (self.corners[0] - bb)
            .heading()
            .unwrap_or_else(|| Heading::new(Deg(90.0)));

        let mut nearest = f64::INFINITY;
        let mut farthest = 0.0_f64;
        let mut crossings: Vec<f64> = Vec::new();
        let mut push_crossing = |radial: Vector<DynamicWorld>| {
            if let Some(h) = radial.heading() {
                crossings.push((h - ref_heading).wrapped().0);
            }
        };

        for i in 0..4 {
            let start = self.corners[i] - bb;
            let end = self.corners[(i + 1) % 4] - bb;
            let start_h = start.norm().0;
            let end_h = end.norm().0;
            farthest = farthest.max(start_h);
            let start_on = (start_h - r).abs() <= roundoff;
            let end_on = (end_h - r).abs() <= roundoff;
            if start_on {
                push_crossing(start);
            }
            let edge = end - start;
            let length = edge.norm().0;
            if length == 0.0 {
                nearest = nearest.min(start_h);
                continue;
            }
            let dir = edge.scale(1.0 / length);
            let proj = (-start).dot(dir);
            let closest = (start + dir.scale(proj.clamp(0.0, length))).norm().0;
            nearest = nearest.min(closest);

            if r < closest - roundoff || r > start_h.max(end_h) + roundoff {
                continue;
            }
            let line_dist = (start + dir.scale(proj)).norm().0;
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
                miss: Mm(r - nearest),
            };
        }
        if r > farthest + roundoff {
            return BrpArcReach::HeightOutOfRange {
                miss: Mm(r - farthest),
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
                let mid_heading = ref_heading.turn(Deg((before + after) / 2.0));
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

        let min_heading = ref_heading.deg() + Deg(front_delta);
        let max_heading = ref_heading.deg() + Deg(rear_delta);
        BrpArcReach::InRange {
            min_seat_angle: EffectiveSeatAngle::from_ccw_heading(max_heading),
            max_seat_angle: EffectiveSeatAngle::from_ccw_heading(min_heading),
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
        if !spacer_step.is_finite() || spacer_step.0 <= 0.0 {
            return Err(BikeError::InvalidInput(format!(
                "spacer step must be positive, got {spacer_step}"
            )));
        }
        if !grip_oval.semi_minor.is_finite()
            || grip_oval.semi_minor.0 <= 0.0
            || !grip_oval.semi_major.is_finite()
            || grip_oval.semi_major.0 <= 0.0
        {
            return Err(BikeError::InvalidInput(
                "grip oval semi-axes must be positive".into(),
            ));
        }

        let max_spacers = frameset.max_spacers();
        let last_spacer_idx = if max_spacers.0 == 0.0 {
            0
        } else {
            let mut last = ((max_spacers.0 + FIT_BOUND_TOL_MM) / spacer_step.0).floor() as usize;
            while last > 0 && (last as f64) * spacer_step.0 > max_spacers.0 + FIT_BOUND_TOL_MM {
                last -= 1;
            }
            while ((last + 1) as f64) * spacer_step.0 <= max_spacers.0 + FIT_BOUND_TOL_MM {
                last += 1;
            }
            last
        };

        let bb = Point::<DynamicWorld>::origin();
        let major_per_mm = Vector::along(
            grip_oval.major_axis_heading,
            Mm(1.0 / grip_oval.semi_major.0),
        );
        let minor_per_mm = Vector::along(
            grip_oval.major_axis_heading.turn(Deg(-90.0)),
            Mm(1.0 / grip_oval.semi_minor.0),
        );
        let normalize = |v: Vector<DynamicWorld>| NormalPt {
            minor: v.dot(minor_per_mm),
            major: v.dot(major_per_mm),
        };

        let dyn_fs = frameset.place_dynamic();
        let spacer_heading = dyn_fs.head_tube_top.heading();
        let spacer_per_mm = normalize(Vector::along(spacer_heading, Mm(1.0)));
        let spacer_per_mm_sq =
            spacer_per_mm.minor * spacer_per_mm.minor + spacer_per_mm.major * spacer_per_mm.major;

        let mut entries = Vec::with_capacity(stems.len());
        for &stem in stems {
            let base_grip = front_grip_in_dynamic(frameset, stem, handlebar, Mm::ZERO);
            let base_norm = normalize(base_grip - bb);
            entries.push(StemEntry {
                stem,
                base_grip,
                base_norm,
            });
        }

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
        Mm(((idx as f64) * self.spacer_step.0).min(self.max_spacers.0))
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
            let below_f = (ideal_mm / self.spacer_step.0).floor();
            let below = if below_f.is_finite() && below_f >= 0.0 {
                (below_f as usize).min(self.last_spacer_idx)
            } else {
                0
            };
            let above = (below + 1).min(self.last_spacer_idx);

            for k in [below, above] {
                let stack = self.spacer_stack(k);
                let minor = d_minor + stack.0 * self.spacer_per_mm.minor;
                let major = d_major + stack.0 * self.spacer_per_mm.major;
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
    #[allow(clippy::too_many_arguments)]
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
                min_seat_angle,
                max_seat_angle,
            } => (min_seat_angle, max_seat_angle),
        };

        let brp_pt = target.brp_point();
        let Some((insertion, rail_offset)) = self.brp.solve_exact(brp_pt) else {
            let mid = (min_sa.0 + max_sa.0) / 2.0;
            let wrapped_sa = mid + Deg(target.brp.seat_angle.0 - mid).wrapped().0;
            let angle_miss = if wrapped_sa < min_sa.0 {
                Deg(wrapped_sa - min_sa.0)
            } else if wrapped_sa > max_sa.0 {
                Deg(wrapped_sa - max_sa.0)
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
                clamped_insertion: Mm(raw_ins.0.clamp(ins_min.0, ins_max.0)),
                clamped_rail_offset: Mm(raw_rail.0.clamp(rail_min.0, rail_max.0)),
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
            let dist = Mm(nominal_distance.0 + d_mm as f64);
            for tenth in -10..=20 {
                let elev = Heading::new(nominal_elevation + Deg(tenth as f64 / 10.0));
                let grip = brp_pt + Vector::along(elev, dist);
                if self.cockpit.hand_reachable(grip) {
                    passing += 1;
                }
            }
        }
        passing
    }
}
