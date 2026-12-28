package internal

import (
	"fmt"
	"slices"
	"strings"
)

func HprintSlice[T ~string](
	header string, indent, margin int,
	slice []T, wrap int, specials ...T,
) {
	Hprintf(header, indent, margin, "")

	for index, value := range slice {
		if index > 0 && index%wrap == 0 {
			Hprintf("", indent, margin, "")
		}

		fmt.Print(value)

		if slices.Contains(specials, value) {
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

func Hprintf(
	header string, indent, margin int,
	format string, args ...any,
) {
	fmt.Print(strings.Repeat(" ", indent*4) + header + strings.Repeat(" ", margin-len(header)))
	fmt.Printf(format, args...)
}
