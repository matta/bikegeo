// Optional marks a field a document may leave unset, distinct from any value
// it could hold.

package document

import "reflect"

// Optional is a field that may be unset. Its zero value is unset. Decode
// leaves an absent key unset rather than storing T's zero value, Write shows
// an unset field as a comment, and MarshalJSON / WriteJSON omit it.
type Optional[T any] struct {
	value T
	set   bool
}

// Some returns an Optional set to value.
func Some[T any](value T) Optional[T] { return Optional[T]{value: value, set: true} }

// Get returns the value and whether it is set.
func (o Optional[T]) Get() (T, bool) { return o.value, o.set }

// optional lets the codec read an Optional of any T. Its methods are
// unexported, so only Optional implements it.
type optional interface {
	valueType() reflect.Type
	reflectValue() (reflect.Value, bool)
}

// optionalSetter lets the codec set an Optional of any T through a pointer.
type optionalSetter interface {
	setValue(reflect.Value)
}

func (o Optional[T]) valueType() reflect.Type { return reflect.TypeFor[T]() }

func (o *Optional[T]) setValue(v reflect.Value) {
	o.value = v.Interface().(T)
	o.set = true
}

func (o Optional[T]) reflectValue() (reflect.Value, bool) { return reflect.ValueOf(o.value), o.set }

var optionalType = reflect.TypeFor[optional]()

func isOptional(t reflect.Type) bool {
	return t.Kind() == reflect.Struct && t.Implements(optionalType)
}
