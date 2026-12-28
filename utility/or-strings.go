package utility

func OrStrings(strs ...string) string {
	for _, str := range strs {
		if len(str) > 0 {
			return str
		}
	}

	return ""
}
