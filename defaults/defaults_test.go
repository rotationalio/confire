package defaults_test

import (
	"strings"
	"testing"
	"time"

	"go.rtnl.ai/confire/defaults"
	"go.rtnl.ai/confire/errors"
	"go.rtnl.ai/x/assert"
)

type Specification struct {
	Embedded
	EmbeddedDefault     `default:"apple"`
	Debug               bool           `default:"true"`
	Port                int            `default:"8888"`
	Rate                float32        `default:"0.5"`
	User                string         `default:"admin"`
	TTL                 uint32         `default:"60"`
	Timeout             time.Duration  `default:"5m"`
	Epoch               time.Time      `default:"2020-02-20T14:22:22.000Z"`
	AdminUsers          []string       `default:"apples,pears,oranges"`
	MagicNumbers        []int          `default:"2,4,6,8"`
	ColorCodes          map[string]int `default:"red:1,blue:2,green:3"`
	NestedSpecification struct {
		PropertyA string `default:"inner"`
		PropertyB string `default:"fuzzybydefault"`
	}
	NestedPtr       *Embedded
	NestedDefault   *EmbeddedDefault `default:"pear"`
	AfterNested     string           `default:"after"`
	NoDefaultString string
	NoDefaultNum    int64
	NoDefaultTime   time.Time
	NoDefaultNested struct {
		PropertyA string
		PropertyB string
	}
	NoDefaultDuration time.Duration
}

type Embedded struct {
	Enabled bool     `default:"true"`
	EmPort  int      `default:"443"`
	Langs   []string `default:"en,fr"`
}

type EmbeddedDefault struct {
	ValueA string
	ValueB int64
}

func (e *EmbeddedDefault) Decode(v string) error {
	if v == "apple" {
		e.ValueA = "apple"
		e.ValueB = 42
		return nil
	}

	if v == "pear" {
		e.ValueA = "pear"
		e.ValueB = 109
		return nil
	}

	return errors.New("unknown embedded default")
}

func TestDefaults(t *testing.T) {
	spec := Specification{}
	err := defaults.Process(&spec)
	assert.Ok(t, err)

	assert.True(t, spec.Enabled)
	assert.Equal(t, 443, spec.EmPort)
	assert.Equal(t, []string{"en", "fr"}, spec.Langs)
	assert.Equal(t, "apple", spec.ValueA)
	assert.Equal(t, int64(42), spec.ValueB)
	assert.True(t, spec.Debug)
	assert.Equal(t, 8888, spec.Port)
	assert.Equal(t, float32(0.5), spec.Rate)
	assert.Equal(t, "admin", spec.User)
	assert.Equal(t, uint32(60), spec.TTL)
	assert.Equal(t, 5*time.Minute, spec.Timeout)
	assert.Equal(t, time.Date(2020, 2, 20, 14, 22, 22, 0, time.UTC), spec.Epoch)
	assert.Equal(t, []string{"apples", "pears", "oranges"}, spec.AdminUsers)
	assert.Equal(t, []int{2, 4, 6, 8}, spec.MagicNumbers)
	assert.Equal(t, map[string]int{"red": 1, "blue": 2, "green": 3}, spec.ColorCodes)
	assert.Equal(t, "inner", spec.NestedSpecification.PropertyA)
	assert.Equal(t, "fuzzybydefault", spec.NestedSpecification.PropertyB)
	assert.True(t, spec.NestedPtr.Enabled)
	assert.Equal(t, 443, spec.NestedPtr.EmPort)
	assert.Equal(t, []string{"en", "fr"}, spec.NestedPtr.Langs)
	assert.Equal(t, "pear", spec.NestedDefault.ValueA)
	assert.Equal(t, int64(109), spec.NestedDefault.ValueB)
	assert.Equal(t, "after", spec.AfterNested)
	assert.Equal(t, "", spec.NoDefaultString)
	assert.Equal(t, int64(0), spec.NoDefaultNum)
	assert.Equal(t, time.Time{}, spec.NoDefaultTime)
	assert.Equal(t, "", spec.NoDefaultNested.PropertyA)
	assert.Equal(t, "", spec.NoDefaultNested.PropertyB)
	assert.Equal(t, time.Duration(0), spec.NoDefaultDuration)

}

type Node struct {
	Name string `default:"node"`
	Next *Node
}

type Parent struct {
	Child *Child
}

type Child struct {
	Parent *Parent
}

func TestRecursiveType(t *testing.T) {
	testCases := []struct {
		name  string
		spec  any
		field string
	}{
		{"pointer to itself", &Node{}, "Next"},
		{"through another struct", &struct{ Root Parent }{}, "Root.Child.Parent"},
		{"pointer that is set", &Node{Next: &Node{}}, "Next"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := defaults.Process(tc.spec)
			assert.ErrorIs(t, err, errors.ErrRecursiveType, "expected a recursive type error")
			assert.True(t, strings.Contains(err.Error(), tc.field+" has type"), "expected the error to name the field, got %q", err)
		})
	}
}

// Nil pointers to structs are allocated even if the struct has no defaults.
func TestNilStructPointers(t *testing.T) {
	type Empty struct{ Name string }

	spec := struct {
		Empty  *Empty
		Nested *struct{ Empty *Empty }
		Number *int
		Double **Empty
	}{}

	err := defaults.Process(&spec)
	assert.Ok(t, err)
	assert.True(t, spec.Empty != nil, "expected the struct pointer to be allocated")
	assert.True(t, spec.Nested != nil && spec.Nested.Empty != nil, "expected nested struct pointers to be allocated")
	assert.True(t, spec.Number == nil, "expected a pointer to a non-struct to stay nil")
	assert.True(t, spec.Double == nil, "expected a pointer to a pointer to stay nil")
}
