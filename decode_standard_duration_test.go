package config_test

import (
	"testing"
	"time"

	"github.com/gookit/config/v2"
)

func TestDecodeStandardDurationForms(t *testing.T) {
	for _, value := range []string{"+1h", ".5s", "-.5s", "+.5s", "+1h30m", ".5ms", "1μs", "-1μs", "1h", "-1h"} {
		t.Run(value, func(t *testing.T) {
			c := config.New("duration", config.ParseTime)
			c.SetData(map[string]any{"timeout": value, "label": value})
			var dst struct {
				Timeout time.Duration
				Label   string
			}
			if err := c.Decode(&dst); err != nil {
				t.Fatal(err)
			}
			want, err := time.ParseDuration(value)
			if err != nil {
				t.Fatal(err)
			}
			if dst.Timeout != want || dst.Label != value {
				t.Fatalf("got %+v, want timeout %v and unchanged label %q", dst, want, value)
			}
		})
	}
}

func TestDecodeDurationKeepsExtendedUnits(t *testing.T) {
	for value, want := range map[string]time.Duration{
		"1day":         24 * time.Hour,
		"-1day":        -24 * time.Hour,
		"+1day":        24 * time.Hour,
		"+1week2hours": 170 * time.Hour,
		"1hour":        time.Hour,
	} {
		t.Run(value, func(t *testing.T) {
			c := config.New("duration", config.ParseTime)
			c.SetData(map[string]any{"timeout": value})
			var dst struct{ Timeout time.Duration }
			if err := c.Decode(&dst); err != nil {
				t.Fatal(err)
			}
			if dst.Timeout != want {
				t.Fatalf("got %v, want %v", dst.Timeout, want)
			}
		})
	}
}
