package xslices

func SelectFunc[T comparable](slice []T, selector func(T) bool) []T {
	var selected []T
	for _, value := range slice {
		if selector(value) {
			selected = append(selected, value)
		}
	}

	return selected
}
