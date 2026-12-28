package utility

func EnsureSlice[T any](slice []T, fallback T) []T {
	if len(slice) == 0 {
		return []T{fallback}
	}

	return slice
}
