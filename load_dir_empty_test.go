package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gookit/goutil/x/assert"
)

// With DataKey, a directory without a matching file replaced the existing list by an
// empty one, while without DataKey nothing is loaded.
func TestLoadFromDir_dataKeyNoFiles(t *testing.T) {
	var events []string
	c := New("dir-empty", WithHookFunc(func(event string, _ *Config) {
		events = append(events, event)
	}))
	assert.NoErr(t, c.LoadStrings(JSON, `{"tasks": ["old"]}`))
	events = nil

	dir := t.TempDir()
	withKey := func(lo *LoadOptions) { lo.DataKey = "tasks" }
	assert.NoErr(t, os.WriteFile(filepath.Join(dir, "readme.txt"), []byte("text"), 0644))
	assert.NoErr(t, c.LoadFromDir(dir, JSON, withKey))
	assert.Eq(t, []string{"old"}, c.Strings("tasks"))
	assert.Empty(t, events)

	// a matching file still replaces the list
	assert.NoErr(t, os.WriteFile(filepath.Join(dir, "a.json"), []byte(`{"name":"a"}`), 0644))
	assert.NoErr(t, c.LoadFromDir(dir, JSON, withKey))
	assert.Eq(t, "a", c.String("tasks[0].name"))
	assert.Eq(t, []string{OnLoadData}, events)
}
