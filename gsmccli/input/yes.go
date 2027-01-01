package input

import (
	"fmt"
	"strings"
)

func Yes(format string, args ...any) bool {
	prompt := fmt.Sprintf("%s [y/N] ", format)
	fmt.Printf(prompt, args...)

	var confirmation string
	switch fmt.Scanln(&confirmation); strings.ToUpper(confirmation) {
	case "Y", "YES":
		return true
	default:
		return false
	}
}
