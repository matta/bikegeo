//! Places real parts through the kinematic tree and verifies geometric and
//! kinematic invariants directly.

mod common;

use bike::Steerer;
use bike::{BikeError, Heading, KinematicsError, LoadState, Point, Vector};
use bike::{
    BikeLoad, BikeParts, Connection, FeatureAttachment, PartLink, PlacedPoint, PlacedVector,
    assemble_bike, build_bike_tree, feature_frame_name, fit_frame, handling_metrics,
    place_on_ground, transfer, transfer_vector,
};
use bike::{
    BottomBracketSpec, Fork, ForkSpec, Frame, FrameSpec, Handlebar, HandlebarSpec, PartLocal,
    SagPct, Seatpost, Stem, UpperHeadsetSpec, WheelSpec, bottom_bracket_features,
    fork_crown_features, fork_features, fork_lowers_features, frame_features, handlebar_features,
    lower_cup_features, saddle_features, seatpost_clamp_head_features, seatpost_cradle_features,
    seatpost_features, seatpost_shaft_features, stem_features, upper_headset_features,
    wheel_features,
};
use bike::{Configuration, JointValue, Load, Tree, place};
use bike::{Deg, Mm};
use bike::{FeatureKind, FeatureName};

fn assert_point_near<Space>(actual: Point<Space>, expected: Point<Space>) {
    let horizontal_error = actual.x().value() - expected.x().value();
    let vertical_error = actual.y().value() - expected.y().value();
    assert!(
        horizontal_error.abs() < 1e-9 && vertical_error.abs() < 1e-9,
        "expected ({}, {}), got ({}, {})",
        expected.x().value(),
        expected.y().value(),
        actual.x().value(),
        actual.y().value()
    );
}

fn test_frame(chart: bike::FrameChart) -> Frame {
    Frame::from_spec(FrameSpec::new(chart).unwrap())
}

#[test]
fn lower_cup_and_fork_placement_follow_steering_axis() {
    let frame = test_frame(common::test_chart(420.0, 610.0, 71.0, 73.0));
    let cup = bike::LowerCup::from_spec(common::test_lower_cup());
    let fork_spec = ForkSpec::rigid(
        Mm::from_const(370.0),
        Mm::from_const(43.0),
        Steerer::Straight118,
    )
    .expect("fork spec is valid");

    let frame_features = bike::frame_features(&frame.spec());
    let cup_features = lower_cup_features(&cup.spec());
    let fork_features = fork_features(&fork_spec);

    let tree = build_bike_tree(
        vec![
            PartLink::new("frame", frame_features.clone()).expect("name is non-empty"),
            PartLink::new("lower_cup", cup_features.clone()).expect("name is non-empty"),
            PartLink::new("fork", fork_features.clone()).expect("name is non-empty"),
        ],
        vec![
            Connection::new(
                "cup_in_head_tube",
                FeatureAttachment {
                    link: "frame".into(),
                    feature: FeatureName::HeadTubeBottom,
                },
                FeatureAttachment {
                    link: "lower_cup".into(),
                    feature: FeatureName::LowerCupHeadTubeSeat,
                },
            )
            .expect("connection is valid"),
            Connection::new(
                "fork_on_crown_seat",
                FeatureAttachment {
                    link: "lower_cup".into(),
                    feature: FeatureName::LowerCupCrownRaceSeat,
                },
                FeatureAttachment {
                    link: "fork".into(),
                    feature: FeatureName::CrownRace,
                },
            )
            .expect("connection is valid"),
        ],
    )
    .expect("frame, cup and fork form a valid tree");

    let placement =
        place(&tree, &Configuration::default(), &Load::default()).expect("placement succeeds");

    // The cup's head tube seat lands on the frame's head tube bottom.
    let cup_in_frame = placement.link_in_base("lower_cup").expect("cup is placed");
    let head_tube_bottom = frame_features.get(FeatureName::HeadTubeBottom).pose;
    assert_point_near(
        cup_in_frame.apply_point(
            cup_features
                .get(FeatureName::LowerCupHeadTubeSeat)
                .pose
                .origin(),
        ),
        head_tube_bottom.origin(),
    );

    // The crown race lands cup.stack() down the steering axis; the front axle sits a2c down and rake forward.
    let fork_in_frame = placement.link_in_base("fork").expect("fork is placed");
    let crown_in_frame = fork_in_frame.apply_pose(fork_features.get(FeatureName::CrownRace).pose);
    let expected_crown = head_tube_bottom.advance(cup.stack());
    assert_point_near(crown_in_frame.origin(), expected_crown.origin());

    let front_axle =
        fork_in_frame.apply_point(fork_features.get(FeatureName::FrontAxle).pose.origin());
    let expected_axle = expected_crown
        .advance(fork_spec.axle_to_crown())
        .turn(Deg::from_const(90.0))
        .advance(fork_spec.offset())
        .origin();
    assert_point_near(front_axle, expected_axle);
}

fn wheeled_frameset(rear_radius: Mm, front_radius: Mm) -> (Tree<FeatureKind>, FrameSpec, ForkSpec) {
    wheeled_frameset_with_bottom_bracket(rear_radius, front_radius, None)
}

fn wheeled_frameset_with_bottom_bracket(
    rear_radius: Mm,
    front_radius: Mm,
    bottom_bracket: Option<BottomBracketSpec>,
) -> (Tree<FeatureKind>, FrameSpec, ForkSpec) {
    let frame = test_frame(common::test_chart(420.0, 610.0, 71.0, 73.0));
    let cup = bike::LowerCup::from_spec(common::test_lower_cup());
    let fork = Fork::rigid(
        Mm::from_const(370.0),
        Mm::from_const(43.0),
        Steerer::Straight118,
    )
    .expect("fork is valid");

    use FeatureName as F;
    let link = |name, features| PartLink::new(name, features).expect("name is non-empty");
    let attachment = |link: &str, feature| FeatureAttachment {
        link: link.into(),
        feature,
    };
    let connect =
        |name, parent, child| Connection::new(name, parent, child).expect("name is non-empty");
    let mut links = vec![
        link("frame", frame_features(&frame.spec())),
        link("lower_cup", lower_cup_features(&cup.spec())),
        link("fork", fork_features(&fork.spec())),
    ];
    let mut connections = vec![
        connect(
            "cup_in_head_tube",
            attachment("frame", F::HeadTubeBottom),
            attachment("lower_cup", F::LowerCupHeadTubeSeat),
        ),
        connect(
            "fork_on_crown_seat",
            attachment("lower_cup", F::LowerCupCrownRaceSeat),
            attachment("fork", F::CrownRace),
        ),
    ];
    let wheels = [
        ("rear_wheel", "frame", F::RearAxle, rear_radius),
        ("front_wheel", "fork", F::FrontAxle, front_radius),
    ];
    for (name, parent, axle, radius) in wheels {
        let spec = WheelSpec::new(radius).expect("positive radius");
        links.push(link(name, wheel_features(&spec)));
        connections.push(connect(
            name,
            attachment(parent, axle),
            attachment(name, F::WheelHub),
        ));
    }
    if let Some(spec) = bottom_bracket {
        links.push(link("bottom_bracket", bottom_bracket_features(&spec)));
        connections.push(connect(
            "bottom_bracket",
            attachment("frame", F::BbShell),
            attachment("bottom_bracket", F::BbShellSeat),
        ));
    }
    let tree = build_bike_tree(links, connections).expect("wheels mate with the axles");
    (tree, frame.spec(), fork.spec())
}

fn bottom_bracket_configuration(angle: f64) -> Configuration {
    Configuration::new(vec![(
        "bottom_bracket".into(),
        JointValue::Angle(Deg::try_new(angle).expect("finite angle")),
    )])
    .expect("joint is named once")
}

#[test]
fn concentric_bottom_bracket_mounts_fixed_at_the_shell_center() {
    let (tree, _, _) = wheeled_frameset_with_bottom_bracket(
        Mm::from_const(350.0),
        Mm::from_const(372.0),
        Some(BottomBracketSpec::concentric()),
    );
    let ground = place_on_ground(
        &tree,
        &Configuration::default(),
        &BikeLoad::Dynamic(Load::default()),
    )
    .expect("no adjustment is required");
    assert_eq!(
        fit_frame(&ground).unwrap().spindle(),
        PlacedPoint::new(Point::origin(), LoadState::Dynamic)
    );
    assert!(matches!(
        place(&tree, &bottom_bracket_configuration(0.0), &Load::default()),
        Err(KinematicsError::InvalidInput(_))
    ));
}

#[test]
fn fit_frame_origin_follows_the_spindle_and_its_axes_stay_level() {
    let eccentric_offset = Mm::from_const(8.5);
    let eccentric =
        BottomBracketSpec::eccentric(eccentric_offset, Deg::ZERO, Deg::from_const(90.0))
            .expect("valid eccentric insert");
    for (angle, spindle_in_frame) in [
        (0.0, Point::new(eccentric_offset, Mm::ZERO)),
        (90.0, Point::new(Mm::ZERO, eccentric_offset)),
    ] {
        let (tree, _, _) = wheeled_frameset_with_bottom_bracket(
            Mm::from_const(350.0),
            Mm::from_const(372.0),
            Some(eccentric),
        );
        let ground = place_on_ground(
            &tree,
            &bottom_bracket_configuration(angle),
            &BikeLoad::Dynamic(Load::default()),
        )
        .expect("placement succeeds");
        let frame = ground.link_in_world("frame").expect("frame is placed");
        assert_eq!(frame.apply_point(Point::origin()), Point::origin());

        let fit = fit_frame(&ground).expect("spindle is present");
        assert_eq!(fit.spindle().load_state(), LoadState::Dynamic);
        assert_point_near(fit.spindle().point(), frame.apply_point(spindle_in_frame));

        let forward = PlacedVector::new(
            Vector::new(Mm::from_const(10.0), Mm::ZERO),
            LoadState::Dynamic,
        );
        let point = fit.point_at(forward).unwrap();
        assert_eq!(point.load_state(), LoadState::Dynamic);
        assert_point_near(point.point(), fit.spindle().point() + forward.vector());
        let roundtrip_offset = fit.offset_to(point).unwrap();
        assert_eq!(roundtrip_offset.load_state(), LoadState::Dynamic);
        assert!(
            (roundtrip_offset.vector() - forward.vector())
                .norm()
                .value()
                < 1e-9
        );

        let rear_hub = ground
            .feature_point("rear_wheel", FeatureName::WheelHub)
            .unwrap();
        let expected_offset = Vector::new(
            rear_hub
                .point()
                .x()
                .checked_sub(fit.spindle().point().x())
                .expect("finite x"),
            rear_hub
                .point()
                .y()
                .checked_sub(fit.spindle().point().y())
                .expect("finite y"),
        );
        let rear_offset = fit.offset_to(rear_hub).unwrap();
        assert_eq!(rear_offset.load_state(), LoadState::Dynamic);
        assert!((rear_offset.vector() - expected_offset).norm().value() < 1e-9);
    }
}

#[test]
fn bottom_bracket_rejects_angles_outside_its_travel() {
    let spec = BottomBracketSpec::eccentric(Mm::from_const(8.5), Deg::ZERO, Deg::from_const(90.0))
        .expect("valid eccentric insert");
    let (tree, _, _) = wheeled_frameset_with_bottom_bracket(
        Mm::from_const(350.0),
        Mm::from_const(372.0),
        Some(spec),
    );
    for angle in [-0.1, 90.1] {
        assert!(matches!(
            place(
                &tree,
                &bottom_bracket_configuration(angle),
                &Load::default()
            ),
            Err(KinematicsError::InvalidInput(_))
        ));
    }
}

#[test]
fn fit_frame_requires_a_spindle_and_dynamic_load_state() {
    let (tree, _, _) = wheeled_frameset(Mm::from_const(350.0), Mm::from_const(372.0));
    let ground = place_on_ground(
        &tree,
        &Configuration::default(),
        &BikeLoad::Dynamic(Load::default()),
    )
    .expect("a frameset can be leveled without a bottom bracket");
    assert!(matches!(
        fit_frame(&ground),
        Err(BikeError::InvalidInput(_))
    ));

    let (with_bb, _, _) = wheeled_frameset_with_bottom_bracket(
        Mm::from_const(350.0),
        Mm::from_const(372.0),
        Some(BottomBracketSpec::concentric()),
    );
    let static_ground =
        place_on_ground(&with_bb, &Configuration::default(), &BikeLoad::Static).unwrap();
    assert_eq!(
        fit_frame(&static_ground),
        Err(BikeError::LoadStateMismatch {
            expected: LoadState::Dynamic,
            actual: LoadState::Static,
        })
    );
}

#[test]
fn each_wheel_hub_lands_on_its_own_axle() {
    let (tree, frame_spec, fork_spec) =
        wheeled_frameset(Mm::from_const(350.0), Mm::from_const(372.0));
    let placement =
        place(&tree, &Configuration::default(), &Load::default()).expect("placement succeeds");

    let fork_in_base = placement.link_in_base("fork").expect("fork is placed");
    let front_axle_in_fork = fork_features(&fork_spec)
        .get(FeatureName::FrontAxle)
        .pose
        .origin();
    let rear_axle_in_frame = frame_features(&frame_spec)
        .get(FeatureName::RearAxle)
        .pose
        .origin();
    for (name, axle_in_base) in [
        ("rear_wheel", rear_axle_in_frame),
        ("front_wheel", fork_in_base.apply_point(front_axle_in_fork)),
    ] {
        let wheel_in_base = placement.link_in_base(name).expect("wheel is placed");
        assert_point_near(wheel_in_base.apply_point(Point::origin()), axle_in_base);
    }
}

#[test]
fn frames_preserve_bike_feature_metadata() {
    let (tree, frame_spec, _) = wheeled_frameset(Mm::from_const(350.0), Mm::from_const(372.0));
    let frame_features = frame_features(&frame_spec);
    let link = tree.link("frame").expect("frame link is present");
    for feature in frame_features.iter() {
        let frame = link
            .frame(feature_frame_name(feature.name))
            .expect("bike feature is present in the tree");
        assert_eq!(frame.data(), &feature.kind);
    }
}

#[test]
fn equal_wheels_level_horizontally_and_put_contacts_plumb_below_hubs() {
    let radius = Mm::from_const(372.0);
    let (tree, _, _) = wheeled_frameset(radius, radius);
    let ground = place_on_ground(&tree, &Configuration::default(), &BikeLoad::Static)
        .expect("placement succeeds");
    assert_eq!(ground.rear_tire_contact().load_state(), LoadState::Static);
    assert_eq!(ground.front_tire_contact().load_state(), LoadState::Static);

    let rear_hub = ground
        .feature_point("frame", FeatureName::RearAxle)
        .unwrap()
        .point();
    let front_hub = ground
        .feature_point("fork", FeatureName::FrontAxle)
        .unwrap()
        .point();
    assert!((rear_hub.y().value() - front_hub.y().value()).abs() < 1e-9);
    assert!(
        (ground.rear_tire_contact().point().y().value()
            - ground.front_tire_contact().point().y().value())
        .abs()
            < 1e-9
    );
    assert_point_near(
        ground.rear_tire_contact().point(),
        Point::new(rear_hub.x(), rear_hub.y().checked_sub(radius).unwrap()),
    );
    assert_point_near(
        ground.front_tire_contact().point(),
        Point::new(front_hub.x(), front_hub.y().checked_sub(radius).unwrap()),
    );
}

#[test]
fn mixed_wheels_touch_the_same_ground_below_the_bb_shell() {
    let smaller = Mm::from_const(350.0);
    let larger = Mm::from_const(372.0);
    for (rear_radius, front_radius) in [(smaller, larger), (larger, smaller)] {
        let (tree, _, _) = wheeled_frameset(rear_radius, front_radius);
        let ground = place_on_ground(&tree, &Configuration::default(), &BikeLoad::Static)
            .expect("placement succeeds");
        let frame = ground.link_in_world("frame").expect("frame is placed");
        assert_eq!(frame.apply_point(Point::origin()), Point::origin());
        let rear_contact = ground.rear_tire_contact();
        let front_contact = ground.front_tire_contact();
        assert_eq!(rear_contact.load_state(), LoadState::Static);
        assert_eq!(front_contact.load_state(), LoadState::Static);
        assert!(rear_contact.point().y() < Mm::ZERO);
        assert!(
            rear_contact
                .vector_to(front_contact)
                .unwrap()
                .vector()
                .dy()
                .value()
                .abs()
                < 1e-9
        );
        assert!(front_contact.point().x() > rear_contact.point().x());

        for (name, contact, radius) in [
            ("rear_wheel", rear_contact.point(), rear_radius),
            ("front_wheel", front_contact.point(), front_radius),
        ] {
            let wheel = ground.link_in_world(name).expect("wheel is placed");
            let hub = wheel.apply_point(Point::origin());
            assert_point_near(
                hub,
                Point::new(contact.x(), contact.y().checked_add(radius).unwrap()),
            );
        }
    }
}

#[test]
fn rejects_a_radius_difference_beyond_the_hub_separation() {
    let (tree, _, _) = wheeled_frameset(Mm::from_const(350.0), Mm::from_const(2000.0));
    assert!(matches!(
        place_on_ground(&tree, &Configuration::default(), &BikeLoad::Static),
        Err(bike::BikeError::InvalidInput(_))
    ));
}

#[test]
fn seatpost_insertion_intersects_frame_and_post_limits_and_slides_along_seat_axis() {
    // The frame requires 120 mm of insertion and allows 290 mm; the post requires
    // 100 mm and allows 270 mm. So the minimum comes from the frame and the maximum
    // from the post.
    let mut chart = common::test_chart(426.2, 643.196, 67.8395, 74.8395);
    chart.min_post_insertion = Mm::from_const(120.0);
    let frame = test_frame(chart);
    let post = Seatpost::rigid(
        Mm::from_const(350.0),
        Mm::from_const(100.0),
        Mm::from_const(270.0),
        Mm::from_const(12.0),
        Mm::from_const(44.0),
    )
    .expect("post is valid");

    let frame_f = bike::frame_features(&frame.spec());
    let post_features = seatpost_features(&post.spec());
    let tree = build_bike_tree(
        vec![
            PartLink::new("frame", frame_f.clone()).expect("name is non-empty"),
            PartLink::new("seatpost", post_features.clone()).expect("name is non-empty"),
        ],
        vec![
            Connection::new(
                "seat_insertion",
                FeatureAttachment {
                    link: "frame".into(),
                    feature: FeatureName::Collar,
                },
                FeatureAttachment {
                    link: "seatpost".into(),
                    feature: FeatureName::SeatpostShaftBottom,
                },
            )
            .expect("connection is valid"),
        ],
    )
    .expect("frame and post form a valid tree");

    assert_eq!(
        tree.slide_limits("seat_insertion"),
        Some((Mm::from_const(120.0), Mm::from_const(270.0)))
    );

    let collar = frame_f.get(FeatureName::Collar).pose;
    let cradle_in_post = post_features.get(FeatureName::SeatpostCradle).pose.origin();
    let place_cradle = |insertion: f64| {
        let configuration = Configuration::new(vec![(
            "seat_insertion".into(),
            JointValue::Distance(Mm::try_new(insertion).unwrap()),
        )])
        .expect("configuration is valid");
        let placement = place(&tree, &configuration, &Load::default()).expect("placement succeeds");
        placement
            .link_in_base("seatpost")
            .expect("post is placed")
            .apply_point(cradle_in_post)
    };
    let c120 = place_cradle(120.0);
    let c200 = place_cradle(200.0);
    let c270 = place_cradle(270.0);
    let down_seat = Vector::along(collar.heading(), Mm::from_const(-1.0));
    assert!(((c200 - c120) - down_seat.scale(80.0)).norm().value() < 1e-9);
    assert!(((c270 - c120) - down_seat.scale(150.0)).norm().value() < 1e-9);
}

#[test]
fn saddle_landmarks_hold_target_rail_pitch_and_slide_along_rails() {
    use FeatureName as F;

    let frame = test_frame(common::test_chart(426.2, 643.196, 67.8395, 74.8395));
    let post = Seatpost::rigid(
        Mm::from_const(350.0),
        Mm::from_const(100.0),
        Mm::from_const(270.0),
        Mm::from_const(12.0),
        Mm::from_const(44.0),
    )
    .expect("post is valid");
    let saddle = common::sqlab_saddle();
    let frame_f = frame_features(&frame.spec());
    let saddle_f = saddle_features(&saddle.spec());
    let link = |name, features| PartLink::new(name, features).expect("name is non-empty");
    let attachment = |link: &str, feature| FeatureAttachment {
        link: link.into(),
        feature,
    };
    let connection =
        |name, parent, child| Connection::new(name, parent, child).expect("name is non-empty");
    let tree = build_bike_tree(
        vec![
            link("frame", frame_f.clone()),
            link("seatpost", seatpost_features(&post.spec())),
            link("clamp_head", seatpost_clamp_head_features(&post.spec())),
            link("saddle", saddle_f.clone()),
        ],
        vec![
            connection(
                "seat_insertion",
                attachment("frame", F::Collar),
                attachment("seatpost", F::SeatpostShaftBottom),
            ),
            connection(
                "saddle_tilt",
                attachment("seatpost", F::SeatpostCradle),
                attachment("clamp_head", F::SaddleClampHeadPivot),
            ),
            connection(
                "rail_offset",
                attachment("clamp_head", F::SaddleRailClamp),
                attachment("saddle", F::SaddleRails),
            ),
        ],
    )
    .expect("rear assembly forms a valid tree");

    let rail_pitch = Deg::from_const(5.0);
    let zero_tilt_heading = frame_f
        .get(F::Collar)
        .pose
        .heading()
        .turn(Deg::from_const(-90.0));
    let tilt = Heading::new(rail_pitch) - zero_tilt_heading;
    assert_ne!(tilt, Deg::ZERO);
    let insertion = Mm::from_const(200.0);
    let (rear_min, rear_max) = tree.slide_limits("rail_offset").unwrap();
    let expected_limit = saddle.rail_offset_limit(post.rail_clamp_length()).unwrap();
    assert_eq!((rear_min, rear_max), (-expected_limit, expected_limit));

    let place_at = |offset: Mm| {
        let configuration = Configuration::new(vec![
            ("seat_insertion".into(), JointValue::Distance(insertion)),
            ("saddle_tilt".into(), JointValue::Angle(tilt)),
            ("rail_offset".into(), JointValue::Distance(offset)),
        ])
        .expect("configuration is valid");
        let placement = place(&tree, &configuration, &Load::default()).expect("placement succeeds");
        placement.link_in_base("saddle").expect("saddle is placed")
    };
    let base = place_at(rear_min);
    let base_rails = base.apply_pose(saddle_f.get(F::SaddleRails).pose);
    assert!((base_rails.heading().deg().value() - rail_pitch.value()).abs() < 1e-12);
    let base_brp = base.apply_point(saddle_f.get(F::Brp).pose.origin());
    let rear_rail_dir = Vector::along(
        Heading::new(rail_pitch).turn(Deg::from_const(180.0)),
        Mm::from_const(1.0),
    );

    for offset in [Mm::from_const(2.0), rear_max] {
        let placed = place_at(offset);
        let placed_rails = placed.apply_pose(saddle_f.get(F::SaddleRails).pose);
        assert!((placed_rails.heading().deg().value() - rail_pitch.value()).abs() < 1e-12);
        let placed_brp = placed.apply_point(saddle_f.get(F::Brp).pose.origin());
        let expected_brp =
            base_brp + rear_rail_dir.scale(offset.checked_sub(rear_min).unwrap().value());
        assert_point_near(placed_brp, expected_brp);
    }
}

#[test]
fn front_cockpit_landmarks_slide_along_steerer_with_level_bar() {
    use FeatureName as F;

    let frame = test_frame(common::test_chart(426.2, 643.196, 67.8395, 74.8395));
    let cup = bike::LowerCup::from_spec(common::test_lower_cup());
    let fork = Fork::rigid(
        Mm::from_const(490.0),
        Mm::from_const(44.0),
        Steerer::Tapered,
    )
    .expect("fork is valid");
    let upper_stack = Mm::from_const(6.0);
    let max_spacers = Mm::from_const(40.0);
    let wheel_radius = Mm::from_const(372.0);

    let upper_headset_spec =
        UpperHeadsetSpec::new(upper_stack).expect("upper headset spec is valid");
    let stem = Stem::new(
        Mm::from_const(40.0),
        Mm::from_const(70.0),
        Deg::from_const(7.0),
    )
    .expect("stem is valid");
    let handlebar = Handlebar::from_spec(
        HandlebarSpec::new(Vector::<PartLocal>::new(
            Mm::from_const(-58.2),
            Mm::from_const(36.7),
        ))
        .unwrap(),
    );
    let wheel_spec = WheelSpec::new(wheel_radius).expect("wheel spec is valid");

    let stem_features = stem_features(&stem.spec());
    let handlebar_features = handlebar_features(&handlebar.spec());

    let link = |name, features| PartLink::new(name, features).expect("name is non-empty");
    let attachment = |link: &str, feature| FeatureAttachment {
        link: link.into(),
        feature,
    };
    let connection =
        |name, parent, child| Connection::new(name, parent, child).expect("name is non-empty");

    let tree = build_bike_tree(
        vec![
            link("frame", frame_features(&frame.spec())),
            link("lower_cup", lower_cup_features(&cup.spec())),
            link("fork", fork_features(&fork.spec())),
            link("rear_wheel", wheel_features(&wheel_spec)),
            link("front_wheel", wheel_features(&wheel_spec)),
            link(
                "upper_headset",
                upper_headset_features(&upper_headset_spec, max_spacers).unwrap(),
            ),
            link("stem", stem_features.clone()),
            link("handlebar", handlebar_features.clone()),
        ],
        vec![
            connection(
                "cup_in_head_tube",
                attachment("frame", F::HeadTubeBottom),
                attachment("lower_cup", F::LowerCupHeadTubeSeat),
            ),
            connection(
                "fork_on_crown_seat",
                attachment("lower_cup", F::LowerCupCrownRaceSeat),
                attachment("fork", F::CrownRace),
            ),
            connection(
                "rear_wheel",
                attachment("frame", F::RearAxle),
                attachment("rear_wheel", F::WheelHub),
            ),
            connection(
                "front_wheel",
                attachment("fork", F::FrontAxle),
                attachment("front_wheel", F::WheelHub),
            ),
            connection(
                "upper_headset_on_frame",
                attachment("frame", F::HeadTubeTop),
                attachment("upper_headset", F::UpperHeadsetHeadTubeSeat),
            ),
            connection(
                "stem_spacers",
                attachment("upper_headset", F::UpperHeadsetTop),
                attachment("stem", F::SteererClampBottom),
            ),
            connection(
                "bar_clamp",
                attachment("stem", F::BarClamp),
                attachment("handlebar", F::HandlebarClamp),
            ),
        ],
    )
    .expect("front cockpit forms a valid tree");

    let (min_spacers, tree_max_spacers) = tree.slide_limits("stem_spacers").unwrap();
    assert_eq!((min_spacers, tree_max_spacers), (Mm::ZERO, max_spacers));

    let zero_config = Configuration::new(vec![
        ("stem_spacers".into(), JointValue::Distance(Mm::ZERO)),
        ("bar_clamp".into(), JointValue::Angle(Deg::ZERO)),
    ])
    .expect("configuration is valid");
    let zero_ground =
        place_on_ground(&tree, &zero_config, &BikeLoad::Static).expect("ground placement succeeds");
    let bar_clamp_in_world = zero_ground.feature_pose("stem", F::BarClamp).unwrap();
    let level_bar_angle = Heading::new(Deg::ZERO) - bar_clamp_in_world.heading();
    assert_ne!(level_bar_angle, Deg::ZERO);

    let steerer_heading = zero_ground
        .feature_pose("upper_headset", F::UpperHeadsetTop)
        .unwrap()
        .heading();
    let base_config = Configuration::new(vec![
        ("stem_spacers".into(), JointValue::Distance(min_spacers)),
        ("bar_clamp".into(), JointValue::Angle(level_bar_angle)),
    ])
    .expect("configuration is valid");
    let base_ground =
        place_on_ground(&tree, &base_config, &BikeLoad::Static).expect("ground placement succeeds");
    let base_grip = base_ground
        .feature_point("handlebar", F::HandGrip)
        .unwrap()
        .point();

    for spacers in [min_spacers, Mm::from_const(15.0), max_spacers] {
        let configuration = Configuration::new(vec![
            ("stem_spacers".into(), JointValue::Distance(spacers)),
            ("bar_clamp".into(), JointValue::Angle(level_bar_angle)),
        ])
        .expect("configuration is valid");
        let ground = place_on_ground(&tree, &configuration, &BikeLoad::Static)
            .expect("ground placement succeeds");
        let bar_clamp = ground.feature_pose("stem", F::BarClamp).unwrap().origin();
        let hand_grip = ground.feature_pose("handlebar", F::HandGrip).unwrap();
        assert!(hand_grip.heading().deg().value().abs() < 1e-12);
        let grip_span = hand_grip.origin() - bar_clamp;
        assert!((grip_span.dx().value() - handlebar.clamp_to_grip().dx().value()).abs() < 1e-12);
        assert!((grip_span.dy().value() - handlebar.clamp_to_grip().dy().value()).abs() < 1e-12);
        assert_point_near(
            hand_grip.origin(),
            base_grip + Vector::along(steerer_heading, spacers),
        );
    }

    for out_of_range in [Mm::from_const(-1.0), Mm::from_const(41.0)] {
        let configuration = Configuration::new(vec![
            ("stem_spacers".into(), JointValue::Distance(out_of_range)),
            ("bar_clamp".into(), JointValue::Angle(level_bar_angle)),
        ])
        .expect("configuration is valid");
        assert!(place_on_ground(&tree, &configuration, &BikeLoad::Static).is_err());
    }
}

#[test]
fn two_link_suspension_fork_and_linkage_post_deflect_across_loads() {
    use FeatureName as F;

    let frame = test_frame(common::test_chart(426.2, 643.196, 67.8395, 74.8395));
    let cup = bike::LowerCup::from_spec(common::test_lower_cup());
    let fork_spec = ForkSpec::suspension(
        Mm::from_const(514.5),
        Mm::from_const(44.0),
        Mm::from_const(110.0),
        Steerer::Tapered,
    )
    .expect("fork spec is valid");
    let fork_sag = Some(SagPct::new(15.0).unwrap());
    let upper_stack = Mm::from_const(6.0);
    let max_spacers = Mm::from_const(30.0);
    let wheel_radius = Mm::from_const(372.0);
    let post = Seatpost::linkage(
        Mm::from_const(350.0),
        Mm::from_const(100.0),
        Mm::from_const(260.0),
        Mm::from_const(7.0),
        Mm::from_const(44.0),
        Mm::from_const(-4.3),
        Mm::from_const(5.5),
    )
    .expect("post is valid");
    let saddle = common::sqlab_saddle();
    let stem = Stem::new(
        Mm::from_const(40.0),
        Mm::from_const(80.0),
        Deg::from_const(-6.0),
    )
    .expect("stem is valid");
    let handlebar = Handlebar::from_spec(
        HandlebarSpec::new(Vector::<PartLocal>::new(
            Mm::from_const(-58.2),
            Mm::from_const(36.7),
        ))
        .unwrap(),
    );

    let insertion = Mm::from_const(150.0);
    let rail_offset = Mm::from_const(3.0);
    let dynamic_rail_pitch = Deg::from_const(5.0);
    let spacers = Mm::from_const(12.0);

    let assembled = assemble_bike(
        &BikeParts {
            frame: frame.spec(),
            bottom_bracket: BottomBracketSpec::concentric(),
            lower_cup: cup.spec(),
            upper_headset: UpperHeadsetSpec::new(upper_stack).unwrap(),
            fork: fork_spec,
            rear_wheel: WheelSpec::new(wheel_radius).unwrap(),
            front_wheel: WheelSpec::new(wheel_radius).unwrap(),
            seatpost: post.spec(),
            saddle: saddle.spec(),
            stem: stem.spec(),
            handlebar: handlebar.spec(),
        },
        fork_sag,
        max_spacers,
    )
    .expect("full two-link hardtail tree is valid");

    let zero_config = Configuration::new(vec![
        ("seat_insertion".into(), JointValue::Distance(insertion)),
        ("saddle_tilt".into(), JointValue::Angle(Deg::ZERO)),
        ("rail_offset".into(), JointValue::Distance(rail_offset)),
        ("stem_spacers".into(), JointValue::Distance(spacers)),
        ("bar_clamp".into(), JointValue::Angle(Deg::ZERO)),
    ])
    .unwrap();
    let zero_dyn = place_on_ground(&assembled.tree, &zero_config, &assembled.dynamic_load).unwrap();
    let rails_in_dyn = zero_dyn.feature_pose("saddle", F::SaddleRails).unwrap();
    let saddle_tilt = (Heading::new(dynamic_rail_pitch) - rails_in_dyn.heading()).wrapped();
    let grip_in_dyn = zero_dyn.feature_pose("handlebar", F::HandGrip).unwrap();
    let bar_clamp = (Heading::new(Deg::ZERO) - grip_in_dyn.heading()).wrapped();

    let config = Configuration::new(vec![
        ("seat_insertion".into(), JointValue::Distance(insertion)),
        ("saddle_tilt".into(), JointValue::Angle(saddle_tilt)),
        ("rail_offset".into(), JointValue::Distance(rail_offset)),
        ("stem_spacers".into(), JointValue::Distance(spacers)),
        ("bar_clamp".into(), JointValue::Angle(bar_clamp)),
    ])
    .unwrap();

    let tree_static = place_on_ground(&assembled.tree, &config, &BikeLoad::Static).unwrap();
    let tree_dynamic = place_on_ground(&assembled.tree, &config, &assembled.dynamic_load).unwrap();

    let static_metrics = handling_metrics(&tree_static).unwrap();
    let dynamic_metrics = handling_metrics(&tree_dynamic).unwrap();
    assert!(dynamic_metrics.leveled_hta > static_metrics.leveled_hta);
    assert!(dynamic_metrics.leveled_sta > static_metrics.leveled_sta);
    assert!(
        (tree_dynamic
            .feature_pose("saddle", F::SaddleRails)
            .unwrap()
            .heading()
            .deg()
            .value()
            - dynamic_rail_pitch.value())
        .abs()
            < 1e-12
    );
    assert!(
        tree_dynamic
            .feature_pose("handlebar", F::HandGrip)
            .unwrap()
            .heading()
            .deg()
            .value()
            .abs()
            < 1e-12
    );

    assert!(dynamic_metrics.wheelbase < static_metrics.wheelbase);
    let st_saddle_span = tree_static
        .feature_point("saddle", F::SaddleRails)
        .unwrap()
        .point()
        .distance_to(tree_static.feature_point("saddle", F::Brp).unwrap().point())
        .value();
    let dy_saddle_span = tree_dynamic
        .feature_point("saddle", F::SaddleRails)
        .unwrap()
        .point()
        .distance_to(
            tree_dynamic
                .feature_point("saddle", F::Brp)
                .unwrap()
                .point(),
        )
        .value();
    assert!((st_saddle_span - dy_saddle_span).abs() < 1e-12);
}

#[test]
fn link_based_measurement_transfer_distinguishes_deflecting_links_and_enforces_load_states() {
    use FeatureName as F;

    let frame = test_frame(common::test_chart(426.2, 643.196, 67.8395, 74.8395));
    let cup = bike::LowerCup::from_spec(common::test_lower_cup());
    let fork_spec = ForkSpec::suspension(
        Mm::from_const(514.5),
        Mm::from_const(44.0),
        Mm::from_const(110.0),
        Steerer::Tapered,
    )
    .unwrap();
    let fork_sag = Some(SagPct::new(20.0).unwrap());
    let post = Seatpost::linkage(
        Mm::from_const(350.0),
        Mm::from_const(100.0),
        Mm::from_const(260.0),
        Mm::from_const(7.0),
        Mm::from_const(44.0),
        Mm::from_const(-4.3),
        Mm::from_const(5.5),
    )
    .unwrap();
    let wheel_f = wheel_features(&WheelSpec::new(Mm::from_const(372.0)).unwrap());
    let bb_spec = BottomBracketSpec::concentric();

    let link = |name, features| PartLink::new(name, features).unwrap();
    let attach = |link: &str, feature| FeatureAttachment {
        link: link.into(),
        feature,
    };
    let connect = |name, parent, child| Connection::new(name, parent, child).unwrap();

    let tree = build_bike_tree(
        vec![
            link("frame", frame_features(&frame.spec())),
            link("bottom_bracket", bottom_bracket_features(&bb_spec)),
            link("lower_cup", lower_cup_features(&cup.spec())),
            link("fork_crown", fork_crown_features(&fork_spec).unwrap()),
            link("fork_lowers", fork_lowers_features(&fork_spec).unwrap()),
            link("rear_wheel", wheel_f.clone()),
            link("front_wheel", wheel_f),
            link(
                "seatpost_shaft",
                seatpost_shaft_features(&post.spec()).unwrap(),
            ),
            link(
                "seatpost_cradle",
                seatpost_cradle_features(&post.spec()).unwrap(),
            ),
        ],
        vec![
            connect(
                "bottom_bracket",
                attach("frame", F::BbShell),
                attach("bottom_bracket", F::BbShellSeat),
            ),
            connect(
                "cup_in_head_tube",
                attach("frame", F::HeadTubeBottom),
                attach("lower_cup", F::LowerCupHeadTubeSeat),
            ),
            connect(
                "fork_on_crown_seat",
                attach("lower_cup", F::LowerCupCrownRaceSeat),
                attach("fork_crown", F::CrownRace),
            ),
            connect(
                "fork_sag",
                attach("fork_crown", F::ForkStanchions),
                attach("fork_lowers", F::ForkLowers),
            ),
            connect(
                "rear_wheel",
                attach("frame", F::RearAxle),
                attach("rear_wheel", F::WheelHub),
            ),
            connect(
                "front_wheel",
                attach("fork_lowers", F::FrontAxle),
                attach("front_wheel", F::WheelHub),
            ),
            connect(
                "seat_insertion",
                attach("frame", F::Collar),
                attach("seatpost_shaft", F::SeatpostShaftBottom),
            ),
            connect(
                "post_sag",
                attach("seatpost_shaft", F::SeatpostLinkageBase),
                attach("seatpost_cradle", F::SeatpostLinkageSlider),
            ),
        ],
    )
    .unwrap();

    let config = Configuration::new(vec![(
        "seat_insertion".into(),
        JointValue::Distance(Mm::from_const(150.0)),
    )])
    .unwrap();
    let dynamic_load = BikeLoad::Dynamic(
        Load::new(vec![
            (
                "fork_sag".into(),
                JointValue::Distance(fork_spec.sag_distance(fork_sag).unwrap().unwrap()),
            ),
            (
                "post_sag".into(),
                JointValue::Distance(post.spec().sag_distance().unwrap()),
            ),
        ])
        .unwrap(),
    );

    let static_ground = place_on_ground(&tree, &config, &BikeLoad::Static).unwrap();
    let dynamic_ground = place_on_ground(&tree, &config, &dynamic_load).unwrap();

    // Identical static point on fork_crown vs fork_lowers diverges by the compressed stanchion vector.
    let static_crown_origin = static_ground
        .feature_point("fork_crown", F::CrownRace)
        .unwrap();
    let dyn_on_crown = transfer(
        &static_ground,
        &dynamic_ground,
        "fork_crown",
        static_crown_origin,
    )
    .unwrap();
    let dyn_on_lowers = transfer(
        &static_ground,
        &dynamic_ground,
        "fork_lowers",
        static_crown_origin,
    )
    .unwrap();
    let lowers_minus_crown = dyn_on_crown.vector_to(dyn_on_lowers).unwrap();
    assert_eq!(lowers_minus_crown.load_state(), LoadState::Dynamic);
    let expected_fork_shift = Vector::along(
        dynamic_ground
            .link_in_world("fork_crown")
            .unwrap()
            .heading_in_dst(),
        -fork_spec.sag_distance(fork_sag).unwrap().unwrap(),
    );
    assert!(
        (lowers_minus_crown.vector() - expected_fork_shift)
            .norm()
            .value()
            < 1e-9
    );

    // Identical static point on seatpost_shaft vs seatpost_cradle diverges by the post linkage deflection.
    let static_cradle_pt = static_ground
        .feature_point("seatpost_cradle", F::SeatpostCradle)
        .unwrap();
    let dyn_on_cradle = transfer(
        &static_ground,
        &dynamic_ground,
        "seatpost_cradle",
        static_cradle_pt,
    )
    .unwrap();
    let dyn_on_shaft = transfer(
        &static_ground,
        &dynamic_ground,
        "seatpost_shaft",
        static_cradle_pt,
    )
    .unwrap();
    let expected_dyn_cradle = dynamic_ground
        .feature_point("seatpost_cradle", F::SeatpostCradle)
        .unwrap();
    assert_point_near(dyn_on_cradle.point(), expected_dyn_cradle.point());
    assert!(
        dyn_on_cradle
            .point()
            .distance_to(dyn_on_shaft.point())
            .value()
            > 6.0
    );

    // Static -> dynamic -> static roundtrip for point and vector.
    let roundtrip = transfer(
        &dynamic_ground,
        &static_ground,
        "seatpost_cradle",
        dyn_on_cradle,
    )
    .unwrap();
    assert_point_near(roundtrip.point(), static_cradle_pt.point());
    assert_eq!(roundtrip.load_state(), LoadState::Static);

    let vec_in_static = PlacedVector::new(
        Vector::new(Mm::from_const(120.0), Mm::from_const(-35.0)),
        LoadState::Static,
    );
    let vec_in_dyn =
        transfer_vector(&static_ground, &dynamic_ground, "frame", vec_in_static).unwrap();
    assert_eq!(vec_in_dyn.load_state(), LoadState::Dynamic);
    let vec_back = transfer_vector(&dynamic_ground, &static_ground, "frame", vec_in_dyn).unwrap();
    assert_eq!(vec_back.load_state(), LoadState::Static);
    assert!((vec_back.vector() - vec_in_static.vector()).norm().value() < 1e-9);

    // Empty link and LoadStateMismatch rejections.
    assert!(matches!(
        transfer(&static_ground, &dynamic_ground, "", static_crown_origin),
        Err(BikeError::InvalidInput(_))
    ));
    assert!(matches!(
        transfer_vector(&static_ground, &dynamic_ground, "", vec_in_static),
        Err(BikeError::InvalidInput(_))
    ));
    assert_eq!(
        transfer(
            &dynamic_ground,
            &static_ground,
            "fork_crown",
            static_crown_origin
        )
        .unwrap_err(),
        BikeError::LoadStateMismatch {
            expected: LoadState::Dynamic,
            actual: LoadState::Static,
        }
    );
    let wrong_vec = PlacedVector::new(vec_in_static.vector(), LoadState::Dynamic);
    assert_eq!(
        transfer_vector(&static_ground, &dynamic_ground, "frame", wrong_vec).unwrap_err(),
        BikeError::LoadStateMismatch {
            expected: LoadState::Static,
            actual: LoadState::Dynamic,
        }
    );
    let fit = fit_frame(&dynamic_ground).unwrap();
    assert_eq!(
        fit.offset_to(static_crown_origin).unwrap_err(),
        BikeError::LoadStateMismatch {
            expected: LoadState::Dynamic,
            actual: LoadState::Static,
        }
    );
    assert_eq!(
        fit.point_at(vec_in_static).unwrap_err(),
        BikeError::LoadStateMismatch {
            expected: LoadState::Dynamic,
            actual: LoadState::Static,
        }
    );
    assert_eq!(
        fit.offset_to(dyn_on_cradle).unwrap().load_state(),
        LoadState::Dynamic
    );
    assert_eq!(
        static_crown_origin.vector_to(dyn_on_crown).unwrap_err(),
        BikeError::LoadStateMismatch {
            expected: LoadState::Static,
            actual: LoadState::Dynamic,
        }
    );

    // Unknown link rejection.
    assert!(matches!(
        transfer(
            &static_ground,
            &dynamic_ground,
            "ghost",
            static_crown_origin
        ),
        Err(BikeError::InvalidInput(_))
    ));

    // Reject transfer between placements from different active configurations.
    let shifted_config = Configuration::new(vec![(
        "seat_insertion".into(),
        JointValue::Distance(Mm::from_const(170.0)),
    )])
    .unwrap();
    let shifted_dynamic = place_on_ground(&tree, &shifted_config, &dynamic_load).unwrap();
    let cfg_err = transfer(
        &static_ground,
        &shifted_dynamic,
        "seatpost_cradle",
        static_cradle_pt,
    )
    .unwrap_err();
    assert!(
        cfg_err.to_string().contains("different configurations"),
        "{cfg_err}"
    );

    // Reject transfer between identical load states (prevents double-sagging).
    let deeper_load = BikeLoad::Dynamic(
        Load::new(vec![
            (
                "fork_sag".into(),
                JointValue::Distance(Mm::from_const(33.0)),
            ),
            (
                "post_sag".into(),
                JointValue::Distance(post.spec().sag_distance().unwrap()),
            ),
        ])
        .unwrap(),
    );
    let deeper_dynamic = place_on_ground(&tree, &config, &deeper_load).unwrap();
    let same_state_err = transfer(
        &dynamic_ground,
        &deeper_dynamic,
        "seatpost_cradle",
        dyn_on_cradle,
    )
    .unwrap_err();
    assert!(
        same_state_err.to_string().contains("identical load states"),
        "{same_state_err}"
    );

    // Reject transfer between placements of different trees sharing link names.
    let other_frame = test_frame(common::test_chart(440.0, 650.0, 68.0, 74.0));
    let other_tree = build_bike_tree(
        vec![
            link("frame", frame_features(&other_frame.spec())),
            link("lower_cup", lower_cup_features(&cup.spec())),
            link("fork_crown", fork_crown_features(&fork_spec).unwrap()),
            link("fork_lowers", fork_lowers_features(&fork_spec).unwrap()),
            link(
                "rear_wheel",
                wheel_features(&WheelSpec::new(Mm::from_const(372.0)).unwrap()),
            ),
            link(
                "front_wheel",
                wheel_features(&WheelSpec::new(Mm::from_const(372.0)).unwrap()),
            ),
        ],
        vec![
            connect(
                "cup_in_head_tube",
                attach("frame", F::HeadTubeBottom),
                attach("lower_cup", F::LowerCupHeadTubeSeat),
            ),
            connect(
                "fork_on_crown_seat",
                attach("lower_cup", F::LowerCupCrownRaceSeat),
                attach("fork_crown", F::CrownRace),
            ),
            connect(
                "fork_sag",
                attach("fork_crown", F::ForkStanchions),
                attach("fork_lowers", F::ForkLowers),
            ),
            connect(
                "rear_wheel",
                attach("frame", F::RearAxle),
                attach("rear_wheel", F::WheelHub),
            ),
            connect(
                "front_wheel",
                attach("fork_lowers", F::FrontAxle),
                attach("front_wheel", F::WheelHub),
            ),
        ],
    )
    .unwrap();
    let other_dynamic = place_on_ground(
        &other_tree,
        &Configuration::default(),
        &BikeLoad::Dynamic(
            Load::new(vec![(
                "fork_sag".into(),
                JointValue::Distance(fork_spec.sag_distance(fork_sag).unwrap().unwrap()),
            )])
            .unwrap(),
        ),
    )
    .unwrap();
    let static_frame_pt = static_ground.feature_point("frame", F::Collar).unwrap();
    let tree_err = transfer(&static_ground, &other_dynamic, "frame", static_frame_pt).unwrap_err();
    assert!(
        tree_err.to_string().contains("different trees"),
        "{tree_err}"
    );
}
