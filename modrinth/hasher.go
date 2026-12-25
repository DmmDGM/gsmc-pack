package modrinth

import (
	"crypto/sha1"
	"encoding/hex"
	"io"
	"os"
)

func SHA1HashBinary(data []byte) string {
	hash := sha1.Sum(data)
	return hex.EncodeToString(hash[:])
}

func SHA1HashFile(srcpath string) (string, error) {
	file, err := os.Open(srcpath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hash := sha1.New()
	_, err = io.Copy(hash, file)
	return hex.EncodeToString(hash.Sum(nil)), err
}
