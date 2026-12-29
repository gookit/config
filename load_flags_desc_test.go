package config

import (
	"flag"
	"os"
	"testing"

	"github.com/gookit/goutil/x/assert"
)

func TestLoadFlags_descWithColon(t *testing.T) {
	bakArgs, bakFlags := os.Args, flag.CommandLine
	defer func() {
		os.Args, flag.CommandLine = bakArgs, bakFlags
	}()

	os.Args = []string{"./binFile"}
	flag.CommandLine = flag.NewFlagSet("binFile", flag.ContinueOnError)

	c := New("flag-desc")
	assert.NoErr(t, c.LoadFlags([]string{
		"env:set the run env: dev or prod",
		"addr:listen address, eg: 127.0.0.1:8080",
		"name:set the name",
		"age:int:set the age: in years",
		"other:notExist:set other",
	}))

	for name, want := range map[string]string{
		"env":   "set the run env: dev or prod",
		"addr":  "listen address, eg: 127.0.0.1:8080",
		"name":  "set the name",
		"age":   "set the age: in years",
		"other": "set other",
	} {
		f := flag.Lookup(name)
		assert.NotNil(t, f)
		assert.Eq(t, want, f.Usage)
	}
}
