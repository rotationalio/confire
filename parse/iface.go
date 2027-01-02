package parse

import (
	"encoding"
	"reflect"

	"go.rtnl.ai/confire/internal/structs"
)

// Decoder has the same semantics as Setter, but takes higher precedence.
type Decoder interface {
	Decode(value string) error
}

// Setter is implemented by types can self-deserialize values.
// Any type that implements flag.Value also implements Setter.
type Setter interface {
	Set(value string) error
}

// Returns true if the field implements one of the decodable interfaces.
func IsDecodable(field *structs.Field) bool {
	return DecoderFrom(field) != nil || SetterFrom(field) != nil || TextUnmarshalerFrom(field) != nil || BinaryUnmarshalerFrom(field) != nil
}

// Attempts to get a Decoder variable from the specified field.
func DecoderFrom(field *structs.Field) (d Decoder) {
	d, _ = structs.As[Decoder](field.Reflect())
	return d
}

// Attempts to get a Setter variable from the specified field.
func SetterFrom(field *structs.Field) (s Setter) {
	s, _ = structs.As[Setter](field.Reflect())
	return s
}

// Attempts to get an encoding.TextUnmarshaler variable from the specified field.
func TextUnmarshalerFrom(field *structs.Field) (t encoding.TextUnmarshaler) {
	t, _ = structs.As[encoding.TextUnmarshaler](field.Reflect())
	return t
}

// Attempts to get an encoding.BinaryUnmarshaler variable from the specified field.
func BinaryUnmarshalerFrom(field *structs.Field) (b encoding.BinaryUnmarshaler) {
	b, _ = structs.As[encoding.BinaryUnmarshaler](field.Reflect())
	return b
}

// Attempts to get a Decoder variable from the specified value.
func DecoderFromValue(field reflect.Value) (d Decoder) {
	d, _ = structs.As[Decoder](field)
	return d
}

// Attempts to get a Setter variable from the specified value.
func SetterFromValue(field reflect.Value) (s Setter) {
	s, _ = structs.As[Setter](field)
	return s
}

// Attempts to get an encoding.TextUnmarshaler variable from the specified value.
func TextUnmarshalerFromValue(field reflect.Value) (t encoding.TextUnmarshaler) {
	t, _ = structs.As[encoding.TextUnmarshaler](field)
	return t
}

// Attempts to get an encoding.BinaryUnmarshaler variable from the specified value.
func BinaryUnmarshalerFromValue(field reflect.Value) (b encoding.BinaryUnmarshaler) {
	b, _ = structs.As[encoding.BinaryUnmarshaler](field)
	return b
}
