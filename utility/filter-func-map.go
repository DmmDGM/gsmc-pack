package utility

func FilterFuncMap[Key comparable, Value any](unfiltered map[Key]Value, filter func(Key, Value) bool) map[Key]Value {
	filtered := make(map[Key]Value, len(unfiltered))
	for key, value := range unfiltered {
		if filter(key, value) {
			filtered[key] = value
		}
	}

	return filtered
}
