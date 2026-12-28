package format

import (
	"fmt"
	"strings"
)

func Hprintf(header string, indent, padding int, format string, args ...any) {
	prefix := strings.Repeat(" ", indent*4)
	postfix := strings.Repeat(" ", padding-len(header))
	fmt.Print(prefix + header + postfix)

	fmt.Printf(format, args...)
}

func Hprints[T comparable](header string, indent, padding int, slice []T, wrap int, target T) {
	Hprintf(header, indent, padding, "")

	for index, value := range slice {
		if index > 0 && index%wrap == 0 {
			Hprintf("", indent, padding, "")
		}

		fmt.Print(value)
		if value == target {
			fmt.Print("*")
		}

		if index == len(slice)-1 {
			fmt.Print("\n")
		} else if index%wrap == wrap-1 {
			fmt.Print(",\n")
		} else {
			fmt.Print(", ")
		}
	}

	if len(slice) == 0 {
		fmt.Print("\n")
	}
}
