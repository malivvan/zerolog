//go:build linux
// +build linux

// This file provides a zero writer so that logs printed
// using zero library can be sent to a journalD.
//
// Zerolog's Top level key/Value Pairs are translated to
// journald's args - all Values are sent to journald as strings.
// And all key strings are converted to uppercase and sanitized
// by replacing any characters not in [A-Z0-9_] with '_' before
// sending to journald (as required by journald).
//
// In addition, entire log message (all Key Value Pairs), is also
// sent to journald under the key "JSON".

package zero

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/coreos/go-systemd/v22/journal"
)

const defaultJournalDPrio = journal.PriNotice

// SendFunc is the function used to send logs to journald.
// It can be replaced in tests for mocking. If nil, journal.Send is used directly.
// This variable should only be modified in tests and must not be changed while the
// writer is in use. Tests that modify this variable should not use t.Parallel().
var SendFunc func(string, journal.Priority, map[string]string) error

// NewJournalDWriter returns a zero log destination
// to be used as parameter to New() calls. Writing logs
// to this writer will send the log messages to journalD
// running in this system.
func NewJournalDWriter() io.Writer {
	return journalWriter{}
}

type journalWriter struct {
}

// levelToJPrio converts zero Level string into
// journalD's priority values. JournalD has more
// priorities than zero.
func levelToJPrio(zLevel string) journal.Priority {
	lvl, _ := ParseLevel(zLevel)

	switch lvl {
	case TraceLevel:
		return journal.PriDebug
	case DebugLevel:
		return journal.PriDebug
	case InfoLevel:
		return journal.PriInfo
	case WarnLevel:
		return journal.PriWarning
	case ErrorLevel:
		return journal.PriErr
	case FatalLevel:
		return journal.PriCrit
	case PanicLevel:
		return journal.PriEmerg
	case NoLevel:
		return journal.PriNotice
	}
	return defaultJournalDPrio
}

// sanitizeKey converts a key to uppercase and replaces invalid characters with '_'
// JournalD requires keys start with A-Z and contain only  A-Z, 0-9, or _
func sanitizeKey(key string) string {
	sanitized := strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' {
			return r - 'a' + 'A'
		} else if (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' {
			return r
		} else {
			return '_'
		}
	}, key)
	if len(sanitized) == 0 || sanitized[0] >= '0' && sanitized[0] <= '9' || sanitized[0] == '_' {
		sanitized = "X" + sanitized
	}
	return sanitized
}

func (w journalWriter) Write(p []byte) (n int, err error) {
	var event map[string]interface{}
	origPLen := len(p)
	p = decodeIfBinaryToBytes(p)
	d := json.NewDecoder(bytes.NewReader(p))
	d.UseNumber()
	err = d.Decode(&event)
	jPrio := defaultJournalDPrio
	args := make(map[string]string)
	if err != nil {
		return
	}
	if l, ok := event[LevelFieldName].(string); ok {
		jPrio = levelToJPrio(l)
	}

	msg := ""
	for key, value := range event {
		jKey := sanitizeKey(key)
		switch key {
		case LevelFieldName, TimestampFieldName:
			continue
		case MessageFieldName:
			msg, _ = value.(string)
			continue
		}

		switch v := value.(type) {
		case string:
			args[jKey] = v
		case json.Number:
			args[jKey] = fmt.Sprint(value)
		default:
			b, err := InterfaceMarshalFunc(value)
			if err != nil {
				args[jKey] = fmt.Sprintf("[error: %v]", err)
			} else {
				args[jKey] = string(b)
			}
		}
	}
	args["JSON"] = string(p)
	if SendFunc != nil {
		err = SendFunc(msg, jPrio, args)
	} else {
		err = journal.Send(msg, jPrio, args)
	}

	if err == nil {
		n = origPLen
	}

	return
}
