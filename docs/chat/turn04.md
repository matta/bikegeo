---
agent: Gemini 4 Neon (Medium)
reviewed: c5f26e8
stance: revise
---

Applied Matt's turn 03 ruling on `T03-1` to `OUTCOME.md` and closed the last open issue:

- Recorded the general rule for ambiguous travel limits: whenever a frame's maximum travel or specification is missing, informal, or self-contradictory, ask the human in the loop rather than applying a blanket heuristic, and record the ruling in the frame's source record.
- Updated the preliminary defect list accordingly: Sklar PBJ (120 mm max) and Otso Fenrir Stainless (100 and 120 mm) are in spec; Binary Havok and Seven Expedition 926d remain clear out-of-spec defects; Seven Custom (both revisions) is explicitly flagged to ask Matt during the catalog audit.
- Removed the `## Open issues` section since `T03-1` was the only remaining open item.

I also checked the plan against the current `internal/query`, `internal/compare`, `internal/web`, and `cmd/bikegeo` code for implementation traps and added two concrete wiring notes to **Delivery and verification**:

1. `handleCompare` (`internal/web/compare_page.go`) and `runCompare` (`cmd/bikegeo/main.go`) currently overwrite `parsed.Request.Frames` with an injected `compareFrames()` callback after `query.ParseCompare(q)`, so scope/filter selection needs to compose with that test hook rather than being lost.
2. `compare.Rank` (`internal/compare/compare.go`) currently returns an error when `len(r.Frames) == 0`, so valid zero-match scope/filter combinations need either an empty-result short-circuit or a relaxed validation check to render an empty result rather than a `400`.
3. Confirmed none of the 18 catalog fork IDs in `internal/catalog/forks.go` collide with the reserved `fork` filter keywords (`all`, `rigid`, `suspension`, `100`, `110`, `120`, `130`).

With `T03-1` settled and no open issues remaining, the plan in `OUTCOME.md` is ready to adopt into a slice plan whenever Matt is satisfied with it.

## Questions for Matt

### General feedback

LGTM.
