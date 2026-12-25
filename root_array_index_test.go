package config

import "testing"

func TestRootArrayIndex(t *testing.T) {
	c := New("root")
	c.SetData(map[string]any{"items": []any{"red", "blue"}})
	if v, ok := c.GetValue("items[1]", true); !ok || v != "blue" || !c.Exists("items[1]", true) {
		t.Fatalf("items[1] = %v, %v", v, ok)
	}
	if c.Exists("items[2]", true) || c.Exists("items[1]", false) {
		t.Fatal("unexpected index match")
	}
}
