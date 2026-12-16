// The dotted URL query form of a document: one key per leaf, named by the
// leaf's path.

package document

import (
	"fmt"
	"maps"
	"net/url"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

// Flatten encodes the struct v (or the struct it points to) as one dotted key
// per leaf. A slice of scalars becomes a repeated key, an unset Optional and
// an empty map or slice write no key, and floats are written losslessly.
func Flatten(v any) url.Values {
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Pointer {
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		panic(fmt.Sprintf("document: Flatten needs a struct, got %T", v))
	}
	checkType(rv.Type())
	checkDottedType(rv.Type())
	out := url.Values{}
	flatten("", rv, out)
	return out
}

// checkDottedType panics on types that have no flat dotted form (slices of
// structs).
func checkDottedType(t reflect.Type) {
	switch kindOf(t) {
	case optionalKind:
		checkDottedType(reflect.Zero(t).Interface().(optional).valueType())
	case structKind:
		for _, index := range structFields(t) {
			checkDottedType(t.Field(index).Type)
		}
	case mapKind:
		checkDottedType(t.Elem())
	case sliceKind:
		if !kindOf(t.Elem()).scalar() {
			panic(fmt.Sprintf("document: slice type %v is not supported; only slices of scalars have a dotted form", t))
		}
	case textKind, boolKind, intKind, uintKind, floatKind, unsupportedKind:
	}
}

func flatten(path string, v reflect.Value, out url.Values) {
	switch kindOf(v.Type()) {
	case optionalKind:
		if inner, set := v.Interface().(optional).reflectValue(); set {
			flatten(path, inner, out)
		}
	case structKind:
		fields := structFields(v.Type())
		for _, name := range slices.Sorted(maps.Keys(fields)) {
			flatten(join(path, name), v.Field(fields[name]), out)
		}
	case mapKind:
		keys := make([]string, 0, v.Len())
		for _, key := range v.MapKeys() {
			keys = append(keys, key.String())
		}
		slices.Sort(keys)
		for _, key := range keys {
			if key == "" || strings.Contains(key, ".") {
				panic(fmt.Sprintf("document: map key %q at %s has no dotted form", key, path))
			}
			flatten(join(path, key), v.MapIndex(reflect.ValueOf(key).Convert(v.Type().Key())), out)
		}
	case sliceKind:
		for i := range v.Len() {
			out.Add(path, formatScalar(v.Index(i)))
		}
	case textKind, boolKind, intKind, uintKind, floatKind:
		out.Add(path, formatScalar(v))
	case unsupportedKind:
		panic(fmt.Sprintf("document: unsupported type %v at %s", v.Type(), path))
	}
}

// formatScalar writes a scalar as text that decodes to the same value.
func formatScalar(v reflect.Value) string {
	switch kindOf(v.Type()) {
	case textKind:
		return v.String()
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

// Unflatten reads dotted keys into the tree Decode takes. A key's dotted path
// nests it in sections, and a repeated key becomes a list. An HTML form
// submits an empty input as an empty value, so Decode treats a key whose
// values are all blank as absent when it names a field, and blank values
// beside others are dropped. Values are trimmed of surrounding space. It rejects a key with an
// empty path segment and a key that is both a leaf and a section, as Errors.
func Unflatten(values url.Values) (map[string]any, error) {
	tree := map[string]any{}
	var errs Errors
	// Visit keys in order so a conflict names the same path every time.
	for _, key := range slices.Sorted(maps.Keys(values)) {
		var items []any
		for _, raw := range values[key] {
			if text := strings.TrimSpace(raw); text != "" {
				items = append(items, queryText(text))
			}
		}
		if len(items) == 0 && len(values[key]) > 0 {
			// Keep the key, so Decode still rejects it if it names no field.
			items = []any{blank}
		}
		if len(items) == 0 {
			continue
		}
		segments := strings.Split(key, ".")
		if slices.Contains(segments, "") {
			reject(&errs, key, items[0], "key has an empty path segment")
			continue
		}
		var value any = items
		if len(items) == 1 {
			value = items[0]
		}
		if !insert(tree, segments, value) {
			reject(&errs, key, items[0], "key is both a value and a section")
		}
	}
	if err := errs.Err(); err != nil {
		return nil, err
	}
	return tree, nil
}

// insert stores value at the path segments names, creating sections. It
// reports false when the path runs through a value or ends on a section.
func insert(tree map[string]any, segments []string, value any) bool {
	for _, segment := range segments[:len(segments)-1] {
		existing, ok := tree[segment]
		if !ok {
			section := map[string]any{}
			tree[segment] = section
			tree = section
			continue
		}
		section, isSection := existing.(map[string]any)
		if !isSection {
			return false
		}
		tree = section
	}
	last := segments[len(segments)-1]
	if _, exists := tree[last]; exists {
		return false
	}
	tree[last] = value
	return true
}
