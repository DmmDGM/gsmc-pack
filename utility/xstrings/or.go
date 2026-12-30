package xstrings

func Or[T ~string](strs ...T) T {
	for _, str := range strs {
		if str != "" {
			return str
		}
	}

	return ""
}
