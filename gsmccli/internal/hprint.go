package internal

import (
	"fmt"
	"slices"
)

func HprintSlice[T ~string](header string, indent, margin int, slice []T, wrap int, specials ...T) {
	Hprintf(header, indent, margin, "")

	for index, value := range slice {
		if index != 0 && index%wrap == 0 {
			Hprintf("", indent, margin, "")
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

func Hprintf(header string, indent, margin int, format string, args ...any) {
	fmt.Printf("%*s%-*s", 4*indent, "", margin, header)
	fmt.Printf(format, args...)
}
