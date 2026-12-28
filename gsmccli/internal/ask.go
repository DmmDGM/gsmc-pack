package internal

import (
	"fmt"
	"strings"
)

func AskfYes(format string, args ...any) bool {
	fmt.Printf(fmt.Sprintf("%s [y/N] ", format), args...)

	var confirmation string
	switch fmt.Scanln(&confirmation); strings.ToUpper(confirmation) {
	case "Y", "YES":
		return true
	default:
		return false
	}
}
