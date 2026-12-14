package gsmcp

import (
	"crypto/sha1"
	"encoding/hex"
	"os"
)

func ScanArchives() []string {
	return []string{}
}

func FingerprintArchive(arvpath string) int {
	panic("gsmc pack: not implemented")
}

func HashArchive(arvpath string) string {
	data, err := os.ReadFile(arvpath)
	if err != nil {
		panic(err)
	}

	hash := sha1.Sum(data)
	return hex.EncodeToString(hash[:])
}
