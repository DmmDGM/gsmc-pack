package output

import (
	"fmt"
	"math"
)

func Index(title string, index, total int, outputs ...func()) {
	Line("", 0, 0, "[%*d/%d] %s\n", 1+int(math.Log10(float64(total))), index+1, total, title)

	if len(outputs) > 0 {
		fmt.Print("\n")

		for _, output := range outputs {
			output()
			fmt.Print("\n")
		}
	}
}
