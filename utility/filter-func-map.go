package utility

func FilterFuncMap[Key comparable, Value any](hashmap map[Key]Value, filter func(Key, Value) bool) map[Key]Value {
	filtered := make(map[Key]Value, len(hashmap))
	for key, value := range hashmap {
		if filter(key, value) {
			filtered[key] = value
		}
	}

	return filtered
}
