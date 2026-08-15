package zero

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

type fixtureObj struct {
	Pub  string
	Tag  string `json:"tag"`
	priv int
}

func (o fixtureObj) MarshalZeroObject(e *Event) {
	e.Str("Pub", o.Pub).
		Str("Tag", o.Tag).
		Int("priv", o.priv)
}

type fieldFixtures struct {
	Bools      []bool
	Bytes      []byte
	Ctx        context.Context
	Durations  []time.Duration
	Errs       []error
	Floats32   []float32
	Floats64   []float64
	Interfaces []struct {
		Pub  string
		Tag  string `json:"tag"`
		priv int
	}
	Ints      []int
	Ints8     []int8
	Ints16    []int16
	Ints32    []int32
	Ints64    []int64
	Uints     []uint
	Uints8    []uint8
	Uints16   []uint16
	Uints32   []uint32
	Uints64   []uint64
	IPAddrs   []net.IP
	IPPfxs    []net.IPNet
	MACAddr   net.HardwareAddr
	Objects   []LogObjectMarshaler
	RawCBOR   []byte
	RawJSONs  [][]byte
	Stringers []fmt.Stringer
	Strings   []string
	Times     []time.Time
	Type      reflect.Type
}

func makeFieldFixtures() *fieldFixtures {
	bools := []bool{true, false, true, false, true, false, true, false, true, false}
	bytes := []byte(`abcdef`)
	ints := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	ints8 := []int8{-8, 8}
	ints16 := []int16{-16, 16}
	ints32 := []int32{-32, 32}
	ints64 := []int64{-64, 64}
	uints := []uint{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	uints8 := []uint8{8, uint8(^uint8(0))}
	uints16 := []uint16{16, uint16(^uint16(0))}
	uints32 := []uint32{32, uint32(^uint32(0))}
	uints64 := []uint64{64, uint64(^uint64(0))}
	floats32 := []float32{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	floats64 := []float64{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	strings := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j"}
	durations := []time.Duration{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	times := []time.Time{
		time.Unix(0, 0),
		time.Unix(1, 0),
		time.Unix(2, 0),
		time.Unix(3, 0),
		time.Unix(4, 0),
		time.Unix(5, 0),
		time.Unix(6, 0),
		time.Unix(7, 0),
		time.Unix(8, 0),
		time.Unix(9, 0),
	}
	interfaces := []struct {
		Pub  string
		Tag  string `json:"tag"`
		priv int
	}{
		{"A", "j", -5},
		{"B", "i", -4},
		{"C", "h", -3},
		{"D", "g", -2},
		{"E", "f", -1},
		{"F", "e", 0},
		{"G", "d", 1},
		{"H", "c", 2},
		{"I", "b", 3},
		{"J", "a", 4},
	}
	objects := []LogObjectMarshaler{
		fixtureObj{"a", "z", 1},
		fixtureObj{"b", "y", 2},
		fixtureObj{"c", "x", 3},
		fixtureObj{"d", "w", 4},
		fixtureObj{"e", "v", 5},
		fixtureObj{"f", "u", 6},
		fixtureObj{"g", "t", 7},
		fixtureObj{"h", "s", 8},
		fixtureObj{"i", "r", 9},
		fixtureObj{"j", "q", 10},
	}
	ipAddrV4 := net.IP{192, 168, 0, 1}
	ipAddrV6 := net.IP{0x20, 0x01, 0x0d, 0xb8, 0x85, 0xa3, 0x00, 0x00, 0x00, 0x00, 0x8a, 0x2e, 0x03, 0x70, 0x73, 0x34}
	ipAddrs := []net.IP{ipAddrV4, ipAddrV6, ipAddrV4, ipAddrV6, ipAddrV4, ipAddrV6, ipAddrV4, ipAddrV6, ipAddrV4, ipAddrV6}
	ipPfxV4 := net.IPNet{IP: net.IP{192, 168, 0, 0}, Mask: net.CIDRMask(24, 32)}
	ipPfxV6 := net.IPNet{IP: net.IP{0x20, 0x01, 0x0d, 0xb8, 0x85, 0xa3, 0x00, 0x00, 0x00, 0x00, 0x8a, 0x2e, 0x03, 0x70, 0x73, 0x00}, Mask: net.CIDRMask(64, 128)}
	ipPfxs := []net.IPNet{ipPfxV4, ipPfxV6, ipPfxV4, ipPfxV6, ipPfxV4, ipPfxV6, ipPfxV4, ipPfxV6, ipPfxV4, ipPfxV6}
	macAddr := net.HardwareAddr{0x00, 0x1A, 0x2B, 0x3C, 0x4D, 0x5E}
	errs := []error{errors.New("a"), errors.New("b"), errors.New("c"), errors.New("d"), errors.New("e"), nil, loggableError{fmt.Errorf("oops")}}
	ctx := context.Background()
	stringers := []fmt.Stringer{ipAddrs[0], durations[0]}
	rawJSONs := [][]byte{[]byte(`{"some":"json"}`), []byte(`{"longer":[1111,2222,3333,4444,5555]}`)}
	rawCBOR := []byte{0xA1, 0x64, 0x73, 0x6F, 0x6D, 0x65, 0x64, 0x61, 0x74, 0x61} // {"some":"data"}

	return &fieldFixtures{
		Bools:      bools,
		Bytes:      bytes,
		Ctx:        ctx,
		Durations:  durations,
		Errs:       errs,
		Floats32:   floats32,
		Floats64:   floats64,
		Interfaces: interfaces,
		Ints:       ints,
		Ints8:      ints8,
		Ints16:     ints16,
		Ints32:     ints32,
		Ints64:     ints64,
		Uints:      uints,
		Uints8:     uints8,
		Uints16:    uints16,
		Uints32:    uints32,
		Uints64:    uints64,
		IPAddrs:    ipAddrs,
		IPPfxs:     ipPfxs,
		MACAddr:    macAddr,
		Objects:    objects,
		RawCBOR:    rawCBOR,
		RawJSONs:   rawJSONs,
		Stringers:  stringers,
		Strings:    strings,
		Times:      times,
		Type:       reflect.TypeOf(12345),
	}
}

type nilError struct{}

func (nilError) Error() string {
	return "nope"
}

func TestEvent_AnErr(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{"nil", nil, `{}`},
		{"error", errors.New("test"), `{"err":"test"}`},
		{"nil interface", func() *nilError { return nil }(), `{}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			e := newEvent(LevelWriterAdapter{&buf}, DebugLevel, false, nil, nil, NewJSONEncoder())
			e = e.AnErr("err", tt.err)
			err := e.write()
			if err != nil {
				t.Errorf("Event.AnErr() error: %v", err)
			}

			if got, want := strings.TrimSpace(buf.String()), tt.want; got != want {
				t.Errorf("Event.AnErr() = %v, want %v", got, want)
			}
		})
	}
}

func TestEvent_writeWithNil(t *testing.T) {
	var e *Event = nil
	got := e.write()

	var want *Event = nil
	if got != nil {
		t.Errorf("Event.write() = %v, want %v", got, want)
	}
}

type loggableObject struct {
	member string
}

func (o loggableObject) MarshalZeroObject(e *Event) {
	e.Str("member", o.member)
}

func TestEvent_Object(t *testing.T) {
	t.Run("ObjectWithNil", func(t *testing.T) {
		var buf bytes.Buffer
		e := newEvent(LevelWriterAdapter{&buf}, DebugLevel, false, nil, nil, NewJSONEncoder())
		e = e.Object("obj", nil)
		err := e.write()
		if err != nil {
			t.Errorf("Event.Object() error: %v", err)
		}

		want := `{"obj":null}`
		got := strings.TrimSpace(buf.String())
		if got != want {
			t.Errorf("Event.Object()\ngot:  %s\nwant: %s", got, want)
		}
	})

	t.Run("EmbedObjectWithNil", func(t *testing.T) {
		var buf bytes.Buffer
		e := newEvent(LevelWriterAdapter{&buf}, DebugLevel, false, nil, nil, NewJSONEncoder())
		e = e.EmbedObject(nil)
		err := e.write()
		if err != nil {
			t.Errorf("Event.EmbedObject() error: %v", err)
		}

		want := "{}"
		got := strings.TrimSpace(buf.String())
		if got != want {
			t.Errorf("Event.EmbedObject()\ngot:  %s\nwant: %s", got, want)
		}
	})

	type contextKeyType struct{}
	var contextKey = contextKeyType{}

	called := false
	ctxHook := HookFunc(func(e *Event, level Level, message string) {
		called = true
		ctx := e.GetCtx()
		if ctx == nil {
			t.Errorf("expected context to be set in Event")
		}
		val := ctx.Value(contextKey)
		if val == nil {
			t.Errorf("expected context value, got %v", val)
		}
		e.Str("ctxValue", val.(string))
		e.Bool("stackValue", e.stack)
	})

	t.Run("ObjectWithFullContext", func(t *testing.T) {
		called = false
		ctx := context.WithValue(context.Background(), contextKey, "ctx-object")

		var buf bytes.Buffer
		e := newEvent(LevelWriterAdapter{&buf}, DebugLevel, true, ctx, []Hook{ctxHook}, NewJSONEncoder())
		e = e.Object("obj", loggableObject{member: "object-value"})
		e.Msg("hello")

		if !called {
			t.Errorf("hook was not called")
		}

		want := `{"obj":{"member":"object-value"},"ctxValue":"ctx-object","stackValue":true,"message":"hello"}`
		got := strings.TrimSpace(buf.String())
		if got != want {
			t.Errorf("Event.EmbedObject()\ngot:  %s\nwant: %s", got, want)
		}
	})

	t.Run("EmbedObjectWithFullContext", func(t *testing.T) {
		called = false
		ctx := context.WithValue(context.Background(), contextKey, "ctx-embed")

		var buf bytes.Buffer
		e := newEvent(LevelWriterAdapter{&buf}, DebugLevel, false, ctx, []Hook{ctxHook}, NewJSONEncoder())
		e = e.EmbedObject(loggableObject{member: "embedded-value"})
		e.Msg("hello")

		if !called {
			t.Errorf("hook was not called")
		}

		want := `{"member":"embedded-value","ctxValue":"ctx-embed","stackValue":false,"message":"hello"}`
		got := strings.TrimSpace(buf.String())
		if got != want {
			t.Errorf("Event.EmbedObject()\ngot:  %s\nwant: %s", got, want)
		}
	})
}

func TestEvent_WithNilEvent(t *testing.T) {
	// coverage for nil Event receiver for all types
	var e *Event = nil

	fixtures := makeFieldFixtures()
	types := map[string]func() *Event{
		"Array": func() *Event {
			arr := e.CreateArray()
			return e.Array("k", arr)
		},
		"Bool": func() *Event {
			return e.Bool("k", fixtures.Bools[0])
		},
		"Bools": func() *Event {
			return e.Bools("k", fixtures.Bools)
		},
		"Fields": func() *Event {
			return e.Fields(fixtures)
		},
		"Int": func() *Event {
			return e.Int("k", fixtures.Ints[0])
		},
		"Ints": func() *Event {
			return e.Ints("k", fixtures.Ints)
		},
		"Int8": func() *Event {
			return e.Int8("k", fixtures.Ints8[0])
		},
		"Ints8": func() *Event {
			return e.Ints8("k", fixtures.Ints8)
		},
		"Int16": func() *Event {
			return e.Int16("k", fixtures.Ints16[0])
		},
		"Ints16": func() *Event {
			return e.Ints16("k", fixtures.Ints16)
		},
		"Int32": func() *Event {
			return e.Int32("k", fixtures.Ints32[0])
		},
		"Ints32": func() *Event {
			return e.Ints32("k", fixtures.Ints32)
		},
		"Int64": func() *Event {
			return e.Int64("k", fixtures.Ints64[0])
		},
		"Ints64": func() *Event {
			return e.Ints64("k", fixtures.Ints64)
		},
		"Uint": func() *Event {
			return e.Uint("k", fixtures.Uints[0])
		},
		"Uints": func() *Event {
			return e.Uints("k", fixtures.Uints)
		},
		"Uint8": func() *Event {
			return e.Uint8("k", fixtures.Uints8[0])
		},
		"Uints8": func() *Event {
			return e.Uints8("k", fixtures.Uints8)
		},
		"Uint16": func() *Event {
			return e.Uint16("k", fixtures.Uints16[0])
		},
		"Uints16": func() *Event {
			return e.Uints16("k", fixtures.Uints16)
		},
		"Uint32": func() *Event {
			return e.Uint32("k", fixtures.Uints32[0])
		},
		"Uints32": func() *Event {
			return e.Uints32("k", fixtures.Uints32)
		},
		"Uint64": func() *Event {
			return e.Uint64("k", fixtures.Uints64[0])
		},
		"Uints64": func() *Event {
			return e.Uints64("k", fixtures.Uints64)
		},
		"Float64": func() *Event {
			return e.Float64("k", fixtures.Floats64[0])
		},
		"Floats64": func() *Event {
			return e.Floats64("k", fixtures.Floats64)
		},
		"Float32": func() *Event {
			return e.Float32("k", fixtures.Floats32[0])
		},
		"Floats32": func() *Event {
			return e.Floats32("k", fixtures.Floats32)
		},
		"RawCBOR": func() *Event {
			return e.RawCBOR("k", fixtures.RawCBOR)
		},
		"RawJSON": func() *Event {
			return e.RawJSON("k", fixtures.RawJSONs[0])
		},
		"Str": func() *Event {
			return e.Str("k", fixtures.Strings[0])
		},
		"Strs": func() *Event {
			return e.Strs("k", fixtures.Strings)
		},
		"StrsV": func() *Event {
			return e.StrsV("k", fixtures.Strings...)
		},
		"Stringers": func() *Event {
			return e.Stringers("k", fixtures.Stringers)
		},
		"StringersV": func() *Event {
			return e.StringersV("k", fixtures.Stringers...)
		},
		"Err": func() *Event {
			return e.Err(fixtures.Errs[0])
		},
		"Errs": func() *Event {
			return e.Errs("k", fixtures.Errs)
		},
		"Ctx": func() *Event {
			return e.Ctx(fixtures.Ctx)
		},
		"Time": func() *Event {
			return e.Time("k", fixtures.Times[0])
		},
		"Times": func() *Event {
			return e.Times("k", fixtures.Times)
		},
		"Dict": func() *Event {
			d := e.CreateDict()
			d.Str("greeting", "hello")
			return e.Dict("k", d)
		},
		"Dur": func() *Event {
			return e.Dur("k", fixtures.Durations[0])
		},
		"Durs": func() *Event {
			return e.Durs("k", fixtures.Durations)
		},
		"Interface": func() *Event {
			return e.Interface("k", fixtures.Interfaces[0])
		},
		"Interfaces": func() *Event {
			return e.Interface("k", fixtures.Interfaces)
		},
		"Interface(Object)": func() *Event {
			return e.Interface("k", fixtures.Objects[0])
		},
		"Interface(Objects)": func() *Event {
			return e.Interface("k", fixtures.Objects)
		},
		"Object": func() *Event {
			return e.Object("k", fixtures.Objects[0])
		},
		"Objects": func() *Event {
			return e.Objects("k", fixtures.Objects)
		},
		"ObjectsV": func() *Event {
			return e.ObjectsV("k", fixtures.Objects...)
		},
		"EmbedObject": func() *Event {
			return e.EmbedObject(fixtures.Objects[0])
		},
		"Timestamp": func() *Event {
			return e.Timestamp()
		},
		"IPAddr": func() *Event {
			return e.IPAddr("k", fixtures.IPAddrs[0])
		},
		"IPAddrs": func() *Event {
			return e.IPAddrs("k", fixtures.IPAddrs)
		},
		"IPPrefix": func() *Event {
			return e.IPPrefix("k", fixtures.IPPfxs[0])
		},
		"IPPrefixes": func() *Event {
			return e.IPPrefixes("k", fixtures.IPPfxs)
		},
		"MACAddr": func() *Event {
			return e.MACAddr("k", fixtures.MACAddr)
		},
		"Type": func() *Event {
			return e.Type("k", fixtures.Type)
		},
		"Caller": func() *Event {
			return e.Caller(1)
		},
		"CallerSkip": func() *Event {
			return e.CallerSkipFrame(2)
		},
		"Stack": func() *Event {
			return e.Stack()
		},
	}

	for name := range types {
		f := types[name]
		if got := f(); got != nil {
			t.Errorf("Event.Bool() = %v, want %v", got, nil)
		}
	}

	e.Send()
	e.Msg("nothing")
	e.Msgf("what %s", "nothing")

	got := e.write()
	if got != nil {
		t.Errorf("Event.write() = %v, want %v", got, e)
	}

	called := false
	e.MsgFunc(func() string {
		called = true
		return "called"
	})
	if called {
		t.Errorf("Event.MsgFunc() should not be called on nil Event")
	}
}

func TestEvent_MsgFunc(t *testing.T) {
	var buf bytes.Buffer
	e := newEvent(LevelWriterAdapter{&buf}, DebugLevel, false, nil, nil, NewJSONEncoder())

	called := false
	e.MsgFunc(func() string {
		called = true
		return "called"
	})
	if !called {
		t.Errorf("Event.MsgFunc() was not called on non-nil Event")
	}

	want := `{"message":"called"}`
	got := strings.TrimSpace(buf.String())
	if got != want {
		t.Errorf("Event.MsgFunc() = %q, want %q", got, want)
	}
}

func TestEvent_CallerRuntimeFail(t *testing.T) {
	var buf bytes.Buffer
	e := newEvent(LevelWriterAdapter{&buf}, DebugLevel, false, nil, nil, NewJSONEncoder())

	// Set a very large skipFrame to make runtime.Caller fail
	e.CallerSkipFrame(1000)
	e.Caller()

	e.Msg("test")

	got := strings.TrimSpace(buf.String())
	want := `{"message":"test"}` // No caller field because runtime.Caller failed
	if got != want {
		t.Errorf("Event.Caller() with failed runtime.Caller = %q, want %q", got, want)
	}
}

func TestEvent_DoneHandler(t *testing.T) {
	e := newEvent(nil, InfoLevel, false, nil, nil, NewJSONEncoder())

	// Set up a done handler to capture calls
	var called bool
	var capturedMsg string
	e.done = func(msg string) {
		called = true
		capturedMsg = msg
	}

	// Trigger msg via Msg
	e.Msg("test message")

	// Assert the handler was called with the correct message
	if !called {
		t.Error("Done handler was not called")
	}
	if capturedMsg != "test message" {
		t.Errorf("Expected message 'test message', got '%s'", capturedMsg)
	}
}

type badLevelWriter struct {
	err error
}

func (w *badLevelWriter) WriteLevel(level Level, p []byte) (n int, err error) {
	return 0, w.err
}

func (w *badLevelWriter) Write(p []byte) (n int, err error) {
	return 0, w.err
}

func TestEvent_Msg_ErrorHandlerNil(t *testing.T) {
	if runtime.GOOS == "js" {
		t.Skip("stderr pipe capture is not supported on js")
	}
	// Save original ErrorHandler and restore after test
	originalErrorHandler := ErrorHandler
	ErrorHandler = nil
	defer func() { ErrorHandler = originalErrorHandler }()

	// Create a LevelWriter that always returns an error
	mockWriter := &badLevelWriter{err: errors.New("write error")}

	e := newEvent(mockWriter, InfoLevel, false, nil, nil, NewJSONEncoder())
	if e == nil {
		t.Fatal("Event should not be nil")
	}

	// Capture stderr
	oldStderr := os.Stderr
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stderr = w

	// Call Msg to trigger write error
	e.Msg("test message")

	// Restore stderr and read captured output
	w.Close()
	os.Stderr = oldStderr
	captured, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}

	// Assert the error message was printed to stderr
	expected := "zero: could not write event: write error\n"
	if string(captured) != expected {
		t.Errorf("Expected stderr output %q, got %q", expected, string(captured))
	}
}

type mockLogObjectMarshaler struct {
	data string
}

func (m mockLogObjectMarshaler) MarshalZeroObject(e *Event) {
	e.Str("stack_func", m.data)
}

func TestEvent_ErrWithStackMarshaler(t *testing.T) {
	// Save original
	original := ErrorStackMarshaler
	defer func() { ErrorStackMarshaler = original }()

	// Set a mock marshaler
	ErrorStackMarshaler = func(err error) interface{} {
		return "stack-trace"
	}

	var buf bytes.Buffer
	log := New(&buf)

	err := errors.New("test error")
	log.Log().Stack().Err(err).Msg("test message")

	got := buf.String()
	want := `{"stack":"stack-trace","error":"test error","message":"test message"}` + "\n"
	if got != want {
		t.Errorf("Event.Err() with stack marshaler = %q, want %q", got, want)
	}
}

func TestEvent_FieldsWithErrorAndStackMarshaler(t *testing.T) {
	// Save original
	original := ErrorStackMarshaler
	defer func() { ErrorStackMarshaler = original }()

	// Set a mock marshaler
	ErrorStackMarshaler = func(err error) interface{} {
		return "stack-trace"
	}

	var buf bytes.Buffer
	log := New(&buf)

	err := errors.New("test error")
	log.Log().Stack().Fields([]interface{}{"error", err}).Msg("test message")

	got := buf.String()
	want := `{"error":"test error","stack":"stack-trace","message":"test message"}` + "\n"
	if got != want {
		t.Errorf("Event.Fields() with error and stack marshaler = %q, want %q", got, want)
	}
}

func TestEvent_FieldsWithErrorAndStackMarshalerObject(t *testing.T) {
	// Save original
	original := ErrorStackMarshaler
	defer func() { ErrorStackMarshaler = original }()

	// Set a mock marshaler that returns LogObjectMarshaler
	ErrorStackMarshaler = func(err error) interface{} {
		return mockLogObjectMarshaler{data: "stack-data"}
	}

	var buf bytes.Buffer
	log := New(&buf)

	err := errors.New("test error")
	log.Log().Stack().Fields([]interface{}{"error", err}).Msg("test message")

	got := buf.String()
	want := `{"error":"test error","stack":{"stack_func":"stack-data"},"message":"test message"}` + "\n"
	if got != want {
		t.Errorf("Event.Fields() with error and stack marshaler object = %q, want %q", got, want)
	}
}

func TestEvent_FieldsWithErrorAndStackMarshalerError(t *testing.T) {
	// Save original
	original := ErrorStackMarshaler
	defer func() { ErrorStackMarshaler = original }()

	// Set a mock marshaler that returns an error
	ErrorStackMarshaler = func(err error) interface{} {
		return errors.New("stack error")
	}

	var buf bytes.Buffer
	log := New(&buf)

	err := errors.New("test error")
	log.Log().Stack().Fields([]interface{}{"error", err}).Msg("test message")

	got := buf.String()
	want := `{"error":"test error","stack":"stack error","message":"test message"}` + "\n"
	if got != want {
		t.Errorf("Event.Fields() with error and stack marshaler error = %q, want %q", got, want)
	}
}

func TestEvent_FieldsWithErrorAndStackMarshalerInterface(t *testing.T) {
	// Save original
	original := ErrorStackMarshaler
	defer func() { ErrorStackMarshaler = original }()

	// Set a mock marshaler that returns an int
	ErrorStackMarshaler = func(err error) interface{} {
		return 42
	}

	var buf bytes.Buffer
	log := New(&buf)

	err := errors.New("test error")
	log.Log().Stack().Fields([]interface{}{"error", err}).Msg("test message")

	got := buf.String()
	want := `{"error":"test error","stack":42,"message":"test message"}` + "\n"
	if got != want {
		t.Errorf("Event.Fields() with error and stack marshaler interface = %q, want %q", got, want)
	}
}

func TestEvent_FieldsWithErrorAndStackMarshalerNil(t *testing.T) {
	// Save original
	original := ErrorStackMarshaler
	defer func() { ErrorStackMarshaler = original }()

	// Set marshaler to return nil
	ErrorStackMarshaler = func(err error) interface{} {
		return nil
	}

	var buf bytes.Buffer
	log := New(&buf)

	err := errors.New("test error")
	log.Log().Stack().Fields([]interface{}{"error", err}).Msg("test message")

	got := buf.String()
	want := `{"error":"test error","message":"test message"}` + "\n" // No stack field because marshaler returned nil
	if got != want {
		t.Errorf("Event.Fields() with error and nil stack marshaler = %q, want %q", got, want)
	}
}

func TestEvent_ErrWithStackMarshalerObject(t *testing.T) {
	// Save original
	original := ErrorStackMarshaler
	defer func() { ErrorStackMarshaler = original }()

	// Set a mock marshaler that returns LogObjectMarshaler
	ErrorStackMarshaler = func(err error) interface{} {
		return mockLogObjectMarshaler{data: "stack-data"}
	}

	var buf bytes.Buffer
	log := New(&buf)

	err := errors.New("test error")
	log.Log().Stack().Err(err).Msg("test message")

	got := buf.String()
	want := `{"stack":{"stack_func":"stack-data"},"error":"test error","message":"test message"}` + "\n"
	if got != want {
		t.Errorf("Event.Err() with stack marshaler object = %q, want %q", got, want)
	}
}

func TestEvent_ErrWithStackMarshalerError(t *testing.T) {
	// Save original
	original := ErrorStackMarshaler
	defer func() { ErrorStackMarshaler = original }()

	// Set a mock marshaler that returns an error
	ErrorStackMarshaler = func(err error) interface{} {
		return errors.New("stack error")
	}

	var buf bytes.Buffer
	log := New(&buf)

	err := errors.New("test error")
	log.Log().Stack().Err(err).Msg("test message")

	got := buf.String()
	want := `{"stack":"stack error","error":"test error","message":"test message"}` + "\n"
	if got != want {
		t.Errorf("Event.Err() with stack marshaler error = %q, want %q", got, want)
	}
}

func TestEvent_ErrWithStackMarshalerInterface(t *testing.T) {
	// Save original
	original := ErrorStackMarshaler
	defer func() { ErrorStackMarshaler = original }()

	// Set a mock marshaler that returns an int
	ErrorStackMarshaler = func(err error) interface{} {
		return 42
	}

	var buf bytes.Buffer
	log := New(&buf)

	err := errors.New("test error")
	log.Log().Stack().Err(err).Msg("test message")

	got := buf.String()
	want := `{"stack":42,"error":"test error","message":"test message"}` + "\n"
	if got != want {
		t.Errorf("Event.Err() with stack marshaler interface = %q, want %q", got, want)
	}
}

func TestEvent_ErrWithStackMarshalerNil(t *testing.T) {
	// Save original
	original := ErrorStackMarshaler
	defer func() { ErrorStackMarshaler = original }()

	// Set marshaler to return nil
	ErrorStackMarshaler = func(err error) interface{} {
		return nil
	}

	var buf bytes.Buffer
	log := New(&buf)

	err := errors.New("test error")
	log.Log().Stack().Err(err).Msg("test message")

	got := buf.String()
	// When ErrorStackMarshaler returns nil (no stack trace available for this
	// error), Err() must still log the error value via AnErr.  Without a stack
	// field, the output is the same as if Stack() had not been called.
	// Regression test for https://github.com/malivvan/zero/issues/762:
	// commit f6fbd33 introduced a `case nil: return e` branch that silently
	// swallowed the error instead of falling through to AnErr.
	want := `{"error":"test error","message":"test message"}` + "\n"
	if got != want {
		t.Errorf("Event.Err() with nil stack marshaler = %q, want %q", got, want)
	}
}

type loggableError struct {
	error
}

func (l loggableError) MarshalZeroObject(e *Event) {
	if l.error == nil {
		return
	}
	e.Str("l", strings.ToUpper(l.error.Error()))
}

type nonLoggableError struct {
	error
	line int
}

type wrappedError struct {
	error
	msg string
}

func (w wrappedError) Error() string {
	if w.error == nil {
		return w.msg
	}
	return w.error.Error() + ": " + w.msg
}

type interfaceError struct {
	val string
}

func TestArrayErrorMarshalFunc(t *testing.T) {
	prefixed := func(s, prefix string) string {
		if s == "null" {
			return ""
		}
		return prefix + s + `,`
	}
	errs := []error{
		nil,
		fmt.Errorf("failure"),
		loggableError{fmt.Errorf("whoops")},
		nonLoggableError{fmt.Errorf("oops"), 402},
	}
	type testCase struct {
		name    string
		marshal func(err error) interface{}
		want    []string
	}
	testCases := []testCase{
		{
			name:    "default",
			marshal: nil,
			want:    []string{`null`, `"failure"`, `{"l":"WHOOPS"}`, `"oops"`},
		},
		{
			name: "string",
			marshal: func(err error) interface{} {
				if err == nil {
					return nil
				}
				return err.Error()
			},
			want: []string{`null`, `"failure"`, `"whoops"`, `"oops"`},
		},
		{
			name: "loggable",
			marshal: func(err error) interface{} {
				if err == nil {
					return nil
				}
				return loggableError{err}
			},
			want: []string{`null`, `{"l":"FAILURE"}`, `{"l":"WHOOPS"}`, `{"l":"OOPS"}`},
		},
		{
			name: "non-loggable",
			marshal: func(err error) interface{} {
				if err == nil {
					return nil
				}
				return nonLoggableError{err, 404}
			},
			want: []string{`null`, `"failure"`, `"whoops"`, `"oops"`},
		},
		{
			name: "interface",
			marshal: func(err error) interface{} {
				var some interfaceError
				if err != nil {
					some.val = err.Error()
				}
				var interfaceErr interface{} = some
				return interfaceErr
			},
			want: []string{`{}`, `{}`, `{}`, `{}`},
		},
		{
			name: "nilError",
			marshal: func(err error) interface{} {
				var errNil error = nil
				return errNil
			},
			want: []string{`null`, `null`, `null`, `null`},
		},
		{
			name: "wrapped error",
			marshal: func(err error) interface{} {
				if err == nil {
					return nil
				} else if we, ok := err.(wrappedError); ok {
					return we
				} else {
					return wrappedError{err, "addendum"}
				}
			},
			want: []string{`null`, `"failure: addendum"`, `"whoops: addendum"`, `"oops: addendum"`},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			originalErrorMarshalFunc := ErrorMarshalFunc
			defer func() {
				ErrorMarshalFunc = originalErrorMarshalFunc
			}()

			if tc.marshal != nil {
				ErrorMarshalFunc = tc.marshal
			}

			t.Run("Err", func(t *testing.T) {
				for i, err := range errs {
					want := tc.want[i]
					t.Run("Arr", func(t *testing.T) {
						wants := `[` + want + `]`
						a := Arr().Err(err)
						if got := decodeObjectToStr(a.write([]byte{})); got != wants {
							t.Errorf("%s %d Array.Err(%v)\ngot:  %s\nwant: %s", tc.name, i, err, got, wants)
						}
					})
					t.Run("Ctx", func(t *testing.T) {
						wants := `{` + prefixed(want, `"error":`) + `"message":"msg"}` + "\n"
						out := &bytes.Buffer{}
						logger := New(out).With().Err(err).Logger()
						logger.Log().Msg("msg")
						if got := decodeIfBinaryToString(out.Bytes()); got != wants {
							t.Errorf("%s %d Ctx.Err(%v)\ngot:  %v\nwant: %v", tc.name, i, err, got, wants)
						}
					})
					t.Run("Event", func(t *testing.T) {
						wants := `{` + prefixed(want, `"error":`) + `"message":"msg"}` + "\n"
						out := &bytes.Buffer{}
						logger := New(out)
						logger.Log().Err(err).Msg("msg")
						if got := decodeIfBinaryToString(out.Bytes()); got != wants {
							t.Errorf("%s %d Event.Err(%v)\ngot:  %v\nwant: %v", tc.name, i, err, got, wants)
						}
					})
					t.Run("Fields", func(t *testing.T) {
						if i == 0 && tc.want[i] == "{}" {
							want = `null`
						}
						wants := `{"err":` + want + `,"message":"msg"}` + "\n"
						out := &bytes.Buffer{}
						logger := New(out)
						logger.Log().Fields(map[string]interface{}{"err": err}).Msg("msg")
						if got := decodeIfBinaryToString(out.Bytes()); got != wants {
							t.Errorf("%s %d Event.Fields(%v)\ngot:  %v\nwant: %v", tc.name, i, err, got, wants)
						}
					})
				}
			})

			t.Run("Errs", func(t *testing.T) {
				want := `[` + strings.Join(tc.want, ",") + `]`
				t.Run("Arr", func(t *testing.T) {
					a := Arr().Errs(errs)
					if got := decodeObjectToStr(a.write([]byte{})); got != want {
						t.Errorf("%s Array.Errs()\ngot:  %s\nwant: %s", tc.name, got, want)
					}
				})

				t.Run("Ctx", func(t *testing.T) {
					wants := `{"e":` + want + `,"message":"msg"}` + "\n"
					out := &bytes.Buffer{}
					logger := New(out).With().Errs("e", errs).Logger()
					logger.Log().Msg("msg")
					if got := decodeIfBinaryToString(out.Bytes()); got != wants {
						t.Errorf("%s Ctx.Errs()\ngot:  %v\nwant: %v", tc.name, got, wants)
					}
				})
				t.Run("Event", func(t *testing.T) {
					wants := `{"e":` + want + `,"message":"msg"}` + "\n"
					out := &bytes.Buffer{}
					logger := New(out)
					logger.Log().Errs("e", errs).Msg("msg")
					if got := decodeIfBinaryToString(out.Bytes()); got != wants {
						t.Errorf("%s Ctx.Errs()\ngot:  %v\nwant: %v", tc.name, got, wants)
					}
				})
				t.Run("Fields", func(t *testing.T) {
					wants := `{"e":` + want + `,"message":"msg"}` + "\n"
					out := &bytes.Buffer{}
					logger := New(out)
					logger.Log().Fields(map[string]interface{}{"e": errs}).Msg("msg")
					if got := decodeIfBinaryToString(out.Bytes()); got != wants {
						t.Errorf("%s Ctx.Errs()\ngot:  %v\nwant: %v", tc.name, got, wants)
					}
				})
			})
		})
	}
}

func TestArray(t *testing.T) {
	a := Arr().
		Bool(true).
		Int(1).
		Int8(2).
		Int16(3).
		Int32(4).
		Int64(5).
		Uint(6).
		Uint8(7).
		Uint16(8).
		Uint32(9).
		Uint64(10).
		Float32(11.98122).
		Float64(12.987654321).
		Str("a").
		Bytes([]byte("b")).
		Hex([]byte{0x1f}).
		RawJSON([]byte(`{"some":"json"}`)).
		RawJSON([]byte(`{"longer":[1111,2222,3333,4444,5555]}`)).
		Time(time.Time{}).
		IPAddr(net.IP{192, 168, 0, 10}).
		IPPrefix(net.IPNet{IP: net.IP{127, 0, 0, 0}, Mask: net.CIDRMask(24, 32)}).
		MACAddr(net.HardwareAddr{0x01, 0x23, 0x45, 0x67, 0x89, 0xab}).
		Interface(struct {
			Pub  string
			Tag  string `json:"tag"`
			priv int
		}{"A", "j", -5}).
		Interface(logObjectMarshalerImpl{
			name: "ZOT",
			age:  35,
		}).
		Dur(0).
		Dict(Dict().
			Str("bar", "baz").
			Int("n", 1),
		).
		Err(nil).
		Err(fmt.Errorf("failure")).
		Err(loggableError{fmt.Errorf("oops")}).
		Object(logObjectMarshalerImpl{
			name: "ZIT",
			age:  22,
		}).
		Type(3.14)

	want := `[true,1,2,3,4,5,6,7,8,9,10,11.98122,12.987654321,"a","b","1f",{"some":"json"},{"longer":[1111,2222,3333,4444,5555]},"0001-01-01T00:00:00Z","192.168.0.10","127.0.0.0/24","01:23:45:67:89:ab",{"Pub":"A","tag":"j"},{"name":"zot","age":-35},0,{"bar":"baz","n":1},null,"failure",{"l":"OOPS"},{"name":"zit","age":-22},"float64"]`
	if got := decodeObjectToStr(a.write([]byte{})); got != want {
		t.Errorf("Array.write()\ngot:  %s\nwant: %s", got, want)
	}
}

func TestArray_MarshalZeroArray(t *testing.T) {
	a := Arr()
	a.MarshalZeroArray(nil) // no-op method, should not panic
}

func TestInterfaceMarshalFuncError(t *testing.T) {
	// encoding/json cannot marshal a channel.
	if _, err := InterfaceMarshalFunc(make(chan int)); err == nil {
		t.Error("expected an error marshaling a channel")
	}
}

type covStringerImpl struct{ s string }

func (s covStringerImpl) String() string { return s.s }

type covLogObjectImpl struct{}

func (covLogObjectImpl) MarshalZeroObject(e *Event) { e.Str("k", "v") }

func TestAsLogObjectMarshalersAndStringers(t *testing.T) {
	if got := AsLogObjectMarshalers[covLogObjectImpl](nil); got != nil {
		t.Error("expected nil for nil input")
	}
	if got := AsStringers[covStringerImpl](nil); got != nil {
		t.Error("expected nil for nil input")
	}
	in := []covLogObjectImpl{{}}
	if got := AsLogObjectMarshalers(in); len(got) != 1 {
		t.Errorf("expected 1 element, got %d", len(got))
	}
	ins := []covStringerImpl{{s: "x"}}
	got := AsStringers(ins)
	if len(got) != 1 || got[0].String() != "x" {
		t.Errorf("expected 1 stringer, got %v", got)
	}
}

func TestZeroToSlogLevel(t *testing.T) {
	tests := []struct {
		zl   Level
		want slog.Level
	}{
		{TraceLevel, slog.LevelDebug - 4},
		{DebugLevel, slog.LevelDebug},
		{InfoLevel, slog.LevelInfo},
		{WarnLevel, slog.LevelWarn},
		{ErrorLevel, slog.LevelError},
		{FatalLevel, slog.LevelError + 4},
		{PanicLevel, slog.LevelError + 8},
		{NoLevel, slog.LevelInfo}, // default
	}
	for _, tt := range tests {
		if got := zeroToSlogLevel(tt.zl); got != tt.want {
			t.Errorf("zeroToSlogLevel(%v) = %v, want %v", tt.zl, got, tt.want)
		}
	}
}

func TestJoinPrefix(t *testing.T) {
	if got := joinPrefix("", "key"); got != "key" {
		t.Errorf("joinPrefix(\"\", key) = %q", got)
	}
	if got := joinPrefix("group", ""); got != "group" {
		t.Errorf("joinPrefix(group, \"\") = %q", got)
	}
	if got := joinPrefix("group", "key"); got != "group.key" {
		t.Errorf("joinPrefix(group, key) = %q", got)
	}
}

func TestAppendSlogAttrEdgeCases(t *testing.T) {
	var buf bytes.Buffer
	evt := newEvent(LevelWriterAdapter{&buf}, DebugLevel, false, nil, nil, NewJSONEncoder())

	// nil event is a no-op.
	if got := appendSlogAttr(nil, slog.String("k", "v"), ""); got != nil {
		t.Error("appendSlogAttr(nil, ...) should return nil")
	}

	// Group with no children is a no-op.
	appendSlogAttr(evt, slog.Group("empty"), "")

	// Empty key is skipped.
	appendSlogAttr(evt, slog.String("", "skipped"), "")

	evt.Msg("")
	out := buf.String()
	if out != "{}\n" {
		t.Errorf("expected no fields, got %q", out)
	}

	// Group with an empty key inside a named group exercises
	// joinPrefix with an empty key.
	buf.Reset()
	evt = newEvent(LevelWriterAdapter{&buf}, DebugLevel, false, nil, nil, NewJSONEncoder())
	appendSlogAttr(evt, slog.Group("", slog.String("inner", "v")), "g")
	evt.Msg("")
	if !bytes.Contains(buf.Bytes(), []byte(`"g.inner":"v"`)) {
		t.Errorf("expected g.inner field, got %q", buf.String())
	}
}

// TestFatalExit verifies that calling Msg on a Fatal event with the default
// FatalExitFunc terminates the process with exit code 1. It runs in a
// subprocess because os.Exit cannot be intercepted in-process.
