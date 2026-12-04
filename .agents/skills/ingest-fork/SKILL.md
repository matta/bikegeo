---
name: ingest-fork
description: Add or change a fork model or variant in the catalog (internal/catalog/forks.go) — record its dimensions and their sources in a fork source record, transcribe the published axle-to-crown and offset, register it in Forks(), update the fork-count pins, and pass make pre-commit.
---

# Fork ingestion

Forks live in `internal/catalog/forks.go`. Their dimensions and sources live in source records beside it: `fork_<maker>_<model>.md`, or `forks_rigid.md` for rigid forks. Archived drawings go in `internal/catalog/sources/`.

## Rules

1. **Published numbers are ground truth.** Transcribe axle-to-crown (A2C) and offset exactly as the manufacturer prints them. Never nudge one to make a frame's chart consistency pass.
2. **Record every combination.** For each fork in the record, give the catalog ID when there is one, the model year or model code, wheel size, travel, A2C and offset.
3. **Cite each combination.** Link the manufacturer's drawing or specification page, with page number, for every A2C and offset pair. Archive the file in `sources/` and record its fetch date and SHA-256.
4. **Workshop measurements are dated readings.** For a measured fork, link the dated reading and state its endpoints (for example, axle center to crown race seat, parallel to the steering axis) and the fork's load state when measured. A fork variant has one static length, `StaticA2cMm`, chosen at ingestion: geometry places the fork at it and frame limits judge it by it. When a measured length is chosen over the maker's, put the measured length there, record the maker's figure and the reason for the choice in the source record, and read the value from its `internal/measurements` session so it is written once.
5. **Label what isn't published.** Mark estimates, assumptions and gaps in the source record: an unverified generation, an unknown source, a carried-over value. In `forks.go`, end each fork with a provenance comment (published, catalog, or measured) naming its record.
6. **Live manufacturer sites first.** Use archived pages only when no live source exists.

## Recipe

1. **Gather and write the record.** Collect every A2C and offset the drawing prints, by travel and wheel size, and the steerer, axle and tire clearance. Record them all, including combinations the catalog doesn't carry, then add a section mapping catalog IDs to the rows they use. `fork_fox_34.md` is a model for a published fork; `fork_rockshox_sid.md` shows a measured specimen.
2. **Add the fork.** Declare it in the `forks.go` model list, then add it to `Forks()` in catalog order: rigid forks by class, then suspension forks by travel. A rigid fork needs a `RigidClass`; a suspension fork needs `Travel` and `RigidClassNone`. Keep variants strictly ascending. Adding a variant to an existing model changes its `VariantID`s from bare `ID` to `<ID>-<A2C>x<Rake>`; search for the old ID.
3. **Update the pins.** The fork count appears in the `forks.go` comments, `TestForks`, and the web tests. Change them to the new count.
4. **Check the effect on frames.** Every frame whose steerer, travel or rigid class and `ForkLimits` admit the fork now offers it, so rankings can change. Run `make pre-commit` and explain any changed expected output before accepting it.
