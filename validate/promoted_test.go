package validate_test

import (
	"slices"
	"testing"

	"go.rtnl.ai/confire/validate"
	"go.rtnl.ai/x/assert"
)

// Records the names of the Validate methods that are called.
var validated []string

type BaseValue struct{}

func (BaseValue) Validate() error {
	validated = append(validated, "BaseValue")
	return nil
}

type BasePointer struct{}

func (*BasePointer) Validate() error {
	validated = append(validated, "BasePointer")
	return nil
}

type base struct{}

func (base) Validate() error {
	validated = append(validated, "base")
	return nil
}

type basePointer struct{}

func (*basePointer) Validate() error {
	validated = append(validated, "basePointer")
	return nil
}

type Level int

func (Level) Validate() error {
	validated = append(validated, "Level")
	return nil
}

type Generic[T any] struct{ Value T }

func (Generic[T]) Validate() error {
	validated = append(validated, "Generic")
	return nil
}

// Declares its own Validate method and embeds a validator.
type OwnValue struct{ BaseValue }

func (OwnValue) Validate() error {
	validated = append(validated, "OwnValue")
	return nil
}

type OwnPointer struct{ BaseValue }

func (*OwnPointer) Validate() error {
	validated = append(validated, "OwnPointer")
	return nil
}

type OwnIgnored struct {
	BaseValue `ignored:"true"`
}

func (OwnIgnored) Validate() error {
	validated = append(validated, "OwnIgnored")
	return nil
}

type Middle struct{ BaseValue }

type Visible struct{ base }

type hidden struct{ BaseValue }

type hiddenIgnored struct {
	BaseValue `ignored:"true"`
}

// If the check for promoted methods stops working, the embedded cases that expect a
// single call fail.
func TestValidateEmbedded(t *testing.T) {
	testCases := []struct {
		name     string
		spec     any
		expected []string
	}{
		{"value receiver", &struct{ BaseValue }{}, []string{"BaseValue"}},
		{"pointer receiver", &struct{ BasePointer }{}, []string{"BasePointer"}},
		{"pointer field value receiver", &struct{ *BaseValue }{}, []string{"BaseValue"}},
		{"pointer field pointer receiver", &struct{ *BasePointer }{}, []string{"BasePointer"}},
		{"deeply embedded", &struct{ Middle }{}, []string{"BaseValue"}},
		{"embedded in a nested struct", &struct{ Nested Middle }{}, []string{"BaseValue"}},
		{"non-struct type", &struct{ Level }{}, []string{"Level"}},
		{"generic type", &struct{ Generic[int] }{}, []string{"Generic"}},
		{"interface", &struct{ validate.Validator }{BaseValue{}}, []string{"BaseValue"}},
		{"unexported value receiver", &struct{ base }{}, []string{"base"}},
		{"unexported pointer receiver", &struct{ basePointer }{}, []string{"basePointer"}},
		{"unexported in a nested struct", &struct{ Nested Visible }{}, []string{"base"}},
		{"exported embeds unexported", &struct{ Visible }{}, []string{"base"}},
		{"unexported embeds exported", &struct{ hidden }{}, []string{"BaseValue"}},
		{"own value receiver", &OwnValue{}, []string{"OwnValue", "BaseValue"}},
		{"own pointer receiver", &OwnPointer{}, []string{"OwnPointer", "BaseValue"}},
		{"two embedded", &struct {
			BaseValue
			BasePointer
		}{}, []string{"BaseValue", "BasePointer"}},
		{"ignored", &struct {
			BaseValue `ignored:"true"`
		}{}, nil},
		{"validation ignored", &struct {
			BasePointer `validate:"ignore"`
		}{}, nil},
		{"unexported ignored", &struct {
			base `validate:"ignore"`
		}{}, nil},
		{"ignored inside unexported", &struct{ hiddenIgnored }{}, nil},
		{"own with ignored", &OwnIgnored{}, []string{"OwnIgnored"}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			validated = nil
			err := validate.Validate(tc.spec)
			assert.Ok(t, err)
			assert.True(t, slices.Equal(tc.expected, validated), "expected calls %v, got %v", tc.expected, validated)
		})
	}
}
