package zero

import (
	"bytes"
	"context"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/malivvan/zero/internal/cbor"
)

func TestCtx(t *testing.T) {
	log := New(io.Discard)
	ctx := log.WithContext(context.Background())
	log2 := Ctx(ctx)
	if !reflect.DeepEqual(log, *log2) {
		t.Error("Ctx did not return the expected logger")
	}

	// update
	log = log.Level(InfoLevel)
	ctx = log.WithContext(ctx)
	log2 = Ctx(ctx)
	if !reflect.DeepEqual(log, *log2) {
		t.Error("Ctx did not return the expected logger")
	}

	log2 = Ctx(context.Background())
	if log2 != disabledLogger {
		t.Error("Ctx did not return the expected logger")
	}

	DefaultContextLogger = &log
	t.Cleanup(func() { DefaultContextLogger = nil })
	log2 = Ctx(context.Background())
	if log2 != &log {
		t.Error("Ctx did not return the expected logger")
	}
}

func TestCtxDisabled(t *testing.T) {
	dl := New(io.Discard).Level(Disabled)
	ctx := dl.WithContext(context.Background())
	if ctx != context.Background() {
		t.Error("WithContext stored a disabled logger")
	}

	l := New(io.Discard).With().Str("foo", "bar").Logger()
	ctx = l.WithContext(ctx)
	if !reflect.DeepEqual(Ctx(ctx), &l) {
		t.Error("WithContext did not store logger")
	}

	l.UpdateContext(func(c Context) Context {
		return c.Str("bar", "baz")
	})
	ctx = l.WithContext(ctx)
	if !reflect.DeepEqual(Ctx(ctx), &l) {
		t.Error("WithContext did not store updated logger")
	}

	l = l.Level(DebugLevel)
	ctx = l.WithContext(ctx)
	if !reflect.DeepEqual(Ctx(ctx), &l) {
		t.Error("WithContext did not store copied logger")
	}

	ctx = dl.WithContext(ctx)
	if !reflect.DeepEqual(Ctx(ctx), &dl) {
		t.Error("WithContext did not override logger with a disabled logger")
	}
}

type logObjectMarshalerImpl struct {
	name string
	age  int
}

func (t logObjectMarshalerImpl) MarshalZerologObject(e *Event) {
	e.Str("name", strings.ToLower(t.name)).Int("age", -t.age)
}

func Test_InterfaceLogObjectMarshaler(t *testing.T) {
	var buf bytes.Buffer
	log := New(&buf)
	ctx := log.WithContext(context.Background())

	log2 := Ctx(ctx)

	withLog := log2.With().Interface("obj", &logObjectMarshalerImpl{
		name: "FOO",
		age:  29,
	}).Logger()

	withLog.Info().Msg("test")

	if got, want := cbor.DecodeIfBinaryToString(buf.Bytes()), `{"level":"info","obj":{"name":"foo","age":-29},"message":"test"}`+"\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

type myError struct{}

func (e *myError) Error() string { return "test" }

func TestContext_ErrWithStackMarshaler(t *testing.T) {
	// Save original
	original := ErrorStackMarshaler
	defer func() { ErrorStackMarshaler = original }()

	// Set a mock marshaler
	ErrorStackMarshaler = func(err error) interface{} {
		return "stack-trace"
	}

	var buf bytes.Buffer
	log := New(&buf).With().Stack().Err(errors.New("test error")).Logger()

	log.Info().Msg("test message")

	got := decodeIfBinaryToString(buf.Bytes())
	want := `{"level":"info","stack":"stack-trace","error":"test error","message":"test message"}` + "\n"
	if got != want {
		t.Errorf("Context.Err() with stack marshaler = %q, want %q", got, want)
	}
}

func TestContext_AnErrWithNilErrorMarshal(t *testing.T) {
	// Save original
	original := ErrorMarshalFunc
	defer func() { ErrorMarshalFunc = original }()

	// Set marshaler to return a nil error pointer
	ErrorMarshalFunc = func(err error) interface{} {
		return (*myError)(nil) // nil pointer of error type
	}

	var buf bytes.Buffer
	log := New(&buf).With().AnErr("test", errors.New("some error")).Logger()

	log.Info().Msg("test message")

	got := decodeIfBinaryToString(buf.Bytes())
	want := `{"level":"info","message":"test message"}` + "\n" // No "test" field because isNilValue returned true
	if got != want {
		t.Errorf("Context.AnErr() with nil error marshal = %q, want %q", got, want)
	}
}

func TestContext_ErrWithNilStackMarshaler(t *testing.T) {
	// Save original
	original := ErrorStackMarshaler
	defer func() { ErrorStackMarshaler = original }()

	// Set marshaler to return nil
	ErrorStackMarshaler = func(err error) interface{} {
		return nil
	}

	var buf bytes.Buffer
	log := New(&buf).With().Stack().Err(errors.New("test error")).Logger()

	log.Info().Msg("test message")

	got := decodeIfBinaryToString(buf.Bytes())
	want := `{"level":"info","message":"test message"}` + "\n" // No stack or error field because stack marshaler returned nil
	if got != want {
		t.Errorf("Context.Err() with nil stack marshaler = %q, want %q", got, want)
	}
}

func TestContext_ErrWithStackMarshalerObject(t *testing.T) {
	// Save original
	original := ErrorStackMarshaler
	defer func() { ErrorStackMarshaler = original }()

	// Set a mock marshaler that returns LogObjectMarshaler
	ErrorStackMarshaler = func(err error) interface{} {
		return logObjectMarshalerImpl{name: "user", age: 30}
	}

	var buf bytes.Buffer
	log := New(&buf).With().Stack().Err(errors.New("test error")).Logger()

	log.Info().Msg("test message")

	got := decodeIfBinaryToString(buf.Bytes())
	want := `{"level":"info","stack":{"name":"user","age":-30},"error":"test error","message":"test message"}` + "\n"
	if got != want {
		t.Errorf("Context.Err() with stack marshaler object = %q, want %q", got, want)
	}
}

func TestContext_ErrWithStackMarshalerError(t *testing.T) {
	// Save original
	original := ErrorStackMarshaler
	defer func() { ErrorStackMarshaler = original }()

	// Set a mock marshaler that returns an error
	ErrorStackMarshaler = func(err error) interface{} {
		return errors.New("stack error")
	}

	var buf bytes.Buffer
	log := New(&buf).With().Stack().Err(errors.New("test error")).Logger()

	log.Info().Msg("test message")

	got := decodeIfBinaryToString(buf.Bytes())
	want := `{"level":"info","stack":"stack error","error":"test error","message":"test message"}` + "\n"
	if got != want {
		t.Errorf("Context.Err() with stack marshaler error = %q, want %q", got, want)
	}
}

func TestContext_ErrWithStackMarshalerInterface(t *testing.T) {
	// Save original
	original := ErrorStackMarshaler
	defer func() { ErrorStackMarshaler = original }()

	// Set a mock marshaler that returns an int
	ErrorStackMarshaler = func(err error) interface{} {
		return 42
	}

	var buf bytes.Buffer
	log := New(&buf).With().Stack().Err(errors.New("test error")).Logger()

	log.Info().Msg("test message")

	got := decodeIfBinaryToString(buf.Bytes())
	want := `{"level":"info","stack":42,"error":"test error","message":"test message"}` + "\n"
	if got != want {
		t.Errorf("Context.Err() with stack marshaler interface = %q, want %q", got, want)
	}
}
