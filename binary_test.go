package zero

import (
	"bytes"
	"errors"
	"fmt"
	"net"
	"testing"

	stdlog "log"
	"strings"
	"time"
)

func TestLogger_With(t *testing.T) {
	dst := bytes.Buffer{}
	log := New(&dst).Encoder(NewCBOREncoder()).
		With().
		Str("foo", "bar").
		Logger()

	log.Info().Msg("hello world")
	if got, want := strings.TrimRight(decodeIfBinaryToString(dst.Bytes()), "\n"), `{"level":"info","foo":"bar","message":"hello world"}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}

}

func TestLogger_Level(t *testing.T) {
	dst := bytes.Buffer{}
	log := New(&dst).Encoder(NewCBOREncoder()).Level(WarnLevel)

	log.Info().Msg("filtered out message")
	log.Error().Msg("kept message")

	if got, want := strings.TrimRight(decodeIfBinaryToString(dst.Bytes()), "\n"), `{"level":"error","message":"kept message"}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestLogger_Sample(t *testing.T) {
	dst := bytes.Buffer{}
	log := New(&dst).Encoder(NewCBOREncoder()).Sample(&BasicSampler{N: 2})

	log.Info().Msg("message 1")
	log.Info().Msg("message 2")
	log.Info().Msg("message 3")
	log.Info().Msg("message 4")

	if got, want := strings.TrimRight(decodeIfBinaryToString(dst.Bytes()), "\n"), `{"level":"info","message":"message 1"}
{"level":"info","message":"message 3"}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

type LevelNameHook1 struct{}

func (h LevelNameHook1) Run(e *Event, l Level, msg string) {
	if l != NoLevel {
		e.Str("level_name", l.String())
	} else {
		e.Str("level_name", "NoLevel")
	}
}

type MessageHook string

func (h MessageHook) Run(e *Event, l Level, msg string) {
	e.Str("the_message", msg)
}

func TestLogger_Hook(t *testing.T) {
	var levelNameHook LevelNameHook1
	var messageHook MessageHook = "The message"

	dst := bytes.Buffer{}
	log := New(&dst).Encoder(NewCBOREncoder()).Hook(levelNameHook).Hook(messageHook)

	log.Info().Msg("hello world")

	if got, want := strings.TrimRight(decodeIfBinaryToString(dst.Bytes()), "\n"), `{"level":"info","level_name":"info","the_message":"hello world","message":"hello world"}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestLogger_Print(t *testing.T) {
	dst := bytes.Buffer{}
	log := New(&dst).Encoder(NewCBOREncoder())

	log.Print("hello world")

	if got, want := strings.TrimRight(decodeIfBinaryToString(dst.Bytes()), "\n"), `{"level":"debug","message":"hello world"}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestLogger_Printf(t *testing.T) {
	dst := bytes.Buffer{}
	log := New(&dst).Encoder(NewCBOREncoder())

	log.Printf("hello %s", "world")

	if got, want := strings.TrimRight(decodeIfBinaryToString(dst.Bytes()), "\n"), `{"level":"debug","message":"hello world"}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestLogger_Trace(t *testing.T) {
	dst := bytes.Buffer{}
	log := New(&dst).Encoder(NewCBOREncoder())

	log.Trace().
		Str("foo", "bar").
		Int("n", 123).
		Msg("hello world")

	if got, want := strings.TrimRight(decodeIfBinaryToString(dst.Bytes()), "\n"), `{"level":"trace","foo":"bar","n":123,"message":"hello world"}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestLogger_Debug(t *testing.T) {
	dst := bytes.Buffer{}
	log := New(&dst).Encoder(NewCBOREncoder())

	log.Debug().
		Str("foo", "bar").
		Int("n", 123).
		Msg("hello world")

	if got, want := strings.TrimRight(decodeIfBinaryToString(dst.Bytes()), "\n"), `{"level":"debug","foo":"bar","n":123,"message":"hello world"}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestLogger_Info(t *testing.T) {
	dst := bytes.Buffer{}
	log := New(&dst).Encoder(NewCBOREncoder())

	log.Info().
		Str("foo", "bar").
		Int("n", 123).
		Msg("hello world")

	if got, want := strings.TrimRight(decodeIfBinaryToString(dst.Bytes()), "\n"), `{"level":"info","foo":"bar","n":123,"message":"hello world"}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestLogger_Warn(t *testing.T) {
	dst := bytes.Buffer{}
	log := New(&dst).Encoder(NewCBOREncoder())

	log.Warn().
		Str("foo", "bar").
		Msg("a warning message")

	if got, want := strings.TrimRight(decodeIfBinaryToString(dst.Bytes()), "\n"), `{"level":"warn","foo":"bar","message":"a warning message"}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestLogger_Error(t *testing.T) {
	dst := bytes.Buffer{}
	log := New(&dst).Encoder(NewCBOREncoder())

	log.Error().
		Err(errors.New("some error")).
		Msg("error doing something")

	if got, want := strings.TrimRight(decodeIfBinaryToString(dst.Bytes()), "\n"), `{"level":"error","error":"some error","message":"error doing something"}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestLogger_WithLevel(t *testing.T) {
	dst := bytes.Buffer{}
	log := New(&dst).Encoder(NewCBOREncoder())

	log.WithLevel(InfoLevel).
		Msg("hello world")

	if got, want := strings.TrimRight(decodeIfBinaryToString(dst.Bytes()), "\n"), `{"level":"info","message":"hello world"}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestLogger_Write(t *testing.T) {
	dst := bytes.Buffer{}
	log := New(&dst).Encoder(NewCBOREncoder()).With().
		Str("foo", "bar").
		Logger()

	oldFlags := stdlog.Flags()
	oldOutput := stdlog.Writer()
	defer func() {
		stdlog.SetFlags(oldFlags)
		stdlog.SetOutput(oldOutput)
	}()
	stdlog.SetFlags(0)
	stdlog.SetOutput(log)

	stdlog.Print("hello world")

	if got, want := strings.TrimRight(decodeIfBinaryToString(dst.Bytes()), "\n"), `{"foo":"bar","message":"hello world"}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestLogger_Log(t *testing.T) {
	dst := bytes.Buffer{}
	log := New(&dst).Encoder(NewCBOREncoder())

	log.Log().
		Str("foo", "bar").
		Str("bar", "baz").
		Msg("")

	if got, want := strings.TrimRight(decodeIfBinaryToString(dst.Bytes()), "\n"), `{"foo":"bar","bar":"baz"}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestEvent_Dict(t *testing.T) {
	dst := bytes.Buffer{}
	log := New(&dst).Encoder(NewCBOREncoder())

	e := log.Log().
		Str("foo", "bar")

	e.Dict("dict", e.CreateDict().
		Str("bar", "baz").
		Int("n", 1),
	).
		Msg("hello world")

	if got, want := strings.TrimRight(decodeIfBinaryToString(dst.Bytes()), "\n"), `{"foo":"bar","dict":{"bar":"baz","n":1},"message":"hello world"}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

type User struct {
	Name    string
	Age     int
	Created time.Time
}

func (u User) MarshalZerologObject(e *Event) {
	e.Str("name", u.Name).
		Int("age", u.Age).
		Time("created", u.Created)
}

type Users []User

// User implements LogObjectMarshaler
func (uu Users) MarshalZerologArray(a *Array) {
	for _, u := range uu {
		a.Object(u)
	}
}

func TestEvent_Array(t *testing.T) {
	dst := bytes.Buffer{}
	log := New(&dst).Encoder(NewCBOREncoder())

	e := log.Log().
		Str("foo", "bar")

	e.Array("array", e.CreateArray().
		Str("baz").
		Int(1),
	).
		Msg("hello world")

	if got, want := strings.TrimRight(decodeIfBinaryToString(dst.Bytes()), "\n"), `{"foo":"bar","array":["baz",1],"message":"hello world"}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestEvent_Array_object(t *testing.T) {
	dst := bytes.Buffer{}
	log := New(&dst).Encoder(NewCBOREncoder())

	// Users implements LogArrayMarshaler
	u := Users{
		User{"John", 35, time.Time{}},
		User{"Bob", 55, time.Time{}},
	}

	log.Log().
		Str("foo", "bar").
		Array("users", u).
		Msg("hello world")

	if got, want := strings.TrimRight(decodeIfBinaryToString(dst.Bytes()), "\n"), `{"foo":"bar","users":[{"name":"John","age":35,"created":"0001-01-01T00:00:00Z"},{"name":"Bob","age":55,"created":"0001-01-01T00:00:00Z"}],"message":"hello world"}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestEvent_ObjectCbor(t *testing.T) {
	dst := bytes.Buffer{}
	log := New(&dst).Encoder(NewCBOREncoder())

	// User implements LogObjectMarshaler
	u := User{"John", 35, time.Time{}}

	log.Log().
		Str("foo", "bar").
		Object("user", u).
		Msg("hello world")

	if got, want := strings.TrimRight(decodeIfBinaryToString(dst.Bytes()), "\n"), `{"foo":"bar","user":{"name":"John","age":35,"created":"0001-01-01T00:00:00Z"},"message":"hello world"}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestContext_Objects(t *testing.T) {
	// In go, arrays are type invariant so even if you have a variable u of type []User array and User implements
	// the LogObjectMarshaler interface, you cannot pass that to func that takes an []LogObjectMarshaler array in the
	// Objects call. In 1.24+ it allows passing the variadic covariant slice (e.g. u...) but the unit test needs to
	// work in earlier versions so we'll declare the array as []LogObjectMarshaler here.
	u := []LogObjectMarshaler{User{"John", 35, time.Time{}}, User{"Bob", 55, time.Time{}}}

	dst := bytes.Buffer{}
	log := New(&dst).Encoder(NewCBOREncoder()).With().
		Str("foo", "bar").
		Objects("users", u).
		Logger()

	log.Log().Msg("hello world")

	if got, want := strings.TrimRight(decodeIfBinaryToString(dst.Bytes()), "\n"), `{"foo":"bar","users":[{"name":"John","age":35,"created":"0001-01-01T00:00:00Z"},{"name":"Bob","age":55,"created":"0001-01-01T00:00:00Z"}],"message":"hello world"}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestEvent_EmbedObject(t *testing.T) {
	price := Price{val: 6449, prec: 2, unit: "$"}

	dst := bytes.Buffer{}
	log := New(&dst).Encoder(NewCBOREncoder())

	log.Log().
		Str("foo", "bar").
		EmbedObject(price).
		Msg("hello world")

	if got, want := strings.TrimRight(decodeIfBinaryToString(dst.Bytes()), "\n"), `{"foo":"bar","price":"$64.49","message":"hello world"}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestEvent_Interface(t *testing.T) {
	dst := bytes.Buffer{}
	log := New(&dst).Encoder(NewCBOREncoder())

	obj := struct {
		Name string `json:"name"`
	}{
		Name: "john",
	}

	log.Log().
		Str("foo", "bar").
		Interface("obj", obj).
		Msg("hello world")

	if got, want := strings.TrimRight(decodeIfBinaryToString(dst.Bytes()), "\n"), `{"foo":"bar","obj":{"name":"john"},"message":"hello world"}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestEvent_Dur(t *testing.T) {
	d := time.Duration(10 * time.Second)

	dst := bytes.Buffer{}
	log := New(&dst).Encoder(NewCBOREncoder())

	log.Log().
		Str("foo", "bar").
		Dur("dur", d).
		Msg("hello world")

	if got, want := strings.TrimRight(decodeIfBinaryToString(dst.Bytes()), "\n"), `{"foo":"bar","dur":10000,"message":"hello world"}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestEvent_Durs(t *testing.T) {
	d := []time.Duration{
		time.Duration(10 * time.Second),
		time.Duration(20 * time.Second),
	}

	dst := bytes.Buffer{}
	log := New(&dst).Encoder(NewCBOREncoder())

	log.Log().
		Str("foo", "bar").
		Durs("durs", d).
		Msg("hello world")

	if got, want := strings.TrimRight(decodeIfBinaryToString(dst.Bytes()), "\n"), `{"foo":"bar","durs":[10000,20000],"message":"hello world"}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestEvent_Fields_map(t *testing.T) {
	fields := map[string]interface{}{
		"bar": "baz",
		"n":   1,
	}

	dst := bytes.Buffer{}
	log := New(&dst).Encoder(NewCBOREncoder())

	log.Log().
		Str("foo", "bar").
		Fields(fields).
		Msg("hello world")

	if got, want := strings.TrimRight(decodeIfBinaryToString(dst.Bytes()), "\n"), `{"foo":"bar","bar":"baz","n":1,"message":"hello world"}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestEvent_Fields_slice(t *testing.T) {
	fields := []interface{}{
		"bar", "baz",
		"n", 1,
	}

	dst := bytes.Buffer{}
	log := New(&dst).Encoder(NewCBOREncoder())

	log.Log().
		Str("foo", "bar").
		Fields(fields).
		Msg("hello world")

	if got, want := strings.TrimRight(decodeIfBinaryToString(dst.Bytes()), "\n"), `{"foo":"bar","bar":"baz","n":1,"message":"hello world"}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestContext_Dict(t *testing.T) {
	dst := bytes.Buffer{}
	ctx := New(&dst).Encoder(NewCBOREncoder()).With().
		Str("foo", "bar")

	logger := ctx.Dict("dict", ctx.CreateDict().
		Str("bar", "baz").
		Int("n", 1),
	).Logger()

	logger.Log().Msg("hello world")

	if got, want := strings.TrimRight(decodeIfBinaryToString(dst.Bytes()), "\n"), `{"foo":"bar","dict":{"bar":"baz","n":1},"message":"hello world"}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestContext_Array(t *testing.T) {
	dst := bytes.Buffer{}
	ctx := New(&dst).Encoder(NewCBOREncoder()).With().
		Str("foo", "bar")

	logger := ctx.Array("array", ctx.CreateArray().
		Str("baz").
		Int(1),
	).Logger()

	logger.Log().Msg("hello world")

	if got, want := strings.TrimRight(decodeIfBinaryToString(dst.Bytes()), "\n"), `{"foo":"bar","array":["baz",1],"message":"hello world"}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestContext_Array_object(t *testing.T) {
	// Users implements LogArrayMarshaler
	u := Users{
		User{"John", 35, time.Time{}},
		User{"Bob", 55, time.Time{}},
	}

	dst := bytes.Buffer{}
	log := New(&dst).Encoder(NewCBOREncoder()).With().
		Str("foo", "bar").
		Array("users", u).
		Logger()

	log.Log().Msg("hello world")

	if got, want := strings.TrimRight(decodeIfBinaryToString(dst.Bytes()), "\n"), `{"foo":"bar","users":[{"name":"John","age":35,"created":"0001-01-01T00:00:00Z"},{"name":"Bob","age":55,"created":"0001-01-01T00:00:00Z"}],"message":"hello world"}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

type Price struct {
	val  uint64
	prec int
	unit string
}

func (p Price) MarshalZerologObject(e *Event) {
	denom := uint64(1)
	for i := 0; i < p.prec; i++ {
		denom *= 10
	}
	result := []byte(p.unit)
	result = append(result, fmt.Sprintf("%d.%d", p.val/denom, p.val%denom)...)
	e.Str("price", string(result))
}

func TestContext_EmbedObject(t *testing.T) {
	price := Price{val: 6449, prec: 2, unit: "$"}

	dst := bytes.Buffer{}
	log := New(&dst).Encoder(NewCBOREncoder()).With().
		Str("foo", "bar").
		EmbedObject(price).
		Logger()

	log.Log().Msg("hello world")

	if got, want := strings.TrimRight(decodeIfBinaryToString(dst.Bytes()), "\n"), `{"foo":"bar","price":"$64.49","message":"hello world"}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
func TestContext_Object(t *testing.T) {
	// User implements LogObjectMarshaler
	u := User{"John", 35, time.Time{}}

	dst := bytes.Buffer{}
	log := New(&dst).Encoder(NewCBOREncoder()).With().
		Str("foo", "bar").
		Object("user", u).
		Logger()

	log.Log().Msg("hello world")

	if got, want := strings.TrimRight(decodeIfBinaryToString(dst.Bytes()), "\n"), `{"foo":"bar","user":{"name":"John","age":35,"created":"0001-01-01T00:00:00Z"},"message":"hello world"}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestContext_Interface(t *testing.T) {
	obj := struct {
		Name string `json:"name"`
	}{
		Name: "john",
	}

	dst := bytes.Buffer{}
	log := New(&dst).Encoder(NewCBOREncoder()).With().
		Str("foo", "bar").
		Interface("obj", obj).
		Logger()

	log.Log().Msg("hello world")

	if got, want := strings.TrimRight(decodeIfBinaryToString(dst.Bytes()), "\n"), `{"foo":"bar","obj":{"name":"john"},"message":"hello world"}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestContext_Dur(t *testing.T) {
	d := time.Duration(10 * time.Second)

	dst := bytes.Buffer{}
	log := New(&dst).Encoder(NewCBOREncoder()).With().
		Str("foo", "bar").
		Dur("dur", d).
		Logger()

	log.Log().Msg("hello world")

	if got, want := strings.TrimRight(decodeIfBinaryToString(dst.Bytes()), "\n"), `{"foo":"bar","dur":10000,"message":"hello world"}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestContext_Durs(t *testing.T) {
	d := []time.Duration{
		time.Duration(10 * time.Second),
		time.Duration(20 * time.Second),
	}

	dst := bytes.Buffer{}
	log := New(&dst).Encoder(NewCBOREncoder()).With().
		Str("foo", "bar").
		Durs("durs", d).
		Logger()

	log.Log().Msg("hello world")

	if got, want := strings.TrimRight(decodeIfBinaryToString(dst.Bytes()), "\n"), `{"foo":"bar","durs":[10000,20000],"message":"hello world"}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestContext_Fields_map(t *testing.T) {
	fields := map[string]interface{}{
		"bar": "baz",
		"n":   1,
	}

	dst := bytes.Buffer{}
	log := New(&dst).Encoder(NewCBOREncoder()).With().
		Str("foo", "bar").
		Fields(fields).
		Logger()

	log.Log().Msg("hello world")

	if got, want := strings.TrimRight(decodeIfBinaryToString(dst.Bytes()), "\n"), `{"foo":"bar","bar":"baz","n":1,"message":"hello world"}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestContext_Fields_slice(t *testing.T) {
	fields := []interface{}{
		"bar", "baz",
		"n", 1,
	}

	dst := bytes.Buffer{}
	log := New(&dst).Encoder(NewCBOREncoder()).With().
		Str("foo", "bar").
		Fields(fields).
		Logger()

	log.Log().Msg("hello world")

	if got, want := strings.TrimRight(decodeIfBinaryToString(dst.Bytes()), "\n"), `{"foo":"bar","bar":"baz","n":1,"message":"hello world"}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestContext_IPAddr(t *testing.T) {
	ipV4 := net.IP{192, 168, 0, 1}
	ipV6 := net.IP{0x20, 0x01, 0x0d, 0xb8, 0x85, 0xa3, 0x00, 0x00, 0x00, 0x00, 0x8a, 0x2e, 0x03, 0x70, 0x73, 0x34}

	dst := bytes.Buffer{}
	log := New(&dst).Encoder(NewCBOREncoder()).With().
		Str("foo", "bar").
		IPAddr("v4", ipV4).
		IPAddr("v6", ipV6).
		Logger()

	log.Log().Msg("hello world")

	if got, want := strings.TrimRight(decodeIfBinaryToString(dst.Bytes()), "\n"), `{"foo":"bar","v4":"192.168.0.1","v6":"2001:db8:85a3::8a2e:370:7334","message":"hello world"}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
func TestContext_IPPrefix(t *testing.T) {
	pfxV4 := net.IPNet{IP: net.IP{192, 168, 0, 100}, Mask: net.CIDRMask(24, 32)}
	pfxV6 := net.IPNet{IP: net.IP{0x20, 0x01, 0x0d, 0xb8, 0x85, 0xa3, 0x00, 0x00, 0x00, 0x00, 0x8a, 0x2e, 0x03, 0x70, 0x73, 0x00}, Mask: net.CIDRMask(64, 128)}

	dst := bytes.Buffer{}
	log := New(&dst).Encoder(NewCBOREncoder()).With().
		Str("foo", "bar").
		IPPrefix("v4", pfxV4).
		IPPrefix("v6", pfxV6).
		Logger()

	log.Log().Msg("hello world")

	if got, want := strings.TrimRight(decodeIfBinaryToString(dst.Bytes()), "\n"), `{"foo":"bar","v4":"192.168.0.100/24","v6":"2001:db8:85a3::8a2e:370:7300/64","message":"hello world"}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
func TestContext_MACAddr(t *testing.T) {
	mac := net.HardwareAddr{0x12, 0x34, 0x56, 0x78, 0x90, 0xab}

	dst := bytes.Buffer{}
	log := New(&dst).Encoder(NewCBOREncoder()).With().
		Str("foo", "bar").
		MACAddr("mac", mac).
		Logger()

	log.Log().Msg("hello world")

	if got, want := strings.TrimRight(decodeIfBinaryToString(dst.Bytes()), "\n"), `{"foo":"bar","mac":"12:34:56:78:90:ab","message":"hello world"}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
