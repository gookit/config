# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

Release notes for versions older than `v2.2.8` are on the
[GitHub releases page](https://github.com/gookit/config/releases).

## [Unreleased]

### Fixed

- `StringMap` and `Strings` converted a defined string type (`type Name string`) with `MustString`/`QuietString` instead of `parseEnvValue`, which panicked or skipped `ParseEnv` expansion. Defined string types now go through the same env parsing as `string`, while `fmt.Stringer`/`error` keep their own text. #286
- `LoadFlags` called `flag.Parse()` and ignored the errors of `c.Set`, so a bad flag value stopped parsing without an error and flags parsed before the error were still applied. It parses with `CommandLine.Parse`, returns parse errors, stops applying flags on error and returns a `Set` error. #285
- Extended duration parsing (`1day`, `1week2hours`) accepted a leading `-` but not `+`, so `+1day` stayed a string. A leading `+` followed by a digit is parsed by the extended parser now. #283
- `Ints` and `IntMap` only accepted `[]int`/`map[string]int` and the JSON float64 forms, so a slice or map of another number type (`[]int64`, `[]uint`, `map[string]uint16`) gave a conversion error. Numeric element/key types are converted with `mathutil.ToInt` now. #282
- `Config.err` was written by getters while holding the data read lock and cleared by `Error()` without a lock, so concurrent reads raced. A mutex guards the last error now. #280
- The JSON and JSON5 drivers did not keep large integers exact (the #278 fix only applied to the default JSON driver). Both now restore integers from 2^53 on with the shared `internal/jsonint` helper. #279
- JSON decoding to `map[string]any` converted every number to `float64`, so integers from 2^53 on were rounded (`9007199254740993` became `9007199254740992`). Large integers are decoded to `int64`/`uint64` when they fit now; other numbers stay `float64`. #278
- `MustString` panicked only for a missing key; an existing empty string (`""` or an env var with an empty value) was returned. It now panics on an empty value too. #277
- YAML encoding wrote large and small floats in exponent form without a point (`1e+06`), which YAML reads back as a string. Floats are written with a decimal point (or as `.nan`/`.inf`) now. #276
- `JSONDriver.MarshalIndent` did not apply to the default JSON driver, so setting it had no effect. `Encode` falls back to the deprecated `JSONMarshalIndent` when it is empty; both READMEs are updated. #274
- `LoadData` kept the nested maps and slices of the caller, so changing the config later (`Set` or
  loading more data) also changed the caller's map and every other config that loaded it. The data
  now has its nested maps and lists copied before widening/merging; `map[string]string` loads and
  `SetData` are unchanged. #273
- `LoadFromDir` passed directory entries to its callback and tried to `os.ReadFile` a subdirectory
  whose name matched the extension (`archive.json/`), failing with `is a directory` and skipping the
  other files. Directories are skipped now; read errors for matching files, including dangling
  symlinks, still propagate. #272
- `Sub` and `SubDataMap` returned an empty result for a map other than `map[string]any`
  (`map[string]string`, `map[string]int`, `map[any]any`) although other getters could read it. They
  convert the map with `maputil.ToAnyMap` now; a `map[string]any` is still returned directly and a
  non-map value still gives an empty result. #271
- `LoadFlags` cut off a flag description containing a colon (`env:set the run env: dev or prod`
  showed only ` dev or prod`), because the text before the second colon was taken for a type. A
  description with spaces and a colon is kept whole now; the `age:int:set the age` form is unchanged.
  #270
- Merging a string-keyed map with a map of another value type at the same key (`map[string]string`
  and `map[string]int`) panicked in `reflect.Value.SetMapIndex`. Maps of different string-keyed types
  are converted to `map[string]any` before their entries are merged now; maps of the same concrete
  type stay typed and `LoadData` leaves the caller's map untouched. #269
- With `ParseEnv` enabled, a value of a defined string type (`type Port string`) was expanded by
  `Decode` but not by `String` or `Int`. `getString` checks the underlying string kind before
  expansion now, like the decode hook. #268
- `Structure` and `DumpTo` read the config data without the read lock, racing with `Set`/`SetData`.
  They hold `c.lock.RLock()` while reading and decoding/encoding now, and `Structure` returns the
  `mapstructure.NewDecoder` error immediately instead of letting `InitDefaults` overwrite it
  (`ParseDefault`). #267 #266
- `Set` wrote an index on a root list (`items[1]`) as a literal key while `Get` resolved it to the
  array element, and wrote a new nested map for a key that holds the delimiter (`db.host` from
  `LoadSMap`) while `Get` read the exact key. `Set` checks the exact key first and sets an existing
  root bracket index by path now, like `GetValue`; `setByPath=false` still writes the literal key.
  #264 #265
- `ReloadFiles` read `loadedFiles` before taking `hookMu`, so it could race with `ClearData` or keep
  an old file list after the format and optional-file slices were cleared. The read and empty check
  are under `hookMu` now. #263
- Overriding a list with one from another format could fail with `cannot override two slices with
  different type` and stop the merge of the rest of the file: the INI driver returns `[]string`
  while YAML returns `[]any`, and TOML arrays of tables are `[]map[string]any`. Lists of different
  types are both converted to `[]any` before the merge now; lists of the same type are untouched and
  `LoadData` does not change the caller's map. #262
- `ClearAll()` (and `Reset()`) reset the alias map but kept the drivers, so a driver alias such as
  `yml` no longer resolved and loading failed with `not register decoder for the format: yml`. The
  aliases registered by drivers are recorded separately and restored by `ClearAll()` now; aliases
  added with `AddAlias()` are still removed, and `AddDriver()`/`DelDriver()` keep the record in step.
  #261
- `LoadOSEnvs()` skipped an environment variable with an explicit empty value (`""`), so an old
  setting stayed in place. It uses `os.LookupEnv` now: an empty override is applied like
  `LoadOSEnvByFilter` does, and an unset variable is still left untouched. #260
- `LoadFromDir()` panicked through `MustReadFile` when a matching file could not be read (for
  example a matching entry removed between enumeration and reading, or a dangling symlink). The
  filesystem error is returned from the load callback now. #259
- `AddDriver()` kept the aliases of the previous driver when a driver was registered again under
  the same name, so stale aliases pointed at the new codecs. Mappings still owned by that format
  are dropped before the new aliases are installed now. #258
- `AddDriver()` registered a nil decoder or encoder, so a decoder-only driver reported
  `HasEncoder()` true and `DumpTo` called a nil function (and the reverse). Only available codecs
  are stored now, and an obsolete entry is cleared on replacement. #257
- `GetValue()` and `Exists()` skipped path lookup for a key without a dot, so a bracket index on a
  root array (`items[1]`) was never found. Keys containing `[` use the path parser now, after the
  literal lookup and the `ParseKey` check. #256
- `DelDriver()` left the aliases of the removed driver in the alias map, so registering a new
  driver under one of them put it in `DriverNames()` while `HasDecoder`/`HasEncoder` returned false
  and `LoadStrings` could not use it. Aliases that pointed to the removed driver are dropped now.
  #253
- `Options.ParseKey` was ignored by `Get`, `Exists`, `GetValue` and `Set` unless an explicit
  argument was passed, so a config with `ParseKey=false` still traversed nested data and split
  dotted keys in `Set`. The configured default applies to reads and writes now; an explicit
  `true`/`false` argument still overrides it and the default configuration still enables paths.
  #254
- `ReloadFiles()` failed when a file loaded with `LoadExists()`/`LoadExistsByFormat()` was removed,
  so the old data stayed and changes in the other files were not loaded. The config remembers
  which loaded files are optional now: a missing optional file is skipped on reload and loaded
  again when it returns (its values are gone until then); a missing file loaded with `LoadFiles()`
  is still an error. #255
- `ReloadFiles()` failed for a file loaded with an explicit format (eg. `LoadFilesByFormat` on
  `app.conf`): only the path was remembered, so the reload took the format from the extension and
  failed with `not register decoder for the format: conf`. The config now remembers the format of
  each loaded file and uses it on reload; `ClearData()` resets it along with the file list. #249
- Loading a source into a config that has a typed map at the same key (eg. `map[string]string`)
  panicked inside `mergo` (`reflect.Value.SetMapIndex: value of type interface {} is not assignable
  to type string`). Such a map is widened to `map[string]any` before the merge now, without touching
  other typed maps or the map passed to `Set`. #250
- `Strings()` and `StringMap()` return a copy again when `ParseEnv` is enabled and the value comes from
  the cache: on a cache hit the cached slice/map was handed out directly, so changing the result
  changed later reads. #248

## [v2.2.11] - 2026-12-11

### Added

- With `ParseTime`, a duration target now accepts the standard Go duration forms
  (`1h30m`, `1.5s`, `300ms`) instead of only a number plus one unit. #243

### Fixed

- `DumpToFile()` encodes the data before it opens the target file, so a failed
  encoder no longer leaves a truncated (empty) config file behind. #239
- `LoadOSEnvByFilter()` keeps the spaces inside an env value, like `LoadOSEnv()`
  does, by splitting on the first `=` instead of trimming the value. #241
- `LoadSMap()` creates the data map when it is nil, so a string-map load after
  `SetData(nil)` no longer panics. #240
- `Options.SetTagName()` no longer panics when `Options.DecoderConfig` is nil. #246
- Decoding into a defined string type (eg. `type Level string`) no longer panics
  on the type assertion inside the value decode hook. #242
- `AddDriver()` keeps the registered format names unique, and `DelDriver()` drops
  the format from `DriverNames()`: the name list can no longer repeat an entry or
  list a format that is not loadable any more. #244

### Changed

- Dependencies: `gookit/goutil` v0.8.6 → v0.10.0, `gookit/ini/v2` v2.3.3 → v2.3.5,
  and the indirect `go-viper/mapstructure/v2` → v2.5.0, `goccy/go-yaml` → v1.19.2.

## [v2.2.10] - 2026-11-06

### Added

- `Get()` accepts an array index in a key path, eg. `parent.child[1]`. #231

### Fixed

- `StringMap()` parses env values for `map[string]string` results. #232
- Environment variables are expanded in string slices. #230
- A negative slice index in a key path returns an error instead of panicking. #221
- The int/uint readers keep the full `int64` range on 32-bit platforms, read `uint`
  with the platform width, reset an out-of-range float value like the int readers,
  and no longer return the clamped value of an out-of-range `int64`. #228
- Negative durations are parsed during struct decoding. #236
- The root map is initialized when writing after `SetData(nil)`. #237
- Data writes run under the data lock together with their hook, the lock is
  released before the set hooks run, inspection reads are locked while the data is
  replaced, and the read caches are cleared when a value is set. #225 #229 #235
- `DumpTo`/`DumpToFile` return the errors of a configuration write. #224

## [v2.2.9] - 2026-07-04

### Added

- Docs: a debounce reload example for the file watcher.

### Fixed

- `ReloadFiles()` resets the loaded data before re-reading the files, so keys that
  were removed from a file do not stay in the config.
- `Duration()` parses Go duration strings such as `300s` and `1h30m`. #218

## [v2.2.8] - 2026-05-05

### Added

- `LoadFilesByFilter()` loads config files picked by a filter function.
- `LoadOSEnvByFilter()` loads the OS environment variables picked by a filter
  function, with an optional config key for each of them.

### Fixed

- Panic and wrong results in `Exists()` and `GetValue()`. #206
- Parsing of a zero duration that carries a unit. #202

### Changed

- The minimum Go version is now 1.21.

[Unreleased]: https://github.com/gookit/config/compare/v2.2.11...HEAD
[v2.2.11]: https://github.com/gookit/config/compare/v2.2.10...v2.2.11
[v2.2.10]: https://github.com/gookit/config/compare/v2.2.9...v2.2.10
[v2.2.9]: https://github.com/gookit/config/compare/v2.2.8...v2.2.9
[v2.2.8]: https://github.com/gookit/config/compare/v2.2.7...v2.2.8
