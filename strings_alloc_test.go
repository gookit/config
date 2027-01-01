package config

import (
	"strconv"
	"testing"
)

func TestStringsEmptyDecodedList(t *testing.T) {
	c := New("test", EnableCache)
	c.SetData(map[string]any{"empty": []any{}, "nil": []any(nil)})
	for _, key := range []string{"empty", "nil"} {
		for i := 0; i < 2; i++ {
			if got := c.Strings(key); got != nil {
				t.Errorf("Strings(%q) = %#v, want nil", key, got)
			}
		}
	}
}

func BenchmarkStringsDecodedList(b *testing.B) {
	for _, n := range []int{0, 8, 128, 1024} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			c := New("bench")
			values := make([]any, n)
			for i := range values {
				values[i] = "example.org"
			}
			c.SetData(map[string]any{"hosts": values})
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if len(c.Strings("hosts")) != n {
					b.Fatal("unexpected length")
				}
			}
		})
	}
}
