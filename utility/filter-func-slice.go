package utility

func FilterFuncSlice[T comparable](slice []T, filter func(int, T) bool) []T {
	var filtered []T
	for index, value := range slice {
		if filter(index, value) {
			filtered = append(filtered, value)
		}
	}

	return filtered
}
