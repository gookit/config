package config_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/gookit/config/v2"
	"github.com/gookit/goutil/x/assert"
)

func TestDriverNamesUniqueOnReplacement(t *testing.T) {
	for _, withDefault := range []bool{false, true} {
		name := "empty"
		c := config.NewEmpty(name)
		if withDefault {
			name = "default"
			c = config.New(name)
		}
		t.Run(name, func(t *testing.T) {
			c.WithDriver(config.JSONDriver, config.NewDriver("custom", json.Unmarshal, json.Marshal), config.JSONDriver)
			decoded, encoded := false, false
			c.AddDriver(config.NewDriver("custom", func(data []byte, value any) error {
				decoded = true
				return json.Unmarshal(data, value)
			}, func(value any) ([]byte, error) {
				encoded = true
				return json.Marshal(value)
			}))
			assert.Eq(t, []string{"json", "custom"}, c.DriverNames())
			assert.NoErr(t, c.LoadStrings("custom", `{"value":42}`))
			assert.Eq(t, 42, c.Int("value"))
			var out bytes.Buffer
			_, err := c.DumpTo(&out, "custom")
			assert.NoErr(t, err)
			var dumped map[string]int
			assert.NoErr(t, json.Unmarshal(out.Bytes(), &dumped))
			assert.Eq(t, map[string]int{"value": 42}, dumped)
			assert.True(t, decoded)
			assert.True(t, encoded)
		})
	}
}

func TestDelDriverReleasesAliases(t *testing.T) {
	c := config.NewEmpty("reuse-alias")
	c.AddDriver(config.NewDriver("custom", json.Unmarshal, json.Marshal).WithAliases("cs", "alt"))
	c.AddDriver(config.NewDriver("other", json.Unmarshal, json.Marshal).WithAlias("keep"))

	c.DelDriver("cs")
	assert.Eq(t, map[string]string{"keep": "other"}, c.AliasMap())
	assert.True(t, c.HasDecoder("keep"))

	c.AddDriver(config.NewDriver("alt", json.Unmarshal, json.Marshal))
	assert.True(t, c.HasDecoder("alt"))
	assert.True(t, c.HasEncoder("alt"))
	assert.NoErr(t, c.LoadStrings("alt", `{"value":42}`))
	assert.Eq(t, 42, c.Int("value"))
}

// TestDelDriverDropsName a removed driver kept its name in DriverNames(), so a
// caller that picked a format from that list could not load it.
func TestDelDriverDropsName(t *testing.T) {
	c := config.NewEmpty("del-driver")
	c.AddDriver(config.NewDriver("custom", json.Unmarshal, json.Marshal))
	c.AddAlias("custom", "cs")
	assert.Eq(t, []string{"custom"}, c.DriverNames())

	// the alias resolves to the driver name
	c.DelDriver("cs")
	assert.Empty(t, c.DriverNames())
	assert.False(t, c.HasDecoder("custom"))
	assert.False(t, c.HasEncoder("custom"))

	// re-adding the format keeps the list free of duplicates
	c.AddDriver(config.NewDriver("custom", json.Unmarshal, json.Marshal))
	assert.Eq(t, []string{"custom"}, c.DriverNames())
}
