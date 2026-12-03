# Plan: Fork Scenarios and Comparison Clarity on `/compare`

## Goal

Replace `/compare`'s single "kitchen sink" fork expansion with explicit, switchable fork scenarios and filters so a user can compare frames under:

1. **Stock forks** — only the exact fork model(s) each frame can be purchased with (complete bike or frameset+fork bundle). When a frame is sold with multiple fork options, all of them are evaluated.
2. **Same-class forks** — any catalog fork in the same travel class (for suspension) or rigid length class (for rigid) as one of the frame's stock forks, with a compatible steerer.
3. **Supported forks** — any catalog fork in any travel class or rigid length class the manufacturer supports for that frame (including suspension forks on frames sold rigid, or adjacent travel classes), with a compatible steerer.
4. **Targeted filters** — narrowing any of the above to rigid only, suspension only, one suspension travel class (`100`, `110`, `120`, `130`), or one specific catalog fork / variant ID (such as `sid_d1_110_fenrir` for verifying Matt's bike or testing one fork across compatible frames).

## Why today's model produces unwanted pairings

In `internal/catalog/frame.go`, `Frame.Forks` conflates three distinct facts into one list:
- what the frame is **sold with**,
- what the frame **supports**, and
- what `CompatibleForks()` implicitly expands via `standInRigidClasses` (which silently unlocks 485 mm or 495 mm rigid forks on every 100–120 mm suspension frame, letting rigid stand-ins outrank suspension builds).

In addition, `sid_d1_110_fenrir` (Matt's personal workshop-measured 514.5 mm SID) sits in `catalog.Forks()`, so `CompatibleForks()` currently injects it into every catalog frame that accepts a 110 mm tapered fork.

Note: `salsa-cutthroat` currently lists only `firestarter_deluxe_483` and `sid_100` (not 120 mm), so it does not evaluate 120 mm forks today; however, under today's default it still evaluates 100 mm suspension and three 485 mm rigid forks even when you only want its stock Cutthroat fork.

## Proposed Design

### 1. Catalog Data Model (`internal/catalog`)

Separate factory-sold forks from manufacturer-supported compatibility on `catalog.Frame`:

- **`StockForks []Fork`** — the exact catalog fork model(s) the manufacturer sells with the frame (complete bike or frameset+fork). Empty only for frames sold strictly bare (frameset-only with no factory fork).
- **`SupportedForks []Fork`** (or explicit **`SupportedTravels []parts.ForkTravel`** and **`SupportedRigidClasses []RigidClass`**) — the additional forks/classes the manufacturer explicitly approves beyond `StockForks`, backed by each frame's `frame_<id>.md` source record.
  - Declaring supported rigid classes explicitly per frame removes the silent `standInRigidClasses` expansion: frames that actually support rigid forks (e.g., Fenrir, Hayduke, Cutthroat, Fargo, Krampus, PBJ, Havok, Kinetik, Seven, Sunliner, ECR, El Jefe) declare it directly, while suspension-only frames do not silently pull in rigid stand-ins.
- **Personal / measured forks (`Fork.Measured` or `Fork.Personal bool`)** — flag `sid_d1_110_fenrir` so broad catalog sweeps (`stock`, `stock_class`, `supported`) skip it unless it is explicitly selected by ID (or inspected on `/bike`).

Add a scoped resolver on `Frame`:

```go
type ForkScope string

const (
    ForkScopeStock      ForkScope = "stock"
    ForkScopeStockClass ForkScope = "stock_class"
    ForkScopeSupported  ForkScope = "supported"
)

func (f Frame) ForkOptionsForScope(scope ForkScope) []ForkOption
```

- `ForkScopeStock`: expands only `f.StockForks` (exact models/variants; no class expansion).
- `ForkScopeStockClass`: expands `f.StockForks` plus any catalog fork (excluding personal measured forks) matching a `StockForks` travel class or rigid class with a compatible steerer. No rigid-for-suspension stand-ins unless a rigid fork is itself in `StockForks`.
- `ForkScopeSupported`: expands `f.StockForks` and all manufacturer-supported travel/rigid classes for `f` (excluding personal measured forks), with a compatible steerer.
- Keep `f.ForkOptions()` delegating to `ForkOptionsForScope(ForkScopeSupported)` (plus explicit lookup support for personal forks on `/bike`) so existing `/bike` behavior remains intact.

### 2. `/compare` and CLI Query Surface (`internal/query`, `internal/web`, `cmd/bikegeo`)

Add two orthogonal noun query keys to `knownCompareKeys` (preserving plain `GET` forms and zero JS):

- **`fork_scope`**: `stock`, `stock_class`, or `supported`.
- **`fork`**: optional filter narrowing the forks permitted by `fork_scope`:
  - omitted or `all` — no extra filter.
  - `rigid` — rigid forks only.
  - `suspension` — suspension forks only.
  - `100`, `110`, `120`, `130` — suspension forks of that travel class only.
  - `<fork_id>` or `<variant_id>` (e.g., `sid_d1_110_fenrir`, `fox34_sl_120`, `enve_mountain_boost-492x52`) — that specific fork/variant only, evaluated on every frame whose scope allows its class and steerer (allowing personal measured forks like `sid_d1_110_fenrir` when explicitly named).

**Frame omission behavior:** When a frame has zero forks matching `(fork_scope, fork)` (for example, `salsa-cutthroat` under `fork=110`, or a bare frameset under `fork_scope=stock`), omit that frame from `compare.Request.Frames` rather than failing `compare.Rank`. Show the active count in the scope bar (e.g., `Comparing 12 of 18 catalog frames · Supported forks · 110 mm`). If zero frames match the combination, return a clean empty-state notice (or `400` on invalid parameter values).

**UI controls (`templates/compare.html`):** Place `Fork scope` and `Fork filter` as `<select>` controls inside the existing Components fieldset alongside `Seatpost`, and preserve both in `compareUsage` in `cmd/bikegeo/main.go`.

### 3. Follow-on Clarity Improvements from `compare-fork-options.md`

Keep these decoupled from the fork-scope core so they can land together or immediately after:

- **Single-frame filter (`frame=<id>`):** Optional `frame` query key on `/compare` to rank every size and matching fork of one frame (auto-setting `top_per_frame=0` when not explicitly supplied), plus a "Compare all sizes & forks" link from `/bike`.
- **Score delta from best:** Display `Δ` from the rank #1 score (e.g., `−1.2`) alongside the total score so near-ties within fit-target uncertainty read as near-ties without altering the scoring rubric.

## Implementation Plan

1. **Slice 1 — Catalog fork-scope audit & data model (`internal/catalog`)**
   - Audit all 18 frame source records (`internal/catalog/frame_*.md`) to populate `StockForks` and explicit supported classes, documenting any gaps (such as frameset-only models or missing stock forks like Esker's steel 495 or Turner's Pike 140) in each frame's `.md` record.
   - Replace implicit `standInRigidClasses` expansion with explicit supported rigid classes per frame and flag `sid_d1_110_fenrir` as a personal measured fork.
   - Add `ForkScope`, `Frame.ForkOptionsForScope`, and unit tests covering all three scopes and steerer/class boundaries.
2. **Slice 2 — `/compare` & CLI fork scenario controls (`internal/query`, `internal/web`, `cmd/bikegeo`)**
   - Add `fork_scope` and `fork` parsing and filtering to `query.ParseCompare` and `query.CatalogFramesForCompare(...)`.
   - Handle omitted non-matching frames cleanly in `compare_page.go` and `compare.html` (scope bar summary, `<select>` controls, invalid-field error echoing).
   - Update `bikegeo compare` help text, JSON metadata (echoing active `ForkScope` / `ForkFilter`), and browserless `httptest` + CLI tests.
3. **Slice 3 — Comparison clarity (optional, per T01-4)**
   - Add `frame=<id>` filter on `/compare` and link from `/bike`.
   - Add score delta (`−X.X`) display in the `/compare` table.

## Open issues

- `T01-1` (`awaiting Matt`): Default `fork_scope` on bare `/compare` (`stock`, `stock_class`, or `supported`) — see [turn01.md](turn01.md#1-default-fork-scope-on-bare-compare).
- `T01-2` (`awaiting Matt`): How frameset-only frames with no factory fork (e.g., Binary Havok, Binary Kinetik) should behave under `stock` and `stock_class` — see [turn01.md](turn01.md#2-frameset-only-frames-in-stock-and-stock_class).
- `T01-3` (`awaiting Matt`): Whether Matt's measured `sid_d1_110_fenrir` should be excluded from broad sweeps and appear only when explicitly chosen via `fork=sid_d1_110_fenrir` (or on `/bike`) — see [turn01.md](turn01.md#3-personal-measured-fork-sid_d1_110_fenrir-in-broad-sweeps).
- `T01-4` (`awaiting Matt`): Whether to bundle the `frame=<id>` filter and score-delta display from `compare-fork-options.md` into this plan or defer them to a follow-on slice — see [turn01.md](turn01.md#4-scope-of-follow-on-items-from-compare-fork-optionsmd).
