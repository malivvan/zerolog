package zero

import (
	"testing"
)

func TestConsoleMethod(t *testing.T) {
	tests := []struct {
		level Level
		want  string
	}{
		{TraceLevel, "debug"},
		{DebugLevel, "debug"},
		{InfoLevel, "info"},
		{WarnLevel, "warn"},
		{ErrorLevel, "error"},
		{FatalLevel, "error"},
		{PanicLevel, "error"},
		{NoLevel, "log"},
		{Disabled, "log"},
	}
	for _, tt := range tests {
		if got := consoleMethod(tt.level); got != tt.want {
			t.Errorf("consoleMethod(%v) = %q, want %q", tt.level, got, tt.want)
		}
	}
}

func TestConsoleMethodForLine(t *testing.T) {
	tests := []struct {
		name string
		line string
		want string
	}{
		{"info", "{\"level\":\"info\",\"message\":\"hi\"}\n", "info"},
		{"error", `{"level":"error","message":"boom"}`, "error"},
		{"warn", `{"level":"warn"}`, "warn"},
		{"debug", `{"level":"debug"}`, "debug"},
		{"trace", `{"level":"trace"}`, "debug"},
		{"fatal", `{"level":"fatal"}`, "error"},
		{"panic", `{"level":"panic"}`, "error"},
		{"no level", `{"message":"hi"}`, "log"},
		{"not json", "plain text", "log"},
		{"invalid level", `{"level":"loud"}`, "log"},
		{"custom level field name", `{"severity":"error"}`, "log"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := consoleMethodForLine([]byte(tt.line)); got != tt.want {
				t.Errorf("consoleMethodForLine(%q) = %q, want %q", tt.line, got, tt.want)
			}
		})
	}
}

func TestConsoleLine(t *testing.T) {
	if got := string(consoleLine([]byte("line\n"))); got != "line" {
		t.Errorf("consoleLine = %q, want %q", got, "line")
	}
	if got := string(consoleLine([]byte("line\n\n"))); got != "line" {
		t.Errorf("consoleLine = %q, want %q", got, "line")
	}
	// Interior newlines are preserved.
	if got := string(consoleLine([]byte("a\nb\n"))); got != "a\nb" {
		t.Errorf("consoleLine = %q, want %q", got, "a\nb")
	}
}
