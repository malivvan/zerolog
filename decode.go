package zerolog

// decode.go contains helpers to decode a binary (CBOR) formatted log
// message into JSON. They are used by the console and syslog writers.
// The decoders are idempotent: JSON input is returned unchanged, so the
// same helpers work for loggers using any encoder.

import (
	"github.com/malivvan/zerolog/internal/cbor"
)

// decodeIfBinaryToString - converts a binary formatted log msg to a
// JSON formatted String Log message.
func decodeIfBinaryToString(in []byte) string {
	return cbor.DecodeIfBinaryToString(in)
}

func decodeObjectToStr(in []byte) string {
	return cbor.DecodeObjectToStr(in)
}

// decodeIfBinaryToBytes - converts a binary formatted log msg to a
// JSON formatted Bytes Log message.
func decodeIfBinaryToBytes(in []byte) []byte {
	return cbor.DecodeIfBinaryToBytes(in)
}
