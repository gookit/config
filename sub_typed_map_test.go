package config

import (
	"testing"

	"github.com/gookit/goutil/x/assert"
)

func TestSubTypedMaps(t *testing.T) {
	tests := []struct {
		name string
		val  any
		want map[string]any
	}{
		{"string map", map[string]string{"host": "localhost"}, map[string]any{"host": "localhost"}},
		{"int map", map[string]int{"port": 3306}, map[string]any{"port": 3306}},
		{"any key map", map[any]any{"host": "localhost", 1: true}, map[string]any{"host": "localhost", "1": true}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := New("test")
			assert.NoErr(t, c.Set("db", tt.val))

			assert.Eq(t, tt.want, c.Sub("db"))
			assert.Eq(t, tt.want, map[string]any(c.SubDataMap("db")))
		})
	}
}

func TestSubNotMap(t *testing.T) {
	c := New("test")
	assert.NoErr(t, c.Set("name", "app"))
	assert.NoErr(t, c.Set("empty", nil))

	for _, key := range []string{"name", "empty", "missing"} {
		assert.Nil(t, c.Sub(key))
		assert.NotNil(t, c.SubDataMap(key))
		assert.Empty(t, c.SubDataMap(key))
	}
}
