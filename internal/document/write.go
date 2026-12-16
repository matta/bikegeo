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
	out.table(nil, rv, false, false)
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
// commented is true inside a section that is itself unset. alwaysHeader emits
// the header even when the struct has no scalar lines (needed for empty map
// entries and set Optional structs with only unset optionals).
func (w *tomlWriter) table(path []string, v reflect.Value, commented, alwaysHeader bool) {
	header := ""
	if len(path) > 0 {
		header = "[" + tomlPath(path) + "]"
	}
	w.writeStruct(path, header, v, commented, alwaysHeader)
}

// arrayTable writes one element of a [[path]] array of tables.
func (w *tomlWriter) arrayTable(path []string, v reflect.Value, commented bool) {
	w.writeStruct(path, "[["+tomlPath(path)+"]]", v, commented, !commented)
}

func (w *tomlWriter) writeStruct(path []string, header string, v reflect.Value, commented, alwaysHeader bool) {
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
		childPath := append(slices.Clone(path), name)
		value := v.Field(index)
		wasOptional := false
		unset := false
		if kindOf(value.Type()) == optionalKind {
			wasOptional = true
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
			emitEmpty := wasOptional && !unset && !commented
			sections = append(sections, func() { w.table(childPath, value, isComment, emitEmpty) })
		case mapKind:
			if kindOf(value.Type().Elem()) == structKind {
				sections = append(sections, func() { w.structMapTables(childPath, value, isComment) })
			} else {
				sections = append(sections, func() { w.mapTable(childPath, value, isComment) })
			}
		case sliceKind:
			if kindOf(value.Type().Elem()) == structKind {
				sections = append(sections, func() { w.structSliceTables(childPath, value, isComment) })
			} else if value.Len() > 0 {
				items := make([]string, value.Len())
				for i := range items {
					items[i] = tomlScalar(value.Index(i))
				}
				lines = append(lines, tomlLine{tomlKey(name) + " = [" + strings.Join(items, ", ") + "]", isComment})
			}
		case textKind, boolKind, intKind, uintKind, floatKind:
			lines = append(lines, tomlLine{tomlKey(name) + " = " + tomlScalar(value), isComment})
		case unsupportedKind, optionalKind:
			panic(fmt.Sprintf("document: %s holds %v, which has no TOML form", strings.Join(childPath, "."), value.Type()))
		}
	}
	w.lines(header, lines, alwaysHeader)
	for _, section := range sections {
		section()
	}
}

func (w *tomlWriter) mapTable(path []string, v reflect.Value, commented bool) {
	var lines []tomlLine
	for _, key := range sortedMapKeys(v) {
		value := v.MapIndex(reflect.ValueOf(key).Convert(v.Type().Key()))
		lines = append(lines, tomlLine{tomlKey(key) + " = " + tomlScalar(value), commented})
	}
	w.lines("["+tomlPath(path)+"]", lines, false)
}

func (w *tomlWriter) structMapTables(path []string, v reflect.Value, commented bool) {
	for _, key := range sortedMapKeys(v) {
		value := v.MapIndex(reflect.ValueOf(key).Convert(v.Type().Key()))
		w.table(append(slices.Clone(path), key), value, commented, !commented)
	}
}

func (w *tomlWriter) structSliceTables(path []string, v reflect.Value, commented bool) {
	for i := range v.Len() {
		w.arrayTable(path, v.Index(i), commented)
	}
}

func sortedMapKeys(v reflect.Value) []string {
	keys := make([]string, 0, v.Len())
	for _, key := range v.MapKeys() {
		keys = append(keys, key.String())
	}
	slices.Sort(keys)
	return keys
}

// lines writes a table's header and lines. The header is a comment when every
// line is (unless alwaysHeader forces an active header), and the root table
// has none.
func (w *tomlWriter) lines(header string, lines []tomlLine, alwaysHeader bool) {
	if len(lines) == 0 && (!alwaysHeader || header == "") {
		return
	}
	if w.text.Len() > 0 {
		w.text.WriteString("\n")
	}
	if header != "" {
		if !alwaysHeader && !slices.ContainsFunc(lines, func(l tomlLine) bool { return !l.commented }) {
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

func tomlPath(segments []string) string {
	quoted := make([]string, len(segments))
	for i, seg := range segments {
		quoted[i] = tomlKey(seg)
	}
	return strings.Join(quoted, ".")
}

var bareKey = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

func tomlKey(key string) string {
	if bareKey.MatchString(key) {
		return key
	}
	return strconv.Quote(key)
}

func tomlScalar(v reflect.Value) string {
	switch kindOf(v.Type()) {
	case textKind:
		return strconv.Quote(v.String())
	case boolKind:
		return strconv.FormatBool(v.Bool())
	case intKind:
		return strconv.FormatInt(v.Int(), 10)
	case uintKind:
		return strconv.FormatUint(v.Uint(), 10)
	case floatKind:
		f := v.Float()
		if f == 0 {
			return "0" // also writes -0 as 0
		}
		return strconv.FormatFloat(f, 'f', -1, v.Type().Bits())
	case unsupportedKind, optionalKind, structKind, mapKind, sliceKind:
	}
	panic(fmt.Sprintf("document: unsupported scalar type %v", v.Type()))
}
