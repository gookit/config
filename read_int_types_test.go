package config

import (
	"math"
	"testing"

	"github.com/gookit/goutil/x/assert"
)

func TestIntsNumberTypes(t *testing.T) {
	type port uint16

	tests := []struct {
		name string
		val  any
	}{
		{"int64", []int64{80, 443}},
		{"int32", []int32{80, 443}},
		{"uint", []uint{80, 443}},
		{"uint16", []uint16{80, 443}},
		{"float64", []float64{80, 443}},
		{"defined type", []port{80, 443}},
		{"array", [2]int{80, 443}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := New("test")
			assert.NoErr(t, c.LoadData(map[string]any{"ports": tt.val}))

			assert.Eq(t, []int{80, 443}, c.Ints("ports"))
			assert.NoErr(t, c.Error())
		})
	}
}

func TestIntMapNumberTypes(t *testing.T) {
	type name string

	tests := []struct {
		name string
		val  any
	}{
		{"int64", map[string]int64{"http": 80, "https": 443}},
		{"uint", map[string]uint{"http": 80, "https": 443}},
		{"uint16", map[string]uint16{"http": 80, "https": 443}},
		{"float64", map[string]float64{"http": 80, "https": 443}},
		{"defined key type", map[name]int{"http": 80, "https": 443}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := New("test")
			assert.NoErr(t, c.LoadData(map[string]any{"ports": tt.val}))

			assert.Eq(t, map[string]int{"http": 80, "https": 443}, c.IntMap("ports"))
			assert.NoErr(t, c.Error())
		})
	}
}

func TestIntsIntMapNumberTypesError(t *testing.T) {
	c := New("test")
	assert.NoErr(t, c.LoadData(map[string]any{
		"big":    []uint64{1, math.MaxUint64},
		"bigMap": map[string]uint64{"a": math.MaxUint64},
		"flags":  []bool{true},
		"intKey": map[int]int64{1: 2},
	}))

	// a number that does not fit an int, and types that are not numbers, still give an error
	assert.Empty(t, c.Ints("big"))
	assert.Err(t, c.Error())
	assert.Empty(t, c.IntMap("bigMap"))
	assert.Err(t, c.Error())
	assert.Empty(t, c.Ints("flags"))
	assert.Err(t, c.Error())
	assert.Empty(t, c.IntMap("intKey"))
	assert.Err(t, c.Error())
}
