package json

import (
	"encoding/base64"
)

// JSONMarshalFunc is used to marshal interface to JSON encoded byte slice.
// Making it package level instead of embedded in Encoder brings
// some extra efforts at importing, but avoids value copy when the functions
// of Encoder being invoked.
// DO REMEMBER to set this variable at importing, or
// you might get a nil pointer dereference panic at runtime.
var JSONMarshalFunc func(v interface{}) ([]byte, error)

type Encoder struct{}

// AppendKey appends a new key to the output JSON.
func (e Encoder) AppendKey(dst []byte, key string) []byte {
	if dst[len(dst)-1] != '{' {
		dst = append(dst, ',')
	}
	return append(e.AppendString(dst, key), ':')
}

// AppendEmbeddedJSON appends the input JSON to the output as-is.
func (e Encoder) AppendEmbeddedJSON(dst []byte, j []byte) []byte {
	return append(dst, j...)
}

// AppendEmbeddedCBOR embeds the input CBOR in the JSON output as a
// base64 encoded data URI string.
func (e Encoder) AppendEmbeddedCBOR(dst []byte, c []byte) []byte {
	dst = append(dst, []byte("\"data:application/cbor;base64,")...)
	l := len(dst)
	enc := base64.StdEncoding
	n := enc.EncodedLen(len(c))
	for i := 0; i < n; i++ {
		dst = append(dst, '.')
	}
	enc.Encode(dst[l:], c)
	return append(dst, '"')
}
