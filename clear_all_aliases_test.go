package config

import "testing"

func TestClearAllKeepsDriverAliases(t *testing.T) {
	c := New("clear-all")
	c.AddDriver(NewDriver("first", JSONDriver.GetDecoder(), JSONDriver.GetEncoder()).WithAlias("drv"))
	c.AddAlias("first", "user")

	c.ClearAll()
	if err := c.LoadStrings("drv", `{"name": "app"}`); err != nil {
		t.Fatalf("driver alias was lost on ClearAll: %v", err)
	}
	if c.String("name") != "app" {
		t.Fatal("data loaded by the driver alias is missing")
	}
	if c.HasDecoder("user") {
		t.Fatal("alias added by AddAlias should be removed by ClearAll")
	}
}

func TestClearAllDropsDeletedDriverAliases(t *testing.T) {
	c := New("clear-all-del")
	c.AddDriver(NewDriver("first", JSONDriver.GetDecoder(), JSONDriver.GetEncoder()).WithAlias("drv"))
	c.DelDriver("first")
	c.ClearAll()

	if _, ok := c.AliasMap()["drv"]; ok {
		t.Fatal("alias of a deleted driver was restored by ClearAll")
	}
}
