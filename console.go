package zero

import (
	"encoding/json"
	"errors"
)

// ErrConsoleUnavailable is returned by ConsoleWriter on platforms
// without a JavaScript console (i.e. not js/wasm) or when the console
// global is missing.
var ErrConsoleUnavailable = errors.New("zero: JavaScript console unavailable")

// ConsoleWriter writes log events to the JavaScript console using
// console.debug, console.info, console.warn and console.error according
// to the event level. It is meant for js/wasm environments
// (GOOS=js GOARCH=wasm), where stdout/stderr are not available: the
// output goes exclusively through the console API.
//
// The writer implements both io.Writer and LevelWriter: when used with
// New, each event is routed to the console method matching its level.
// When used as a plain io.Writer, the level is extracted from the JSON
// (or CBOR) payload; lines that cannot be parsed are logged with
// console.log.
//
// On non-js platforms every write returns ErrConsoleUnavailable.
type ConsoleWriter struct{}

// NewConsoleWriter creates a writer that emits log events to the
// JavaScript console.
func NewConsoleWriter() *ConsoleWriter {
	return &ConsoleWriter{}
}

// ConsoleAvailable reports whether the JavaScript console API can be
// used (true only on js/wasm when a console global exists).
func ConsoleAvailable() bool {
	return consoleAvailable()
}

// Write implements io.Writer.
func (w ConsoleWriter) Write(p []byte) (int, error) {
	n := len(p)
	p = decodeIfBinaryToBytes(p)
	if err := consoleWrite(consoleMethodForLine(p), consoleLine(p)); err != nil {
		return 0, err
	}
	return n, nil
}

// WriteLevel implements LevelWriter.
func (w ConsoleWriter) WriteLevel(l Level, p []byte) (int, error) {
	n := len(p)
	p = decodeIfBinaryToBytes(p)
	if err := consoleWrite(consoleMethod(l), consoleLine(p)); err != nil {
		return 0, err
	}
	return n, nil
}

// Close implements io.Closer. There is nothing to close on the console.
func (w ConsoleWriter) Close() error {
	return nil
}

// consoleMethod returns the JavaScript console method used for the
// given level.
func consoleMethod(l Level) string {
	switch l {
	case TraceLevel, DebugLevel:
		return "debug"
	case InfoLevel:
		return "info"
	case WarnLevel:
		return "warn"
	case ErrorLevel, FatalLevel, PanicLevel:
		return "error"
	default: // NoLevel, Disabled
		return "log"
	}
}

// consoleMethodForLine extracts the level from an encoded log line and
// returns the console method to use. Unparseable lines and lines without
// a level use console.log.
func consoleMethodForLine(p []byte) string {
	var evt map[string]interface{}
	if err := json.Unmarshal(p, &evt); err != nil {
		return "log"
	}
	lvlStr, ok := evt[LevelFieldName].(string)
	if !ok {
		return "log"
	}
	lvl, err := ParseLevel(lvlStr)
	if err != nil {
		return "log"
	}
	return consoleMethod(lvl)
}

// consoleLine strips the trailing newlines added by the encoders so the
// console method does not print an extra blank line.
func consoleLine(p []byte) []byte {
	n := len(p)
	for n > 0 && p[n-1] == '\n' {
		n--
	}
	return p[:n]
}
