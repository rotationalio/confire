package validate_test

import (
	"testing"

	"go.rtnl.ai/confire/errors"
	"go.rtnl.ai/confire/validate"
	"go.rtnl.ai/x/assert"
)

// Counts the calls to the Validate methods of valueValidator and pointerValidator.
var validateCalls int

var errCounted = errors.New("counted")

type valueValidator struct {
	Name string
}

func (valueValidator) Validate() error {
	validateCalls++
	return errCounted
}

type pointerValidator struct {
	Name string
}

func (*pointerValidator) Validate() error {
	validateCalls++
	return errCounted
}

func TestValidateCalls(t *testing.T) {
	type nestedValue struct{ Nested valueValidator }
	type nestedPointer struct{ Nested pointerValidator }
	type pointerToValue struct{ Nested *valueValidator }
	type pointerToPointer struct{ Nested *pointerValidator }
	type deeplyNested struct{ Outer nestedPointer }

	testCases := []struct {
		name  string
		spec  any
		field string
	}{
		{"top level value receiver", &valueValidator{}, ""},
		{"top level pointer receiver", &pointerValidator{}, ""},
		{"top level value receiver passed by value", valueValidator{}, ""},
		{"nested value receiver", &nestedValue{}, "Nested"},
		{"nested pointer receiver", &nestedPointer{}, "Nested"},
		{"nil pointer field value receiver", &pointerToValue{}, "Nested"},
		{"nil pointer field pointer receiver", &pointerToPointer{}, "Nested"},
		{"set pointer field value receiver", &pointerToValue{&valueValidator{}}, "Nested"},
		{"set pointer field pointer receiver", &pointerToPointer{&pointerValidator{}}, "Nested"},
		{"deeply nested", &deeplyNested{}, "Nested"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			validateCalls = 0
			err := validate.Validate(tc.spec)
			assert.Equal(t, 1, validateCalls, "expected Validate to be called exactly once")

			// A single InvalidConfig, rather than ValidationErrors, means the error was
			// only reported once.
			target, ok := err.(*errors.InvalidConfig)
			assert.True(t, ok, "expected the error to be reported exactly once")
			assert.Equal(t, tc.field, target.Field(), "expected the error to name the field")
			assert.True(t, errors.Is(err, errCounted), "expected the error from Validate")
		})
	}
}

func TestValidateCallsRequired(t *testing.T) {
	type Specification struct {
		Nested valueValidator `required:"true"`
	}

	t.Run("zero", func(t *testing.T) {
		validateCalls = 0
		err := validate.Validate(&Specification{})
		assert.Equal(t, 0, validateCalls, "expected Validate not to be called on a missing struct")
		assert.True(t, errors.Is(err, errors.ErrMissingRequired), "expected only the required error")
	})

	t.Run("set", func(t *testing.T) {
		validateCalls = 0
		err := validate.Validate(&Specification{Nested: valueValidator{Name: "set"}})
		assert.Equal(t, 1, validateCalls, "expected Validate to be called exactly once")
		assert.True(t, errors.Is(err, errCounted), "expected the error from Validate")
	})
}
