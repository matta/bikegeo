# Pass 14: Supplied Rows, Tested Against the Use Cases

Fable 5.2 (high) wrote this on 2026-12-17, starting from commit `5a90d75c`. Matt asked whether pass 13's decision was a mistake, given the [design principles](../query_design_principles.md) and [use cases](../query_use_cases.md) written after it.

**Outcome:** Matt agreed to the change, and the [design](../QUERY_CLAUSES_DESIGN.md#rows-the-query-supplies) holds it. Names and the rule for overlapping records are open there.

**Weigh with care:** one author made the recommendation and wrote out the cases below. No independent reviewer has seen it.

## Verdict

[Pass 13](pass-13-supplied-rows.md) was partly a mistake. Its shape was right: records of plain values, IDs as values, part definitions apart from sag, and a loud error for a fork with no sag. But `values` can only list rows, and five *must* cases need more:

- **The usual sag for each class of fork** takes ten rows, and a new 120 mm fork breaks the query.
- **Sag across a range** takes 93 rows for the Krampus question.
- **A catalog part with one thing changed** has to be retyped in full.
- **A custom frame, varied over its angles,** takes 55 complete frames.
- **Several saddle positions at once** can't be said, because a query holds one target.

**How it went wrong:**

- **The prompt lost the question.** Matt asked for sag by class of fork. Scenario S1 became "one sag for each catalog suspension fork", which is that rule already expanded into a list, so a list looked natural.
- **Pass 13 named these cases itself.** Its section 6 says sag by travel class, long sweeps, and custom frame angles would make its answer look like a mistake. They had no priority then. All three are now *must*.

## Is the missing `FROM` the cause?

No. The evidence is in how the use cases write their SQL:

- **Every case that supplies rows redefines one input table,** as in `WITH fork AS …`, `WITH stem AS …`, or `WITH target AS …`. None changes how parts join each other. That is physics, and it is the same for every query.
- **No case has a `fork_sag` table.** Sag is a column on the fork's rows. `values.fork_sag` was a table of its own, joined by a rule the query didn't show, and only by ID. That is the part that felt ad hoc.

Describing `values` as arguments to a function would explain it better, but the five cases would still fail.

## The change

- **Adjustments:** sag, spacers, and the saddle position in one form. A record says which parts it applies to with a condition, then gives a value or a range.
- **Parts:** stated in full, or based on a catalog part with `from`.
- **Targets:** always a list, even of one.

## Each case written out

Names are placeholders. Each case shows only the keys it is about.

**The usual sag for each class of fork:** good. One record for each class.

```toml
[adjustments]
fork_sag = [
    { where = "fork.travel_mm in (100, 110)", sag_pct = 15 },
    { where = "fork.travel_mm = 120", sag_pct = 20 },
    { where = "fork.travel_mm = 130", sag_pct = 25 },
]
```

**One fork at several sags:** a little awkward. The fork is named in the filter and in each record.

```toml
filter = ["fork.id = 'sid_d1_110'"]

[adjustments]
fork_sag = [{ sag_pct = 15 }, { sag_pct = 20 }]
```

Here `where` can be left out, because the filter already leaves one fork. Beside other forks, each record needs `where = "fork.id = 'sid_d1_110'"`.

**Sag across a range:** good. One record instead of 93.

```toml
filter = [
    "frame.id = 'surly-krampus'",
    "fork.id in ('sid_d1_100', 'sid_d1_110', 'sid_d1_120')",
]

[adjustments]
fork_sag = [{ sag_range_pct = { from = 5, to = 35, step = 1 } }]
```

**Several sags on a seatpost:** good, with one record for each pair of numbers. The product doesn't offer it, because the Redshift's sag is fixed.

```toml
[adjustments]
seatpost_sag = [
    { where = "seatpost.id = 'redshift_shockstop_pro'", sag_along_shaft_mm = <along_1>, sag_rearward_mm = <rearward_1> },
    { where = "seatpost.id = 'redshift_shockstop_pro'", sag_along_shaft_mm = <along_2>, sag_rearward_mm = <rearward_2> },
]
```

**A different fork or sag on each frame:** works, but each sag is written twice, once to supply it and once to pair it with a frame.

```toml
filter = ["(frame.id = 'surly-krampus' and fork.id = 'sid_d1_120') or (frame.id = 'sklar-pbj' and fork.id = 'sid_d1_110')"]

[adjustments]
fork_sag = [
    { where = "fork.id = 'sid_d1_120'", sag_pct = 20 },
    { where = "fork.id = 'sid_d1_110'", sag_pct = 15 },
]
```

With one sag for each fork, as here, the filter needs no sag. Trying one fork at 15% on one frame and 20% on another needs `fork.sag_pct` in the filter too.

**A part that isn't in the catalog:** good.

```toml
[parts]
stem = [{ id = "my_stem", length_mm = 65, angle_deg = -8 }]
```

**A catalog part with one thing changed:** good.

```toml
[parts]
fork = [{ id = "sid_51", from = "sid_d1_110", offset_mm = 51 }]
```

**A custom frame, varied over its angles:** short, but not settled.

```toml
[[parts.frame_size]]
id = "seven_sweep"
from = "seven-custom-rev2"
seat_tube_angle_range_deg = { from = 71, to = 76, step = 0.5 }
head_tube_angle_range_deg = { from = 66, to = 70, step = 1 }
```

`from` keeps every other charted dimension. The Rev 2 drawing gives effective top tube and not reach ([frames.toml](../../data/frames.toml)), so here a new seat tube angle moves the reach. Whether that is the question Matt means to ask is open.

**Every flip chip position:** not affected. A chip's positions are configurations of a catalog frame, told apart by a column, as a fork's offsets are.

**Several saddle positions at once:** works, but Matt thinks of the positions as an angle about the bottom bracket, and targets are entered as X and Y. Entering them as an angle is a separate Deferred Follow-Up in [DESIGN.md](../DESIGN.md).

```toml
[[target]]
name = "455 mm"
hands = "coupled"
brp = { x_mm = <x at 455 mm>, y_mm = <y at 455 mm> }
grip = { x_mm = 453.8, y_mm = 743 }

[[target]]
name = "460 mm"
hands = "coupled"
brp = { x_mm = -216.3, y_mm = 722.4 }
grip = { x_mm = 453.8, y_mm = 743 }
```

The numbers here are the starting query's, used as an example.

**My shortlist** and **a second option in any slot:** not affected. Both are filters.

**Works at every realistic sag:** the range is sayable. Keeping a frame because of all its rows together is still a Deferred Follow-Up.

**Does the model match my bike?** and **a new cockpit for the bike I have:** good. A stated adjustment is one record, and opening it is the same record with a range.

```toml
[adjustments]
fork_sag = [{ sag_pct = 14.5 }]
saddle_position = [{ seatpost_insertion_mm = 180, rail_offset_mm = 0 }]
spacers = [{ spacers_range_mm = { from = 0, to = 30, step = 1 } }]
```

**The bike as its maker charted it:** good. The first query's fork becomes a part stated in full.

## What was checked

A temporary test ran the sag records through the real TOML reader, decoder, and condition parser, against every catalog fork:

- The three records by travel give all 12 of the starting query's sags, with the same numbers.
- A nested range decodes.
- An unknown fork ID and a stem column in `where` are both errors that point at the spot.
- `fork.travel_mm <= 110` also matches all seven rigid entries, because their travel is 0. So the design applies sag to suspension forks only.

Not checked: parts with `from`, ranges on parts, and a list of targets. Those are judgment.

## What it overturns

- **Pass 13:** `values`, matching sag by `fork_id` alone, and the rejection of rules that assign sag by a condition (its Option F).
- **[Pass 9](pass-9-defined-parts.md), finding 2:** stated adjustments as settings. They are rows.
- **[Pass 10](pass-10-defined-parts-cost.md):** "no base part". Its objection was that overrides need a list of the dimensions that may change. `from` copies a complete definition, so it needs no list. Matt's own objection was to being made to start from a catalog part, and `from` is optional.
- **The design's rule that the spacer step is a constant.** From slice 7 the query states it.

## Costs

- **Overlapping records give a fork both sags.** A class rule at 15% and a record of 14.5% for one SID give that SID both, unless the rule excludes it.
- **Two principles conflicted with it.** Both were reworded on 2026-12-17: "Let a query bring its own data" in the [principles](../query_design_principles.md) and "No partly specified parts" in [DESIGN.md](../DESIGN.md).
- **It is more language to build.** Slice 3 needs only `fork_sag`. The rest waits for slice 7 or later, and only its shape is settled now.
