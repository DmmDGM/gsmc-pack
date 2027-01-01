package output

import (
	"fmt"
)

func Line(header string, indent, margin int, format string, args ...any) {
	fmt.Printf("%*s%-*s", 4*indent, "", margin, header)
	fmt.Printf(format, args...)
}
