package structs_test

import (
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
