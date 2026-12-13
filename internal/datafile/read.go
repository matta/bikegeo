// Strict TOML decoding and field-specific errors for authored data files.
package datafile

import (
	"fmt"
	"io/fs"

	"github.com/BurntSushi/toml"
)

// Error identifies the file and, for a schema error, the affected field.
type Error struct {
	File  string
	Field string
	Err   error
}

func (err *Error) Error() string {
	if err.Field == "" {
		return fmt.Sprintf("%s: %v", err.File, err.Err)
	}
	return fmt.Sprintf("%s: %s: %v", err.File, err.Field, err.Err)
}

func (err *Error) Unwrap() error { return err.Err }

// Read decodes one complete file into its schema and rejects unused keys.
func Read(files fs.FS, name string, schema any) error {
	metadata, err := toml.DecodeFS(files, name, schema)
	if err != nil {
		return &Error{File: name, Err: err}
	}
	// The decoder matches Go fields case-insensitively. Every file schema
	// uses lowercase ASCII keys, so reject alternate spellings before any
	// of the decoded values can be used.
	for _, key := range metadata.Keys() {
		for _, part := range key {
			for _, char := range part {
				if (char < 'a' || char > 'z') && (char < '0' || char > '9') && char != '_' {
					return &Error{File: name, Field: key.String(), Err: fmt.Errorf("unknown TOML key")}
				}
			}
		}
	}
	if unknown := metadata.Undecoded(); len(unknown) != 0 {
		return &Error{File: name, Field: unknown[0].String(), Err: fmt.Errorf("unknown TOML key")}
	}
	return nil
}
