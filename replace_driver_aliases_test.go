package config

import "testing"

func TestReplaceDriverAliases(t *testing.T) {
	c := New("replace")
	driver := func(name string) *StdDriver {
		return NewDriver(name, JSONDriver.GetDecoder(), JSONDriver.GetEncoder())
	}
	c.AddDriver(driver("first").WithAliases("old", "shared"))
	c.AddDriver(driver("other").WithAlias("shared"))
	c.AddDriver(driver("first").WithAlias("new"))
	if c.HasDecoder("old") || c.HasEncoder("old") {
		t.Fatal("obsolete alias still resolves")
	}
	if !c.HasDecoder("new") || !c.HasDecoder("shared") {
		t.Fatal("current alias was lost")
	}
}
