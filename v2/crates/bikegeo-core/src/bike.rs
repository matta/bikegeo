#![expect(
    missing_docs,
    clippy::missing_errors_doc,
    clippy::missing_panics_doc,
    reason = "not yet documented"
)]

use crate::error::BikeError;
use crate::geometry::{Heading, PartLocal, Point, Pose, Transform, Vector, World};
use crate::load_state::LoadState;
use crate::mates::{
    BoundedSlide, DynamicAngleClamp, LoadDeflection, RigidMate, SlideDirection, level_axles,
};
use crate::parts::{Fork, Frame, Handlebar, LowerCup, Saddle, Seatpost, Stem, check_shis};
use crate::units::{Deg, Mm};

/// Validated, immutable frameset: bare frame + lower cup + upper stack + fork + wheels.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct Frameset {
    frame: Frame,
    lower_cup: LowerCup,
    upper_stack: Mm,
    max_spacers: Mm,
    fork: Fork,
    wheel_radius: Mm,
    fork_mate: RigidMate<PartLocal, PartLocal>,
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
        if upper_stack < Mm::ZERO {
            return Err(BikeError::InvalidInput(format!(
                "upper headset stack must be non-negative, got {upper_stack}"
            )));
        }
        if max_spacers < Mm::ZERO {
            return Err(BikeError::InvalidInput(format!(
                "max spacers must be non-negative, got {max_spacers}"
            )));
        }
        if wheel_radius <= Mm::ZERO {
            return Err(BikeError::InvalidInput(format!(
                "wheel radius must be positive, got {wheel_radius}"
            )));
        }

        let fork_mate = lower_cup.fork_mate().compose(frame.lower_headset_mate());

        Ok(Self {
            frame,
            lower_cup,
            upper_stack,
            max_spacers,
            fork,
            wheel_radius,
            fork_mate,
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

    pub fn place_static(&self) -> FramesetPlacement {
        self.place_in(LoadState::Static)
    }

    pub fn place_dynamic(&self) -> FramesetPlacement {
        self.place_in(LoadState::Dynamic)
    }

    fn place_in(&self, load_state: LoadState) -> FramesetPlacement {
        let axle_in_fork = self.fork.axle_deflection().transform(load_state);
        let axle_in_frame = axle_in_fork.compose(self.fork_mate.transform());
        let (frame_to_world, rear_tire_contact, front_tire_contact) = level_axles(
            self.frame.rear_axle(),
            axle_in_frame.pose_in_dst().origin(),
            self.wheel_radius,
        );

        let bb = frame_to_world.pose_in_dst();
        let rear_axle =
            frame_to_world.apply_pose(Pose::new(self.frame.rear_axle(), Heading::new(Deg::ZERO)));
        let seat_axis = frame_to_world.apply_pose(self.frame.seat_axis());
        let collar_in_world = self.frame.collar_mate().transform().compose(frame_to_world);
        let seat_tube_top = collar_in_world.pose_in_dst();

        let steerer_in_world = self
            .frame
            .steerer_mate()
            .transform()
            .compose(frame_to_world);
        let head_tube_top = steerer_in_world.pose_in_dst();
        let lower_headset_in_world = self
            .frame
            .lower_headset_mate()
            .transform()
            .compose(frame_to_world);
        let head_tube_bottom = lower_headset_in_world.pose_in_dst();

        let fork_in_world = self.fork_mate.transform().compose(frame_to_world);
        let lower_cup_bottom = fork_in_world.pose_in_dst();
        let axle_in_world = axle_in_frame.compose(frame_to_world);
        // PartLocal +X points down the steerer axis, so +90° CCW aligns the axle pose with the forward rake direction.
        let front_axle = axle_in_world.apply_pose(Pose::at_origin().turn(Deg::from_const(90.0)));

        FramesetPlacement {
            load_state,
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

/// Leveled frameset landmarks in [`World`], tagged with `load_state`.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct FramesetPlacement {
    pub load_state: LoadState,
    pub bb: Pose<World>,
    pub rear_axle: Pose<World>,
    pub rear_tire_contact: Pose<World>,
    pub seat_axis: Pose<World>,
    pub seat_tube_top: Pose<World>,
    pub head_tube_top: Pose<World>,
    pub head_tube_bottom: Pose<World>,
    pub lower_cup_bottom: Pose<World>,
    pub front_axle: Pose<World>,
    pub front_tire_contact: Pose<World>,
    pub frame_to_world: Transform<PartLocal, World>,
    pub collar_in_world: Transform<PartLocal, World>,
    pub steerer_in_world: Transform<PartLocal, World>,
}

impl FramesetPlacement {
    pub fn pitch(&self) -> Deg {
        self.bb.heading().deg()
    }

    pub fn leveled_hta(&self) -> Deg {
        Deg::from_const(180.0)
            .checked_sub(self.head_tube_top.heading().deg())
            .expect("leveled_hta is finite")
    }

    pub fn leveled_sta(&self) -> Deg {
        Deg::from_const(180.0)
            .checked_sub(self.seat_axis.heading().deg())
            .expect("leveled_sta is finite")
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
        let steerer_down = self.head_tube_top.turn(Deg::from_const(180.0)).heading();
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

/// Transfers static workshop measurements into the dynamic [`World`] per physical body.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct StaticTransfer {
    frame_motion: Transform<World, World>,
    post_sag_in_dynamic: Vector<World>,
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
        let post_in_dynamic =
            BoundedSlide::<PartLocal, PartLocal>::rotation_in(dynamic_fs.collar_in_world);
        let post_sag_in_dynamic = post_in_dynamic.apply_vector(post.cradle_deflection().delta());
        let frame_pitch_delta = dynamic_fs
            .pitch()
            .checked_sub(static_fs.pitch())
            .expect("frame pitch delta is finite");
        Self {
            frame_motion,
            post_sag_in_dynamic,
            frame_pitch_delta,
        }
    }

    pub fn frame_point(&self, static_pt: Point<World>) -> Point<World> {
        self.frame_motion.apply_point(static_pt)
    }

    pub fn frame_vector(&self, static_vec: Vector<World>) -> Vector<World> {
        self.frame_motion.apply_vector(static_vec)
    }

    pub fn saddle_point(&self, static_pt: Point<World>) -> Point<World> {
        self.frame_motion.apply_point(static_pt) + self.post_sag_in_dynamic
    }

    pub const fn frame_pitch_delta(&self) -> Deg {
        self.frame_pitch_delta
    }
}

/// Rear fit landmarks placed in [`World`].
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct RearPlacement {
    pub shaft_top: Pose<World>,
    pub rail_pivot: Pose<World>,
    pub rail_center: Pose<World>,
    pub brp: Pose<World>,
    pub sit_bones: Pose<World>,
}

/// Complete rear fit assembly (`Frame` seat tube -> `Seatpost` -> `Saddle`), shared by
/// forward placement and exact BRP reachability.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct RearAssembly {
    frameset: Frameset,
    post: Seatpost,
    saddle: Saddle,
    insertion: BoundedSlide<PartLocal, PartLocal>,
    post_cradle: LoadDeflection<PartLocal, PartLocal>,
    rail_offset: BoundedSlide<PartLocal, PartLocal>,
    rail_clamp: DynamicAngleClamp<PartLocal, PartLocal>,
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
        // Positive insertion slides the seatpost down into the seat tube (opposite outward collar +X).
        let insertion = BoundedSlide::new(
            "seatpost_insertion",
            frame_min_ins.max(post_min_ins),
            frame_max_ins.min(post_max_ins),
            SlideDirection::NegativeX,
        )?;
        let rail_limit = saddle.rail_offset_limit(post.rail_clamp_length())?;
        // Positive rail_offset slides the saddle rearward along the rails (opposite forward +X).
        let rail_offset = BoundedSlide::new(
            "saddle_rail_offset",
            -rail_limit,
            rail_limit,
            SlideDirection::NegativeX,
        )?;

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

    pub const fn insertion_slide(&self) -> BoundedSlide<PartLocal, PartLocal> {
        self.insertion
    }

    pub const fn rail_slide(&self) -> BoundedSlide<PartLocal, PartLocal> {
        self.rail_offset
    }

    fn eval(
        &self,
        frameset_placed: &FramesetPlacement,
        insertion: Mm,
        rail_offset: Mm,
    ) -> Result<(RearPlacement, Transform<PartLocal, World>), BikeError> {
        let post_in_collar = self.insertion.transform(insertion)?;
        let rail_in_clamp = self.rail_offset.transform(rail_offset)?;

        let exposed = self.post.total_length().checked_sub(insertion)?;
        let shaft_top = frameset_placed.collar_in_world.apply_pose(Pose::new(
            Point::new(exposed, Mm::ZERO),
            Heading::new(Deg::ZERO),
        ));

        let post_in_world = post_in_collar.compose(frameset_placed.collar_in_world);
        let cradle_in_world = self
            .post_cradle
            .transform(frameset_placed.load_state)
            .compose(post_in_world);
        let rail_pivot = cradle_in_world.pose_in_dst();

        let rail_clamp_in_world = self.rail_clamp.transform().compose(cradle_in_world);
        let saddle_in_world = rail_in_clamp.compose(rail_clamp_in_world);
        let rail_center = saddle_in_world.pose_in_dst();
        let brp = saddle_in_world.apply_pose(Pose::new(self.saddle.brp(), Heading::new(Deg::ZERO)));
        let sit_bones =
            saddle_in_world.apply_pose(Pose::new(self.saddle.sit_bones(), Heading::new(Deg::ZERO)));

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

    pub fn place(
        &self,
        frameset_placed: &FramesetPlacement,
        insertion: Mm,
        rail_offset: Mm,
    ) -> Result<RearPlacement, BikeError> {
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
    pub origin: Point<World>,
    pub ins_heading: Heading<World>,
    pub ins_range: (Mm, Mm),
    pub rail_heading: Heading<World>,
    pub rail_range: (Mm, Mm),
    pub corners: [Point<World>; 4],
}

/// Front cockpit landmarks placed in [`World`].
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct FrontPlacement {
    pub bar_clamp: Pose<World>,
    pub hand_grip: Pose<World>,
}

/// Complete front cockpit assembly (`Frame` steerer -> spacers -> `Stem` -> `Handlebar`),
/// shared by forward placement and exact cockpit reachability.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct FrontAssembly {
    frameset: Frameset,
    handlebar: Handlebar,
    upper_stack: RigidMate<PartLocal, PartLocal>,
    spacers: BoundedSlide<PartLocal, PartLocal>,
    stem_extension: RigidMate<PartLocal, PartLocal>,
    bar_clamp: DynamicAngleClamp<PartLocal, PartLocal>,
}

impl FrontAssembly {
    pub fn new(frameset: Frameset, stem: Stem, handlebar: Handlebar) -> Result<Self, BikeError> {
        let upper_stack = RigidMate::advance_along_x(frameset.upper_stack());
        // Positive spacers slide the stem mount up along the steerer above the upper headset stack.
        let spacers = BoundedSlide::new(
            "stem_spacers",
            Mm::ZERO,
            frameset.max_spacers(),
            SlideDirection::PositiveX,
        )?;
        let stem_extension = stem.extension_mate();

        // Solving the bar clamp at zero spacers is exact across all spacer stacks
        // because spacers only translate along PartLocal without turning headings.
        let dyn_fs = frameset.place_dynamic();
        let spacer_base_in_world = upper_stack.transform().compose(dyn_fs.steerer_in_world);
        let base_mount_in_world = spacers
            .transform(spacers.min())?
            .compose(spacer_base_in_world);
        let base_bar_clamp_in_world = stem_extension.transform().compose(base_mount_in_world);
        let bar_clamp = DynamicAngleClamp::solve(base_bar_clamp_in_world, Heading::new(Deg::ZERO))?;
        Ok(Self {
            frameset,
            handlebar,
            upper_stack,
            spacers,
            stem_extension,
            bar_clamp,
        })
    }

    pub const fn spacers_slide(&self) -> BoundedSlide<PartLocal, PartLocal> {
        self.spacers
    }

    fn eval(
        &self,
        frameset_placed: &FramesetPlacement,
        spacers: Mm,
    ) -> Result<(FrontPlacement, Transform<PartLocal, World>), BikeError> {
        let spacer_base_in_world = self
            .upper_stack
            .transform()
            .compose(frameset_placed.steerer_in_world);
        let stem_mount_in_world = self
            .spacers
            .transform(spacers)?
            .compose(spacer_base_in_world);
        let bar_clamp_in_world = self.stem_extension.transform().compose(stem_mount_in_world);
        let bar_clamp = bar_clamp_in_world.pose_in_dst();
        let bar_in_world = self.bar_clamp.transform().compose(bar_clamp_in_world);
        let hand_grip = bar_in_world.apply_pose(Pose::new(
            self.handlebar.grip_in_bar(),
            Heading::new(Deg::ZERO),
        ));
        Ok((
            FrontPlacement {
                bar_clamp,
                hand_grip,
            },
            spacer_base_in_world,
        ))
    }

    pub fn place(
        &self,
        frameset_placed: &FramesetPlacement,
        spacers: Mm,
    ) -> Result<FrontPlacement, BikeError> {
        self.eval(frameset_placed, spacers)
            .map(|(placement, _)| placement)
    }

    /// Derives the base grip at zero spacers, spacer travel heading, and spacer range
    /// directly from this assembly's `BoundedSlide` mate using `eval`.
    pub fn grip_segment(&self) -> (Point<World>, Heading<World>, (Mm, Mm)) {
        let dyn_fs = self.frameset.place_dynamic();
        let (placement, spacer_base_in_world) = self
            .eval(&dyn_fs, self.spacers.min())
            .expect("min spacers stay in bounds");
        let spacer_heading = self.spacers.heading_in(spacer_base_in_world);
        (
            placement.hand_grip.origin(),
            spacer_heading,
            self.spacers.range(),
        )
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

    pub fn place_static(&self) -> BuildPlacement {
        self.place_in(LoadState::Static)
    }

    pub fn place_dynamic(&self) -> BuildPlacement {
        self.place_in(LoadState::Dynamic)
    }

    fn place_in(&self, load_state: LoadState) -> BuildPlacement {
        let frameset_placed = self.frameset.place_in(load_state);
        let rear_placed = self
            .rear
            .place(&frameset_placed, self.insertion, self.rail_offset)
            .expect("validated build settings stay in bounds");
        let front_placed = self
            .front
            .place(&frameset_placed, self.spacers)
            .expect("validated build settings stay in bounds");

        BuildPlacement {
            load_state,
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

/// Complete whole-bike landmark placement in [`World`], tagged with `load_state`.
#[derive(Copy, Clone, Debug, PartialEq)]
pub struct BuildPlacement {
    pub load_state: LoadState,
    pub frameset: FramesetPlacement,
    pub shaft_top: Pose<World>,
    pub rail_pivot: Pose<World>,
    pub rail_center: Pose<World>,
    pub brp: Pose<World>,
    pub sit_bones: Pose<World>,
    pub bar_clamp: Pose<World>,
    pub hand_grip: Pose<World>,
}

impl BuildPlacement {
    pub fn brp_height(&self) -> Mm {
        self.frameset.bb.origin().distance_to(self.brp.origin())
    }

    pub fn brp_to_grip_dist(&self) -> Mm {
        self.brp.origin().distance_to(self.hand_grip.origin())
    }
}
