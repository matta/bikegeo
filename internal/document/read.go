// Reading a document file into the format-neutral tree Decode takes. Only
// this file knows the file format.

package document

import (
	"bytes"
	"fmt"
	"io"
	"os"

	"github.com/BurntSushi/toml"
)

// Read parses a TOML document from r into a tree.
func Read(r io.Reader) (map[string]any, error) {
	tree := map[string]any{}
	if _, err := toml.NewDecoder(r).Decode(&tree); err != nil {
		return nil, fmt.Errorf("read TOML document: %w", err)
	}
	return tree, nil
}

// ReadFile parses the TOML document file at path into a tree.
func ReadFile(path string) (map[string]any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	tree, err := Read(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return tree, nil
}
