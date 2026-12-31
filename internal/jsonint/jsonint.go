// Package jsonint keeps large integers exact in the data decoded by the JSON drivers.
package jsonint

import (
	"fmt"
	"math"
	"slices"
	"strconv"
)

// maxSafeInt is the first integer from which a float64 can't hold every integer: 2^53.
const maxSafeInt = 1 << 53

// Restore replaces the large integers in v, which are rounded as float64, with their exact
// int64 or uint64 value. It does nothing when v is not a *map[string]any or has no large number.
//
// decodeNumbers must decode the same data again, with the numbers kept as text (UseNumber).
func Restore(v any, decodeNumbers func(v any) error) error {
	mp, ok := v.(*map[string]any)
	if !ok || !hasLargeNumber(*mp) {
		return nil
	}

	var exact map[string]any
	if err := decodeNumbers(&exact); err != nil {
		return err
	}

	for key, val := range exact {
		(*mp)[key] = exactInts((*mp)[key], val)
	}
	return nil
}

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

// exactInts returns val with its large integers replaced. exact is the same JSON value,
// decoded with the Number type of the JSON package.
func exactInts(val, exact any) any {
	switch tv := exact.(type) {
	case fmt.Stringer: // Number
		if f, ok := val.(float64); ok && math.Abs(f) >= maxSafeInt {
			return parseInt(tv.String(), val)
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

// parseInt returns num as an int64 or uint64, or defVal when it does not fit or is no integer.
func parseInt(num string, defVal any) any {
	if i64, err := strconv.ParseInt(num, 10, 64); err == nil {
		return i64
	}
	if u64, err := strconv.ParseUint(num, 10, 64); err == nil {
		return u64
	}
	// JSON5 also has hexadecimal integers
	if i64, err := strconv.ParseInt(num, 0, 64); err == nil {
		return i64
	}
	return defVal
}
