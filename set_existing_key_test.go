package config_test

import (
	"testing"

	"github.com/gookit/config/v2"
	"github.com/gookit/goutil/testutil/assert"
)

func TestSet_rootArrayIndex(t *testing.T) {
	c := config.New("test")
	assert.NoErr(t, c.LoadStrings(config.JSON, `{"items": ["red", "blue"]}`))

	assert.NoErr(t, c.Set("items[1]", "green"))
	assert.Eq(t, []string{"red", "green"}, c.Strings("items"))
	assert.Eq(t, "green", c.String("items[1]"))
	assert.Eq(t, []string{"items"}, c.Keys())

	// a new list
	assert.NoErr(t, c.Set("tags[0]", "a"))
	assert.Eq(t, []string{"a"}, c.Strings("tags"))

	// not an index
	assert.NoErr(t, c.Set("a[b", "x"))
	assert.Eq(t, "x", c.String("a[b"))
}

func TestSet_rootArrayIndexOnEmptyData(t *testing.T) {
	c := config.New("test")
	assert.NoErr(t, c.Set("items[0]", "red"))
	assert.Eq(t, []string{"red"}, c.Strings("items"))
}

func TestSet_rootArrayIndexWithoutKeyPath(t *testing.T) {
	c := config.New("test")
	assert.NoErr(t, c.LoadStrings(config.JSON, `{"items": ["red", "blue"]}`))

	assert.NoErr(t, c.Set("items[1]", "green", false))
	assert.Eq(t, []string{"red", "blue"}, c.Strings("items"))
	assert.Eq(t, "green", c.Get("items[1]", false))
}

func TestSet_existingKeyWithDelimiter(t *testing.T) {
	c := config.New("test")
	c.LoadSMap(map[string]string{"db.host": "old", "items[0]": "old"})

	for _, key := range []string{"db.host", "items[0]"} {
		assert.NoErr(t, c.Set(key, "new"))
		assert.Eq(t, "new", c.String(key))
	}
	assert.Len(t, c.Data(), 2)
}
