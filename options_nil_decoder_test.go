package config_test

import (
	"testing"

	"github.com/gookit/config/v2"
)

func TestWithTagNameNilDecoderConfig(t *testing.T) {
	for _, name := range []string{"configured", "nil"} {
		t.Run(name, func(t *testing.T) {
			cfg := config.New("custom-tag", func(options *config.Options) {
				if name == "nil" {
					options.DecoderConfig = nil
				}
			}, config.WithTagName("json"))
			if err := cfg.Set("display_name", "Ada"); err != nil {
				t.Fatal(err)
			}
			var result struct {
				Name string `json:"display_name"`
			}
			if err := cfg.BindStruct("", &result); err != nil {
				t.Fatal(err)
			}
			if result.Name != "Ada" {
				t.Fatalf("custom tag was ignored: got %q", result.Name)
			}
		})
	}
}
