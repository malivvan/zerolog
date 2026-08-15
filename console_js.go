//go:build js && wasm

package zero

import (
	"syscall/js"
)

func consoleAvailable() bool {
	return js.Global().Get("console").Truthy()
}

func consoleWrite(method string, line []byte) error {
	console := js.Global().Get("console")
	if !console.Truthy() {
		return ErrConsoleUnavailable
	}
	fn := console.Get(method)
	// Not every wasm host implements every console method (e.g.
	// console.debug in some workers); fall back to console.log.
	if fn.Type() != js.TypeFunction {
		fn = console.Get("log")
		if fn.Type() != js.TypeFunction {
			return ErrConsoleUnavailable
		}
	}
	fn.Invoke(string(line))
	return nil
}
