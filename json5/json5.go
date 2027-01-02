// Package json5 support for parse and load json5
package json5

import (
	"bytes"
	"encoding/json"

	"github.com/gookit/config/v2"
	"github.com/gookit/config/v2/internal/jsonint"
	"github.com/titanous/json5"
)

// Name for driver
const Name = "json5"

// NAME for driver
const NAME = Name

// JSONMarshalIndent if not empty, will use json.MarshalIndent for encode data.
var JSONMarshalIndent string

var (
	// Decoder for json
	//
	// In a map[string]any, integers from 2^53 on are decoded to int64 or uint64 when they fit,
	// because a float64 would round them.
	Decoder config.Decoder = func(data []byte, v any) error {
		if err := json5.Unmarshal(data, v); err != nil {
			return err
		}

		return jsonint.Restore(v, func(exact any) error {
			dec := json5.NewDecoder(bytes.NewReader(data))
			dec.UseNumber()
			return dec.Decode(exact)
		})
	}

	// Encoder for json5
	Encoder config.Encoder = func(v any) (out []byte, err error) {
		if len(JSONMarshalIndent) == 0 {
			return json.Marshal(v)
		}
		return json.MarshalIndent(v, "", JSONMarshalIndent)
	}

	// Driver for json5
	Driver = config.NewDriver(Name, Decoder, Encoder)
)
