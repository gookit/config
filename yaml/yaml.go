/*
Package yaml is a driver use YAML format content as config source

Usage please see example:
*/
package yaml

import (
	"math"
	"strconv"
	"strings"

	"github.com/goccy/go-yaml"
	"github.com/gookit/config/v2"
)

// Decoder the yaml content decoder
var Decoder config.Decoder = yaml.Unmarshal

// Encoder the yaml content encoder
var Encoder config.Encoder = func(v any) ([]byte, error) {
	return yaml.MarshalWithOptions(v,
		yaml.CustomMarshaler(func(f float64) ([]byte, error) { return formatFloat(f, 64), nil }),
		yaml.CustomMarshaler(func(f float32) ([]byte, error) { return formatFloat(float64(f), 32), nil }),
	)
}

// Driver for yaml
var Driver = config.NewDriver(config.Yaml, Decoder, Encoder).WithAliases(config.Yml)

// formatFloat always writes a decimal point. Without it YAML reads a number like 1e+06 as a string.
func formatFloat(f float64, bitSize int) []byte {
	switch {
	case math.IsNaN(f):
		return []byte(".nan")
	case math.IsInf(f, 1):
		return []byte(".inf")
	case math.IsInf(f, -1):
		return []byte("-.inf")
	}

	// same limits as encoding/json
	format := byte('f')
	if abs := math.Abs(f); abs != 0 && (abs < 1e-6 || abs >= 1e21) {
		format = 'e'
	}

	str := strconv.FormatFloat(f, format, -1, bitSize)
	if !strings.Contains(str, ".") {
		if mantissa, exponent, ok := strings.Cut(str, "e"); ok {
			str = mantissa + ".0e" + exponent
		} else {
			str += ".0"
		}
	}
	return []byte(str)
}
