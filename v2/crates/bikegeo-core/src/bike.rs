use crate::error::BikeError;
use crate::geometry::{
    DynamicWorld, ForkLocal, FrameLocal, HandlebarLocal, Heading, Point, Pose, RailClampLocal,
    SaddleLocal, SeatTubeCollar, SeatpostCradle, SeatpostLocal, SpacerBaseLocal, SpacerMountLocal,
    StaticWorld, SteererLocal, StemLocal, Transform, Vector, WorldSpace,
};
use crate::mates::{BoundedSlide, DynamicAngleClamp, LoadDeflection, SlideDirection, level_axles};
use crate::parts::{Fork, Frame, Handlebar, LowerCup, Saddle, Seatpost, Stem, check_shis};
use crate::units::{Deg, LoadState, Mm};

/// Validated, immutable frameset: bare frame + lower cup + upper stack + fork + wheels.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct Frameset {
    frame: Frame,
    lower_cup: LowerCup,
    upper_stack: Mm,
    max_spacers: Mm,
    fork: Fork,
    wheel_radius: Mm,
    fork_in_frame: Transform<ForkLocal, FrameLocal>,
}

impl Frameset {
    pub fn mate(
        frame: Frame,
        lower_cup: LowerCup,
        upper_stack: Mm,
        max_spacers: Mm,
        fork: Fork,
        wheel_radius: Mm,
    ) -> Result<Self, BikeError> {
        check_shis(frame.lower_bore(), lower_cup, fork.steerer())?;
        if !upper_stack.is_finite() || upper_stack.0 < 0.0 {
            return Err(BikeError::InvalidInput(format!(
                "upper headset stack must be non-negative, got {upper_stack}"
            )));
        }
        if !max_spacers.is_finite() || max_spacers.0 < 0.0 {
            return Err(BikeError::InvalidInput(format!(
                "max spacers must be non-negative, got {max_spacers}"
            )));
        }
        if !wheel_radius.is_finite() || wheel_radius.0 <= 0.0 {
            return Err(BikeError::InvalidInput(format!(
                "wheel radius must be positive, got {wheel_radius}"
            )));
        }

        let fork_in_frame = lower_cup
            .fork_in_lower_headset()
            .compose(frame.lower_headset_in_frame());

        Ok(Self {
            frame,
            lower_cup,
            upper_stack,
            max_spacers,
            fork,
            wheel_radius,
            fork_in_frame,
        })
    }

    pub const fn frame(&self) -> Frame {
        self.frame
    }
    pub const fn lower_cup(&self) -> LowerCup {
        self.lower_cup
    }
    pub const fn upper_stack(&self) -> Mm {
        self.upper_stack
    }
    pub const fn max_spacers(&self) -> Mm {
        self.max_spacers
    }
    pub const fn fork(&self) -> Fork {
        self.fork
    }
    pub const fn wheel_radius(&self) -> Mm {
        self.wheel_radius
    }

    pub fn place_static(&self) -> FramesetPlacement<StaticWorld> {
        self.place_in()
    }

    pub fn place_dynamic(&self) -> FramesetPlacement<DynamicWorld> {
        self.place_in()
    }

    fn place_in<W: WorldSpace>(&self) -> FramesetPlacement<W> {
        let axle_in_fork = self.fork.axle_deflection().origin(W::LOAD_STATE);
        let axle_in_frame = self.fork_in_frame.apply_point(axle_in_fork);
        let (frame_to_world, rear_tire_contact, front_tire_contact) =
            level_axles::<W>(self.frame.rear_axle(), axle_in_frame, self.wheel_radius);

        let bb = frame_to_world.pose_in_dst();
        let rear_axle = frame_to_world.apply_pose(Pose::new(
            self.frame.rear_axle(),
            Heading::new(Deg::ZERO),
        ));
        let seat_axis = frame_to_world.apply_pose(self.frame.seat_axis());
        let collar_in_world = self.frame.collar_in_frame().compose(frame_to_world);
        let seat_tube_top = collar_in_world.pose_in_dst();

        let steerer_in_world = self.frame.steerer_in_frame().compose(frame_to_world);
        let head_tube_top = steerer_in_world.pose_in_dst();
        let lower_headset_in_world = self
            .frame
            .lower_headset_in_frame()
            .compose(frame_to_world);
        let head_tube_bottom = lower_headset_in_world.pose_in_dst();

        let fork_in_world = self.fork_in_frame.compose(frame_to_world);
        let lower_cup_bottom = fork_in_world.pose_in_dst();
        let front_axle = fork_in_world.apply_pose(Pose::new(
            axle_in_fork,
            Heading::new(Deg(90.0)),
        ));

        FramesetPlacement {
            bb,
            rear_axle,
            rear_tire_contact,
            seat_axis,
            seat_tube_top,
            head_tube_top,
            head_tube_bottom,
            lower_cup_bottom,
            front_axle,
            front_tire_contact,
            frame_to_world,
            collar_in_world,
            steerer_in_world,
        }
    }
}

/// Leveled frameset landmarks in world space `W` (`StaticWorld` or `DynamicWorld`).
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct FramesetPlacement<W> {
    pub bb: Pose<W>,
    pub rear_axle: Pose<W>,
    pub rear_tire_contact: Pose<W>,
    pub seat_axis: Pose<W>,
    pub seat_tube_top: Pose<W>,
    pub head_tube_top: Pose<W>,
    pub head_tube_bottom: Pose<W>,
    pub lower_cup_bottom: Pose<W>,
    pub front_axle: Pose<W>,
    pub front_tire_contact: Pose<W>,
    pub frame_to_world: Transform<FrameLocal, W>,
    pub collar_in_world: Transform<SeatTubeCollar, W>,
    pub steerer_in_world: Transform<SteererLocal, W>,
}

impl<W> FramesetPlacement<W> {
    pub fn pitch(&self) -> Deg {
        self.bb.heading().deg()
    }

    pub fn leveled_hta(&self) -> Deg {
        Deg(180.0) - self.head_tube_top.heading().deg()
    }

    pub fn leveled_sta(&self) -> Deg {
        Deg(180.0) - self.seat_axis.heading().deg()
    }

    pub fn wheelbase(&self) -> Mm {
        self.rear_axle
            .origin()
            .distance_to(self.front_axle.origin())
    }

    pub fn rear_center(&self) -> Mm {
        (self.bb.origin() - self.rear_axle.origin()).dx()
    }

    pub fn leveled_bb_drop(&self) -> Mm {
        self.bb.origin().vertical_offset_to(self.rear_axle.origin())
    }

    pub fn leveled_reach(&self) -> Mm {
        (self.head_tube_top.origin() - self.bb.origin()).dx()
    }

    pub fn leveled_stack(&self) -> Mm {
        self.bb
            .origin()
            .vertical_offset_to(self.head_tube_top.origin())
    }

    pub fn trail(&self) -> Mm {
        let steerer_down = self.head_tube_top.turn(Deg(180.0)).heading();
        let world_horiz = Heading::new(Deg::ZERO);
        let (_, ahead) = (self.front_tire_contact.origin() - self.head_tube_top.origin())
            .decompose_along(steerer_down, world_horiz)
            .expect("steering axis cannot be horizontal");
        -ahead
    }

    pub fn ett(&self) -> Mm {
        let world_horiz = Heading::new(Deg::ZERO);
        let (_, ett) = (self.head_tube_top.origin() - self.seat_axis.origin())
            .decompose_along(self.seat_axis.heading(), world_horiz)
            .expect("seat axis cannot be horizontal");
        ett
    }
}

/// Transfers static workshop measurements into `DynamicWorld` per physical body.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct StaticTransfer {
    frame_motion: Transform<StaticWorld, DynamicWorld>,
    post_sag_in_dynamic: Vector<DynamicWorld>,
    frame_pitch_delta: Deg,
}

impl StaticTransfer {
    pub fn new(frameset: &Frameset, post: Seatpost) -> Self {
        let static_fs = frameset.place_static();
        let dynamic_fs = frameset.place_dynamic();
        let frame_motion = static_fs
            .frame_to_world
            .inverse()
            .compose(dynamic_fs.frame_to_world);
        let post_in_dynamic = frameset
            .frame()
            .post_rotation_in_frame()
            .compose(dynamic_fs.frame_to_world.rotation());
        let post_sag_in_dynamic = post_in_dynamic.apply_vector(post.cradle_deflection().delta());
        let frame_pitch_delta = dynamic_fs.pitch() - static_fs.pitch();
        Self {
            frame_motion,
            post_sag_in_dynamic,
            frame_pitch_delta,
        }
    }

    pub fn frame_point(&self, static_pt: Point<StaticWorld>) -> Point<DynamicWorld> {
        self.frame_motion.apply_point(static_pt)
    }

    pub fn frame_vector(&self, static_vec: Vector<StaticWorld>) -> Vector<DynamicWorld> {
        self.frame_motion.apply_vector(static_vec)
    }

    pub fn saddle_point(&self, static_pt: Point<StaticWorld>) -> Point<DynamicWorld> {
        self.frame_motion.apply_point(static_pt) + self.post_sag_in_dynamic
    }

    pub const fn frame_pitch_delta(&self) -> Deg {
        self.frame_pitch_delta
    }
}

/// Rear fit landmarks placed in world space `W`.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct RearPlacement<W> {
    pub shaft_top: Pose<W>,
    pub rail_pivot: Pose<W>,
    pub rail_center: Pose<W>,
    pub brp: Pose<W>,
    pub sit_bones: Pose<W>,
}

/// Complete rear fit assembly (`Frame` seat tube -> `Seatpost` -> `Saddle`), shared by
/// forward placement and exact BRP reachability.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct RearAssembly {
    frameset: Frameset,
    post: Seatpost,
    saddle: Saddle,
    insertion: BoundedSlide<SeatpostLocal, SeatTubeCollar>,
    post_cradle: LoadDeflection<SeatpostCradle, SeatpostLocal>,
    rail_offset: BoundedSlide<SaddleLocal, RailClampLocal>,
    rail_clamp: DynamicAngleClamp<RailClampLocal, SeatpostCradle>,
}

impl RearAssembly {
    pub fn new(
        frameset: Frameset,
        post: Seatpost,
        saddle: Saddle,
        dynamic_rail_pitch: Deg,
    ) -> Result<Self, BikeError> {
        let (frame_min_ins, frame_max_ins) = frameset.frame().allowed_insertion();
        let (post_min_ins, post_max_ins) = post.insertion_limits();
        let insertion = BoundedSlide::new(
            "seatpost_insertion",
            Mm(frame_min_ins.0.max(post_min_ins.0)),
            Mm(frame_max_ins.0.min(post_max_ins.0)),
            SlideDirection::NegativeX,
        )?;
        let rail_limit = saddle.rail_offset_limit(post.rail_clamp_length())?;
        let rail_offset = BoundedSlide::new(
            "saddle_rail_offset",
            -rail_limit,
            rail_limit,
            SlideDirection::NegativeX,
        )?;
        if !dynamic_rail_pitch.is_finite() {
            return Err(BikeError::InvalidInput(
                "dynamic rail pitch must be finite".into(),
            ));
        }

        let post_cradle = post.cradle_deflection();

        // Solving the clamp at minimum insertion is exact across the full slide range
        // because a BoundedSlide is a pure translation and preserves downstream headings.
        let dyn_fs = frameset.place_dynamic();
        let min_post_in_world = insertion
            .transform(insertion.min())?
            .compose(dyn_fs.collar_in_world);
        let dyn_cradle_in_world = post_cradle
            .transform(LoadState::Dynamic)
            .compose(min_post_in_world);
        let rail_clamp =
            DynamicAngleClamp::solve(dyn_cradle_in_world, Heading::new(dynamic_rail_pitch))?;

        Ok(Self {
            frameset,
            post,
            saddle,
            insertion,
            post_cradle,
            rail_offset,
            rail_clamp,
        })
    }

    pub const fn insertion_slide(&self) -> BoundedSlide<SeatpostLocal, SeatTubeCollar> {
        self.insertion
    }

    pub const fn rail_slide(&self) -> BoundedSlide<SaddleLocal, RailClampLocal> {
        self.rail_offset
    }

    fn eval<W: WorldSpace>(
        &self,
        frameset_placed: &FramesetPlacement<W>,
        insertion: Mm,
        rail_offset: Mm,
    ) -> Result<(RearPlacement<W>, Transform<RailClampLocal, W>), BikeError> {
        let post_in_collar = self.insertion.transform(insertion)?;
        let rail_in_clamp = self.rail_offset.transform(rail_offset)?;

        let exposed = self.post.total_length() - insertion;
        let shaft_top = frameset_placed.collar_in_world.apply_pose(Pose::new(
            Point::new(exposed, Mm::ZERO),
            Heading::new(Deg::ZERO),
        ));

        let post_in_world = post_in_collar.compose(frameset_placed.collar_in_world);
        let cradle_in_world = self
            .post_cradle
            .transform(W::LOAD_STATE)
            .compose(post_in_world);
        let rail_pivot = cradle_in_world.pose_in_dst();

        let rail_clamp_in_world = self.rail_clamp.transform().compose(cradle_in_world);
        let saddle_in_world = rail_in_clamp.compose(rail_clamp_in_world);
        let rail_center = saddle_in_world.pose_in_dst();
        let brp = saddle_in_world.apply_pose(Pose::new(
            self.saddle.brp(),
            Heading::new(Deg::ZERO),
        ));
        let sit_bones = saddle_in_world.apply_pose(Pose::new(
            self.saddle.sit_bones(),
            Heading::new(Deg::ZERO),
        ));

        Ok((
            RearPlacement {
                shaft_top,
                rail_pivot,
                rail_center,
                brp,
                sit_bones,
            },
            rail_clamp_in_world,
        ))
    }

    pub fn place<W: WorldSpace>(
        &self,
        frameset_placed: &FramesetPlacement<W>,
        insertion: Mm,
        rail_offset: Mm,
    ) -> Result<RearPlacement<W>, BikeError> {
        self.eval(frameset_placed, insertion, rail_offset)
            .map(|(placement, _)| placement)
    }

    /// Derives the dynamic BRP parallelogram origin, slide headings, ranges, and corners
    /// directly from this assembly's `BoundedSlide` mates using `eval`.
    pub(crate) fn brp_reach_basis(&self) -> BrpReachBasis {
        let dyn_fs = self.frameset.place_dynamic();
        let (min_ins, max_ins) = self.insertion.range();
        let (min_rail, max_rail) = self.rail_offset.range();
        let (p0, rail_clamp_in_world) = self
            .eval(&dyn_fs, min_ins, min_rail)
            .expect("slide extremes stay in bounds");
        let c0 = p0.brp.origin();
        let corner = |ins, rail| {
            self.place(&dyn_fs, ins, rail)
                .expect("slide extremes stay in bounds")
                .brp
                .origin()
        };
        let c1 = corner(max_ins, min_rail);
        let c2 = corner(max_ins, max_rail);
        let c3 = corner(min_ins, max_rail);

        let ins_heading = self.insertion.heading_in(dyn_fs.collar_in_world);
        let rail_heading = self.rail_offset.heading_in(rail_clamp_in_world);

        BrpReachBasis {
            origin: c0,
            ins_heading,
            ins_range: (min_ins, max_ins),
            rail_heading,
            rail_range: (min_rail, max_rail),
            corners: [c0, c1, c2, c3],
        }
    }
}

#[derive(Copy, Clone, Debug)]
pub(crate) struct BrpReachBasis {
    pub origin: Point<DynamicWorld>,
    pub ins_heading: Heading<DynamicWorld>,
    pub ins_range: (Mm, Mm),
    pub rail_heading: Heading<DynamicWorld>,
    pub rail_range: (Mm, Mm),
    pub corners: [Point<DynamicWorld>; 4],
}

/// Front cockpit landmarks placed in world space `W`.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct FrontPlacement<W> {
    pub bar_clamp: Pose<W>,
    pub hand_grip: Pose<W>,
}

/// Complete front cockpit assembly (`Frame` steerer -> spacers -> `Stem` -> `Handlebar`),
/// shared by forward placement and exact cockpit reachability.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct FrontAssembly {
    frameset: Frameset,
    stem: Stem,
    handlebar: Handlebar,
    spacers: BoundedSlide<SpacerMountLocal, SpacerBaseLocal>,
    stem_deflection: LoadDeflection<StemLocal, StemLocal>,
    bar_clamp: DynamicAngleClamp<HandlebarLocal, StemLocal>,
}

impl FrontAssembly {
    pub fn new(frameset: Frameset, stem: Stem, handlebar: Handlebar) -> Result<Self, BikeError> {
        let spacers = BoundedSlide::new(
            "stem_spacers",
            Mm::ZERO,
            frameset.max_spacers(),
            SlideDirection::PositiveX,
        )?;
        let stem_deflection = LoadDeflection::identity();
        // Solving the bar clamp at zero spacers is exact across all spacer stacks
        // because spacers only translate along SpacerBaseLocal without turning headings.
        let dyn_fs = frameset.place_dynamic();
        let base_bar_clamp_in_world =
            Self::bar_clamp_in_world(&frameset, stem, spacers, stem_deflection, &dyn_fs, Mm::ZERO)?;
        let bar_clamp =
            DynamicAngleClamp::solve(base_bar_clamp_in_world, Heading::new(Deg::ZERO))?;
        Ok(Self {
            frameset,
            stem,
            handlebar,
            spacers,
            stem_deflection,
            bar_clamp,
        })
    }

    pub const fn spacers_slide(&self) -> BoundedSlide<SpacerMountLocal, SpacerBaseLocal> {
        self.spacers
    }

    fn upper_stack_transform(frameset: &Frameset) -> Transform<SpacerBaseLocal, SteererLocal> {
        Transform::from_origin_pose(Pose::at_origin().advance(frameset.upper_stack()))
    }

    fn bar_clamp_in_world<W: WorldSpace>(
        frameset: &Frameset,
        stem: Stem,
        spacers_slide: BoundedSlide<SpacerMountLocal, SpacerBaseLocal>,
        stem_deflection: LoadDeflection<StemLocal, StemLocal>,
        frameset_placed: &FramesetPlacement<W>,
        spacers: Mm,
    ) -> Result<Transform<StemLocal, W>, BikeError> {
        let upper_stack_tf = Self::upper_stack_transform(frameset);
        let spacers_tf = spacers_slide.transform(spacers)?;
        let stem_extension_tf: Transform<StemLocal, SpacerMountLocal> = Transform::from_origin_pose(
            Pose::at_origin()
                .advance(Mm(stem.clamp_height().0 / 2.0))
                .turn(Deg(-90.0) + stem.angle())
                .advance(stem.length()),
        );
        let spacer_base_in_world = upper_stack_tf.compose(frameset_placed.steerer_in_world);
        let stem_mount_in_world = spacers_tf.compose(spacer_base_in_world);
        Ok(stem_deflection
            .transform(W::LOAD_STATE)
            .compose(stem_extension_tf.compose(stem_mount_in_world)))
    }

    pub fn place<W: WorldSpace>(
        &self,
        frameset_placed: &FramesetPlacement<W>,
        spacers: Mm,
    ) -> Result<FrontPlacement<W>, BikeError> {
        let bar_clamp_in_world = Self::bar_clamp_in_world(
            &self.frameset,
            self.stem,
            self.spacers,
            self.stem_deflection,
            frameset_placed,
            spacers,
        )?;
        let bar_clamp = bar_clamp_in_world.pose_in_dst();
        let bar_in_world = self.bar_clamp.transform().compose(bar_clamp_in_world);
        let hand_grip = bar_in_world.apply_pose(Pose::new(
            self.handlebar.grip_in_bar(),
            Heading::new(Deg::ZERO),
        ));
        Ok(FrontPlacement {
            bar_clamp,
            hand_grip,
        })
    }

    /// Derives the base grip at zero spacers, spacer travel heading, and spacer range
    /// directly from this assembly's `BoundedSlide` mate.
    pub fn grip_segment(&self) -> (Point<DynamicWorld>, Heading<DynamicWorld>, (Mm, Mm)) {
        let dyn_fs = self.frameset.place_dynamic();
        let base_grip = self
            .place(&dyn_fs, self.spacers.min())
            .expect("min spacers stay in bounds")
            .hand_grip
            .origin();
        let spacer_base_in_world =
            Self::upper_stack_transform(&self.frameset).compose(dyn_fs.steerer_in_world);
        let spacer_heading = self.spacers.heading_in(spacer_base_in_world);
        (base_grip, spacer_heading, self.spacers.range())
    }
}

/// Scalar installation settings for a complete bicycle build.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct BuildSettings {
    pub insertion: Mm,
    pub rail_offset: Mm,
    pub dynamic_rail_pitch: Deg,
    pub spacers: Mm,
}

/// Complete, validated, rigidly clamped bicycle build.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct Build {
    frameset: Frameset,
    rear: RearAssembly,
    front: FrontAssembly,
    insertion: Mm,
    rail_offset: Mm,
    spacers: Mm,
}

impl Build {
    pub fn assemble(
        frameset: Frameset,
        post: Seatpost,
        saddle: Saddle,
        stem: Stem,
        handlebar: Handlebar,
        settings: BuildSettings,
    ) -> Result<Self, BikeError> {
        let rear = RearAssembly::new(frameset, post, saddle, settings.dynamic_rail_pitch)?;
        let front = FrontAssembly::new(frameset, stem, handlebar)?;
        let insertion = rear.insertion_slide().check(settings.insertion)?;
        let rail_offset = rear.rail_slide().check(settings.rail_offset)?;
        let spacers = front.spacers_slide().check(settings.spacers)?;

        Ok(Self {
            frameset,
            rear,
            front,
            insertion,
            rail_offset,
            spacers,
        })
    }

    pub fn place_static(&self) -> BuildPlacement<StaticWorld> {
        self.place_in()
    }

    pub fn place_dynamic(&self) -> BuildPlacement<DynamicWorld> {
        self.place_in()
    }

    fn place_in<W: WorldSpace>(&self) -> BuildPlacement<W> {
        let frameset_placed = self.frameset.place_in::<W>();
        let rear_placed = self
            .rear
            .place(&frameset_placed, self.insertion, self.rail_offset)
            .expect("validated build settings stay in bounds");
        let front_placed = self
            .front
            .place(&frameset_placed, self.spacers)
            .expect("validated build settings stay in bounds");

        BuildPlacement {
            frameset: frameset_placed,
            shaft_top: rear_placed.shaft_top,
            rail_pivot: rear_placed.rail_pivot,
            rail_center: rear_placed.rail_center,
            brp: rear_placed.brp,
            sit_bones: rear_placed.sit_bones,
            bar_clamp: front_placed.bar_clamp,
            hand_grip: front_placed.hand_grip,
        }
    }
}

/// Complete whole-bike landmark placement in world space `W`.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct BuildPlacement<W> {
    pub frameset: FramesetPlacement<W>,
    pub shaft_top: Pose<W>,
    pub rail_pivot: Pose<W>,
    pub rail_center: Pose<W>,
    pub brp: Pose<W>,
    pub sit_bones: Pose<W>,
    pub bar_clamp: Pose<W>,
    pub hand_grip: Pose<W>,
}

impl<W> BuildPlacement<W> {
    pub fn brp_height(&self) -> Mm {
        self.frameset.bb.origin().distance_to(self.brp.origin())
    }

    pub fn brp_to_grip_dist(&self) -> Mm {
        self.brp.origin().distance_to(self.hand_grip.origin())
    }
}
