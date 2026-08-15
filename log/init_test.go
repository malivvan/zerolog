package log

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/malivvan/zerolog"
)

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

		if Logger.GetLevel() != zerolog.TraceLevel {
			t.Errorf("Logger.GetLevel() = %v, want TraceLevel (level is global)", Logger.GetLevel())
		}
		if zerolog.GlobalLevel() != zerolog.InfoLevel {
			t.Errorf("GlobalLevel() = %v, want InfoLevel", zerolog.GlobalLevel())
		}
		if FileLogger.GetLevel() != zerolog.Disabled {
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

		if FileLogger.GetLevel() != zerolog.DebugLevel {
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

		if FileLogger.GetLevel() != zerolog.WarnLevel {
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

		if zerolog.GlobalLevel() != zerolog.Disabled {
			t.Errorf("GlobalLevel() = %v, want Disabled", zerolog.GlobalLevel())
		}
	})

	t.Run("invalid values fall back to defaults", func(t *testing.T) {
		t.Setenv("LOG_LEVEL", "bogus")
		t.Setenv("LOG_FILE", "")
		initFromEnv()

		if zerolog.GlobalLevel() != zerolog.InfoLevel {
			t.Errorf("GlobalLevel() = %v, want InfoLevel (default)", zerolog.GlobalLevel())
		}
	})
}

func TestGetenvLevel(t *testing.T) {
	tests := []struct {
		env  string
		def  string
		want zerolog.Level
	}{
		{"", "info", zerolog.InfoLevel},
		{"off", "info", zerolog.Disabled},
		{"OFF", "info", zerolog.Disabled},
		{"debug", "info", zerolog.DebugLevel},
		{"bogus", "info", zerolog.InfoLevel},
		{"bogus", "off", zerolog.Disabled},
	}
	for _, tt := range tests {
		t.Setenv("TEST_LOG_LEVEL", tt.env)
		got := getenvLevel("TEST_LOG_LEVEL", tt.def)
		if got != tt.want {
			t.Errorf("getenvLevel(%q, %q) = %v, want %v", tt.env, tt.def, got, tt.want)
		}
	}
}
