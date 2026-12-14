// Writing a document struct as a TOML file, with the fields it leaves unset
// shown as comments. Only this file and read.go know the file format.

package document

import (
	"fmt"
	"io"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Write writes the struct v (or the struct it points to) as a TOML document
// that Read and Decode turn back into v. A field that is an unset Optional is
// written as a comment holding the zero value of its type, so the file shows
// every field the document may set. Empty maps and lists write nothing.
func Write(w io.Writer, v any) error {
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Pointer {
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		panic(fmt.Sprintf("document: Write needs a struct, got %T", v))
	}
	checkType(rv.Type())
	var out tomlWriter
	out.table("", rv, false)
	_, err := io.WriteString(w, out.text.String())
	return err
}

type tomlWriter struct {
	text strings.Builder
}

// tomlLine is one line of a table: its text, and whether it is a comment.
type tomlLine struct {
	text      string
	commented bool
}

// table writes the struct v at path: its own scalar lines under a header,
// then each section after it, since TOML puts a table's values first.
// commented is true inside a section that is itself unset.
func (w *tomlWriter) table(path string, v reflect.Value, commented bool) {
	var lines []tomlLine
	var sections []func()
	fields := structFields(v.Type())
	names := make([]string, v.NumField())
	for name, index := range fields {
		names[index] = name
	}
	for index, name := range names {
		if name == "" {
			continue
		}
		fieldPath := join(path, name)
		value := v.Field(index)
		unset := false
		if kindOf(value.Type()) == optionalKind {
			inner, set := value.Interface().(optional).reflectValue()
			if !set {
				inner = reflect.Zero(value.Interface().(optional).valueType())
				unset = true
			}
			value = inner
		}
		isComment := commented || unset
		switch kindOf(value.Type()) {
		case structKind:
			sections = append(sections, func() { w.table(fieldPath, value, isComment) })
		case mapKind:
			sections = append(sections, func() { w.mapTable(fieldPath, value, isComment) })
		case sliceKind:
			if value.Len() > 0 {
				items := make([]string, value.Len())
				for i := range items {
					items[i] = tomlScalar(value.Index(i))
				}
				lines = append(lines, tomlLine{tomlKey(name) + " = [" + strings.Join(items, ", ") + "]", isComment})
			}
		case textKind, boolKind, intKind, uintKind, floatKind:
			lines = append(lines, tomlLine{tomlKey(name) + " = " + tomlScalar(value), isComment})
		case unsupportedKind, optionalKind:
			panic(fmt.Sprintf("document: %s holds %v, which has no TOML form", fieldPath, value.Type()))
		}
	}
	w.lines(path, lines)
	for _, section := range sections {
		section()
	}
}

func (w *tomlWriter) mapTable(path string, v reflect.Value, commented bool) {
	var lines []tomlLine
	keys := make([]string, 0, v.Len())
	for _, key := range v.MapKeys() {
		keys = append(keys, key.String())
	}
	slices.Sort(keys)
	for _, key := range keys {
		value := v.MapIndex(reflect.ValueOf(key).Convert(v.Type().Key()))
		lines = append(lines, tomlLine{tomlKey(key) + " = " + tomlScalar(value), commented})
	}
	w.lines(path, lines)
}

// lines writes a table's header and lines. The header is a comment when every
// line is, and the root table has none.
func (w *tomlWriter) lines(path string, lines []tomlLine) {
	if len(lines) == 0 {
		return
	}
	if w.text.Len() > 0 {
		w.text.WriteString("\n")
	}
	if path != "" {
		header := "[" + path + "]"
		if !slices.ContainsFunc(lines, func(l tomlLine) bool { return !l.commented }) {
			header = "# " + header
		}
		w.text.WriteString(header + "\n")
	}
	for _, line := range lines {
		if line.commented {
			w.text.WriteString("# ")
		}
		w.text.WriteString(line.text + "\n")
	}
}

var bareKey = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

func tomlKey(key string) string {
	if bareKey.MatchString(key) {
		return key
	}
	return strconv.Quote(key)
}

func tomlScalar(v reflect.Value) string {
	if kindOf(v.Type()) == textKind {
		return strconv.Quote(v.String())
	}
	return formatScalar(v)
}
