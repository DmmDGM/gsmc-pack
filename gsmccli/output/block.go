package output

import "fmt"

func Block(title string, outputs ...func()) {
	Line("", 0, 0, "[::] %s\n", title)

	if len(outputs) > 0 {
		fmt.Print("\n")

		for _, output := range outputs {
			output()
			fmt.Print("\n")
		}
	}
}
