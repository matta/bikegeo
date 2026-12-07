//! Places real parts through the tree and checks the results against today's
//! assembly code in `bike.rs`.

mod common;

use bikegeo_core::bike::{Frameset, RearAssembly};
use bikegeo_core::features::FeatureName;
use bikegeo_core::geometry::{PartLocal, Point};
use bikegeo_core::parts::{Fork, ForkSpec, Seatpost, fork, lower_cup, seatpost};
use bikegeo_core::provenance::Sourced;
use bikegeo_core::standards::Steerer;
use bikegeo_core::tree::{
    Attachment, Configuration, Joint, JointKind, JointRole, JointValue, Link, build_tree, place,
};
use bikegeo_core::units::{Deg, Mm};

fn assert_point_near(actual: Point<PartLocal>, expected: Point<PartLocal>) {
    let dx = actual.x().value() - expected.x().value();
    let dy = actual.y().value() - expected.y().value();
    assert!(
        dx.abs() < 1e-9 && dy.abs() < 1e-9,
        "expected ({}, {}), got ({}, {})",
        expected.x().value(),
        expected.y().value(),
        actual.x().value(),
        actual.y().value()
    );
}

#[test]
fn lower_cup_and_fork_placement_match_the_frameset_composition() {
    let frame = common::frame(common::assumed_chart(420.0, 610.0, 71.0, 73.0));
    let cup = frame.default_lower_cup();
    let fork_spec = ForkSpec::rigid(
        Sourced::assumed(Mm::from_const(370.0)),
        Sourced::assumed(Mm::from_const(43.0)),
        Steerer::Straight118,
    )
    .expect("fork spec is valid");

    let frame_features = bikegeo_core::parts::frame::features(&frame.spec());
    let cup_features = lower_cup::features(&cup.spec());
    let fork_features = fork::features(&fork_spec);

    let tree = build_tree(
        vec![
            Link::new("frame", frame_features.clone()).expect("name is non-empty"),
            Link::new("lower_cup", cup_features.clone()).expect("name is non-empty"),
            Link::new("fork", fork_features).expect("name is non-empty"),
        ],
        vec![
            Joint::new(
                "cup_in_head_tube",
                Attachment {
                    link: "frame".into(),
                    feature: FeatureName::HeadTubeBottom,
                },
                Attachment {
                    link: "lower_cup".into(),
                    feature: FeatureName::LowerCupHeadTubeSeat,
                },
                JointKind::Fixed,
            )
            .expect("joint is valid"),
            Joint::new(
                "fork_on_crown_seat",
                Attachment {
                    link: "lower_cup".into(),
                    feature: FeatureName::LowerCupCrownRaceSeat,
                },
                Attachment {
                    link: "fork".into(),
                    feature: FeatureName::CrownRace,
                },
                JointKind::Fixed,
            )
            .expect("joint is valid"),
        ],
    )
    .expect("frame, cup and fork form a valid tree");

    let placement = place(&tree, &Configuration::default()).expect("placement succeeds");

    // The cup's head tube seat lands on the frame's head tube bottom.
    let cup_in_frame = placement.link_in_base("lower_cup").expect("cup is placed");
    let head_tube_bottom = frame_features
        .get(FeatureName::HeadTubeBottom)
        .pose
        .origin();
    assert_point_near(
        cup_in_frame.apply_point(
            cup_features
                .get(FeatureName::LowerCupHeadTubeSeat)
                .pose
                .origin(),
        ),
        head_tube_bottom,
    );

    // The fork lands where `Frameset` puts it: the cup's fork mate after the frame's headset mate.
    let frameset_fork_in_frame = cup
        .fork_mate()
        .compose(frame.lower_headset_mate())
        .transform();
    let fork_in_frame = placement.link_in_base("fork").expect("fork is placed");
    for point in [
        Point::origin(),
        Point::new(Mm::from_const(30.0), Mm::from_const(12.0)),
        Point::new(Mm::from_const(-5.0), Mm::from_const(-100.0)),
    ] {
        assert_point_near(
            fork_in_frame.apply_point(point),
            frameset_fork_in_frame.apply_point(point),
        );
    }
}

#[test]
fn seatpost_insertion_matches_the_rear_assembly() {
    // The frame requires 120 mm of insertion and allows 290 mm; the post requires
    // 100 mm and allows 270 mm. So the minimum comes from the frame and the maximum
    // from the post.
    let mut chart = common::assumed_chart(426.2, 643.196, 67.8395, 74.8395);
    chart.min_frame_insertion = Sourced::assumed(Mm::from_const(120.0));
    let frame = common::frame(chart);
    let fork = Fork::rigid(
        Mm::from_const(490.0),
        Mm::from_const(44.0),
        Steerer::Tapered,
    )
    .expect("fork is valid");
    let frameset = Frameset::mate(
        frame,
        frame.default_lower_cup(),
        Mm::from_const(16.0),
        Mm::from_const(30.0),
        fork,
        Mm::from_const(372.0),
    )
    .expect("frameset is valid");
    let post = Seatpost::rigid(
        Mm::from_const(350.0),
        Mm::from_const(100.0),
        Mm::from_const(270.0),
        Mm::from_const(12.0),
        Mm::from_const(44.0),
    )
    .expect("post is valid");
    let rear = RearAssembly::new(frameset, post, common::sqlab_saddle(), Deg::from_const(5.0))
        .expect("rear assembly is valid");

    let post_features = seatpost::features(&post.spec());
    let tree = build_tree(
        vec![
            Link::new("frame", bikegeo_core::parts::frame::features(&frame.spec()))
                .expect("name is non-empty"),
            Link::new("seatpost", post_features.clone()).expect("name is non-empty"),
        ],
        vec![
            Joint::new(
                "seat_insertion",
                Attachment {
                    link: "frame".into(),
                    feature: FeatureName::Collar,
                },
                Attachment {
                    link: "seatpost".into(),
                    feature: FeatureName::SeatpostShaftBottom,
                },
                JointKind::Prismatic {
                    role: JointRole::Active,
                },
            )
            .expect("joint is valid"),
        ],
    )
    .expect("frame and post form a valid tree");

    assert_eq!(
        tree.slide_limits("seat_insertion"),
        Some((Mm::from_const(120.0), Mm::from_const(270.0)))
    );
    assert_eq!(
        tree.slide_limits("seat_insertion"),
        Some(rear.insertion_slide().range())
    );

    // The rear assembly places the post in the leveled world; undoing the frame's
    // leveling puts its cradle back in frame coordinates, where the tree works.
    let static_frameset = frameset.place_static();
    let world_to_frame = static_frameset.frame_to_world.inverse();
    let cradle_in_post = post_features.get(FeatureName::SeatpostCradle).pose.origin();
    for insertion in [120.0, 200.0, 270.0] {
        let configuration = Configuration::new(vec![(
            "seat_insertion".into(),
            JointValue::Distance(Mm::try_new(insertion).unwrap()),
        )])
        .expect("configuration is valid");
        let placement = place(&tree, &configuration).expect("placement succeeds");
        let post_in_frame = placement.link_in_base("seatpost").expect("post is placed");
        let rear_placement = rear
            .place(
                &static_frameset,
                Mm::try_new(insertion).unwrap(),
                Mm::from_const(0.0),
            )
            .expect("insertion is within the rear assembly's range");
        assert_point_near(
            post_in_frame.apply_point(cradle_in_post),
            world_to_frame.apply_point(rear_placement.rail_pivot.origin()),
        );
    }
}
