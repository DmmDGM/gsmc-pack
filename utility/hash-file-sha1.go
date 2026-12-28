package utility

import (
	"crypto/sha1"
	"encoding/hex"
	"io"
	"os"
)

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
