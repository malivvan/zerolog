//go:build !js || !wasm

package zero

import (
	"errors"
	"testing"
)

func TestConsoleWriterUnavailable(t *testing.T) {
	if ConsoleAvailable() {
		t.Error("ConsoleAvailable() = true on a non-js platform")
	}
	w := NewConsoleWriter()

	if _, err := w.Write([]byte(`{"level":"info","message":"hi"}`)); !errors.Is(err, ErrConsoleUnavailable) {
		t.Errorf("Write error = %v, want ErrConsoleUnavailable", err)
	}
	if _, err := w.WriteLevel(InfoLevel, []byte(`{"level":"info"}`)); !errors.Is(err, ErrConsoleUnavailable) {
		t.Errorf("WriteLevel error = %v, want ErrConsoleUnavailable", err)
	}
	if err := w.Close(); err != nil {
		t.Errorf("Close error = %v, want nil", err)
	}
}
