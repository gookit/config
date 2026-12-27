package config

import (
	"bytes"
	"sync"
	"testing"
)

func TestConfig_ExportReadLockRace(t *testing.T) {
	cfg := New("test-export-race")
	cfg.SetData(map[string]any{
		"name":  "app",
		"count": 1,
		"db":    map[string]any{"count": 1},
	})

	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				if err := cfg.Set("count", n*100+j); err != nil {
					t.Error(err)
					return
				}
				if err := cfg.Set("db.count", n*100+j, true); err != nil {
					t.Error(err)
					return
				}
			}
		}(i)
	}

	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var dst struct {
				Name  string
				Count int
			}
			var buf bytes.Buffer
			for j := 0; j < 100; j++ {
				if err := cfg.Structure("", &dst); err != nil {
					t.Error(err)
					return
				}
				var db struct{ Count int }
				if err := cfg.Structure("db", &db); err != nil {
					t.Error(err)
					return
				}
				buf.Reset()
				if _, err := cfg.DumpTo(&buf, JSON); err != nil {
					t.Error(err)
					return
				}
			}
		}()
	}

	wg.Wait()
}
