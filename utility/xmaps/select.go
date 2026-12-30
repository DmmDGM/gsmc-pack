package xmaps

func SelectFunc[Key comparable, Value any](hashmap map[Key]Value, selector func(Value) bool) map[Key]Value {
	filtered := make(map[Key]Value, len(hashmap))
	for key, value := range hashmap {
		if selector(value) {
			filtered[key] = value
		}
	}

	return filtered
}
