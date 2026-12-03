---
agent: Claude Opus 5.5
reviewed: 29f847b
stance: revise
---

## Assessment

Matt agreed to all four turn 01 recommendations, so I applied them to [OUTCOME.md](OUTCOME.md) and closed `T01-1` through `T01-4`. I then checked the claims the outcome rests on. One finding changes how the linter is installed, and I added an adoption order so someone can act on the outcome today.

### Applied decisions

- **T01-1:** `DESIGN.md` becomes a thin file of cross-cutting physical laws plus the Active Roadmap, edited only when one of those changes.
- **T01-2:** `golangci-lint` is adopted.
- **T01-3:** Phantom-typed coordinate systems are out. The bullet that said "evaluate carefully" now states the decision. Root `AGENTS.md` already bans phantom generics, so the two agree.
- **T01-4:** `WORKFLOW.md` is trimmed. Matt's added steering, keeping `docs/chat` as the method for complex design issues, is now its own bullet in section 1.

### golangci-lint must be built with the repository's Go

`go.mod` declares `go 1.27.2`. The installed `~/go/bin/golangci-lint` is v2.6.2, built with go1.25.3, and it refuses to run here:

```text
can't load config: the Go language version (go1.25) used to build golangci-lint is lower than the targeted Go version (1.27.2)
```

So Matt's "not sure I have this installed" is close: it is installed but can't analyze this module. Every Go toolchain upgrade will cause the same failure if the linter lives outside the module.

I recommend pinning it as a `go.mod` `tool` directive, the same way `exhaustive` and `deadcode` are pinned now. `go tool golangci-lint` is then always built by the module's toolchain at a version recorded in `go.mod`.

- **Cost:** `go.mod` and `go.sum` get many indirect entries, and the golangci project warns that tool-module dependencies can conflict.
- **Why the cost is acceptable here:** `cmd/bikegeo` imports only the standard library (`make boundary`), so a version bump caused by the tool's dependencies can't reach the binary. Only test-only `goquery` and other tools share that graph.
- **Alternative:** a Makefile `go install ...@vX.Y.Z` into a gitignored `bin/` also pins the version and rebuilds with the local toolchain. It keeps `go.mod` clean but adds an install step that differs from the existing tools.

`golangci-lint` includes `exhaustive` and `govet`, so it replaces `make exhaustive` and the `go vet` half of `make vet`. Its `exhaustive` settings must keep today's rule that a `default` case doesn't count as handling every constant. I didn't measure the baseline `errcheck` and `staticcheck` findings, because the binary can't run. The first adoption commit has to count them and fix or annotate each one.

### Other checks

- **Trig rule is currently clean:** `git grep` for `math.Sin|Cos|Tan|Asin|Acos|Atan|Atan2|Hypot|Pi` in non-test Go outside `internal/pose` and `internal/survey` finds nothing. A `forbidigo` rule can land without code changes.
- **Pose registry wording:** `internal/pose/pose.go` holds a mutex-guarded `systemNames` slice, so "strictly free of mutable global state" was false as written. Every `NewCoordinateSystem` call is in a package-level `var` (`internal/bounds/state.go`, `internal/parts/spaces.go`). I reworded the bullet to "no global state that changes after package initialization." Turn 01's Rust-port note holds.
- **`WRITE_CODE.md` is only referenced once:** the lead sentence of root `AGENTS.md` "Idiomatic Go & Encapsulation". The bullets under that heading are already project-specific, so deleting the essay needs only that sentence changed, not a replacement document.
- **No fuzz tests yet:** confirmed, so turn 01's claim still holds.

### Adoption order

The outcome described a destination but not a sequence. I added a short section 6 listing four separate commits: linter, trig rule, prose trim, fuzz tests. The linter goes first because the trig rule depends on it. The prose trim comes after the checks it points to exist, so `AGENTS.md` can name real checks instead of describing rules.

### What I'd still want reviewed

The new "code wins over prose" bullet is my addition, not something Matt answered. It is the mechanism behind his goal of making tests and design the primary specification, but the next reviewer should check that it doesn't conflict with provenance records. Provenance records are data, not behavioral specifications, so I don't think it does.

## Questions for Matt

### 1. Newtypes now or on demand?

You agreed to scalar newtypes such as `Mm` and `SagFraction` and added that unit mix-ups haven't been a problem in this project. Those pull in different directions. Should the work wrap lengths and sag fractions across the core now, or add a newtype only when a mix-up actually happens or a new API introduces a confusable quantity?

**Recommendation:** Do it on demand. That matches section 1's "turn repeated mistakes into checks" and avoids a broad change across every `float64` length for a bug class you haven't seen. A sweep now would make the Rust mapping slightly tidier and catch mix-ups before they happen, at the cost of a large diff touching every package and the catalog data.

<!-- Your response here. -->

Yes, on demand. No need to force the issue now.

### 2. Where to pin golangci-lint

Should `golangci-lint` be a `go.mod` `tool` (like `exhaustive` and `deadcode`), or a Makefile `go install ...@version` into a gitignored `bin/`?

**Recommendation:** Use the `go.mod` `tool`. It's one mechanism for every linter, the version lives in `go.mod`, and toolchain upgrades rebuild the tool automatically. The Makefile route keeps `go.mod` free of the linter's many dependencies, but it adds a second install mechanism. If you want that, I'll change the outcome bullet.

<!-- Your response here. -->

Assess whether installing golangci-lint this way is best practice. I don't want to do anything weird. It feels like quite a heavy tool with many dependencies, so I'd lean toward managing it external to the repo, but I'm no expert here.

### General feedback

<!-- Overall reaction, steering, or what the next turn should focus on. -->
