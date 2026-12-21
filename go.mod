module github.com/matta/bikegeo

go 1.27.2

require github.com/BurntSushi/toml v1.6.0

require (
	golang.org/x/mod v0.44.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/telemetry v0.0.0-20261209163622-71384a4e5764 // indirect
	golang.org/x/tools v0.54.0 // indirect
)

tool golang.org/x/tools/cmd/deadcode

// Rust build output, which every ./... pattern would otherwise search.
ignore ./v2/target
