// Package log provides a global logger for zero.
package log

import (
	"context"
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"

	"github.com/malivvan/zero"
	"github.com/mattn/go-isatty"
)

// Logger is the global logger.
var Logger = zero.New(os.Stderr).With().Timestamp().Logger()

// Output duplicates the global logger and sets w as its output.
func Output(w io.Writer) zero.Logger {
	return Logger.Output(w)
}

// With creates a child logger with the field added to its context.
func With() zero.Context {
	return Logger.With()
}

// Level creates a child logger with the minimum accepted level set to level.
func Level(level zero.Level) zero.Logger {
	return Logger.Level(level)
}

// Sample returns a logger with the s sampler.
func Sample(s zero.Sampler) zero.Logger {
	return Logger.Sample(s)
}

// Hook returns a logger with the h Hook.
func Hook(h zero.Hook) zero.Logger {
	return Logger.Hook(h)
}

// Err starts a new message with error level with err as a field if not nil or
// with info level if err is nil.
//
// You must call Msg on the returned event in order to send the event.
func Err(err error) *zero.Event {
	return Logger.Err(err)
}

// Trace starts a new message with trace level.
//
// You must call Msg on the returned event in order to send the event.
func Trace() *zero.Event {
	return Logger.Trace()
}

// Debug starts a new message with debug level.
//
// You must call Msg on the returned event in order to send the event.
func Debug() *zero.Event {
	return Logger.Debug()
}

// Info starts a new message with info level.
//
// You must call Msg on the returned event in order to send the event.
func Info() *zero.Event {
	return Logger.Info()
}

// Warn starts a new message with warn level.
//
// You must call Msg on the returned event in order to send the event.
func Warn() *zero.Event {
	return Logger.Warn()
}

// Error starts a new message with error level.
//
// You must call Msg on the returned event in order to send the event.
func Error() *zero.Event {
	return Logger.Error()
}

// Fatal starts a new message with fatal level. The os.Exit(1) function
// is called by the Msg method.
//
// You must call Msg on the returned event in order to send the event.
func Fatal() *zero.Event {
	return Logger.Fatal()
}

// Panic starts a new message with panic level. The message is also sent
// to the panic function.
//
// You must call Msg on the returned event in order to send the event.
func Panic() *zero.Event {
	return Logger.Panic()
}

// WithLevel starts a new message with level.
//
// You must call Msg on the returned event in order to send the event.
func WithLevel(level zero.Level) *zero.Event {
	return Logger.WithLevel(level)
}

// Log starts a new message with no level. Setting zero.GlobalLevel to
// zero.Disabled will still disable events produced by this method.
//
// You must call Msg on the returned event in order to send the event.
func Log() *zero.Event {
	return Logger.Log()
}

// Print sends a log event using debug level and no extra field.
// Arguments are handled in the manner of fmt.Print.
func Print(v ...interface{}) {
	Logger.Debug().CallerSkipFrame(1).Msg(fmt.Sprint(v...))
}

// Printf sends a log event using debug level and no extra field.
// Arguments are handled in the manner of fmt.Printf.
func Printf(format string, v ...interface{}) {
	Logger.Debug().CallerSkipFrame(1).Msgf(format, v...)
}

// Ctx returns the Logger associated with the ctx. If no logger
// is associated, a disabled logger is returned.
func Ctx(ctx context.Context) *zero.Logger {
	return zero.Ctx(ctx)
}

// FileLogger is the logger writing to the file configured with the LOG_FILE
// environment variable. It is a no-op logger when no log file is configured.
var FileLogger zero.Logger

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
	// Carry the timestamp as a millisecond-precision unix integer so terminal
	// time formats like "2006-01-02 15:04:05.000" have real resolution while
	// JSON output stays compact.
	zero.TimeFieldFormat = zero.TimeFormatUnixMs

	noColor := getenvBool("NOCOLOR", false)

	zero.SetGlobalLevel(getenvLevel("LOG_LEVEL", "info"))

	// js/wasm has no stdout/stderr: log through the JavaScript console
	// exclusively (writes return ErrConsoleUnavailable if the console
	// global is missing, surfaced via zero.ErrorHandler). Interactive
	// terminals get a human readable renderer, otherwise output plain log
	// messages encoded with the LOG_FORMAT encoder.
	if runtime.GOOS == "js" {
		w := zero.NewConsoleWriter()
		Logger = zero.New(w).With().Timestamp().Logger()
	} else if isTerminal(os.Stdout) {
		w := zero.TerminalWriter{Out: os.Stdout, NoColor: noColor}
		Logger = zero.New(w).With().Timestamp().Logger()
	} else {
		Logger = zero.New(os.Stdout).
			Encoder(newEncoder(getenv("LOG_FORMAT", "json"))).
			With().
			Timestamp().
			Logger()
	}

	// Optional rolling log file.
	if path := getenv("LOG_FILE", ""); path != "" {
		file := &zero.FileWriter{
			Filename:   path,
			MaxSize:    getenvInt("LOG_FILE_SIZE", 100),
			MaxAge:     getenvInt("LOG_FILE_AGE", 7),
			MaxBackups: getenvInt("LOG_FILE_BACKUP", 10),
			Compress:   getenvBool("LOG_FILE_COMPRESS", true),
		}
		fileLevel := getenvLevel("LOG_FILE_LEVEL", getenv("LOG_LEVEL", "info"))
		FileLogger = zero.New(file).
			Encoder(newEncoder(getenv("LOG_FILE_FORMAT", "json"))).
			Level(fileLevel).
			With().
			Timestamp().
			Logger()
	} else {
		FileLogger = zero.Nop()
	}
}

// isTerminal reports whether w is an interactive terminal.
func isTerminal(f *os.File) bool {
	return isatty.IsTerminal(f.Fd()) || isatty.IsCygwinTerminal(f.Fd())
}

// newEncoder returns the encoder matching the named format. Unknown
// formats fall back to the JSON encoder.
func newEncoder(format string) zero.Encoder {
	switch strings.ToLower(format) {
	case "cbor":
		return zero.NewCBOREncoder()
	default:
		return zero.NewJSONEncoder()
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

func getenvLevel(key, def string) zero.Level {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		v = def
	}
	if strings.EqualFold(v, "off") {
		return zero.Disabled
	}
	if lvl, err := zero.ParseLevel(strings.ToLower(v)); err == nil {
		return lvl
	}
	// Invalid value: fall back to the default.
	if strings.EqualFold(def, "off") {
		return zero.Disabled
	}
	if lvl, err := zero.ParseLevel(strings.ToLower(def)); err == nil {
		return lvl
	}
	return zero.InfoLevel
}
