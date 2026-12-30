package yaml

import (
	"bytes"
	"fmt"
	"math"
	"testing"

	"github.com/gookit/config/v2"
	"github.com/gookit/goutil/testutil"
	"github.com/gookit/goutil/x/assert"
)

var yamlStr = `
name: app2
debug: false
age: 23
baseKey: value2

map1:
    key: val2
    key2: val20

arr1:
    - val1
    - val21
`

func Example() {
	config.WithOptions(config.ParseEnv)

	// add yaml decoder
	// only add decoder
	// config.SetDecoder(config.Yaml, Decoder)
	// Or
	config.AddDriver(Driver)

	err := config.LoadFiles("../testdata/yml_other.yml")
	if err != nil {
		panic(err)
	}

	// load from string
	_ = config.LoadSources(config.Yaml, []byte(yamlStr))

	fmt.Print("get config example:\n")

	name := config.String("name")
	fmt.Printf("get string\n - val: %v\n", name)

	arr1 := config.Strings("arr1")
	fmt.Printf("get array\n - val: %#v\n", arr1)

	val0 := config.String("arr1.0")
	fmt.Printf("get sub-value by path 'arr.index'\n - val: %#v\n", val0)

	map1 := config.StringMap("map1")
	fmt.Printf("get map\n - val: %#v\n", map1)

	val0 = config.String("map1.key")
	fmt.Printf("get sub-value by path 'map.key'\n - val: %#v\n", val0)

	// can parse env name(ParseEnv: true)
	fmt.Printf("get env 'envKey' val: %s\n", config.String("envKey", ""))
	fmt.Printf("get env 'envKey1' val: %s\n", config.String("envKey1", ""))

	// Out:
	// get config example:
	// age: 23
	// get string
	// - val: app2
	// get array
	// - val: []string{"val1", "val21"}
	// get sub-value by path 'arr.index'
	// - val: "val1"
	// get map
	// val: map[string]string{"key":"val2", "key2":"val20"}
	// get sub-value by path 'map.key'
	// - val: "val2"
	// get env 'envKey' val: /bin/zsh
	// get env 'envKey1' val: defValue
}

func TestDumpConfig(t *testing.T) {
	is := assert.New(t)
	c := config.NewEmpty("test")
	// Notice: before dump please set driver encoder
	c.AddDriver(Driver)
	err := c.LoadStrings(config.Yaml, yamlStr)
	is.NoErr(err)

	buf := new(bytes.Buffer)
	_, err = c.DumpTo(buf, config.Yaml)
	if err != nil {
		panic(err)
	}

	fmt.Printf("export config:\n%s", buf.String())
}

func TestLoadFile(t *testing.T) {
	c := config.NewEmpty("test")
	c.AddDriver(Driver)
	c.WithOptions(config.ParseEnv)

	err := c.LoadFiles("../testdata/yml_base.yml")
	if err != nil {
		panic(err)
	}

	fmt.Printf("config data: \n %#v\n", c.Data())
	assert.Eq(t, "app", c.String("name"))

	err = c.LoadFiles("../testdata/yml_other.yml")
	// config.LoadFiles("testdata/yml_base.yml", "testdata/yml_other.yml")
	if err != nil {
		panic(err)
	}

	fmt.Printf("config data: \n %#v\n", c.Data())
	assert.Eq(t, "app2", c.String("name"))
}

func TestDriver(t *testing.T) {
	is := assert.New(t)

	is.Eq("yaml", Driver.Name())
	// is.IsType(new(Encoder), JSONDriver.GetEncoder())

	c := config.NewEmpty("test")
	is.False(c.HasDecoder(config.Yaml))
	c.AddDriver(Driver)
	is.True(c.HasDecoder(config.Yaml))
	is.True(c.HasEncoder(config.Yaml))
}

// Support "=", ":", "." characters for default values
// see https://github.com/gookit/config/issues/9
func TestIssue2(t *testing.T) {
	is := assert.New(t)

	c := config.NewEmpty("test")
	c.AddDriver(Driver)
	c.WithOptions(config.ParseEnv)

	err := c.LoadStrings(config.Yaml, `
command: ${APP_COMMAND|app:run}
`)
	is.NoErr(err)
	testutil.MockEnvValue("APP_COMMAND", "new val", func(nv string) {
		is.Eq("new val", nv)
		is.Eq("new val", c.String("command"))
	})

	is.Eq("", config.Getenv("APP_COMMAND"))
	is.Eq("app:run", c.String("command"))

	c.ClearAll()
	err = c.LoadStrings(config.Yaml, `
command: ${ APP_COMMAND | app:run }
`)
	is.NoErr(err)
	testutil.MockEnvValue("APP_COMMAND", "new val", func(nv string) {
		is.Eq("new val", nv)
		is.Eq("new val", c.String("command"))
	})
	is.Eq("", config.Getenv("APP_COMMAND"))
	is.Eq("app:run", c.String("command"))
}

// Numbers loaded from JSON are float64. They must still be numbers after dumping them as YAML.
func TestDumpFloat(t *testing.T) {
	is := assert.New(t)

	src := config.New("src")
	src.AddDriver(Driver)
	is.NoErr(src.LoadStrings(config.JSON, `{
"limit": 1000000, "id": 12345678, "port": 80, "ratio": 1.5, "neg": -3000000, "tiny": 1e-7, "huge": 1e+30,
"list": [2000000], "sub": {"size": 5000000}
}`))

	var buf bytes.Buffer
	_, err := src.DumpTo(&buf, config.Yaml)
	is.NoErr(err)

	dst := config.New("dst")
	dst.AddDriver(Driver)
	is.NoErr(dst.LoadStrings(config.Yaml, buf.String()))

	is.Eq(1000000, dst.Int("limit"))
	is.Eq(-3000000, dst.Int("neg"))
	is.Eq(5000000, dst.Int("sub.size"))
	is.NoErr(dst.Error())
	is.Eq(src.Data(), dst.Data())
}

func TestEncoder_float(t *testing.T) {
	tests := []struct {
		value any
		want  string
	}{
		{0.0, "0.0"},
		{80.0, "80.0"},
		{-1.25, "-1.25"},
		{1e6, "1000000.0"},
		{float32(1e6), "1000000.0"},
		{float32(0.1), "0.1"},
		{1e-7, "1.0e-07"},
		{2.5e21, "2.5e+21"},
		{math.Inf(1), ".inf"},
		{math.Inf(-1), "-.inf"},
		{math.NaN(), ".nan"},
	}
	for _, tt := range tests {
		out, err := Encoder(map[string]any{"v": tt.value})
		assert.NoErr(t, err)
		assert.Eq(t, "v: "+tt.want+"\n", string(out))
	}
}
