package utility

import (
	"path/filepath"
	"slices"
)

func JoinFilepaths(paths ...string) string {
	var joined string
	for _, path := range slices.Backward(paths) {
		if joined = filepath.Join(path, joined); filepath.IsAbs(joined) {
			return joined
		}
	}

	return joined
}
