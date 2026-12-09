//! Prints full 12-link Rust `Tree<FeatureKind>` assemblies as URDF XML along
//! with their configurations, joint limits, and Rust `place` / `place_on_ground`
//! results so `tools/urdf_oracle.py` can check the Rust tree itself through
//! `yourdfpy`.

use std::collections::BTreeMap;
use std::path::Path;

use bikegeo_core::{
    BottomBracketSpec, Configuration, Connection, Deg, DynamicWorld, FeatureAttachment,
    FeatureKind, FeatureName, Fork, Frame, Frameset, GroundPlacement, Heading, JointMotion,
    JointValue, Load, Mm, PartLink, Placement, Pose, Seatpost, StaticWorld, Stem, UpperHeadsetSpec,
    WheelSpec, WorldSpace, bottom_bracket_features, build_bike_tree, export_urdf, fit_frame,
    fork_features, frame_features, handlebar_features, lower_cup_features, place, place_on_ground,
    saddle_features, seatpost_clamp_head_features, seatpost_features, stem_features,
    upper_headset_features, urdf_frame_link_name, wheel_features,
};
use bikegeo_data::{Catalog, RiderFit};
use serde_json::{Value, json};

fn pose_json<S>(pose: Pose<S>) -> Value {
    json!({
        "x": pose.origin().x().value(),
        "y": pose.origin().y().value(),
        "h": pose.heading().deg().value(),
    })
}

fn attach(link: &str, feature: FeatureName) -> FeatureAttachment {
    FeatureAttachment {
        link: link.into(),
        feature,
    }
}

fn connect(name: &str, parent: FeatureAttachment, child: FeatureAttachment) -> Connection {
    Connection::new(name, parent, child).expect("connection name is non-empty")
}

struct BuildParts {
    name: String,
    oracle_name: Option<String>,
    frame: Frame,
    fork: Fork,
    post: Seatpost,
    stem: Stem,
    saddle: bikegeo_core::Saddle,
    handlebar: bikegeo_core::Handlebar,
    upper_stack: Mm,
    max_spacers: Mm,
    rear_wheel_radius: Mm,
    front_wheel_radius: Mm,
    bottom_bracket: BottomBracketSpec,
    insertion: Mm,
    rail_offset: Mm,
    spacers: Mm,
    bb_rotation: Option<Deg>,
    dynamic_rail_pitch: Deg,
}

fn assemble_tree(parts: &BuildParts) -> bikegeo_core::Tree<FeatureKind> {
    use FeatureName as F;

    let cup = parts.frame.default_lower_cup();
    let upper_headset =
        UpperHeadsetSpec::new(parts.upper_stack, parts.max_spacers).expect("valid upper headset");
    let rear_wheel = WheelSpec::new(parts.rear_wheel_radius).expect("valid rear wheel");
    let front_wheel = WheelSpec::new(parts.front_wheel_radius).expect("valid front wheel");

    let links = vec![
        PartLink::new("frame", frame_features(&parts.frame.spec())).unwrap(),
        PartLink::new(
            "bottom_bracket",
            bottom_bracket_features(&parts.bottom_bracket),
        )
        .unwrap(),
        PartLink::new("lower_cup", lower_cup_features(&cup.spec())).unwrap(),
        PartLink::new("fork", fork_features(&parts.fork.spec())).unwrap(),
        PartLink::new("rear_wheel", wheel_features(&rear_wheel)).unwrap(),
        PartLink::new("front_wheel", wheel_features(&front_wheel)).unwrap(),
        PartLink::new("seatpost", seatpost_features(&parts.post.spec())).unwrap(),
        PartLink::new(
            "clamp_head",
            seatpost_clamp_head_features(&parts.post.spec()),
        )
        .unwrap(),
        PartLink::new("saddle", saddle_features(&parts.saddle.spec())).unwrap(),
        PartLink::new("upper_headset", upper_headset_features(&upper_headset)).unwrap(),
        PartLink::new("stem", stem_features(&parts.stem.spec())).unwrap(),
        PartLink::new("handlebar", handlebar_features(&parts.handlebar.spec())).unwrap(),
    ];

    let connections = vec![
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
            attach("fork", F::CrownRace),
        ),
        connect(
            "rear_wheel",
            attach("frame", F::RearAxle),
            attach("rear_wheel", F::WheelHub),
        ),
        connect(
            "front_wheel",
            attach("fork", F::FrontAxle),
            attach("front_wheel", F::WheelHub),
        ),
        connect(
            "seat_insertion",
            attach("frame", F::Collar),
            attach("seatpost", F::SeatpostShaftBottom),
        ),
        connect(
            "saddle_tilt",
            attach("seatpost", F::SeatpostCradle),
            attach("clamp_head", F::SaddleClampHeadPivot),
        ),
        connect(
            "rail_offset",
            attach("clamp_head", F::SaddleRailClamp),
            attach("saddle", F::SaddleRails),
        ),
        connect(
            "upper_headset_on_frame",
            attach("frame", F::HeadTubeTop),
            attach("upper_headset", F::UpperHeadsetHeadTubeSeat),
        ),
        connect(
            "stem_spacers",
            attach("upper_headset", F::UpperHeadsetTop),
            attach("stem", F::SteererClampBottom),
        ),
        connect(
            "bar_clamp",
            attach("stem", F::BarClamp),
            attach("handlebar", F::HandlebarClamp),
        ),
    ];

    build_bike_tree(links, connections).expect("valid 12-link bike tree")
}

fn build_configuration(parts: &BuildParts, saddle_tilt: Deg, bar_clamp: Deg) -> Configuration {
    let mut entries = vec![
        (
            "seat_insertion".to_owned(),
            JointValue::Distance(parts.insertion),
        ),
        ("saddle_tilt".to_owned(), JointValue::Angle(saddle_tilt)),
        (
            "rail_offset".to_owned(),
            JointValue::Distance(parts.rail_offset),
        ),
        (
            "stem_spacers".to_owned(),
            JointValue::Distance(parts.spacers),
        ),
        ("bar_clamp".to_owned(), JointValue::Angle(bar_clamp)),
    ];
    if let Some(angle) = parts.bb_rotation {
        entries.push(("bottom_bracket".to_owned(), JointValue::Angle(angle)));
    }
    Configuration::new(entries).expect("unique joint entries")
}

fn configuration_json(parts: &BuildParts, saddle_tilt: Deg, bar_clamp: Deg) -> Value {
    let mut map = BTreeMap::new();
    map.insert(
        "seat_insertion",
        json!({"kind": "distance", "value": parts.insertion.value()}),
    );
    map.insert(
        "saddle_tilt",
        json!({"kind": "angle", "value": saddle_tilt.value()}),
    );
    map.insert(
        "rail_offset",
        json!({"kind": "distance", "value": parts.rail_offset.value()}),
    );
    map.insert(
        "stem_spacers",
        json!({"kind": "distance", "value": parts.spacers.value()}),
    );
    map.insert(
        "bar_clamp",
        json!({"kind": "angle", "value": bar_clamp.value()}),
    );
    if let Some(angle) = parts.bb_rotation {
        map.insert(
            "bottom_bracket",
            json!({"kind": "angle", "value": angle.value()}),
        );
    }
    json!(map)
}

fn joint_limits_json(tree: &bikegeo_core::Tree<FeatureKind>) -> Value {
    let mut map = BTreeMap::new();
    for joint in tree.joints() {
        let entry = match joint.motion() {
            JointMotion::Fixed => json!({"kind": "fixed", "min": null, "max": null}),
            JointMotion::Prismatic { min, max, .. } => {
                json!({"kind": "prismatic", "min": min.value(), "max": max.value()})
            }
            JointMotion::Revolute {
                limits: Some((min, max)),
            } => {
                json!({"kind": "revolute", "min": min.value(), "max": max.value()})
            }
            JointMotion::Revolute { limits: None } => {
                json!({"kind": "continuous", "min": null, "max": null})
            }
        };
        map.insert(joint.name(), entry);
    }
    json!(map)
}

fn base_placements_json(
    tree: &bikegeo_core::Tree<FeatureKind>,
    placement: &Placement,
) -> (Value, Value) {
    let mut links = BTreeMap::new();
    let mut frames = BTreeMap::new();
    for link in tree.links() {
        let link_in_base = placement
            .link_in_base(link.name())
            .expect("all tree links are placed");
        links.insert(link.name(), pose_json(link_in_base.pose_in_dst()));
        for frame in link.frames() {
            let key = urdf_frame_link_name(link.name(), frame.name());
            frames.insert(key, pose_json(link_in_base.apply_pose(frame.pose())));
        }
    }
    (json!(links), json!(frames))
}

fn ground_placements_json<W: WorldSpace>(
    tree: &bikegeo_core::Tree<FeatureKind>,
    ground: &GroundPlacement<W>,
) -> (Value, Value) {
    let mut links = BTreeMap::new();
    let mut frames = BTreeMap::new();
    for link in tree.links() {
        let link_in_world = ground
            .link_in_world(link.name())
            .expect("all tree links are placed");
        links.insert(link.name(), pose_json(link_in_world.pose_in_dst()));
        for frame in link.frames() {
            let key = urdf_frame_link_name(link.name(), frame.name());
            frames.insert(key, pose_json(link_in_world.apply_pose(frame.pose())));
        }
    }
    (json!(links), json!(frames))
}

fn export_oracle_build(parts: &BuildParts) -> Value {
    let tree = assemble_tree(parts);
    let frameset = Frameset::mate(
        parts.frame,
        parts.frame.default_lower_cup(),
        parts.upper_stack,
        parts.max_spacers,
        parts.fork,
        parts.rear_wheel_radius,
    )
    .expect("valid frameset");
    let dynamic_frameset = frameset.place_dynamic();

    let zero_config = build_configuration(parts, Deg::ZERO, Deg::ZERO);
    let zero_base = place(&tree, &zero_config, &Load::default()).expect("zero clamp config places");
    let stem_in_base = zero_base.link_in_base("stem").unwrap();
    let stem_f = stem_features(&parts.stem.spec());
    let bar_clamp_in_dynamic = dynamic_frameset
        .frame_to_world
        .apply_pose(stem_in_base.apply_pose(stem_f.get(FeatureName::BarClamp).pose));
    let bar_clamp_angle = Heading::new(Deg::ZERO) - bar_clamp_in_dynamic.heading();

    let zero_tilt_heading = dynamic_frameset
        .collar_in_world
        .heading_in_dst()
        .turn(Deg::from_const(-90.0));
    let saddle_tilt = Heading::new(parts.dynamic_rail_pitch) - zero_tilt_heading;

    let config = build_configuration(parts, saddle_tilt, bar_clamp_angle);
    let base = place(&tree, &config, &Load::default()).expect("tree placement succeeds");
    let ground = place_on_ground::<StaticWorld>(&tree, &config, &Load::default())
        .expect("ground placement succeeds");
    let (links_in_base, frames_in_base) = base_placements_json(&tree, &base);
    let (links_in_ground, frames_in_ground) = ground_placements_json(&tree, &ground);
    let urdf = export_urdf(&tree, &parts.name).expect("valid URDF export");

    json!({
        "name": parts.name,
        "oracle_name": parts.oracle_name,
        "base_link": tree.base_name(),
        "urdf": urdf,
        "wheel_radii": {
            "rear": parts.rear_wheel_radius.value(),
            "front": parts.front_wheel_radius.value(),
        },
        "configuration": configuration_json(parts, saddle_tilt, bar_clamp_angle),
        "joint_limits": joint_limits_json(&tree),
        "links_in_base": links_in_base,
        "frames_in_base": frames_in_base,
        "links_in_ground": links_in_ground,
        "frames_in_ground": frames_in_ground,
        "rear_tire_contact": {
            "x": ground.rear_tire_contact.x().value(),
            "y": ground.rear_tire_contact.y().value(),
        },
        "front_tire_contact": {
            "x": ground.front_tire_contact.x().value(),
            "y": ground.front_tire_contact.y().value(),
        },
        "spindle_in_ground": null,
    })
}

fn export_eccentric_build(parts: &BuildParts) -> Value {
    let tree = assemble_tree(parts);
    let zero_config = build_configuration(parts, Deg::ZERO, Deg::ZERO);
    let zero_ground = place_on_ground::<DynamicWorld>(&tree, &zero_config, &Load::default())
        .expect("zero clamp placement succeeds");

    let cradle_in_world = zero_ground.link_in_world("seatpost").unwrap().apply_pose(
        seatpost_features(&parts.post.spec())
            .get(FeatureName::SeatpostCradle)
            .pose,
    );
    let zero_tilt_heading = cradle_in_world.heading().turn(Deg::from_const(-90.0));
    let saddle_tilt = Heading::new(parts.dynamic_rail_pitch) - zero_tilt_heading;

    let bar_clamp_in_world = zero_ground.link_in_world("stem").unwrap().apply_pose(
        stem_features(&parts.stem.spec())
            .get(FeatureName::BarClamp)
            .pose,
    );
    let bar_clamp_angle = Heading::new(Deg::ZERO) - bar_clamp_in_world.heading();

    let config = build_configuration(parts, saddle_tilt, bar_clamp_angle);
    let base = place(&tree, &config, &Load::default()).expect("tree placement succeeds");
    let ground = place_on_ground::<DynamicWorld>(&tree, &config, &Load::default())
        .expect("ground placement succeeds");
    let fit = fit_frame(&ground).expect("eccentric build has a crank spindle");
    let (links_in_base, frames_in_base) = base_placements_json(&tree, &base);
    let (links_in_ground, frames_in_ground) = ground_placements_json(&tree, &ground);
    let urdf = export_urdf(&tree, &parts.name).expect("valid URDF export");

    json!({
        "name": parts.name,
        "oracle_name": parts.oracle_name,
        "base_link": tree.base_name(),
        "urdf": urdf,
        "wheel_radii": {
            "rear": parts.rear_wheel_radius.value(),
            "front": parts.front_wheel_radius.value(),
        },
        "configuration": configuration_json(parts, saddle_tilt, bar_clamp_angle),
        "joint_limits": joint_limits_json(&tree),
        "links_in_base": links_in_base,
        "frames_in_base": frames_in_base,
        "links_in_ground": links_in_ground,
        "frames_in_ground": frames_in_ground,
        "rear_tire_contact": {
            "x": ground.rear_tire_contact.x().value(),
            "y": ground.rear_tire_contact.y().value(),
        },
        "front_tire_contact": {
            "x": ground.front_tire_contact.x().value(),
            "y": ground.front_tire_contact.y().value(),
        },
        "spindle_in_ground": {
            "x": fit.spindle().x().value(),
            "y": fit.spindle().y().value(),
        },
    })
}

fn main() {
    let ws = Path::new(env!("CARGO_MANIFEST_DIR")).join("../..");
    let catalog = Catalog::load_dir(&ws.join("data")).unwrap();
    let rider = RiderFit::load_file(&ws.join("data/rider_fit.toml")).unwrap();
    let session = rider.resolve_survey_session(&catalog).unwrap();
    let oracle: Value =
        serde_json::from_str(&std::fs::read_to_string(ws.join("tests/oracle.json")).unwrap())
            .unwrap();
    let defaults = &catalog.defaults;
    let mut trees = Vec::new();
    let mut first_parts: Option<BuildParts> = None;

    for ob in oracle["forward_builds"].as_array().unwrap() {
        let name = ob["name"].as_str().unwrap().to_owned();
        let frame = catalog
            .frame(
                ob["frame_id"].as_str().unwrap(),
                ob["size"].as_str().unwrap(),
            )
            .unwrap();
        let fork = catalog.fork(ob["fork_id"].as_str().unwrap()).unwrap();
        let post = catalog.seatpost(ob["post_id"].as_str().unwrap()).unwrap();
        let stem = Stem::new(
            defaults.stem_clamp_height,
            Mm::try_new(ob["stem_length_mm"].as_f64().unwrap()).unwrap(),
            Deg::try_new(ob["stem_angle_deg"].as_f64().unwrap()).unwrap(),
        )
        .unwrap();
        let parts = BuildParts {
            name: name.clone(),
            oracle_name: Some(name),
            frame,
            fork,
            post,
            stem,
            saddle: catalog.saddle,
            handlebar: session.handlebar,
            upper_stack: defaults.upper_stack,
            max_spacers: defaults.max_spacers,
            rear_wheel_radius: defaults.wheel_radius,
            front_wheel_radius: defaults.wheel_radius,
            bottom_bracket: BottomBracketSpec::concentric(),
            insertion: Mm::try_new(ob["insertion_mm"].as_f64().unwrap()).unwrap(),
            rail_offset: Mm::try_new(ob["rail_offset_mm"].as_f64().unwrap()).unwrap(),
            spacers: Mm::try_new(ob["spacers_mm"].as_f64().unwrap()).unwrap(),
            bb_rotation: None,
            dynamic_rail_pitch: defaults.dynamic_rail_pitch,
        };
        trees.push(export_oracle_build(&parts));
        if first_parts.is_none() {
            first_parts = Some(parts);
        }
    }

    let base_parts = first_parts.expect("oracle.json has at least one forward build");
    let eccentric_parts = BuildParts {
        name: "mixed_wheel_eccentric_bb".to_owned(),
        oracle_name: None,
        rear_wheel_radius: Mm::from_const(350.0),
        front_wheel_radius: Mm::from_const(372.0),
        bottom_bracket: BottomBracketSpec::eccentric(
            Mm::from_const(8.5),
            Deg::from_const(-30.0),
            Deg::from_const(120.0),
        )
        .unwrap(),
        bb_rotation: Some(Deg::from_const(45.0)),
        ..base_parts
    };
    trees.push(export_eccentric_build(&eccentric_parts));

    println!(
        "{}",
        serde_json::to_string_pretty(&json!({"trees": trees})).unwrap()
    );
}
