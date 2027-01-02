package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/go-viper/mapstructure/v2"
	"github.com/gookit/goutil/structs"
)

// Decode all config data to the dst ptr
//
// Usage:
//
//	myConf := &MyConf{}
//	config.Decode(myConf)
func Decode(dst any) error { return dc.Decode(dst) }

// Decode all config data to the dst ptr.
//
// It's equals:
//
//	c.Structure("", dst)
func (c *Config) Decode(dst any) error {
	return c.Structure("", dst)
}

// MapStruct alias method of the 'Structure'
//
// Usage:
//
//	dbInfo := &Db{}
//	config.MapStruct("db", dbInfo)
func MapStruct(key string, dst any) error { return dc.MapStruct(key, dst) }

// MapStruct alias method of the 'Structure'
func (c *Config) MapStruct(key string, dst any) error { return c.Structure(key, dst) }

// BindStruct alias method of the 'Structure'
func BindStruct(key string, dst any) error { return dc.BindStruct(key, dst) }

// BindStruct alias method of the 'Structure'
func (c *Config) BindStruct(key string, dst any) error { return c.Structure(key, dst) }

// MapOnExists mapping data to the dst structure only on key exists.
func MapOnExists(key string, dst any) error {
	return dc.MapOnExists(key, dst)
}

// MapOnExists mapping data to the dst structure only on key exists.
//
//   - Support ParseEnv on mapping
//   - Support ParseDefault on mapping
func (c *Config) MapOnExists(key string, dst any) error {
	err := c.Structure(key, dst)
	if err != nil && err == ErrNotFound {
		return nil
	}
	return err
}

// Structure get config data and binding to the dst structure.
//
//   - Support ParseEnv on mapping
//   - Support ParseDefault on mapping
//
// Usage:
//
//	dbInfo := Db{}
//	config.Structure("db", &dbInfo)
func (c *Config) Structure(key string, dst any) (err error) {
	if err = c.decodeStructure(key, dst); err != nil {
		return err
	}

	// init default value by tag: default
	if c.opts.ParseDefault {
		err = structs.InitDefaults(dst, func(opt *structs.InitOptions) {
			opt.ParseEnv = c.opts.ParseEnv
			opt.ParseTime = c.opts.ParseTime
		})
	}
	return err
}

// Keep nested maps protected until the decoder has finished reading them.
func (c *Config) decodeStructure(key string, dst any) error {
	c.lock.RLock()
	defer c.lock.RUnlock()

	var data any = c.data
	if key == "" {
		if len(c.data) == 0 {
			return nil
		}
	} else {
		var ok bool
		data, ok = c.lookupValue(key)
		if !ok {
			return ErrNotFound
		}
	}

	bindConf := c.opts.makeDecoderConfig()
	bindConf.Result = dst
	decoder, err := mapstructure.NewDecoder(bindConf)
	if err != nil {
		return err
	}
	return decoder.Decode(data)
}

// ToJSON string, will ignore error
func (c *Config) ToJSON() string {
	buf := &bytes.Buffer{}

	_, err := c.DumpTo(buf, JSON)
	if err != nil {
		return ""
	}
	return buf.String()
}

// WriteTo a writer
func WriteTo(out io.Writer) (int64, error) { return dc.WriteTo(out) }

// WriteTo Write out config data representing the current state to a writer.
func (c *Config) WriteTo(out io.Writer) (n int64, err error) {
	return c.DumpTo(out, c.opts.DumpFormat)
}

// DumpTo a writer and use format
func DumpTo(out io.Writer, format string) (int64, error) { return dc.DumpTo(out, format) }

// DumpTo use the format(json,yaml,toml) dump config data to a writer
func (c *Config) DumpTo(out io.Writer, format string) (n int64, err error) {
	encoded, empty, err := c.encodeData(format)
	if err != nil || empty {
		return 0, err
	}
	num, err := fmt.Fprintln(out, string(encoded))
	return int64(num), err
}

func (c *Config) encodeData(format string) ([]byte, bool, error) {
	c.lock.RLock()
	defer c.lock.RUnlock()

	format = c.resolveFormat(format)
	encoder, ok := c.encoders[format]
	if !ok {
		return nil, false, errors.New("not exists/register encoder for the format: " + format)
	}
	if len(c.data) == 0 {
		return nil, true, nil
	}
	encoded, err := encoder(c.data)
	return encoded, false, err
}

// DumpToFile use the format(json,yaml,toml) dump config data to a writer
func (c *Config) DumpToFile(fileName string, format string) (err error) {
	// Encode before opening the destination, so an encoder error cannot truncate it.
	var buf bytes.Buffer
	if _, err = c.DumpTo(&buf, format); err != nil {
		return err
	}
	return os.WriteFile(fileName, buf.Bytes(), defaultFilePerm)
}
