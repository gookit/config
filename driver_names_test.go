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
