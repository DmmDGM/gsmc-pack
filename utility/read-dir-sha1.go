package utility

import (
	"os"
	"path/filepath"
)

func ReadDirSHA1(dirpath string) map[string][]string {
	entries, err := os.ReadDir(dirpath)
	if err != nil {
		return nil
	}

	directory := map[string][]string{}
	for _, entry := range entries {
		entrypath := filepath.Join(dirpath, entry.Name())
		hash, err := HashFileSHA1(entrypath)
		if err != nil {
			continue
		}

		if entrypaths, ok := directory[hash]; ok {
			directory[hash] = append(entrypaths, entrypath)
		} else {
			directory[hash] = []string{entrypath}
		}
	}

	return directory
}
