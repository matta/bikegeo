use bike::{
    BikeError, CockpitReach, Deg, Heading, LoadState, Mm, PlacedPoint, TargetEllipse, Vector, World,
};

/// Dimensionless tolerance on normalized grip-oval radius `r <= 1 + FIT_OVAL_TOLERANCE`.
pub const FIT_OVAL_TOLERANCE: f64 = 1e-9;

/// Minimum allowed grip-oval semi-axis length in millimeters so reciprocal scaling
/// stays finite and well-conditioned.
pub(crate) const MIN_GRIP_OVAL_SEMI_AXIS_MM: f64 = 1e-6;

/// Elliptical `HandGrip` acceptance region centered on the target `HandGrip`.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct GripOval {
    /// Minor semi-axis length in millimeters (must be `>= 1e-6`).
    pub semi_minor: Mm,
    /// Major semi-axis length in millimeters (must be `>= 1e-6`).
    pub semi_major: Mm,
    /// World heading of the major axis.
    pub major_axis_heading: Heading<World>,
}

impl From<TargetEllipse> for GripOval {
    fn from(ellipse: TargetEllipse) -> Self {
        Self {
            semi_minor: ellipse.semi_minor,
            semi_major: ellipse.semi_major,
            major_axis_heading: ellipse.major_axis_heading,
        }
    }
}

impl From<GripOval> for TargetEllipse {
    fn from(oval: GripOval) -> Self {
        Self {
            semi_minor: oval.semi_minor,
            semi_major: oval.semi_major,
            major_axis_heading: oval.major_axis_heading,
        }
    }
}

impl GripOval {
    /// Rejects semi-axes below `1e-6 mm` or whose reciprocal overflows.
    ///
    /// # Errors
    ///
    /// Returns [`BikeError::InvalidInput`] if `semi_minor` or `semi_major` is below
    /// `1e-6 mm` or has a non-finite reciprocal.
    pub fn validate(self) -> Result<(), BikeError> {
        let min_axis = Mm::from_const(MIN_GRIP_OVAL_SEMI_AXIS_MM);
        if self.semi_minor < min_axis
            || self.semi_major < min_axis
            || !(1.0 / self.semi_minor.value()).is_finite()
            || !(1.0 / self.semi_major.value()).is_finite()
        {
            return Err(BikeError::InvalidInput(format!(
                "grip oval semi-axes must be >= {MIN_GRIP_OVAL_SEMI_AXIS_MM} mm"
            )));
        }
        Ok(())
    }

    /// Normalizes `placed` relative to `center` against the oval semi-axes.
    ///
    /// # Errors
    ///
    /// Returns [`BikeError::LoadStateMismatch`] when `center` or `placed` is not
    /// dynamic, or [`BikeError::InvalidInput`] for semi-axes below `1e-6 mm` or
    /// non-finite normalized radius.
    pub fn normalized_radius(
        self,
        center: PlacedPoint,
        placed: PlacedPoint,
    ) -> Result<f64, BikeError> {
        if center.load_state() != LoadState::Dynamic {
            return Err(BikeError::LoadStateMismatch {
                expected: LoadState::Dynamic,
                actual: center.load_state(),
            });
        }
        if placed.load_state() != LoadState::Dynamic {
            return Err(BikeError::LoadStateMismatch {
                expected: LoadState::Dynamic,
                actual: placed.load_state(),
            });
        }
        self.validate()?;
        self.normalized_delta(placed.point() - center.point())
    }

    /// Normalizes a spindle-relative `placed_offset` relative to `target_offset`.
    ///
    /// # Errors
    ///
    /// Returns [`BikeError::InvalidInput`] for semi-axes below `1e-6 mm` or
    /// non-finite normalized radius.
    pub fn normalized_radius_offset(
        self,
        target_offset: Vector<World>,
        placed_offset: Vector<World>,
    ) -> Result<f64, BikeError> {
        self.validate()?;
        self.normalized_delta(placed_offset - target_offset)
    }

    /// Normalizes a precomputed `grip_error` vector (`placed_grip - target_grip`)
    /// against the oval semi-axes.
    ///
    /// # Errors
    ///
    /// Returns [`BikeError::InvalidInput`] for semi-axes below `1e-6 mm` or
    /// non-finite normalized radius.
    pub fn normalized_error(self, grip_error: Vector<World>) -> Result<f64, BikeError> {
        self.validate()?;
        self.normalized_delta(grip_error)
    }

    /// Reports whether any discrete `(tree_index, spacers)` step in `cockpit` lands
    /// inside `self` around `target_grip_offset`.
    ///
    /// # Errors
    ///
    /// Returns [`BikeError::InvalidInput`] if `self` has semi-axes below `1e-6 mm`
    /// or if normalized step error overflows finite floating-point representation.
    pub fn hand_reachable(
        self,
        cockpit: &CockpitReach,
        target_grip_offset: Vector<World>,
    ) -> Result<bool, BikeError> {
        self.validate()?;
        let major_per_mm = Vector::along(
            self.major_axis_heading,
            Mm::try_new(1.0 / self.semi_major.value())?,
        );
        let minor_per_mm = Vector::along(
            self.major_axis_heading.turn(Deg::from_const(-90.0)),
            Mm::try_new(1.0 / self.semi_minor.value())?,
        );
        let target_minor = target_grip_offset.dot(minor_per_mm);
        let target_major = target_grip_offset.dot(major_per_mm);

        for axis in cockpit.stem_axes() {
            let base_minor = axis.base_grip_offset.dot(minor_per_mm);
            let base_major = axis.base_grip_offset.dot(major_per_mm);
            let spacer_unit = Vector::along(axis.spacer_heading, Mm::from_const(1.0));
            let step_minor = spacer_unit.dot(minor_per_mm);
            let step_major = spacer_unit.dot(major_per_mm);
            let step_norm_sq = step_minor * step_minor + step_major * step_major;

            let d_minor = base_minor - target_minor;
            let d_major = base_major - target_major;
            let ideal_travel = if step_norm_sq > 0.0 {
                -(d_minor * step_minor + d_major * step_major) / step_norm_sq
            } else {
                0.0
            };
            let span = (axis.max_spacers.value() - axis.min_spacers.value()).max(0.0);
            let clamped_travel = if ideal_travel.is_finite() {
                ideal_travel.clamp(0.0, span)
            } else {
                0.0
            };

            for step in cockpit.bracketing_steps(
                axis.tree_index,
                Mm::try_new(clamped_travel)?,
                target_grip_offset,
            )? {
                if self.normalized_delta(step.grip_error)? <= 1.0 + FIT_OVAL_TOLERANCE {
                    return Ok(true);
                }
            }
        }
        Ok(false)
    }

    fn normalized_delta(self, delta: Vector<World>) -> Result<f64, BikeError> {
        if !delta.dx().value().is_finite() || !delta.dy().value().is_finite() {
            return Err(BikeError::InvalidInput(
                "grip oval delta vector components must be finite".into(),
            ));
        }
        let major_dir = Vector::along(self.major_axis_heading, Mm::from_const(1.0));
        let minor_dir = Vector::along(
            self.major_axis_heading.turn(Deg::from_const(-90.0)),
            Mm::from_const(1.0),
        );
        let minor = delta.dot(minor_dir) / self.semi_minor.value();
        let major = delta.dot(major_dir) / self.semi_major.value();
        let radius = minor.hypot(major);
        if !radius.is_finite() {
            return Err(BikeError::InvalidInput(
                "normalized grip oval radius overflows finite float".into(),
            ));
        }
        Ok(radius)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use bike::{
        BikeParts, BottomBracketSpec, ForkSpec, FrameChart, FrameSpec, HandlebarSpec, LowerBore,
        LowerCupSpec, LowerCupStandard, PartLocal, Point, ReachDimension, SaddleMeasurements,
        SaddleSpec, SeatTubeDimension, SeatpostSpec, Steerer, StemSpec, UpperHeadsetSpec,
        WheelSpec, assemble_bike,
    };

    #[test]
    fn grip_oval_rejects_static_points_and_non_positive_axes() {
        let oval = GripOval {
            semi_minor: Mm::from_const(10.0),
            semi_major: Mm::from_const(20.0),
            major_axis_heading: Heading::new(Deg::from_const(45.0)),
        };
        let static_center = PlacedPoint::new(
            Point::new(Mm::from_const(400.0), Mm::from_const(700.0)),
            LoadState::Static,
        );
        let dyn_center = PlacedPoint::new(
            Point::new(Mm::from_const(400.0), Mm::from_const(700.0)),
            LoadState::Dynamic,
        );
        let static_pt = PlacedPoint::new(
            Point::new(Mm::from_const(405.0), Mm::from_const(705.0)),
            LoadState::Static,
        );
        let dyn_pt = PlacedPoint::new(
            Point::new(Mm::from_const(405.0), Mm::from_const(705.0)),
            LoadState::Dynamic,
        );

        let mismatch = BikeError::LoadStateMismatch {
            expected: LoadState::Dynamic,
            actual: LoadState::Static,
        };
        assert_eq!(
            oval.normalized_radius(static_center, dyn_pt).unwrap_err(),
            mismatch
        );
        assert_eq!(
            oval.normalized_radius(dyn_center, static_pt).unwrap_err(),
            mismatch
        );
        assert!(oval.normalized_radius(dyn_center, dyn_pt).is_ok());

        let bad_oval = GripOval {
            semi_minor: Mm::ZERO,
            ..oval
        };
        assert!(matches!(
            bad_oval.normalized_radius(dyn_center, dyn_pt).unwrap_err(),
            BikeError::InvalidInput(_)
        ));
        assert!(matches!(
            bad_oval
                .normalized_radius_offset(
                    Vector::new(Mm::ZERO, Mm::ZERO),
                    Vector::new(Mm::from_const(5.0), Mm::ZERO),
                )
                .unwrap_err(),
            BikeError::InvalidInput(_)
        ));
        assert!(matches!(
            bad_oval
                .normalized_error(Vector::new(Mm::from_const(5.0), Mm::ZERO))
                .unwrap_err(),
            BikeError::InvalidInput(_)
        ));

        for tiny in [1e-320, 1e-7] {
            let tiny_minor = GripOval {
                semi_minor: Mm::from_const(tiny),
                ..oval
            };
            assert!(matches!(
                tiny_minor.validate().unwrap_err(),
                BikeError::InvalidInput(_)
            ));
            let tiny_major = GripOval {
                semi_major: Mm::from_const(tiny),
                ..oval
            };
            assert!(matches!(
                tiny_major.validate().unwrap_err(),
                BikeError::InvalidInput(_)
            ));
        }

        let min_valid = GripOval {
            semi_minor: Mm::from_const(MIN_GRIP_OVAL_SEMI_AXIS_MM),
            semi_major: Mm::from_const(MIN_GRIP_OVAL_SEMI_AXIS_MM),
            major_axis_heading: Heading::new(Deg::ZERO),
        };
        let huge_delta = Vector::new(Mm::from_const(1e305), Mm::ZERO);
        assert!(matches!(
            min_valid.normalized_error(huge_delta).unwrap_err(),
            BikeError::InvalidInput(msg) if msg.contains("overflows")
        ));
        assert!(matches!(
            min_valid
                .normalized_radius_offset(Vector::new(Mm::ZERO, Mm::ZERO), huge_delta)
                .unwrap_err(),
            BikeError::InvalidInput(msg) if msg.contains("overflows")
        ));
        let huge_pt = PlacedPoint::new(
            Point::new(Mm::from_const(1e305), Mm::ZERO),
            LoadState::Dynamic,
        );
        assert!(matches!(
            min_valid.normalized_radius(dyn_center, huge_pt).unwrap_err(),
            BikeError::InvalidInput(msg) if msg.contains("overflows")
        ));
    }

    #[test]
    fn hand_reachable_matches_exhaustive_cockpit_steps() {
        let frame = FrameSpec::new(FrameChart {
            reach: ReachDimension::Reach(Mm::from_const(430.0)),
            stack: Mm::from_const(635.0),
            head_tube_angle: Deg::from_const(68.0),
            seat_tube_angle: Deg::from_const(74.0),
            head_tube_length: Mm::from_const(120.0),
            seat_tube: SeatTubeDimension::Length(Mm::from_const(490.0)),
            bb_drop: Mm::from_const(70.0),
            chainstay: Mm::from_const(445.0),
            lower_bore: LowerBore::Pressed44,
            min_post_insertion: Mm::ZERO,
            max_post_insertion: Mm::from_const(290.0),
        })
        .unwrap();
        let wheel = WheelSpec::new(Mm::from_const(372.0)).unwrap();
        let mut trees = Vec::new();
        let mut dyn_load = None;
        for len in [60.0, 80.0, 100.0] {
            let assembled = assemble_bike(
                &BikeParts {
                    frame,
                    bottom_bracket: BottomBracketSpec::concentric(),
                    lower_cup: LowerCupSpec::new(LowerCupStandard::Ec44, Mm::from_const(12.0))
                        .unwrap(),
                    upper_headset: UpperHeadsetSpec::new(Mm::from_const(6.0)).unwrap(),
                    fork: ForkSpec::rigid(
                        Mm::from_const(490.0),
                        Mm::from_const(44.0),
                        Steerer::Tapered,
                    )
                    .unwrap(),
                    rear_wheel: wheel,
                    front_wheel: wheel,
                    seatpost: SeatpostSpec::rigid(
                        Mm::from_const(380.0),
                        Mm::from_const(100.0),
                        Mm::from_const(280.0),
                        Mm::ZERO,
                        Mm::from_const(42.0),
                    )
                    .unwrap(),
                    saddle: SaddleSpec::new(SaddleMeasurements {
                        rail_center_to_brp: Mm::from_const(20.0),
                        rail_center_to_sit_bones: Mm::from_const(-47.0),
                        rail_to_brp_height: Mm::from_const(37.25),
                        sit_bones_elevation: Mm::from_const(12.75),
                        rail_length: Mm::from_const(60.0),
                        nose_x: Mm::from_const(148.0),
                        tail_x: Mm::from_const(-127.0),
                        level_rail_pitch: Deg::from_const(5.0),
                    })
                    .unwrap(),
                    stem: StemSpec::new(
                        Mm::from_const(40.0),
                        Mm::try_new(len).unwrap(),
                        Deg::from_const(6.0),
                    )
                    .unwrap(),
                    handlebar: HandlebarSpec::new(Vector::<PartLocal>::new(
                        Mm::from_const(-58.2),
                        Mm::from_const(36.7),
                    ))
                    .unwrap(),
                },
                None,
                Mm::from_const(30.0),
            )
            .unwrap();
            if dyn_load.is_none() {
                dyn_load = Some(assembled.dynamic_load);
            }
            trees.push(assembled.tree);
        }
        let cockpit = CockpitReach::from_trees(
            &trees,
            &dyn_load.unwrap(),
            Heading::new(Deg::ZERO),
            None,
            Mm::from_const(5.0),
        )
        .unwrap();
        let oval = GripOval {
            semi_minor: Mm::from_const(10.0),
            semi_major: Mm::from_const(20.0),
            major_axis_heading: Heading::new(Deg::from_const(60.0)),
        };

        let (_, g0, g1) = cockpit.stem_segments()[1];
        let on_segment = (g0 + g1).scale(0.5);
        let far_target = Vector::new(Mm::from_const(900.0), Mm::from_const(900.0));
        let near_edge =
            g0 + Vector::along(Heading::new(Deg::from_const(60.0)), Mm::from_const(19.5));

        for target in [on_segment, near_edge, far_target] {
            let exhaustive = cockpit.all_steps(target).into_iter().any(|step| {
                oval.normalized_error(step.grip_error).unwrap() <= 1.0 + FIT_OVAL_TOLERANCE
            });
            assert_eq!(oval.hand_reachable(&cockpit, target).unwrap(), exhaustive);
        }

        let bad_oval = GripOval {
            semi_major: Mm::ZERO,
            ..oval
        };
        assert!(matches!(
            bad_oval.hand_reachable(&cockpit, on_segment).unwrap_err(),
            BikeError::InvalidInput(_)
        ));
    }
}
