# /// script
# requires-python = ">=3.11"
# dependencies = ["yourdfpy", "scipy", "numpy"]
# ///
"""Independent forward-kinematics oracle for the v2 core, built on URDF.

Each `tests/oracle.json` forward build is expressed as a URDF kinematic tree made
only from part-local features (printed by the `urdf_features` example of
`bikegeo-data`). An off-the-shelf URDF library (yourdfpy) runs forward kinematics,
and every landmark, static and dynamic, is compared against v1's oracle. Because
neither the library nor v1 shares code with the core's assembly, agreement checks
the core's kinematic-tree model, not just its arithmetic.

Two steps live outside the tree, as the charter's section 6 expects:
- Ground leveling: both wheels on the ground is a closed loop, solved here as the
  value of a pitch joint at the base link.
- Dynamic clamp angles: rails at the target pitch and a level bar are goals in the
  dynamic configuration, solved once and then held fixed for both load cases.

Static vs. dynamic is only the values of the passive fork and post sag joints.

It also checks inverse kinematics: a generic optimizer over the library's forward
kinematics must reproduce the core's closed-form insertion and rail-offset solve.

Run from anywhere: `uv run v2/tools/urdf_oracle.py [--write-urdf DIR]`.
Exits non-zero if any check exceeds its tolerance.
"""

import argparse
import json
import math
import subprocess
import sys
import tempfile
from pathlib import Path

import numpy as np
import yourdfpy
from scipy.optimize import least_squares

V2 = Path(__file__).resolve().parent.parent
FK_TOLERANCE_MM = 1e-9
IK_TOLERANCE_MM = 1e-6

# Oracle landmark name -> URDF link whose origin is that landmark in the feature-built URDF.
LANDMARKS = {
    "rear_axle": "rear_axle",
    "front_axle": "axle",
    "seat_tube_top": "collar",
    "head_tube_top": "steerer",
    "head_tube_bottom": "lower_headset",
    "lower_cup_bottom": "fork",
    "shaft_top": "post_top",
    "rail_pivot": "cradle",
    "rail_center": "saddle",
    "brp": "brp",
    "sit_bones": "sit_bones",
    "bar_clamp": "stem",
    "hand_grip": "grip",
}

# Static oracle landmark name -> URDF frame link in an exported Rust Tree.
# `shaft_top` is not a feature on `Seatpost`, so it stays checked by the feature-built tree above.
TREE_LANDMARKS = {
    "rear_axle": "frame__rear_axle",
    "front_axle": "fork__front_axle",
    "seat_tube_top": "frame__collar",
    "head_tube_top": "frame__head_tube_top",
    "head_tube_bottom": "frame__head_tube_bottom",
    "lower_cup_bottom": "lower_cup__lower_cup_crown_race_seat",
    "rail_pivot": "seatpost__seatpost_cradle",
    "rail_center": "saddle__saddle_rails",
    "brp": "saddle__brp",
    "sit_bones": "saddle__sit_bones",
    "bar_clamp": "stem__bar_clamp",
    "hand_grip": "handlebar__hand_grip",
}
Z_AXIS = (0.0, 0.0, 1.0)


def origin(x=0.0, y=0.0, h=0.0):
    """Side-view pose (x, y in mm, heading in degrees) as a planar URDF origin."""
    return f'<origin xyz="{float(x)!r} {float(y)!r} 0" rpy="0 0 {math.radians(h)!r}"/>'


def fixed(parent, child, org):
    return f'<joint name="{child}_mount" type="fixed"><parent link="{parent}"/><child link="{child}"/>{org}</joint>'


def moving(kind, name, parent, child, axis, lower, upper):
    ax = " ".join(repr(float(c)) for c in axis)
    return (
        f'<joint name="{name}" type="{kind}"><parent link="{parent}"/><child link="{child}"/>{origin()}'
        f'<axis xyz="{ax}"/><limit lower="{float(lower)!r}" upper="{float(upper)!r}" effort="1" velocity="1"/></joint>'
    )


def build_urdf(f):
    """One build's kinematic tree. Returns the URDF text and the dynamic passive joint values."""
    fr, po, sa, fa = f["frame"], f["post"], f["saddle"], f["fork"]
    ins_lo = max(fr["insertion_range"][0], po["insertion_range"][0])
    ins_hi = min(fr["insertion_range"][1], po["insertion_range"][1])
    cs, cd = po["cradle_static"], po["cradle_dynamic"]
    sag = np.array([cd["x"] - cs["x"], cd["y"] - cs["y"]])
    sag_len = float(np.linalg.norm(sag))
    sag_dir = (*(sag / sag_len if sag_len else (1.0, 0.0)), 0.0)
    fork_sag = fa["axle_dynamic"]["x"] - fa["axle_static"]["x"]
    big = 1e6
    joints = [
        moving("revolute", "pitch", "world", "frame", Z_AXIS, -big, big),
        fixed("frame", "rear_axle", origin(fr["rear_axle"]["x"], fr["rear_axle"]["y"])),
        # Rear: collar -> post (insertion slides down the tube) -> cradle (passive sag)
        # -> clamp head (tilt) -> saddle (rail offset slides rearward).
        fixed("frame", "collar", origin(**fr["collar"])),
        moving("prismatic", "insertion", "collar", "post", (-1.0, 0.0, 0.0), ins_lo, ins_hi),
        fixed("post", "post_top", origin(po["total_length"])),
        fixed("post", "cradle_base", origin(cs["x"], cs["y"])),
        moving("prismatic", "post_sag", "cradle_base", "cradle", sag_dir, 0.0, sag_len),
        moving("revolute", "saddle_tilt", "cradle", "clamp", Z_AXIS, -big, big),
        moving("prismatic", "rail_offset", "clamp", "saddle", (-1.0, 0.0, 0.0), -sa["rail_limit"], sa["rail_limit"]),
        fixed("saddle", "brp", origin(sa["brp"]["x"], sa["brp"]["y"])),
        fixed("saddle", "sit_bones", origin(sa["sit_bones"]["x"], sa["sit_bones"]["y"])),
        # Front: steerer -> upper stack -> spacers (slide up) -> stem -> bar (rotation) -> grip.
        fixed("frame", "steerer", origin(**fr["steerer"])),
        fixed("steerer", "spacer_base", origin(f["upper_stack"])),
        moving("prismatic", "spacers", "spacer_base", "stem_mount", (1.0, 0.0, 0.0), 0.0, f["max_spacers"]),
        fixed("stem_mount", "stem", origin(**f["stem_extension"])),
        moving("revolute", "bar_roll", "stem", "bar", Z_AXIS, -big, big),
        fixed("bar", "grip", origin(f["bar_grip"]["x"], f["bar_grip"]["y"])),
        # Fork: lower headset -> cup stack -> axle (passive sag shortens axle-to-crown).
        fixed("frame", "lower_headset", origin(**fr["lower_headset"])),
        fixed("lower_headset", "fork", origin(f["lower_cup_stack"])),
        fixed("fork", "axle_base", origin(fa["axle_static"]["x"], fa["axle_static"]["y"])),
        moving("prismatic", "fork_sag", "axle_base", "axle", (1.0, 0.0, 0.0), min(fork_sag, 0.0), 0.0),
    ]
    links = {"world"} | {j.split('<child link="')[1].split('"')[0] for j in joints}
    xml = "\n".join(['<robot name="bike">', *(f'<link name="{n}"/>' for n in sorted(links)), *joints, "</robot>"])
    return xml, {"post_sag": sag_len, "fork_sag": fork_sag}


def heading_deg(T):
    return math.degrees(math.atan2(T[1, 0], T[0, 0]))


class Bike:
    def __init__(self, features, urdf_dir):
        self.f = features
        xml, self.dynamic_passive = build_urdf(features)
        path = Path(urdf_dir) / f"{features['name']}.urdf"
        path.write_text(xml)
        self.robot = yourdfpy.URDF.load(str(path), build_scene_graph=True, load_meshes=False)

    def transform(self, cfg, link):
        self.robot.update_cfg(cfg)
        return self.robot.get_transform(frame_to=link, frame_from="world")

    def point(self, cfg, link):
        T = self.transform(cfg, link)
        return np.array([T[0, 3], T[1, 3]])

    def configure(self, load, settings, tilt_deg=0.0, bar_deg=0.0):
        passive = self.dynamic_passive if load == "dynamic" else {"post_sag": 0.0, "fork_sag": 0.0}
        cfg = {
            "pitch": 0.0,
            "insertion": settings["insertion"],
            "rail_offset": settings["rail_offset"],
            "spacers": settings["spacers"],
            "saddle_tilt": math.radians(tilt_deg),
            "bar_roll": math.radians(bar_deg),
            **passive,
        }
        # Ground leveling, the closed loop outside the tree: equal wheels put both
        # axles at the same height, so level the axle line about the BB.
        d = self.point(cfg, "axle") - self.point(cfg, "rear_axle")
        cfg["pitch"] = -math.atan2(d[1], d[0])
        return cfg

    def solve_clamps(self, settings):
        """Clamp angles are dynamic goals: solve them in the dynamic placement, then bolt them."""
        cfg = self.configure("dynamic", settings)
        tilt = self.f["dynamic_rail_pitch_deg"] - heading_deg(self.transform(cfg, "cradle"))
        bar = 0.0 - heading_deg(self.transform(cfg, "stem"))
        return tilt, bar


def export_features():
    out = subprocess.run(
        ["cargo", "run", "-q", "-p", "bikegeo-data", "--example", "urdf_features"],
        cwd=V2, check=True, capture_output=True, text=True,
    )
    return json.loads(out.stdout)["builds"]


def export_trees():
    out = subprocess.run(
        ["cargo", "run", "-q", "-p", "bikegeo-data", "--example", "urdf_trees"],
        cwd=V2, check=True, capture_output=True, text=True,
    )
    return json.loads(out.stdout)["trees"]


def wrap_deg_diff(actual_deg, want_deg):
    return abs(((actual_deg - want_deg + 180.0) % 360.0) - 180.0)


def check_exported_tree(tree_data, urdf_dir, oracle):
    path = Path(urdf_dir) / f"{tree_data['name']}_tree.urdf"
    path.write_text(tree_data["urdf"])
    robot = yourdfpy.URDF.load(str(path), build_scene_graph=True, load_meshes=False)

    errs = []
    for joint_name, spec in tree_data["joint_limits"].items():
        urdf_joint = robot.joint_map[joint_name]
        if urdf_joint.type != spec["kind"]:
            raise AssertionError(
                f"{tree_data['name']} joint {joint_name}: URDF type {urdf_joint.type} != {spec['kind']}"
            )
        if spec["kind"] == "prismatic":
            if urdf_joint.limit is None:
                raise AssertionError(f"{tree_data['name']} prismatic joint {joint_name} missing limit")
            errs.append(abs(urdf_joint.limit.lower - spec["min"]))
            errs.append(abs(urdf_joint.limit.upper - spec["max"]))
        elif spec["kind"] == "revolute":
            if urdf_joint.limit is None:
                raise AssertionError(f"{tree_data['name']} revolute joint {joint_name} missing limit")
            errs.append(abs(urdf_joint.limit.lower - math.radians(spec["min"])))
            errs.append(abs(urdf_joint.limit.upper - math.radians(spec["max"])))
        else:
            if urdf_joint.limit is not None:
                raise AssertionError(f"{tree_data['name']} {spec['kind']} joint {joint_name} has unexpected limit")

    cfg = {
        name: (math.radians(entry["value"]) if entry["kind"] == "angle" else entry["value"])
        for name, entry in tree_data["configuration"].items()
    }
    robot.update_cfg(cfg)

    base_link = tree_data["base_link"]
    base_transforms = {}
    for mapping in (tree_data["links_in_base"], tree_data["frames_in_base"]):
        for name, want in mapping.items():
            T = robot.get_transform(frame_to=name, frame_from=base_link)
            base_transforms[name] = T
            errs.append(float(np.hypot(T[0, 3] - want["x"], T[1, 3] - want["y"])))
            errs.append(wrap_deg_diff(heading_deg(T), want["h"]))

    rear_hub = base_transforms["rear_wheel"][:2, 3]
    front_hub = base_transforms["front_wheel"][:2, 3]
    d = front_hub - rear_hub
    dist = float(np.linalg.norm(d))
    rise = tree_data["wheel_radii"]["front"] - tree_data["wheel_radii"]["rear"]
    pitch_rad = math.asin(rise / dist) - math.atan2(d[1], d[0])
    pitch_deg = math.degrees(pitch_rad)
    c, s = math.cos(pitch_rad), math.sin(pitch_rad)
    rot = np.array([[c, -s], [s, c]])

    ground_positions = {}
    for mapping in (tree_data["links_in_ground"], tree_data["frames_in_ground"]):
        for name, want in mapping.items():
            T = base_transforms[name]
            pos = rot @ T[:2, 3]
            ground_positions[name] = pos
            errs.append(float(np.hypot(pos[0] - want["x"], pos[1] - want["y"])))
            errs.append(wrap_deg_diff(heading_deg(T) + pitch_deg, want["h"]))

    rear_contact = rot @ rear_hub - np.array([0.0, tree_data["wheel_radii"]["rear"]])
    front_contact = rot @ front_hub - np.array([0.0, tree_data["wheel_radii"]["front"]])
    for got_pt, want_pt in (
        (rear_contact, tree_data["rear_tire_contact"]),
        (front_contact, tree_data["front_tire_contact"]),
    ):
        errs.append(float(np.hypot(got_pt[0] - want_pt["x"], got_pt[1] - want_pt["y"])))

    if tree_data["spindle_in_ground"] is not None:
        spindle = ground_positions["bottom_bracket__bb_spindle"]
        want_spindle = tree_data["spindle_in_ground"]
        errs.append(float(np.hypot(spindle[0] - want_spindle["x"], spindle[1] - want_spindle["y"])))

    if tree_data["oracle_name"] is not None:
        ob = oracle[tree_data["oracle_name"]]["static"]
        errs.append(wrap_deg_diff(pitch_deg, ob["pitch_deg"]))
        for oracle_key, frame_link in TREE_LANDMARKS.items():
            pos = ground_positions[frame_link]
            want = ob[oracle_key]
            errs.append(float(np.hypot(pos[0] - want["x"], pos[1] - want["y"])))

    worst = max(errs)
    ok = worst <= FK_TOLERANCE_MM
    print(f"{'ok  ' if ok else 'FAIL'} TREE {tree_data['name']:26s} worst {worst:.2e} over {len(errs)} checks")
    return ok


def main():
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--write-urdf", metavar="DIR", help="keep the generated URDF files in DIR")
    args = parser.parse_args()

    oracle = {b["name"]: b for b in json.loads((V2 / "tests/oracle.json").read_text())["forward_builds"]}
    features = export_features()
    trees = export_trees()
    failures = 0
    with tempfile.TemporaryDirectory() as tmp:
        urdf_dir = Path(args.write_urdf) if args.write_urdf else Path(tmp)
        urdf_dir.mkdir(parents=True, exist_ok=True)
        for f in features:
            ob, s = oracle[f["name"]], f["settings"]
            bike = Bike(f, urdf_dir)
            tilt, bar = bike.solve_clamps(s)
            for load in ("static", "dynamic"):
                cfg = bike.configure(load, s, tilt, bar)
                errs = [abs(math.degrees(cfg["pitch"]) - ob[load]["pitch_deg"])]
                for name, link in LANDMARKS.items():
                    want = np.array([ob[load][name]["x"], ob[load][name]["y"]])
                    errs.append(float(np.linalg.norm(bike.point(cfg, link) - want)))
                worst = max(errs)
                ok = worst <= FK_TOLERANCE_MM
                failures += not ok
                print(f"{'ok  ' if ok else 'FAIL'} FK {f['name']:28s} {load:8s} worst {worst:.2e} over {len(errs)} checks")

            # Inverse kinematics: a generic optimizer over the library's FK must match
            # the core's closed-form solve for the session's dynamic BRP.
            rik = f["rust_ik"]
            target = np.array([rik["target_brp"]["x"], rik["target_brp"]["y"]])

            def residual(v):
                cfg = bike.configure("dynamic", {**s, "insertion": v[0], "rail_offset": v[1]}, tilt, bar)
                return bike.point(cfg, "brp") - target

            sol = least_squares(residual, [s["insertion"], s["rail_offset"]], xtol=1e-14, ftol=1e-14, gtol=1e-14)
            want = np.array([rik["brp_solve"]["insertion"], rik["brp_solve"]["rail_offset"]])
            diff = float(np.max(np.abs(sol.x - want)))
            ok = diff <= IK_TOLERANCE_MM
            failures += not ok
            print(f"{'ok  ' if ok else 'FAIL'} IK {f['name']:28s} insertion {sol.x[0]:.6f} rail {sol.x[1]:.6f} diff {diff:.2e}")

        for t in trees:
            if not check_exported_tree(t, urdf_dir, oracle):
                failures += 1
    return 1 if failures else 0


if __name__ == "__main__":
    sys.exit(main())
