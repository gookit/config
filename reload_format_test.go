package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gookit/config/v2"
	"github.com/gookit/goutil/x/assert"
)

func TestReloadFilesKeepsExplicitFormat(t *testing.T) {
	dir := t.TempDir()
	confFile := filepath.Join(dir, "a.conf")
	jsonFile := filepath.Join(dir, "b.json")
	write := func(file, text string) {
		assert.NoErr(t, os.WriteFile(file, []byte(text), 0644))
	}

	write(confFile, `{"a":"1"}`)
	write(jsonFile, `{"b":"1"}`)

	c := config.New("reload-format")
	assert.NoErr(t, c.LoadFilesByFormat(config.JSON, confFile))
	assert.NoErr(t, c.LoadFiles(jsonFile))

	write(confFile, `{"a":"2"}`)
	write(jsonFile, `{"b":"2"}`)
	assert.NoErr(t, c.ReloadFiles())
	assert.Eq(t, "2", c.String("a"))
	assert.Eq(t, "2", c.String("b"))

	// the formats must also match the files after ClearData
	c.ClearData()
	assert.NoErr(t, c.LoadFiles(jsonFile))
	assert.NoErr(t, c.LoadFilesByFormat(config.JSON, confFile))
	write(confFile, `{"a":"3"}`)
	assert.NoErr(t, c.ReloadFiles())
	assert.Eq(t, "3", c.String("a"))
}
