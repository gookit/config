package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gookit/config/v2"
	"github.com/gookit/config/v2/ini"
	"github.com/gookit/goutil/x/assert"
)

// Options.ReadFormat, the default input format, was never read. A file without an
// extension, or a source loaded without a format, failed with the error
// "not register decoder for the format: ".
func TestReadFormat_default(t *testing.T) {
	is := assert.New(t)
	file := filepath.Join(t.TempDir(), "config")
	is.NoErr(os.WriteFile(file, []byte(`{"name": "app"}`), 0o644))

	// the default input format is JSON
	c := config.New("read-format")
	is.Eq(config.JSON, c.Options().ReadFormat)
	is.NoErr(c.LoadFiles(file))
	is.Eq("app", c.String("name"))

	is.NoErr(c.LoadStrings("", `{"age": 12}`))
	is.Eq(12, c.Int("age"))
	is.NoErr(c.LoadSources("", []byte(`{"debug": true}`)))
	is.True(c.Bool("debug"))

	// the file is read with the same format on reload
	is.NoErr(os.WriteFile(file, []byte(`{"name": "app2"}`), 0o644))
	is.NoErr(c.ReloadFiles())
	is.Eq("app2", c.String("name"))
}

func TestReadFormat_custom(t *testing.T) {
	is := assert.New(t)
	dir := t.TempDir()
	iniFile := filepath.Join(dir, "config")
	jsonFile := filepath.Join(dir, "other.json")
	is.NoErr(os.WriteFile(iniFile, []byte("name = app\n[db]\nhost = localhost\n"), 0o644))
	is.NoErr(os.WriteFile(jsonFile, []byte(`{"age": 12}`), 0o644))

	c := config.NewWithOptions("read-format-ini", func(opts *config.Options) {
		opts.ReadFormat = config.Ini
	})
	c.AddDriver(ini.Driver)

	is.NoErr(c.LoadFiles(iniFile))
	is.Eq("app", c.String("name"))
	is.Eq("localhost", c.String("db.host"))
	is.NoErr(c.LoadStrings("", "env = dev"))
	is.Eq("dev", c.String("env"))

	// a file extension and a given format still win
	is.NoErr(c.LoadFiles(jsonFile))
	is.Eq(12, c.Int("age"))
	is.NoErr(c.LoadStrings(config.JSON, `{"debug": true}`))
	is.True(c.Bool("debug"))
	is.NoErr(c.LoadFilesByFormat(config.Ini, iniFile))

	// a format without a driver is still an error
	is.Err(c.LoadStrings("invalid", "env = dev"))
	is.Err(c.LoadFiles(filepath.Join(dir, "other.invalid")))

	// no default input format: the error is kept
	c.Options().ReadFormat = ""
	is.ErrMsg(c.LoadStrings("", "env = prod"), "not register decoder for the format: ")
}
