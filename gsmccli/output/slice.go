package output

import (
	"fmt"
	"slices"
)

func Slice[T ~string](header string, indent, margin int, slice []T, wrap int, specials ...T) {
	Line(header, indent, margin, "")

	for index, value := range slice {
		if index != 0 && index%wrap == 0 {
			Line("", indent, margin, "")
		}

		fmt.Print(value)

		if slices.Contains(specials, value) {
			fmt.Print("*")
		}

		if index != len(slice)-1 {
			fmt.Print(", ")

			if index%wrap == wrap-1 {
				fmt.Print("\n")
			}
		}
	}

	fmt.Print("\n")
}
