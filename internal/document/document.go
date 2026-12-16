// Package document decodes and encodes query documents: typed Go structs read
// from a format-neutral tree of nested maps, and written to or read from TOML
// or JSON.
//
// Read, ReadTOML, ReadJSON, or ReadFile produces the tree, so every input
// format reaches the same strict Decode. A struct field's name is its `json`
// tag, the convention readouts already use; no other tag is read.
//
// Supported field types are structs, Optional of a scalar or struct, maps with
// string keys to scalars or structs, slices of scalars or structs, and the
// scalar kinds string, bool, the integer kinds, and the float kinds, including
// named types such as an angle in degrees. Any other type (including bare
// nested collections such as slices of slices or maps of maps) is a programmer
// error and panics.
//
// The package knows nothing about what a document means: required fields are
// the plain (non-Optional) scalars, and domain checks belong to the caller.
package document

import (
	"fmt"
	"maps"
	"math"
	"reflect"
	"slices"
	"strings"
)

// FieldError is one rejected field: its dotted path and why it was rejected.
type FieldError struct {
	Path string
	Err  error
}

func (e *FieldError) Error() string { return e.Path + ": " + e.Err.Error() }
func (e *FieldError) Unwrap() error { return e.Err }

// Errors lists every rejected field of one document, ordered by path.
type Errors []*FieldError

func (errs Errors) Error() string {
	texts := make([]string, len(errs))
	for i, err := range errs {
		texts[i] = err.Error()
	}
	return strings.Join(texts, "; ")
}

// Unwrap exposes each FieldError to errors.Is and errors.As.
func (errs Errors) Unwrap() []error {
	out := make([]error, len(errs))
	for i, err := range errs {
		out[i] = err
	}
	return out
}

// Paths returns the set of rejected paths.
func (errs Errors) Paths() map[string]bool {
	paths := make(map[string]bool, len(errs))
	for _, err := range errs {
		paths[err.Path] = true
	}
	return paths
}

// Err returns errs ordered by path, or nil when it is empty.
func (errs Errors) Err() error {
	if len(errs) == 0 {
		return nil
	}
	sorted := slices.Clone(errs)
	slices.SortStableFunc(sorted, func(a, b *FieldError) int { return strings.Compare(a.Path, b.Path) })
	return sorted
}

// maxSafeInt is 2^53 - 1, the largest exact integer in IEEE-754 float64.
// Whole-number fields stay within ±maxSafeInt so JSON and TypeScript preserve
// them without precision loss; larger IDs are strings.
const maxSafeInt = 1<<53 - 1

// Decode fills the struct v points to from tree. It rejects unknown keys,
// null values, values of the wrong type, several values for a single-valued
// field, non-finite numbers, whole numbers outside ±(2^53 - 1), and missing
// required fields. It reports every rejection in one pass as Errors.
func Decode(tree map[string]any, v any) error {
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Pointer || rv.IsNil() || rv.Elem().Kind() != reflect.Struct {
		panic(fmt.Sprintf("document: Decode needs a non-nil pointer to a struct, got %T", v))
	}
	checkType(rv.Elem().Type())
	var errs Errors
	decodeStruct("", tree, rv.Elem(), &errs)
	return errs.Err()
}

func join(path, key string) string {
	if path == "" {
		return key
	}
	return path + "." + key
}

func reject(errs *Errors, path, format string, args ...any) {
	*errs = append(*errs, &FieldError{Path: path, Err: fmt.Errorf(format, args...)})
}

func decodeStruct(path string, tree map[string]any, dst reflect.Value, errs *Errors) {
	fields := structFields(dst.Type())
	for _, key := range slices.Sorted(maps.Keys(tree)) {
		raw := tree[key]
		keyPath := join(path, key)
		index, ok := fields[key]
		if !ok {
			reject(errs, keyPath, "unknown key")
			continue
		}
		decodeValue(keyPath, raw, dst.Field(index), errs)
	}
	for _, name := range slices.Sorted(maps.Keys(fields)) {
		if _, present := tree[name]; present {
			continue
		}
		field := dst.Field(fields[name])
		switch kindOf(field.Type()) {
		case optionalKind, mapKind, sliceKind:
		case structKind:
			decodeStruct(join(path, name), nil, field, errs)
		case textKind, boolKind, intKind, uintKind, floatKind:
			reject(errs, join(path, name), "required")
		case unsupportedKind:
			panic(fmt.Sprintf("document: unsupported type %v at %s", field.Type(), join(path, name)))
		}
	}
}

func decodeValue(path string, raw any, dst reflect.Value, errs *Errors) {
	if raw == nil {
		reject(errs, path, "must not be null")
		return
	}
	switch kindOf(dst.Type()) {
	case optionalKind:
		inner := reflect.New(dst.Interface().(optional).valueType()).Elem()
		before := len(*errs)
		decodeValue(path, raw, inner, errs)
		if len(*errs) == before {
			dst.Addr().Interface().(optionalSetter).setValue(inner)
		}
	case structKind:
		table, ok := raw.(map[string]any)
		if !ok {
			reject(errs, path, "want a section of fields, got %v", raw)
			return
		}
		decodeStruct(path, table, dst, errs)
	case mapKind:
		table, ok := raw.(map[string]any)
		if !ok {
			reject(errs, path, "want a map of keys to values, got %v", raw)
			return
		}
		out := reflect.MakeMapWithSize(dst.Type(), len(table))
		for _, key := range slices.Sorted(maps.Keys(table)) {
			keyPath := join(path, key)
			elem := reflect.New(dst.Type().Elem()).Elem()
			before := len(*errs)
			decodeValue(keyPath, table[key], elem, errs)
			if len(*errs) == before {
				out.SetMapIndex(reflect.ValueOf(key).Convert(dst.Type().Key()), elem)
			}
		}
		if out.Len() > 0 {
			dst.Set(out)
		}
	case sliceKind:
		elemKind := kindOf(dst.Type().Elem())
		items, ok := sliceItems(raw)
		if !ok {
			if elemKind == structKind {
				reject(errs, path, "want a list of sections, got %v", raw)
			} else {
				reject(errs, path, "want a list, got %v", raw)
			}
			return
		}
		if len(items) == 0 {
			return
		}
		out := reflect.MakeSlice(dst.Type(), len(items), len(items))
		for i, item := range items {
			elemPath := fmt.Sprintf("%s[%d]", path, i)
			if elemKind == structKind {
				decodeValue(elemPath, item, out.Index(i), errs)
			} else {
				decodeScalar(elemPath, item, out.Index(i), errs)
			}
		}
		dst.Set(out)
	case textKind, boolKind, intKind, uintKind, floatKind:
		decodeScalar(path, raw, dst, errs)
	case unsupportedKind:
		panic(fmt.Sprintf("document: unsupported type %v at %s", dst.Type(), path))
	}
}

func decodeScalar(path string, raw any, dst reflect.Value, errs *Errors) {
	if raw == nil {
		reject(errs, path, "must not be null")
		return
	}
	switch raw := raw.(type) {
	case []any:
		reject(errs, path, "takes one value, got %d", len(raw))
		return
	case []map[string]any:
		reject(errs, path, "takes one value, got %d", len(raw))
		return
	case map[string]any:
		reject(errs, path, "takes one value, got a section")
		return
	}
	switch kindOf(dst.Type()) {
	case textKind:
		if text, ok := raw.(string); ok {
			dst.SetString(text)
			return
		}
		reject(errs, path, "want text, got %v", raw)
	case boolKind:
		if b, ok := raw.(bool); ok {
			dst.SetBool(b)
			return
		}
		reject(errs, path, "want true or false, got %v", raw)
	case intKind:
		if n, ok := raw.(int64); ok {
			if n < -maxSafeInt || n > maxSafeInt {
				reject(errs, path, "want an integer within ±(2^53 - 1), got %d", n)
				return
			}
			if !dst.OverflowInt(n) {
				dst.SetInt(n)
				return
			}
		}
		reject(errs, path, "want an integer, got %v", raw)
	case uintKind:
		if n, ok := raw.(int64); ok && n >= 0 {
			if n > maxSafeInt {
				reject(errs, path, "want a non-negative integer within 2^53 - 1, got %d", n)
				return
			}
			if !dst.OverflowUint(uint64(n)) {
				dst.SetUint(uint64(n))
				return
			}
		}
		reject(errs, path, "want a non-negative integer, got %v", raw)
	case floatKind:
		var f float64
		switch raw := raw.(type) {
		case float64:
			f = raw
		case int64:
			f = float64(raw)
		default:
			reject(errs, path, "want a number, got %v", raw)
			return
		}
		if math.IsNaN(f) || math.IsInf(f, 0) {
			reject(errs, path, "want a finite number, got %v", raw)
			return
		}
		dst.SetFloat(f)
	case optionalKind, structKind, mapKind, sliceKind, unsupportedKind:
		panic(fmt.Sprintf("document: unsupported scalar type %v at %s", dst.Type(), path))
	}
}

// structFields maps each field's name to its index.
func structFields(t reflect.Type) map[string]int {
	fields := make(map[string]int, t.NumField())
	for i := range t.NumField() {
		field := t.Field(i)
		if !field.IsExported() {
			continue
		}
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if name == "-" {
			continue
		}
		if name == "" || field.Anonymous {
			panic(fmt.Sprintf("document: field %s.%s needs a json tag naming it and must not be embedded", t, field.Name))
		}
		if strings.Contains(name, ".") {
			panic(fmt.Sprintf("document: field %s.%s has a json name containing \".\"", t, field.Name))
		}
		if _, repeated := fields[name]; repeated {
			panic(fmt.Sprintf("document: %s names two fields %q", t, name))
		}
		fields[name] = i
	}
	return fields
}

// sliceItems returns raw's elements when raw is a list. TOML array-of-tables
// values decode as []map[string]any, while JSON and inline TOML arrays decode
// as []any.
func sliceItems(raw any) ([]any, bool) {
	switch raw := raw.(type) {
	case []any:
		return raw, true
	case []map[string]any:
		items := make([]any, len(raw))
		for i, table := range raw {
			items[i] = table
		}
		return items, true
	default:
		return nil, false
	}
}

// checkType panics on a type the codec does not support, wherever it occurs,
// so a bad type fails on first use rather than only when a value is present.
func checkType(t reflect.Type) {
	switch kindOf(t) {
	case optionalKind:
		inner := reflect.Zero(t).Interface().(optional).valueType()
		k := kindOf(inner)
		if !k.scalar() && k != structKind {
			panic(fmt.Sprintf("document: Optional[%v] is not supported; use a scalar or struct", inner))
		}
		checkType(inner)
	case structKind:
		for _, index := range structFields(t) {
			checkType(t.Field(index).Type)
		}
	case mapKind:
		if t.Key().Kind() != reflect.String {
			panic(fmt.Sprintf("document: map type %v needs string keys", t))
		}
		k := kindOf(t.Elem())
		if !k.scalar() && k != structKind {
			panic(fmt.Sprintf("document: map element type %v is not supported; use a scalar or struct", t.Elem()))
		}
		checkType(t.Elem())
	case sliceKind:
		k := kindOf(t.Elem())
		if !k.scalar() && k != structKind {
			panic(fmt.Sprintf("document: slice element type %v is not supported; use a scalar or struct", t.Elem()))
		}
		checkType(t.Elem())
	case textKind, boolKind, intKind, uintKind, floatKind:
	case unsupportedKind:
		panic(fmt.Sprintf("document: type %v is not supported", t))
	}
}

// kind is how the codec treats a Go type.
type kind int

const (
	unsupportedKind kind = iota
	optionalKind
	structKind
	mapKind
	sliceKind
	textKind
	boolKind
	intKind
	uintKind
	floatKind
)

// kindsByReflectKind classifies every reflect.Kind the codec supports.
var kindsByReflectKind = map[reflect.Kind]kind{
	reflect.Struct:  structKind,
	reflect.Map:     mapKind,
	reflect.Slice:   sliceKind,
	reflect.String:  textKind,
	reflect.Bool:    boolKind,
	reflect.Int:     intKind,
	reflect.Int8:    intKind,
	reflect.Int16:   intKind,
	reflect.Int32:   intKind,
	reflect.Int64:   intKind,
	reflect.Uint:    uintKind,
	reflect.Uint8:   uintKind,
	reflect.Uint16:  uintKind,
	reflect.Uint32:  uintKind,
	reflect.Uint64:  uintKind,
	reflect.Float32: floatKind,
	reflect.Float64: floatKind,
}

func kindOf(t reflect.Type) kind {
	if isOptional(t) {
		return optionalKind
	}
	return kindsByReflectKind[t.Kind()]
}

// scalar reports whether k is a single value with one text form.
func (k kind) scalar() bool {
	switch k {
	case textKind, boolKind, intKind, uintKind, floatKind:
		return true
	case unsupportedKind, optionalKind, structKind, mapKind, sliceKind:
		return false
	}
	panic(fmt.Sprintf("document: unknown kind %d", k))
}
