# Query Language Use Cases

**Status:** Draft. Matt has set the priorities. A case marked *not set* is waiting for his.

This is the companion to [Query Language Design Principles](query_design_principles.md). The principles say what a good design looks like. This document lists the questions the language should be able to answer, so that a design can be tested against real questions instead of ones chosen to suit it.

## How to use this list

- **Write a proposed key or clause out in full for every case it touches,** then say which cases it makes long, awkward, or impossible.
- **A case stays on the list when a design handles it badly.** That is the case doing its job. Only Matt drops a case or changes its priority.
- **Add a case when a real question comes up** that isn't here, before designing for it.

Each case opens with the question. Text in quotation marks is Matt's own words, and the rest is paraphrased. Then it gives:

- **Source:** where the question came from. *Asked* means Matt asked it or described wanting it. *Plausible* means a review or a design document raised it.
- **Tests:** what a design must be able to say.
- **Priority:** for Matt to set. *Must* means a query-language design that can't express the case cleanly without redesign is rejected (it is a language-design requirement, not a commitment to build every feature in the current phase), *should* means a poor fit needs a reason, and *no* means it carries no weight.

## How to read the SQL

The SQL is BigQuery's. It pins down what each question means to someone who knows SQL. It is not a proposed syntax, and a design may say the same thing another way.

- **`setup`** has one row for every way to build a bike: one part for each slot, a spacer stack, and the figures computed from them. Each part is a struct, so `fork.id` is a field of the row's fork.
- **The part tables** (`frame_size`, `fork`, `stem`, and so on) are the catalog's lists. `setup` is built from them.
- **A `WITH` table named after a part table replaces it.** Those cases are about which rows exist, so they show only that table. Read `setup` as built from the new one.
- **Every fork row in `setup` is at one sag.** A rigid fork has 0 mm of travel and 0% sag.
- **Target and settings are left out** unless the case is about them. Columns the program doesn't have yet are made up.

## Where the rows come from

### The usual sag for each class of fork

"For each fork, I'd choose a single sag value by class (e.g. 100mm XC forks get one sag, 120mm XC forks get another, 130mm trail forks get another)."

- **Source:** asked, 2026-11-23. The starting compare query uses these values today.
- **Tests:** stating a fact about a class of parts once, so that a fork added to the catalog later is covered.
- **Priority:** must

```sql
WITH fork AS (
  SELECT f.*, s.sag_pct
  FROM fork AS f
  JOIN UNNEST([
    STRUCT(0 AS travel_mm, 0 AS sag_pct),
    (100, 15), (110, 15), (120, 20), (130, 25)
  ]) AS s USING (travel_mm)
)
```

### One fork at several sags

My SID at 110 mm, at both 15% and 20%.

- **Source:** asked, 2026-12-15: "several sags per fork from the start".
- **Tests:** one part giving several rows that differ in one adjustment.
- **Priority:** must

```sql
WITH fork AS (
  SELECT f.*, sag_pct
  FROM fork AS f CROSS JOIN UNNEST([15, 20]) AS sag_pct
  WHERE f.id = 'sid_d1_110'
)
```

### Sag across a range

"I'd like to characterize the SID D1 sag values that the Surly Krampus works well with, and for each, what the cockpit looks like."

- **Source:** asked, for the Krampus and again for the Sklar PBJ, in [FRAME_DECISION.md](FRAME_DECISION.md#3-consider-surly-krampus). The Krampus answer tried three fork travels at every whole percent from 5% to 35%.
- **Tests:** a range of values written as a range. Listed one by one, the Krampus answer takes 93 rows.
- **Priority:** must

```sql
WITH fork AS (
  SELECT f.*, sag_pct
  FROM fork AS f CROSS JOIN UNNEST(GENERATE_ARRAY(5, 35)) AS sag_pct
  WHERE f.id IN ('sid_d1_100', 'sid_d1_110', 'sid_d1_120')
)
```

### Several sags on a seatpost

My Redshift seatpost at two different sags.

- **Source:** plausible. [Pass 13](query-clauses-review/pass-13-supplied-rows.md) used seatpost sag as a case. Matt ruled on 2026-12-10 that the Redshift has a fixed sag, so the product offers no way to try several, and no product feature should. He wants the *language* to say it anyway, should the catalog model ever express it. So the language must not treat sag as something only a fork has.
- **Tests:** several rows from one part that differ in a rider-dependent fact, written the same way as for a fork. A seatpost's sag is two numbers that only make sense together, along the shaft and rearward, so a design that handles a fork's single percentage may still fail here. The columns are made up.
- **Priority:** should

```sql
WITH seatpost AS (
  SELECT p.*, sag.sag_along_shaft_mm, sag.sag_rearward_mm
  FROM seatpost AS p
  CROSS JOIN UNNEST([STRUCT(<along_1> AS sag_along_shaft_mm, <rearward_1> AS sag_rearward_mm), (<along_2>, <rearward_2>)]) AS sag
  WHERE p.id = 'redshift_shockstop_pro'
)
```

### A different fork or sag on each frame

"I want to be able to say things like 'SID 110mm travel at 15% sag ---OR--- SID 120mm travel at 20% sag' or in the extreme case, run the SID 120mm on this frame, and the SID 110mm on another frame, etc."

- **Source:** asked, 2026-12-15.
- **Tests:** choosing combinations, not only a list for each slot.
- **Priority:** must

```sql
SELECT * FROM setup
WHERE (frame.id = 'surly-krampus' AND fork.id = 'sid_d1_120' AND fork.sag_pct = 20)
   OR (frame.id = 'sklar-pbj' AND fork.id = 'sid_d1_110' AND fork.sag_pct = 15)
```

### A part that isn't in the catalog

This fork, at the length I measured. Or a 65 mm stem at −8°, whoever makes it.

- **Source:** asked, 2026-12-14. A feature that lets someone play with stem length or angle should be able to state the stem directly, not pick a catalog stem and modify it. A query that defines every part it uses should not need the catalog at all.
- **Tests:** a new part stated by its dimensions, in any slot, alone or beside the catalog's parts.
- **Priority:** must

```sql
WITH stem AS (
  SELECT id, length_mm, angle_deg FROM stem
  UNION ALL
  SELECT 'my_stem', 65, -8
)
```

### A catalog part with one thing changed

My SID, but with a 51 mm offset.

- **Source:** plausible. Surly lists a 51 mm offset for suspension forks on the Krampus, and Matt's SID has 44 mm. The answer in [FRAME_DECISION.md](FRAME_DECISION.md#3-consider-surly-krampus) left that difference out.
- **Tests:** deriving a new part from an existing one. The principles currently say a supplied part is defined in full, so this case asks whether that rule is right.
- **Priority:** must

```sql
WITH fork AS (
  SELECT * FROM fork
  UNION ALL
  SELECT * REPLACE ('sid_d1_110_long_offset' AS id, 51 AS offset_mm)
  FROM fork WHERE id = 'sid_d1_110'
)
```

### A custom frame, varied over its angles

What seat tube and head tube angles should a custom frame have?

- **Source:** asked as a future direction, 2026-12-07: "solving for optimal seat tube angles, head tube angles, tweaking geometry". Parametric frame optimization is a Deferred Follow-Up in [DESIGN.md](DESIGN.md). The frame decision also found that a custom Seven needs a slacker seat tube than the Rev 2 drawing.
- **Tests:** two generated ranges applied to one starting part. Written as complete frames, this example is 55 rows that differ in two fields. It also has to say which other dimensions stay fixed as an angle changes, which SQL doesn't settle.
- **Priority:** must

```sql
WITH frame_size AS (
  SELECT f.* REPLACE (
    seat_angle AS seat_tube_angle_deg,
    head_angle AS head_tube_angle_deg
  )
  FROM frame_size AS f
  CROSS JOIN UNNEST(GENERATE_ARRAY(71, 76, 0.5)) AS seat_angle
  CROSS JOIN UNNEST(GENERATE_ARRAY(66, 70)) AS head_angle
  WHERE f.id = 'seven-custom-rev2'
)
```

### Every flip chip position

Which chip position suits me best on each frame? On a frame with two chips, which combination?

- **Source:** asked, 2026-12-17, as a stress test for the language. Matt said on 2026-12-10 that chips belong with the frame and are no different from other part changes. The catalog doesn't model chips yet. It lists two of the Fenrir's positions as separate frames, and [DESIGN.md](DESIGN.md) defers anything more.
- **Tests:**
  - Choosing among one part's own configurations, when most frames have none. Frames without a chip must stay in the result.
  - Dimensions that change together. The Fenrir's rear position changes its chainstay, BB drop, reach, stack, and both angles, so separate ranges for each dimension would invent frames that don't exist.
  - Telling positions apart by a column. Grouping by frame then picks the best position, and grouping by frame and position keeps them all.
  - Combining two chips on one frame, and chips on two parts. The Fenrir's Lithic fork has a chip of its own.
- **Priority:** should

```sql
WITH frame_size AS (
  SELECT f.* REPLACE (
    COALESCE(c.reach_mm, f.reach_mm) AS reach_mm,
    COALESCE(c.chainstay_mm, f.chainstay_mm) AS chainstay_mm
    -- and the same for every other dimension the chip changes
  ), c.position AS chip_position
  FROM frame_size AS f LEFT JOIN UNNEST(f.chip_charts) AS c
)
SELECT * FROM setup
QUALIFY ROW_NUMBER() OVER (
  PARTITION BY frame.id, size.name ORDER BY grip_miss_ratio) = 1
```

`chip_charts` is made up: a list on each frame size with one complete chart per position. For a frame with two chips, it would hold one chart per combination. A design could instead build the combinations from each chip, but it would then have to say how their effects on the frame add up.

### Several saddle positions at once

Which frames work at my 455 mm and 460 mm saddle positions, and how does each setup change between them?

- **Source:** asked. Both positions come from ride tests, and [FRAME_DECISION.md](FRAME_DECISION.md#6-suggest-next-avenues-of-investigations) narrows frames by them.
- **Tests:** alternatives that belong to no part. One position and two should be written the same way. A fore-aft move is an angle about the bottom bracket at a constant BRP height.
- **Priority:** must

```sql
WITH target AS (
  SELECT * FROM UNNEST([
    STRUCT('455 mm' AS trial, 0.38 AS saddle_angle_delta_deg),
    ('460 mm', 0.0)
  ])
)
```

### My shortlist

Only the Krampus XL, the 926f S 63cm, and the ECR XL.

- **Source:** plausible. The frame decision ended with a list like this. A list of parts Matt owns is the same question.
- **Tests:** a short list of pairs that narrows the result. In SQL, a supplied table can do this as easily as it adds rows.
- **Priority:** must

```sql
SELECT * FROM setup
WHERE (frame.id, size.name) IN (
  ('surly-krampus', 'XL'), ('seven-expedition-926f', 'S 63cm'), ('surly-ecr', 'XL')
)
```

### A second option in any slot

Compare two handlebars, or a second saddle, or a lower cup with a different stack.

- **Source:** asked, 2026-12-14: "not something where I'll have to revisit the query engine just to add a second handlebar, or experiment with different saddles".
- **Tests:** every slot working the same way, with no engine change when the catalog grows.
- **Priority:** must

```sql
SELECT * FROM setup
WHERE handlebar.id IN ('my_bar', 'other_bar') AND lower_cup.stack_mm <= 12
```

## Which setups to keep

### My parts on other frames

Holding my seatpost and my SID at 110 mm fixed, which frames fit?

- **Source:** asked, in [compare-fork-options.md](compare-fork-options.md#use-cases) and the frame decision.
- **Tests:** fixing some slots and leaving the rest open.
- **Priority:** must

```sql
SELECT * FROM setup
WHERE seatpost.id = 'redshift_shockstop_pro'
  AND fork.id = 'sid_d1_110'
  AND status = 'reached'
```

### A kind of part, not a particular one

Any rigid fork, or my SID. Or any post with no setback, for "riders that require a zero offset post (e.g. a dropper post)".

- **Source:** asked, for the fork in the frame decision and for the post on 2026-11-23.
- **Tests:** choosing parts by what they are, with "or" across different columns.
- **Priority:** must

```sql
SELECT * FROM setup
WHERE (fork.kind = 'rigid' OR fork.id = 'sid_d1_110')
  AND seatpost.setback_mm = 0
```

### Room left to adjust

"I can live with 10-20mm of spacers, but with a max of 40 I don't want a frame that forces me to use 40mm of spacers on day one. Same for seat fore/aft."

- **Source:** asked, 2026-11-14.
- **Tests:** conditions on parts, adjustments, and computed figures together.
- **Priority:** must

```sql
SELECT * FROM setup
WHERE status = 'reached'
  AND spacers_mm <= 20
  AND stem.length_mm BETWEEN 60 AND 90
  AND rail_room_min_mm >= 5
```

### Near misses

No realistic SID setting works on the Sklar PBJ. How far off is each one?

- **Source:** asked, in [FRAME_DECISION.md](FRAME_DECISION.md#4-consider-sklar-pbj).
- **Tests:** setups that miss the fit staying visible, with the size of the miss.
- **Priority:** must

```sql
SELECT * FROM setup
WHERE frame.id = 'sklar-pbj' AND fork.id = 'sid_d1_110' AND status <> 'reached'
ORDER BY brp_angle_miss_magnitude_deg
```

### Forks sold with the frame

Compare these frames as complete bikes, each with a fork its maker sells on it.

- **Source:** asked, in [compare-fork-options.md](compare-fork-options.md). Deferred until the sales facts are gathered.
- **Tests:** a condition on a fact about two parts together.
- **Priority:** must

```sql
SELECT * FROM setup
WHERE EXISTS (
  SELECT 1 FROM sold_together AS s
  WHERE s.frame_id = setup.frame.id AND s.fork_id = setup.fork.id
)
```

## Which setups come first

### Each frame's best few

What is each frame's best setup? What are each frame and size's best two forks?

- **Source:** the first is asked, and is the starting compare query. The second is plausible, from the clause design.
- **Tests:** keeping the best of each group, and then limiting each larger group. The query states what "best" means.
- **Priority:** must

```sql
WITH best_per_fork AS (
  SELECT * FROM setup
  QUALIFY ROW_NUMBER() OVER (
    PARTITION BY frame.id, size.name, fork.id ORDER BY grip_miss_ratio) = 1
)
SELECT * FROM best_per_fork
QUALIFY ROW_NUMBER() OVER (
  PARTITION BY frame.id, size.name ORDER BY grip_miss_ratio) <= 2
```

### Which seatpost each frame needs

Which post does each frame need to reach the fit?

- **Source:** asked, 2026-11-23, along with a way to fix every frame to one post. All three saved `v2` scenarios ask it.
- **Tests:** grouping by any slot, with no slot special.
- **Priority:** must

```sql
SELECT * FROM setup
WHERE status = 'reached'
QUALIFY ROW_NUMBER() OVER (
  PARTITION BY frame.id, size.name, seatpost.id ORDER BY grip_miss_ratio) = 1
```

### Closest to the middle

"All things equal, I'd rather pick a bike that uses a stem in the middle of the possible reasonable values." "What builds would put the saddle on the center of its rails?"

- **Source:** asked, 2026-11-14 and 2026-12-05.
- **Tests:** ordering by distance from a value, which takes arithmetic or a suitable column.
- **Priority:** must

```sql
SELECT * FROM setup
WHERE status = 'reached'
ORDER BY ABS(rail_room_forward_mm - rail_room_back_mm), ABS(stem.length_mm - 75)
```

### Most like my bike

Among the frames that fit, which handle most like my Fenrir?

- **Source:** asked, in the handling part of [FRAME_DECISION.md](FRAME_DECISION.md#6-suggest-next-avenues-of-investigations).
- **Tests:** measuring every row against one named row, without adding that row to the result or removing any.
- **Priority:** must

```sql
WITH mine AS (
  SELECT trail_mm, bb_drop_mm FROM setup
  WHERE frame.id = 'otso-fenrir-stainless-rear' AND size.name = 'L'
    AND fork.id = 'sid_d1_110'
  LIMIT 1
)
SELECT setup.* FROM setup CROSS JOIN mine
WHERE setup.status = 'reached'
ORDER BY ABS(setup.trail_mm - mine.trail_mm), ABS(setup.bb_drop_mm - mine.bb_drop_mm)
```

## Questions about several setups together

No filter on one row can answer these.

### Works both ways

Which frame sizes fit with both a rigid fork and a SID?

- **Source:** asked, as a gate in the frame decision. A Deferred Follow-Up in [DESIGN.md](DESIGN.md). "Covers both 455 and 460 mm" is the same question about saddle positions.
- **Tests:** keeping a group because of what its rows show together.
- **Priority:** must

```sql
SELECT frame.id, size.name FROM setup
WHERE status = 'reached'
GROUP BY frame.id, size.name
HAVING LOGICAL_OR(fork.kind = 'rigid')
   AND LOGICAL_OR(fork.id IN ('sid_d1_100', 'sid_d1_110', 'sid_d1_120'))
```

### Works at every realistic sag

Which frames fit my SID anywhere from 15% to 25% sag?

- **Source:** plausible. The frame decision treats 15% to 25% as the realistic range and asks which parts of it work.
- **Tests:** the same as above, but for every value in a range, so it also needs the range.
- **Priority:** must

```sql
WITH fork AS (
  SELECT f.*, sag_pct
  FROM fork AS f CROSS JOIN UNNEST(GENERATE_ARRAY(15, 25)) AS sag_pct
  WHERE f.id = 'sid_d1_110'
)
SELECT frame.id, size.name FROM setup
WHERE status = 'reached'
GROUP BY frame.id, size.name
HAVING COUNT(DISTINCT fork.sag_pct) = 11
```

### What the cockpits look like

"What characterizes the stems that I would likely use on that frame? What spacer+stem combos are most likely?"

- **Source:** asked, 2026-12-05. The Krampus answer reports how many stem and spacer stacks pass at each sag, and their stem lengths.
- **Tests:** summarizing the matching rows. This differs from counting the rows a query left out, which the principles rule out without a real need.
- **Priority:** should

```sql
SELECT fork.id, fork.sag_pct,
  COUNT(*) AS stacks, MIN(stem.length_mm) AS shortest, MAX(stem.length_mm) AS longest
FROM setup
WHERE frame.id = 'surly-krampus' AND size.name = 'XL' AND status = 'reached'
GROUP BY fork.id, fork.sag_pct
```

## One bike

### Does the model match my bike?

"I'd like to be able to verify that an Otso Fenrir Large matches my desired BRP and HB using a drop best seat post and the same cockpit setup, fork, etc." that Matt rides.

- **Source:** asked, 2026-12-02.
- **Tests:** stating every part and adjustment, then reading the misses. Nothing may be fitted behind the reader's back.
- **Priority:** must

```sql
SELECT brp_angle_miss_magnitude_deg, brp_height_miss_magnitude_mm, grip_miss_distance_mm
FROM setup
WHERE frame.id = 'otso-fenrir-stainless-rear' AND size.name = 'L'
  AND fork.id = 'sid_d1_110' AND fork.sag_pct = 14.5
  AND seatpost.id = 'redshift_shockstop_pro_drop_best'
  AND seatpost_insertion_mm = 180 AND rail_offset_mm = 0
  AND stem.length_mm = 110 AND spacers_mm = 15
```

The adjustments and stem here are only examples. [RIDER_FIT.md](RIDER_FIT.md) holds the measured ones.

### A new cockpit for the bike I have

With my saddle where it is, which stem and spacers put my hands on target? "What if I wanted to raise the stack 2cm?"

- **Source:** asked, 2026-12-05 for the raised stack. The first part comes from a design review.
- **Tests:** one bike with a single slot opened, and the same query run again with a moved target. It should read as a narrower version of the many-bike query.
- **Priority:** must

```sql
SELECT stem.id, spacers_mm, grip_miss_ratio FROM setup
WHERE frame.id = 'otso-fenrir-stainless-rear' AND size.name = 'L'
  AND fork.id = 'sid_d1_110'
  AND seatpost_insertion_mm = 180 AND rail_offset_mm = 0
ORDER BY grip_miss_ratio
LIMIT 5
```

### The bike as its maker charted it

Show me this frame with the parts its geometry chart was drawn with.

- **Source:** asked, 2026-12-14. Matt doesn't want a dedicated feature for it. He described the general answer: one query returns the charted parts, and a second query is given them as supplied parts.
- **Tests:** a part read out of one query's result and supplied to the next without the caller retyping its dimensions. It depends on "A part that isn't in the catalog". Which columns identify the charted parts is made up here.
- **Priority:** should

```sql
-- First query: the fork the chart implies.
SELECT charted_fork.axle_to_crown_mm, charted_fork.offset_mm FROM frame_size
WHERE frame.id = 'otso-fenrir-stainless-rear' AND size.name = 'L'

-- Second query: those values supplied as the fork.
WITH fork AS (
  SELECT 'charted', <axle_to_crown_mm from the first result>, <offset_mm from the first result>
)
SELECT * FROM setup
WHERE frame.id = 'otso-fenrir-stainless-rear' AND size.name = 'L'
```

## Answered another way

These are real questions that the query language doesn't have to answer itself.

- **How much of the neighborhood around my fit does each frame cover?** `bikegeo coverage` answers it with its own calculation, because it counts fits across many targets. It shares the filter.
- **Which frame should I buy?** An answer like those in [FRAME_DECISION.md](FRAME_DECISION.md) takes several queries and some analysis. The language supplies the rows, and no key should exist for a single question like this.

## Out of bounds

A design earns nothing by supporting these.

- **Solving for saddle tilt or handlebar roll.** Matt ruled on 2026-12-06 that these depend on how the saddle and bar feel, which the model can't express.
- **Searching names by text or pattern, prices, and stock.** No recorded question needs them, and the catalog has no price or stock facts.
