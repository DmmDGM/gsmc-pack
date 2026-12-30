package xslices

func Mapper[Key comparable, Value any](slice []Key, mapper map[Key]Value) []Value {
	var mapped []Value
	for _, key := range slice {
		if value, ok := mapper[key]; ok {
			mapped = append(mapped, value)
		}
	}

	return mapped
}

func MapperFunc[Key any, Value any](slice []Key, mapper func(Key) (Value, bool)) []Value {
	var mapped []Value
	for _, key := range slice {
		if value, ok := mapper(key); ok {
			mapped = append(mapped, value)
		}
	}

	return mapped
}
