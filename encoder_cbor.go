package zerolog

// encoder_cbor.go file contains bindings to generate
// binary (CBOR) encoded byte stream.

import (
	"github.com/malivvan/zerolog/internal/cbor"
)

var (
	_ Encoder = cbor.Encoder{}
)

func init() {
	// using closure to reflect the changes at runtime.
	cbor.JSONMarshalFunc = func(v interface{}) ([]byte, error) {
		return InterfaceMarshalFunc(v)
	}
}

// NewCBOREncoder returns the CBOR (binary) log message encoder.
// Select it at runtime with Logger.Encoder, e.g.:
//
//	logger := zerolog.New(w).Encoder(zerolog.NewCBOREncoder())
func NewCBOREncoder() Encoder {
	return cbor.Encoder{}
}
