# bikegeo 🚲

A zero-dependency Go application that compares bicycle frames the way a fitter does. It assembles each candidate bike physically (frame, fork, headset, stem, spacers, handlebar, seatpost, saddle) and evaluates discrete catalog builds against a rider's saddle and hand-position targets. Two interfaces share one engine: a **local web app** (`bikegeo serve`) for people, and a **JSON command line** for agents and scripts.

Every frame, fork, handlebar, stem, seatpost, and saddle is compiled into Go structs under [`internal/catalog/`](internal/catalog), with no data or configuration files. Each frame has a source record (`frame_<id>.md`) that lists every value gathered and where it came from.

---

## What it does

1. **Physical assembly.** A bike is built by walking its parts in order: frame, fork (with sag), headset cup, spacers, stem, handlebar, and seatpost and saddle. The result is each landmark's position, so every readout comes from one placement rather than from separate formulas.
2. **Physical fit outcomes.** The rider's targets are the saddle's **BRP** and the **HandGrip** point, both measured from the bottom bracket in the dynamic state. For each frame, size, and fork, the engine fits the saddle continuously on its seatpost and rails, then enumerates catalog stems and 1 mm spacer steps (`internal/fit`). The HandGrip target is defined relative to the saddle, so when a hardware limit holds the saddle off its BRP target, the HandGrip target moves with it. Builds classify into `reached`, `hands_out_of_range`, or `rear_limit`, ordered by physical miss, HandGrip oval radius, and hardware tie-breaks.
3. **Open fork choice.** Any catalog fork that is compatible with a frame can be tried, in every variant. Every suspension fork a query evaluates needs a seated sag, set with one `settings.sag_pct.<fork id>=<percent>` per fork; the entry links submit 15% for 100 and 110 mm, 20% for 120 mm, and 25% for 130 mm. A frame's listed forks come first.
4. **Charts are checked.** Each frame's published geometry chart is checked against its chart basis fork in `go test`, so a transcription error fails the build instead of reaching the app.

---

## Quick start

```bash
make build                           # builds bin/bikegeo
make serve                           # build, serve on http://127.0.0.1:8080 and open the comparison in the browser
./bin/bikegeo serve --port 0 --open  # or choose a free port
```

### Web (for people)

- `/compare` is the multi-frame comparison matrix: the best configuration of every frame, ordered by fit status and physical miss, with a leveled-geometry table. Each row links to `/bike`.
- `/bike` is the single-bike inspector, where you refine one bike's size, fork, sag, cockpit, and rail pitch: the diagram, the fitting readouts, and the candidate catalog builds.

Requests to `/` redirect to `/compare` and preserve the query string; a bare `/` opens `/compare` with the required settings filled in.

Everything is a plain `GET` URL that you can bookmark or share. A URL's query holds one dotted key per field, such as `build.seatpost=redshift_shockstop_pro` or `target.brp.x_mm=-216.3`, and nothing else: the URL query is the only state, there is no JavaScript, and the server listens on `127.0.0.1` only. The entry links open a complete starting query, and every page's form shows the fields it takes.

### CLI (for agents and scripts)

Each command takes a query document and prints indented JSON; `compare` and `bike` share their query with the matching web page. The query is a TOML file, `-` for TOML on stdin, or a dotted URL query. `bikegeo <command> --help` lists every field of the query with its type, unit, allowed values and meaning, and `bikegeo <command> --example` prints a complete starting query, with the fields it leaves unset as comments. For example, `bikegeo bike --example` prints:

```toml
frame = "otso-fenrir-stainless"
size = "L"

[build]
fork = "lithic_carbon_mountain-495x44"
# fork_a2c_mm = 0
# lower_cup_mm = 0
spacers_mm = 20
stem = "generic-60--6"
seatpost = "redshift_shockstop_pro"
# post_insert_mm = 0
# rail_offset_mm = 0

[target]
hands = "coupled"

[target.brp]
x_mm = -216.3
y_mm = 722.4

[target.grip]
x_mm = 453.8
y_mm = 743

[settings]
saddle_top_pitch_deg = 0
handlebar_heading_deg = 0
fork_options = "selected"

[settings.grip_oval]
semi_minor_mm = 10
semi_major_mm = 20
major_axis_heading_deg = 60
```

- `bikegeo compare` ranks every catalog frame's best builds against the saddle and hand targets.
- `bikegeo bike` places and fits one bike, as `/bike` does.
- `bikegeo coverage` counts, for each frame, size and fork, how many fits around the target it can reach, optionally against an anchor build.

---

## Adding a frame

Follow the [ingest-frame skill](.agents/skills/ingest-frame/SKILL.md): record every value and its source first, transcribe the published chart, find its basis fork with a temporary Go test, and let the catalog's `go test` confirm the chart is consistent.

## Running verification and tests

```bash
make check       # every gate in the Makefile
make pre-commit  # required before committing: runs go fix, then make check
make deadcode    # unreachable-function report; run by hand, never a gate
```

Scope and roadmap are in [`docs/DESIGN.md`](docs/DESIGN.md), design decisions in each package's Go doc comments, and the working rules for agents in [`AGENTS.md`](AGENTS.md).
