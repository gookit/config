package config

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func writeFilterTestFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadFilesByFilterSeesEarlierFiles(t *testing.T) {
	dir := t.TempDir()
	first := writeFilterTestFile(t, dir, "first.json", `{"loadExtra":true}`)
	second := writeFilterTestFile(t, dir, "second.json", `{"extra":"loaded"}`)
	c := New("filter-order")
	err := c.LoadFilesByFilter([]string{first, second}, func(file string, cfg *Config) (bool, string) {
		return file == first || cfg.Bool("loadExtra"), ""
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := c.String("extra"); got != "loaded" {
		t.Errorf("extra = %q, want loaded", got)
	}
}

func TestLoadFilesByFilterCacheAndHook(t *testing.T) {
	dir := t.TempDir()
	first := writeFilterTestFile(t, dir, "first.json", `{"loadExtra":true}`)
	second := writeFilterTestFile(t, dir, "second.cfg", `{"extra":"loaded"}`)
	skipped := filepath.Join(dir, "skipped.json")
	var seen, events []string
	c := New("filter-cache", EnableCache, WithHookFunc(func(event string, cfg *Config) {
		events = append(events, event)
		if event == OnLoadData {
			seen = append(seen, cfg.String("extra"))
		}
	}))
	c.SetData(map[string]any{"loadExtra": false})
	err := c.LoadFilesByFilter([]string{first, skipped, second}, func(file string, cfg *Config) (bool, string) {
		switch file {
		case first:
			if err := cfg.Set("fromFilter", true); err != nil {
				t.Fatal(err)
			}
			if cfg.Bool("loadExtra") {
				t.Error("loadExtra should be false before loading the first file")
			}
			return true, ""
		case second:
			return cfg.Bool("loadExtra"), JSON
		default:
			return false, ""
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if !c.Bool("fromFilter") {
		t.Error("filter's Set did not take effect")
	}
	if want := []string{OnSetData, OnSetValue, OnLoadData}; !slices.Equal(events, want) {
		t.Errorf("hook events = %q, want %q", events, want)
	}
	if len(seen) != 1 || seen[0] != "loaded" {
		t.Errorf("load hook saw %q, want [loaded]", seen)
	}
	files := c.LoadedFiles()
	if len(files) != 2 || files[0] != first || files[1] != second {
		t.Errorf("loaded files = %v, want [%s %s]", files, first, second)
	}
}

func TestLoadFilesByFilterStopsOnError(t *testing.T) {
	dir := t.TempDir()
	first := writeFilterTestFile(t, dir, "first.json", `{"first":"loaded"}`)
	broken := writeFilterTestFile(t, dir, "broken.json", `{`)
	last := filepath.Join(dir, "last.json")
	var seen, events []string
	c := New("filter-error", WithHookFunc(func(event string, cfg *Config) {
		events = append(events, event)
		if event == OnLoadData {
			seen = append(seen, cfg.String("first"))
		}
	}))
	var visited []string
	err := c.LoadFilesByFilter([]string{first, broken, last}, func(file string, _ *Config) (bool, string) {
		visited = append(visited, file)
		return true, ""
	})
	if err == nil {
		t.Error("expected a parse error")
	}
	if len(visited) != 2 || visited[0] != first || visited[1] != broken {
		t.Errorf("visited files = %v, want [%s %s]", visited, first, broken)
	}
	if !slices.Equal(events, []string{OnLoadData}) {
		t.Errorf("hook events = %q, want [%s]", events, OnLoadData)
	}
	if len(seen) != 1 || seen[0] != "loaded" {
		t.Errorf("load hook saw %q, want [loaded]", seen)
	}
	files := c.LoadedFiles()
	if len(files) != 1 || files[0] != first {
		t.Errorf("loaded files = %v, want [%s]", files, first)
	}
}

func TestLoadFilesByFilterAllSkipped(t *testing.T) {
	var hooks int
	c := New("filter-skipped", WithHookFunc(func(_ string, _ *Config) {
		hooks++
	}))
	if err := c.LoadFilesByFilter([]string{"missing.json"}, func(_ string, _ *Config) (bool, string) {
		return false, ""
	}); err != nil {
		t.Fatal(err)
	}
	if hooks != 0 || len(c.LoadedFiles()) != 0 {
		t.Errorf("skipping every file fired %d load hooks and loaded %v", hooks, c.LoadedFiles())
	}
}

func TestLoadFilesByFilterConcurrentRead(t *testing.T) {
	file := writeFilterTestFile(t, t.TempDir(), "data.json", `{"name":"loaded"}`)
	c := New("filter-concurrent-read", EnableCache)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < 100; i++ {
			_ = c.String("name")
			_ = c.Get("name")
		}
	}()
	defer func() { <-done }()
	for i := 0; i < 100; i++ {
		if err := c.LoadFilesByFilter([]string{file}, func(_ string, cfg *Config) (bool, string) {
			_ = cfg.String("name")
			return true, ""
		}); err != nil {
			t.Fatal(err)
		}
	}
}
