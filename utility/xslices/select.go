package xslices

func SelectFunc[Value any](slice []Value, selector func(Value) bool) []Value {
	selected := make([]Value, 0, len(slice))
	for _, value := range slice {
		if selector(value) {
			selected = append(selected, value)
		}
	}

	return selected
}
