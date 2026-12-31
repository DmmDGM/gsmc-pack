package xslices

func Mapper[Key comparable, Value any](slice []Key, mapper map[Key]Value) []Value {
	mapped := make([]Value, 0, len(slice))
	for _, key := range slice {
		if value, ok := mapper[key]; ok {
			mapped = append(mapped, value)
		}
	}

	return mapped
}

func MapperFunc[Key any, Value any](slice []Key, mapper func(Key) (Value, bool)) []Value {
	mapped := make([]Value, 0, len(slice))
	for _, key := range slice {
		if value, ok := mapper(key); ok {
			mapped = append(mapped, value)
		}
	}

	return mapped
}
