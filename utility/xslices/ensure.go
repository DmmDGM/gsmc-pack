package xslices

import (
	"cmp"
	"slices"
)

func Ensure[T cmp.Ordered](slice []T, fallback ...T) []T {
	slices.Sort(slice)
	if slice = slices.Compact(slice); len(slice) > 0 {
		return slice
	}

	if len(fallback) > 0 {
		return fallback
	}

	return []T{}
}
