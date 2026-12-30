package config

import (
	"bytes"
	"encoding/json"
	"math"
	"slices"
	"strconv"

	"github.com/gookit/goutil/jsonutil"
)

// Driver interface.
// TODO refactor: rename GetDecoder() to Decode(), rename GetEncoder() to Encode()
type Driver interface {
	Name() string
	Aliases() []string // alias format names, use for resolve format name
	GetDecoder() Decoder
	GetEncoder() Encoder
}

// DriverV2 interface.
type DriverV2 interface {
	Name() string      // driver name, also is format name.
	Aliases() []string // alias format names, use for resolve format name
	Decode(blob []byte, v any) (err error)
	Encode(v any) (out []byte, err error)
}

// Decoder for decode yml,json,toml format content
type Decoder func(blob []byte, v any) (err error)

// Encoder for decode yml,json,toml format content
type Encoder func(v any) (out []byte, err error)

// StdDriver struct
type StdDriver struct {
	name    string
	aliases []string
	decoder Decoder
	encoder Encoder
}

// NewDriver new std driver instance.
func NewDriver(name string, dec Decoder, enc Encoder) *StdDriver {
	return &StdDriver{name: name, decoder: dec, encoder: enc}
}

// WithAliases set aliases for driver
func (d *StdDriver) WithAliases(aliases ...string) *StdDriver {
	d.aliases = aliases
	return d
}

// WithAlias add alias for driver
func (d *StdDriver) WithAlias(alias string) *StdDriver {
	d.aliases = append(d.aliases, alias)
	return d
}

// Name of driver
func (d *StdDriver) Name() string { return d.name }

// Aliases format name of driver
func (d *StdDriver) Aliases() []string {
	return d.aliases
}

// Decode of driver
func (d *StdDriver) Decode(blob []byte, v any) (err error) {
	return d.decoder(blob, v)
}

// Encode of driver
func (d *StdDriver) Encode(v any) ([]byte, error) {
	return d.encoder(v)
}

// GetDecoder of driver
func (d *StdDriver) GetDecoder() Decoder {
	return d.decoder
}

// GetEncoder of driver
func (d *StdDriver) GetEncoder() Encoder {
	return d.encoder
}

/*************************************************************
 * JSON driver
 *************************************************************/

var (
	// JSONAllowComments support write comments on json file.
	JSONAllowComments = true

	// JSONMarshalIndent if not empty, will use json.MarshalIndent for encode data.
	//
	// Deprecated: please use JSONDriver.MarshalIndent
	JSONMarshalIndent string
)

// JSONDecoder for json decode
var JSONDecoder Decoder = func(data []byte, v any) (err error) {
	JSONDriver.ClearComments = JSONAllowComments
	return JSONDriver.Decode(data, v)
}

// JSONEncoder for json encode
var JSONEncoder Encoder = func(v any) (out []byte, err error) {
	JSONDriver.MarshalIndent = JSONMarshalIndent
	return JSONDriver.Encode(v)
}

// JSONDriver instance fot json
var JSONDriver = &jsonDriver{
	driverName:    JSON,
	ClearComments: JSONAllowComments,
	MarshalIndent: JSONMarshalIndent,
}

// jsonDriver for json format content
type jsonDriver struct {
	driverName string
	// ClearComments before parse JSON string.
	ClearComments bool
	// MarshalIndent if not empty, will use json.MarshalIndent for encode data.
	// If empty, the value of JSONMarshalIndent is used.
	MarshalIndent string
}

// Name of the driver
func (d *jsonDriver) Name() string {
	return d.driverName
}

// Aliases of the driver
func (d *jsonDriver) Aliases() []string {
	return nil
}

// Decode for the driver.
//
// Numbers are decoded to float64. In a map[string]any, integers from 2^53 on are decoded
// to int64 or uint64 when they fit, because a float64 would round them.
func (d *jsonDriver) Decode(data []byte, v any) error {
	if d.ClearComments {
		data = []byte(jsonutil.StripComments(string(data)))
	}
	if err := json.Unmarshal(data, v); err != nil {
		return err
	}

	if mp, ok := v.(*map[string]any); ok && hasLargeNumber(*mp) {
		return restoreLargeInts(data, *mp)
	}
	return nil
}

// maxSafeInt is the first integer from which a float64 can't hold every integer: 2^53.
const maxSafeInt = 1 << 53

// hasLargeNumber reports whether the decoded JSON value contains a number that may have
// been an integer rounded by the conversion to float64.
func hasLargeNumber(val any) bool {
	switch tv := val.(type) {
	case float64:
		return math.Abs(tv) >= maxSafeInt
	case map[string]any:
		for _, v := range tv {
			if hasLargeNumber(v) {
				return true
			}
		}
	case []any:
		return slices.ContainsFunc(tv, hasLargeNumber)
	}
	return false
}

// restoreLargeInts decodes the data again and replaces the large integers in mp, which
// are rounded as float64, with their exact int64 or uint64 value.
func restoreLargeInts(data []byte, mp map[string]any) error {
	var exact map[string]any
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if err := dec.Decode(&exact); err != nil {
		return err
	}

	for key, val := range exact {
		mp[key] = exactInts(mp[key], val)
	}
	return nil
}

// exactInts returns val with its large integers replaced. exact is the same JSON value,
// decoded with json.Number.
func exactInts(val, exact any) any {
	switch tv := exact.(type) {
	case json.Number:
		if f, ok := val.(float64); !ok || math.Abs(f) < maxSafeInt {
			return val
		}
		if i64, err := strconv.ParseInt(tv.String(), 10, 64); err == nil {
			return i64
		}
		if u64, err := strconv.ParseUint(tv.String(), 10, 64); err == nil {
			return u64
		}
	case map[string]any:
		if mp, ok := val.(map[string]any); ok {
			for key, sub := range tv {
				mp[key] = exactInts(mp[key], sub)
			}
		}
	case []any:
		if list, ok := val.([]any); ok {
			for i, sub := range tv {
				list[i] = exactInts(list[i], sub)
			}
		}
	}
	return val
}

// GetDecoder for the driver
func (d *jsonDriver) GetDecoder() Decoder {
	return d.Decode
}

// Encode for the driver
func (d *jsonDriver) Encode(v any) (out []byte, err error) {
	indent := d.MarshalIndent
	if indent == "" {
		indent = JSONMarshalIndent
	}

	if indent != "" {
		return json.MarshalIndent(v, "", indent)
	}
	return json.Marshal(v)
}

// GetEncoder for the driver
func (d *jsonDriver) GetEncoder() Encoder {
	return d.Encode
}
