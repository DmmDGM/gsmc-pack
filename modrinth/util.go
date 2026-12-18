package modrinth

import (
	"crypto/sha1"
	"encoding/hex"
	"io"
	"log"
	"os"
)

func HashFileSHA1(srcpath string) string {
	file, err := os.Open(srcpath)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	hash := sha1.New()
	if _, err := io.Copy(hash, file); err != nil {
		log.Fatal(err)
	}
	return hex.EncodeToString(hash.Sum(nil))
}
