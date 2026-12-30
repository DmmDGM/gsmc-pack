package internal

import "fmt"

func Exitf(format string, args ...any) error {
	fmt.Printf(format, args...)
	return nil
}
