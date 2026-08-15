package log

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/malivvan/zero"
)

// TestFatalAndPanicEvents verifies that the Fatal and Panic functions create
// events without terminating the program: the exit/panic only happens when
// Msg is called on the returned event.
func TestFatalAndPanicEvents(t *testing.T) {
	zero.SetGlobalLevel(zero.TraceLevel)
	defer zero.SetGlobalLevel(zero.TraceLevel)

	if e := Fatal(); e == nil || !e.Enabled() {
		t.Error("Fatal() should return an enabled event")
	}
	if e := Panic(); e == nil || !e.Enabled() {
		t.Error("Panic() should return an enabled event")
	}
}

// TestPanicMsg verifies that Panic().Msg panics with the message.
func TestPanicMsg(t *testing.T) {
	zero.SetGlobalLevel(zero.TraceLevel)
	defer zero.SetGlobalLevel(zero.TraceLevel)

	defer func() {
		if r := recover(); r != "boom" {
			t.Errorf("recover() = %v, want %q", r, "boom")
		}
	}()
	Panic().Msg("boom")
}

func TestGetenvBool(t *testing.T) {
	tests := []struct {
		env  string
		def  bool
		want bool
	}{
		{"", false, false},
		{"", true, true},
		{"true", false, true},
		{"1", false, true},
		{"false", true, false},
		{"bogus", true, true}, // invalid value falls back to default
	}
	for _, tt := range tests {
		t.Setenv("TEST_LOG_BOOL", tt.env)
		if got := getenvBool("TEST_LOG_BOOL", tt.def); got != tt.want {
			t.Errorf("getenvBool(%q, %v) = %v, want %v", tt.env, tt.def, got, tt.want)
		}
	}
}

func TestGetenvInt(t *testing.T) {
	tests := []struct {
		env  string
		def  int
		want int
	}{
		{"", 5, 5},
		{"42", 5, 42},
		{"bogus", 5, 5}, // invalid value falls back to default
	}
	for _, tt := range tests {
		t.Setenv("TEST_LOG_INT", tt.env)
		if got := getenvInt("TEST_LOG_INT", tt.def); got != tt.want {
			t.Errorf("getenvInt(%q, %v) = %v, want %v", tt.env, tt.def, got, tt.want)
		}
	}
}

func TestGetenvLevelInvalidDefault(t *testing.T) {
	t.Setenv("TEST_LOG_LEVEL", "bogus")
	if got := getenvLevel("TEST_LOG_LEVEL", "bogus"); got != zero.InfoLevel {
		t.Errorf("getenvLevel with invalid env and default = %v, want InfoLevel", got)
	}
}

// TestInitFromEnv verifies the environment driven initialization of the
// global Logger and FileLogger.
func TestInitFromEnv(t *testing.T) {
	dir := t.TempDir()

	t.Run("plain JSON output without LOG_FILE", func(t *testing.T) {
		t.Setenv("NOCOLOR", "false")
		t.Setenv("LOG_LEVEL", "info")
		t.Setenv("LOG_FORMAT", "json")
		t.Setenv("LOG_FILE", "")
		t.Setenv("LOG_FILE_LEVEL", "")
		initFromEnv()

		if Logger.GetLevel() != zero.TraceLevel {
			t.Errorf("Logger.GetLevel() = %v, want TraceLevel (level is global)", Logger.GetLevel())
		}
		if zero.GlobalLevel() != zero.InfoLevel {
			t.Errorf("GlobalLevel() = %v, want InfoLevel", zero.GlobalLevel())
		}
		if FileLogger.GetLevel() != zero.Disabled {
			t.Errorf("FileLogger without LOG_FILE should be a no-op, got level %v", FileLogger.GetLevel())
		}
	})

	t.Run("CBOR file logger", func(t *testing.T) {
		path := filepath.Join(dir, "app.log")
		t.Setenv("LOG_FILE", path)
		t.Setenv("LOG_FILE_FORMAT", "cbor")
		t.Setenv("LOG_FILE_LEVEL", "debug")
		t.Setenv("LOG_FILE_SIZE", "5")
		t.Setenv("LOG_FILE_AGE", "3")
		t.Setenv("LOG_FILE_BACKUP", "2")
		t.Setenv("LOG_FILE_COMPRESS", "false")
		initFromEnv()

		if FileLogger.GetLevel() != zero.DebugLevel {
			t.Errorf("FileLogger.GetLevel() = %v, want DebugLevel", FileLogger.GetLevel())
		}
		FileLogger.Info().Msg("hello file")
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("cannot read log file: %v", err)
		}
		if len(data) == 0 || data[0] <= 0x7F {
			t.Errorf("file content is not CBOR encoded: %q", data)
		}
	})

	t.Run("JSON file logger with LOG_FILE_LEVEL fallback", func(t *testing.T) {
		path := filepath.Join(dir, "app2.log")
		t.Setenv("LOG_FILE", path)
		t.Setenv("LOG_FILE_FORMAT", "json")
		t.Setenv("LOG_FILE_LEVEL", "") // fallback to LOG_LEVEL
		t.Setenv("LOG_LEVEL", "warn")
		initFromEnv()

		if FileLogger.GetLevel() != zero.WarnLevel {
			t.Errorf("FileLogger.GetLevel() = %v, want WarnLevel (LOG_FILE_LEVEL fallback)", FileLogger.GetLevel())
		}
		FileLogger.Info().Msg("filtered")
		FileLogger.Warn().Msg("kept")
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("cannot read log file: %v", err)
		}
		if !strings.Contains(string(data), "kept") || strings.Contains(string(data), "filtered") {
			t.Errorf("unexpected file content %q", data)
		}
		if !strings.HasPrefix(string(data), "{") {
			t.Errorf("file content is not JSON encoded: %q", data)
		}
	})

	t.Run("LOG_LEVEL=off disables the global log", func(t *testing.T) {
		t.Setenv("LOG_LEVEL", "off")
		t.Setenv("LOG_FILE", "")
		initFromEnv()

		if zero.GlobalLevel() != zero.Disabled {
			t.Errorf("GlobalLevel() = %v, want Disabled", zero.GlobalLevel())
		}
	})

	t.Run("invalid values fall back to defaults", func(t *testing.T) {
		t.Setenv("LOG_LEVEL", "bogus")
		t.Setenv("LOG_FILE", "")
		initFromEnv()

		if zero.GlobalLevel() != zero.InfoLevel {
			t.Errorf("GlobalLevel() = %v, want InfoLevel (default)", zero.GlobalLevel())
		}
	})
}

func TestGetenvLevel(t *testing.T) {
	tests := []struct {
		env  string
		def  string
		want zero.Level
	}{
		{"", "info", zero.InfoLevel},
		{"off", "info", zero.Disabled},
		{"OFF", "info", zero.Disabled},
		{"debug", "info", zero.DebugLevel},
		{"bogus", "info", zero.InfoLevel},
		{"bogus", "off", zero.Disabled},
	}
	for _, tt := range tests {
		t.Setenv("TEST_LOG_LEVEL", tt.env)
		got := getenvLevel("TEST_LOG_LEVEL", tt.def)
		if got != tt.want {
			t.Errorf("getenvLevel(%q, %q) = %v, want %v", tt.env, tt.def, got, tt.want)
		}
	}
}
