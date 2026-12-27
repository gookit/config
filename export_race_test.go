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
	})

	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				_ = cfg.Set("count", n*100+j)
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
				_ = cfg.Structure("", &dst)
				buf.Reset()
				_, _ = cfg.DumpTo(&buf, JSON)
			}
		}()
	}

	wg.Wait()
}
