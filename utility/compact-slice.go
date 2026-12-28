package utility

import (
	"cmp"
	"slices"
)

func CompactSlice[T cmp.Ordered](slice []T) []T {
	slices.Sort(slice)
	return slices.Compact(slice)
}
