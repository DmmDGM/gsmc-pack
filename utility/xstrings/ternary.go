package xstrings

func Ternary[T ~string](condition bool, left, right T) T {
	if condition {
		return left
	} else {
		return right
	}
}
