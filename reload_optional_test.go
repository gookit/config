package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gookit/config/v2"
	"github.com/gookit/goutil/x/assert"
)

func TestReloadFilesSkipsRemovedOptionalFile(t *testing.T) {
	dir := t.TempDir()
	baseFile := filepath.Join(dir, "base.json")
	localFile := filepath.Join(dir, "local.json")
	confFile := filepath.Join(dir, "local.conf")
	write := func(file, text string) {
		assert.NoErr(t, os.WriteFile(file, []byte(text), 0644))
	}

	write(baseFile, `{"port":"80","name":"base"}`)
	write(localFile, `{"name":"local"}`)
	write(confFile, `{"env":"dev"}`)

	c := config.New("reload-optional")
	assert.NoErr(t, c.LoadFiles(baseFile))
	assert.NoErr(t, c.LoadExists(localFile))
	assert.NoErr(t, c.LoadExistsByFormat(config.JSON, confFile))
	assert.Eq(t, "local", c.String("name"))
	assert.Eq(t, "dev", c.String("env"))

	assert.NoErr(t, os.Remove(localFile))
	assert.NoErr(t, os.Remove(confFile))
	write(baseFile, `{"port":"81","name":"base"}`)
	assert.NoErr(t, c.ReloadFiles())
	assert.Eq(t, "81", c.String("port"))
	assert.Eq(t, "base", c.String("name"))
	assert.Eq(t, "", c.String("env"))

	// the file is loaded again when it comes back
	write(localFile, `{"name":"local2"}`)
	assert.NoErr(t, c.ReloadFiles())
	assert.Eq(t, "local2", c.String("name"))

	// a required file must still exist
	assert.NoErr(t, os.Remove(baseFile))
	assert.Err(t, c.ReloadFiles())
	assert.Eq(t, "81", c.String("port"))
}
