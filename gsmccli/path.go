package gsmccli

import "path/filepath"

func JoinPackfileSrcpath(dirpath string, filename string) string {
	if filepath.IsAbs(filename) {
		return filename
	} else {
		return filepath.Join(dirpath, filename)
	}
}
