package config

import "testing"

func TestEmptyEnvOverride(t *testing.T) {
	t.Setenv("GOOKIT_EMPTY_OVERRIDE", "")
	c := New("env")
	c.SetData(map[string]any{"prefix": "old"})
	c.LoadOSEnvs(map[string]string{"GOOKIT_EMPTY_OVERRIDE": "prefix"})
	if v, ok := c.GetValue("prefix"); !ok || v != "" {
		t.Fatalf("prefix = %v, found = %v", v, ok)
	}
}
