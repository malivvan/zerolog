package zero

import (
	"bytes"
	"context"
	"io"
	"testing"
)

type contextKeyType int

var contextKey contextKeyType

var (
	levelNameHook = HookFunc(func(e *Event, level Level, msg string) {
		levelName := level.String()
		if level == NoLevel {
			levelName = "nolevel"
		}
		e.Str("level_name", levelName)
	})
	simpleHook = HookFunc(func(e *Event, level Level, msg string) {
		e.Bool("has_level", level != NoLevel)
		e.Str("test", "logged")
	})
	copyHook = HookFunc(func(e *Event, level Level, msg string) {
		hasLevel := level != NoLevel
		e.Bool("copy_has_level", hasLevel)
		if hasLevel {
			e.Str("copy_level", level.String())
		}
		e.Str("copy_msg", msg)
	})
	nopHook = HookFunc(func(e *Event, level Level, message string) {
	})
	discardHook = HookFunc(func(e *Event, level Level, message string) {
		e.Discard()
	})
	contextHook = HookFunc(func(e *Event, level Level, message string) {
		contextData, ok := e.GetCtx().Value(contextKey).(string)
		if ok {
			e.Str("context-data", contextData)
		}
	})
)

func TestHook(t *testing.T) {
	tests := []struct {
		name string
		want string
		test func(log Logger, out *bytes.Buffer)
	}{
		{"Message", `{"M":"test message"}` + "\n", func(log Logger, out *bytes.Buffer) {
			log = log.Hook()
			log.Log().Msg("test message")
		}},
		{"Message", `{"level_name":"nolevel","M":"test message"}` + "\n", func(log Logger, out *bytes.Buffer) {
			log = log.Hook(levelNameHook)
			log.Log().Msg("test message")
		}},
		{"NoLevel", `{"level_name":"nolevel"}` + "\n", func(log Logger, out *bytes.Buffer) {
			log = log.Hook(levelNameHook)
			log.Log().Msg("")
		}},
		{"Print", `{"L":"debug","level_name":"debug"}` + "\n", func(log Logger, out *bytes.Buffer) {
			log = log.Hook(levelNameHook)
			log.Print("")
		}},
		{"Error", `{"L":"error","level_name":"error"}` + "\n", func(log Logger, out *bytes.Buffer) {
			log = log.Hook(levelNameHook)
			log.Error().Msg("")
		}},
		{"Copy/1", `{"copy_has_level":false,"copy_msg":""}` + "\n", func(log Logger, out *bytes.Buffer) {
			log = log.Hook(copyHook)
			log.Log().Msg("")
		}},
		{"Copy/2", `{"L":"info","copy_has_level":true,"copy_level":"info","copy_msg":"a message","M":"a message"}` + "\n", func(log Logger, out *bytes.Buffer) {
			log = log.Hook(copyHook)
			log.Info().Msg("a message")
		}},
		{"Multi", `{"L":"error","level_name":"error","has_level":true,"test":"logged"}` + "\n", func(log Logger, out *bytes.Buffer) {
			log = log.Hook(levelNameHook).Hook(simpleHook)
			log.Error().Msg("")
		}},
		{"Multi/Message", `{"L":"error","level_name":"error","has_level":true,"test":"logged","M":"a message"}` + "\n", func(log Logger, out *bytes.Buffer) {
			log = log.Hook(levelNameHook).Hook(simpleHook)
			log.Error().Msg("a message")
		}},
		{"Output/single/pre", `{"L":"error","level_name":"error"}` + "\n", func(log Logger, out *bytes.Buffer) {
			ignored := &bytes.Buffer{}
			log = New(ignored).Hook(levelNameHook).Output(out)
			log.Error().Msg("")
		}},
		{"Output/single/post", `{"L":"error","level_name":"error"}` + "\n", func(log Logger, out *bytes.Buffer) {
			ignored := &bytes.Buffer{}
			log = New(ignored).Output(out).Hook(levelNameHook)
			log.Error().Msg("")
		}},
		{"Output/multi/pre", `{"L":"error","level_name":"error","has_level":true,"test":"logged"}` + "\n", func(log Logger, out *bytes.Buffer) {
			ignored := &bytes.Buffer{}
			log = New(ignored).Hook(levelNameHook).Hook(simpleHook).Output(out)
			log.Error().Msg("")
		}},
		{"Output/multi/post", `{"L":"error","level_name":"error","has_level":true,"test":"logged"}` + "\n", func(log Logger, out *bytes.Buffer) {
			ignored := &bytes.Buffer{}
			log = New(ignored).Output(out).Hook(levelNameHook).Hook(simpleHook)
			log.Error().Msg("")
		}},
		{"Output/mixed", `{"L":"error","level_name":"error","has_level":true,"test":"logged"}` + "\n", func(log Logger, out *bytes.Buffer) {
			ignored := &bytes.Buffer{}
			log = New(ignored).Hook(levelNameHook).Output(out).Hook(simpleHook)
			log.Error().Msg("")
		}},
		{"With/single/pre", `{"L":"error","with":"pre","level_name":"error"}` + "\n", func(log Logger, out *bytes.Buffer) {
			log = log.Hook(levelNameHook).With().Str("with", "pre").Logger()
			log.Error().Msg("")
		}},
		{"With/single/post", `{"L":"error","with":"post","level_name":"error"}` + "\n", func(log Logger, out *bytes.Buffer) {
			log = log.With().Str("with", "post").Logger().Hook(levelNameHook)
			log.Error().Msg("")
		}},
		{"With/multi/pre", `{"L":"error","with":"pre","level_name":"error","has_level":true,"test":"logged"}` + "\n", func(log Logger, out *bytes.Buffer) {
			log = log.Hook(levelNameHook).Hook(simpleHook).With().Str("with", "pre").Logger()
			log.Error().Msg("")
		}},
		{"With/multi/post", `{"L":"error","with":"post","level_name":"error","has_level":true,"test":"logged"}` + "\n", func(log Logger, out *bytes.Buffer) {
			log = log.With().Str("with", "post").Logger().Hook(levelNameHook).Hook(simpleHook)
			log.Error().Msg("")
		}},
		{"With/mixed", `{"L":"error","with":"mixed","level_name":"error","has_level":true,"test":"logged"}` + "\n", func(log Logger, out *bytes.Buffer) {
			log = log.Hook(levelNameHook).With().Str("with", "mixed").Logger().Hook(simpleHook)
			log.Error().Msg("")
		}},
		{"Discard", "", func(log Logger, out *bytes.Buffer) {
			log = log.Hook(discardHook)
			log.Log().Msg("test message")
		}},
		{"Context/Background", `{"L":"info","M":"test message"}` + "\n", func(log Logger, out *bytes.Buffer) {
			log = log.Hook(contextHook)
			log.Info().Ctx(context.Background()).Msg("test message")
		}},
		{"Context/nil", `{"L":"info","M":"test message"}` + "\n", func(log Logger, out *bytes.Buffer) {
			// passing `nil` where a context is wanted is against
			// the rules, but people still do it.
			log = log.Hook(contextHook)
			log.Info().Ctx(nil).Msg("test message") // nolint
		}},
		{"Context/valid", `{"L":"info","context-data":"12345abcdef","M":"test message"}` + "\n", func(log Logger, out *bytes.Buffer) {
			ctx := context.Background()
			ctx = context.WithValue(ctx, contextKey, "12345abcdef")
			log = log.Hook(contextHook)
			log.Info().Ctx(ctx).Msg("test message")
		}},
		{"Context/With/valid", `{"L":"info","context-data":"12345abcdef","M":"test message"}` + "\n", func(log Logger, out *bytes.Buffer) {
			ctx := context.Background()
			ctx = context.WithValue(ctx, contextKey, "12345abcdef")
			log = log.Hook(contextHook)
			log = log.With().Ctx(ctx).Logger()
			log.Info().Msg("test message")
		}},
		{"None", `{"L":"error"}` + "\n", func(log Logger, out *bytes.Buffer) {
			log.Error().Msg("")
		}},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			out := &bytes.Buffer{}
			log := New(out)
			tt.test(log, out)
			if got, want := decodeIfBinaryToString(out.Bytes()), tt.want; got != want {
				t.Errorf("invalid log output:\ngot:  %v\nwant: %v", got, want)
			}
		})
	}
}

func TestLevelHook(t *testing.T) {
	var called []string

	traceHook := HookFunc(func(e *Event, level Level, msg string) {
		called = append(called, "trace")
	})
	debugHook := HookFunc(func(e *Event, level Level, msg string) {
		called = append(called, "debug")
	})
	infoHook := HookFunc(func(e *Event, level Level, msg string) {
		called = append(called, "info")
	})
	warnHook := HookFunc(func(e *Event, level Level, msg string) {
		called = append(called, "warn")
	})
	errorHook := HookFunc(func(e *Event, level Level, msg string) {
		called = append(called, "error")
	})
	fatalHook := HookFunc(func(e *Event, level Level, msg string) {
		called = append(called, "fatal")
	})
	panicHook := HookFunc(func(e *Event, level Level, msg string) {
		called = append(called, "panic")
	})
	noLevelHook := HookFunc(func(e *Event, level Level, msg string) {
		called = append(called, "nolevel")
	})

	hook := LevelHook{
		TraceHook:   traceHook,
		DebugHook:   debugHook,
		InfoHook:    infoHook,
		WarnHook:    warnHook,
		ErrorHook:   errorHook,
		FatalHook:   fatalHook,
		PanicHook:   panicHook,
		NoLevelHook: noLevelHook,
	}

	e := &Event{}

	// Test each level
	hook.Run(e, TraceLevel, "")
	if len(called) != 1 || called[0] != "trace" {
		t.Errorf("TraceLevel hook not called correctly: %v", called)
	}

	called = nil
	hook.Run(e, DebugLevel, "")
	if len(called) != 1 || called[0] != "debug" {
		t.Errorf("DebugLevel hook not called correctly: %v", called)
	}

	called = nil
	hook.Run(e, InfoLevel, "")
	if len(called) != 1 || called[0] != "info" {
		t.Errorf("InfoLevel hook not called correctly: %v", called)
	}

	called = nil
	hook.Run(e, WarnLevel, "")
	if len(called) != 1 || called[0] != "warn" {
		t.Errorf("WarnLevel hook not called correctly: %v", called)
	}

	called = nil
	hook.Run(e, ErrorLevel, "")
	if len(called) != 1 || called[0] != "error" {
		t.Errorf("ErrorLevel hook not called correctly: %v", called)
	}

	called = nil
	hook.Run(e, FatalLevel, "")
	if len(called) != 1 || called[0] != "fatal" {
		t.Errorf("FatalLevel hook not called correctly: %v", called)
	}

	called = nil
	hook.Run(e, PanicLevel, "")
	if len(called) != 1 || called[0] != "panic" {
		t.Errorf("PanicLevel hook not called correctly: %v", called)
	}

	called = nil
	hook.Run(e, NoLevel, "")
	if len(called) != 1 || called[0] != "nolevel" {
		t.Errorf("NoLevel hook not called correctly: %v", called)
	}

	// Test NewLevelHook
	_ = NewLevelHook()
}

func BenchmarkHooks(b *testing.B) {
	logger := New(io.Discard)
	b.ResetTimer()
	b.Run("Nop/Single", func(b *testing.B) {
		log := logger.Hook(nopHook)
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				log.Log().Msg("")
			}
		})
	})
	b.Run("Nop/Multi", func(b *testing.B) {
		log := logger.Hook(nopHook).Hook(nopHook)
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				log.Log().Msg("")
			}
		})
	})
	b.Run("Simple", func(b *testing.B) {
		log := logger.Hook(simpleHook)
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				log.Log().Msg("")
			}
		})
	})
}
