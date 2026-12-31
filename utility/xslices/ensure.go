package xslices

import (
	"cmp"
	"slices"
)

func Ensure[Value cmp.Ordered](slice []Value, fallback ...Value) []Value {
	slices.Sort(slice)
	if slice = slices.Compact(slice); len(slice) > 0 {
		return slice
	}

	if len(fallback) > 0 {
		return fallback
	}

	return []Value{}
}
