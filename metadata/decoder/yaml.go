package decoder

import (
	"io"

	"github.com/go-yaml/yaml"
)

var YAML Decoder = func(file io.Reader, data any) error {
	return yaml.NewDecoder(file).Decode(data)
}
