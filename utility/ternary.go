package utility

func Ternary[T any](condition bool, left T, right T) T {
	if condition {
		return left
	} else {
		return right
	}
}
