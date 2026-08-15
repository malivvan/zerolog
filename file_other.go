//go:build !linux
// +build !linux

package zero

import (
	"os"
)

func chown(_ string, _ os.FileInfo) error {
	return nil
}
