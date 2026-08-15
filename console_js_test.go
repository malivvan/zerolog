//go:build js && wasm

package zero

import (
	"bytes"
	"strings"
	"syscall/js"
	"testing"
)

// installMockConsole replaces the console methods with recorders and
// restores the originals on test cleanup.
func installMockConsole(t *testing.T) *[]string {
	t.Helper()
	console := js.Global().Get("console")
	if !console.Truthy() {
		t.Fatal("console global not available")
	}
	var calls []string
	methods := []string{"debug", "log", "info", "warn", "error"}
	originals := make(map[string]js.Value, len(methods))
	recorders := make(map[string]js.Func, len(methods))
	for _, m := range methods {
		originals[m] = console.Get(m)
		m := m
		recorders[m] = js.FuncOf(func(this js.Value, args []js.Value) interface{} {
			parts := make([]string, 0, len(args))
			for _, a := range args {
				parts = append(parts, a.String())
			}
			calls = append(calls, m+":"+strings.Join(parts, " "))
			return nil
		})
		console.Set(m, recorders[m])
	}
	t.Cleanup(func() {
		for m, f := range recorders {
			f.Release()
			console.Set(m, originals[m])
		}
	})
	return &calls
}

func TestConsoleWriter(t *testing.T) {
	calls := installMockConsole(t)
	if !ConsoleAvailable() {
		t.Fatal("ConsoleAvailable() = false on js/wasm")
	}
	w := NewConsoleWriter()

	// LevelWriter path: the event level selects the console method.
	if _, err := w.WriteLevel(InfoLevel, []byte(`{"level":"info","message":"hi"}`+"\n")); err != nil {
		t.Fatal(err)
	}
	if _, err := w.WriteLevel(WarnLevel, []byte(`{"level":"warn"}`)); err != nil {
		t.Fatal(err)
	}
	if _, err := w.WriteLevel(ErrorLevel, []byte(`{"level":"error"}`)); err != nil {
		t.Fatal(err)
	}
	if _, err := w.WriteLevel(TraceLevel, []byte(`{"level":"trace"}`)); err != nil {
		t.Fatal(err)
	}
	if _, err := w.WriteLevel(NoLevel, []byte(`{"message":"plain"}`)); err != nil {
		t.Fatal(err)
	}

	// io.Writer path: the level is extracted from the payload.
	if _, err := w.Write([]byte(`{"level":"info","message":"via write"}` + "\n")); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte("not json")); err != nil {
		t.Fatal(err)
	}

	// CBOR-encoded payloads are decoded before being logged.
	var buf bytes.Buffer
	cborLogger := New(&buf).Encoder(NewCBOREncoder())
	cborLogger.Info().Msg("cbor msg")
	if _, err := w.Write(buf.Bytes()); err != nil {
		t.Fatal(err)
	}

	if err := w.Close(); err != nil {
		t.Errorf("Close error = %v, want nil", err)
	}

	want := []string{
		`info:{"level":"info","message":"hi"}`,
		`warn:{"level":"warn"}`,
		`error:{"level":"error"}`,
		`debug:{"level":"trace"}`,
		`log:{"message":"plain"}`,
		`info:{"level":"info","message":"via write"}`,
		`log:not json`,
		// The CBOR-encoded event is decoded to JSON and routed by level.
		`info:{"level":"info","message":"cbor msg"}`,
	}
	if len(*calls) != len(want) {
		t.Fatalf("calls = %v, want %v", *calls, want)
	}
	for i := range want {
		if (*calls)[i] != want[i] {
			t.Errorf("call %d = %q, want %q", i, (*calls)[i], want[i])
		}
	}
}

func TestConsoleWriterNoConsole(t *testing.T) {
	console := js.Global().Get("console")
	if !console.Truthy() {
		t.Skip("console global not available")
	}
	// Temporarily hide the console to exercise the unavailable path.
	js.Global().Set("console", js.Undefined())
	defer js.Global().Set("console", console)

	if ConsoleAvailable() {
		t.Error("ConsoleAvailable() = true without a console global")
	}
	w := NewConsoleWriter()
	if _, err := w.Write([]byte(`{"level":"info"}`)); err != ErrConsoleUnavailable {
		t.Errorf("Write error = %v, want ErrConsoleUnavailable", err)
	}
}
