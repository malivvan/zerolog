package json

import (
	"bytes"
	"testing"
)

func TestAppendKey(t *testing.T) {
	want := make([]byte, 0)
	want = append(want, []byte("{\"key\":")...)

	got := enc.AppendKey([]byte("{"), "key") // test with empty object
	if !bytes.Equal(got, want) {
		t.Errorf("AppendKey(%v)\ngot:  %s\nwant: %s",
			"key",
			string(got),
			string(want))
	}

	want = make([]byte, 0)
	want = append(want, []byte("},\"key\":")...) // test with non-empty object

	got = enc.AppendKey([]byte("}"), "key")
	if !bytes.Equal(got, want) {
		t.Errorf("AppendKey(%v)\ngot:  %s\nwant: %s",
			"key",
			string(got),
			string(want))
	}
}

func TestAppendEmbeddedJSON(t *testing.T) {
	var e Encoder
	dst := e.AppendEmbeddedJSON([]byte(`{"a":1}`), []byte(`{"b":2}`))
	if got, want := string(dst), `{"a":1}{"b":2}`; got != want {
		t.Errorf("AppendEmbeddedJSON = %q, want %q", got, want)
	}
}

func TestAppendEmbeddedCBOR(t *testing.T) {
	var e Encoder
	dst := e.AppendEmbeddedCBOR([]byte(`"cbor":`), []byte{0x01, 0x02})
	if got, want := string(dst), `"cbor":"data:application/cbor;base64,AQI="`; got != want {
		t.Errorf("AppendEmbeddedCBOR = %q, want %q", got, want)
	}
}
