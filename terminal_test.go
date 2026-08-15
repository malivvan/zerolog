package zero_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/malivvan/zero"
)

func TestTerminalWriter_Default(t *testing.T) {
	var buf bytes.Buffer
	log := zero.New(zero.TerminalWriter{Out: &buf, NoColor: true})

	log.Info().Str("foo", "bar").Msg("Hello World")
	if got, want := strings.TrimSpace(buf.String()), `<nil> INF Hello World foo=bar`; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestTerminalWriter_CustomFormatters(t *testing.T) {
	var buf bytes.Buffer
	out := zero.TerminalWriter{Out: &buf, NoColor: true}
	out.FormatLevel = func(i interface{}) string { return strings.ToUpper(fmt.Sprintf("%-6s|", i)) }
	out.FormatFieldName = func(i interface{}) string { return fmt.Sprintf("%s:", i) }
	out.FormatFieldValue = func(i interface{}) string { return strings.ToUpper(fmt.Sprintf("%s", i)) }
	log := zero.New(out)

	log.Info().Str("foo", "bar").Msg("Hello World")
	if got, want := strings.TrimSpace(buf.String()), `<nil> INFO  | Hello World foo:BAR`; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestTerminalWriter_PartValueFormatter(t *testing.T) {
	var buf bytes.Buffer
	out := zero.TerminalWriter{Out: &buf, NoColor: true,
		PartsOrder:    []string{zero.LevelFieldName, "one", "two", "three", zero.MessageFieldName},
		FieldsExclude: []string{"one", "two", "three"}}
	out.FormatLevel = func(i interface{}) string { return strings.ToUpper(fmt.Sprintf("%-6s", i)) }
	out.FormatFieldName = func(i interface{}) string { return fmt.Sprintf("%s:", i) }
	out.FormatPartValueByName = func(i interface{}, s string) string {
		var ret string
		switch s {
		case "one":
			ret = strings.ToUpper(fmt.Sprintf("%s", i))
		case "two":
			ret = strings.ToLower(fmt.Sprintf("%s", i))
		case "three":
			ret = strings.ToLower(fmt.Sprintf("(%s)", i))
		}
		return ret
	}
	log := zero.New(out)

	log.Info().Str("foo", "bar").
		Str("two", "TEST_TWO").
		Str("one", "test_one").
		Str("three", "test_three").
		Msg("Hello World")
	if got, want := strings.TrimSpace(buf.String()), `INFO   TEST_ONE test_two (test_three) Hello World foo:bar`; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestNewTerminalWriter(t *testing.T) {
	var buf bytes.Buffer
	out := zero.NewTerminalWriter()
	out.Out = &buf
	out.NoColor = true // For testing purposes only
	log := zero.New(out)

	log.Debug().Str("foo", "bar").Msg("Hello World")
	if got, want := strings.TrimSpace(buf.String()), `<nil> DBG Hello World foo=bar`; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestNewTerminalWriter_CustomFormatters(t *testing.T) {
	var buf bytes.Buffer
	out := zero.NewTerminalWriter(
		func(w *zero.TerminalWriter) {
			// Customize time format
			w.TimeFormat = time.RFC822
			// Customize level formatting
			w.FormatLevel = func(i interface{}) string { return strings.ToUpper(fmt.Sprintf("[%-5s]", i)) }
		},
	)
	out.Out = &buf
	out.NoColor = true // For testing purposes only

	log := zero.New(out)

	log.Info().Str("foo", "bar").Msg("Hello World")
	if got, want := strings.TrimSpace(buf.String()), `<nil> [INFO ] Hello World foo=bar`; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestTerminalLogger(t *testing.T) {
	t.Run("Numbers", func(t *testing.T) {
		buf := &bytes.Buffer{}
		log := zero.New(zero.TerminalWriter{Out: buf, NoColor: true})
		log.Info().
			Float64("float", 1.23).
			Uint64("small", 123).
			Uint64("big", 1152921504606846976).
			Msg("msg")
		if got, want := strings.TrimSpace(buf.String()), "<nil> INF msg big=1152921504606846976 float=1.23 small=123"; got != want {
			t.Errorf("\ngot:\n%s\nwant:\n%s", got, want)
		}
	})
}

func TestTerminalWriter(t *testing.T) {
	t.Setenv("NO_COLOR", "")

	t.Run("Default field formatter", func(t *testing.T) {
		buf := &bytes.Buffer{}
		w := zero.TerminalWriter{Out: buf, NoColor: true, PartsOrder: []string{"foo"}}

		_, err := w.Write([]byte(`{"foo": "DEFAULT"}`))
		if err != nil {
			t.Errorf("Unexpected error when writing output: %s", err)
		}

		expectedOutput := "DEFAULT\n"
		actualOutput := buf.String()
		if actualOutput != expectedOutput {
			t.Errorf("Unexpected output %q, want: %q", actualOutput, expectedOutput)
		}
	})

	t.Run("Write colorized", func(t *testing.T) {
		buf := &bytes.Buffer{}
		w := zero.TerminalWriter{Out: buf, NoColor: false}

		_, err := w.Write([]byte(`{"L": "warn", "M": "Foobar"}`))
		if err != nil {
			t.Errorf("Unexpected error when writing output: %s", err)
		}

		expectedOutput := "\x1b[90m<nil>\x1b[0m \x1b[33mWRN\x1b[0m \x1b[1mFoobar\x1b[0m\n"
		actualOutput := buf.String()
		if actualOutput != expectedOutput {
			t.Errorf("Unexpected output %q, want: %q", actualOutput, expectedOutput)
		}
	})

	t.Run("NO_COLOR = true", func(t *testing.T) {
		os.Setenv("NO_COLOR", "anything")

		buf := &bytes.Buffer{}
		w := zero.TerminalWriter{Out: buf}

		_, err := w.Write([]byte(`{"L": "warn", "M": "Foobar"}`))
		if err != nil {
			t.Errorf("Unexpected error when writing output: %s", err)
		}

		expectedOutput := "<nil> WRN Foobar\n"
		actualOutput := buf.String()
		if actualOutput != expectedOutput {
			t.Errorf("Unexpected output %q, want: %q", actualOutput, expectedOutput)
		}
		os.Unsetenv("NO_COLOR")
	})

	t.Run("Write fields", func(t *testing.T) {
		buf := &bytes.Buffer{}
		w := zero.TerminalWriter{Out: buf, NoColor: true}

		of := zero.TimeFieldFormat
		defer func() { zero.TimeFieldFormat = of }()
		zero.TimeFieldFormat = time.RFC3339

		ts := time.Unix(0, 0)
		d := ts.UTC().Format(time.RFC3339)
		_, err := w.Write([]byte(`{"T": "` + d + `", "L": "debug", "M": "Foobar", "foo": "bar"}`))
		if err != nil {
			t.Errorf("Unexpected error when writing output: %s", err)
		}

		expectedOutput := ts.Format("2006-01-02 15:04:05.000") + " DBG Foobar foo=bar\n"
		actualOutput := buf.String()
		if actualOutput != expectedOutput {
			t.Errorf("Unexpected output %q, want: %q", actualOutput, expectedOutput)
		}
	})

	t.Run("Default time format has millisecond resolution", func(t *testing.T) {
		buf := &bytes.Buffer{}
		w := zero.TerminalWriter{Out: buf, NoColor: true}

		of := zero.TimeFieldFormat
		defer func() { zero.TimeFieldFormat = of }()
		zero.TimeFieldFormat = time.RFC3339

		ts := time.Unix(0, 123456789)
		d := ts.UTC().Format(time.RFC3339Nano)
		_, err := w.Write([]byte(`{"T": "` + d + `", "L": "debug", "M": "Foobar"}`))
		if err != nil {
			t.Errorf("Unexpected error when writing output: %s", err)
		}

		expectedOutput := ts.Format("2006-01-02 15:04:05.000") + " DBG Foobar\n"
		actualOutput := buf.String()
		if actualOutput != expectedOutput {
			t.Errorf("Unexpected output %q, want: %q", actualOutput, expectedOutput)
		}
	})

	t.Run("Nanosecond time format resolution", func(t *testing.T) {
		of := zero.TimeFieldFormat
		defer func() {
			zero.TimeFieldFormat = of
		}()
		zero.TimeFieldFormat = time.RFC3339Nano

		buf := &bytes.Buffer{}
		w := zero.TerminalWriter{Out: buf, TimeFormat: "2006-01-02 15:04:05.000000000", NoColor: true}

		ts := time.Unix(0, 123456789)
		d := ts.UTC().Format(time.RFC3339Nano)
		_, err := w.Write([]byte(`{"T": "` + d + `", "L": "debug", "M": "Foobar"}`))
		if err != nil {
			t.Errorf("Unexpected error when writing output: %s", err)
		}

		expectedOutput := ts.Format("2006-01-02 15:04:05.000000000") + " DBG Foobar\n"
		actualOutput := buf.String()
		if actualOutput != expectedOutput {
			t.Errorf("Unexpected output %q, want: %q", actualOutput, expectedOutput)
		}
	})

	t.Run("Unix timestamp input format", func(t *testing.T) {
		of := zero.TimeFieldFormat
		defer func() {
			zero.TimeFieldFormat = of
		}()
		zero.TimeFieldFormat = zero.TimeFormatUnix

		buf := &bytes.Buffer{}
		w := zero.TerminalWriter{Out: buf, TimeFormat: time.StampMilli, NoColor: true}

		_, err := w.Write([]byte(`{"T": 1234, "L": "debug", "M": "Foobar", "foo": "bar"}`))
		if err != nil {
			t.Errorf("Unexpected error when writing output: %s", err)
		}

		expectedOutput := time.Unix(1234, 0).Format(time.StampMilli) + " DBG Foobar foo=bar\n"
		actualOutput := buf.String()
		if actualOutput != expectedOutput {
			t.Errorf("Unexpected output %q, want: %q", actualOutput, expectedOutput)
		}
	})

	t.Run("Unix timestamp ms input format", func(t *testing.T) {
		of := zero.TimeFieldFormat
		defer func() {
			zero.TimeFieldFormat = of
		}()
		zero.TimeFieldFormat = zero.TimeFormatUnixMs

		buf := &bytes.Buffer{}
		w := zero.TerminalWriter{Out: buf, TimeFormat: time.StampMilli, NoColor: true}

		_, err := w.Write([]byte(`{"T": 1234567, "L": "debug", "M": "Foobar", "foo": "bar"}`))
		if err != nil {
			t.Errorf("Unexpected error when writing output: %s", err)
		}

		expectedOutput := time.Unix(1234, 567000000).Format(time.StampMilli) + " DBG Foobar foo=bar\n"
		actualOutput := buf.String()
		if actualOutput != expectedOutput {
			t.Errorf("Unexpected output %q, want: %q", actualOutput, expectedOutput)
		}
	})

	t.Run("Unix timestamp us input format", func(t *testing.T) {
		of := zero.TimeFieldFormat
		defer func() {
			zero.TimeFieldFormat = of
		}()
		zero.TimeFieldFormat = zero.TimeFormatUnixMicro

		buf := &bytes.Buffer{}
		w := zero.TerminalWriter{Out: buf, TimeFormat: time.StampMicro, NoColor: true}

		_, err := w.Write([]byte(`{"T": 1234567891, "L": "debug", "M": "Foobar", "foo": "bar"}`))
		if err != nil {
			t.Errorf("Unexpected error when writing output: %s", err)
		}

		expectedOutput := time.Unix(1234, 567891000).Format(time.StampMicro) + " DBG Foobar foo=bar\n"
		actualOutput := buf.String()
		if actualOutput != expectedOutput {
			t.Errorf("Unexpected output %q, want: %q", actualOutput, expectedOutput)
		}
	})

	t.Run("No message field", func(t *testing.T) {
		buf := &bytes.Buffer{}
		w := zero.TerminalWriter{Out: buf, NoColor: true}

		_, err := w.Write([]byte(`{"L": "debug", "foo": "bar"}`))
		if err != nil {
			t.Errorf("Unexpected error when writing output: %s", err)
		}

		expectedOutput := "<nil> DBG foo=bar\n"
		actualOutput := buf.String()
		if actualOutput != expectedOutput {
			t.Errorf("Unexpected output %q, want: %q", actualOutput, expectedOutput)
		}
	})

	t.Run("No level field", func(t *testing.T) {
		buf := &bytes.Buffer{}
		w := zero.TerminalWriter{Out: buf, NoColor: true}

		_, err := w.Write([]byte(`{"M": "Foobar", "foo": "bar"}`))
		if err != nil {
			t.Errorf("Unexpected error when writing output: %s", err)
		}

		expectedOutput := "<nil> ??? Foobar foo=bar\n"
		actualOutput := buf.String()
		if actualOutput != expectedOutput {
			t.Errorf("Unexpected output %q, want: %q", actualOutput, expectedOutput)
		}
	})

	t.Run("Write colorized fields", func(t *testing.T) {
		buf := &bytes.Buffer{}
		w := zero.TerminalWriter{Out: buf, NoColor: false}

		_, err := w.Write([]byte(`{"L": "warn", "M": "Foobar", "foo": "bar"}`))
		if err != nil {
			t.Errorf("Unexpected error when writing output: %s", err)
		}

		expectedOutput := "\x1b[90m<nil>\x1b[0m \x1b[33mWRN\x1b[0m \x1b[1mFoobar\x1b[0m \x1b[36mfoo=\x1b[0mbar\n"
		actualOutput := buf.String()
		if actualOutput != expectedOutput {
			t.Errorf("Unexpected output %q, want: %q", actualOutput, expectedOutput)
		}
	})

	t.Run("Write error field", func(t *testing.T) {
		buf := &bytes.Buffer{}
		w := zero.TerminalWriter{Out: buf, NoColor: true}

		of := zero.TimeFieldFormat
		defer func() { zero.TimeFieldFormat = of }()
		zero.TimeFieldFormat = time.RFC3339

		ts := time.Unix(0, 0)
		d := ts.UTC().Format(time.RFC3339)
		evt := `{"T": "` + d + `", "L": "error", "M": "Foobar", "aaa": "bbb", "E": "Error"}`
		// t.Log(evt)

		_, err := w.Write([]byte(evt))
		if err != nil {
			t.Errorf("Unexpected error when writing output: %s", err)
		}

		expectedOutput := ts.Format("2006-01-02 15:04:05.000") + " ERR Foobar E=Error aaa=bbb\n"
		actualOutput := buf.String()
		if actualOutput != expectedOutput {
			t.Errorf("Unexpected output %q, want: %q", actualOutput, expectedOutput)
		}
	})

	t.Run("Write caller field", func(t *testing.T) {
		buf := &bytes.Buffer{}
		w := zero.TerminalWriter{Out: buf, NoColor: true}

		of := zero.TimeFieldFormat
		defer func() { zero.TimeFieldFormat = of }()
		zero.TimeFieldFormat = time.RFC3339

		cwd, err := os.Getwd()
		if err != nil {
			t.Fatalf("Cannot get working directory: %s", err)
		}

		ts := time.Unix(0, 0)
		d := ts.UTC().Format(time.RFC3339)

		fields := map[string]interface{}{
			"T":    d,
			"L":   "debug",
			"M": "Foobar",
			"foo":     "bar",
			"C":  filepath.Join(cwd, "foo", "bar.go"),
		}

		evt, err := json.Marshal(fields)
		if err != nil {
			t.Fatalf("Cannot marshal fields: %s", err)
		}

		_, err = w.Write(evt)
		if err != nil {
			t.Errorf("Unexpected error when writing output: %s", err)
		}

		// Define the expected output with forward slashes
		expectedOutput := ts.Format("2006-01-02 15:04:05.000") + " DBG foo/bar.go > Foobar foo=bar\n"

		// Get the actual output and normalize path separators to forward slashes
		actualOutput := buf.String()
		actualOutput = strings.ReplaceAll(actualOutput, string(os.PathSeparator), "/")

		// Compare the normalized actual output to the expected output
		if actualOutput != expectedOutput {
			t.Errorf("Unexpected output %q, want: %q", actualOutput, expectedOutput)
		}
	})

	t.Run("Write JSON field", func(t *testing.T) {
		buf := &bytes.Buffer{}
		w := zero.TerminalWriter{Out: buf, NoColor: true}

		evt := `{"L": "debug", "M": "Foobar", "foo": [1, 2, 3], "bar": true}`
		// t.Log(evt)

		_, err := w.Write([]byte(evt))
		if err != nil {
			t.Errorf("Unexpected error when writing output: %s", err)
		}

		expectedOutput := "<nil> DBG Foobar bar=true foo=[1,2,3]\n"
		actualOutput := buf.String()
		if actualOutput != expectedOutput {
			t.Errorf("Unexpected output %q, want: %q", actualOutput, expectedOutput)
		}
	})

	t.Run("With an extra 'level' field", func(t *testing.T) {
		t.Run("malformed string", func(t *testing.T) {
			cases := []struct {
				field  string
				output string
			}{
				{"", "<nil> ??? Hello World foo=bar\n"},
				{"-", "<nil> - Hello World foo=bar\n"},
				{"1", "<nil> " + zero.FormattedLevels[1] + " Hello World foo=bar\n"},
				{"a", "<nil> A Hello World foo=bar\n"},
				{"12", "<nil> 12 Hello World foo=bar\n"},
				{"a2", "<nil> A2 Hello World foo=bar\n"},
				{"2a", "<nil> 2A Hello World foo=bar\n"},
				{"ab", "<nil> AB Hello World foo=bar\n"},
				{"12a", "<nil> 12A Hello World foo=bar\n"},
				{"a12", "<nil> A12 Hello World foo=bar\n"},
				{"abc", "<nil> ABC Hello World foo=bar\n"},
				{"123", "<nil> 123 Hello World foo=bar\n"},
				{"abcd", "<nil> ABC Hello World foo=bar\n"},
				{"1234", "<nil> 123 Hello World foo=bar\n"},
				{"123d", "<nil> 123 Hello World foo=bar\n"},
				{"01", "<nil> " + zero.FormattedLevels[1] + " Hello World foo=bar\n"},
				{"001", "<nil> " + zero.FormattedLevels[1] + " Hello World foo=bar\n"},
				{"0001", "<nil> " + zero.FormattedLevels[1] + " Hello World foo=bar\n"},
			}
			for i, c := range cases {
				c := c
				t.Run(fmt.Sprintf("case %d", i), func(t *testing.T) {
					buf := &bytes.Buffer{}
					out := zero.NewTerminalWriter()
					out.NoColor = true
					out.Out = buf

					evt := fmt.Sprintf(`{"%s": %q, "%s": "Hello World", "foo": "bar"}`+"\n",
						zero.LevelFieldName, c.field, zero.MessageFieldName)
					if _, err := out.Write([]byte(evt)); err != nil {
						t.Fatalf("unexpected write error: %v", err)
					}

					actualOutput := buf.String()
					if actualOutput != c.output {
						t.Errorf("Unexpected output %q, want: %q", actualOutput, c.output)
					}
				})
			}
		})

		t.Run("weird value", func(t *testing.T) {
			cases := []struct {
				field  interface{}
				output string
			}{
				{0, "<nil> 0 Hello World foo=bar\n"},
				{1, "<nil> 1 Hello World foo=bar\n"},
				{-1, "<nil> -1 Hello World foo=bar\n"},
				{-3, "<nil> -3 Hello World foo=bar\n"},
				{-32, "<nil> -32 Hello World foo=bar\n"},
				{-321, "<nil> -32 Hello World foo=bar\n"},
				{12, "<nil> 12 Hello World foo=bar\n"},
				{123, "<nil> 123 Hello World foo=bar\n"},
				{1234, "<nil> 123 Hello World foo=bar\n"},
			}
			for i, c := range cases {
				c := c
				t.Run(fmt.Sprintf("case %d", i), func(t *testing.T) {
					buf := &bytes.Buffer{}
					out := zero.NewTerminalWriter()
					out.NoColor = true
					out.Out = buf

					evt := fmt.Sprintf(`{"%s": %v, "%s": "Hello World", "foo": "bar"}`+"\n",
						zero.LevelFieldName, c.field, zero.MessageFieldName)
					if _, err := out.Write([]byte(evt)); err != nil {
						t.Fatalf("unexpected write error: %v", err)
					}

					actualOutput := buf.String()
					if actualOutput != c.output {
						t.Errorf("Unexpected output %q, want: %q", actualOutput, c.output)
					}
				})
			}
		})
	})
}

func TestTerminalWriterConfiguration(t *testing.T) {
	t.Run("Sets TimeFormat", func(t *testing.T) {
		buf := &bytes.Buffer{}
		w := zero.TerminalWriter{Out: buf, NoColor: true, TimeFormat: time.RFC3339}

		of := zero.TimeFieldFormat
		defer func() { zero.TimeFieldFormat = of }()
		zero.TimeFieldFormat = time.RFC3339

		ts := time.Unix(0, 0)
		d := ts.UTC().Format(time.RFC3339)
		evt := `{"T": "` + d + `", "L": "info", "M": "Foobar"}`

		_, err := w.Write([]byte(evt))
		if err != nil {
			t.Errorf("Unexpected error when writing output: %s", err)
		}

		expectedOutput := ts.Format(time.RFC3339) + " INF Foobar\n"
		actualOutput := buf.String()
		if actualOutput != expectedOutput {
			t.Errorf("Unexpected output %q, want: %q", actualOutput, expectedOutput)
		}
	})

	t.Run("Sets TimeFormat and TimeLocation", func(t *testing.T) {
		of := zero.TimeFieldFormat
		defer func() { zero.TimeFieldFormat = of }()
		zero.TimeFieldFormat = time.RFC3339

		locs := []*time.Location{time.Local, time.UTC}

		for _, location := range locs {
			buf := &bytes.Buffer{}
			w := zero.TerminalWriter{
				Out:          buf,
				NoColor:      true,
				TimeFormat:   time.RFC3339,
				TimeLocation: location,
			}

			ts := time.Unix(0, 0)
			d := ts.UTC().Format(time.RFC3339)
			evt := `{"T": "` + d + `", "L": "info", "M": "Foobar"}`

			_, err := w.Write([]byte(evt))
			if err != nil {
				t.Errorf("Unexpected error when writing output: %s", err)
			}

			expectedOutput := ts.In(location).Format(time.RFC3339) + " INF Foobar\n"
			actualOutput := buf.String()
			if actualOutput != expectedOutput {
				t.Errorf("Unexpected output %q, want: %q (location=%s)", actualOutput, expectedOutput, location)
			}
		}
	})

	t.Run("Sets PartsOrder", func(t *testing.T) {
		buf := &bytes.Buffer{}
		w := zero.TerminalWriter{Out: buf, NoColor: true, PartsOrder: []string{zero.MessageFieldName, zero.LevelFieldName}}

		evt := `{"L": "info", "M": "Foobar"}`
		_, err := w.Write([]byte(evt))
		if err != nil {
			t.Errorf("Unexpected error when writing output: %s", err)
		}

		expectedOutput := "Foobar INF\n"
		actualOutput := buf.String()
		if actualOutput != expectedOutput {
			t.Errorf("Unexpected output %q, want: %q", actualOutput, expectedOutput)
		}
	})

	t.Run("Sets PartsExclude", func(t *testing.T) {
		buf := &bytes.Buffer{}
		w := zero.TerminalWriter{Out: buf, NoColor: true, PartsExclude: []string{zero.TimestampFieldName}}

		of := zero.TimeFieldFormat
		defer func() { zero.TimeFieldFormat = of }()
		zero.TimeFieldFormat = time.RFC3339

		d := time.Unix(0, 0).UTC().Format(time.RFC3339)
		evt := `{"T": "` + d + `", "L": "info", "M": "Foobar"}`
		_, err := w.Write([]byte(evt))
		if err != nil {
			t.Errorf("Unexpected error when writing output: %s", err)
		}

		expectedOutput := "INF Foobar\n"
		actualOutput := buf.String()
		if actualOutput != expectedOutput {
			t.Errorf("Unexpected output %q, want: %q", actualOutput, expectedOutput)
		}
	})

	t.Run("Sets FieldsOrder", func(t *testing.T) {
		buf := &bytes.Buffer{}
		w := zero.TerminalWriter{Out: buf, NoColor: true, FieldsOrder: []string{"zebra", "aardvark"}}

		evt := `{"L": "info", "M": "Zoo", "aardvark": "Able", "mussel": "Mountain", "zebra": "Zulu"}`
		_, err := w.Write([]byte(evt))
		if err != nil {
			t.Errorf("Unexpected error when writing output: %s", err)
		}

		expectedOutput := "<nil> INF Zoo zebra=Zulu aardvark=Able mussel=Mountain\n"
		actualOutput := buf.String()
		if actualOutput != expectedOutput {
			t.Errorf("Unexpected output %q, want: %q", actualOutput, expectedOutput)
		}
	})

	t.Run("Sets FieldsExclude", func(t *testing.T) {
		buf := &bytes.Buffer{}
		w := zero.TerminalWriter{Out: buf, NoColor: true, FieldsExclude: []string{"foo"}}

		evt := `{"L": "info", "M": "Foobar", "foo":"bar", "baz":"quux"}`
		_, err := w.Write([]byte(evt))
		if err != nil {
			t.Errorf("Unexpected error when writing output: %s", err)
		}

		expectedOutput := "<nil> INF Foobar baz=quux\n"
		actualOutput := buf.String()
		if actualOutput != expectedOutput {
			t.Errorf("Unexpected output %q, want: %q", actualOutput, expectedOutput)
		}
	})

	t.Run("PartsOrder custom fields are not duplicated", func(t *testing.T) {
		buf := &bytes.Buffer{}
		w := zero.TerminalWriter{
			Out:     buf,
			NoColor: true,
			PartsOrder: []string{
				zero.LevelFieldName,
				"pkg",
				"fn",
				zero.MessageFieldName,
			},
		}

		evt := `{"L": "info", "M": "This is a test.", "pkg": "main", "fn": "TestFunc"}`
		_, err := w.Write([]byte(evt))
		if err != nil {
			t.Errorf("Unexpected error when writing output: %s", err)
		}

		expectedOutput := "INF main TestFunc This is a test.\n"
		actualOutput := buf.String()
		if actualOutput != expectedOutput {
			t.Errorf("Unexpected output %q, want: %q", actualOutput, expectedOutput)
		}
	})

	t.Run("PartsExclude suppresses custom fields from trailing writeFields", func(t *testing.T) {
		buf := &bytes.Buffer{}
		w := zero.TerminalWriter{
			Out:          buf,
			NoColor:      true,
			PartsOrder:   []string{zero.LevelFieldName, zero.MessageFieldName},
			PartsExclude: []string{"pkg"},
		}

		evt := `{"L": "info", "M": "This is a test.", "pkg": "main", "fn": "TestFunc"}`
		_, err := w.Write([]byte(evt))
		if err != nil {
			t.Errorf("Unexpected error when writing output: %s", err)
		}

		expectedOutput := "INF This is a test. fn=TestFunc\n"
		actualOutput := buf.String()
		if actualOutput != expectedOutput {
			t.Errorf("Unexpected output %q, want: %q", actualOutput, expectedOutput)
		}
	})

	t.Run("Sets FormatExtra", func(t *testing.T) {
		buf := &bytes.Buffer{}
		w := zero.TerminalWriter{
			Out: buf, NoColor: true, PartsOrder: []string{zero.LevelFieldName, zero.MessageFieldName},
			FormatExtra: func(evt map[string]interface{}, buf *bytes.Buffer) error {
				buf.WriteString("\nAdditional stacktrace")
				return nil
			},
		}

		evt := `{"L": "info", "M": "Foobar"}`
		_, err := w.Write([]byte(evt))
		if err != nil {
			t.Errorf("Unexpected error when writing output: %s", err)
		}

		expectedOutput := "INF Foobar\nAdditional stacktrace\n"
		actualOutput := buf.String()
		if actualOutput != expectedOutput {
			t.Errorf("Unexpected output %q, want: %q", actualOutput, expectedOutput)
		}
	})

	t.Run("Sets FormatPrepare", func(t *testing.T) {
		buf := &bytes.Buffer{}
		w := zero.TerminalWriter{
			Out: buf, NoColor: true, PartsOrder: []string{zero.LevelFieldName, zero.MessageFieldName},
			FormatPrepare: func(evt map[string]interface{}) error {
				evt[zero.MessageFieldName] = fmt.Sprintf("msg=%s", evt[zero.MessageFieldName])
				return nil
			},
		}

		evt := `{"L": "info", "M": "Foobar"}`
		_, err := w.Write([]byte(evt))
		if err != nil {
			t.Errorf("Unexpected error when writing output: %s", err)
		}

		expectedOutput := "INF msg=Foobar\n"
		actualOutput := buf.String()
		if actualOutput != expectedOutput {
			t.Errorf("Unexpected output %q, want: %q", actualOutput, expectedOutput)
		}
	})

	t.Run("Uses local time for terminal writer without time zone", func(t *testing.T) {
		// Regression test for issue #483 (check there for more details)

		timeFormat := "2006-01-02 15:04:05"
		expectedOutput := "2022-10-20 20:24:50 INF Foobar\n"
		evt := `{"T": "2022-10-20 20:24:50", "L": "info", "M": "Foobar"}`

		of := zero.TimeFieldFormat
		defer func() {
			zero.TimeFieldFormat = of
		}()
		zero.TimeFieldFormat = timeFormat

		buf := &bytes.Buffer{}
		w := zero.TerminalWriter{Out: buf, NoColor: true, TimeFormat: timeFormat}
		_, err := w.Write([]byte(evt))
		if err != nil {
			t.Errorf("Unexpected error when writing output: %s", err)
		}

		actualOutput := buf.String()
		if actualOutput != expectedOutput {
			t.Errorf("Unexpected output %q, want: %q", actualOutput, expectedOutput)
		}
	})
}

func BenchmarkTerminalWriter(b *testing.B) {
	b.ResetTimer()
	b.ReportAllocs()

	var msg = []byte(`{"L": "info", "foo": "bar", "M": "HELLO", "T": "1990-01-01"}`)

	w := zero.TerminalWriter{Out: io.Discard, NoColor: false}

	for i := 0; i < b.N; i++ {
		w.Write(msg)
	}
}

type failingWriter struct {
	err error
}

func (w *failingWriter) Write(p []byte) (int, error) {
	return 0, w.err
}

func TestTerminalWriterWriteErrors(t *testing.T) {
	t.Run("invalid JSON", func(t *testing.T) {
		w := zero.TerminalWriter{Out: &bytes.Buffer{}, NoColor: true}
		_, err := w.Write([]byte("this is not json"))
		if err == nil {
			t.Error("expected an error for invalid JSON input")
		}
	})

	t.Run("FormatPrepare error", func(t *testing.T) {
		w := zero.TerminalWriter{
			Out:           &bytes.Buffer{},
			NoColor:       true,
			FormatPrepare: func(map[string]interface{}) error { return errors.New("prepare failed") },
		}
		_, err := w.Write([]byte(`{"L":"info","M":"hi"}`))
		if err == nil || err.Error() != "prepare failed" {
			t.Errorf("expected FormatPrepare error, got %v", err)
		}
	})

	t.Run("output write error", func(t *testing.T) {
		w := zero.TerminalWriter{Out: &failingWriter{err: errors.New("out failed")}, NoColor: true}
		_, err := w.Write([]byte(`{"L":"info","M":"hi"}`))
		if err == nil {
			t.Error("expected the output write error to propagate")
		}
	})
}

func TestTerminalWriterClose(t *testing.T) {
	t.Run("non-closer output", func(t *testing.T) {
		w := zero.TerminalWriter{Out: &bytes.Buffer{}}
		if err := w.Close(); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
	})

	t.Run("closer output", func(t *testing.T) {
		buf := &bytes.Buffer{}
		closed := false
		closer := writerFunc(func(p []byte) (int, error) { return buf.Write(p) })
		w := zero.TerminalWriter{Out: nopCloser{Writer: closer, close: func() error { closed = true; return nil }}}
		if err := w.Close(); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		if !closed {
			t.Error("expected the underlying writer to be closed")
		}
	})
}

type writerFunc func(p []byte) (int, error)

func (f writerFunc) Write(p []byte) (int, error) { return f(p) }

type nopCloser struct {
	io.Writer
	close func() error
}

func (c nopCloser) Close() error { return c.close() }

func TestTerminalWriterCustomFormatters(t *testing.T) {
	buf := &bytes.Buffer{}
	w := zero.TerminalWriter{
		Out:                 buf,
		NoColor:             true,
		FormatLevel:         func(i interface{}) string { return "<L>" },
		FormatTimestamp:     func(i interface{}) string { return "<T>" },
		FormatMessage:       func(i interface{}) string { return "<M>" },
		FormatCaller:        func(i interface{}) string { return "<C>" },
		FormatErrFieldName:  func(i interface{}) string { return "<EN>" },
		FormatErrFieldValue: func(i interface{}) string { return "<EV>" },
	}
	_, err := w.Write([]byte(`{"L":"info","T":"2021-01-01T00:00:00Z","C":"x.go:1","M":"hi","E":"oops","foo":"a b"}`))
	if err != nil {
		t.Fatal(err)
	}
	want := "<T> <L> <C> <M> <EN><EV> foo=\"a b\"\n"
	if got := buf.String(); got != want {
		t.Errorf("unexpected output %q, want %q", got, want)
	}
}

func TestTerminalWriterKnownFieldsNotDuplicated(t *testing.T) {
	buf := &bytes.Buffer{}
	w := zero.TerminalWriter{Out: buf, NoColor: true, PartsOrder: []string{zero.MessageFieldName}}
	_, err := w.Write([]byte(`{"L":"info","M":"hi","foo":"bar"}`))
	if err != nil {
		t.Fatal(err)
	}
	got := buf.String()
	if !strings.Contains(got, "foo=bar") {
		t.Errorf("expected trailing field foo=bar in %q", got)
	}
	if strings.Contains(got, zero.LevelFieldName+"=info") {
		t.Errorf("level must not be duplicated as a trailing field in %q", got)
	}
}

func TestTerminalWriterFieldsOrder(t *testing.T) {
	buf := &bytes.Buffer{}
	w := zero.TerminalWriter{Out: buf, NoColor: true, FieldsOrder: []string{"b"}}
	_, err := w.Write([]byte(`{"L":"info","M":"hi","a":"1","c":"3","b":"2"}`))
	if err != nil {
		t.Fatal(err)
	}
	got := buf.String()
	bi, ai, ci := strings.Index(got, "b=2"), strings.Index(got, "a=1"), strings.Index(got, "c=3")
	if bi < 0 || ai < 0 || ci < 0 || !(bi < ai && ai < ci) {
		t.Errorf("fields not ordered correctly in %q", got)
	}
}

func TestTerminalWriterFieldMarshalError(t *testing.T) {
	orig := zero.InterfaceMarshalFunc
	zero.InterfaceMarshalFunc = func(v interface{}) ([]byte, error) {
		return nil, errors.New("marshal failed")
	}
	defer func() { zero.InterfaceMarshalFunc = orig }()

	buf := &bytes.Buffer{}
	w := zero.TerminalWriter{Out: buf, NoColor: true}
	_, err := w.Write([]byte(`{"L":"info","M":"hi","ok":true}`))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "error: marshal failed") {
		t.Errorf("expected marshal error to be rendered, got %q", buf.String())
	}
}

func TestTerminalWriterFormatExtraError(t *testing.T) {
	w := zero.TerminalWriter{
		Out:         &bytes.Buffer{},
		NoColor:     true,
		FormatExtra: func(map[string]interface{}, *bytes.Buffer) error { return errors.New("extra failed") },
	}
	_, err := w.Write([]byte(`{"L":"info","M":"hi"}`))
	if err == nil || err.Error() != "extra failed" {
		t.Errorf("expected FormatExtra error, got %v", err)
	}
}

func TestTerminalWriterCustomPartWithFormatFieldValue(t *testing.T) {
	buf := &bytes.Buffer{}
	w := zero.TerminalWriter{
		Out:              buf,
		NoColor:          true,
		PartsOrder:       []string{zero.MessageFieldName, "custom"},
		FormatFieldValue: func(i interface{}) string { return "[" + fmt.Sprint(i) + "]" },
	}
	_, err := w.Write([]byte(`{"L":"info","M":"hi","custom":"val"}`))
	if err != nil {
		t.Fatal(err)
	}
	want := "hi [val]\n"
	if got := buf.String(); got != want {
		t.Errorf("unexpected output %q, want %q", got, want)
	}
}

func TestTerminalWriterTimestampFallbacks(t *testing.T) {
	of := zero.TimeFieldFormat
	defer func() { zero.TimeFieldFormat = of }()

	t.Run("unparseable timestamp string", func(t *testing.T) {
		buf := &bytes.Buffer{}
		w := zero.TerminalWriter{Out: buf, NoColor: true}
		_, err := w.Write([]byte(`{"T":"not-a-time","L":"info","M":"hi"}`))
		if err != nil {
			t.Fatal(err)
		}
		if got := buf.String(); got != "not-a-time INF hi\n" {
			t.Errorf("unexpected output %q", got)
		}
	})

	t.Run("non-integer numeric timestamp", func(t *testing.T) {
		buf := &bytes.Buffer{}
		w := zero.TerminalWriter{Out: buf, NoColor: true}
		_, err := w.Write([]byte(`{"T":1.5,"L":"info","M":"hi"}`))
		if err != nil {
			t.Fatal(err)
		}
		if got := buf.String(); got != "1.5 INF hi\n" {
			t.Errorf("unexpected output %q", got)
		}
	})

	t.Run("unix nano timestamp", func(t *testing.T) {
		zero.TimeFieldFormat = zero.TimeFormatUnixNano
		buf := &bytes.Buffer{}
		w := zero.TerminalWriter{Out: buf, NoColor: true, TimeFormat: time.StampNano}
		_, err := w.Write([]byte(`{"T":123456789,"L":"info","M":"hi"}`))
		if err != nil {
			t.Fatal(err)
		}
		want := time.Unix(0, 123456789).Format(time.StampNano) + " INF hi\n"
		if got := buf.String(); got != want {
			t.Errorf("unexpected output %q, want %q", got, want)
		}
	})
}

func TestTerminalWriterWriteReturnsOriginalLength(t *testing.T) {
	// CBOR input is decoded before formatting; Write must report the
	// number of bytes of the original payload, not of the decoded JSON.
	var cbuf bytes.Buffer
	cborLogger := zero.New(&cbuf).Encoder(zero.NewCBOREncoder())
	cborLogger.Info().Msg("cbor msg")
	p := cbuf.Bytes()
	if len(p) == 0 || p[0] <= 0x7F {
		t.Fatalf("expected CBOR payload, got %x", p)
	}

	buf := &bytes.Buffer{}
	w := zero.TerminalWriter{Out: buf, NoColor: true}
	n, err := w.Write(p)
	if err != nil {
		t.Fatal(err)
	}
	if n != len(p) {
		t.Errorf("Write returned %d, want %d (original CBOR length)", n, len(p))
	}
	if got := buf.String(); !strings.Contains(got, "INF") || !strings.Contains(got, "cbor msg") {
		t.Errorf("expected decoded terminal output, got %q", got)
	}
}
