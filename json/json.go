// Package json use the https://github.com/json-iterator/go for parse json
package json

import (
	"bytes"

	"github.com/goccy/go-json"
	"github.com/gookit/config/v2"
	"github.com/gookit/config/v2/internal/jsonint"
	"github.com/gookit/goutil/jsonutil"
)

var (
	// Decoder for json
	//
	// In a map[string]any, integers from 2^53 on are decoded to int64 or uint64 when they fit,
	// because a float64 would round them.
	Decoder config.Decoder = func(data []byte, v any) (err error) {
		if config.JSONAllowComments {
			data = []byte(jsonutil.StripComments(string(data)))
		}
		if err = json.Unmarshal(data, v); err != nil {
			return err
		}

		return jsonint.Restore(v, func(exact any) error {
			dec := json.NewDecoder(bytes.NewReader(data))
			dec.UseNumber()
			return dec.Decode(exact)
		})
	}

	// Encoder for json
	Encoder config.Encoder = json.Marshal
	// Driver for json
	Driver = config.NewDriver(config.JSON, Decoder, Encoder)
)
