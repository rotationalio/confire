package structs_test

import (
	"testing"
	"time"

	"go.rtnl.ai/confire/env"
	"go.rtnl.ai/confire/errors"
	"go.rtnl.ai/confire/parse"
	"go.rtnl.ai/confire/structs"
	"go.rtnl.ai/confire/validate"
	"go.rtnl.ai/x/assert"
)

// These tests use the deprecated package the way that code written for v1.2.0 does, to
// check that it still compiles and works with the packages that expose its types.

// The wrappers must keep the signatures that the functions had in v1.2.0.
var (
	_ func(any) (*structs.Struct, error) = structs.New
	_ func(any) bool                     = structs.IsStruct
	_ structs.Zero                       = time.Time{}

	// The exported fields of other packages must still have the public types.
	_ = func(e env.Info, v validate.Info) []*structs.Field { return []*structs.Field{e.Field, v.Field} }
)

type config struct {
	Name string `required:"true"`
}

func TestNew(t *testing.T) {
	s, err := structs.New(&config{})
	assert.Ok(t, err, "a pointer to a struct should be wrapped")

	fields := s.Fields()
	assert.Equal(t, 1, len(fields), "the wrapped struct should list its fields")
	assert.Equal(t, "Name", fields[0].Name(), "the field methods should be available")

	_, err = structs.New(42)
	assert.ErrorIs(t, err, errors.ErrNotAStruct, "only structs can be wrapped")

	assert.Assert(t, structs.IsStruct(&config{}), "a pointer to a struct is a struct")
	assert.Assert(t, !structs.IsStruct(42), "an int is not a struct")
}

func TestPublicTypes(t *testing.T) {
	conf := &config{}

	envs, err := env.Gather("test", conf)
	assert.Ok(t, err, "env should gather the config")
	assert.Equal(t, 1, len(envs), "env should find the only field")

	field := envs[0].Field
	assert.Ok(t, parse.ParseField("confire", field), "parse should accept the field of env.Info")
	assert.Equal(t, "confire", conf.Name, "the field should be set on the config")

	infos, err := validate.Gather(conf)
	assert.Ok(t, err, "validate should gather the config")
	assert.Equal(t, 1, len(infos), "validate should find the required field")

	field = infos[0].Field
	assert.Ok(t, validate.Required(field).Validate(), "validate.Required should accept the field of validate.Info")
}
