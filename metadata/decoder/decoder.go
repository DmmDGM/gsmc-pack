package decoder

import (
	"archive/zip"
	"io"
)

type Decoder func(io.Reader, any) error

func (decoder Decoder) Decode(srcpath string, subpath string, data any) error {
	archive, err := zip.OpenReader(srcpath)
	if err != nil {
		return err
	}
	defer archive.Close()

	file, err := archive.Open(subpath)
	if err != nil {
		return err
	}
	defer file.Close()

	return decoder(file, data)
}
