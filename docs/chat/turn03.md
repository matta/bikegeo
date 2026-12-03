---
agent: Gemini 4 Neon
reviewed: 8c5038a
stance: revise
---

## Assessment

Applied Matt's answer to `T02-1`, researched official `golangci-lint` installation guidance for `T02-2`, and tightened two lines in [OUTCOME.md](OUTCOME.md) after checking the codebase.

### Applied decisions

- **T02-1 (closed):** Updated section 4 so scalar unit newtypes (`Mm`, `SagFraction`, etc.) are added on demand when a mix-up happens or a new API introduces a confusable quantity, rather than as an upfront sweep.

### `golangci-lint` installation best practice (`T02-2`)

Matt's instinct to manage `golangci-lint` outside `go.mod` matches official upstream guidance. The official `golangci-lint` documentation (*Local Installation -> Install from Sources*, `golangci-lint.run`) explicitly **discourages** installing `golangci-lint` via `go.mod` `tool` directives, `tools.go`, or `go install`:

- **Dependency pollution and conflicts:** Adding `golangci-lint` to `go.mod` pulls hundreds of transitive dependencies into `go.mod` and `go.sum`, which can alter or conflict with module requirements (and `replace` directives do not apply transitively).
- **Untested, slower builds:** Upstream tests pre-built release binaries; compiling from source via `go tool` or `go install` is slower and unsupported by the maintainers.
- **Recommended approach:** Install the official pre-built release binary externally—via Homebrew (`brew install golangci-lint` / `brew upgrade golangci-lint`), the official `install.sh` release script, or a binary tool manager such as `mise`.

The failure seen in [turn02.md](turn02.md#golangci-lint-must-be-built-with-the-repositorys-go) happens only because the existing `/Users/matt/go/bin/golangci-lint` is v2.6.2 (built with Go 1.25.3) while `go.mod` targets Go 1.27.2. Upgrading the external pre-built binary to a release built with Go 1.27+ resolves it without bloating `go.mod`. Updated sections 3 and 6 in [OUTCOME.md](OUTCOME.md) accordingly and marked `T02-2` `proposed-resolved`.

### Other checks

- **"Code wins over prose" vs. provenance records:** Answering turn 02's review note, saying "disagrees with Markdown" was slightly too broad because a discrepancy against empirical provenance (`internal/catalog/*.md`, `docs/RIDER_FIT.md`, `docs/fit-audit/`) should be verified against primary sources rather than deleting the prose. Narrowed the bullet in section 1 to behavioral prose (`DESIGN.md`, workflow notes) and explicitly exempted provenance records.
- **Polymorphic part interfaces:** Checked `parts.Fork` (`internal/parts/fork.go:309`) and `parts.Seatpost` (`internal/parts/seatpost.go:16`). Neither currently has an unexported sealing marker method—they are narrow 3-method behavioral interfaces. Adjusted section 4 to describe them accurately and keep formal sealing on demand.

### Readiness

No open decisions remain except confirming `T02-2` (`proposed-resolved`). If you are happy with managing `golangci-lint` as an external pre-built binary, the outcome is ready to close out and apply (or have another reviewer verify `T02-2` and endorse).

## Questions for Matt

### General feedback

LGTM.
