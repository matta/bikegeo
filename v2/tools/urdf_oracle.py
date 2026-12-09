# /// script
# requires-python = ">=3.11"
# dependencies = ["yourdfpy", "scipy", "numpy"]
# ///
"""Independent forward- and inverse-kinematics oracle for the v2 core, built on URDF.

Each build is exported directly from Rust's validated `Tree<FeatureKind>` to URDF
(`bikegeo-data --example urdf_trees`). An off-the-shelf URDF library (yourdfpy) runs
forward kinematics, and every landmark, static and dynamic, is compared against Rust
and v1's `tests/oracle.json`.

Two steps live outside the tree, as the charter's section 6 expects:
- Ground leveling: both wheels on the ground is a closed loop, solved here as the
  pitch rotation that levels both wheel hubs in world coordinates.
- Dynamic clamp angles: rails at the target pitch and a level bar are goals in the
  dynamic configuration, solved once and then held fixed for both load cases.

Static vs. dynamic is only the values of the passive fork and post sag joints.

It also checks inverse kinematics directly on the exported URDF trees: SciPy's
generic `least_squares` solver over `yourdfpy` forward kinematics + ground leveling
must reproduce Rust's tree-derived `BrpParallelogram` insertion and rail-offset solve
for every oracle build.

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

EXPECTED_TREE_ORACLE_LANDMARKS = {
    "rear_axle",
    "front_axle",
    "seat_tube_top",
    "head_tube_top",
    "head_tube_bottom",
    "lower_cup_bottom",
    "rail_pivot",
    "rail_center",
    "brp",
    "sit_bones",
    "bar_clamp",
    "hand_grip",
}
EXPECTED_EXTRA_TREES = {"mixed_wheel_eccentric_bb"}


def heading_deg(T):
    return math.degrees(math.atan2(T[1, 0], T[0, 0]))


def export_trees():
    out = subprocess.run(
        ["cargo", "run", "-q", "-p", "bikegeo-data", "--example", "urdf_trees"],
        cwd=V2, check=True, capture_output=True, text=True,
    )
    return json.loads(out.stdout)["trees"]


def wrap_deg_diff(actual_deg, want_deg):
    return abs(((actual_deg - want_deg + 180.0) % 360.0) - 180.0)


def ground_rotation(robot, base_link, rear_radius, front_radius):
    rear_hub = robot.get_transform(frame_to="rear_wheel", frame_from=base_link)[:2, 3]
    front_hub = robot.get_transform(frame_to="front_wheel", frame_from=base_link)[:2, 3]
    d = front_hub - rear_hub
    dist = float(np.linalg.norm(d))
    rise = front_radius - rear_radius
    pitch_rad = math.asin(rise / dist) - math.atan2(d[1], d[0])
    c, s = math.cos(pitch_rad), math.sin(pitch_rad)
    return pitch_rad, np.array([[c, -s], [s, c]]), rear_hub, front_hub


def check_exported_tree(tree_data, urdf_dir, oracle):
    path = Path(urdf_dir) / f"{tree_data['name']}_tree.urdf"
    path.write_text(tree_data["urdf"])
    robot = yourdfpy.URDF.load(str(path), build_scene_graph=True, load_meshes=False)

    non_synthetic_joints = {
        name
        for name in robot.joint_map
        if not name.endswith("__frame") and not name.endswith("__child_offset")
    }
    if not non_synthetic_joints or non_synthetic_joints != set(tree_data["joint_limits"].keys()):
        raise AssertionError(
            f"{tree_data['name']} non-synthetic URDF joints {sorted(non_synthetic_joints)} "
            f"!= joint_limits {sorted(tree_data['joint_limits'])}"
        )

    limit_errs = []
    for joint_name, spec in tree_data["joint_limits"].items():
        urdf_joint = robot.joint_map[joint_name]
        if urdf_joint.type != spec["kind"]:
            raise AssertionError(
                f"{tree_data['name']} joint {joint_name}: URDF type {urdf_joint.type} != {spec['kind']}"
            )
        if spec["kind"] == "prismatic":
            if urdf_joint.limit is None:
                raise AssertionError(f"{tree_data['name']} prismatic joint {joint_name} missing limit")
            limit_errs.append(abs(urdf_joint.limit.lower - spec["min"]))
            limit_errs.append(abs(urdf_joint.limit.upper - spec["max"]))
        elif spec["kind"] == "revolute":
            if urdf_joint.limit is None:
                raise AssertionError(f"{tree_data['name']} revolute joint {joint_name} missing limit")
            limit_errs.append(abs(urdf_joint.limit.lower - math.radians(spec["min"])))
            limit_errs.append(abs(urdf_joint.limit.upper - math.radians(spec["max"])))
        else:
            if urdf_joint.limit is not None:
                raise AssertionError(f"{tree_data['name']} {spec['kind']} joint {joint_name} has unexpected limit")

    worst_limit_err = max(limit_errs, default=0.0)
    if worst_limit_err > FK_TOLERANCE_MM:
        raise AssertionError(
            f"{tree_data['name']} joint limit mismatch worst {worst_limit_err:.2e} > {FK_TOLERANCE_MM}"
        )

    if len(tree_data["cases"]) != 2 or {c["load_state"] for c in tree_data["cases"]} != {"static", "dynamic"}:
        raise AssertionError(
            f"{tree_data['name']} cases {[c['load_state'] for c in tree_data['cases']]} != ['static', 'dynamic']"
        )

    expected_urdf_links = {name for name in robot.link_map if not name.endswith("__mount")}
    all_ok = True
    base_link = tree_data["base_link"]
    rear_r = tree_data["wheel_radii"]["rear"]
    front_r = tree_data["wheel_radii"]["front"]
    dynamic_cfg = None

    for case in tree_data["cases"]:
        if (set(case["links_in_base"]) | set(case["frames_in_base"])) != expected_urdf_links:
            raise AssertionError(
                f"{tree_data['name']} {case['load_state']} base links+frames mismatch URDF links"
            )
        if set(case["links_in_ground"]) != set(case["links_in_base"]):
            raise AssertionError(
                f"{tree_data['name']} {case['load_state']} ground links mismatch base links"
            )
        if set(case["frames_in_ground"]) != set(case["frames_in_base"]):
            raise AssertionError(
                f"{tree_data['name']} {case['load_state']} ground frames mismatch base frames"
            )

        errs = list(limit_errs)
        cfg = {
            name: (math.radians(entry["value"]) if entry["kind"] == "angle" else entry["value"])
            for name, entry in case["configuration"].items()
        }
        if case["load_state"] == "dynamic":
            dynamic_cfg = cfg
        robot.update_cfg(cfg)

        base_transforms = {}
        for mapping in (case["links_in_base"], case["frames_in_base"]):
            for name, want in mapping.items():
                T = robot.get_transform(frame_to=name, frame_from=base_link)
                base_transforms[name] = T
                errs.append(float(np.hypot(T[0, 3] - want["x"], T[1, 3] - want["y"])))
                errs.append(wrap_deg_diff(heading_deg(T), want["h"]))

        pitch_rad, rot, rear_hub, front_hub = ground_rotation(robot, base_link, rear_r, front_r)
        pitch_deg = math.degrees(pitch_rad)

        ground_positions = {}
        for mapping in (case["links_in_ground"], case["frames_in_ground"]):
            for name, want in mapping.items():
                T = base_transforms[name]
                pos = rot @ T[:2, 3]
                ground_positions[name] = pos
                errs.append(float(np.hypot(pos[0] - want["x"], pos[1] - want["y"])))
                errs.append(wrap_deg_diff(heading_deg(T) + pitch_deg, want["h"]))

        rear_contact = rot @ rear_hub - np.array([0.0, rear_r])
        front_contact = rot @ front_hub - np.array([0.0, front_r])
        for got_pt, want_pt in (
            (rear_contact, case["rear_tire_contact"]),
            (front_contact, case["front_tire_contact"]),
        ):
            errs.append(float(np.hypot(got_pt[0] - want_pt["x"], got_pt[1] - want_pt["y"])))

        if case["load_state"] == "dynamic":
            if case["spindle_in_ground"] is None:
                raise AssertionError(f"{tree_data['name']} dynamic case missing spindle_in_ground")
            spindle = ground_positions["bottom_bracket__bb_spindle"]
            want_spindle = case["spindle_in_ground"]
            errs.append(float(np.hypot(spindle[0] - want_spindle["x"], spindle[1] - want_spindle["y"])))
        elif case["spindle_in_ground"] is not None:
            raise AssertionError(
                f"{tree_data['name']} {case['load_state']} case had unexpected spindle_in_ground"
            )

        if tree_data["oracle_name"] is not None:
            if set(tree_data["oracle_landmarks"].keys()) != EXPECTED_TREE_ORACLE_LANDMARKS:
                raise AssertionError(
                    f"{tree_data['name']} oracle landmarks {sorted(tree_data['oracle_landmarks'])} "
                    f"!= {sorted(EXPECTED_TREE_ORACLE_LANDMARKS)}"
                )
            ob = oracle[tree_data["oracle_name"]][case["load_state"]]
            errs.append(wrap_deg_diff(pitch_deg, ob["pitch_deg"]))
            for oracle_key, frame_link in tree_data["oracle_landmarks"].items():
                pos = ground_positions[frame_link]
                want = ob[oracle_key]
                errs.append(float(np.hypot(pos[0] - want["x"], pos[1] - want["y"])))

        worst = max(errs)
        ok = worst <= FK_TOLERANCE_MM
        all_ok = all_ok and ok
        print(
            f"{'ok  ' if ok else 'FAIL'} TREE {tree_data['name']:26s} {case['load_state']:7s} "
            f"worst {worst:.2e} over {len(errs)} checks"
        )

    rik = tree_data["rust_ik"]
    if rik is None:
        raise AssertionError(f"{tree_data['name']} missing rust_ik")
    target = np.array([rik["target_brp"]["x"], rik["target_brp"]["y"]])
    brp_link = tree_data["oracle_landmarks"]["brp"]

    def residual(v):
        robot.update_cfg({**dynamic_cfg, "seat_insertion": v[0], "rail_offset": v[1]})
        _, rot, _, _ = ground_rotation(robot, base_link, rear_r, front_r)
        spindle = rot @ robot.get_transform(
            frame_to="bottom_bracket__bb_spindle", frame_from=base_link
        )[:2, 3]
        brp_world = rot @ robot.get_transform(frame_to=brp_link, frame_from=base_link)[:2, 3]
        return (brp_world - spindle) - target

    guess = [rik["initial_guess"]["insertion"], rik["initial_guess"]["rail_offset"]]
    sol = least_squares(residual, guess, xtol=1e-14, ftol=1e-14, gtol=1e-14)
    want = np.array([rik["brp_solve"]["insertion"], rik["brp_solve"]["rail_offset"]])
    diff = float(np.max(np.abs(sol.x - want)))
    residual_norm = float(np.max(np.abs(sol.fun)))
    ok = bool(sol.success) and residual_norm <= IK_TOLERANCE_MM and diff <= IK_TOLERANCE_MM
    all_ok = all_ok and ok
    status_note = "" if sol.success else f" status {sol.status}"
    print(
        f"{'ok  ' if ok else 'FAIL'} IK   {tree_data['name']:26s} "
        f"insertion {sol.x[0]:.6f} rail {sol.x[1]:.6f} diff {diff:.2e} res {residual_norm:.2e}{status_note}"
    )

    return all_ok


def main():
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--write-urdf", metavar="DIR", help="keep the generated URDF files in DIR")
    args = parser.parse_args()

    oracle = {b["name"]: b for b in json.loads((V2 / "tests/oracle.json").read_text())["forward_builds"]}
    trees = export_trees()
    oracle_tree_names = [t["oracle_name"] for t in trees if t["oracle_name"] is not None]
    if len(oracle_tree_names) != len(set(oracle_tree_names)) or set(oracle_tree_names) != set(oracle.keys()):
        raise AssertionError(f"oracle trees {sorted(oracle_tree_names)} != oracle builds {sorted(oracle)}")
    tree_names = {t["name"] for t in trees}
    if not (EXPECTED_EXTRA_TREES <= tree_names):
        raise AssertionError(f"missing expected extra trees {sorted(EXPECTED_EXTRA_TREES - tree_names)}")
    failures = 0
    with tempfile.TemporaryDirectory() as tmp:
        urdf_dir = Path(args.write_urdf) if args.write_urdf else Path(tmp)
        urdf_dir.mkdir(parents=True, exist_ok=True)
        for t in trees:
            if not check_exported_tree(t, urdf_dir, oracle):
                failures += 1
    return 1 if failures else 0


if __name__ == "__main__":
    sys.exit(main())
