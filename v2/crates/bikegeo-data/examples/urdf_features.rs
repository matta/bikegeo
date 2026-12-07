//! Prints the part-local features of each `tests/oracle.json` forward build as JSON:
//! frame, fork, seatpost, saddle, stem, and bar features in their own local spaces,
//! never assembled placements. `tools/urdf_oracle.py` builds an independent URDF
//! kinematic tree from them, so the oracle checks assembly, not part geometry.
use bikegeo_core::bike::Frameset;
use bikegeo_core::geometry::Pose;
use bikegeo_core::parts::Stem;
use bikegeo_core::reach::FramesetReach;
use bikegeo_core::units::{Deg, LoadState, Mm};
use bikegeo_data::{Catalog, RiderFit};
use serde_json::{Value, json};
use std::path::Path;

fn pose<S>(p: Pose<S>) -> Value {
    json!({"x": p.origin().x().0, "y": p.origin().y().0, "h": p.heading().deg().0})
}

fn main() {
    let ws = Path::new(env!("CARGO_MANIFEST_DIR")).join("../..");
    let catalog = Catalog::load_dir(&ws.join("data")).unwrap();
    let rider = RiderFit::load_file(&ws.join("data/rider_fit.toml")).unwrap();
    let session = rider.resolve_survey_session(&catalog).unwrap();
    let oracle: Value =
        serde_json::from_str(&std::fs::read_to_string(ws.join("tests/oracle.json")).unwrap())
            .unwrap();
    let d = &catalog.defaults;
    let mut builds = vec![];
    for ob in oracle["forward_builds"].as_array().unwrap() {
        let frame = catalog
            .frame(
                ob["frame_id"].as_str().unwrap(),
                ob["size"].as_str().unwrap(),
            )
            .unwrap();
        let fork = catalog.fork(ob["fork_id"].as_str().unwrap()).unwrap();
        let post = catalog.seatpost(ob["post_id"].as_str().unwrap()).unwrap();
        let stem = Stem::new(
            d.stem_clamp_height,
            Mm(ob["stem_length_mm"].as_f64().unwrap()),
            Deg(ob["stem_angle_deg"].as_f64().unwrap()),
        )
        .unwrap();
        let cup = frame.default_lower_cup();
        let saddle = catalog.saddle;
        let cd = post.cradle_deflection();
        let ad = fork.axle_deflection();
        let fs = Frameset::mate(
            frame,
            cup,
            d.upper_stack,
            d.max_spacers,
            fork,
            d.wheel_radius,
        )
        .unwrap();
        // The core's own inverse solve for the session's dynamic BRP/grip, for the IK comparison.
        let reach = FramesetReach::new(
            fs,
            post,
            saddle,
            d.dynamic_rail_pitch,
            session.handlebar,
            &[stem],
            Mm(1.0),
            rider.grip_oval,
        )
        .unwrap();
        let (bp, gp) = (session.dynamic_brp, session.dynamic_grip);
        let solve = reach
            .brp()
            .solve_unclamped(bp)
            .map(|(i, r)| json!({"insertion": i.0, "rail_offset": r.0}));
        let best = reach.cockpit().best_setup(gp);
        builds.push(json!({
            "name": ob["name"],
            "settings": {"insertion": ob["insertion_mm"], "rail_offset": ob["rail_offset_mm"], "spacers": ob["spacers_mm"]},
            "dynamic_rail_pitch_deg": d.dynamic_rail_pitch.0,
            "wheel_radius": d.wheel_radius.0,
            "frame": {
                "rear_axle": {"x": frame.rear_axle().x().0, "y": frame.rear_axle().y().0},
                "collar": pose(frame.collar_mate().transform().pose_in_dst()),
                "steerer": pose(frame.steerer_mate().transform().pose_in_dst()),
                "lower_headset": pose(frame.lower_headset_mate().transform().pose_in_dst()),
                "insertion_range": [frame.allowed_insertion().0.0, frame.allowed_insertion().1.0],
            },
            "lower_cup_stack": cup.stack().0,
            "fork": {"axle_static": {"x": ad.origin(LoadState::Static).x().0, "y": ad.origin(LoadState::Static).y().0},
                     "axle_dynamic": {"x": ad.origin(LoadState::Dynamic).x().0, "y": ad.origin(LoadState::Dynamic).y().0}},
            "post": {"total_length": post.total_length().0,
                     "insertion_range": [post.insertion_limits().0.0, post.insertion_limits().1.0],
                     "cradle_static": {"x": cd.origin(LoadState::Static).x().0, "y": cd.origin(LoadState::Static).y().0},
                     "cradle_dynamic": {"x": cd.origin(LoadState::Dynamic).x().0, "y": cd.origin(LoadState::Dynamic).y().0},
                     "rail_clamp_length": post.rail_clamp_length().0},
            "saddle": {"brp": {"x": saddle.brp().x().0, "y": saddle.brp().y().0},
                       "sit_bones": {"x": saddle.sit_bones().x().0, "y": saddle.sit_bones().y().0},
                       "rail_limit": saddle.rail_offset_limit(post.rail_clamp_length()).unwrap().0},
            "upper_stack": d.upper_stack.0, "max_spacers": d.max_spacers.0,
            "stem_extension": pose(stem.extension_mate().transform().pose_in_dst()),
            "bar_grip": {"x": session.handlebar.grip_in_bar().x().0, "y": session.handlebar.grip_in_bar().y().0},
            "rust_ik": {"target_brp": {"x": bp.x().0, "y": bp.y().0}, "target_grip": {"x": gp.x().0, "y": gp.y().0},
                        "brp_solve": solve, "spacers_continuous_best": best.spacers.0, "grip_oval_r": best.grip_oval_r},
        }));
    }
    println!(
        "{}",
        serde_json::to_string_pretty(&json!({"builds": builds})).unwrap()
    );
}
