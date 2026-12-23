package config_test

import (
	"testing"

	"github.com/gookit/config/v2"
	"github.com/gookit/goutil/x/assert"
)

func TestMergeTypedMapWithAnyMap(t *testing.T) {
	t.Run("LoadStrings after Set", func(t *testing.T) {
		orig := map[string]string{"host": "localhost", "user": "root"}
		c := config.New("merge-typed-map")
		assert.NoErr(t, c.Set("db", orig))

		assert.NoErr(t, c.LoadStrings(config.JSON, `{"db":{"host":"prod","port":5432}}`))
		assert.Eq(t, "prod", c.String("db.host"))
		assert.Eq(t, "root", c.String("db.user"))
		assert.Eq(t, 5432, c.Int("db.port"))
		assert.Eq(t, "localhost", orig["host"])
	})

	t.Run("LoadData with nested typed maps", func(t *testing.T) {
		c := config.New("merge-typed-map")
		assert.NoErr(t, c.LoadData(map[string]any{
			"outer": map[string]map[string]string{"inner": {"a": "1"}},
			"keep":  map[string]string{"a": "1"},
		}))
		assert.NoErr(t, c.LoadData(map[string]any{
			"outer": map[string]any{"inner": map[string]any{"b": 2}},
		}))
		assert.Eq(t, "1", c.String("outer.inner.a"))
		assert.Eq(t, 2, c.Int("outer.inner.b"))

		_, ok := c.Get("keep").(map[string]string)
		assert.True(t, ok)
	})
}
