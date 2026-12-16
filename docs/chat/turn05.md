---
agent: Claude Fable 5.2
reviewed: 5d3aa7e0
stance: revise
---

## Assessment

Drop the pages now.
Keeping them, even as text boxes, costs a rewrite you would throw away, and almost nothing outside `internal/web` depends on them.
The outcome now deletes them before the rest of Phase 6a and starts the React app right after Phase 6b, ahead of Phase 7's saved scenarios.

You would have no browser UI from now until Phase 6b ends.
I recommend keeping one piece, the bike diagram, as `bikegeo bike --svg` (question 1).

## What the pages cost

**So far, about a sixth of the code churn.**
Since December 1, `internal/web` took 14,467 of the 90,172 lines added or deleted under `cmd`, `internal`, and `data`.
Two thirds of that was web tests, and 76 of 256 commits touched the package.

**Recently, much less.**
The four Phase 6a commits that changed page behavior or its code touched 2 to 30 web lines each.
So the cost ahead isn't small result fixes in every slice. It is these three things:

- **Converting to text boxes.** This replaces both forms, the links that carry a query, and the error pages, and it reworks or deletes most of the package's 109 tests. Phase 8 then deletes the result.
- **Page rules written into the query plan.** Slice 1 has a rejection check and a hidden sort order, and slice 4 has a blank-box rule. Text boxes would remove these too.
- **`/bike`'s list of alternatives.** Slice 2 rebuilds it on the new pipeline, then slice 7 takes it out of the CLI and writes a function that derives it from the page's form. Text boxes keep this work. Without pages, the slice 7 function has no user, and most of the slice 2 work can go too (question 2).

## What deleting them would break

I deleted `internal/web` in a scratch copy, stubbed out `serve`, and ran everything:

- **Build and tests:** everything else compiled. The one failing test was the import-layer check, which still lists the package.
- **Dead code:** four small functions lost their last caller: `WheelLabel`, `AllStatuses`, `CompareEntryURL`, and `BikeEntryURL`. The tool can miss unused methods, and a few on `query.Bike` and `query.ResolvedBike` are also used only by the pages.
- **Test coverage:** about 22 statements outside `internal/web` are run only by its tests. Most build links between pages. This shows what the tests run, not everything they check.

Three things need care when the pages go:

- **Facts only the pages show.** These are the comparison with the published chart, the sliding-dropout note, and the thin-margin warnings. List them in the Phase 8 plan with the last commit that has the pages. Adding them to the CLI readout can wait until the React app needs them.
- **A speed target.** Phase 6a's 100 ms target for one bike is measured by a page benchmark, so `internal/query` needs its own.
- **References to the pages.** `README.md`, `Makefile`, `docs/TESTING.md`, the ingest-frame skill, `.claude/launch.json`, and comments in the starting query files mention them.

Deleting the pages first also makes the next step smaller: 23 of the 105 lines that mention the dotted-string functions are in `internal/web`.

## When the React app starts

Turn 4 had the API arriving at the end of Phase 6b or in Phase 7, and React in Phase 8.
With no pages in the meantime, I moved both to right after Phase 6b.
By then the query and result formats have settled, and a comparison table, one bike's readout, and a diagram don't need saved scenarios.
Phase 7 may still change some row fields, and the generated TypeScript types will show where the app has to follow.

Starting earlier, during Phase 6a, would mean updating the app each time a slice changes the query, which is the cost we are trying to avoid.

## Questions for Matt

### 1. Should the diagram survive as `bikegeo bike --svg`?

Deleting the pages removes the only picture of a bike.
The diagram code needs little from the pages: the zoom choice, the links between zooms, and two number-formatting helpers.
It would move to its own package, its drawing markup would come out of the `/bike` template, and the CLI would write an SVG file you open in a browser.

**Recommendation:** keep it. The API needs the same separation later, so the work isn't wasted, and you can still look at a bike during the query work. Deleting it is the faster choice today, but you would have no picture until the React app starts, and the code would then have to be restored and caught up with Phase 6a and 6b's changes.

<!-- Your response here. -->

Yes, keep it.

### 2. Should `bikegeo bike` lose its list of alternatives in slice 2 instead of slice 7?

Today `bikegeo bike` reports the bike you asked for plus the five best stem and spacer combinations for it.
The plan already removes that list in slice 7, because a `compare` query will answer the same question.
Removing it in slice 2 skips moving it to the new pipeline, a small starting file for its order, and a temporary test of the new list against the old.

The loss is temporary but real: until `compare` gains filters and free grouping in slices 3 and 4, no command lists several cockpits for one chosen frame.
Asking that about one exact build, or with a hand target and no saddle target, waits for slices 6 and 7.
Some tests read the list today and would need another source. I haven't tried that conversion.

**Recommendation:** remove it in slice 2, unless you or your agents expect to use that list in the next few slices. Keeping it means doing the slice 2 work as planned and deleting it in slice 7.

<!-- Your response here. -->

Agreed.

### General feedback

<!-- Overall reaction, steering, or what the next turn should focus on. -->
