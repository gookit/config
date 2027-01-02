package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gookit/goutil/x/assert"
)

// DumpToFile truncated the destination before encoding, so a format the config has no
// encoder for erased the existing file (and created an empty one when it was missing).
func TestDumpToFile_keepsFileOnEncodeError(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cfg.json")
	assert.NoErr(t, os.WriteFile(path, []byte("previous configuration\n"), 0600))

	c := New("dump-err")
	assert.NoErr(t, c.Set("answer", 42))

	assert.Err(t, c.DumpToFile(path, "unregistered"))
	bs, err := os.ReadFile(path)
	assert.NoErr(t, err)
	assert.Eq(t, "previous configuration\n", string(bs))

	// a destination that does not exist is not created either
	missing := filepath.Join(dir, "missing.json")
	assert.Err(t, c.DumpToFile(missing, "unregistered"))
	_, err = os.Stat(missing)
	assert.True(t, os.IsNotExist(err))

	// a successful export still replaces the file
	assert.NoErr(t, c.DumpToFile(path, "json"))
	bs, err = os.ReadFile(path)
	assert.NoErr(t, err)
	assert.StrContains(t, string(bs), `"answer"`)
	// the trailing newline of the output is kept
	assert.Eq(t, byte('\n'), bs[len(bs)-1])
}

// DumpToFile created the file with os.ModePerm(0777), so a config file was executable.
func TestDumpToFile_newFilePerm(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cfg.json")

	c := New("dump-perm")
	assert.NoErr(t, c.Set("answer", 42))
	assert.NoErr(t, c.DumpToFile(path, "json"))

	fi, err := os.Stat(path)
	assert.NoErr(t, err)
	assert.Eq(t, os.FileMode(0), fi.Mode().Perm()&0111)

	// the mode of an existing file is kept
	exist := filepath.Join(dir, "exist.json")
	assert.NoErr(t, os.WriteFile(exist, []byte("{}\n"), 0600))
	before, err := os.Stat(exist)
	assert.NoErr(t, err)
	assert.NoErr(t, c.DumpToFile(exist, "json"))
	after, err := os.Stat(exist)
	assert.NoErr(t, err)
	assert.Eq(t, before.Mode(), after.Mode())
}
