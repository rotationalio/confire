/*
Package structs helps with reflection and is based on the archived
github.com/fatih/structs package.

Deprecated: structs is an implementation detail of confire and will be removed in v2.
Use the reflect package instead. Until then, the names here are aliases of the types
that confire uses, so that existing code keeps compiling, including code that uses
env.Info, validate.Info, validate.Required, or parse.ParseField.
*/
package structs

import "go.rtnl.ai/confire/internal/structs"

// Struct encapsulates a struct type to provide reflection around the struct.
//
// It has the methods Field, Fields, HasZero, Implements, Interface, IsPointer, IsZero,
// Name, Names, and NumField.
//
// Deprecated: use the reflect package instead.
type Struct = structs.Struct

// Field represents a single struct field and encapsulates high-level functionality for
// managing and working with the field using the reflect package.
//
// It has the methods CanAddr, CanSet, Elem, Fields, Init, InterfaceFrom, IsEmbedded,
// IsExported, IsNil, IsZero, Kind, Name, Pointer, Reflect, Set, Tag, Type, TypeKind,
// Value, and Zero.
//
// Deprecated: use reflect.StructField and reflect.Value instead.
type Field = structs.Field

// Zero is implemented by types that can report whether they are zero-valued, such as
// time.Time.
//
// Deprecated: declare the interface where it is needed instead.
type Zero = structs.Zero

// New returns a wrapped struct ready for reflection. It returns an error if the spec
// is not a struct or a pointer to a struct.
//
// Deprecated: use reflect.ValueOf instead.
func New(spec any) (*Struct, error) {
	return structs.New(spec)
}

// IsStruct returns true if the given variable is a struct or a pointer to a struct.
//
// Deprecated: use the reflect package instead.
func IsStruct(spec any) bool {
	return structs.IsStruct(spec)
}
