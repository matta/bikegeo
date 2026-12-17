// Source citations and assumption notes attached to data at the file boundary.

package datafile

import (
	"fmt"
	"io/fs"
	"strings"
)

// Sources resolves source IDs to the records that document them.
type Sources map[string]string

// ReadSources loads the source IDs and their records.
func ReadSources(files fs.FS) (Sources, error) {
	const name = "sources.toml"
	var schema struct {
		Sources []struct {
			ID     string `toml:"id"`
			Record string `toml:"record"`
		} `toml:"sources"`
	}
	if err := Read(files, name, &schema); err != nil {
		return nil, err
	}
	if len(schema.Sources) == 0 {
		return nil, &Error{File: name, Field: "sources", Err: fmt.Errorf("need at least one source")}
	}
	sources := make(Sources, len(schema.Sources))
	for i, source := range schema.Sources {
		if strings.TrimSpace(source.ID) == "" || sources[source.ID] != "" {
			return nil, &Error{File: name, Field: fmt.Sprintf("sources[%d].id", i), Err: fmt.Errorf("missing or duplicate source ID %q", source.ID)}
		}
		if strings.TrimSpace(source.Record) == "" {
			return nil, &Error{File: name, Field: fmt.Sprintf("sources[%d].record", i), Err: fmt.Errorf("missing source record")}
		}
		sources[source.ID] = source.Record
	}
	return sources, nil
}

// Assumption describes an unmeasured input a calculation used.
type Assumption struct {
	PartID string `json:"part_id"`
	Field  string `json:"field"`
	Source string `json:"source"`
	Note   string `json:"note"`
}

// Dimension is the file schema for a value whose provenance can differ from
// its enclosing record's source.
type Dimension struct {
	Value   *float64 `toml:"value"`
	Source  string   `toml:"source"`
	Assumed bool     `toml:"assumed"`
	Note    string   `toml:"note"`
}

// Resolve validates a dimension's provenance and returns its physical value
// separately from any assumption used in reporting.
func (d Dimension) Resolve(sources Sources, defaultSource, filename, field string) (float64, Assumption, error) {
	if d.Value == nil {
		return 0, Assumption{}, &Error{File: filename, Field: field + ".value", Err: fmt.Errorf("missing dimension")}
	}
	source := d.Source
	if source == "" {
		source = defaultSource
	}
	record := sources[source]
	if record == "" {
		return 0, Assumption{}, &Error{File: filename, Field: field + ".source", Err: fmt.Errorf("unknown source %q", source)}
	}
	if !d.Assumed {
		return *d.Value, Assumption{}, nil
	}
	if strings.TrimSpace(d.Note) == "" {
		return 0, Assumption{}, &Error{File: filename, Field: field + ".note", Err: fmt.Errorf("an assumed dimension needs a note")}
	}
	return *d.Value, Assumption{Source: record, Note: d.Note}, nil
}
