use crate::error::BikeError;
use crate::geometry::{
    DynamicWorld, ForkLocal, FrameLocal, HandlebarLocal, Heading, Point, Pose, RailClampLocal,
    SaddleLocal, SeatTubeCollar, SeatpostCradle, SeatpostLocal, StaticWorld, SteererLocal,
    StemLocal, Transform, Vector, WorldSpace,
};
use crate::parts::{
    Fork, Frame, Handlebar, LowerCup, Saddle, Seatpost, Stem, check_shis, saddle_in_rail_clamp,
};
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
        let axle_in_fork = self.fork.axle_in_fork(W::LOAD_STATE);
        let axle_in_frame = self.fork_in_frame.apply_point(axle_in_fork);
        let pitch = Deg(0.0) - self.frame.rear_axle().angle_to(axle_in_frame).deg();
        let frame_to_world: Transform<FrameLocal, W> =
            Transform::from_origin_pose(Pose::new(Point::origin(), Heading::new(pitch)));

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

        let plumb_down = Heading::<W>::new(Deg(-90.0));
        let rear_tire_contact = rear_axle.origin().face(plumb_down).advance(self.wheel_radius);
        let front_tire_contact = front_axle
            .origin()
            .face(plumb_down)
            .advance(self.wheel_radius);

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
        let post_sag_in_dynamic = post_in_dynamic.apply_vector(post.sag_step());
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
    post: Seatpost,
    saddle: Saddle,
    stem: Stem,
    handlebar: Handlebar,
    settings: BuildSettings,
    post_in_frame: Transform<SeatpostLocal, FrameLocal>,
    saddle_in_cradle: Transform<SaddleLocal, SeatpostCradle>,
    bar_clamp_in_frame: Transform<StemLocal, FrameLocal>,
    bar_in_stem: Transform<HandlebarLocal, StemLocal>,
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
        let (frame_min_ins, frame_max_ins) = frameset.frame().allowed_insertion();
        let (post_min_ins, post_max_ins) = post.insertion_limits();
        let min_ins = frame_min_ins.0.max(post_min_ins.0);
        let max_ins = frame_max_ins.0.min(post_max_ins.0);
        if min_ins > max_ins {
            return Err(BikeError::InvalidInput(format!(
                "frame and seatpost have no overlapping insertion range [{min_ins}, {max_ins}]"
            )));
        }
        if !settings.insertion.is_finite() || settings.insertion.0 < min_ins || settings.insertion.0 > max_ins {
            return Err(BikeError::OutOfBounds {
                field: "seatpost_insertion",
                value: settings.insertion.0,
                min: min_ins,
                max: max_ins,
            });
        }

        let rail_limit = saddle.rail_offset_limit(post.rail_clamp_length())?;
        if !settings.rail_offset.is_finite()
            || settings.rail_offset.0 < -rail_limit.0
            || settings.rail_offset.0 > rail_limit.0
        {
            return Err(BikeError::OutOfBounds {
                field: "saddle_rail_offset",
                value: settings.rail_offset.0,
                min: -rail_limit.0,
                max: rail_limit.0,
            });
        }
        if !settings.dynamic_rail_pitch.is_finite() {
            return Err(BikeError::InvalidInput(
                "dynamic rail pitch must be finite".into(),
            ));
        }
        if !settings.spacers.is_finite()
            || settings.spacers.0 < 0.0
            || settings.spacers.0 > frameset.max_spacers().0
        {
            return Err(BikeError::OutOfBounds {
                field: "stem_spacers",
                value: settings.spacers.0,
                min: 0.0,
                max: frameset.max_spacers().0,
            });
        }

        let (post_in_frame, saddle_in_cradle) = clamp_rear_transforms(
            &frameset,
            post,
            settings.dynamic_rail_pitch,
            settings.insertion,
            settings.rail_offset,
        );
        let (bar_clamp_in_frame, bar_in_stem) =
            mount_front_transforms(&frameset, stem, settings.spacers);

        Ok(Self {
            frameset,
            post,
            saddle,
            stem,
            handlebar,
            settings,
            post_in_frame,
            saddle_in_cradle,
            bar_clamp_in_frame,
            bar_in_stem,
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
        let exposed = self.post.total_length() - self.settings.insertion;
        let shaft_top = frameset_placed.collar_in_world.apply_pose(Pose::new(
            Point::new(exposed, Mm::ZERO),
            Heading::new(Deg::ZERO),
        ));

        let cradle_in_world = self
            .post
            .cradle_in_post(W::LOAD_STATE)
            .compose(self.post_in_frame)
            .compose(frameset_placed.frame_to_world);
        let rail_pivot = cradle_in_world.pose_in_dst();

        let saddle_in_world = self.saddle_in_cradle.compose(cradle_in_world);
        let rail_center = saddle_in_world.pose_in_dst();
        let brp = saddle_in_world.apply_pose(Pose::new(
            self.saddle.brp(),
            Heading::new(Deg::ZERO),
        ));
        let sit_bones = saddle_in_world.apply_pose(Pose::new(
            self.saddle.sit_bones(),
            Heading::new(Deg::ZERO),
        ));

        let bar_clamp_in_world = self
            .bar_clamp_in_frame
            .compose(frameset_placed.frame_to_world);
        let bar_clamp = bar_clamp_in_world.pose_in_dst();

        let bar_in_world = self.bar_in_stem.compose(bar_clamp_in_world);
        let hand_grip = bar_in_world.apply_pose(Pose::new(
            self.handlebar.grip_in_bar(),
            Heading::new(Deg::ZERO),
        ));

        BuildPlacement {
            frameset: frameset_placed,
            shaft_top,
            rail_pivot,
            rail_center,
            brp,
            sit_bones,
            bar_clamp,
            hand_grip,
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

pub(crate) fn clamp_rear_transforms(
    frameset: &Frameset,
    post: Seatpost,
    dynamic_rail_pitch: Deg,
    insertion: Mm,
    rail_offset: Mm,
) -> (
    Transform<SeatpostLocal, FrameLocal>,
    Transform<SaddleLocal, SeatpostCradle>,
) {
    let post_in_collar: Transform<SeatpostLocal, SeatTubeCollar> =
        Transform::from_origin_pose(Pose::new(
            Point::new(-insertion, Mm::ZERO),
            Heading::new(Deg::ZERO),
        ));
    let post_in_frame = post_in_collar.compose(frameset.frame().collar_in_frame());

    let dyn_fs = frameset.place_dynamic();
    let dyn_cradle_in_world = post
        .cradle_in_post(LoadState::Dynamic)
        .compose(post_in_frame)
        .compose(dyn_fs.frame_to_world);
    let rail_turn = dynamic_rail_pitch - dyn_cradle_in_world.heading_in_dst().deg();
    let rail_clamp_in_cradle: Transform<RailClampLocal, SeatpostCradle> =
        Transform::from_origin_pose(Pose::at_origin().turn(rail_turn));
    let saddle_in_cradle = saddle_in_rail_clamp(rail_offset).compose(rail_clamp_in_cradle);
    (post_in_frame, saddle_in_cradle)
}

pub(crate) fn mount_front_transforms(
    frameset: &Frameset,
    stem: Stem,
    spacers: Mm,
) -> (
    Transform<StemLocal, FrameLocal>,
    Transform<HandlebarLocal, StemLocal>,
) {
    let dyn_fs = frameset.place_dynamic();
    let steerer_clamp_x = frameset.upper_stack() + spacers + Mm(stem.clamp_height().0 / 2.0);
    let extension_axis: Pose<SteererLocal> = Pose::at_origin()
        .advance(steerer_clamp_x)
        .turn(Deg(-90.0) + stem.angle());
    let bar_clamp_in_steerer: Transform<StemLocal, SteererLocal> =
        Transform::from_origin_pose(extension_axis.advance(stem.length()));
    let bar_clamp_in_frame = bar_clamp_in_steerer.compose(frameset.frame().steerer_in_frame());

    let dyn_bar_clamp_in_world = bar_clamp_in_frame.compose(dyn_fs.frame_to_world);
    let bar_turn = Deg(0.0) - dyn_bar_clamp_in_world.heading_in_dst().deg();
    let bar_in_stem: Transform<HandlebarLocal, StemLocal> =
        Transform::from_origin_pose(Pose::at_origin().turn(bar_turn));
    (bar_clamp_in_frame, bar_in_stem)
}

pub(crate) fn rear_brp_in_dynamic(
    frameset: &Frameset,
    post: Seatpost,
    saddle: Saddle,
    dynamic_rail_pitch: Deg,
    insertion: Mm,
    rail_offset: Mm,
) -> Point<DynamicWorld> {
    let dyn_fs = frameset.place_dynamic();
    let (post_in_frame, saddle_in_cradle) =
        clamp_rear_transforms(frameset, post, dynamic_rail_pitch, insertion, rail_offset);
    let cradle_in_world = post
        .cradle_in_post(LoadState::Dynamic)
        .compose(post_in_frame)
        .compose(dyn_fs.frame_to_world);
    let saddle_in_world = saddle_in_cradle.compose(cradle_in_world);
    saddle_in_world.apply_point(saddle.brp())
}

pub(crate) fn front_grip_in_dynamic(
    frameset: &Frameset,
    stem: Stem,
    handlebar: Handlebar,
    spacers: Mm,
) -> Point<DynamicWorld> {
    let dyn_fs = frameset.place_dynamic();
    let (bar_clamp_in_frame, bar_in_stem) = mount_front_transforms(frameset, stem, spacers);
    let bar_clamp_in_world = bar_clamp_in_frame.compose(dyn_fs.frame_to_world);
    let bar_in_world = bar_in_stem.compose(bar_clamp_in_world);
    bar_in_world.apply_point(handlebar.grip_in_bar())
}
