package utility

import "strings"

func Indent(indent int) string {
	return strings.Repeat("    ", indent)
}
