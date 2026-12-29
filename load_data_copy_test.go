package config_test

import (
	"testing"

	"github.com/gookit/config/v2"
	"github.com/gookit/goutil/x/assert"
)

func TestLoadDataCopiesNestedData(t *testing.T) {
	newData := func() map[string]any {
		return map[string]any{
			"db":    map[string]any{"host": "localhost", "port": 1, "opts": nil},
			"env":   map[string]string{"mode": "dev"},
			"hosts": []any{"a", map[string]any{"name": "b"}},
			"ports": []int{1, 2},
			"none":  nil,
			"empty": map[string]any(nil),
			"list":  []string(nil),
		}
	}
	defaults := newData()

	c1 := config.New("c1")
	assert.NoErr(t, c1.LoadData(defaults))
	assert.Eq(t, newData(), c1.Data())

	assert.NoErr(t, c1.Set("db.host", "example.com"))
	assert.NoErr(t, c1.Set("hosts[1].name", "changed"))
	assert.NoErr(t, c1.Set("ports[0]", 9))
	assert.NoErr(t, c1.LoadStrings(config.JSON, `{"db": {"port": 2}}`))
	assert.Eq(t, "example.com", c1.String("db.host"))
	assert.Eq(t, 2, c1.Int("db.port"))
	assert.Eq(t, "changed", c1.String("hosts[1].name"))
	assert.Eq(t, []int{9, 2}, c1.Ints("ports"))

	// the data of the caller is unchanged, and so is another config that loads it
	assert.Eq(t, newData(), defaults)

	c2 := config.New("c2")
	assert.NoErr(t, c2.LoadData(defaults))
	assert.Eq(t, "localhost", c2.String("db.host"))
	assert.Eq(t, 1, c2.Int("db.port"))
}
