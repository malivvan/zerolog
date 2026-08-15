package cbor

import (
	"bytes"
	"encoding/hex"
	"testing"
)

func TestAppendKey(t *testing.T) {
	want := make([]byte, 0)
	want = append(want, 0xbf) // start string
	want = append(want, 0x63) // length 3
	want = append(want, []byte("key")...)

	got := enc.AppendKey([]byte{}, "key")
	if !bytes.Equal(got, want) {
		t.Errorf("AppendKey(%v)\ngot:  0x%s\nwant: 0x%s",
			"key",
			hex.EncodeToString(got),
			hex.EncodeToString(want))
	}
}

func TestEncoderAppendEmbedded(t *testing.T) {
	var e Encoder
	dst := []byte{0x01}
	j := []byte(`{"b":2}`)
	if got, want := e.AppendEmbeddedJSON(dst, j), AppendEmbeddedJSON(dst, j); !bytes.Equal(got, want) {
		t.Errorf("AppendEmbeddedJSON = %x, want %x", got, want)
	}
	c := []byte{0x02, 0x03}
	if got, want := e.AppendEmbeddedCBOR(dst, c), AppendEmbeddedCBOR(dst, c); !bytes.Equal(got, want) {
		t.Errorf("AppendEmbeddedCBOR = %x, want %x", got, want)
	}
}
