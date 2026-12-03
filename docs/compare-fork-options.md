# Provisional Ideas: Fork Selection and Comparison Clarity on `/compare`

Status: **Provisional** (2026-12-02). This document captures product and UX ideas that surfaced during the Fenrir gap analysis. They are not yet ruled or scheduled; they are recorded here as a self-contained starting point for a follow-on design thread or slice.

## End-user use cases

`/compare` currently serves three distinct workflows, and its defaults pull against all three in different ways:

- **Case 1 — Verify the current bike.** Select the currently installed equipment (for example, `redshift_shockstop_pro_drop_best` and `sid_d1_110_fenrir`) and confirm that the current BRP and HandGrip targets match the current frame and size (`otso-fenrir-stainless-rear`, size L) with a realistic cockpit.
- **Case 2 — Scenario-test a component set across candidate frames.** Hold a chosen seatpost and fork (or fork travel class) fixed—such as the stock `redshift_shockstop_pro` and a `110 mm` suspension fork—and see which off-the-shelf frames are compatible and worth buying.
- **Case 3 — Guide custom frame geometry.** Use what `/compare` reveals about off-the-shelf frames (where seat tube angles are too steep for a stock post, or reach is too short for a moderate stem) to decide whether a custom frame is necessary and what geometry it should have.

## Problem statements

Provenance for the examples below: verified on `go run ./cmd/bikegeo compare` (2026-12-02) against `internal/query/compare.go`, `internal/catalog/forks.go`, and `docs/fit-audit/fenrir-measurements.md`.

### 1. `/compare` offers no fork or travel-class filter

`knownCompareKeys` in `internal/query/compare.go` accepts only `top_per_frame`, `top`, `post`, `brp_*`, and `grip_*`. A user cannot ask `/compare` to compare frames with a specific fork (such as `sid_d1_110_fenrir`) or within one travel class (such as `110 mm` suspension forks). Instead, `/compare` evaluates every fork a frame accepts and promotes whichever fork scores highest under the weighted rubric.

For example, with the default `redshift_shockstop_pro` post, `/compare` picks `fox36_sl_120` (536 mm A2C, score 85.72) on the Fenrir L because the tall 120 mm fork kicks the frame nose-up enough to rescue the stock post from `PriorityBRPGate`'s ±10 mm BRP X boundary (where `sid_d1_110_fenrir` scores 72.92). That makes sense as an unconstrained search, but it prevents a user from testing how frames behave with a chosen fork.

### 2. Rigid stand-in forks silently outrank listed suspension forks

`standInRigidClasses` in `internal/catalog/forks.go` automatically unlocks rigid 485 mm and 495 mm forks on frames that list 100–120 mm suspension forks. When running `/compare` with `post=redshift_shockstop_pro_drop_best`, all top 10 Fenrir rows are rigid or 100 mm forks, led by `surly_krampus_483` (483 mm rigid, score 98.40, 100 mm −6° stem, 5 mm spacers, +4.09 mm rail offset) ahead of `sid_d1_110_fenrir` (score 97.20, 110 mm −7° stem, 0 mm spacers, −5.44 mm rail offset).

The shorter rigid fork steepens the head angle and shifts reach forward, which simultaneously improves stem length, trail, and rail offset under the current rubric. To a rider shopping for a suspension bike, seeing a rigid Surly Krampus fork win on a 110 mm suspension-corrected frame is surprising and obscures the suspension comparison.

### 3. Near-ties read as decisive ranks

On `post=redshift_shockstop_pro_drop_best` with `top_per_frame=0&top=0` (1,441 rows), the Fenrir L with `surly_krampus_483` (score 98.40) sits at rank #20 while Matt's actual `sid_d1_110_fenrir` build (score 97.20) sits at rank #66—a **1.2-point difference separated by 45 rows**.

The measured fit targets carry roughly ±1.7 mm of 1σ uncertainty (`docs/fit-audit/fenrir-measurements.md`), and sub-millimeter input changes near the ±10 mm BRP X gate can move scores by several points. At that resolution, a 1.2-point gap is noise, not a decisive rejection—yet rank #66 reads to the user as "bikegeo rejects my bike."

### 4. Inspecting all sizes and forks of one frame is awkward

`/bike` inspects one build at a time, while `/compare` always ranks the entire catalog. Answering "how do all sizes and forks of the Fenrir compare against each other?" currently requires setting a high `top_per_frame` and scanning through unrelated frames.

## Sketched proposed solutions

These ideas are intentionally lightweight and aim to keep `/compare` a plain `GET`-form, server-rendered surface.

- **Add a fork / travel-class filter to `/compare`.** Introduce a single query control (for example, `fork` or `travel`) supporting: all compatible forks (current behavior), suspension only, rigid only, a specific travel class (100 mm, 110 mm, 120 mm, 130 mm), or a specific catalog fork ID (such as `sid_d1_110_fenrir`). Locking `post=redshift_shockstop_pro_drop_best` and `fork=sid_d1_110_fenrir` immediately satisfies Case 1 and Case 2 without altering the scoring rubric.
- **Separate rigid stand-in forks from native/listed forks.** Either exclude stand-in rigid forks when suspension forks are requested (via the filter above) or make `standInRigidClasses` opt-in on `/compare` so rigid stand-ins do not silently outrank suspension builds by default.
- **Surface near-ties instead of bare ordinal ranks.** Group or flag rows whose total score falls within a stated band of the top row, or display the score delta from the top row alongside the rank (for example, "−1.2 pts from best"). The band width is an analytical choice to derive from score sensitivity when the fit targets shift by their 1σ uncertainty, rather than an arbitrary constant.
- **Keep the scoring rubric honest for Case 3.** Do not flatten stem, rail-offset, or trail preferences just to make the current Fenrir rank first. The rubric's preference for a shorter stem (90–100 mm over 110 mm), centered rails, and reaching BRP without a high-setback adapter is the exact signal Case 3 needs to decide whether a custom frame is justified and what geometry changes would pay off.
- **Optional single-frame comparison filter.** Add an optional `frame` filter on `/compare` (and a "compare sizes and forks of this frame" link from `/bike`) so a user can view every size and fork of one frame in a single ranked list.
