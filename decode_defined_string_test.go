package config_test

import (
	"testing"
	"time"

	"github.com/gookit/config/v2"
)

type definedStringValue string

type stringerStringValue string

func (stringerStringValue) String() string { return "not the underlying value" }

func TestDecodeDefinedStringEnvironment(t *testing.T) {
	t.Setenv("CONFIG_DEFINED_STRING_VALUE", "expanded")
	for _, tc := range []struct {
		name  string
		value any
		want  string
	}{
		{"defined", definedStringValue("${CONFIG_DEFINED_STRING_VALUE}"), "expanded"},
		{"stringer", stringerStringValue("${CONFIG_DEFINED_STRING_VALUE}"), "expanded"},
		{"empty", definedStringValue(""), ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := config.New("defined-string", config.ParseEnv)
			c.SetData(map[string]any{"value": tc.value})
			var dst struct{ Value string }
			if err := c.Decode(&dst); err != nil {
				t.Fatal(err)
			}
			if dst.Value != tc.want {
				t.Fatalf("decoded string = %q; want %q", dst.Value, tc.want)
			}
		})
	}
}

func TestStringDefinedStringEnvironment(t *testing.T) {
	t.Setenv("CONFIG_DEFINED_PORT", "8080")
	const port = definedStringValue("${CONFIG_DEFINED_PORT}")
	plain := config.NewEmpty("plain")
	plain.SetData(map[string]any{"port": port})
	if got := plain.String("port"); got != string(port) {
		t.Errorf("String without ParseEnv returned %q, want %q", got, port)
	}

	c := config.New("defined-string", config.ParseEnv)
	c.SetData(map[string]any{"port": port})
	if got := c.String("port"); got != "8080" {
		t.Errorf("String returned %q, want 8080", got)
	}
	if got := c.Int("port"); got != 8080 {
		t.Errorf("Int returned %d, want 8080", got)
	}
}

func TestDecodeDefinedStringDuration(t *testing.T) {
	t.Setenv("CONFIG_DEFINED_STRING_DURATION", "15s")
	for _, tc := range []struct {
		name    string
		value   definedStringValue
		options []config.OptionFn
		want    time.Duration
	}{
		{"time", "-15s", []config.OptionFn{config.ParseTime}, -15 * time.Second},
		{"environment and time", "${CONFIG_DEFINED_STRING_DURATION}", []config.OptionFn{config.ParseEnv, config.ParseTime}, 15 * time.Second},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := config.New("defined-string", tc.options...)
			c.SetData(map[string]any{"value": tc.value})
			var dst struct{ Value time.Duration }
			if err := c.Decode(&dst); err != nil {
				t.Fatal(err)
			}
			if dst.Value != tc.want {
				t.Fatalf("decoded duration = %v; want %v", dst.Value, tc.want)
			}
		})
	}
}
