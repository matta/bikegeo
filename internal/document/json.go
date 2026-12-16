// Reading and writing a document struct as JSON without null. Whole numbers
// stay distinct from decimals, duplicate keys and trailing tokens are
// rejected, unset Optional fields and empty collections are omitted, and -0
// is normalized to 0.

package document

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"reflect"
	"strconv"
	"strings"
)

// ReadJSON parses a JSON object from r into the format-neutral tree Decode
// takes. The root must be a JSON object with no trailing tokens and no
// duplicate keys. Integer literals without a decimal point or exponent decode
// as int64 so Decode keeps whole numbers distinct from decimals; JSON null
// stays nil so Decode reports every null with its field path.
func ReadJSON(r io.Reader) (map[string]any, error) {
	dec := json.NewDecoder(r)
	dec.UseNumber()

	tok, err := dec.Token()
	if errors.Is(err, io.EOF) {
		return nil, errors.New("read JSON document: empty input")
	}
	if err != nil {
		return nil, fmt.Errorf("read JSON document: %w", err)
	}
	if tok != json.Delim('{') {
		return nil, errors.New("read JSON document: root must be a JSON object")
	}

	tree, err := readJSONObject(dec, "")
	if err != nil {
		return nil, err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		if err != nil {
			return nil, fmt.Errorf("read JSON document: %w", err)
		}
		return nil, errors.New("read JSON document: unexpected trailing token")
	}
	return tree, nil
}

func readJSONObject(dec *json.Decoder, path string) (map[string]any, error) {
	obj := map[string]any{}
	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			return nil, fmt.Errorf("read JSON document: %w", err)
		}
		key, ok := keyTok.(string)
		if !ok {
			return nil, fmt.Errorf("read JSON document: expected string key, got %v", keyTok)
		}
		keyPath := join(path, key)
		if _, dup := obj[key]; dup {
			return nil, fmt.Errorf("read JSON document: duplicate key %q", keyPath)
		}
		val, err := readJSONValue(dec, keyPath)
		if err != nil {
			return nil, err
		}
		obj[key] = val
	}
	end, err := dec.Token()
	if err != nil {
		return nil, fmt.Errorf("read JSON document: %w", err)
	}
	if end != json.Delim('}') {
		return nil, fmt.Errorf("read JSON document: expected '}', got %v", end)
	}
	return obj, nil
}

func readJSONArray(dec *json.Decoder, path string) ([]any, error) {
	var items []any
	for i := 0; dec.More(); i++ {
		val, err := readJSONValue(dec, fmt.Sprintf("%s[%d]", path, i))
		if err != nil {
			return nil, err
		}
		items = append(items, val)
	}
	end, err := dec.Token()
	if err != nil {
		return nil, fmt.Errorf("read JSON document: %w", err)
	}
	if end != json.Delim(']') {
		return nil, fmt.Errorf("read JSON document: expected ']', got %v", end)
	}
	if items == nil {
		return []any{}, nil
	}
	return items, nil
}

func readJSONValue(dec *json.Decoder, path string) (any, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, fmt.Errorf("read JSON document: %w", err)
	}
	switch tok := tok.(type) {
	case json.Delim:
		switch tok {
		case '{':
			return readJSONObject(dec, path)
		case '[':
			return readJSONArray(dec, path)
		default:
			return nil, fmt.Errorf("read JSON document: unexpected delimiter %q", tok)
		}
	case json.Number:
		return parseJSONNumber(string(tok))
	case string, bool, nil:
		return tok, nil
	default:
		return nil, fmt.Errorf("read JSON document: unexpected token %T", tok)
	}
}

// parseJSONNumber turns an integer literal into int64 and any decimal or
// exponent literal into float64. Numbers whose magnitude overflows int64 fall
// back to float64 (possibly ±Inf, which Decode rejects at the field's path).
func parseJSONNumber(raw string) (any, error) {
	if !strings.ContainsAny(raw, ".eE") {
		if n, err := strconv.ParseInt(raw, 10, 64); err == nil {
			return n, nil
		}
	}
	f, err := strconv.ParseFloat(raw, 64)
	if err != nil && !errors.Is(err, strconv.ErrRange) {
		return nil, fmt.Errorf("read JSON document: invalid number %q: %w", raw, err)
	}
	return f, nil
}

// MarshalJSON encodes the struct v (or the struct it points to) as compact
// JSON that ReadJSON and Decode turn back into v. Unset Optional fields, empty
// slices and maps, and non-Optional structs whose own fields are all omitted
// are left out; no null is ever written, and -0 is normalized to 0.
func MarshalJSON(v any) ([]byte, error) {
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Pointer {
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		panic(fmt.Sprintf("document: MarshalJSON needs a struct, got %T", v))
	}
	checkType(rv.Type())
	var buf bytes.Buffer
	if err := writeJSONStruct(&buf, "", rv); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// WriteJSON writes the struct v (or the struct it points to) as indented JSON
// with a trailing newline.
func WriteJSON(w io.Writer, v any) error {
	compact, err := MarshalJSON(v)
	if err != nil {
		return err
	}
	var indented bytes.Buffer
	if err := json.Indent(&indented, compact, "", "  "); err != nil {
		return err
	}
	indented.WriteByte('\n')
	_, err = w.Write(indented.Bytes())
	return err
}

func writeJSONStruct(buf *bytes.Buffer, path string, v reflect.Value) error {
	buf.WriteByte('{')
	fields := structFields(v.Type())
	names := make([]string, v.NumField())
	for name, index := range fields {
		names[index] = name
	}
	wrote := false
	for index, name := range names {
		if name == "" {
			continue
		}
		fieldPath := join(path, name)
		value := v.Field(index)
		wasOptional := false
		if kindOf(value.Type()) == optionalKind {
			inner, set := value.Interface().(optional).reflectValue()
			if !set {
				continue
			}
			wasOptional = true
			value = inner
		}
		var elem bytes.Buffer
		switch kindOf(value.Type()) {
		case structKind:
			if err := writeJSONStruct(&elem, fieldPath, value); err != nil {
				return err
			}
			// Omit a plain nested struct whose own fields were all omitted,
			// since Decode restores its zero value when absent. A set
			// Optional struct is always written so its presence round-trips.
			if !wasOptional && elem.Len() == 2 { // "{}"
				continue
			}
		case mapKind:
			if value.Len() == 0 {
				continue
			}
			if err := writeJSONMap(&elem, fieldPath, value); err != nil {
				return err
			}
		case sliceKind:
			if value.Len() == 0 {
				continue
			}
			if err := writeJSONSlice(&elem, fieldPath, value); err != nil {
				return err
			}
		case textKind, boolKind, intKind, uintKind, floatKind:
			if err := writeJSONScalar(&elem, fieldPath, value); err != nil {
				return err
			}
		case unsupportedKind, optionalKind:
			panic(fmt.Sprintf("document: %s holds %v, which has no JSON form", fieldPath, value.Type()))
		}
		if wrote {
			buf.WriteByte(',')
		}
		wrote = true
		writeJSONString(buf, name)
		buf.WriteByte(':')
		buf.Write(elem.Bytes())
	}
	buf.WriteByte('}')
	return nil
}

func writeJSONMap(buf *bytes.Buffer, path string, v reflect.Value) error {
	buf.WriteByte('{')
	for i, key := range sortedMapKeys(v) {
		if i > 0 {
			buf.WriteByte(',')
		}
		writeJSONString(buf, key)
		buf.WriteByte(':')
		elem := v.MapIndex(reflect.ValueOf(key).Convert(v.Type().Key()))
		keyPath := join(path, key)
		if kindOf(elem.Type()) == structKind {
			if err := writeJSONStruct(buf, keyPath, elem); err != nil {
				return err
			}
		} else {
			if err := writeJSONScalar(buf, keyPath, elem); err != nil {
				return err
			}
		}
	}
	buf.WriteByte('}')
	return nil
}

func writeJSONSlice(buf *bytes.Buffer, path string, v reflect.Value) error {
	buf.WriteByte('[')
	isStruct := kindOf(v.Type().Elem()) == structKind
	for i := range v.Len() {
		if i > 0 {
			buf.WriteByte(',')
		}
		elemPath := fmt.Sprintf("%s[%d]", path, i)
		if isStruct {
			if err := writeJSONStruct(buf, elemPath, v.Index(i)); err != nil {
				return err
			}
		} else {
			if err := writeJSONScalar(buf, elemPath, v.Index(i)); err != nil {
				return err
			}
		}
	}
	buf.WriteByte(']')
	return nil
}

func writeJSONScalar(buf *bytes.Buffer, path string, v reflect.Value) error {
	switch kindOf(v.Type()) {
	case textKind:
		writeJSONString(buf, v.String())
	case boolKind:
		buf.WriteString(strconv.FormatBool(v.Bool()))
	case intKind:
		n := v.Int()
		if n < -maxSafeInt || n > maxSafeInt {
			return fmt.Errorf("document: %s: integer %d exceeds ±(2^53 - 1)", path, n)
		}
		buf.WriteString(strconv.FormatInt(n, 10))
	case uintKind:
		n := v.Uint()
		if n > maxSafeInt {
			return fmt.Errorf("document: %s: integer %d exceeds 2^53 - 1", path, n)
		}
		buf.WriteString(strconv.FormatUint(n, 10))
	case floatKind:
		f := v.Float()
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return fmt.Errorf("document: %s: non-finite number %v has no JSON form", path, f)
		}
		if f == 0 {
			buf.WriteByte('0') // also writes -0 as 0
		} else {
			buf.WriteString(strconv.FormatFloat(f, 'g', -1, v.Type().Bits()))
		}
	case unsupportedKind, optionalKind, structKind, mapKind, sliceKind:
		panic(fmt.Sprintf("document: unsupported scalar type %v at %s", v.Type(), path))
	}
	return nil
}

// writeJSONString writes s as a JSON string without HTML-escaping <, >, or &.
func writeJSONString(buf *bytes.Buffer, s string) {
	var tmp bytes.Buffer
	enc := json.NewEncoder(&tmp)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(s); err != nil {
		panic(fmt.Sprintf("document: encode JSON string: %v", err))
	}
	// json.Encoder.Encode appends a trailing newline.
	b := tmp.Bytes()
	buf.Write(b[:len(b)-1])
}
