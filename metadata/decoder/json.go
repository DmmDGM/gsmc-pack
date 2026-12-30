package decoder

import (
	"encoding/json"
	"io"
)

var JSON Decoder = func(file io.Reader, data any) error {
	return json.NewDecoder(file).Decode(data)
}
