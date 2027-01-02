/*
Package walk iterates over the fields of a struct and of the structs nested in it, so
that the packages that fill and check a config share one traversal.

The caller decides whether to walk a nested struct by ranging over the fields of the
item that holds it, either before or after it handles the item itself:

	for item, err := range walk.Fields(spec) {
		if err != nil {
			return err
		}

		for nested, err := range item.Fields() {
			// ...
		}
	}
*/
package walk

import (
	"iter"
	"reflect"

	"go.rtnl.ai/confire/errors"
	"go.rtnl.ai/confire/internal/structs"
)

// Item is an exported field found by walking a struct.
type Item struct {
	// Field is the field that was found. Non-nil pointers are followed, so the field
	// of a pointer has the value that it points to and the tags of the pointer.
	Field *structs.Field

	// Path is the names of the fields that lead to this one and its own name, joined
	// by dots, such as "Database.URL". Embedded structs are named by their type.
	Path string

	// Parent is the item of the struct that has this field, or nil if the field
	// belongs to the struct being walked.
	Parent *Item
}

// Fields returns an iterator over the exported fields of spec, which must be a struct
// or a pointer to a struct; otherwise errors.ErrNotAStruct is yielded with a nil item.
// Fields can only be set if spec is a pointer. Nil pointers are yielded as they are.
//
// Struct tags are not interpreted: the caller skips the fields that it ignores.
func Fields(spec any) iter.Seq2[*Item, error] {
	return func(yield func(*Item, error) bool) {
		value := reflect.ValueOf(spec)
		if value.Kind() == reflect.Pointer {
			value = value.Elem()
		}

		if value.Kind() != reflect.Struct {
			yield(nil, errors.ErrNotAStruct)
			return
		}

		walk(value, nil, yield)
	}
}

// Fields returns an iterator over the exported fields of the struct that the item
// holds. It yields nothing if the item is not a struct or is a nil pointer to one.
func (i *Item) Fields() iter.Seq2[*Item, error] {
	return func(yield func(*Item, error) bool) {
		if value := i.Field.Reflect(); value.Kind() == reflect.Struct {
			walk(value, i, yield)
		}
	}
}

// IsEmbedded returns true if the item is an embedded field.
func (i *Item) IsEmbedded() bool {
	return i.Field.IsEmbedded()
}

// walk yields the exported fields of a struct value.
func walk(value reflect.Value, parent *Item, yield func(*Item, error) bool) {
	for sf, fv := range value.Fields() {
		if !sf.IsExported() {
			continue
		}

		field := structs.NewField(sf, fv)
		for field.Kind() == reflect.Pointer && !field.IsNil() {
			field = field.Elem()
		}

		item := &Item{Field: field, Path: sf.Name, Parent: parent}
		if parent != nil {
			item.Path = parent.Path + "." + sf.Name
		}

		if !yield(item, nil) {
			return
		}
	}
}
