package config

import (
	"reflect"
	"slices"
	"testing"
)

func TestSetRootArrayIndex(t *testing.T) {
	c := New("root-set")
	c.SetData(map[string]any{"items": []any{"red", "blue"}})

	if err := c.Set("items[1]", "green"); err != nil {
		t.Fatal(err)
	}
	if got := c.Get("items"); !reflect.DeepEqual(got, []any{"red", "green"}) {
		t.Fatalf("items = %v", got)
	}
	if slices.Contains(c.Keys(), "items[1]") {
		t.Fatal("a literal key was created for the index")
	}
}

func TestSetRootArrayIndexLiteral(t *testing.T) {
	c := New("root-set-literal")
	c.SetData(map[string]any{"items": []any{"red", "blue"}, "tag[0]": "old"})

	// disable set by path
	if err := c.Set("items[1]", "green", false); err != nil {
		t.Fatal(err)
	}
	if got := c.Get("items"); !reflect.DeepEqual(got, []any{"red", "blue"}) {
		t.Fatalf("items changed with setByPath=false: %v", got)
	}

	// an existing top key is set as is
	if err := c.Set("tag[0]", "new"); err != nil {
		t.Fatal(err)
	}
	if got := c.Get("tag[0]"); got != "new" {
		t.Fatalf("tag[0] = %v", got)
	}
}
