package format

import (
	"fmt"
	"strings"
)

func Confirmf(format string, args ...any) bool {
	fmt.Printf(fmt.Sprintf("%s [y/N] ", format), args...)

	var confirmation string
	fmt.Scanln(&confirmation)
	switch strings.ToUpper(confirmation) {
	case "Y", "YES", "T", "TRUE", "1":
		return true
	default:
		return false
	}
}
