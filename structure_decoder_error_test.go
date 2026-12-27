package config

import (
	"testing"

	"github.com/gookit/goutil/testutil/assert"
)

func TestConfig_Structure_DecoderErrorWithParseDefault(t *testing.T) {
	type target struct {
		Name string `default:"fallback"`
	}

	cfg := NewWithOptions("test-decoder-err", ParseDefault)
	cfg.SetData(map[string]any{
		"name": "app",
	})

	err := cfg.Structure("", target{})
	assert.Err(t, err)
	assert.ErrSubMsg(t, err, "result must be a pointer")

	var nilTarget *target
	err = cfg.Structure("", nilTarget)
	assert.Err(t, err)
	assert.ErrSubMsg(t, err, "result must be addressable")
}
