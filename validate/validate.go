package validate

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"go.rtnl.ai/confire/errors"
	"go.rtnl.ai/confire/internal/structs"
)

const (
	tagRequired  = "required"
	tagValidator = "validate"
	tagIgnored   = "ignored"

	methodValidate = "Validate"
)

type Validator interface {
	Validate() error
}

// Validate runs the given struct through the validation workflow as follows: if the
// required tag is set to true and the field is zero-valued then an error is returned.
// Otherwise, if the field is a Validator its validate method is called. Finally if a
// built-in validator is specified by the validate tag, then it is applied to the field
// value. The invalid configuration is returned as a multi-error. If the validate tag
// is set to ignored or the field has no required/validate tag and is not a Validator,
// then no validation is applied to the field.
//
// The Validate method of the spec itself and of any nested struct is called once,
// whether it has a value or a pointer receiver. Pointer receivers require that spec is
// a pointer to a struct. The Validate method of a zero-valued field that is required is
// not called.
//
// A Validate method that is promoted from an embedded type is not called a second time
// through the struct that embeds it, and is not called at all if the embedded field is
// ignored. A struct that declares its own Validate method and embeds a validator has
// both methods called.
func Validate(spec any) (err error) {
	var infos []Info
	if infos, err = Gather(spec); err != nil {
		return err
	}

	errs := make(errors.ValidationErrors, 0, len(infos))
	for _, info := range infos {
		if verr := info.Validate.Validate(); verr != nil {
			if info.Field != nil {
				errs = append(errs, asValidationError(verr, info.Field.Name())...)
			} else {
				errs = append(errs, asValidationError(verr, "")...)
			}
		}
	}

	switch len(errs) {
	case 0:
		return nil
	case 1:
		return errs[0]
	default:
		return errs
	}
}

// Gather returns the validators of the spec and of its fields, including the fields of
// nested structs, in the order that Validate applies them. The validator of the spec
// itself comes first and has a nil Field. Nil pointers to structs are allocated.
func Gather(spec any) (infos []Info, err error) {
	var s *structs.Struct
	if s, err = structs.New(spec); err != nil {
		return nil, errors.ErrInvalidSpecification
	}

	// Create the infos to gather
	infos = make([]Info, 0, s.NumField()+1)

	// If the spec implements the Validate method, add it to the infos
	if validator, ok := ValidatorAs(s); ok && validator != nil && !coveredByEmbedded(indirect(reflect.TypeOf(spec))) {
		infos = append(infos, Info{Validate: validator})
	}

	var fields []Info
	if fields, err = gatherFields(s); err != nil {
		return nil, err
	}

	return append(infos, fields...), nil
}

// gatherFields returns the validators of the fields of s. It does not include the
// validator of s: for a nested struct that is collected by the field that holds it, so
// that it is only called once and its errors are reported with the field name.
func gatherFields(s *structs.Struct) (infos []Info, err error) {
	infos = make([]Info, 0, s.NumField())

	// Find validators for the fields
	for _, field := range s.Fields() {
		// If the field is unexported, skip the field
		if !field.IsExported() {
			continue
		}

		// If the ignored tag is set or the validator is set to ignored, skip the field
		if isTrue(field.Tag(tagIgnored)) || ignoreValidation(field.Tag(tagValidator)) {
			continue
		}

		// Handle pointers if necessary
		for field.Kind() == reflect.Pointer {
			if field.IsNil() {
				if field.TypeKind() != reflect.Struct {
					// nil pointer to a non-struct: leave it alone.
					break
				}

				// nil pointer to a struct: create a zero-instance
				if err = field.Init(); err != nil {
					panic(fmt.Errorf("could not create zero instance: %w", err))
				}
			}
			field = field.Elem()
		}

		// If this is a struct then gather validators for the nested fields
		if field.Kind() == reflect.Struct {
			var nested *structs.Struct
			if nested, err = structs.New(field.Pointer()); err != nil {
				return nil, errors.ErrInvalidSpecification
			}

			var subinfos []Info
			if subinfos, err = gatherFields(nested); err != nil {
				return nil, err
			}
			infos = append(infos, subinfos...)
		}

		// Chain validators together if necessary
		validators := make([]Validator, 0, 3)

		// Check if the required tag is set and add required validator if it is
		if isTrue(field.Tag(tagRequired)) {
			validators = append(validators, Required(field))
		}

		// Check if the field is a validator
		if validator := ValidatorFrom(field); validator != nil && !coveredByEmbedded(field.Type()) {
			validators = append(validators, validator)
		}

		// Check if there is a validator tag
		if validator := field.Tag(tagValidator); validator != "" {
			// Lookup the specified validator in the validation library.
			switch validator {
			case "required":
				validators = append(validators, Required(field))
			default:
				return nil, fmt.Errorf("unknown validator %q", validator)
			}
		}

		// If no validators were specified by the user, ignore this field
		if len(validators) == 0 {
			continue
		}

		info := Info{Field: field}
		if len(validators) == 1 {
			info.Validate = validators[0]
		} else {
			info.Validate = Many(validators...)
		}

		infos = append(infos, info)
	}

	return infos, nil
}

type Info struct {
	Field    *structs.Field // The actual field to get the validation info from (along with tags)
	Validate Validator      // The validator to apply to the field
}

// Attempts to get a Validator variable from the specified field.
func ValidatorFrom(field *structs.Field) (v Validator) {
	field.InterfaceFrom(func(i interface{}, ok *bool) { v, *ok = i.(Validator) })
	return v
}

// Attempts to get a Validator variable from the specified struct. Methods with a
// pointer receiver are only found if s wraps a pointer to a struct.
func ValidatorAs(s *structs.Struct) (Validator, bool) {
	v, ok := s.Interface().(Validator)
	return v, ok
}

func isTrue(s string) bool {
	b, _ := strconv.ParseBool(s)
	return b
}

func ignoreValidation(s string) bool {
	s = strings.ToLower(s)
	if s == "ignore" || s == "ignored" {
		return true
	}
	return false
}

func asValidationError(err error, source string) errors.ValidationErrors {
	out := make(errors.ValidationErrors, 0, 1)

	target := &errors.InvalidConfig{}
	if errors.As(err, &target) {
		return append(out, target)
	}

	if errs, ok := err.(errors.ValidationErrors); ok {
		out = append(out, errs...)
		return out
	}

	return append(out, errors.Wrap("", source, err.Error(), err))
}
