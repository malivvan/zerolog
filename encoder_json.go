package zerolog

// encoder_json.go file contains bindings to generate
// JSON encoded byte stream.

import (
	"github.com/malivvan/zerolog/internal/json"
)

var (
	_ Encoder = json.Encoder{}
)

func init() {
	// using closure to reflect the changes at runtime.
	json.JSONMarshalFunc = func(v interface{}) ([]byte, error) {
		return InterfaceMarshalFunc(v)
	}
}

// NewJSONEncoder returns the JSON log message encoder.
// It is the default encoder used by New and Logger.Encoder.
func NewJSONEncoder() Encoder {
	return json.Encoder{}
}
