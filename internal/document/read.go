// Reading a document file into the format-neutral tree Decode takes. Only
// this file and json.go know the file formats.

package document

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

// ReadTOML parses a TOML document from r into a tree.
func ReadTOML(r io.Reader) (map[string]any, error) {
	tree := map[string]any{}
	if _, err := toml.NewDecoder(r).Decode(&tree); err != nil {
		return nil, fmt.Errorf("read TOML document: %w", err)
	}
	return tree, nil
}

// Read parses a TOML or JSON document from r into a tree. A document whose
// first non-whitespace byte is '{' is read as JSON; everything else is TOML,
// since no valid TOML document begins with '{'.
func Read(r io.Reader) (map[string]any, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	trimmed := bytes.TrimLeft(data, " \t\r\n")
	if len(trimmed) > 0 && trimmed[0] == '{' {
		return ReadJSON(bytes.NewReader(data))
	}
	return ReadTOML(bytes.NewReader(data))
}

// ReadFile parses the TOML or JSON document file at path into a tree. Files
// ending in .json are read as JSON, .toml as TOML, and any other extension
// auto-detects as Read does.
func ReadFile(path string) (map[string]any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var tree map[string]any
	switch strings.ToLower(filepath.Ext(path)) {
	case ".json":
		tree, err = ReadJSON(bytes.NewReader(data))
	case ".toml":
		tree, err = ReadTOML(bytes.NewReader(data))
	default:
		tree, err = Read(bytes.NewReader(data))
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return tree, nil
}
