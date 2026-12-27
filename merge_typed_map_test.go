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

	t.Run("LoadData with different typed maps", func(t *testing.T) {
		orig := map[string]string{"env": "dev"}
		incoming := map[string]int{"tier": 1}
		data := map[string]any{"labels": incoming}

		c := config.New("merge-diff-typed-maps")
		assert.NoErr(t, c.Set("labels", orig))
		assert.NoErr(t, c.Set("keep", map[string]string{"a": "1"}))
		assert.NoErr(t, c.LoadData(data))

		assert.Eq(t, "dev", c.String("labels.env"))
		assert.Eq(t, 1, c.Int("labels.tier"))
		assert.Eq(t, map[string]string{"env": "dev"}, orig)
		assert.Eq(t, map[string]int{"tier": 1}, incoming)
		assert.Eq(t, map[string]any{"labels": incoming}, data)

		_, ok := c.Get("keep").(map[string]string)
		assert.True(t, ok)
	})

	t.Run("LoadData with same typed map stays typed", func(t *testing.T) {
		c := config.New("merge-same-typed-map")
		assert.NoErr(t, c.Set("labels", map[string]string{"env": "dev"}))
		assert.NoErr(t, c.LoadData(map[string]any{
			"labels": map[string]string{"team": "core"},
		}))
		assert.Eq(t, map[string]string{"env": "dev", "team": "core"}, c.Get("labels"))
	})

	t.Run("LoadData with nested different typed maps", func(t *testing.T) {
		c := config.New("merge-nested-diff-typed-maps")
		assert.NoErr(t, c.LoadData(map[string]any{
			"outer": map[string]any{"labels": map[string]string{"env": "dev"}},
			"deep":  map[string]map[string]string{"inner": {"a": "1"}},
			"mix":   map[string]any{"inner": map[string]int{"n": 1}},
			"lists": map[string]any{"items": []string{"a"}},
		}))
		assert.NoErr(t, c.LoadData(map[string]any{
			"outer": map[string]any{"labels": map[string]int{"tier": 2}},
			"deep":  map[string]map[string]int{"inner": {"b": 2}},
			"mix":   map[string]map[string]string{"inner": {"k": "v"}},
			"lists": map[string][]any{"items": {"b"}},
		}))

		assert.Eq(t, "dev", c.String("outer.labels.env"))
		assert.Eq(t, 2, c.Int("outer.labels.tier"))
		assert.Eq(t, "1", c.String("deep.inner.a"))
		assert.Eq(t, 2, c.Int("deep.inner.b"))
		assert.Eq(t, 1, c.Int("mix.inner.n"))
		assert.Eq(t, "v", c.String("mix.inner.k"))
		assert.Eq(t, []string{"b"}, c.Strings("lists.items"))
	})
}
