package internal

import (
	"fmt"
	"math"
)

func XprintIndexed(title string, index, total int, xxprints ...func()) {
	Hprintf("", 0, 0, "[%*d/%d] %s\n", 1+int(math.Log10(float64(total))), index+1, total, title)

	if len(xxprints) > 0 {
		fmt.Print("\n")

		for _, xxprint := range xxprints {
			xxprint()
			fmt.Print("\n")
		}
	}
}

func XprintUnindexed(title string, xxprints ...func()) {
	Hprintf("", 0, 0, "[::] %s\n", title)

	if len(xxprints) > 0 {
		fmt.Print("\n")

		for _, xxprint := range xxprints {
			xxprint()
			fmt.Print("\n")
		}
	}
}
