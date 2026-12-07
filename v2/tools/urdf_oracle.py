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

# Oracle landmark name -> URDF link whose origin is that landmark.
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


def main():
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--write-urdf", metavar="DIR", help="keep the generated URDF files in DIR")
    args = parser.parse_args()

    oracle = {b["name"]: b for b in json.loads((V2 / "tests/oracle.json").read_text())["forward_builds"]}
    features = export_features()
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
    return 1 if failures else 0


if __name__ == "__main__":
    sys.exit(main())
