package utility

import "strings"

func Margin(text string, margin int) string {
	return text + strings.Repeat(" ", margin-len(text))
}
