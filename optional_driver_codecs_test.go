package config

import (
	"io"
	"testing"
)

func TestOptionalDriverCodecs(t *testing.T) {
	c := New("partial")
	c.SetData(map[string]any{"port": 80})
	c.AddDriver(NewDriver("custom", JSONDriver.GetDecoder(), nil))
	if c.HasEncoder("custom") || !c.HasDecoder("custom") {
		t.Fatal("incorrect decoder-only capabilities")
	}
	if _, err := c.DumpTo(io.Discard, "custom"); err == nil {
		t.Fatal("expected missing encoder error")
	}
	c.AddDriver(NewDriver("custom", nil, JSONDriver.GetEncoder()))
	if c.HasDecoder("custom") || !c.HasEncoder("custom") {
		t.Fatal("incorrect encoder-only capabilities")
	}
}
