---
agent: Gemini 4 Neon (Medium)
reviewed: 2395422
stance: revise
---

Drafted the initial plan in `OUTCOME.md` by combining `TOPIC.md`, `docs/compare-fork-options.md`, and an audit of `internal/catalog/frame.go`, `internal/catalog/forks.go`, `internal/catalog/frame_*.md`, `internal/query/compare.go`, `internal/compare/compare.go`, `internal/web/compare_page.go`, and `internal/web/templates/compare.html`.

### Key findings from the codebase

1. **`Frame.Forks` conflates "sold with" and "supported".** Frames like Salsa Cutthroat, Salsa Fargo, Surly Krampus, Sklar PBJ, and Esker Hayduke list both their factory fork(s) and additional manufacturer-supported travels in one slice, so the catalog cannot currently distinguish `stock`, `stock_class`, and `supported`.
2. **Implicit `standInRigidClasses` causes the rigid-outranks-suspension surprise.** `internal/catalog/forks.go` automatically unlocks 485 mm or 495 mm rigid forks for any listed 100–120 mm suspension fork. Making supported rigid classes explicit per frame (backed by each frame's `frame_*.md`) removes this leakage while preserving rigid options on frames that actually support them.
3. **`sid_d1_110_fenrir` currently leaks onto every 110 mm frame.** Because `sidD1_110Fenrir` is in `catalog.Forks()`, `CompatibleForks()` adds Matt's workshop-measured 514.5 mm fork to every frame that accepts 110 mm tapered suspension.
4. **Two orthogonal controls fit both `TOPIC.md` and `compare-fork-options.md`.** Pairing a per-frame `fork_scope` (`stock` | `stock_class` | `supported`) with an optional cross-frame `fork` filter (`all` | `rigid` | `suspension` | `100` | `110` | `120` | `130` | `<fork_id>`) covers all three scenarios in `TOPIC.md` as well as Cases 1–2 in `compare-fork-options.md`.
5. **Minor note on the Cutthroat example:** `salsa-cutthroat` currently lists only `firestarter_deluxe_483` and `sid_100` (no 120 mm fork), though the broader problem still holds—for example, Cutthroat currently gets evaluated with `sid_100` and three 485 mm rigid forks even when you only want its stock fork, and Fenrir gets `fox36_sl_120` or `surly_krampus_483` ahead of `sid_d1_110`.

Four product decisions remain open (`T01-1` through `T01-4`) and are listed below.

## Questions for Matt

### 1. Default fork scope on bare `/compare`

What should bare `/compare` (with no `fork_scope` parameter) default to: `stock`, `stock_class`, or `supported`?

- **Recommendation:** Default to `supported` (with implicit `standInRigidClasses` removed and `sid_d1_110_fenrir` excluded from broad sweeps), or `stock_class` if you prefer a narrower default that only widens to `supported` on demand.
- **Consequence of choosing `stock` as default:** Bare `/compare` will show strictly factory-sold builds, which is the most conservative baseline, but any frameset-only frames (see Q2) would be omitted on initial load unless you switch to `supported`.

See my comments elsewhere: I'm not sure "rigid equivalent" and my fenrir fork are second class citizens here. I'm not sure I agree that "match everything possible" is the wrong default, especially if it is easy and transparent to opt out.

### 2. Frameset-only frames in `stock` and `stock_class`

Some catalog frames (such as Binary Havok and Binary Kinetik) are sold primarily as bare framesets without a single bundled fork. In `stock` and `stock_class` modes, should frames with no factory-sold fork be **excluded** (strict "can be purchased with" semantics), or should they fall back to their manufacturer-recommended fork?

- **Recommendation:** Exclude them in `stock` and `stock_class` (and show `Comparing N of 18 catalog frames` in the scope bar), keeping `stock` strictly honest to "can be purchased with."
- **Consequence of choosing fallback:** Every frame stays visible in all modes, but `stock` no longer strictly means "factory-sold fork."

Omitting them would be surprising. We should pick a fallback fork to use with these frames for such cases. Ideally, this happens when the frame is injested. Let's do this as part of this work.

For example, the Binary Havok is clearly intended to work with a certain length of suspension fork (I believe, but don't take this as authoritative, a 100mm fork, similar to the Cutthroat).

### 3. Personal measured fork (`sid_d1_110_fenrir`) in broad sweeps

Should `sid_d1_110_fenrir` (your workshop-measured 514.5 mm fork) be excluded from broad sweeps (`stock`, `stock_class`, `supported` with `fork=all` or `fork=110`) and only appear when explicitly selected via `fork=sid_d1_110_fenrir` (or on `/bike`)?

- **Recommendation:** Yes—exclude personal measured forks from broad sweeps so other frames aren't silently ranked with your specific fork's 6.5 mm length shortfall, while still allowing `fork=sid_d1_110_fenrir` to test your exact fork across any compatible frame.
- **Consequence of choosing otherwise:** `sid_d1_110_fenrir` continues competing as a normal 110 mm fork on every 110 mm-capable frame in `supported` (and `stock_class` where 110 mm is stock).

I see no reason to treat my fenrir fork differently from any other fork. It's just a fork. I would like thoughts from agents about whether I have a blind spot here and am missing something.

### 4. Scope of follow-on items from `compare-fork-options.md`

`compare-fork-options.md` also sketches two smaller clarity improvements: an optional `frame=<id>` filter on `/compare` (with a link from `/bike`) and showing the score delta from the top row (`−1.2`) to make near-ties obvious. Should we keep those as Slice 3 of this plan, or focus strictly on fork scenarios first and defer them?

- **Recommendation:** Keep fork scenarios (Slices 1–2) focused and ship Slice 3 immediately after as a small independent slice.
- **Consequence of bundling them into Slice 2:** Slightly larger PR and test surface, though both are low-risk UI/query additions.

Let's stay focused, but those follow-on items should be broken out of the compare-fork-otions.md file and tracked explicitly, so the ideas are not lost.

### General feedback

<!-- Overall reaction, steering, or what the next turn should focus on. -->
> In addition, `sid_d1_110_fenrir` (Matt's personal workshop-measured 514.5 mm SID) sits in `catalog.Forks()`, so `CompatibleForks()` currently injects it into every catalog frame that accepts a 110 mm tapered fork.

This is not a problem -- sid_d1_110_fenrir is a real fork that can be purchased.

> - what `CompatibleForks()` implicitly expands via `standInRigidClasses` (which silently unlocks 485 mm or 495 mm rigid forks on every 100–120 mm suspension frame, letting rigid stand-ins outrank suspension builds).

This says "silently" as if it may be a bug, but this is how CompatibleForks() was designed. The 485 and 495 mm rigid forks are expressly designed as compatible "stand in" forks for frames that support suspension, so their inclusion is in no way categorically "wrong". The the point of this discussion is to make it easier to opt in or out of this sort of matching, not to class one choice as lesser or greater.
