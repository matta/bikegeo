.PHONY: all fix fmt vet generate generated lint lint-install boundary unsafe-entry deadcode md-links test check v2-fmt v2-check pre-commit land test-land bench profile build watch clean

export PATH := $(HOME)/go/bin:$(PATH)

all: check build

fix:
	go fix ./...

fmt:
	go fmt ./...

vet:
	go vet ./...

# Rewrite internal/query/fielddocs_gen.go, which maps each query field to its
# doc comment, after changing a doc comment on a query struct.
generate:
	go generate ./...

# Fail when the generated field documentation is stale.
generated:
	go run ./cmd/fielddocs -check internal/query

# Allow only the standard library, bikegeo packages, and the TOML decoder.
boundary:
	@deps="$$(go list -deps -f '{{if not .Standard}}{{.ImportPath}}{{end}}' ./cmd/bikegeo)" || exit $$?; \
	bad="$$(printf '%s\n' "$$deps" \
	  | grep -vE '^(github\.com/matta/bikegeo/(cmd/bikegeo|internal)(/|$$)|github\.com/matta/bikegeo/data$$|github\.com/BurntSushi/toml(/|$$))' || true)"; \
	if [ -n "$$bad" ]; then \
	  echo "$$bad"; \
	  echo "boundary: cmd/bikegeo may depend only on bikegeo, the standard library, and BurntSushi/toml"; \
	  exit 1; \
	fi

# bounds.Unsafe* world entry points are for coordinates entering the program, so
# production code may call them only in the packages that ingest measurements,
# reports, and user input. Tests are exempt. Mint Unsafe* methods need no check:
# their mints are private to the package that owns each coordinate system.
unsafe-entry:
	@bad="$$(git grep -nE 'bounds\.Unsafe[A-Za-z]+\(' -- '*.go' ':!*_test.go' \
	  ':!internal/measurements/' ':!internal/query/' ':!internal/survey/' || true)"; \
	if [ -n "$$bad" ]; then \
	  echo "$$bad"; \
	  echo "unsafe-entry: bounds.Unsafe* is for incoming coordinates only; see its doc comment"; \
	  exit 1; \
	fi

# golangci-lint runs the linters .golangci.yml enables. It is an external
# pre-built binary rather than a go.mod tool, as upstream recommends, so this
# target checks its version to make every machine run the same checks. When
# upgrading, bump the version here and pick a release built with a Go at least
# as new as go.mod's.
GOLANGCI_LINT_VERSION := 2.15.0

# Install the pinned release with the official script, as CI does.
lint-install:
	curl -sSfL https://golangci-lint.run/install.sh | sh -s -- -b "$$(go env GOPATH)/bin" v$(GOLANGCI_LINT_VERSION)

lint:
	@have="$$(golangci-lint version --short 2>/dev/null || true)"; \
	if [ "$${have#v}" != "$(GOLANGCI_LINT_VERSION)" ]; then \
	  echo "lint: need golangci-lint $(GOLANGCI_LINT_VERSION), found '$${have:-none}'"; \
	  echo "  run 'make lint-install', or brew install golangci-lint"; \
	  exit 1; \
	fi
	golangci-lint run ./...

# Fails when a function is unreachable from main (plain deadcode) or from main
# and tests (-test). Running both ensures test-only helpers stay in *_test.go
# files and neither production code nor test helpers rot. deadcode is a `tool`
# dependency in go.mod and is never linked into the binary.
deadcode:
	@out="$$(go tool deadcode ./...)"; \
	if [ -n "$$out" ]; then echo "$$out"; echo "deadcode: unreachable functions from main found"; exit 1; fi
	@out="$$(go tool deadcode -test ./...)"; \
	if [ -n "$$out" ]; then echo "$$out"; echo "deadcode -test: unreachable functions found"; exit 1; fi

test:
	go test $(TESTFLAGS) ./...

# Reject machine-local file:// URIs in Markdown files; use relative paths.
md-links:
	@bad="$$(grep -rn --include='*.md' --exclude-dir=.git --exclude-dir=tmp 'file://' . || true)"; \
	if [ -n "$$bad" ]; then \
	  echo "$$bad"; \
	  echo "md-links: use relative paths instead of file:// URIs in Markdown files"; \
	  exit 1; \
	fi

# `deadcode` is deliberately not part of `check`: run `make deadcode` by
# hand, periodically. Its findings don't block a commit.
check: fmt lint boundary unsafe-entry generated md-links test

# Rewrite the Rust v2 spike's sources in place with rustfmt.
v2-fmt:
	cargo fmt --manifest-path v2/Cargo.toml --all

# The Rust v2 workspace: formatting, lints (keeping all five library crates
# wasm32-clean while excluding `app` which brings in tokio/axum), docs, tests,
# data/scenario checks, and the independent Python oracles.
v2-check:
	cargo fmt --manifest-path v2/Cargo.toml --all -- --check
	cargo clippy --manifest-path v2/Cargo.toml --all-targets -- -D warnings
	cargo clippy --manifest-path v2/Cargo.toml --workspace --exclude app --all-targets --target wasm32-unknown-unknown -- -D warnings
	RUSTDOCFLAGS="-D warnings" cargo doc --manifest-path v2/Cargo.toml --workspace --no-deps -q
	cargo test --manifest-path v2/Cargo.toml -q
	cargo run --manifest-path v2/Cargo.toml -q -p app -- check
	uv run v2/tools/urdf_oracle.py
	uv run v2/tools/layer1_sketch_oracle.py

# Required pre-commit workflow: modernize with go fix, then run full check, and
# fail if that takes too long. The tests run fresh so that reused results can't
# hide a slow test when a failed run is repeated. CI runs `check` alone, so its
# slower machines aren't held to the limit.
PRE_COMMIT_LIMIT_SECONDS := 15

pre-commit:
	@start=$$(date +%s); \
	$(MAKE) --no-print-directory fix check TESTFLAGS=-count=1 || exit $$?; \
	took=$$(( $$(date +%s) - start )); \
	if [ $$took -gt $(PRE_COMMIT_LIMIT_SECONDS) ]; then \
	  echo "pre-commit: took $${took}s, over the $(PRE_COMMIT_LIMIT_SECONDS)s limit"; \
	  echo "  find the slow step and speed it up; don't raise the limit"; \
	  echo "  (a first run after a Go upgrade, or a busy machine, can also be slow)"; \
	  exit 1; \
	fi

# Land the current branch on main and push it. scripts/land.py has the rules.
land:
	uv run python scripts/land.py

# Test scripts/land.py against temporary Git repositories. Neither `check` nor
# CI runs these tests, so run them after changing either script.
test-land:
	uv run scripts/test_land.py

watch:
	watchexec -c -f '*.go' -f 'go.*' -f '*.json' -f '*.s' -f '*.[ch]' "go vet ./... && go test ./..."

# Benchmarks are not part of `check`. `make bench` runs every benchmark;
# `make profile` runs one benchmark (BENCH, a -bench pattern) with CPU and
# memory profiles under tmp/profile/ (gitignored) for `go tool pprof`.
BENCH ?= BenchmarkSelectCompareSetups
PROFILE_PKG ?= ./internal/query
PROFILE_DIR := tmp/profile

bench:
	go test -run '^$$' -bench . -benchmem ./...

profile:
	mkdir -p $(PROFILE_DIR)
	go test -run '^$$' -bench '$(BENCH)' -benchtime=1x -benchmem \
	  -cpuprofile $(PROFILE_DIR)/cpu.pprof -memprofile $(PROFILE_DIR)/mem.pprof \
	  -o $(PROFILE_DIR)/bench.test $(PROFILE_PKG)
	@echo "go tool pprof -http=: $(PROFILE_DIR)/bench.test $(PROFILE_DIR)/cpu.pprof"
	@echo "go tool pprof -http=: -sample_index=alloc_space $(PROFILE_DIR)/bench.test $(PROFILE_DIR)/mem.pprof"

build:
	go build -o bin/bikegeo ./cmd/bikegeo

clean:
	rm -rf bin/
