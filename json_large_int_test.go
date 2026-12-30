package config

import (
	"math"
	"testing"

	"github.com/gookit/goutil/x/assert"
)

func TestJSONDriver_largeIntegers(t *testing.T) {
	c := New("test")
	err := c.LoadStrings(JSON, `{
	// a comment
	"id": 9007199254740993,
	"neg": -9007199254740993,
	"max": 18446744073709551615,
	"huge": 18446744073709551616,
	"float": 1e18,
	"small": 9007199254740991,
	"num": 12,
	"list": [1, 123456789012345678, {"id": 123456789012345679}],
	"sub": {"id": 123456789012345677, "name": "x"}
}`)
	assert.NoErr(t, err)

	assert.Eq(t, int64(9007199254740993), c.Get("id"))
	assert.Eq(t, int64(9007199254740993), c.Int64("id"))
	assert.Eq(t, "9007199254740993", c.String("id"))
	assert.Eq(t, int64(-9007199254740993), c.Int64("neg"))
	assert.Eq(t, uint64(math.MaxUint64), c.Get("max"))
	assert.Eq(t, int64(123456789012345678), c.Get("list.1"))
	assert.Eq(t, int64(123456789012345679), c.Get("list.2.id"))
	assert.NoErr(t, c.Error())

	// other numbers are still float64
	assert.Eq(t, float64(18446744073709551616), c.Get("huge"))
	assert.Eq(t, 1e18, c.Get("float"))
	assert.Eq(t, float64(9007199254740991), c.Get("small"))
	assert.Eq(t, float64(12), c.Get("num"))
	assert.Eq(t, float64(1), c.Get("list.0"))

	var sub struct {
		ID   int64  `mapstructure:"id"`
		Name string `mapstructure:"name"`
	}
	assert.NoErr(t, c.BindStruct("sub", &sub))
	assert.Eq(t, int64(123456789012345677), sub.ID)
	assert.Eq(t, "x", sub.Name)

	// the exact value survives a dump, and merging with a normal number
	assert.StrContains(t, c.ToJSON(), `"id":9007199254740993`)
	assert.NoErr(t, c.LoadStrings(JSON, `{"id": 5, "num": 9007199254740995, "sub": {"id": 6}}`))
	assert.Eq(t, 5, c.Int("id"))
	assert.Eq(t, int64(9007199254740995), c.Int64("num"))
	assert.Eq(t, 6, c.Int("sub.id"))
	assert.Eq(t, "x", c.String("sub.name"))
}

func TestJSONDriver_largeInteger_nullData(t *testing.T) {
	var mp map[string]any
	assert.NoErr(t, JSONDriver.Decode([]byte(`null`), &mp))
	assert.Nil(t, mp)

	assert.NoErr(t, JSONDriver.Decode([]byte(`{"id": 1, "id": 9007199254740993}`), &mp))
	assert.Eq(t, int64(9007199254740993), mp["id"])
	assert.Err(t, JSONDriver.Decode([]byte(`{"id": 9007199254740993} x`), &mp))
}
