//! Prints full Rust `Tree<FeatureKind>` assemblies (with passive fork and
//! linkage-post joints when present) as URDF XML along with static and dynamic
//! configurations, joint limits, and Rust `place` / `place_on_ground` results so
//! `tools/urdf_oracle.py` can check the Rust tree itself through `yourdfpy`.

use std::collections::BTreeMap;
use std::path::Path;

use bikegeo_core::{
    BikeLoad, BottomBracketSpec, Configuration, Connection, Deg, FeatureAttachment, FeatureKind,
    FeatureName, Fork, Frame, GroundPlacement, Heading, JointMotion, JointValue, Load, LoadState,
    Mm, PartLink, Placement, Pose, Seatpost, Stem, UpperHeadsetSpec, WheelSpec,
    bottom_bracket_features, build_bike_tree, export_urdf, feature_frame_name, fit_frame,
    fork_crown_features, fork_features, fork_lowers_features, frame_features, handlebar_features,
    lower_cup_features, place, place_on_ground, saddle_features, seatpost_clamp_head_features,
    seatpost_cradle_features, seatpost_features, seatpost_shaft_features, stem_features,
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

struct AssembledBuild {
    tree: bikegeo_core::Tree<FeatureKind>,
    static_load: Load,
    dynamic_load: Load,
    static_passive: Vec<(&'static str, Mm)>,
    dynamic_passive: Vec<(&'static str, Mm)>,
    cradle_link: &'static str,
    oracle_landmarks: BTreeMap<&'static str, String>,
}

fn assemble_tree(parts: &BuildParts) -> AssembledBuild {
    use FeatureName as F;

    let cup = parts.frame.default_lower_cup();
    let upper_headset =
        UpperHeadsetSpec::new(parts.upper_stack, parts.max_spacers).expect("valid upper headset");
    let rear_wheel = WheelSpec::new(parts.rear_wheel_radius).expect("valid rear wheel");
    let front_wheel = WheelSpec::new(parts.front_wheel_radius).expect("valid front wheel");

    let mut links = vec![
        PartLink::new("frame", frame_features(&parts.frame.spec())).unwrap(),
        PartLink::new(
            "bottom_bracket",
            bottom_bracket_features(&parts.bottom_bracket),
        )
        .unwrap(),
        PartLink::new("lower_cup", lower_cup_features(&cup.spec())).unwrap(),
        PartLink::new("rear_wheel", wheel_features(&rear_wheel)).unwrap(),
        PartLink::new("front_wheel", wheel_features(&front_wheel)).unwrap(),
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

    let mut connections = vec![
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
            "rear_wheel",
            attach("frame", F::RearAxle),
            attach("rear_wheel", F::WheelHub),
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

    let mut static_passive = Vec::new();
    let mut dynamic_passive = Vec::new();

    let front_axle_link = if let Some(fork_sag) = parts.fork.spec().sag_distance() {
        links.push(
            PartLink::new(
                "fork_crown",
                fork_crown_features(&parts.fork.spec()).unwrap(),
            )
            .unwrap(),
        );
        links.push(
            PartLink::new(
                "fork_lowers",
                fork_lowers_features(&parts.fork.spec()).unwrap(),
            )
            .unwrap(),
        );
        connections.push(connect(
            "fork_on_crown_seat",
            attach("lower_cup", F::LowerCupCrownRaceSeat),
            attach("fork_crown", F::CrownRace),
        ));
        connections.push(connect(
            "fork_sag",
            attach("fork_crown", F::ForkStanchions),
            attach("fork_lowers", F::ForkLowers),
        ));
        connections.push(connect(
            "front_wheel",
            attach("fork_lowers", F::FrontAxle),
            attach("front_wheel", F::WheelHub),
        ));
        static_passive.push(("fork_sag", Mm::ZERO));
        dynamic_passive.push(("fork_sag", fork_sag));
        "fork_lowers"
    } else {
        links.push(PartLink::new("fork", fork_features(&parts.fork.spec())).unwrap());
        connections.push(connect(
            "fork_on_crown_seat",
            attach("lower_cup", F::LowerCupCrownRaceSeat),
            attach("fork", F::CrownRace),
        ));
        connections.push(connect(
            "front_wheel",
            attach("fork", F::FrontAxle),
            attach("front_wheel", F::WheelHub),
        ));
        "fork"
    };

    let cradle_link = if let Some(post_sag) = parts.post.spec().sag_distance() {
        links.push(
            PartLink::new(
                "seatpost_shaft",
                seatpost_shaft_features(&parts.post.spec()).unwrap(),
            )
            .unwrap(),
        );
        links.push(
            PartLink::new(
                "seatpost_cradle",
                seatpost_cradle_features(&parts.post.spec()).unwrap(),
            )
            .unwrap(),
        );
        connections.push(connect(
            "seat_insertion",
            attach("frame", F::Collar),
            attach("seatpost_shaft", F::SeatpostShaftBottom),
        ));
        connections.push(connect(
            "post_sag",
            attach("seatpost_shaft", F::SeatpostLinkageBase),
            attach("seatpost_cradle", F::SeatpostLinkageSlider),
        ));
        connections.push(connect(
            "saddle_tilt",
            attach("seatpost_cradle", F::SeatpostCradle),
            attach("clamp_head", F::SaddleClampHeadPivot),
        ));
        static_passive.push(("post_sag", Mm::ZERO));
        dynamic_passive.push(("post_sag", post_sag));
        "seatpost_cradle"
    } else {
        links.push(PartLink::new("seatpost", seatpost_features(&parts.post.spec())).unwrap());
        connections.push(connect(
            "seat_insertion",
            attach("frame", F::Collar),
            attach("seatpost", F::SeatpostShaftBottom),
        ));
        connections.push(connect(
            "saddle_tilt",
            attach("seatpost", F::SeatpostCradle),
            attach("clamp_head", F::SaddleClampHeadPivot),
        ));
        "seatpost"
    };

    let tree = build_bike_tree(links, connections).expect("valid bike tree");
    let static_load = Load::new(
        static_passive
            .iter()
            .map(|&(name, d)| (name.to_owned(), JointValue::Distance(d)))
            .collect(),
    )
    .expect("unique passive joints");
    let dynamic_load = Load::new(
        dynamic_passive
            .iter()
            .map(|&(name, d)| (name.to_owned(), JointValue::Distance(d)))
            .collect(),
    )
    .expect("unique passive joints");

    let landmark = |link: &str, feature: F| urdf_frame_link_name(link, feature_frame_name(feature));
    let mut oracle_landmarks = BTreeMap::new();
    oracle_landmarks.insert("rear_axle", landmark("frame", F::RearAxle));
    oracle_landmarks.insert("front_axle", landmark(front_axle_link, F::FrontAxle));
    oracle_landmarks.insert("seat_tube_top", landmark("frame", F::Collar));
    oracle_landmarks.insert("head_tube_top", landmark("frame", F::HeadTubeTop));
    oracle_landmarks.insert("head_tube_bottom", landmark("frame", F::HeadTubeBottom));
    oracle_landmarks.insert(
        "lower_cup_bottom",
        landmark("lower_cup", F::LowerCupCrownRaceSeat),
    );
    oracle_landmarks.insert("rail_pivot", landmark(cradle_link, F::SeatpostCradle));
    oracle_landmarks.insert("rail_center", landmark("saddle", F::SaddleRails));
    oracle_landmarks.insert("brp", landmark("saddle", F::Brp));
    oracle_landmarks.insert("sit_bones", landmark("saddle", F::SitBones));
    oracle_landmarks.insert("bar_clamp", landmark("stem", F::BarClamp));
    oracle_landmarks.insert("hand_grip", landmark("handlebar", F::HandGrip));

    AssembledBuild {
        tree,
        static_load,
        dynamic_load,
        static_passive,
        dynamic_passive,
        cradle_link,
        oracle_landmarks,
    }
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

fn configuration_json(
    parts: &BuildParts,
    saddle_tilt: Deg,
    bar_clamp: Deg,
    passive: &[(&'static str, Mm)],
) -> Value {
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
    for &(name, dist) in passive {
        map.insert(name, json!({"kind": "distance", "value": dist.value()}));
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

fn ground_placements_json(
    tree: &bikegeo_core::Tree<FeatureKind>,
    ground: &GroundPlacement,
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

fn export_case(
    parts: &BuildParts,
    assembled: &AssembledBuild,
    config: &Configuration,
    load_state: LoadState,
    saddle_tilt: Deg,
    bar_clamp: Deg,
) -> Value {
    let tree = &assembled.tree;
    let (load, bike_load, passive, load_label) = match load_state {
        LoadState::Static => (
            &assembled.static_load,
            BikeLoad::Static,
            &assembled.static_passive,
            "static",
        ),
        LoadState::Dynamic => (
            &assembled.dynamic_load,
            BikeLoad::Dynamic(assembled.dynamic_load.clone()),
            &assembled.dynamic_passive,
            "dynamic",
        ),
    };
    let base = place(tree, config, load).expect("tree placement succeeds");
    let ground = place_on_ground(tree, config, &bike_load).expect("ground placement succeeds");
    let (links_in_base, frames_in_base) = base_placements_json(tree, &base);
    let (links_in_ground, frames_in_ground) = ground_placements_json(tree, &ground);
    let spindle_in_ground = if load_state == LoadState::Dynamic {
        let fit = fit_frame(&ground).expect("tree has a crank spindle");
        json!({
            "x": fit.spindle().point().x().value(),
            "y": fit.spindle().point().y().value(),
        })
    } else {
        Value::Null
    };

    json!({
        "load_state": load_label,
        "configuration": configuration_json(parts, saddle_tilt, bar_clamp, passive),
        "links_in_base": links_in_base,
        "frames_in_base": frames_in_base,
        "links_in_ground": links_in_ground,
        "frames_in_ground": frames_in_ground,
        "rear_tire_contact": {
            "x": ground.rear_tire_contact().point().x().value(),
            "y": ground.rear_tire_contact().point().y().value(),
        },
        "front_tire_contact": {
            "x": ground.front_tire_contact().point().x().value(),
            "y": ground.front_tire_contact().point().y().value(),
        },
        "spindle_in_ground": spindle_in_ground,
    })
}

fn export_build(parts: &BuildParts) -> Value {
    let assembled = assemble_tree(parts);
    let tree = &assembled.tree;

    let zero_config = build_configuration(parts, Deg::ZERO, Deg::ZERO);
    let zero_ground = place_on_ground(
        tree,
        &zero_config,
        &BikeLoad::Dynamic(assembled.dynamic_load.clone()),
    )
    .expect("zero clamp placement succeeds");

    let cradle_pose = tree
        .link(assembled.cradle_link)
        .unwrap()
        .frame(feature_frame_name(FeatureName::SeatpostCradle))
        .unwrap()
        .pose();
    let cradle_in_world = zero_ground
        .link_in_world(assembled.cradle_link)
        .unwrap()
        .apply_pose(cradle_pose);
    let zero_tilt_heading = cradle_in_world.heading().turn(Deg::from_const(-90.0));
    let saddle_tilt = Heading::new(parts.dynamic_rail_pitch) - zero_tilt_heading;

    let bar_clamp_in_world = zero_ground.link_in_world("stem").unwrap().apply_pose(
        stem_features(&parts.stem.spec())
            .get(FeatureName::BarClamp)
            .pose,
    );
    let bar_clamp_angle = Heading::new(Deg::ZERO) - bar_clamp_in_world.heading();

    let config = build_configuration(parts, saddle_tilt, bar_clamp_angle);
    let urdf = export_urdf(tree, &parts.name).expect("valid URDF export");

    let cases = vec![
        export_case(
            parts,
            &assembled,
            &config,
            LoadState::Static,
            saddle_tilt,
            bar_clamp_angle,
        ),
        export_case(
            parts,
            &assembled,
            &config,
            LoadState::Dynamic,
            saddle_tilt,
            bar_clamp_angle,
        ),
    ];

    json!({
        "name": parts.name,
        "oracle_name": parts.oracle_name,
        "base_link": tree.base_name(),
        "urdf": urdf,
        "wheel_radii": {
            "rear": parts.rear_wheel_radius.value(),
            "front": parts.front_wheel_radius.value(),
        },
        "joint_limits": joint_limits_json(tree),
        "oracle_landmarks": assembled.oracle_landmarks,
        "cases": cases,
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
        trees.push(export_build(&parts));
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
    trees.push(export_build(&eccentric_parts));

    println!(
        "{}",
        serde_json::to_string_pretty(&json!({"trees": trees})).unwrap()
    );
}
