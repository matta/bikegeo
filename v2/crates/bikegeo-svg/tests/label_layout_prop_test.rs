//! Property-based fuzz tests for the 4-tier [`bikegeo_svg::label_layout`] solver.

#![cfg(not(target_arch = "wasm32"))]

use bikegeo_svg::label_layout::{
    Annotation, FillMode, LayoutTier, Obstacle, PxPoint, PxRect, count_leader_box_overlaps,
    count_overlaps, layout_labels,
};
use proptest::prelude::*;

fn arb_point(bounds: PxRect) -> impl Strategy<Value = PxPoint> {
    (bounds.left..=bounds.right, bounds.top..=bounds.bottom).prop_map(|(x, y)| PxPoint::new(x, y))
}

fn arb_obstacle(bounds: PxRect) -> impl Strategy<Value = Obstacle> {
    prop_oneof![
        (arb_point(bounds), arb_point(bounds), 0.5_f64..3.0)
            .prop_map(|(a, b, half_width)| { Obstacle::Segment { a, b, half_width } }),
        (
            arb_point(bounds),
            5.0_f64..90.0,
            prop_oneof![Just(FillMode::Hollow), Just(FillMode::Filled)]
        )
            .prop_map(|(center, radius, fill)| Obstacle::Circle {
                center,
                radius,
                stroke_half_width: 1.5,
                fill,
            }),
    ]
}

fn arb_annotation(bounds: PxRect) -> impl Strategy<Value = Annotation> {
    (
        arb_point(bounds),
        prop_oneof![
            Just("BRP".to_string()),
            Just("seat_insertion".to_string()),
            Just("upper_headset_on_frame".to_string()),
            Just("FrontAxle Δ8.1 mm".to_string()),
        ],
    )
        .prop_map(move |(anchor, title)| Annotation {
            anchor,
            title,
            detail: None,
            color: "#111827",
            outward_hint: Some(bounds.center()),
        })
}

proptest! {
    #![proptest_config(ProptestConfig::with_cases(128))]

    #[test]
    fn moderate_scenes_place_every_annotation_without_overlap_when_clean(
        obstacles in proptest::collection::vec(
            arb_obstacle(PxRect { left: 40.0, top: 40.0, right: 760.0, bottom: 560.0 }),
            0..8
        ),
        annotations in proptest::collection::vec(
            arb_annotation(PxRect { left: 80.0, top: 80.0, right: 720.0, bottom: 520.0 }),
            1..12
        ),
    ) {
        let bounds = PxRect { left: 0.0, top: 0.0, right: 800.0, bottom: 600.0 };
        let result = layout_labels(bounds, &obstacles, &annotations);

        prop_assert_eq!(result.placed.len(), annotations.len());
        for p in &result.placed {
            prop_assert!(bounds.contains_rect(p.box_rect));
        }
        let exact_overlaps = count_overlaps(&result.placed, &obstacles, 0.0);
        let exact_leader_box = count_leader_box_overlaps(&result.placed, 0.0);
        prop_assert_eq!(result.overlap_count, exact_overlaps);
        prop_assert_eq!(result.leader_box_overlaps, exact_leader_box);
        if result.tier != LayoutTier::DegradedBackstop {
            prop_assert_eq!(result.overlap_count, 0);
            prop_assert_eq!(result.leader_box_overlaps, 0);
            let min_leader = match result.tier {
                LayoutTier::DirectNearby => 22.0 - 1e-6,
                LayoutTier::LetterBadges => 18.0 - 1e-6,
                LayoutTier::Empty => 0.0,
                LayoutTier::DegradedBackstop => unreachable!(),
            };
            for placed in &result.placed {
                let end = placed.leader_end;
                prop_assert!(end.is_some());
                prop_assert!(placed.anchor.dist(end.unwrap()) >= min_leader);
            }
        }
    }

    #[test]
    fn cramped_adversarial_scenes_exercise_tier4_backstop_without_panicking(
        obstacles in proptest::collection::vec(
            arb_obstacle(PxRect { left: 0.0, top: 0.0, right: 85.0, bottom: 65.0 }),
            2..10
        ),
        annotations in proptest::collection::vec(
            arb_annotation(PxRect { left: 5.0, top: 5.0, right: 80.0, bottom: 60.0 }),
            6..18
        ),
    ) {
        let bounds = PxRect { left: 0.0, top: 0.0, right: 85.0, bottom: 65.0 };
        let result = layout_labels(bounds, &obstacles, &annotations);

        prop_assert_eq!(result.placed.len(), annotations.len());
        for p in &result.placed {
            prop_assert!(bounds.contains_rect(p.box_rect));
        }
        let exact_overlaps = count_overlaps(&result.placed, &obstacles, 0.0);
        let exact_leader_box = count_leader_box_overlaps(&result.placed, 0.0);
        prop_assert_eq!(result.overlap_count, exact_overlaps);
        prop_assert_eq!(result.leader_box_overlaps, exact_leader_box);
        prop_assert!(matches!(
            result.tier,
            LayoutTier::DirectNearby | LayoutTier::LetterBadges | LayoutTier::DegradedBackstop
        ));
    }
}
