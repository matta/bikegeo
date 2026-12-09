# /// script
# requires-python = ">=3.11"
# dependencies = ["scipy", "numpy"]
# ///
"""Independent layer-1 constraint-sketch oracle for bikegeo frame charts.

A frame chart is a 2D CAD sketch. Points carry geometric constraints that
always hold (a point lies on the seat tube line, the effective top tube is
horizontal). Each chart field is exactly one dimension on that geometry, and
each dimension is either driving (a constraint the solver satisfies) or
reference (measured from the solved sketch, CAD's "driven dimension").
Changing which published numbers drive the frame is therefore a data change:
mark one dimension reference and another driving. The solver is generic
(`scipy.optimize.least_squares`) and must see a square system of full rank;
it shares no geometry code with the Rust core or the Go v1 code.

Checks:
1. Parity: every frame in `v2/data/frames.toml` reproduces `bikegeo-core`'s
   frame features (from the `urdf_trees` example) to 1e-9 mm and 1e-9 deg.
2. Driving swaps on Seven Custom Rev 2, each compared with an independent
   closed-form derivation to 1e-9 mm:
   - level axles with the basis fork drive stack (stack becomes reference);
   - seat tube angle 73.0 -> 72.5 deg with ETT driving vs. reach driving.
3. Chart consistency: with axle height and wheelbase as reference dimensions,
   the mismatch against the published chart and the rounding budget (re-solve
   at +/- each driving column's half-width, keep the larger change, sum)
   match v1's recorded results to their printed 0.01 mm.

Chart values come from `v2/data/frames.toml` and `v2/data/forks.toml` where
v2 has them, and otherwise from the v1 catalog file named in each case.

Run from anywhere: `uv run v2/tools/layer1_sketch_oracle.py`.
Exits non-zero if any check fails.
"""

from __future__ import annotations

import json
import math
import subprocess
import sys
import tomllib
from dataclasses import dataclass, field
from pathlib import Path
from typing import Callable

import numpy as np
from scipy.optimize import least_squares

V2_DIR = Path(__file__).resolve().parent.parent
PARITY_TOLERANCE = 1e-9  # mm and deg
CLOSED_FORM_TOLERANCE_MM = 1e-9
V1_PRINTED_TOLERANCE_MM = 0.005  # v1 records print 0.01 mm
RESIDUAL_TOLERANCE = 1e-11
RANK_REL_TOLERANCE = 1e-10

State = dict[str, np.ndarray | float]


def cot_deg(angle_deg: float) -> float:
    return 1.0 / math.tan(math.radians(angle_deg))


def wrapped_deg(angle_deg: float) -> float:
    return (angle_deg + 180.0) % 360.0 - 180.0


# Measurements on a sketch state. Each returns one scalar.


def dx(a: str, b: str) -> Callable[[State], float]:
    return lambda s: float(s[b][0] - s[a][0])


def dy(a: str, b: str) -> Callable[[State], float]:
    return lambda s: float(s[b][1] - s[a][1])


def distance(a: str, b: str) -> Callable[[State], float]:
    return lambda s: float(np.hypot(*(s[b] - s[a])))


def heading_deg(a: str, b: str) -> Callable[[State], float]:
    """Direction of the ray a -> b, CCW from +x. A ray has one heading, so a
    heading dimension also fixes which way along its line a point lies."""
    return lambda s: float(math.degrees(math.atan2(*(s[b] - s[a])[::-1])))


def along(line_a: str, line_b: str, p: str, q: str) -> Callable[[State], float]:
    """Signed distance from p to q measured along the direction line_a -> line_b."""

    def measure(s: State) -> float:
        u = s[line_b] - s[line_a]
        return float(np.dot(s[q] - s[p], u) / np.hypot(*u))

    return measure


def scalar(name: str) -> Callable[[State], float]:
    return lambda s: float(s[name])


# Geometric constraints. Each returns its residuals.


def on_line(p: str, line_a: str, line_b: str) -> Callable[[State], list[float]]:
    def residual(s: State) -> list[float]:
        u = s[line_b] - s[line_a]
        w = s[p] - s[line_a]
        return [float((u[0] * w[1] - u[1] * w[0]) / np.hypot(*u))]

    return residual


def horizontal(a: str, b: str) -> Callable[[State], list[float]]:
    return lambda s: [dy(a, b)(s)]


def local_offset(
    target: str, origin: str, dir_a: str, dir_b: str, along_u: float | str, along_v: float
) -> Callable[[State], list[float]]:
    """target = origin + along_u * u + along_v * v, with u = unit(dir_a -> dir_b)
    and v = u turned 90 deg CCW. along_u may name a sketch scalar."""

    def residual(s: State) -> list[float]:
        u = s[dir_b] - s[dir_a]
        u = u / np.hypot(*u)
        v = np.array([-u[1], u[0]])
        a = float(s[along_u]) if isinstance(along_u, str) else along_u
        diff = s[target] - (s[origin] + a * u + along_v * v)
        return [float(diff[0]), float(diff[1])]

    return residual


@dataclass
class Dimension:
    """One named dimension. Driving: the solver makes measure == value.
    Reference: measured after solving; value, when known, is the published
    number it is compared with."""

    measure: Callable[[State], float]
    value: float | None
    driving: bool


@dataclass
class Sketch:
    fixed: dict[str, np.ndarray] = field(default_factory=dict)
    points: dict[str, np.ndarray] = field(default_factory=dict)  # unknown, with guesses
    scalars: dict[str, float] = field(default_factory=dict)  # unknown, with guesses
    geometry: list[Callable[[State], list[float]]] = field(default_factory=list)
    dims: dict[str, Dimension] = field(default_factory=dict)

    def drive(self, name: str, value: float | None = None) -> None:
        dim = self.dims[name]
        dim.driving = True
        if value is not None:
            dim.value = value
        if dim.value is None:
            raise ValueError(f"driving dimension {name} needs a value")

    def reference(self, name: str) -> None:
        self.dims[name].driving = False

    def state(self, x: np.ndarray) -> State:
        s: State = {k: v.copy() for k, v in self.fixed.items()}
        i = 0
        for name in self.points:
            s[name] = x[i : i + 2].copy()
            i += 2
        for name in self.scalars:
            s[name] = float(x[i])
            i += 1
        return s

    def residuals(self, x: np.ndarray) -> np.ndarray:
        s = self.state(x)
        out: list[float] = []
        for g in self.geometry:
            out.extend(g(s))
        for dim in self.dims.values():
            if dim.driving:
                out.append(dim.measure(s) - dim.value)
        return np.array(out)

    def solve(self) -> Solution:
        x0 = np.array(
            [c for p in self.points.values() for c in p] + list(self.scalars.values()),
            dtype=float,
        )
        n_eq = len(self.residuals(x0))
        if n_eq != len(x0):
            driving = [k for k, d in self.dims.items() if d.driving]
            raise AssertionError(
                f"sketch is not square: {n_eq} equations vs {len(x0)} unknowns; "
                f"driving dimensions: {driving}"
            )
        result = least_squares(self.residuals, x0, xtol=1e-15, ftol=1e-15, gtol=1e-15, max_nfev=2000)
        worst = float(np.max(np.abs(result.fun)))
        if not result.success or worst > RESIDUAL_TOLERANCE:
            raise AssertionError(f"sketch did not solve: {result.message}, residual {worst:.2e}")
        sv = np.linalg.svd(result.jac, compute_uv=False)
        if sv[-1] <= RANK_REL_TOLERANCE * sv[0]:
            raise AssertionError(f"sketch has a free degree of freedom: singular values {sv}")
        return Solution(self, self.state(result.x), worst, float(sv[0] / sv[-1]))


@dataclass
class Solution:
    sketch: Sketch
    state: State
    residual: float
    condition: float

    def measure(self, name: str) -> float:
        return self.sketch.dims[name].measure(self.state)

    def mismatch(self, name: str) -> float:
        """Reference dimension's measured value minus its published value."""
        dim = self.sketch.dims[name]
        assert not dim.driving and dim.value is not None, name
        return dim.measure(self.state) - dim.value


@dataclass(frozen=True)
class FrontEnd:
    """Lower cup and fork mated to the head tube, for checks that need axles."""

    cup_stack_mm: float
    fork_a2c_mm: float
    fork_rake_mm: float


def frame_sketch(geom: dict, front: FrontEnd | None = None, wheelbase_mm: float | None = None) -> Sketch:
    """Builds a frame sketch. Every chart field present in `geom` becomes a
    driving dimension; reach, stack, and ETT are always available, as
    reference dimensions when the chart does not give them. With `front`,
    the sketch adds the cup and fork, a driving `fork_a2c_mm`, and reference
    `axle_height_mm` (front axle rise over rear, level = 0) and `wheelbase_mm`."""
    sk = Sketch()
    g = {k: float(v) for k, v in geom.items() if isinstance(v, (int, float))}
    sta, hta, htl = g["seat_tube_angle_deg"], g["head_tube_angle_deg"], g["head_tube_length_mm"]
    st_len = g.get("seat_tube_length_mm", g.get("seat_tube_cc_mm", 0.0) + g.get("seat_tube_top_offset_mm", 0.0))
    stack0, reach0 = g.get("stack_mm", 620.0), g.get("reach_mm", 440.0)

    # Points with rough guesses; the guesses only pick the right solution branch.
    sk.fixed["bb"] = np.zeros(2)
    sk.points["rear_axle"] = np.array([-g["chainstay_mm"], g["bb_drop_mm"]])
    sk.points["seat_tube_top"] = st_len * np.array([-math.cos(math.radians(sta)), math.sin(math.radians(sta))])
    sk.points["head_tube_top"] = np.array([reach0, stack0])
    sk.points["head_tube_bottom"] = np.array(
        [reach0 + htl * math.cos(math.radians(hta)), stack0 - htl * math.sin(math.radians(hta))]
    )
    sk.points["ett_seat"] = np.array([-stack0 * cot_deg(sta), stack0])

    # Geometry: the ETT runs horizontally from the head tube top to the seat tube line.
    sk.geometry.append(on_line("ett_seat", "bb", "seat_tube_top"))
    sk.geometry.append(horizontal("head_tube_top", "ett_seat"))

    # One dimension per chart field.
    measures: dict[str, Callable[[State], float]] = {
        "chainstay_mm": distance("bb", "rear_axle"),
        "bb_drop_mm": dy("bb", "rear_axle"),
        "seat_tube_angle_deg": lambda s: 180.0 - heading_deg("bb", "seat_tube_top")(s),
        "seat_tube_length_mm": along("bb", "seat_tube_top", "bb", "seat_tube_top"),
        "head_tube_angle_deg": lambda s: -heading_deg("head_tube_top", "head_tube_bottom")(s),
        "head_tube_length_mm": distance("head_tube_top", "head_tube_bottom"),
        "stack_mm": dy("bb", "head_tube_top"),
        "reach_mm": dx("bb", "head_tube_top"),
        "effective_top_tube_mm": dx("ett_seat", "head_tube_top"),
    }
    if "seat_tube_cc_mm" in g:
        # A center-to-center seat tube dimensions a cluster point on the seat tube line.
        sk.points["seat_cluster"] = g["seat_tube_cc_mm"] / st_len * sk.points["seat_tube_top"]
        sk.geometry.append(on_line("seat_cluster", "bb", "seat_tube_top"))
        measures["seat_tube_cc_mm"] = along("bb", "seat_tube_top", "bb", "seat_cluster")
        measures["seat_tube_top_offset_mm"] = along("bb", "seat_tube_top", "seat_cluster", "seat_tube_top")

    if front is not None:
        u_hta = np.array([math.cos(math.radians(hta)), -math.sin(math.radians(hta))])
        v_hta = np.array([-u_hta[1], u_hta[0]])
        cup = sk.points["head_tube_bottom"] + front.cup_stack_mm * u_hta
        sk.points["lower_cup_bottom"] = cup
        sk.points["front_axle"] = cup + front.fork_a2c_mm * u_hta + front.fork_rake_mm * v_hta
        sk.scalars["fork_a2c"] = front.fork_a2c_mm
        sk.geometry.append(
            local_offset("lower_cup_bottom", "head_tube_bottom", "head_tube_top", "head_tube_bottom", front.cup_stack_mm, 0.0)
        )
        sk.geometry.append(
            local_offset("front_axle", "lower_cup_bottom", "head_tube_top", "head_tube_bottom", "fork_a2c", front.fork_rake_mm)
        )
        measures["fork_a2c_mm"] = scalar("fork_a2c")
        measures["axle_height_mm"] = dy("rear_axle", "front_axle")
        measures["wheelbase_mm"] = dx("rear_axle", "front_axle")
        g["fork_a2c_mm"] = front.fork_a2c_mm

    for name, measure in measures.items():
        sk.dims[name] = Dimension(measure, g.get(name), driving=name in g)
    if front is not None:
        sk.dims["axle_height_mm"].value = 0.0
        sk.dims["wheelbase_mm"].value = wheelbase_mm
    return sk


def frame_features(s: State) -> dict[str, tuple[float, ...]]:
    def pose(origin: str, toward: str, away: str) -> tuple[float, float, float]:
        return (float(s[origin][0]), float(s[origin][1]), heading_deg(toward, away)(s))

    return {
        "rear_axle": (float(s["rear_axle"][0]), float(s["rear_axle"][1])),
        "collar": pose("seat_tube_top", "bb", "seat_tube_top"),
        "steerer": pose("head_tube_top", "head_tube_bottom", "head_tube_top"),
        "lower_headset": pose("head_tube_bottom", "head_tube_top", "head_tube_bottom"),
    }


def unwrap_values(node):
    """Replaces each `{ value, ... }` inline value dict with its value."""
    if isinstance(node, dict):
        if "value" in node and ("source" in node or "sources" in node or "assumed" in node):
            return node["value"]
        return {k: unwrap_values(v) for k, v in node.items()}
    if isinstance(node, list):
        return [unwrap_values(v) for v in node]
    return node


def load_toml(name: str) -> dict:
    return unwrap_values(tomllib.loads((V2_DIR / "data" / name).read_text()))


def find(records: list[dict], **keys: str) -> dict:
    return next(r for r in records if all(r[k] == v for k, v in keys.items()))


# TODO: export frame features from Rust for every frames.toml row, not just the
# complete bikes. Today the Rust side runs only the bikes in oracle.json's
# forward_builds, so a frame size with no complete-bike fixture there makes
# check_1_parity raise KeyError before it compares anything.
# Why it can wait: every frame in frames.toml has a fixture today, and the
# KeyError stops `make v2-check` loudly, so it cannot hide a bad frame.
# Suggested work: add a bikegeo-data example (or a mode of urdf_trees) that
# prints features per (frame_id, size) straight from frames.toml, and key this
# function on that output instead of on oracle.json.
# When: the next time a frame size is added to frames.toml.
def rust_frame_features() -> dict[tuple[str, str], dict]:
    """Runs `urdf_trees` and maps (frame_id, size) -> frame features via oracle.json."""
    oracle = json.loads((V2_DIR / "tests/oracle.json").read_text())
    frame_of = {b["name"]: (b["frame_id"], b["size"]) for b in oracle["forward_builds"]}
    out = subprocess.run(
        ["cargo", "run", "-q", "-p", "bikegeo-data", "--example", "urdf_trees"],
        cwd=V2_DIR, check=True, capture_output=True, text=True,
    ).stdout
    result = {}
    for tree in json.loads(out)["trees"]:
        oracle_name = tree.get("oracle_name")
        if oracle_name is None:
            continue
        frames = tree["cases"][0]["frames_in_base"]
        result[frame_of[oracle_name]] = {
            "rear_axle": frames["frame__rear_axle"],
            "collar": frames["frame__collar"],
            "steerer": frames["frame__head_tube_top"],
            "lower_headset": frames["frame__head_tube_bottom"],
        }
    return result


def report(ok: bool, text: str) -> bool:
    print(f"{'ok  ' if ok else 'FAIL'} {text}")
    return ok


def check_1_parity() -> bool:
    print("== Check 1: parity with bikegeo-core frame features ==")
    rust = rust_frame_features()
    all_ok = True
    for record in load_toml("frames.toml")["frames"]:
        sol = frame_sketch(record["geometry"]).solve()
        ours, theirs = frame_features(sol.state), rust[(record["id"], record["size"])]
        pos = [math.hypot(ours["rear_axle"][0] - theirs["rear_axle"]["x"], ours["rear_axle"][1] - theirs["rear_axle"]["y"])]
        head = []
        for name in ("collar", "steerer", "lower_headset"):
            x, y, h = ours[name]
            pos.append(math.hypot(x - theirs[name]["x"], y - theirs[name]["y"]))
            head.append(abs(wrapped_deg(h - theirs[name]["h"])))
        all_ok &= report(
            max(pos) <= PARITY_TOLERANCE and max(head) <= PARITY_TOLERANCE,
            f"{record['id']:28s} {record['size']:6s} worst_pos={max(pos):.1e} mm "
            f"worst_heading={max(head):.1e} deg cond={sol.condition:.1f}",
        )
    return all_ok


def check_2_driving_swaps() -> bool:
    print("\n== Check 2: driving-dimension swaps on Seven Custom Rev 2 vs. closed form ==")
    geom = find(load_toml("frames.toml")["frames"], id="seven-custom-rev2")["geometry"]
    fork = find(load_toml("forks.toml")["forks"], id="enve_mountain_boost-492x52")
    ett, stack, bb_drop = geom["effective_top_tube_mm"], geom["stack_mm"], geom["bb_drop_mm"]
    hta, htl = geom["head_tube_angle_deg"], geom["head_tube_length_mm"]
    all_ok = True

    # Swap A: level axles drive stack. Basis cup EC44 11 mm from
    # internal/catalog/frame_seven_custom_rev2.go; fork from v2/data/forks.toml.
    cup = 11.0
    sk = frame_sketch(geom, FrontEnd(cup, fork["static_a2c_mm"], fork["rake_mm"]))
    sk.reference("stack_mm")
    sk.drive("axle_height_mm", 0.0)
    sol = sk.solve()
    length = htl + cup + fork["static_a2c_mm"]
    want_stack = bb_drop + length * math.sin(math.radians(hta)) - fork["rake_mm"] * math.cos(math.radians(hta))
    want_reach = ett - want_stack * cot_deg(geom["seat_tube_angle_deg"])
    got_stack, got_reach = sol.measure("stack_mm"), sol.measure("reach_mm")
    all_ok &= report(
        abs(got_stack - want_stack) <= CLOSED_FORM_TOLERANCE_MM and abs(got_reach - want_reach) <= CLOSED_FORM_TOLERANCE_MM,
        f"swap A level axles drive stack: stack={got_stack:.3f} mm (closed form {want_stack:.3f}, "
        f"chart {stack:.1f}), reach={got_reach:.3f} mm",
    )

    # Swap B: seat tube angle 73.0 -> 72.5 deg, ETT driving vs. reach driving.
    nominal_reach = frame_sketch(geom).solve().measure("reach_mm")
    slack = dict(geom, seat_tube_angle_deg=72.5)
    ett_driving = frame_sketch(slack).solve().measure("reach_mm")
    want_ett_driving = ett - stack * cot_deg(72.5)
    sk = frame_sketch(slack)
    sk.reference("effective_top_tube_mm")
    sk.drive("reach_mm", nominal_reach)
    reach_driving_ett = sk.solve().measure("effective_top_tube_mm")
    want_reach_driving_ett = nominal_reach + stack * cot_deg(72.5)
    all_ok &= report(
        abs(ett_driving - want_ett_driving) <= CLOSED_FORM_TOLERANCE_MM
        and abs(reach_driving_ett - want_reach_driving_ett) <= CLOSED_FORM_TOLERANCE_MM,
        f"swap B STA 72.5: ETT {ett:.1f} driving -> reach={ett_driving:.3f} mm "
        f"({ett_driving - nominal_reach:+.3f}); reach {nominal_reach:.3f} driving -> ETT={reach_driving_ett:.3f} mm",
    )
    return all_ok


@dataclass(frozen=True)
class ConsistencyCase:
    label: str
    source: str  # where the chart, basis, precision and v1 result come from
    geom: dict
    front: FrontEnd
    wheelbase_mm: float | None  # published; None = unpublished
    half_widths: dict[str, float]  # chart column -> rounding half-width
    v1: dict[str, float]  # v1's recorded mismatches and budgets


def chart_consistency(case: ConsistencyCase) -> tuple[dict[str, float], dict[str, float]]:
    """Mismatch and rounding budget per check, the way v1's measureChartConsistency
    does it: re-solve at +/- each column's half-width and keep the larger change."""

    def mismatches(geom: dict, wheelbase: float | None) -> dict[str, float]:
        sol = frame_sketch(geom, case.front, wheelbase).solve()
        out = {"axle_height_mm": sol.mismatch("axle_height_mm")}
        if wheelbase is not None:
            out["wheelbase_mm"] = sol.mismatch("wheelbase_mm")
        return out

    base = mismatches(case.geom, case.wheelbase_mm)
    budgets = dict.fromkeys(base, 0.0)
    for column, hw in case.half_widths.items():
        shifted = []
        for sign in (1.0, -1.0):
            if column == "wheelbase_mm":
                shifted.append(mismatches(case.geom, case.wheelbase_mm + sign * hw))
            else:
                shifted.append(mismatches(dict(case.geom, **{column: case.geom[column] + sign * hw}), case.wheelbase_mm))
        for check in base:
            budgets[check] += max(abs(m[check] - base[check]) for m in shifted)
    return base, budgets


def consistency_cases() -> list[ConsistencyCase]:
    frames = load_toml("frames.toml")["frames"]
    forks = load_toml("forks.toml")["forks"]
    krampus_fork = find(forks, id="surly_krampus_483")
    enve = find(forks, id="enve_mountain_boost-492x52")
    half = 0.5
    el_jefe_l = {  # internal/catalog/frame_revel_el_jefe.go, size L, published
        "reach_mm": 474.0, "stack_mm": 615.0, "head_tube_angle_deg": 67.5, "seat_tube_angle_deg": 75.0,
        "head_tube_length_mm": 106.0, "bb_drop_mm": 68.0, "chainstay_mm": 425.0, "seat_tube_length_mm": 455.0,
    }
    el_jefe_hw = {"reach_mm": half, "stack_mm": half, "head_tube_angle_deg": 0.25, "head_tube_length_mm": half,
                  "bb_drop_mm": half, "chainstay_mm": half, "seat_tube_angle_deg": half, "wheelbase_mm": half}
    return [
        ConsistencyCase(
            "Surly Krampus XL, 483 basis",
            "chart v2/data/frames.toml; fork v2/data/forks.toml; cup, wheelbase, precision and v1 result "
            "internal/catalog/frame_surly_krampus.go and .md",
            find(frames, id="surly-krampus", size="XL")["geometry"],
            FrontEnd(12.0, krampus_fork["static_a2c_mm"], krampus_fork["rake_mm"]),
            1164.0,
            {"reach_mm": half, "stack_mm": half, "head_tube_angle_deg": half, "head_tube_length_mm": half,
             "bb_drop_mm": half, "chainstay_mm": half, "seat_tube_angle_deg": half, "wheelbase_mm": half},
            {"axle_height_mm": -1.31, "axle_height_budget": 3.79, "wheelbase_mm": 0.39, "wheelbase_budget": 6.63},
        ),
        ConsistencyCase(
            "Seven Custom Rev 2, 492 basis",
            "chart v2/data/frames.toml; fork v2/data/forks.toml; cup, precision and v1 result "
            "internal/catalog/frame_seven_custom_rev2.go and .md",
            find(frames, id="seven-custom-rev2")["geometry"],
            FrontEnd(11.0, enve["static_a2c_mm"], enve["rake_mm"]),
            None,
            {"effective_top_tube_mm": half, "stack_mm": half, "head_tube_angle_deg": 0.05, "head_tube_length_mm": half,
             "bb_drop_mm": half, "chainstay_mm": half, "seat_tube_angle_deg": 0.05},
            {"axle_height_mm": 0.33, "axle_height_budget": 1.69},
        ),
        ConsistencyCase(
            "Revel El Jefe L, 506 basis",
            "internal/catalog/frame_revel_el_jefe.go and .md (506 mm basis is a hypothesis there)",
            el_jefe_l, FrontEnd(0.0, 506.0, 44.0), 1167.0, el_jefe_hw,
            {"axle_height_mm": -1.58, "axle_height_budget": 2.67, "wheelbase_mm": 1.38, "wheelbase_budget": 4.18},
        ),
        ConsistencyCase(
            "Revel El Jefe L, printed 510",
            "internal/catalog/frame_revel_el_jefe.md: printed basis fails axle height, excess +2.60, wheelbase -1.28",
            el_jefe_l, FrontEnd(0.0, 510.0, 44.0), 1167.0, el_jefe_hw,
            {"axle_height_excess": 2.60, "wheelbase_excess": -1.28},
        ),
    ]


def check_3_chart_consistency() -> bool:
    print("\n== Check 3: chart consistency and rounding budgets vs. v1 records ==")
    all_ok = True
    for case in consistency_cases():
        base, budgets = chart_consistency(case)
        ok = True
        parts = []
        for check in base:
            short = check.removesuffix("_mm")
            excess = abs(base[check]) - budgets[check]
            for key, got in ((check, base[check]), (f"{short}_budget", budgets[check]), (f"{short}_excess", excess)):
                if key in case.v1:
                    ok &= abs(got - case.v1[key]) <= V1_PRINTED_TOLERANCE_MM
            parts.append(f"{short}={base[check]:+.2f} (budget ±{budgets[check]:.2f}, excess {excess:+.2f})")
        if "wheelbase_mm" not in base:
            parts.append("wheelbase unpublished")
        all_ok &= report(ok, f"{case.label:30s} " + "; ".join(parts))
    return all_ok


def main() -> int:
    results = [check_1_parity(), check_2_driving_swaps(), check_3_chart_consistency()]
    return 0 if all(results) else 1


if __name__ == "__main__":
    sys.exit(main())
