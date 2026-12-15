# Proposal: Query-Defined Parts in Place of `vary`

This proposal answers synthesis Open Question 7 (`vary`) by removing `vary` rather than defining it. It is derived from the query model, not from today's pages. A section at the end says what the pages and CLI commands become as consumers.

Read it alongside `docs/QUERY_CLAUSES_DESIGN.md` (the design), `HANDOFF.md` (decisions so far), and AGENTS.md's "Queries and Readouts".

## The problem `vary` solves

- **What is asked.** "This build, but try every stem" and "this build, but try every stem and every fork" are the questions `/bike`'s list answers today (`internal/query/bike.go:720-745`, `settings.fork_options`).
- **Why the design added `vary`.** Alternatives Considered (Q9) rejected expressing that list as an ordinary filtered table query for one reason: the build can hold parts the catalog lacks, and a filter can only keep rows that exist. `vary` was added as a second row source: each slot is fixed to the build's part unless the query opens it.
- **Why that is a problem.** AGENTS.md says rows are "the candidates the catalog offers; no key selects them". `vary` selects rows, fits none of the six roles, and gives every build part key a second role (synthesis M6). Its four boundary cases (unset, empty, frame or size, no grip target) each need their own ruling.

## First principles

The query model is SQL's. In SQL, when the rows you need are not in a table, you do not add a clause kind; you supply them as data (`VALUES`, a CTE, a temporary table) and select with `WHERE`. Applied here:

1. **The table is every compatible combination of the available options, one per slot, plus a spacer stack.** The available options in a slot are the catalog's, plus any the query itself defines.
2. **Every selection is a filter.** Fixing a slot to one part is an include filter naming it. Leaving a slot open is having no filter on it.
3. **A single build is a query that selects one combination.** It fixes every slot. Its answer is one row, and the one-option rule (adopted under Open Question 6) is that same idea applied where a slot has only one option.
4. **Alternatives to a build are the same query with some filters removed.** There is no "relative to the build" operator in the language. Each query is self-contained.

AGENTS.md's Rows bullet would then read, in general terms: "the candidates the catalog offers, plus any parts the query defines; no key selects them." The six roles are unchanged.

## Defined parts

- **What one is.** A part a query declares in a slot, with a query-local ID, built by the same validating constructors as a catalog part of that slot. It joins that slot's options for that query only.
- **Derived definitions.** Most real cases are a catalog part with one measured dimension changed, so a definition may name a catalog part as its base and override listed dimensions, such as "fork `x` at 541 mm axle-to-crown" or "the cup this frame and fork take, at 8 mm stack". Today's `build.fork_a2c_mm` and `build.lower_cup_mm` become shorthand for such a definition.
- **Compatibility.** A defined part obeys the same join conditions as a catalog one: a defined fork is offered where its base fork is offered, and a defined cup where its standard fits.
- **IDs.** Query-local IDs share each slot's namespace with the catalog and must not collide with a catalog ID. Row readouts name defined parts by these IDs and echo each definition, so a row is reproducible from its query.
- **Per-part settings.** A setting keyed by part ID, such as fork sag, applies to a defined fork by its own ID.
- **Product or generic.** Open: a defined variant of a product fork is that product, measured differently. It could inherit its base's value, or carry a third value.

## Spacer stacks and entered adjustments

- **The spacer stack is a row dimension whose options are a grid** (`catalog.SpacerStepMm` up to a maximum). A build with an off-grid stack defines that stack as an option, exactly as it defines a fork.
- **Seatpost insertion and rail offset are not dimensions.** They are fitted when the query has a BRP target. Without one, an entered value is a setting: it changes how every row is computed. Unset, it takes today's rule (insertion midpoint, zero offset), which is a stated rule, not a choice among options.

## The chart basis

The basis fork is not one part. `catalog.Frame` documents that the basis fork and basis lower cup are what the published chart was drawn with, that they may not be physical (a sagged suspension axle-to-crown, a 0 mm cup), and that a basis build uses the published chainstay (`Frame.ChartFrame`) where every other build uses the installed one (`Frame.InstalledDims`, sliding dropouts at their rearmost). So "basis" fixes three things at once: frame dimensions, fork, and cup. As three independent choices they are inputs that must secretly agree.

First-principles options:

- **A. The basis is a frameset option.** A frame size offers two framesets: as installed, and as charted. The charted one carries its own fork and cup, so the fork and cup slots each have exactly that one option there. This is a join condition, like a frame offering its forks. Queries that don't want it filter it out. The cost is that every unfiltered table query gains basis rows unless the starting queries exclude them.
- **B. The basis is a defined frameset.** A query defines it explicitly by naming the frame and size, and the definition supplies all three parts together. It never appears unless asked for. The cost is that the definition kind is a frameset, not a part, which is a second kind of definition.
- **C. The basis is outside the query model.** It is a chart-inspection view, not a build, and the table never holds it. The cost is that today's "rank cockpits on the basis fork" stops being expressible.

This proposal does not pick one. B fits "rows only when asked for" and keeps the catalog table physical. A fits "frame must not stay special" best.

## What changes for consumers

- **`bike` (one build).** A query that fixes every slot, with defined parts where needed. Its readout is one row with its full placement. The one-option rule supplies slots it leaves unset.
- **Alternatives to a build.** Any table query: the build's filters minus the slots to open, plus the same part definitions. The CLI states it in full; an agent writes the filters it wants.
- **The `/bike` page.** It shows a build and a list of alternatives. Both are queries the page derives from its form: today's fork-options control chooses which of the build's filters the list query drops. That derivation is a function in the query layer, called by the page, so the web handler stays free of domain logic. Whether the page's URL holds the two queries or the form state they derive from is a page decision for phase 8. In this phase the page must render as today.
- **CLI `bike`'s ranked list.** Today `bikegeo bike` returns the build and its ranked alternatives in one readout. Under this proposal those are two queries. Either the `bike` readout keeps a list section that runs a second, explicitly stated table query, or agents run the table query themselves. Open.
- **`/compare` and `coverage`.** Unchanged in meaning; they gain the ability to include defined parts.

## Effects on decisions already made

- **One-option rule (Open Question 6).** Unchanged, and now the general reason a single build needs no key for a single-option slot.
- **Part filters on every slot.** Unchanged, and the M6 counterexample (a filter excluding the build's own stem) disappears: there are no unvaried slots, only filters.
- **An emptied list gives no rows.** Unchanged.
- **Row cap.** Unchanged.
- **Design slice 7** (`/bike`'s `vary`) becomes "defined parts and the alternatives query", and the Alternatives Considered entry for Q9 is rewritten, since its one reason no longer holds.

## Costs

- **A new concept: parts defined by the query,** with a shape, validation, ID rules, and readout echoes. v2's scenarios had no such concept (`v2/crates/analysis/src/scenario.rs`, `Scenario`), so this is not a port.
- **The basis needs a decision** among A, B, and C.
- **Defining parts by override** needs a list of overridable dimensions per slot. Today only fork axle-to-crown and cup stack are overridden.
- **Migration:** `settings.fork_options` retires; `build.fork_a2c_mm` and `build.lower_cup_mm` keep their spelling as shorthand or retire.

## Open points for review

1. Is the first-principles derivation sound, and is it actually simpler than `vary` once every cost above is counted?
2. Which basis option, A, B, or C, and is there a better one?
3. Should a defined part inherit its base's product-or-generic value?
4. Should CLI `bike` keep a list section, or should alternatives always be a separate table query?
5. Does "rows from the catalog plus defined parts" break any decision in the design or the handoff?
