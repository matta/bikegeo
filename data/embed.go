// Embeds the TOML files in the binary, so it runs without the data directory.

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
