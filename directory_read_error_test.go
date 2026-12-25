package config

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestDirectoryReadError(t *testing.T) {
	dir := t.TempDir()
	if err := os.Symlink(filepath.Join(dir, "missing"), filepath.Join(dir, "app.json")); err != nil {
		t.Skip(err)
	}
	if err := New("dir").LoadFromDir(dir, JSON); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected missing file error, got %v", err)
	}
}
