package config

import (
	"sync"
	"testing"
)

func TestConfig_CollectionReadLockRace(t *testing.T) {
	cfg := New("test-collection-read-race")
	cfg.SetData(map[string]any{
		"db": map[string]any{
			"count": 1,
			"port":  5432,
		},
		"tags": map[string]string{
			"env": "dev",
		},
	})

	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				if err := cfg.Set("db.count", n*200+j, true); err != nil {
					t.Error(err)
					return
				}
				if err := cfg.Set("tags.env", "prod", true); err != nil {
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
			for j := 0; j < 200; j++ {
				_ = cfg.IntMap("db")
				_ = cfg.StringMap("db")
				_ = cfg.Sub("tags")
			}
		}()
	}

	wg.Wait()
}
