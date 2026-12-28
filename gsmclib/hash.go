package gsmclib

import (
	"crypto/sha1"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
)

func HashBinarySHA1(data []byte) string {
	hash := sha1.Sum(data)
	return hex.EncodeToString(hash[:])
}

func HashFileSHA1(srcpath string) (string, error) {
	file, err := os.Open(srcpath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hash := sha1.New()
	_, err = io.Copy(hash, file)
	return hex.EncodeToString(hash.Sum(nil)), err
}

func ReadDirFileSHA1s(dirpath string) map[string][]string {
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
