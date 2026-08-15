package zero

import (
	"bytes"
	"fmt"
	"regexp"
	"testing"

	"github.com/pkg/errors"
)

func TestLogStack(t *testing.T) {
	ErrorStackMarshaler = MarshalStack

	out := &bytes.Buffer{}
	log := New(out)

	err := fmt.Errorf("from error: %w", errors.New("error message"))
	log.Log().Stack().Err(err).Msg("")

	got := out.String()
	want := `\{"stack":\[\{"func":"TestLogStack","line":"18","source":"stacktrace_test.go"\},.*\],"error":"from error: error message"\}\n`
	if ok, _ := regexp.MatchString(want, got); !ok {
		t.Errorf("invalid log output:\ngot:  %v\nwant: %v", got, want)
	}
}

func TestLogStackFields(t *testing.T) {
	ErrorStackMarshaler = MarshalStack

	out := &bytes.Buffer{}
	log := New(out)

	err := fmt.Errorf("from error: %w", errors.New("error message"))
	log.Log().Stack().Fields([]interface{}{"error", err}).Msg("")

	got := out.String()
	want := `\{"error":"from error: error message","stack":\[\{"func":"TestLogStackFields","line":"34","source":"stacktrace_test.go"\},.*\]\}\n`
	if ok, _ := regexp.MatchString(want, got); !ok {
		t.Errorf("invalid log output:\ngot:  %v\nwant: %v", got, want)
	}
}

func TestLogStackFromContext(t *testing.T) {
	ErrorStackMarshaler = MarshalStack

	out := &bytes.Buffer{}
	log := New(out).With().Stack().Logger() // calling Stack() on log context instead of event

	err := fmt.Errorf("from error: %w", errors.New("error message"))
	log.Log().Err(err).Msg("") // not explicitly calling Stack()

	got := out.String()
	want := `\{"stack":\[\{"func":"TestLogStackFromContext","line":"50","source":"stacktrace_test.go"\},.*\],"error":"from error: error message"\}\n`
	if ok, _ := regexp.MatchString(want, got); !ok {
		t.Errorf("invalid log output:\ngot:  %v\nwant: %v", got, want)
	}
}

func TestLogStackFromContextWith(t *testing.T) {
	ErrorStackMarshaler = MarshalStack

	err := fmt.Errorf("from error: %w", errors.New("error message"))
	out := &bytes.Buffer{}
	log := New(out).With().Stack().Err(err).Logger() // calling Stack() on log context instead of event

	log.Error().Msg("")

	got := out.String()
	want := `\{"level":"error","stack":\[\{"func":"TestLogStackFromContextWith","line":"63","source":"stacktrace_test.go"\},.*\],"error":"from error: error message"\}\n`
	if ok, _ := regexp.MatchString(want, got); !ok {
		t.Errorf("invalid log output:\ngot:  %v\nwant: %v", got, want)
	}
}

func BenchmarkLogStack(b *testing.B) {
	ErrorStackMarshaler = MarshalStack
	out := &bytes.Buffer{}
	log := New(out)
	err := fmt.Errorf("from error: %w", errors.New("error message"))
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		log.Log().Stack().Err(err).Msg("")
		out.Reset()
	}
}

func TestMarshalStackEdges(t *testing.T) {
	ErrorStackMarshaler = MarshalStack

	if got := MarshalStack(nil); got != nil {
		t.Errorf("MarshalStack(nil) = %v, want nil", got)
	}

	// A plain error without a stack trace and without Unwrap.
	if got := MarshalStack(fmt.Errorf("plain error")); got != nil {
		t.Errorf("MarshalStack(plain) = %v, want nil", got)
	}

	// An unwrap chain that never reaches a stack tracer.
	wrapped := fmt.Errorf("wrap: %w", fmt.Errorf("inner"))
	if got := MarshalStack(wrapped); got != nil {
		t.Errorf("MarshalStack(wrapped) = %v, want nil", got)
	}
}

func TestStateFormatter(t *testing.T) {
	s := &state{}
	if w, ok := s.Width(); w != 0 || ok {
		t.Errorf("Width() = %d, %v; want 0, false", w, ok)
	}
	if p, ok := s.Precision(); p != 0 || ok {
		t.Errorf("Precision() = %d, %v; want 0, false", p, ok)
	}
	if s.Flag('+') {
		t.Error("Flag(+) = true, want false")
	}
	b := []byte("hello")
	if n, err := s.Write(b); n != len(b) || err != nil {
		t.Errorf("Write() = %d, %v; want %d, nil", n, err, len(b))
	}
	if got := string(s.b); got != "hello" {
		t.Errorf("state.b = %q, want %q", got, "hello")
	}
}
