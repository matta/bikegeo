# bikegeo 🚲

A zero-dependency Go application that compares bicycle frames the way a fitter does. It assembles each candidate bike physically (frame, fork, headset, stem, spacers, handlebar, seatpost, saddle), finds the best-fitting build for a rider's saddle and hand-position targets, and scores it. Two interfaces share one engine: a **local web app** (`bikegeo serve`) for people, and a **JSON command line** for agents and scripts.

Every frame, fork, handlebar, stem, seatpost, and saddle is compiled into Go structs under [`internal/catalog/`](internal/catalog), with no data or configuration files. Each frame has a source record (`frame_<id>.md`) that lists every value gathered and where it came from.

---

## What it does

1. **Physical assembly.** A bike is built by walking its parts in order: frame, fork (with sag), headset cup, spacers, stem, handlebar, and seatpost and saddle. The result is each landmark's position, so every readout comes from one placement rather than from separate formulas.
2. **Fitting to two targets.** The rider's targets are the saddle's **BRP** and the **HandGrip** point, both measured from the bottom bracket. For each frame, size, and fork, the engine finds the best stem, spacers, and saddle position it can. The HandGrip target is defined relative to the saddle, so when a hardware limit holds the saddle off its BRP target, the HandGrip target moves with it. Builds fall into four fit tiers: `fits_all`, `fits_brp`, `fits_grip`, and `fits_neither`.
3. **0–100 scoring.** Each build gets a score from 9 weighted attributes: three fit attributes, plus ranges such as trail, stem, spacer stack, and saddle rail offset. Fork sag is not scored. Builds are ranked by tier first, then by each tier's own tie-breaks and the score (`internal/scoring`).
4. **Open fork choice.** Any catalog fork that is compatible with a frame can be tried, in every variant. Each suspension fork sits at its travel class's seated sag: 15% for 100 and 110 mm, 20% for 120 mm, and 25% for 130 mm. `/bike` accepts a `sag=` override. A frame's listed forks come first.
5. **Charts are checked.** Each frame's published geometry chart is checked against its chart basis fork in `go test`, so a transcription error fails the build instead of reaching the app.

---

## Quick start

```bash
make build                           # builds bin/bikegeo
make serve                           # build, serve on http://127.0.0.1:8080 and open /compare in the browser
./bin/bikegeo serve --port 0 --open  # or choose a free port
```

### Web (for people)

- `/compare` is the multi-frame comparison matrix: the best configuration of every frame, ranked, with a leveled-geometry table and a collapsible score breakdown. Each row links to `/bike`.
- `/bike` is the single-bike inspector, where you refine one bike's size, fork, sag, cockpit, bar roll, and rail pitch: the diagram, the fitting readouts, the submitted build's score, and the ranked builds.

Requests to `/` redirect to `/compare` and preserve the query string.

Everything is a plain `GET` URL that you can bookmark or share, for example `/compare?top=5&bar_options=all` and `/bike?frame=surly-krampus&size=XL&fork=fox34_120-534x44&sag=20`. The URL query is the only state, there is no JavaScript, and the server listens on `127.0.0.1` only.

### CLI (for agents and scripts)

`compare` and `bike` take the same URL query as the web pages and print indented JSON. `--help` lists every query key.

`coverage` reports how many sampled fits each frame, size, and fork reaches around the nominal fit target. It accepts the same seatpost and targets as `compare` and keeps all builds by default. `fit_total` gives the number of sampled fits per build, and `row_count` gives the number of builds before caps. Each build includes its passing `fit_count` and a `bike_query` you can pass to `bikegeo bike`.

Supply `anchor_frame`, `anchor_size`, and `anchor_fork` together to compare builds against one reference. Use the exact `fork_id` from a coverage build on that frame. The `anchor` object identifies the reference and gives its `fit_count`. Each build's `overlap` counts the nominal fits only the anchor reaches (`anchor_only`), only the build reaches (`build_only`), and both reach (`shared`). Each fork uses its own seated sag, so the anchor is evaluated as it would be in an ordinary coverage run.

Anchored coverage sorts by fewest `anchor_only` fits first, so the builds that preserve the most of the anchor's fit range lead. Ties keep the unanchored order of most fits first, followed by frame ID and declared size and fork order. `top` and `top_per_frame` apply after that sort. The anchor counts toward the caps when its ranked position qualifies. Otherwise it appears as an extra build, so its `bike_query` is always available.

```bash
./bin/bikegeo --help
./bin/bikegeo compare --help

# Rank every frame (best row each), keep the top 3:
./bin/bikegeo compare 'top_per_frame=1&top=3'

# Every size and fork row of every frame, on a 25 mm setback post:
./bin/bikegeo compare 'top_per_frame=0&post=setback_25'

# Report fit coverage, keeping up to 10 builds and all builds tied for first:
./bin/bikegeo coverage 'top=10&post=setback_25'

# Find builds that preserve the most fits from a Fenrir L with a SID:
./bin/bikegeo coverage 'anchor_frame=otso-fenrir-stainless&anchor_size=L&anchor_fork=sid_d1_100_sag20&top=10'

# Evaluate one bike, with or without fit targets:
./bin/bikegeo bike
./bin/bikegeo bike 'frame=surly-krampus&size=XL&fork=fox34_120-534x44&sag=20'
./bin/bikegeo bike 'frame=binary-havok&size=L&brp=off&grip=off'

# Pick fields out with jq:
./bin/bikegeo compare 'top_per_frame=1&top=3' | jq '[.Rows[] | {frame: .FrameID, size: .Size, fork: .ForkID, tier: .Build.Score.Tier, total: .Build.Score.Total}]'
```

---

## Adding a frame

Follow the [ingest-frame skill](.agents/skills/ingest-frame/SKILL.md): record every value and its source first, transcribe the published chart, find its basis fork with a temporary Go test, and let the catalog's `go test` confirm the chart is consistent.

## Running verification and tests

```bash
make check       # every gate in the Makefile
make pre-commit  # required before committing: runs go fix, then make check
make deadcode    # unreachable-function report; run by hand, never a gate
```

Scope and roadmap are in [`docs/DESIGN.md`](docs/DESIGN.md), design decisions in each package's Go doc comments, the workflow in [`docs/WORKFLOW.md`](docs/WORKFLOW.md), and the working rules for agents in [`AGENTS.md`](AGENTS.md).
