package config_test

import (
	"os"
	"testing"

	"github.com/gookit/config/v2"
	"github.com/gookit/goutil/x/assert"
)

// LoadOSEnv must skip an unset ENV var, like LoadOSEnvs does. it used to set
// the key to an empty string and overwrite the existing value.
func TestConfig_LoadOSEnv_skipsMissingVar(t *testing.T) {
	t.Setenv("CFG_MISSING_PORT", "")
	assert.NoErr(t, os.Unsetenv("CFG_MISSING_PORT"))
	t.Setenv("CFG_EMPTY_HOST", "")

	c := config.New("env-missing")
	assert.NoErr(t, c.LoadData(map[string]any{
		"CFG_MISSING_PORT": "8080",
		"CFG_EMPTY_HOST":   "localhost",
	}))
	c.LoadOSEnv([]string{"CFG_MISSING_PORT", "CFG_EMPTY_HOST", "CFG_MISSING_NAME"}, false)

	assert.Eq(t, "8080", c.String("CFG_MISSING_PORT"))
	// a var that is set, even to an empty value, still overrides
	assert.Eq(t, "", c.String("CFG_EMPTY_HOST"))
	assert.False(t, c.Exists("CFG_MISSING_NAME"))
}
