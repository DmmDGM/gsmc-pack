package utility

func CountFuncMap[Key comparable, Value any](hashmap map[Key]Value, counter func(Key, Value) bool) int {
	count := 0
	for key, value := range hashmap {
		if counter(key, value) {
			count++
		}
	}

	return count
}
