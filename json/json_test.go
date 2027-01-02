package json

import (
	"fmt"
	"math"
	"testing"

	"github.com/gookit/config/v2"
	"github.com/gookit/goutil/x/assert"
)

func Example() {
	config.WithOptions(config.ParseEnv)

	// add Decoder and Encoder
	config.AddDriver(Driver)

	err := config.LoadFiles("testdata/json_base.json")
	if err != nil {
		panic(err)
	}

	fmt.Printf("config data: \n %#v\n", config.Data())

	err = config.LoadFiles("testdata/json_other.json")
	// config.LoadFiles("testdata/json_base.json", "testdata/json_other.json")
	if err != nil {
		panic(err)
	}

	fmt.Printf("config data: \n %#v\n", config.Data())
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

	// set value
	_ = config.Set("name", "new name")
	name = config.String("name")
	fmt.Printf("set string\n - val: %v\n", name)

	// if you want export config data
	// buf := new(bytes.Buffer)
	// _, err = config.DumpTo(buf, config.JSON)
	// if err != nil {
	// 	panic(err)
	// }
	// fmt.Printf("export config:\n%s", buf.String())
}

func TestDriver(t *testing.T) {
	is := assert.New(t)

	is.Eq("json", Driver.Name())

	c := config.NewEmpty("test")
	is.False(c.HasDecoder(config.JSON))
	c.AddDriver(Driver)

	is.True(c.HasDecoder(config.JSON))
	is.True(c.HasEncoder(config.JSON))

	m := struct {
		N string
	}{}
	err := Decoder([]byte(`{
// comments
"n":"v"}
`), &m)
	is.Nil(err)
	is.Eq("v", m.N)

	// disable clear comments
	old := config.JSONAllowComments
	config.JSONAllowComments = false
	err = Decoder([]byte(`{
// comments
"n":"v"}
`), &m)
	is.Err(err)

	config.JSONAllowComments = old
}

func TestDecoder_largeIntegers(t *testing.T) {
	c := config.New("test")
	c.AddDriver(Driver)
	err := c.LoadStrings(Driver.Name(), `{
	// a comment
	"id": 9007199254740993,
	"neg": -9007199254740993,
	"max": 18446744073709551615,
	"float": 1e18,
	"num": 12,
	"list": [1, {"id": 123456789012345679}]
}`)
	assert.NoErr(t, err)

	assert.Eq(t, int64(9007199254740993), c.Get("id"))
	assert.Eq(t, int64(-9007199254740993), c.Get("neg"))
	assert.Eq(t, uint64(math.MaxUint64), c.Get("max"))
	assert.Eq(t, int64(123456789012345679), c.Get("list.1.id"))

	// other numbers are still float64
	assert.Eq(t, 1e18, c.Get("float"))
	assert.Eq(t, float64(12), c.Get("num"))
	assert.Eq(t, float64(1), c.Get("list.0"))
}
