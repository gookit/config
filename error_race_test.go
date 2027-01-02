package config

import (
	"sync"
	"testing"
)

func TestConcurrentConfigError(t *testing.T) {
	c := New("errors")
	c.SetData(map[string]any{"flag": "invalid"})

	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				c.Get("")
				c.Error()
				c.Bool("flag")
			}
		}()
	}
	wg.Wait()

	if c.Error() == nil {
		t.Fatal("expected the last conversion error")
	}
	if err := c.Error(); err != nil {
		t.Fatalf("Error did not clear the last error: %v", err)
	}
}
