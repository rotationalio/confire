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

A nil pointer to a struct does not hide the fields of that struct: the walker
allocates a new value for it and walks that. The new value is not part of the config
until the caller asks for it with Item.Attach, so that walking a config does not
change it.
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
	// Field is the field that was found. Pointers are followed, so the field of a
	// pointer has the value that it points to and the tags of the pointer. The value
	// of a nil pointer to a struct is a new struct, which Attach puts in the config.
	// Other nil pointers are not followed.
	Field *structs.Field

	// Path is the names of the fields that lead to this one and its own name, joined
	// by dots, such as "Database.URL". Embedded structs are named by their type.
	Path string

	// Parent is the item of the struct that has this field, or nil if the field
	// belongs to the struct being walked.
	Parent *Item

	// If the field is a nil pointer to a struct, pointer is that nil pointer and
	// value is the new struct that Attach points it to.
	pointer reflect.Value
	value   reflect.Value
}

// Fields returns an iterator over the exported fields of spec, which must be a struct
// or a pointer to a struct; otherwise errors.ErrNotAStruct is yielded with a nil item.
// Fields can only be set, and nil pointers attached, if spec is a pointer.
//
// A new struct is allocated for every nil pointer to a struct that is yielded, whether
// or not the caller walks or attaches it.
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
// holds. It yields nothing if the item is not a struct.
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

// Attach sets the nil pointers that lead to the item, and that of the item itself, to
// the structs that the walker allocated for them, so that changes to Item.Field are
// part of the config. Pointers that are already set are left as they are, and it does
// nothing if there are no nil pointers.
//
// It returns errors.ErrNotSettable if a pointer cannot be set because the walked spec
// was not a pointer.
func (i *Item) Attach() error {
	for item := i; item != nil; item = item.Parent {
		if !item.pointer.IsValid() || !item.pointer.IsNil() {
			continue
		}

		if !item.pointer.CanSet() {
			return errors.ErrNotSettable
		}

		item.pointer.Set(item.value)
	}
	return nil
}

// walk yields the exported fields of a struct value.
func walk(value reflect.Value, parent *Item, yield func(*Item, error) bool) {
	for sf, fv := range value.Fields() {
		if !sf.IsExported() {
			continue
		}

		item := &Item{Path: sf.Name, Parent: parent}
		if parent != nil {
			item.Path = parent.Path + "." + sf.Name
		}

		for fv.Kind() == reflect.Pointer {
			if fv.IsNil() {
				if fv.Type().Elem().Kind() != reflect.Struct {
					break
				}

				item.pointer, item.value = fv, reflect.New(fv.Type().Elem())
				fv = item.value.Elem()
				continue
			}
			fv = fv.Elem()
		}
		item.Field = structs.NewField(sf, fv)

		if !yield(item, nil) {
			return
		}
	}
}
