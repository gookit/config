package config

import (
	"flag"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/gookit/goutil/dump"
	"github.com/gookit/goutil/fsutil"
	"github.com/gookit/goutil/testutil"
	"github.com/gookit/goutil/x/assert"
)

func TestDefaultLoad(t *testing.T) {
	is := assert.New(t)

	ClearAll()
	err := LoadFiles("testdata/json_base.json", "testdata/json_other.json")
	is.Nil(err)

	ClearAll()
	err = LoadFilesByFormat(JSON, "testdata/json_base.json", "testdata/json_other.json")
	is.Nil(err)

	ClearAll()
	err = LoadExists("testdata/json_base.json", "not-exist.json")
	is.Nil(err)

	ClearAll()
	err = LoadExistsByFormat(JSON, "testdata/json_base.json", "not-exist.json")
	is.Nil(err)

	ClearAll()
	// load map
	err = LoadData(map[string]any{
		"name":    "inhere",
		"age":     28,
		"working": true,
		"tags":    []string{"a", "b"},
		"info":    map[string]string{"k1": "a", "k2": "b"},
	})
	is.NotEmpty(Data())
	is.NotEmpty(Keys())
	is.Empty(Sub("not-exist"))
	is.Nil(err)
}

func TestLoadFilesByFilter(t *testing.T) {
	is := assert.New(t)

	ClearAll()
	err := LoadFilesByFilter([]string{"testdata/json_base.json", "testdata/json_other.json"}, func(file string, c *Config) (bool, string) {
		return fsutil.IsFile(file), ""
	})
	is.Nil(err)
	is.NotEmpty(Data())
}

func TestLoad(t *testing.T) {
	is := assert.New(t)

	var name string
	c := New("test").
		WithOptions(WithHookFunc(func(event string, c *Config) {
			name = event
		}))
	err := c.LoadExists("testdata/json_base.json", "not-exist.json")
	is.Nil(err)

	c.ClearAll()
	is.Eq(OnCleanData, name)

	// load map data
	err = c.LoadData(map[string]any{
		"name":    "inhere",
		"age":     float64(28),
		"working": true,
		"tags":    []string{"a", "b"},
		"info":    map[string]string{"k1": "a", "k2": "b"},
	}, map[string]string{"str-map": "value"})

	is.Eq(OnLoadData, name)
	is.NotEmpty(c.Data())
	is.Nil(err)
	is.Eq("value", c.String("str-map"))

	// LoadData
	err = c.LoadData("invalid")
	is.Err(err)

	is.Panics(func() {
		c.WithOptions(ParseEnv)
	})

	err = c.LoadStrings(JSON, `{"name": "inhere"}`, jsonStr)
	is.Nil(err)

	// LoadSources
	err = c.LoadSources(JSON, []byte(`{"name": "inhere"}`), []byte(jsonStr))
	is.Nil(err)

	err = c.LoadSources(JSON, []byte(`invalid`))
	is.Err(err)

	err = c.LoadSources(JSON, []byte(`{"name": "inhere"}`), []byte(`invalid`))
	is.Err(err)

	c = New("test")

	// LoadFiles
	err = c.LoadFiles("not-exist.json")
	is.Err(err)

	err = c.LoadFiles("testdata/json_error.json")
	is.Err(err)

	err = c.LoadExists("testdata/json_error.json")
	is.Err(err)

	// LoadStrings
	err = c.LoadStrings("invalid", jsonStr)
	is.Err(err)

	err = c.LoadStrings(JSON, "invalid")
	is.Err(err)

	err = c.LoadStrings(JSON, `{"name": "inhere"}`, "invalid")
	is.Err(err)
}

func TestLoad_error(t *testing.T) {
	is := assert.New(t)

	err := LoadFilesByFormat(Yaml, "testdata/json_base.json")
	is.Err(err)

	err = LoadExistsByFormat(Yaml, "testdata/json_base.json")
	is.Err(err)
}

func TestLoadRemote(t *testing.T) {
	is := assert.New(t)

	// invalid remote url
	url3 := "invalid-url"
	err := LoadRemote(JSON, url3)
	is.Err(err)

	if runtime.GOOS == "windows" {
		t.Skip("skip test load remote on Windows")
		return
	}

	// load remote config
	c := New("remote")
	url := "https://raw.githubusercontent.com/gookit/config/master/testdata/json_base.json"
	err = c.LoadRemote(JSON, url)
	is.Nil(err)
	is.Eq("123", c.String("age", ""))

	is.Len(c.LoadedUrls(), 1)
	is.Eq(url, c.LoadedUrls()[0])

	// load invalid remote data
	url1 := "https://raw.githubusercontent.com/gookit/config/master/testdata/json_error.json"
	err = c.LoadRemote(JSON, url1)
	is.Err(err)

	// load not exist
	url2 := "https://raw.githubusercontent.com/gookit/config/master/testdata/not-exist.txt"
	err = c.LoadRemote(JSON, url2)
	is.Err(err)
}

func TestLoadFlags(t *testing.T) {
	is := assert.New(t)

	ClearAll()
	c := Default()
	bakArgs := os.Args
	defer func() {
		os.Args = bakArgs
	}()

	defines := []string{"name",
		"env:Set the run `env`",
		"debug:bool", "age:int", "var0:uint",
		"unknownTyp:notExist",
		"desc:string:This is a custom description: abc",
	}

	// custom global flag instance
	flag.CommandLine = flag.NewFlagSet("binFile", flag.ContinueOnError)

	t.Run("show help", func(t *testing.T) {
		// show help
		os.Args = []string{"./binFile", "--help"}
		is.Nil(LoadFlags(defines))
		// reset flag instance
		flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)
	})

	t.Run("load flags", func(t *testing.T) {
		// --name inhere --env dev --age 99 --debug
		os.Args = []string{
			"./binFile",
			"--env", "dev",
			"--age", "99",
			"--var0", "12",
			"--name", "inhere",
			"--unknownTyp", "val",
			"--debug",
			"--desc=abc",
		}

		// load flag info
		err := LoadFlags(defines)
		is.Nil(err)
		is.Eq("inhere", c.String("name", ""))
		is.Eq("dev", c.String("env", ""))
		is.Eq(99, c.Int("age"))
		is.Eq(uint(12), c.Uint("var0"))
		is.Eq(uint(20), c.Uint("not-exist", uint(20)))
		is.Eq("val", c.Get("unknownTyp"))
		is.True(c.Bool("debug", false))
		is.Eq("abc", c.String("desc"))
		descFlag := flag.Lookup("desc")
		is.NotNil(descFlag)
		is.Eq("This is a custom description: abc", descFlag.Usage)
	})

	t.Run("set sub key", func(t *testing.T) {
		// set sub key
		c = New("flag")
		_ = c.LoadStrings(JSON, jsonStr)
		os.Args = []string{
			"./binFile",
			"--map1.key", "new val",
		}
		is.Eq("val", c.String("map1.key"))
		err := c.LoadFlags([]string{"--map1.key"})
		is.NoErr(err)
		is.Eq("new val", c.String("map1.key"))
	})
	// fmt.Println(err)
	// fmt.Printf("%#v\n", c.Data())
}

func TestLoadFlagsErrors(t *testing.T) {
	args, flags := os.Args, flag.CommandLine
	t.Cleanup(func() { os.Args, flag.CommandLine = args, flags })

	t.Run("parse error before applying flags", func(t *testing.T) {
		flag.CommandLine = flag.NewFlagSet("app", flag.ContinueOnError)
		flag.CommandLine.SetOutput(io.Discard)
		os.Args = []string{"app", "--env=prod", "--port=invalid"}

		c := New("app")
		c.SetData(map[string]any{"env": "dev", "port": 8080})
		assert.Err(t, c.LoadFlags([]string{"env", "port:int"}))
		assert.Eq(t, "dev", c.String("env"))
		assert.Eq(t, 8080, c.Int("port"))
	})

	t.Run("config rejects value", func(t *testing.T) {
		flag.CommandLine = flag.NewFlagSet("app", flag.ContinueOnError)
		os.Args = []string{"app", "--env=prod"}

		c := New("app", Readonly)
		assert.Eq(t, ErrReadonly, c.LoadFlags([]string{"env"}))
		assert.False(t, c.Exists("env"))
	})
}

func TestLoadOSEnv(t *testing.T) {
	ClearAll()

	envMap := map[string]string{
		"APP_NAME":  "config",
		"app_debug": "true",
		"test_env0": "val0",
		"TEST_ENV1": "val1",
	}
	testutil.MockEnvValues(envMap, func() {
		assert.Eq(t, "", String("test_env0"))

		LoadOSEnv([]string{"APP_NAME", "app_debug", "test_env0"}, true)

		assert.True(t, Bool("app_debug"))
		assert.Eq(t, "config", String("app_name"))
		assert.Eq(t, "val0", String("test_env0"))
		assert.Eq(t, "", String("test_env1"))
	})

	ClearAll()
}

func TestLoadOSEnvs(t *testing.T) {
	ClearAll()

	envMap := map[string]string{
		"APP_NAME":  "config",
		"APP_DEBUG": "true",
		"TEST_ENV0": "val0",
		"TEST_ENV1": "val1",
	}
	testutil.MockEnvValues(envMap, func() {
		assert.Eq(t, "", String("test_env0"))
		assert.Eq(t, "val0", Getenv("TEST_ENV0"))

		LoadOSEnvs(map[string]string{
			"APP_NAME":  "",
			"APP_DEBUG": "app_debug",
			"TEST_ENV0": "test0",
		})

		assert.True(t, Bool("app_debug"))
		assert.Eq(t, "config", String("app_name"))
		assert.Eq(t, "val0", String("test0"))
		assert.Eq(t, "", String("test_env1"))
	})
	ClearAll()

	// LoadOSEnvByFilter
	testutil.MockEnvValues(envMap, func() {
		assert.Eq(t, "", String("test_env0"))
		assert.Eq(t, "val0", Getenv("TEST_ENV0"))
		assert.Eq(t, "config", Getenv("APP_NAME"))

		// will only load TEST_*
		LoadOSEnvByFilter(func(key string) (loadIt bool, cfgKey string) {
			if key == "TEST_ENV1" {
				return true, "test-env1"
			}
			return strings.HasPrefix(key, "TEST_"), ""
		})
		assert.Eq(t, "val0", String("test_env0"))
		assert.Eq(t, "val1", String("test-env1"))
		assert.Eq(t, "", String("app_name"))
	})

	ClearAll()
}

func TestLoadFromDir(t *testing.T) {
	ClearAll()
	assert.NoErr(t, LoadStrings(JSON, `{
"topKey": "a value"
}`))

	assert.NoErr(t, LoadFromDir("testdata/subdir", JSON))
	dump.P(Data())
	assert.Eq(t, "value in sub data", Get("subdata.key01"))
	assert.Eq(t, "value in task.json", Get("task.key01"))

	ClearAll()
	assert.NoErr(t, LoadFromDir("testdata/emptydir", JSON))

	// with DataKey option. see https://github.com/gookit/config/issues/173
	assert.NoErr(t, LoadFromDir("testdata/subdir", JSON, func(lo *LoadOptions) {
		lo.DataKey = "dataList"
	}))
	dump.P(Data())
	dl := Get("dataList")
	assert.NotNil(t, dl)
	assert.IsKind(t, reflect.Slice, dl)
	ClearAll()
}

func TestLoadFromDirSkipsDirectories(t *testing.T) {
	dir := t.TempDir()
	assert.NoErr(t, os.Mkdir(filepath.Join(dir, "archive.json"), 0700))
	assert.NoErr(t, os.WriteFile(filepath.Join(dir, "app.json"), []byte(`{"env":"dev"}`), 0600))

	c := New("dir")
	assert.NoErr(t, c.LoadFromDir(dir, JSON))
	assert.Eq(t, "dev", c.String("app.env"))
}

func TestReloadFiles(t *testing.T) {
	ClearAll()
	c := Default()
	// no loaded files
	assert.NoErr(t, ReloadFiles())

	var eventName string
	c.WithOptions(WithHookFunc(func(event string, c *Config) {
		eventName = event
	}))

	// load files
	err := LoadFiles("testdata/json_base.json", "testdata/json_other.json")
	assert.NoErr(t, err)
	assert.Eq(t, OnLoadData, eventName)
	assert.NotEmpty(t, c.LoadedFiles())
	assert.Eq(t, "app2", c.String("name"))

	// set value
	assert.NoErr(t, c.Set("name", "new value"))
	assert.Eq(t, OnSetValue, eventName)
	assert.Eq(t, "new value", c.String("name"))

	// reload files
	assert.NoErr(t, ReloadFiles())
	assert.Eq(t, OnReloadData, eventName)

	// value is reverted
	assert.Eq(t, "app2", c.String("name"))
	ClearAll()
}

func TestReloadFilesResetRemovedKeys(t *testing.T) {
	file := t.TempDir() + "/config.json"
	assert.NoErr(t, os.WriteFile(file, []byte(`{"name":"app","debug":true}`), 0644))

	c := New("reload-reset")
	assert.NoErr(t, c.LoadFiles(file))
	assert.True(t, c.Exists("debug"))

	assert.NoErr(t, os.WriteFile(file, []byte(`{"name":"app2"}`), 0644))
	assert.NoErr(t, c.ReloadFiles())

	assert.Eq(t, "app2", c.String("name"))
	assert.False(t, c.Exists("debug"))
}

func TestReloadFilesConcurrentClearData(t *testing.T) {
	c := New("reload-clear")
	assert.NoErr(t, c.LoadFiles("testdata/json_base.json"))

	done := make(chan error)
	go func() { done <- c.ReloadFiles() }()
	c.ClearData()
	assert.NoErr(t, <-done)

	assert.True(t, c.IsEmpty())
	assert.Empty(t, c.LoadedFiles())
}
