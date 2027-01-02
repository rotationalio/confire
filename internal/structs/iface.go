package structs

import "reflect"

// Zero is implemented by types that can report whether they are zero-valued.
type Zero interface {
	IsZero() bool
}

// As returns the value of v as a T, which is usually an interface type. If the value
// does not implement T but its address does, as with methods that have a pointer
// receiver, the address is returned. The address is only checked if v is addressable.
//
// It returns false if neither implements T, or if v was obtained from an unexported
// field.
func As[T any](v reflect.Value) (t T, ok bool) {
	if !v.CanInterface() {
		return t, false
	}

	if t, ok = reflect.TypeAssert[T](v); !ok && v.CanAddr() {
		t, ok = reflect.TypeAssert[T](v.Addr())
	}

	return t, ok
}

func zeroFrom(field reflect.Value) (z Zero) {
	z, _ = As[Zero](field)
	return z
}
