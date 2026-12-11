//! Prints full Rust `Tree<FeatureKind>` assemblies (with passive fork and
//! linkage-post joints when present) as URDF XML along with static and dynamic
//! configurations, joint limits, Rust `place` / `place_on_ground` results, and
//! tree-derived IK targets so `tools/urdf_oracle.py` can check both FK and IK
//! directly through `yourdfpy` and `scipy.optimize.least_squares`. Also exports
//! `frame_features` for every `(frame_id, size)` in `frames.toml` so
//! `tools/layer1_sketch_oracle.py` can verify all frame sizes.

use std::collections::BTreeMap;
use std::path::Path;

use bike::{
    BikeLoad, BikeParts, BottomBracketSpec, BrpParallelogram, Configuration, Deg, FeatureKind,
    FeatureName, Fork, Frame, GroundPlacement, Heading, JointMotion, JointValue, Load, LoadState,
    LowerCup, Mm, Placement, Pose, SagPct, Seatpost, Stem, UpperHeadsetSpec, WheelSpec,
    assemble_bike, export_urdf, feature_frame_name, fit_frame, frame_features, place,
    place_on_ground, stem_features, urdf_frame_link_name,
};
use data::load_data_dir;
use serde_json::{Value, json};

fn pose_json<S>(pose: Pose<S>) -> Value {
    json!({
        "x": pose.origin().x().value(),
        "y": pose.origin().y().value(),
        "h": pose.heading().deg().value(),
    })
}

fn legacy_oracle_fork(legacy_id: &str) -> (&str, Option<SagPct>) {
    match legacy_id {
        "sid_d1_110_sag15" => ("rockshox-sid-d1-110", Some(SagPct::new(15.0).unwrap())),
        "sid_d1_110_sag20" => ("rockshox-sid-d1-110", Some(SagPct::new(20.0).unwrap())),
        "sid_d1_100_sag15" => ("rockshox-sid-d1-100", Some(SagPct::new(15.0).unwrap())),
        other => (other, None),
    }
}

struct BuildParts {
    name: String,
    oracle_name: Option<String>,
    frame: Frame,
    lower_cup: LowerCup,
    fork: Fork,
    fork_sag: Option<SagPct>,
    post: Seatpost,
    stem: Stem,
    saddle: bike::Saddle,
    handlebar: bike::Handlebar,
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

struct AssembledTreeInfo {
    tree: bike::Tree<FeatureKind>,
    static_load: Load,
    dynamic_load: Load,
    static_passive: Vec<(&'static str, Mm)>,
    dynamic_passive: Vec<(&'static str, Mm)>,
    cradle_link: &'static str,
    oracle_landmarks: BTreeMap<&'static str, String>,
}

fn assemble_tree_info(parts: &BuildParts) -> AssembledTreeInfo {
    use FeatureName as F;

    let cup = parts.lower_cup;
    let upper_headset = UpperHeadsetSpec::new(parts.upper_stack).expect("valid upper headset");
    let rear_wheel = WheelSpec::new(parts.rear_wheel_radius).expect("valid rear wheel");
    let front_wheel = WheelSpec::new(parts.front_wheel_radius).expect("valid front wheel");

    let assembled = assemble_bike(
        &BikeParts {
            frame: parts.frame.spec(),
            bottom_bracket: parts.bottom_bracket,
            lower_cup: cup.spec(),
            upper_headset,
            fork: parts.fork.spec(),
            rear_wheel,
            front_wheel,
            seatpost: parts.post.spec(),
            saddle: parts.saddle.spec(),
            stem: parts.stem.spec(),
            handlebar: parts.handlebar.spec(),
        },
        parts.fork_sag,
        parts.max_spacers,
    )
    .expect("valid bike tree");

    let mut static_passive = Vec::new();
    let mut dynamic_passive = Vec::new();
    let front_axle_link = if let Some(fork_sag) = parts
        .fork
        .spec()
        .sag_distance(parts.fork_sag)
        .expect("valid fork sag")
    {
        static_passive.push(("fork_sag", Mm::ZERO));
        dynamic_passive.push(("fork_sag", fork_sag));
        "fork_lowers"
    } else {
        "fork"
    };
    let cradle_link = if let Some(post_sag) = parts.post.spec().sag_distance() {
        static_passive.push(("post_sag", Mm::ZERO));
        dynamic_passive.push(("post_sag", post_sag));
        "seatpost_cradle"
    } else {
        "seatpost"
    };

    let static_load = Load::new(
        static_passive
            .iter()
            .map(|&(name, d)| (name.to_owned(), JointValue::Distance(d)))
            .collect(),
    )
    .expect("unique passive joints");
    let BikeLoad::Dynamic(dynamic_load) = assembled.dynamic_load else {
        unreachable!("assemble_bike returns BikeLoad::Dynamic");
    };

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

    AssembledTreeInfo {
        tree: assembled.tree,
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

fn joint_limits_json(tree: &bike::Tree<FeatureKind>) -> Value {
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

fn base_placements_json(tree: &bike::Tree<FeatureKind>, placement: &Placement) -> (Value, Value) {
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
    tree: &bike::Tree<FeatureKind>,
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
    assembled: &AssembledTreeInfo,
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

fn export_build(
    parts: &BuildParts,
    session_brp_offset: Option<bike::Vector<bike::World>>,
) -> Value {
    let assembled = assemble_tree_info(parts);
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

    let rust_ik = session_brp_offset.map(|brp_offset| {
        let bike_load = BikeLoad::Dynamic(assembled.dynamic_load.clone());
        let para = BrpParallelogram::from_tree(
            tree,
            &bike_load,
            parts.dynamic_rail_pitch,
            parts.bb_rotation,
        )
        .expect("valid BRP parallelogram");
        let (ins, rail) = para
            .solve_unclamped(brp_offset)
            .expect("non-parallel seat and rail axes");
        json!({
            "target_brp": {
                "x": brp_offset.dx().value(),
                "y": brp_offset.dy().value(),
            },
            "brp_solve": {
                "insertion": ins.value(),
                "rail_offset": rail.value(),
            },
            "initial_guess": {
                "insertion": parts.insertion.value(),
                "rail_offset": parts.rail_offset.value(),
            },
        })
    });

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
        "rust_ik": rust_ik,
    })
}

fn export_all_frame_features(catalog: &data::Catalog) -> Value {
    let mut by_frame = BTreeMap::new();
    for frame in catalog.frames() {
        let mut by_size = BTreeMap::new();
        for size in frame.sizes() {
            let feats = frame_features(&size.spec());
            by_size.insert(
                size.label.clone(),
                json!({
                    "rear_axle": pose_json(feats.get(FeatureName::RearAxle).pose),
                    "collar": pose_json(feats.get(FeatureName::Collar).pose),
                    "steerer": pose_json(feats.get(FeatureName::HeadTubeTop).pose),
                    "lower_headset": pose_json(feats.get(FeatureName::HeadTubeBottom).pose),
                }),
            );
        }
        by_frame.insert(frame.id.clone(), by_size);
    }
    json!(by_frame)
}

fn main() {
    let ws = Path::new(env!("CARGO_MANIFEST_DIR")).join("../..");
    let (catalog, surveys) = load_data_dir(&ws.join("data")).unwrap();
    let session = surveys.survey("fenrir-2026-11-30").unwrap();
    let session_brp_offset = session
        .fit_frame
        .offset_to(session.dynamic_brp)
        .unwrap()
        .vector();
    let oracle: Value =
        serde_json::from_str(&std::fs::read_to_string(ws.join("tests/oracle.json")).unwrap())
            .unwrap();

    let lower_cup = catalog.lower_cup("generic-ec44-12").unwrap().lower_cup;
    let upper_stack = catalog
        .upper_headset("generic-upper-6")
        .unwrap()
        .spec()
        .stack();
    let wheel_radius = catalog.wheel("generic-29-372").unwrap().spec().radius();
    let saddle = catalog.saddle("sqlab_610").unwrap().saddle;
    let handlebar = catalog.handlebar("persuader").unwrap().handlebar;
    let dynamic_rail_pitch = saddle.spec().rail_pitch_for_top_pitch(Deg::ZERO).unwrap();
    let stem_clamp_height = Mm::from_const(40.0);
    let max_spacers = Mm::from_const(30.0);

    let mut trees = Vec::new();
    let mut first_parts: Option<BuildParts> = None;

    for ob in oracle["forward_builds"].as_array().unwrap() {
        let name = ob["name"].as_str().unwrap().to_owned();
        let (_, frame_size) = catalog
            .frame_size(
                ob["frame_id"].as_str().unwrap(),
                ob["size"].as_str().unwrap(),
            )
            .unwrap();
        let (fork_id, fork_sag) = legacy_oracle_fork(ob["fork_id"].as_str().unwrap());
        let fork = catalog.fork(fork_id).unwrap().fork;
        let post = catalog
            .seatpost(ob["post_id"].as_str().unwrap())
            .unwrap()
            .seatpost;
        let stem = Stem::new(
            stem_clamp_height,
            Mm::try_new(ob["stem_length_mm"].as_f64().unwrap()).unwrap(),
            Deg::try_new(ob["stem_angle_deg"].as_f64().unwrap()).unwrap(),
        )
        .unwrap();
        let parts = BuildParts {
            name: name.clone(),
            oracle_name: Some(name),
            frame: frame_size.frame,
            lower_cup,
            fork,
            fork_sag,
            post,
            stem,
            saddle,
            handlebar,
            upper_stack,
            max_spacers,
            rear_wheel_radius: wheel_radius,
            front_wheel_radius: wheel_radius,
            bottom_bracket: BottomBracketSpec::concentric(),
            insertion: Mm::try_new(ob["insertion_mm"].as_f64().unwrap()).unwrap(),
            // v1 measured rail_offset positive-rearward; v2 measures it positive-forward along +X.
            rail_offset: Mm::try_new(-ob["rail_offset_mm"].as_f64().unwrap()).unwrap(),
            spacers: Mm::try_new(ob["spacers_mm"].as_f64().unwrap()).unwrap(),
            bb_rotation: None,
            dynamic_rail_pitch,
        };
        trees.push(export_build(&parts, Some(session_brp_offset)));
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
    trees.push(export_build(&eccentric_parts, Some(session_brp_offset)));

    println!(
        "{}",
        serde_json::to_string_pretty(&json!({
            "trees": trees,
            "frame_features": export_all_frame_features(&catalog),
        }))
        .unwrap()
    );
}
