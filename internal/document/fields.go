// A description of a document struct's fields, found by reflection, for the
// field reference a command prints. It reports what the codec enforces; what a
// field means is the caller's doc comment.

package document

import (
	"fmt"
	"reflect"
)

// FieldKind is the kind of value a Field holds.
type FieldKind string

// The kinds of value a Field holds.
const (
	// KindSection is a table of further fields.
	KindSection FieldKind = "section"
	// KindText is a string.
	KindText FieldKind = "string"
	// KindNumber is a floating-point number.
	KindNumber FieldKind = "number"
	// KindInteger is a whole number.
	KindInteger FieldKind = "integer"
	// KindBoolean is true or false.
	KindBoolean FieldKind = "boolean"
)

// KeyPlaceholder stands for a map's key in a Field's path.
const KeyPlaceholder = "<key>"

// Field describes one field of a document struct.
type Field struct {
	// Path is the field's dotted path, with a map's key shown as
	// KeyPlaceholder and elements of a struct list shown with "[]".
	Path string
	// Owner and Name locate the field's doc comment: the Go name of the
	// struct that declares the field, and the field's name in a document.
	Owner, Name string
	// Struct is the Go name of a section's struct, "" for any other kind.
	Struct string
	Kind   FieldKind
	// Required means Decode rejects a document that lacks the field: it is
	// a plain scalar. Inside an optional section, it is required only when
	// the section is given.
	Required bool
	// Optional means the field may be unset, either itself or because it
	// is an Optional section.
	Optional bool
	// Repeated means the field is a list.
	Repeated bool
	// Keyed means the field is a map, and Path ends in KeyPlaceholder.
	Keyed bool
}

// Fields describes every field of the struct v (or the struct it points to) in
// declaration order. A section comes before its own fields.
func Fields(v any) []Field {
	t := reflect.TypeOf(v)
	if t != nil && t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t == nil || t.Kind() != reflect.Struct {
		panic(fmt.Sprintf("document: Fields needs a struct, got %T", v))
	}
	checkType(t)
	var out []Field
	describeStruct("", t, &out)
	return out
}

func describeStruct(path string, t reflect.Type, out *[]Field) {
	names := structFields(t)
	byIndex := make(map[int]string, len(names))
	for name, index := range names {
		byIndex[index] = name
	}
	for index := range t.NumField() {
		name, ok := byIndex[index]
		if !ok {
			continue
		}
		field := Field{Path: join(path, name), Owner: t.Name(), Name: name}
		ft := t.Field(index).Type
		if kindOf(ft) == optionalKind {
			field.Optional = true
			ft = reflect.Zero(ft).Interface().(optional).valueType()
		}
		switch kindOf(ft) {
		case structKind:
			field.Kind = KindSection
			field.Struct = ft.Name()
			*out = append(*out, field)
			describeStruct(field.Path, ft, out)
		case mapKind:
			field.Optional = true
			field.Keyed = true
			field.Path += "." + KeyPlaceholder
			if kindOf(ft.Elem()) == structKind {
				field.Kind = KindSection
				field.Struct = ft.Elem().Name()
				*out = append(*out, field)
				describeStruct(field.Path, ft.Elem(), out)
			} else {
				describeScalar(&field, ft.Elem())
				*out = append(*out, field)
			}
		case sliceKind:
			field.Optional = true
			field.Repeated = true
			if kindOf(ft.Elem()) == structKind {
				field.Kind = KindSection
				field.Struct = ft.Elem().Name()
				*out = append(*out, field)
				describeStruct(field.Path+"[]", ft.Elem(), out)
			} else {
				describeScalar(&field, ft.Elem())
				*out = append(*out, field)
			}
		case textKind, boolKind, intKind, uintKind, floatKind:
			describeScalar(&field, ft)
			field.Required = !field.Optional
			*out = append(*out, field)
		case unsupportedKind, optionalKind:
			panic(fmt.Sprintf("document: %s holds %v, which has no field description", field.Path, ft))
		}
	}
}

// describeScalar sets field's kind from the scalar type t.
func describeScalar(field *Field, t reflect.Type) {
	switch kindOf(t) {
	case textKind:
		field.Kind = KindText
	case boolKind:
		field.Kind = KindBoolean
	case intKind, uintKind:
		field.Kind = KindInteger
	case floatKind:
		field.Kind = KindNumber
	case unsupportedKind, optionalKind, structKind, mapKind, sliceKind:
		panic(fmt.Sprintf("document: %s holds %v, which has no field description", field.Path, t))
	}
}
