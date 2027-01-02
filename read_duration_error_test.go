package config

import (
	"testing"
	"time"

	"github.com/gookit/goutil/x/assert"
)

// Duration returned the default value for an invalid value without recording an error,
// while Int, Uint, Float and Bool do record it.
func TestDuration_recordsParseError(t *testing.T) {
	c := New("duration-err")
	c.SetData(map[string]any{"bad": "not-a-duration", "ttl": "300s", "nano": 1000})

	assert.Eq(t, time.Duration(0), c.Duration("bad"))
	assert.ErrSubMsg(t, c.Error(), "not-a-duration")

	// the default value is still returned
	assert.Eq(t, 5*time.Minute, c.Duration("bad", 5*time.Minute))
	assert.ErrSubMsg(t, c.Error(), "key 'bad'")

	// a valid or missing value does not record an error
	assert.Eq(t, 300*time.Second, c.Duration("ttl"))
	assert.Eq(t, time.Duration(1000), c.Duration("nano"))
	assert.Eq(t, 7*time.Second, c.Duration("missing", 7*time.Second))
	assert.NoErr(t, c.Error())
}
