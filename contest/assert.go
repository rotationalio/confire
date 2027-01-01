package contest

import (
	"os"
	"testing"

	"go.rtnl.ai/x/assert"
)

// AssertEnvEquals fails the test immediately unless the environment variable key is set
// and its value is exactly exp. A variable that is set to the empty string is considered
// to be set.
//
// Usage: contest.AssertEnvEquals(t, "CONFIRE_PORT", "8888")
func AssertEnvEquals(tb testing.TB, key, exp string) {
	tb.Helper()
	act, ok := os.LookupEnv(key)
	assert.True(tb, ok, "expected environment variable "+key+" to be set")
	assert.Equal(tb, exp, act, "unexpected value for environment variable "+key)
}

// AssertEnvIsSet fails the test immediately unless the environment variable key is set,
// whatever its value. A variable that is set to the empty string is considered to be set.
//
// Usage: contest.AssertEnvIsSet(t, "CONFIRE_USER")
func AssertEnvIsSet(tb testing.TB, key string) {
	tb.Helper()
	_, ok := os.LookupEnv(key)
	assert.True(tb, ok, "expected environment variable "+key+" to be set")
}

// AssertEnvUnset fails the test immediately if the environment variable key is set, even
// if it is set to the empty string.
//
// Usage: contest.AssertEnvUnset(t, "CONFIRE_TIMEOUT")
func AssertEnvUnset(tb testing.TB, key string) {
	tb.Helper()
	_, ok := os.LookupEnv(key)
	assert.False(tb, ok, "expected environment variable "+key+" to be unset")
}
