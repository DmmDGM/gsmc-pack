package utility

func ReverseMap[Key comparable, Value comparable](forward map[Key]Value) map[Value]Key {
	backward := make(map[Value]Key, len(forward))
	for key, value := range forward {
		backward[value] = key
	}

	return backward
}
