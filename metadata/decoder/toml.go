package decoder

import (
	"io"

	"github.com/BurntSushi/toml"
)

var TOML Decoder = func(file io.Reader, data any) error {
	_, err := toml.NewDecoder(file).Decode(data)
	return err
}
