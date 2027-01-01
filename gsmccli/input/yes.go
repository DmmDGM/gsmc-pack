package input

import (
	"fmt"
	"strings"
)

func Yes(format string, args ...any) bool {
	fmt.Printf(fmt.Sprintf("%s [y/N] ", format), args...)

	var confirmation string
	switch fmt.Scanln(&confirmation); strings.ToUpper(confirmation) {
	case "Y", "YES":
		return true
	default:
		return false
	}
}
