package utility

func ReverseMap[Key comparable, Value comparable](hashmap map[Key]Value) map[Value]Key {
	reversed := make(map[Value]Key, len(hashmap))
	for key, value := range hashmap {
		reversed[value] = key
	}

	return reversed
}
