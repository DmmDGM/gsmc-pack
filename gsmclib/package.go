package gsmclib

import (
	"crypto/sha1"
	"encoding/hex"
	"io"
	"os"
)

type Package struct {
	Environment PolyEnvironment `json:"environment"`
	Types       []Type          `json:"types"`
	Upstream    Upstream        `json:"upstream"`
}

func HashPackage(srcpath string) (string, error) {
	file, err := os.Open(srcpath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hash := sha1.New()
	_, err = io.Copy(hash, file)
	return hex.EncodeToString(hash.Sum(nil)), err
}
