package utility

func MapperSlice[Key comparable, Value comparable](slice []Key, mapper map[Key]Value) []Value {
	var mapped []Value

	for _, key := range slice {
		if value, ok := mapper[key]; ok {
			mapped = append(mapped, value)
		}
	}

	return mapped
}
