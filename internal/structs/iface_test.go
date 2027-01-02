package structs_test

import (
	"reflect"
	"testing"
	"time"

	"go.rtnl.ai/confire/internal/structs"
	"go.rtnl.ai/x/assert"
)

func TestTimeIsZero(t *testing.T) {
	ts := time.Time{}
	var i any = ts

	_, ok := i.(structs.Zero)
	assert.Assert(t, ok, "time must implement the zero interface")

	var p any = &ts
	_, ok = p.(structs.Zero)
	assert.Assert(t, ok, "time pointer must implement the zero interface")
}

type namer interface {
	Name() string
}

type valueNamer struct{}

func (valueNamer) Name() string { return "value" }

type pointerNamer struct{}

func (*pointerNamer) Name() string { return "pointer" }

type namers struct {
	Value     valueNamer
	Pointer   pointerNamer
	Ref       *pointerNamer
	Interface namer
	Nil       namer
	Other     int
	private   valueNamer
}

func TestAs(t *testing.T) {
	spec := &namers{Ref: &pointerNamer{}, Interface: valueNamer{}, private: valueNamer{}}
	addressable := reflect.ValueOf(spec).Elem()
	readOnly := reflect.ValueOf(*spec)

	testCases := []struct {
		name     string
		value    reflect.Value
		expected string // empty if the value should not be a namer
	}{
		{"value receiver", addressable.FieldByName("Value"), "value"},
		{"value receiver, not addressable", readOnly.FieldByName("Value"), "value"},
		{"pointer receiver", addressable.FieldByName("Pointer"), "pointer"},
		{"pointer receiver, not addressable", readOnly.FieldByName("Pointer"), ""},
		{"pointer", readOnly.FieldByName("Ref"), "pointer"},
		{"interface", addressable.FieldByName("Interface"), "value"},
		{"nil interface", addressable.FieldByName("Nil"), ""},
		{"not implemented", addressable.FieldByName("Other"), ""},
		{"unexported", addressable.FieldByName("private"), ""},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			actual, ok := structs.As[namer](tc.value)
			assert.Equal(t, tc.expected != "", ok, "unexpected result of the type assertion")
			if ok {
				assert.Equal(t, tc.expected, actual.Name(), "the wrong value was returned")
			}
		})
	}
}

func TestAsAddress(t *testing.T) {
	spec := &namers{}
	actual, ok := structs.As[namer](reflect.ValueOf(spec).Elem().FieldByName("Pointer"))
	assert.Assert(t, ok, "the address of the field should be a namer")
	assert.Assert(t, actual == namer(&spec.Pointer), "the namer should be the address of the field, not a copy")
}
