// Package zero provides a lightweight logging library dedicated to JSON logging.
//
// A global Logger can be use for simple logging:
//
//	import "github.com/malivvan/zero/log"
//
//	log.Info().Msg("hello world")
//	// Output: {"L":"info","T":1494567715,"M":"hello world"}
//
// NOTE: To import the global logger, import the "log" subpackage "github.com/malivvan/zero/log".
//
// Fields can be added to log messages:
//
//	log.Info().Str("foo", "bar").Msg("hello world")
//	// Output: {"L":"info","foo":"bar","T":1494567715,"M":"hello world"}
//
// Create logger instance to manage different outputs:
//
//	logger := zero.New(os.Stderr).With().Timestamp().Logger()
//	logger.Info().
//	       Str("foo", "bar").
//	       Msg("hello world")
//	// Output: {"L":"info","foo":"bar","T":1494567715,"M":"hello world"}
//
// Sub-loggers let you chain loggers with additional context:
//
//	sublogger := log.With().Str("component", "foo").Logger()
//	sublogger.Info().Msg("hello world")
//	// Output: {"L":"info","component":"foo","T":1494567715,"M":"hello world"}
//
// Level logging
//
//	zero.SetGlobalLevel(zero.InfoLevel)
//
//	log.Debug().Msg("filtered out message")
//	log.Info().Msg("routed message")
//
//	if e := log.Debug(); e.Enabled() {
//	    // Compute log output only if enabled.
//	    value := compute()
//	    e.Str("foo": value).Msg("some debug message")
//	}
//	// Output: {"L":"info","T":1494567715,"M":"routed message"}
//
// Customize automatic field names:
//
//	log.TimestampFieldName = "t"
//	log.LevelFieldName = "p"
//	log.MessageFieldName = "m"
//
//	log.Info().Msg("hello world")
//	// Output: {"t":1494567715,"p":"info","m":"hello world"}
//
// Log with no level and message:
//
//	log.Log().Str("foo","bar").Msg("")
//	// Output: {"T":1494567715,"foo":"bar"}
//
// Add contextual fields to global Logger:
//
//	log.Logger = log.With().Str("foo", "bar").Logger()
//
// Sample logs:
//
//	sampled := log.Sample(&zero.BasicSampler{N: 10})
//	sampled.Info().Msg("will be logged every 10 messages")
//
// Log with contextual hooks:
//
//	// Create the hook:
//	type SeverityHook struct{}
//
//	func (h SeverityHook) Run(e *zero.Event, level zero.Level, msg string) {
//	     if level != zero.NoLevel {
//	         e.Str("severity", level.String())
//	     }
//	}
//
//	// And use it:
//	var h SeverityHook
//	log := zero.New(os.Stdout).Hook(h)
//	log.Warn().Msg("")
//	// Output: {"L":"warn","severity":"warn"}
//
// # Caveats
//
// Field duplication:
//
// There is no fields deduplication out-of-the-box.
// Using the same key multiple times creates new key in final JSON each time.
//
//	logger := zero.New(os.Stderr).With().Timestamp().Logger()
//	logger.Info().
//	       Timestamp().
//	       Msg("dup")
//	// Output: {"L":"info","T":1494567715,"T":1494567715,"M":"dup"}
//
// In this case, many consumers will take the last value,
// but this is not guaranteed; check yours if in doubt.
//
// Concurrency safety:
//
// Be careful when calling UpdateContext. It is not concurrency safe. Use the With method to create a child logger:
//
//	func handler(w http.ResponseWriter, r *http.Request) {
//	    // Create a child logger for concurrency safety
//	    logger := log.Logger.With().Logger()
//
//	    // Add context fields, for example User-Agent from HTTP headers
//	    logger.UpdateContext(func(c zero.Context) zero.Context {
//	        ...
//	    })
//	}
package zero

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// Level defines log levels.
type Level int8

const (
	// DebugLevel defines debug log level.
	DebugLevel Level = iota
	// InfoLevel defines info log level.
	InfoLevel
	// WarnLevel defines warn log level.
	WarnLevel
	// ErrorLevel defines error log level.
	ErrorLevel
	// FatalLevel defines fatal log level.
	FatalLevel
	// PanicLevel defines panic log level.
	PanicLevel
	// NoLevel defines an absent log level.
	NoLevel
	// Disabled disables the logger.
	Disabled

	// TraceLevel defines trace log level.
	TraceLevel Level = -1
	// Values less than TraceLevel are handled as numbers.
)

func (l Level) String() string {
	switch l {
	case TraceLevel:
		return LevelTraceValue
	case DebugLevel:
		return LevelDebugValue
	case InfoLevel:
		return LevelInfoValue
	case WarnLevel:
		return LevelWarnValue
	case ErrorLevel:
		return LevelErrorValue
	case FatalLevel:
		return LevelFatalValue
	case PanicLevel:
		return LevelPanicValue
	case Disabled:
		return "disabled"
	case NoLevel:
		return ""
	}
	return strconv.Itoa(int(l))
}

// ParseLevel converts a level string into a zero Level value.
// returns an error if the input string does not match known values.
func ParseLevel(levelStr string) (Level, error) {
	switch {
	case strings.EqualFold(levelStr, LevelFieldMarshalFunc(TraceLevel)):
		return TraceLevel, nil
	case strings.EqualFold(levelStr, LevelFieldMarshalFunc(DebugLevel)):
		return DebugLevel, nil
	case strings.EqualFold(levelStr, LevelFieldMarshalFunc(InfoLevel)):
		return InfoLevel, nil
	case strings.EqualFold(levelStr, LevelFieldMarshalFunc(WarnLevel)),
		strings.EqualFold(levelStr, "warning"):
		return WarnLevel, nil
	case strings.EqualFold(levelStr, LevelFieldMarshalFunc(ErrorLevel)):
		return ErrorLevel, nil
	case strings.EqualFold(levelStr, LevelFieldMarshalFunc(FatalLevel)):
		return FatalLevel, nil
	case strings.EqualFold(levelStr, LevelFieldMarshalFunc(PanicLevel)):
		return PanicLevel, nil
	case strings.EqualFold(levelStr, LevelFieldMarshalFunc(Disabled)):
		return Disabled, nil
	case strings.EqualFold(levelStr, LevelFieldMarshalFunc(NoLevel)):
		return NoLevel, nil
	}
	i, err := strconv.Atoi(levelStr)
	if err != nil {
		return NoLevel, fmt.Errorf("Unknown Level String: '%s', defaulting to NoLevel", levelStr)
	}
	if i > 127 || i < -128 {
		return NoLevel, fmt.Errorf("Out-Of-Bounds Level: '%d', defaulting to NoLevel", i)
	}
	return Level(i), nil
}

// UnmarshalText implements encoding.TextUnmarshaler to allow for easy reading from toml/yaml/json formats
func (l *Level) UnmarshalText(text []byte) error {
	if l == nil {
		return errors.New("can't unmarshal a nil *Level")
	}
	var err error
	*l, err = ParseLevel(string(text))
	return err
}

// MarshalText implements encoding.TextMarshaler to allow for easy writing into toml/yaml/json formats
func (l Level) MarshalText() ([]byte, error) {
	return []byte(LevelFieldMarshalFunc(l)), nil
}

// A Logger represents an active logging object that generates lines
// of JSON output to an io.Writer. Each logging operation makes a single
// call to the Writer's Write method. There is no guarantee on access
// serialization to the Writer. If your Writer is not thread safe,
// you may consider a sync wrapper.
type Logger interface {
	// Output duplicates the current logger and sets w as its output.
	Output(w io.Writer) Logger
	// With creates a child logger with the field added to its context.
	With() Context
	// UpdateContext updates the internal logger's context.
	UpdateContext(update func(c Context) Context)
	// Level creates a child logger with the minimum accepted level set to level.
	Level(lvl Level) Logger
	// GetLevel returns the current Level of l.
	GetLevel() Level
	// Encoder returns a logger with the e log message encoder (JSON, CBOR, ...).
	Encoder(e Encoder) Logger
	// Sample returns a logger with the s sampler.
	Sample(s Sampler) Logger
	// Hook returns a logger with the h Hook.
	Hook(hooks ...Hook) Logger
	// Trace starts a new message with trace level.
	Trace() *Event
	// Debug starts a new message with debug level.
	Debug() *Event
	// Info starts a new message with info level.
	Info() *Event
	// Warn starts a new message with warn level.
	Warn() *Event
	// Error starts a new message with error level.
	Error() *Event
	// Err starts a new message with error level with err as a field if not nil or
	// with info level if err is nil.
	Err(err error) *Event
	// Fatal starts a new message with fatal level.
	Fatal() *Event
	// Panic starts a new message with panic level.
	Panic() *Event
	// WithLevel starts a new message with level.
	WithLevel(level Level) *Event
	// Log starts a new message with no level.
	Log() *Event
	// Print sends a log event using debug level and no extra field.
	Print(v ...interface{})
	// Printf sends a log event using debug level and no extra field.
	Printf(format string, v ...interface{})
	// Println sends a log event using debug level and no extra field.
	Println(v ...interface{})
	// Write implements the io.Writer interface.
	Write(p []byte) (n int, err error)
	// WithContext returns a copy of ctx with the receiver attached.
	WithContext(ctx context.Context) context.Context
}

// logger is the concrete Logger implementation.
type logger struct {
	w       LevelWriter
	level   Level
	sampler Sampler
	context []byte
	hooks   []Hook
	stack   bool
	ctx     context.Context
	enc     Encoder
}

// newLogger creates a root logger with given output writer. If the output writer implements
// the LevelWriter interface, the WriteLevel method will be called instead of the Write
// one.
func newLogger(w io.Writer) *logger {
	if w == nil {
		w = io.Discard
	}
	lw, ok := w.(LevelWriter)
	if !ok {
		lw = LevelWriterAdapter{w}
	}
	return &logger{w: lw, level: TraceLevel, enc: NewJSONEncoder()}
}

// New creates a root logger with given output writer. If the output writer implements
// the LevelWriter interface, the WriteLevel method will be called instead of the Write
// one.
//
// Each logging operation makes a single call to the Writer's Write method. There is no
// guarantee on access serialization to the Writer. If your Writer is not thread safe,
// you may consider using sync wrapper.
func New(w io.Writer) Logger {
	return newLogger(w)
}

// Nop returns a disabled logger for which all operation are no-op.
func Nop() Logger {
	return New(nil).Level(Disabled)
}

// Output duplicates the current logger and sets w as its output.
func (l logger) Output(w io.Writer) Logger {
	l2 := newLogger(w)
	l2.level = l.level
	l2.sampler = l.sampler
	l2.stack = l.stack
	l2.enc = l.enc
	if len(l.hooks) > 0 {
		l2.hooks = append(l2.hooks, l.hooks...)
	}
	if l.context != nil {
		l2.context = make([]byte, len(l.context), cap(l.context))
		copy(l2.context, l.context)
	}
	return l2
}

// With creates a child logger with the field added to its context.
func (l logger) With() Context {
	context := l.context
	l.context = make([]byte, 0, 500)
	if context != nil {
		l.context = append(l.context, context...)
	} else {
		// This is needed for AppendKey to not check len of input
		// thus making it inlinable
		l.context = l.enc.AppendBeginMarker(l.context)
	}
	return Context{l}
}

// UpdateContext updates the internal logger's context.
//
// Caution: This method is not concurrency safe.
// Use the With method to create a child logger before modifying the context from concurrent goroutines.
func (l *logger) UpdateContext(update func(c Context) Context) {
	if l.disabled() {
		return
	}
	if cap(l.context) == 0 {
		l.context = make([]byte, 0, 500)
	}
	if len(l.context) == 0 {
		l.context = l.enc.AppendBeginMarker(l.context)
	}
	c := update(Context{*l})
	l.context = c.l.context
}

// Level creates a child logger with the minimum accepted level set to level.
func (l logger) Level(lvl Level) Logger {
	l.level = lvl
	return &l
}

// GetLevel returns the current Level of l.
func (l logger) GetLevel() Level {
	return l.level
}

// Encoder returns a logger with the e log message encoder (JSON, CBOR, ...).
// By default, loggers use the JSON encoder; use NewCBOREncoder to produce
// binary logs or provide your own Encoder implementation for other formats.
func (l logger) Encoder(e Encoder) Logger {
	l.enc = e
	return &l
}

// Sample returns a logger with the s sampler.
func (l logger) Sample(s Sampler) Logger {
	l.sampler = s
	return &l
}

// Hook returns a logger with the h Hook.
func (l logger) Hook(hooks ...Hook) Logger {
	if len(hooks) == 0 {
		return &l
	}
	newHooks := make([]Hook, len(l.hooks), len(l.hooks)+len(hooks))
	copy(newHooks, l.hooks)
	l.hooks = append(newHooks, hooks...)
	return &l
}

// Trace starts a new message with trace level.
//
// You must call Msg on the returned event in order to send the event.
func (l *logger) Trace() *Event {
	return l.newEvent(TraceLevel, nil)
}

// Debug starts a new message with debug level.
//
// You must call Msg on the returned event in order to send the event.
func (l *logger) Debug() *Event {
	return l.newEvent(DebugLevel, nil)
}

// Info starts a new message with info level.
//
// You must call Msg on the returned event in order to send the event.
func (l *logger) Info() *Event {
	return l.newEvent(InfoLevel, nil)
}

// Warn starts a new message with warn level.
//
// You must call Msg on the returned event in order to send the event.
func (l *logger) Warn() *Event {
	return l.newEvent(WarnLevel, nil)
}

// Error starts a new message with error level.
//
// You must call Msg on the returned event in order to send the event.
func (l *logger) Error() *Event {
	return l.newEvent(ErrorLevel, nil)
}

// Err starts a new message with error level with err as a field if not nil or
// with info level if err is nil.
//
// You must call Msg on the returned event in order to send the event.
func (l *logger) Err(err error) *Event {
	if err != nil {
		return l.Error().Err(err)
	}

	return l.Info()
}

// Fatal starts a new message with fatal level. The FatalExitFunc interceptor function
// is called by the Msg method, which by default terminates the program immediately
// using os.Exit(1), any desired behavior can be implemented by setting FatalExitFunc.
//
// You must call Msg on the returned event in order to send the event.
func (l *logger) Fatal() *Event {
	return l.newEvent(FatalLevel, func(msg string) {
		if closer, ok := l.w.(io.Closer); ok {
			// Close the writer to flush any buffered message. Otherwise the message
			// could be lost if FatalExitFunc() terminates the program immediately or
			// os.Exit(1) is called if not FatalExitFunc isn't set (default).
			closer.Close()
		}
		if FatalExitFunc != nil {
			FatalExitFunc()
		} else {
			os.Exit(1) // untestable: terminates the program, cannot be covered
		}
	})
}

// Panic starts a new message with panic level. The panic() function
// is called by the Msg method, which stops the ordinary flow of a goroutine.
//
// You must call Msg on the returned event in order to send the event.
func (l *logger) Panic() *Event {
	return l.newEvent(PanicLevel, func(msg string) { panic(msg) })
}

// WithLevel starts a new message with level. Unlike Fatal and Panic
// methods, WithLevel does not terminate the program or stop the ordinary
// flow of a goroutine when used with their respective levels.
//
// You must call Msg on the returned event in order to send the event.
func (l *logger) WithLevel(level Level) *Event {
	switch level {
	case TraceLevel:
		return l.Trace()
	case DebugLevel:
		return l.Debug()
	case InfoLevel:
		return l.Info()
	case WarnLevel:
		return l.Warn()
	case ErrorLevel:
		return l.Error()
	case FatalLevel:
		return l.newEvent(FatalLevel, nil)
	case PanicLevel:
		return l.newEvent(PanicLevel, nil)
	case NoLevel:
		return l.Log()
	case Disabled:
		return nil
	default:
		return l.newEvent(level, nil)
	}
}

// Log starts a new message with no level. Setting GlobalLevel to Disabled
// will still disable events produced by this method.
//
// You must call Msg on the returned event in order to send the event.
func (l *logger) Log() *Event {
	return l.newEvent(NoLevel, nil)
}

// Print sends a log event using debug level and no extra field.
// Arguments are handled in the manner of fmt.Print.
func (l *logger) Print(v ...interface{}) {
	if e := l.Debug(); e.Enabled() {
		e.CallerSkipFrame(1).Msg(fmt.Sprint(v...))
	}
}

// Printf sends a log event using debug level and no extra field.
// Arguments are handled in the manner of fmt.Printf.
func (l *logger) Printf(format string, v ...interface{}) {
	if e := l.Debug(); e.Enabled() {
		e.CallerSkipFrame(1).Msg(fmt.Sprintf(format, v...))
	}
}

// Println sends a log event using debug level and no extra field.
// Arguments are handled in the manner of fmt.Println.
func (l *logger) Println(v ...interface{}) {
	if e := l.Debug(); e.Enabled() {
		e.CallerSkipFrame(1).Msg(fmt.Sprintln(v...))
	}
}

// Write implements the io.Writer interface. This is useful to set as a writer
// for the standard library log.
func (l logger) Write(p []byte) (n int, err error) {
	n = len(p)
	if n > 0 && p[n-1] == '\n' {
		// Trim CR added by stdlog.
		p = p[0 : n-1]
	}
	l.Log().CallerSkipFrame(1).Msg(string(p))
	return
}

func (l *logger) newEvent(level Level, done func(string)) *Event {
	enabled := l.should(level)
	if !enabled {
		if done != nil {
			done("")
		}
		return nil
	}
	e := newEvent(l.w, level, l.stack, l.ctx, l.hooks, l.enc)
	e.done = done
	if level != NoLevel && LevelFieldName != "" {
		e.Str(LevelFieldName, LevelFieldMarshalFunc(level))
	}
	if len(l.context) > 1 {
		e.buf = l.enc.AppendObjectData(e.buf, l.context)
	}
	return e
}

func (l *logger) scratchEvent() *Event {
	return newEvent(LevelWriterAdapter{io.Discard}, DebugLevel, l.stack, l.ctx, l.hooks, l.enc)
}

// disabled returns true if the logger is a disabled or nop logger.
func (l *logger) disabled() bool {
	return l.w == nil || l.level == Disabled
}

// should returns true if the log event should be logged.
func (l *logger) should(lvl Level) bool {
	if l.disabled() {
		return false
	}
	if lvl < l.level || lvl < GlobalLevel() {
		return false
	}
	if l.sampler != nil && !samplingDisabled() {
		return l.sampler.Sample(lvl)
	}
	return true
}
