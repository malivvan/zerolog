package zero

// encoder_cbor.go file contains bindings to generate
// binary (CBOR) encoded byte stream.

import (
	"github.com/malivvan/zero/internal/cbor"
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
//	logger := zero.New(w).Encoder(zero.NewCBOREncoder())
func NewCBOREncoder() Encoder {
	return cbor.Encoder{}
}
