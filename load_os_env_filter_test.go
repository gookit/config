package config_test

import (
	"testing"

	"github.com/gookit/config/v2"
	"github.com/gookit/goutil/x/assert"
)

// LoadOSEnvByFilter must keep the value as is, like LoadOSEnv does. it used to
// trim the leading and trailing spaces of the value.
func TestConfig_LoadOSEnvByFilter_keepsValueSpaces(t *testing.T) {
	t.Setenv("CFG_FILTER_PAD", "  spaced value  ")

	c := config.New("env-filter-spaces")
	c.LoadOSEnvByFilter(func(key string) (bool, string) {
		return key == "CFG_FILTER_PAD", "pad"
	})
	c.LoadOSEnv([]string{"CFG_FILTER_PAD"}, false)

	assert.Eq(t, "  spaced value  ", c.String("CFG_FILTER_PAD"))
	assert.Eq(t, c.String("CFG_FILTER_PAD"), c.String("pad"))
}
