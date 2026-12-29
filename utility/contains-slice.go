package utility

import "slices"

func ContainsSlice[T comparable](slice []T, values ...T) bool {
	for _, value := range values {
		if slices.Contains(slice, value) {
			return true
		}
	}

	return false
}
