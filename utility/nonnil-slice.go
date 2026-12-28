package utility

func NonnilSlice[T any](slice []T) []T {
	if len(slice) == 0 {
		return []T{}
	}

	return slice
}
