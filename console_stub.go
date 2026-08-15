//go:build !js || !wasm

package zero

func consoleAvailable() bool {
	return false
}

func consoleWrite(method string, line []byte) error {
	return ErrConsoleUnavailable
}
