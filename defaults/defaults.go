/*
Package default allows users to initialize structs with default values as defined in
struct tags. The default values are parsed from the struct tag string in the same way
that environment variables from the confire env package are parsed.
*/
package defaults

import (
	"iter"
	"reflect"

	"go.rtnl.ai/confire/errors"
	"go.rtnl.ai/confire/internal/structs"
	"go.rtnl.ai/confire/internal/walk"
	"go.rtnl.ai/confire/parse"
)

const tagDefault = "default"

// Process a struct to add the defaults from the default struct tag, parsing the struct
// tag string into the correct type using the same methodology as processing environment
// variables. Most types are parsed using the strconv package (time.Duration is handled
// specially). If the type implements Decoder, Setter, TextUnmarshaler, or
// BinaryUnmarshaler, then those decoders are used to parse the default value.
//
// Nil pointers to structs are allocated. A struct type that contains a pointer to
// itself is not supported and returns errors.ErrRecursiveType.
func Process(spec any) (err error) {
	var s *structs.Struct
	if s, err = structs.New(spec); err != nil || !s.IsPointer() {
		return errors.ErrInvalidSpecification
	}

	return process(walk.Fields(spec))
}

// process sets the default values of the fields and of the fields of nested structs.
func process(fields iter.Seq2[*walk.Item, error]) (err error) {
	for item, werr := range fields {
		if werr != nil {
			return werr
		}

		// Nil pointers to structs are allocated, whether or not a default is set.
		if err = item.Attach(); err != nil {
			return err
		}

		// A default value sets the whole field, otherwise look for nested defaults.
		if value := item.Field.Tag(tagDefault); value != "" {
			err = parse.ParseField(value, item.Field)
		} else if item.Field.Kind() == reflect.Struct {
			err = process(item.Fields())
		}

		if err != nil {
			return err
		}
	}

	return nil
}

// MustProcess is the same as Process but panics if an error occurs
func MustProcess(spec any) {
	if err := Process(spec); err != nil {
		panic(err)
	}
}

// SetDefaults is an alias of Process
var SetDefaults func(spec any) error = Process
