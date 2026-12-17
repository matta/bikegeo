# Query Language Design Principles

This document holds the design principles upon which the query language is designed. It aims to be a complete and self-contained account of these principles. Rules and guidance elsewhere in the repo that conflict with these principles are bugs that must be fixed or carefully justified as exceptions.

When proposing or comparing a query construct, clause, or key name, test candidates explicitly against their SQL and BigQuery meaning (including SQL false friends whose SQL semantics contradict ours) and against idiomatic representation in TypeScript, OpenAPI, JSON, and TOML. Reach for Datalog or other proven paradigms when SQL lacks a clean counterpart.

## Keep separate concerns separate

Statements about the query language fall under four concerns:

- **Abstract model:** what a query means, which is whether it is valid and which answers or errors it allows. The model is described as if each clause were applied in turn to a table of every candidate setup. The table and the steps are imagined: they define the answer, not how it is computed.
- **Document schema:** how queries, data files, and results are written down: their structure, field names, and types.
- **Implementation:** how the code computes an answer. It may store, skip, combine, or reorder anything, as long as the answer is one the model allows.
- **Product scope:** what the program offers today and what is planned, including its catalog, pages, and commands. It can limit which queries are supported so far, but never changes what a query means.

Keep a statement within one concern, and split one that covers several. When a fact from one concern is a reason for a decision in another, say so, rather than presenting it as a rule of the other.

Words such as "table", "row", and "field" are used in more than one concern, so say which is meant wherever a reader could mistake it.

If it is unclear where a statement belongs, ask who needs to know it. Someone working out what a query's answer should be needs the abstract model. Someone writing or parsing a document needs the document schema. Someone changing the engine needs the implementation. Someone deciding what to build, or checking what is supported, needs the product scope.

## Principles

### Foundations

- **Take inspiration from proven query languages.** Draw on relational algebra, SQL, and Google's BigQuery, especially the way it expresses SQL for data in protocol buffer logs. Draw to a lesser extent on Prolog and Datalog.

- **Don't reinvent the wheel.** If there is a well-established paradigm, express it in the design rather than invent a poor approximation of it.

- **Ask "what would SQL do?" first.** Every clause corresponds to a named relational operation, and text that looks like SQL—including key names, field names, and condition expressions—means what SQL means, missing values included. Avoid SQL false friends whose SQL meaning contradicts our semantics (for example, `when` implies first-match-wins `CASE WHEN`, whereas `on` matches `JOIN ... ON`). State and justify each departure.

- **Borrow SQL's semantics, not its engine.** The relational model guides the design without being a dependency. An embedded engine would still leave us to generate the rows, check the query, and explain its errors.

- **Queries must represent naturally across languages.** The schema for queries must be representible as a TypeScript type, an Open API schema, as JSON, and as TOML, in natural idiomatic ways. Use a natural subset of the available functionality.

### What a query means

- **A query behaves as if the whole table were built.** The table holds every candidate setup, and each clause applies to all of it in a fixed order. This defines the answer, never the work: an engine may skip, combine, or reorder anything, as long as the answer is one the definition allows.

- **Every candidate is a complete row of the same shape.** Each column has a value or is explicitly missing, whatever the row's outcome. A setup that misses the fit is still a row, because a second kind of row would need a special case in every clause.

- **Leave unspecified results unspecified.** Where the query doesn't decide, as with tied rows, any allowed answer is correct. Vary the answer on purpose where that is practical, so that nobody comes to rely on an accident.

- **Promise only the answer.** A result says nothing about the rows it left out or the work done to find it. Anything more, such as a count of rejected rows, must serve a real need that justifies the optimizations it rules out.

- **A query stands alone.** It carries its targets, settings, and choices itself, and refers to no session, settings file, or other query. Reading it is enough to know what was asked.

- **One bike and many bikes are the same model.** Describing one setup is a query narrowed to one row, not a second language.

### What belongs in the language

- **Build a general mechanism, not a list of features.** Web pages and CLI commands are consumers of the language and don't shape it. When one needs something special, first try composing it from ordinary queries.

- **Design for plausible questions, not only today's.** Survey what people might reasonably ask, and test each design against real queries written out in full. SQL marks what is reasonable: a feature with no SQL counterpart needs its own justification.

- **Every key sets a precedent.** Before adding one, find the general rule it is a case of and the other things that will need to be said the same way. A special case that remains must be explained.

- **Prefer a few concepts that combine.** General does not mean elaborate. Each concept a reader must learn earns its place by the queries it makes possible or clear.

- **Give each key one role.** A key supplies rows, filters them, sets how they are computed, gives a reference to measure against, orders them, or groups and limits them. A key that needs two roles is two keys. Clauses stay independent, so adding one never changes what another means.

- **Make every choice visible in the query.** The engine has no hidden defaults, preferences, or tolerances. Useful starting choices live in starting queries, where they can be read and changed.

- **Avoid hidden rules for combining inputs.** Reading a query should make clear where its candidate setups come from and how query-supplied inputs apply to them, without undocumented matching rules or magic keys. Fixed bicycle assembly and catalog compatibility stay implicit in the model; any connection the query can vary is stated explicitly in the query's own language.

- **Let a query state rules, not only expansions.** Candidate setups can be listed one by one, generated by a stepped range, or derived from a catalog item with specific dimensions replaced.

- **Use one mechanism for every adjustment and every range.** Sag, spacers, and saddle position share the `adjustments` entry shape, and every numeric sweep uses the same `<field>_range` shape (`start`, `end`, `step`, inclusive).

- **If a result reports a measurement, a query can use it.** One list of typed columns serves filtering, ordering, and grouping, for parts and computed figures alike.

- **Describe things with columns, not with encoded IDs.** An ID says which catalog entry something is. What tells its configurations apart, such as size or offset, is a column that can be filtered and grouped.

- **Treat every kind of part alike, and assume the catalog will grow.** No part is special in the language, and adding an option to the catalog needs no change to the engine.

- **Let a query bring its own data.** A query can supply rows the catalog lacks, as SQL does with `VALUES`. A supplied part behaves as a complete part with all of its dimensions determined—whether the query states every dimension or copies a catalog part and replaces specific ones—never with dimensions left unspecified. Supplying a row adds a candidate and never selects it.

- **Start small without closing doors.** Unsupported text is an error, so it can be given a meaning later without changing any query that works today. Spend the most care on what is hard to reverse: what a row is, what a missing value does, and what names mean.

- **Don't choose a design because it is the least work.** Weigh the cost honestly, but prefer the better design even when it means a rewrite.

### Mistakes and empty answers

- **Be loud where silence would mislead.** A misspelled name, an impossible range, a comparison of unlike quantities, or a missing required fact is an error that points to the problem, even where SQL would quietly return nothing.

- **Never quietly change the question or the answer.** Don't clamp a value, drop a clause, skip a part, or truncate a result. Do what was asked, or say why not.

- **Keep different failures distinct.** An invalid query, parts that don't go together, and a fit that can't be reached are three different things. A valid query that matches nothing is none of them: its answer is no rows.

### How data is represented

- **Use one set of encoding rules everywhere.** Query input, data files, and program output follow the same rules.

- **Be natural in TypeScript and unambiguous in static types.** Data should read well in JavaScript without helpers, and decode into plain types in Go, Rust, or Python without guessing. Google's JSON conventions for protocol buffers are the model, not any one language's serializer.

- **Design the structure first, then write it in a format.** TOML and JSON are two spellings of the same document, so use only what both can express. Don't bend the structure to fit a transport, such as a flat URL.

- **Keep absent, empty, and zero clear.** An unset field is left out and never `null`. An empty list means the same as a missing one. A zero that means something is never mistaken for "not given".

- **Give each field one type.** A field never holds a number in one place and a list or a word in another. Where data comes in variants, a tag or the name of the field present says which one it is.

- **Encode structured collections as arrays of objects, not ID-keyed maps.** In JSON and TOML documents, write collections of entries (such as catalog parts, `parts`, or `adjustments`) as JSON arrays of objects (TOML arrays of tables) with any identifier as a field value rather than a map key. Values that belong together stay in one object, and new fields have somewhere to go. This governs document encoding only, not how code stores them in memory.

- **State each fact once.** Don't accept two inputs that must agree. Make the disagreement impossible to write.

- **Use one name for one thing.** A field has the same spelling in queries, results, files, and error messages. Its name gives the quantity and the unit, and says when the value is relative to something else.

- **Choose quantities that encourage correct thinking.** Express a value in the terms the bicycle itself follows. Moving a saddle at a constant height is an angle about the bottom bracket, not a horizontal distance.

### What keeps it sound

- **Compute facts in the core and make choices in the query.** Geometry code never prefers one result to another, and the query layer contains no physics.

- **Keep the engine ignorant of bicycles.** Filtering, ordering, grouping, and limits work on any kind of row. When a clause seems to need a bicycle fact, that fact belongs in a column.

- **Treat testability as a design requirement.** Tests are a real second user of the engine, and reason enough to keep it general. Check its answers against a reference that builds the whole table literally and shares none of the engine's logic.

- **Offer every client the same language.** The CLI and the API take the same queries and give the same answers, and no client computes, filters, or sorts for itself. A client may support less of the language, but it must say so rather than ignore what it can't show.
