package config_test

import (
	"testing"

	"dario.cat/mergo"
	"github.com/gookit/config/v2"
	"github.com/gookit/config/v2/ini"
	"github.com/gookit/config/v2/toml"
	"github.com/gookit/config/v2/yaml"
	"github.com/gookit/goutil/x/assert"
)

func TestMergeListsOfDifferentTypes(t *testing.T) {
	newConf := func(opts ...config.OptionFn) *config.Config {
		return config.NewWithOptions("merge-list", opts...).WithDriver(ini.Driver, toml.Driver, yaml.Driver)
	}

	t.Run("ini and yaml", func(t *testing.T) {
		c := newConf()
		assert.NoErr(t, c.LoadStrings(config.Ini, "[app]\nhosts[] = a\nhosts[] = b\n"))
		assert.NoErr(t, c.LoadStrings(config.Yaml, "app:\n  hosts: [c]\n  port: 80\n"))
		assert.Eq(t, []string{"c"}, c.Strings("app.hosts"))
		assert.Eq(t, 80, c.Int("app.port"))

		assert.NoErr(t, c.LoadStrings(config.Ini, "[app]\nhosts[] = d\nhosts[] = e\n"))
		assert.Eq(t, []string{"d", "e"}, c.Strings("app.hosts"))
	})

	t.Run("toml tables and json", func(t *testing.T) {
		c := newConf()
		assert.NoErr(t, c.LoadStrings(config.Toml, "[[servers]]\nip = 'a'\n"))
		assert.NoErr(t, c.LoadStrings(config.JSON, `{"servers":[{"ip":"b"},{"ip":"c"}]}`))
		assert.Eq(t, "b", c.String("servers.0.ip"))
		assert.Eq(t, "c", c.String("servers.1.ip"))
	})

	t.Run("append lists", func(t *testing.T) {
		c := newConf(func(opts *config.Options) {
			opts.MergeOptions = append(opts.MergeOptions, mergo.WithAppendSlice)
		})
		assert.NoErr(t, c.LoadStrings(config.JSON, `{"hosts":["a"]}`))
		assert.NoErr(t, c.LoadStrings(config.Ini, "hosts[] = b\n"))
		assert.Eq(t, []string{"a", "b"}, c.Strings("hosts"))
	})

	t.Run("LoadData keeps the data of the caller", func(t *testing.T) {
		hosts := []string{"a"}
		c := newConf()
		assert.NoErr(t, c.Set("hosts", hosts))
		data := map[string]any{"hosts": []any{"b"}, "ports": []int{1}}
		assert.NoErr(t, c.LoadData(map[string]any{"ports": []any{2, 3}}, data))
		assert.Eq(t, []string{"b"}, c.Strings("hosts"))
		assert.Eq(t, []int{1}, c.Ints("ports"))
		assert.Eq(t, []string{"a"}, hosts)
		assert.Eq(t, map[string]any{"hosts": []any{"b"}, "ports": []int{1}}, data)
	})
}
