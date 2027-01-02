package walk_test

import (
	"iter"
	"reflect"
	"testing"

	"go.rtnl.ai/confire/errors"
	"go.rtnl.ai/confire/internal/walk"
	"go.rtnl.ai/x/assert"
)

type Embedded struct {
	Promoted string
}

type EmbeddedPointer struct {
	Indirect string
}

type hidden struct {
	Secret string
}

type Leaf struct {
	Value string `desc:"leaf value"`
}

type Branch struct {
	Leaf  Leaf
	Count int
}

type Tree struct {
	Embedded
	*EmbeddedPointer
	hidden
	Name    string
	Branch  Branch
	Pointer *Leaf
	Double  **Leaf
	Number  *int
	private Leaf
}

func newTree() *Tree {
	leaf := &Leaf{}
	number := 42
	return &Tree{
		EmbeddedPointer: &EmbeddedPointer{},
		Pointer:         &Leaf{},
		Double:          &leaf,
		Number:          &number,
		private:         Leaf{Value: "private"},
	}
}

// The paths of newTree in the order that the fields are declared, parents first.
var treePaths = []string{
	"Embedded", "Embedded.Promoted",
	"EmbeddedPointer", "EmbeddedPointer.Indirect",
	"Name",
	"Branch", "Branch.Leaf", "Branch.Leaf.Value", "Branch.Count",
	"Pointer", "Pointer.Value",
	"Double", "Double.Value",
	"Number",
}

// Returns the paths of all of the fields, with parents before or after their fields.
func paths(t *testing.T, fields iter.Seq2[*walk.Item, error], parentsFirst bool) (out []string) {
	t.Helper()
	for item, err := range fields {
		assert.Ok(t, err, "the walk should not fail")
		if parentsFirst {
			out = append(out, item.Path)
		}

		out = append(out, paths(t, item.Fields(), parentsFirst)...)

		if !parentsFirst {
			out = append(out, item.Path)
		}
	}
	return out
}

// Returns the item with the given path, walking all nested structs.
func find(t *testing.T, fields iter.Seq2[*walk.Item, error], path string) *walk.Item {
	t.Helper()
	for item, err := range fields {
		assert.Ok(t, err, "the walk should not fail")
		if item.Path == path {
			return item
		}

		if found := find(t, item.Fields(), path); found != nil {
			return found
		}
	}
	return nil
}

func TestFields(t *testing.T) {
	t.Run("parents first", func(t *testing.T) {
		assert.Equal(t, treePaths, paths(t, walk.Fields(newTree()), true), "unexported fields should be skipped")
	})

	t.Run("parents last", func(t *testing.T) {
		expected := []string{
			"Embedded.Promoted", "Embedded",
			"EmbeddedPointer.Indirect", "EmbeddedPointer",
			"Name",
			"Branch.Leaf.Value", "Branch.Leaf", "Branch.Count", "Branch",
			"Pointer.Value", "Pointer",
			"Double.Value", "Double",
			"Number",
		}
		assert.Equal(t, expected, paths(t, walk.Fields(newTree()), false), "nested fields should be walkable before their parent")
	})

	t.Run("struct value", func(t *testing.T) {
		assert.Equal(t, treePaths, paths(t, walk.Fields(*newTree()), true), "a struct value should be walked like a pointer")
	})

	t.Run("nil pointers", func(t *testing.T) {
		tree := &Tree{}
		expected := []string{
			"Embedded", "Embedded.Promoted",
			"EmbeddedPointer", "EmbeddedPointer.Indirect",
			"Name",
			"Branch", "Branch.Leaf", "Branch.Leaf.Value", "Branch.Count",
			"Pointer", "Pointer.Value",
			"Double",
			"Number",
		}
		assert.Equal(t, expected, paths(t, walk.Fields(tree), true), "the fields of nil struct pointers should be walked")

		for _, path := range []string{"EmbeddedPointer", "Pointer"} {
			assert.Equal(t, reflect.Struct, find(t, walk.Fields(tree), path).Field.Kind(), "a nil struct pointer should be followed")
		}

		for _, path := range []string{"Double", "Number"} {
			item := find(t, walk.Fields(tree), path)
			assert.Equal(t, reflect.Pointer, item.Field.Kind(), "other nil pointers should not be followed")
			assert.Assert(t, item.Field.IsNil(), "the pointer should be yielded as it is")
		}
		assert.Equal(t, &Tree{}, tree, "walking should not change the struct")
	})
}

type Inner struct {
	Value string
	Other string
}

type Middle struct {
	Inner   *Inner
	Sibling *Inner
}

type Outer struct {
	Middle *Middle
	Number *int
}

func TestAttach(t *testing.T) {
	t.Run("chain", func(t *testing.T) {
		outer := &Outer{}
		value := find(t, walk.Fields(outer), "Middle.Inner.Value")
		assert.Ok(t, value.Field.Set("value"), "a field of a new struct should be settable")
		assert.Assert(t, outer.Middle == nil, "setting a field should not attach the struct")

		assert.Ok(t, value.Attach(), "the struct should be attached")
		expected := &Outer{Middle: &Middle{Inner: &Inner{Value: "value"}}}
		assert.Equal(t, expected, outer, "only the pointers that lead to the item should be set")

		assert.Ok(t, value.Attach(), "attaching again should do nothing")
		assert.Equal(t, expected, outer, "attaching again should not change the struct")
	})

	t.Run("fields of the same struct", func(t *testing.T) {
		outer := &Outer{}
		inner := find(t, walk.Fields(outer), "Middle.Inner")
		for item, err := range inner.Fields() {
			assert.Ok(t, err, "the walk should not fail")
			assert.Ok(t, item.Field.Set(item.Field.Name()), "the field should be settable")
			assert.Ok(t, item.Attach(), "the struct should be attached")
		}
		assert.Equal(t, &Inner{Value: "Value", Other: "Other"}, outer.Middle.Inner, "the fields should share the struct")
	})

	t.Run("pointer item", func(t *testing.T) {
		outer := &Outer{}
		assert.Ok(t, find(t, walk.Fields(outer), "Middle").Attach(), "the struct should be attached")
		assert.Equal(t, &Outer{Middle: &Middle{}}, outer, "the pointers in the struct should stay nil")
	})

	t.Run("nothing to attach", func(t *testing.T) {
		outer := &Outer{}
		assert.Ok(t, find(t, walk.Fields(outer), "Number").Attach(), "there is no struct pointer")
		assert.Equal(t, &Outer{}, outer, "the struct should not change")
	})

	t.Run("embedded", func(t *testing.T) {
		tree := &Tree{}
		assert.Ok(t, find(t, walk.Fields(tree), "EmbeddedPointer.Indirect").Attach(), "the struct should be attached")
		assert.Equal(t, &Tree{EmbeddedPointer: &EmbeddedPointer{}}, tree, "the embedded pointer should be set")
	})

	t.Run("struct value", func(t *testing.T) {
		value := find(t, walk.Fields(Outer{}), "Middle.Inner.Value")
		assert.ErrorIs(t, value.Attach(), errors.ErrNotSettable, "a struct value cannot be changed")
	})

	t.Run("pointer in a struct value", func(t *testing.T) {
		outer := Outer{Middle: &Middle{}}
		assert.Ok(t, find(t, walk.Fields(outer), "Middle.Inner").Attach(), "a field reached through a pointer is settable")
		assert.Assert(t, outer.Middle.Inner != nil, "the pointer should be set")
	})
}

func TestItem(t *testing.T) {
	tree := newTree()

	value := find(t, walk.Fields(tree), "Branch.Leaf.Value")
	assert.Equal(t, "Value", value.Field.Name(), "the item should have the field")
	assert.Equal(t, "leaf value", value.Field.Tag("desc"), "the field should have its tags")
	assert.Equal(t, "Branch.Leaf", value.Parent.Path, "the item should have its parent")
	assert.Equal(t, "Branch", value.Parent.Parent.Path, "the parents should lead to the root")
	assert.Assert(t, value.Parent.Parent.Parent == nil, "fields of the spec have no parent")

	assert.Assert(t, find(t, walk.Fields(tree), "Embedded").IsEmbedded(), "the struct is embedded")
	assert.Assert(t, find(t, walk.Fields(tree), "EmbeddedPointer").IsEmbedded(), "the pointer is embedded")
	assert.Assert(t, !find(t, walk.Fields(tree), "Branch").IsEmbedded(), "the struct is not embedded")

	for _, path := range []string{"Pointer", "Double"} {
		assert.Equal(t, reflect.Struct, find(t, walk.Fields(tree), path).Field.Kind(), "pointers should be followed")
	}
	assert.Equal(t, reflect.Int, find(t, walk.Fields(tree), "Number").Field.Kind(), "pointers to non-structs should be followed")

	assert.Ok(t, value.Field.Set("set"), "a field of a pointer to a struct should be settable")
	assert.Equal(t, "set", tree.Branch.Leaf.Value, "setting the field should change the struct")
}

func TestStop(t *testing.T) {
	var visited []string
	for item := range walk.Fields(newTree()) {
		visited = append(visited, item.Path)
		if item.Path == "Name" {
			break
		}
	}
	assert.Equal(t, []string{"Embedded", "EmbeddedPointer", "Name"}, visited, "the walk should stop")

	visited = nil
	branch := find(t, walk.Fields(newTree()), "Branch")
	for item := range branch.Fields() {
		visited = append(visited, item.Path)
		break
	}
	assert.Equal(t, []string{"Branch.Leaf"}, visited, "the walk of a nested struct should stop")
}

func TestNotAStruct(t *testing.T) {
	number := 42
	testCases := []struct {
		name string
		spec any
	}{
		{"nil", nil},
		{"int", number},
		{"pointer to int", &number},
		{"nil struct pointer", (*Tree)(nil)},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			count := 0
			for item, err := range walk.Fields(tc.spec) {
				assert.ErrorIs(t, err, errors.ErrNotAStruct, "only structs can be walked")
				assert.Assert(t, item == nil, "there is no item with the error")
				count++
			}
			assert.Equal(t, 1, count, "the error should be yielded once")
		})
	}
}
