package gsmclib

import (
	"crypto/sha1"
	"encoding/hex"
	"io"
	"os"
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
