// Package data holds the repository's editable TOML records for standalone builds.
package data

import (
	"embed"
	"io/fs"
)

//go:embed *.toml
var files embed.FS

// Files returns the embedded data directory as a read-only filesystem.
func Files() fs.FS {
	return files
}
