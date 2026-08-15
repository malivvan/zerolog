package log

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/malivvan/zerolog"
	"github.com/malivvan/zerolog/logfile"
	"github.com/mattn/go-isatty"
)

// FileLogger is the logger writing to the file configured with the LOG_FILE
// environment variable. It is a no-op logger when no log file is configured.
var FileLogger zerolog.Logger

// init configures the global Logger and FileLogger from the environment:
//
//	NOCOLOR=false          disable all pretty print / color to the terminal (mainly for windows)
//	LOG_LEVEL=info         global log level (off = disable global log)
//	LOG_FORMAT=json        global log format (default: json)
//	LOG_FILE=some.log      log file path
//	LOG_FILE_SIZE=100      log file max size in MB
//	LOG_FILE_AGE=7         log file max age in days
//	LOG_FILE_FORMAT=JSON   log file format (JSON/CBOR)
//	LOG_FILE_BACKUP=10     log file max backups
//	LOG_FILE_COMPRESS=true enable / disable log file compression
//	LOG_FILE_LEVEL=info    log file level - falls back to LOG_LEVEL if not set
func init() {
	initFromEnv()
}

// initFromEnv configures the global Logger and FileLogger from the
// environment variables documented in init. It is called once from
// init and can be re-invoked by tests.
func initFromEnv() {
	// Carry the timestamp with nanosecond resolution so console time
	// formats like "2006-01-02 15:04:05.000" have real resolution.
	zerolog.TimeFieldFormat = time.RFC3339Nano

	noColor := getenvBool("NOCOLOR", false)

	zerolog.SetGlobalLevel(getenvLevel("LOG_LEVEL", "info"))

	// Interactive console: human readable output. Otherwise output
	// plain log messages encoded with the LOG_FORMAT encoder.
	if isTerminal(os.Stdout) {
		w := zerolog.ConsoleWriter{Out: os.Stdout, NoColor: noColor}
		Logger = zerolog.New(w).With().Timestamp().Logger()
	} else {
		Logger = zerolog.New(os.Stdout).
			Encoder(newEncoder(getenv("LOG_FORMAT", "json"))).
			With().
			Timestamp().
			Logger()
	}

	// Optional rolling log file.
	if path := getenv("LOG_FILE", ""); path != "" {
		file := &logfile.Logger{
			Filename:   path,
			MaxSize:    getenvInt("LOG_FILE_SIZE", 100),
			MaxAge:     getenvInt("LOG_FILE_AGE", 7),
			MaxBackups: getenvInt("LOG_FILE_BACKUP", 10),
			Compress:   getenvBool("LOG_FILE_COMPRESS", true),
		}
		fileLevel := getenvLevel("LOG_FILE_LEVEL", getenv("LOG_LEVEL", "info"))
		FileLogger = zerolog.New(file).
			Encoder(newEncoder(getenv("LOG_FILE_FORMAT", "json"))).
			Level(fileLevel).
			With().
			Timestamp().
			Logger()
	} else {
		FileLogger = zerolog.Nop()
	}
}

// isTerminal reports whether w is an interactive terminal.
func isTerminal(f *os.File) bool {
	return isatty.IsTerminal(f.Fd()) || isatty.IsCygwinTerminal(f.Fd())
}

// newEncoder returns the encoder matching the named format. Unknown
// formats fall back to the JSON encoder.
func newEncoder(format string) zerolog.Encoder {
	switch strings.ToLower(format) {
	case "cbor":
		return zerolog.NewCBOREncoder()
	default:
		return zerolog.NewJSONEncoder()
	}
}

func getenv(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}

func getenvBool(key string, def bool) bool {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return def
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return def
	}
	return b
}

func getenvInt(key string, def int) int {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}

func getenvLevel(key, def string) zerolog.Level {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		v = def
	}
	if strings.EqualFold(v, "off") {
		return zerolog.Disabled
	}
	if lvl, err := zerolog.ParseLevel(strings.ToLower(v)); err == nil {
		return lvl
	}
	// Invalid value: fall back to the default.
	if strings.EqualFold(def, "off") {
		return zerolog.Disabled
	}
	if lvl, err := zerolog.ParseLevel(strings.ToLower(def)); err == nil {
		return lvl
	}
	return zerolog.InfoLevel
}
