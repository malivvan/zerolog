package zero_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"testing"
	"time"

	"github.com/malivvan/zero"
	"github.com/malivvan/zero/internal/cbor"
)

func newSlogLogger(buf *bytes.Buffer) *slog.Logger {
	zl := zero.New(buf)
	return slog.New(zero.NewSlogHandler(zl))
}

// decodeOutput converts the buffer contents to a JSON string,
// handling CBOR-encoded output produced by a CBOR encoder.
func decodeOutput(buf *bytes.Buffer) string {
	p := buf.Bytes()
	if len(p) == 0 || p[0] < 0x7F {
		return buf.String()
	}
	return cbor.DecodeObjectToStr(p) + "\n"
}

func decodeJSON(t *testing.T, buf *bytes.Buffer) map[string]interface{} {
	t.Helper()
	var m map[string]interface{}
	s := decodeOutput(buf)
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		t.Fatalf("failed to decode JSON %q: %v", s, err)
	}
	return m
}

func TestSlogHandler_BasicInfo(t *testing.T) {
	var buf bytes.Buffer
	logger := newSlogLogger(&buf)

	logger.Info("hello world")

	m := decodeJSON(t, &buf)
	if m[zero.LevelFieldName] != "info" {
		t.Errorf("expected level info, got %v", m[zero.LevelFieldName])
	}
	if m[zero.MessageFieldName] != "hello world" {
		t.Errorf("expected message 'hello world', got %v", m[zero.MessageFieldName])
	}
}

func TestSlogHandler_Debug(t *testing.T) {
	var buf bytes.Buffer
	zl := zero.New(&buf).Level(zero.DebugLevel)
	logger := slog.New(zero.NewSlogHandler(zl))

	logger.Debug("debug msg")

	m := decodeJSON(t, &buf)
	if m[zero.LevelFieldName] != "debug" {
		t.Errorf("expected level debug, got %v", m[zero.LevelFieldName])
	}
	if m[zero.MessageFieldName] != "debug msg" {
		t.Errorf("expected message 'debug msg', got %v", m[zero.MessageFieldName])
	}
}

func TestSlogHandler_Warn(t *testing.T) {
	var buf bytes.Buffer
	logger := newSlogLogger(&buf)

	logger.Warn("warn msg")

	m := decodeJSON(t, &buf)
	if m[zero.LevelFieldName] != "warn" {
		t.Errorf("expected level warn, got %v", m[zero.LevelFieldName])
	}
}

func TestSlogHandler_Error(t *testing.T) {
	var buf bytes.Buffer
	logger := newSlogLogger(&buf)

	logger.Error("error msg")

	m := decodeJSON(t, &buf)
	if m[zero.LevelFieldName] != "error" {
		t.Errorf("expected level error, got %v", m[zero.LevelFieldName])
	}
}

func TestSlogHandler_WithStringAttr(t *testing.T) {
	var buf bytes.Buffer
	logger := newSlogLogger(&buf)

	logger.Info("test", "key", "value")

	m := decodeJSON(t, &buf)
	if m["key"] != "value" {
		t.Errorf("expected key=value, got %v", m["key"])
	}
}

func TestSlogHandler_WithIntAttr(t *testing.T) {
	var buf bytes.Buffer
	logger := newSlogLogger(&buf)

	logger.Info("test", slog.Int("count", 42))

	m := decodeJSON(t, &buf)
	if m["count"] != float64(42) {
		t.Errorf("expected count=42, got %v", m["count"])
	}
}

func TestSlogHandler_WithBoolAttr(t *testing.T) {
	var buf bytes.Buffer
	logger := newSlogLogger(&buf)

	logger.Info("test", slog.Bool("flag", true))

	m := decodeJSON(t, &buf)
	if m["flag"] != true {
		t.Errorf("expected flag=true, got %v", m["flag"])
	}
}

func TestSlogHandler_WithFloat64Attr(t *testing.T) {
	var buf bytes.Buffer
	logger := newSlogLogger(&buf)

	logger.Info("test", slog.Float64("pi", 3.14))

	m := decodeJSON(t, &buf)
	if m["pi"] != 3.14 {
		t.Errorf("expected pi=3.14, got %v", m["pi"])
	}
}

func TestSlogHandler_WithTimeAttr(t *testing.T) {
	var buf bytes.Buffer
	logger := newSlogLogger(&buf)

	ts := time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC)
	logger.Info("test", slog.Time("created", ts))

	m := decodeJSON(t, &buf)
	if m["created"] == nil {
		t.Error("expected created field to be present")
	}
}

func TestSlogHandler_WithDurationAttr(t *testing.T) {
	var buf bytes.Buffer
	logger := newSlogLogger(&buf)

	logger.Info("test", slog.Duration("elapsed", 5*time.Second))

	m := decodeJSON(t, &buf)
	if m["elapsed"] == nil {
		t.Error("expected elapsed field to be present")
	}
}

func TestSlogHandler_WithErrorAttr(t *testing.T) {
	var buf bytes.Buffer
	logger := newSlogLogger(&buf)

	logger.Info("test", slog.Any("err", errors.New("something failed")))

	m := decodeJSON(t, &buf)
	if m["err"] != "something failed" {
		t.Errorf("expected err='something failed', got %v", m["err"])
	}
}

func TestSlogHandler_WithAttrs(t *testing.T) {
	var buf bytes.Buffer
	zl := zero.New(&buf)
	handler := zero.NewSlogHandler(zl)

	child := handler.WithAttrs([]slog.Attr{
		slog.String("component", "auth"),
		slog.Int("version", 2),
	})
	logger := slog.New(child)

	logger.Info("request handled")

	m := decodeJSON(t, &buf)
	if m["component"] != "auth" {
		t.Errorf("expected component=auth, got %v", m["component"])
	}
	if m["version"] != float64(2) {
		t.Errorf("expected version=2, got %v", m["version"])
	}
	if m[zero.MessageFieldName] != "request handled" {
		t.Errorf("expected message 'request handled', got %v", m[zero.MessageFieldName])
	}
}

func TestSlogHandler_WithAttrsEmpty(t *testing.T) {
	var buf bytes.Buffer
	zl := zero.New(&buf)
	handler := zero.NewSlogHandler(zl)

	// WithAttrs with empty slice should return same handler
	child := handler.WithAttrs(nil)
	if child != handler {
		t.Error("expected WithAttrs(nil) to return same handler")
	}
}

func TestSlogHandler_WithGroup(t *testing.T) {
	var buf bytes.Buffer
	zl := zero.New(&buf)
	handler := zero.NewSlogHandler(zl)

	child := handler.WithGroup("request")
	logger := slog.New(child)

	logger.Info("handled", "method", "GET", "status", 200)

	m := decodeJSON(t, &buf)
	if m["request.method"] != "GET" {
		t.Errorf("expected request.method=GET, got %v", m["request.method"])
	}
	if m["request.status"] != float64(200) {
		t.Errorf("expected request.status=200, got %v", m["request.status"])
	}
}

func TestSlogHandler_WithGroupEmpty(t *testing.T) {
	var buf bytes.Buffer
	zl := zero.New(&buf)
	handler := zero.NewSlogHandler(zl)

	// WithGroup with empty name should return same handler
	child := handler.WithGroup("")
	if child != handler {
		t.Error("expected WithGroup('') to return same handler")
	}
}

func TestSlogHandler_WithNestedGroups(t *testing.T) {
	var buf bytes.Buffer
	zl := zero.New(&buf)
	handler := zero.NewSlogHandler(zl)

	child := handler.WithGroup("http").WithGroup("request")
	logger := slog.New(child)

	logger.Info("handled", "method", "POST")

	m := decodeJSON(t, &buf)
	if m["http.request.method"] != "POST" {
		t.Errorf("expected http.request.method=POST, got %v", m["http.request.method"])
	}
}

func TestSlogHandler_WithGroupAndAttrs(t *testing.T) {
	var buf bytes.Buffer
	zl := zero.New(&buf)
	handler := zero.NewSlogHandler(zl)

	child := handler.WithGroup("server").WithAttrs([]slog.Attr{
		slog.String("host", "localhost"),
	})
	logger := slog.New(child)

	logger.Info("started", "port", 8080)

	m := decodeJSON(t, &buf)
	if m["server.host"] != "localhost" {
		t.Errorf("expected server.host=localhost, got %v", m["server.host"])
	}
	if m["server.port"] != float64(8080) {
		t.Errorf("expected server.port=8080, got %v", m["server.port"])
	}
}

func TestSlogHandler_GroupAttrInRecord(t *testing.T) {
	var buf bytes.Buffer
	logger := newSlogLogger(&buf)

	logger.Info("test", slog.Group("user",
		slog.String("name", "alice"),
		slog.Int("age", 30),
	))

	m := decodeJSON(t, &buf)
	if m["user.name"] != "alice" {
		t.Errorf("expected user.name=alice, got %v", m["user.name"])
	}
	if m["user.age"] != float64(30) {
		t.Errorf("expected user.age=30, got %v", m["user.age"])
	}
}

func TestSlogHandler_LevelFiltering(t *testing.T) {
	var buf bytes.Buffer
	zl := zero.New(&buf).Level(zero.WarnLevel)
	handler := zero.NewSlogHandler(zl)

	// Debug should be filtered
	if handler.Enabled(nil, slog.LevelDebug) {
		t.Error("expected debug to be filtered at warn level")
	}
	// Info should be filtered
	if handler.Enabled(nil, slog.LevelInfo) {
		t.Error("expected info to be filtered at warn level")
	}
	// Warn should pass
	if !handler.Enabled(nil, slog.LevelWarn) {
		t.Error("expected warn to be enabled at warn level")
	}
	// Error should pass
	if !handler.Enabled(nil, slog.LevelError) {
		t.Error("expected error to be enabled at warn level")
	}
}

func TestSlogHandler_FilteredMessageNotWritten(t *testing.T) {
	var buf bytes.Buffer
	zl := zero.New(&buf).Level(zero.ErrorLevel)
	logger := slog.New(zero.NewSlogHandler(zl))

	logger.Info("should not appear")

	if buf.Len() != 0 {
		t.Errorf("expected no output for filtered message, got %q", buf.String())
	}
}

func TestSlogHandler_MultipleAttrs(t *testing.T) {
	var buf bytes.Buffer
	logger := newSlogLogger(&buf)

	logger.Info("multi",
		slog.String("a", "1"),
		slog.Int("b", 2),
		slog.Bool("c", true),
		slog.Float64("d", 3.5),
	)

	m := decodeJSON(t, &buf)
	if m["a"] != "1" {
		t.Errorf("expected a=1, got %v", m["a"])
	}
	if m["b"] != float64(2) {
		t.Errorf("expected b=2, got %v", m["b"])
	}
	if m["c"] != true {
		t.Errorf("expected c=true, got %v", m["c"])
	}
	if m["d"] != 3.5 {
		t.Errorf("expected d=3.5, got %v", m["d"])
	}
}

func TestSlogHandler_LogValuer(t *testing.T) {
	var buf bytes.Buffer
	logger := newSlogLogger(&buf)

	logger.Info("test", "addr", testLogValuer{host: "example.com", port: 443})

	m := decodeJSON(t, &buf)
	// LogValuer resolves to a group
	if m["addr.host"] != "example.com" {
		t.Errorf("expected addr.host=example.com, got %v", m["addr.host"])
	}
	if m["addr.port"] != float64(443) {
		t.Errorf("expected addr.port=443, got %v", m["addr.port"])
	}
}

type testLogValuer struct {
	host string
	port int
}

func (v testLogValuer) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("host", v.host),
		slog.Int("port", v.port),
	)
}

func TestSlogHandler_WithAttrsImmutability(t *testing.T) {
	var buf1, buf2 bytes.Buffer
	zl1 := zero.New(&buf1)
	zl2 := zero.New(&buf2)

	handler := zero.NewSlogHandler(zl1)
	child1 := handler.WithAttrs([]slog.Attr{slog.String("from", "child1")})
	_ = zero.NewSlogHandler(zl2).WithAttrs([]slog.Attr{slog.String("from", "child2")})

	slog.New(child1).Info("test")

	m := decodeJSON(t, &buf1)
	if m["from"] != "child1" {
		t.Errorf("expected from=child1, got %v", m["from"])
	}
}

func TestSlogHandler_LevelMapping(t *testing.T) {
	tests := []struct {
		slogLevel slog.Level
		wantLevel string
	}{
		{slog.LevelDebug - 4, "trace"},
		{slog.LevelDebug, "debug"},
		{slog.LevelInfo, "info"},
		{slog.LevelWarn, "warn"},
		{slog.LevelError, "error"},
	}

	for _, tt := range tests {
		var buf bytes.Buffer
		zl := zero.New(&buf).Level(zero.TraceLevel)
		logger := slog.New(zero.NewSlogHandler(zl))

		logger.Log(nil, tt.slogLevel, "test")

		m := decodeJSON(t, &buf)
		if m[zero.LevelFieldName] != tt.wantLevel {
			t.Errorf("slog level %d: expected zero level %q, got %q",
				tt.slogLevel, tt.wantLevel, m[zero.LevelFieldName])
		}
		buf.Reset()
	}
}

func TestSlogHandler_EmptyMessage(t *testing.T) {
	var buf bytes.Buffer
	logger := newSlogLogger(&buf)

	logger.Info("", "key", "val")

	m := decodeJSON(t, &buf)
	if m["key"] != "val" {
		t.Errorf("expected key=val, got %v", m["key"])
	}
}

func TestSlogHandler_WithContext(t *testing.T) {
	var buf bytes.Buffer
	zl := zero.New(&buf).With().Str("service", "api").Logger()
	logger := slog.New(zero.NewSlogHandler(zl))

	logger.Info("request")

	m := decodeJSON(t, &buf)
	if m["service"] != "api" {
		t.Errorf("expected service=api, got %v", m["service"])
	}
	if m[zero.MessageFieldName] != "request" {
		t.Errorf("expected message 'request', got %v", m[zero.MessageFieldName])
	}
}

func TestSlogHandler_EnabledRespectsGlobalLevel(t *testing.T) {
	var buf bytes.Buffer
	zl := zero.New(&buf).Level(zero.DebugLevel)
	handler := zero.NewSlogHandler(zl)

	// Logger level is debug, so info should be enabled
	if !handler.Enabled(nil, slog.LevelInfo) {
		t.Fatal("expected info to be enabled before setting global level")
	}

	// Set global level to error
	zero.SetGlobalLevel(zero.ErrorLevel)
	defer zero.SetGlobalLevel(zero.TraceLevel)

	// Now info should be disabled even though logger level allows it
	if handler.Enabled(nil, slog.LevelInfo) {
		t.Error("expected info to be disabled when GlobalLevel is error")
	}
	// Error should still be enabled
	if !handler.Enabled(nil, slog.LevelError) {
		t.Error("expected error to be enabled when GlobalLevel is error")
	}
}

func TestSlogHandler_EnabledNilWriter(t *testing.T) {
	zl := zero.Nop()
	handler := zero.NewSlogHandler(zl)

	if handler.Enabled(nil, slog.LevelError) {
		t.Error("expected disabled for nop logger")
	}
}

func TestSlogHandler_HandlePropagatesContext(t *testing.T) {
	var buf bytes.Buffer
	type ctxKey struct{}
	ctx := context.WithValue(context.Background(), ctxKey{}, "test-value")

	var gotCtx context.Context
	hook := zero.HookFunc(func(e *zero.Event, level zero.Level, msg string) {
		gotCtx = e.GetCtx()
	})

	zl := zero.New(&buf).Hook(hook)
	handler := zero.NewSlogHandler(zl)

	record := slog.NewRecord(time.Now(), slog.LevelInfo, "test", 0)
	_ = handler.Handle(ctx, record)

	if gotCtx == nil {
		t.Fatal("expected context to be propagated to event")
	}
	if gotCtx.Value(ctxKey{}) != "test-value" {
		t.Error("expected context value to be preserved")
	}
}

func TestSlogHandler_NoDuplicateTimestamp(t *testing.T) {
	var buf bytes.Buffer
	// Create logger with Timestamp() hook - this adds "time" automatically
	zl := zero.New(&buf).With().Timestamp().Logger()
	handler := zero.NewSlogHandler(zl)

	record := slog.NewRecord(time.Now(), slog.LevelInfo, "test", 0)
	_ = handler.Handle(context.Background(), record)

	output := decodeOutput(&buf)
	// Count occurrences of the timestamp field name - should appear exactly once
	count := 0
	for i := 0; i < len(output); i++ {
		if i+4 <= len(output) && output[i:i+4] == "time" {
			count++
		}
	}
	if count > 1 {
		t.Errorf("expected at most 1 timestamp field, got %d in output: %s", count, output)
	}
}

func TestSlogHandler_TimestampWithoutHook(t *testing.T) {
	var buf bytes.Buffer
	// Logger without Timestamp() hook - Handle should add the timestamp
	zl := zero.New(&buf)
	handler := zero.NewSlogHandler(zl)

	ts := time.Date(2024, 6, 15, 12, 0, 0, 0, time.UTC)
	record := slog.NewRecord(ts, slog.LevelInfo, "test", 0)
	_ = handler.Handle(context.Background(), record)

	m := decodeJSON(t, &buf)
	if m[zero.TimestampFieldName] == nil {
		t.Error("expected timestamp field when logger has no timestamp hook")
	}
}

func TestSlogHandler_AttrKinds(t *testing.T) {
	var buf bytes.Buffer
	logger := newSlogLogger(&buf)

	logger.Info("msg",
		slog.Uint64("u", 42),
		slog.Float64("f", 1.5),
		slog.Bool("b", true),
		slog.Duration("d", time.Second),
		slog.Time("tm", time.Unix(0, 0).UTC()),
		slog.Any("err", errors.New("boom")),
		slog.Any("dur", 2*time.Second),
		slog.Any("tm2", time.Unix(1, 0).UTC()),
		slog.Any("raw", []byte("bb")),
		slog.Any("obj", struct{ A string }{"x"}),
		slog.String("", "empty-key"),
		slog.Group("g"),
	)

	m := decodeJSON(t, &buf)
	wants := map[string]interface{}{
		"u":         float64(42),
		"f":         1.5,
		"b":         true,
		"d":         float64(1000),
		"tm":        float64(0),
		"err":       "boom",
		"dur":       float64(2000),
		"tm2":       float64(1),
		"raw":       "bb",
		"obj":       map[string]interface{}{"A": "x"},
		"empty-key": "empty-key",
	}
	for k, want := range wants {
		if k == "empty-key" {
			if _, ok := m[k]; ok {
				t.Errorf("empty key should be skipped, got %v", m[k])
			}
			continue
		}
		got, ok := m[k]
		if !ok {
			t.Errorf("missing field %q in %v", k, m)
			continue
		}
		if fmt.Sprintf("%v", got) != fmt.Sprintf("%v", want) {
			t.Errorf("field %q = %v, want %v", k, got, want)
		}
	}
}

func TestSlogHandler_HandleDisabledLogger(t *testing.T) {
	var buf bytes.Buffer
	zl := zero.New(&buf).Level(zero.ErrorLevel)
	h := zero.NewSlogHandler(zl)
	logger := slog.New(h)

	// The info record is filtered by the logger level: Handle is a no-op.
	logger.Info("filtered")
	if buf.Len() != 0 {
		t.Errorf("expected no output, got %q", buf.String())
	}

	// Enabled reports false for levels below the logger level.
	if h.Enabled(context.Background(), slog.LevelInfo) {
		t.Error("Enabled(Info) should be false for an ErrorLevel logger")
	}
	if !h.Enabled(context.Background(), slog.LevelError) {
		t.Error("Enabled(Error) should be true for an ErrorLevel logger")
	}
}

func TestSlogHandler_CloneWithAttrs(t *testing.T) {
	var buf bytes.Buffer
	zl := zero.New(&buf)
	handler := zero.NewSlogHandler(zl)

	// WithGroup clones a handler that already carries attrs, exercising
	// the attrs-copy path of clone.
	child := handler.WithAttrs([]slog.Attr{slog.String("a", "1")}).WithGroup("g")
	logger := slog.New(child)

	logger.Info("msg", "b", "2")

	m := decodeJSON(t, &buf)
	if m["g.a"] != "1" || m["g.b"] != "2" {
		t.Errorf("unexpected output %v", m)
	}
}

func TestSlogHandler_GroupWithEmptyKey(t *testing.T) {
	var buf bytes.Buffer
	zl := zero.New(&buf)
	handler := zero.NewSlogHandler(zl).WithGroup("g")
	logger := slog.New(handler)

	// A group attr with an empty key inside an existing group joins the
	// prefix with the empty key.
	logger.Info("msg", slog.Group("", slog.String("inner", "v")))

	m := decodeJSON(t, &buf)
	if m["g.inner"] != "v" {
		t.Errorf("expected g.inner=v, got %v", m)
	}
}

func TestSlogHandler_EnabledZeroLogger(t *testing.T) {
	// A zero-value Logger has no writer: Enabled must report false.
	var zl zero.Logger
	h := zero.NewSlogHandler(zl)
	if h.Enabled(context.Background(), slog.LevelError) {
		t.Error("Enabled should be false for a logger without a writer")
	}
}

func TestSlogHandler_HandleDirectDisabled(t *testing.T) {
	// Calling Handle directly (bypassing slog's Enabled check) with a
	// record below the logger level is a no-op.
	var buf bytes.Buffer
	zl := zero.New(&buf).Level(zero.ErrorLevel)
	h := zero.NewSlogHandler(zl)

	rec := slog.NewRecord(time.Now(), slog.LevelInfo, "filtered", 0)
	if err := h.Handle(context.Background(), rec); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if buf.Len() != 0 {
		t.Errorf("expected no output, got %q", buf.String())
	}
}
