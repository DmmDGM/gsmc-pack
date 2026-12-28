package utility

func EnsureSlice[T any](slice []T, fallback ...T) []T {
	if len(slice) > 0 {
		return slice
	}

	if len(fallback) > 0 {
		return fallback
	}

	return []T{}
}
