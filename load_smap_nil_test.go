package config_test

import (
	"testing"

	"github.com/gookit/config/v2"
	"github.com/gookit/goutil/x/assert"
)

// SetData(nil) is a supported empty configuration, loading a string map afterwards
// used to panic with "assignment to entry in nil map".
func TestConfig_loadSMapAfterSetDataNil(t *testing.T) {
	t.Run("LoadSMap", func(t *testing.T) {
		c := config.New("setdata-nil")
		c.SetData(nil)

		c.LoadSMap(map[string]string{"host": "localhost", "port": "8080"})
		assert.Eq(t, "localhost", c.String("host"))
		assert.Eq(t, "8080", c.String("port"))

		// loading again merges into the same map
		c.LoadSMap(map[string]string{"port": "9090"})
		assert.Eq(t, "9090", c.String("port"))
	})

	t.Run("LoadData string map", func(t *testing.T) {
		c := config.New("setdata-nil-data")
		c.SetData(nil)

		assert.NoErr(t, c.LoadData(map[string]string{"name": "app"}))
		assert.Eq(t, "app", c.String("name"))
	})

	t.Run("empty input keeps no map", func(t *testing.T) {
		c := config.New("setdata-nil-empty")
		c.SetData(nil)

		c.LoadSMap(map[string]string{})
		assert.Eq(t, "", c.String("host"))
		assert.Nil(t, c.Data())
	})

	t.Run("existing data is merged", func(t *testing.T) {
		c := config.New("setdata-merge")
		assert.NoErr(t, c.Set("host", "old"))
		c.LoadSMap(map[string]string{"port": "8080"})
		assert.Eq(t, "old", c.String("host"))
		assert.Eq(t, "8080", c.String("port"))
	})
}
