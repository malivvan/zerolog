# zero [![godoc](https://godoc.org/github.com/malivvan/zero?status.svg)](https://godoc.org/github.com/malivvan/zero) ![test](https://github.com/malivvan/zero/workflows/test/badge.svg) [![Coverage Status](https://coveralls.io/repos/github/malivvan/zero/badge.svg?branch=master)](https://coveralls.io/github/malivvan/zero?branch=master) [![Release](https://img.shields.io/github/v/release/malivvan/zero.svg?sort=semver)](https://github.com/malivvan/zero/releases/latest) [![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

zero is a fast, structured logger for Go focused on JSON and CBOR output.

It keeps the fluent, low-allocation style of the original zerolog API, but the module was renamed to the `zero` package and repository path. The supported import path is now:

- `github.com/malivvan/zero`
- `github.com/malivvan/zero/log`

If you are migrating from the older zerolog package, the main changes are the module path and the package name: use `zero.New(...)` instead of a `zerolog` import, and use `github.com/malivvan/zero` instead of `github.com/rs/zerolog`.

## Features

- Low-allocation JSON and CBOR logging
- Structured fields with a fluent builder API
- Levels, sampling, hooks, and contextual loggers
- `context.Context` integration
- Pretty terminal output for development
- `log/slog` bridge
- Support for file output and custom encoders

## Installation

```bash
go get github.com/malivvan/zero/log
```

## Quick start

```go
package main

import (
    "github.com/malivvan/zero"
    "github.com/malivvan/zero/log"
)

func main() {
    zero.TimeFieldFormat = zero.TimeFormatUnix

    log.Info().
        Str("service", "api").
        Str("env", "prod").
        Msg("hello world")
}
```

Output:

```json
{"time":1712345678,"level":"info","service":"api","env":"prod","message":"hello world"}
```

## Global logger

The global logger package is `github.com/malivvan/zero/log`.

```go
package main

import (
    "github.com/malivvan/zero"
    "github.com/malivvan/zero/log"
)

func main() {
    zero.TimeFieldFormat = zero.TimeFormatUnix
    log.Info().Msg("startup complete")
}
```

The global logger honors the following environment variables:

| Variable | Default | Description |
| :--- | :--- | :--- |
| `NOCOLOR` | `false` | Disable pretty terminal colors |
| `LOG_LEVEL` | `info` | Global log level |
| `LOG_FORMAT` | `json` | `json` or `cbor` |
| `LOG_FILE` | unset | Enables rolling file logging |
| `LOG_FILE_SIZE` | `100` | Max file size in MB |
| `LOG_FILE_AGE` | `7` | Max age in days |
| `LOG_FILE_FORMAT` | `JSON` | `JSON` or `CBOR` |
| `LOG_FILE_BACKUP` | `10` | Max backups |
| `LOG_FILE_COMPRESS` | `true` | Enable compression |
| `LOG_FILE_LEVEL` | `LOG_LEVEL` | Per-file log level |

## Structured logging

Fields are added with strongly typed methods:

```go
log.Debug().
    Str("scale", "833 cents").
    Float64("interval", 833.09).
    Msg("Fibonacci is everywhere")
```

```json
{"level":"debug","scale":"833 cents","interval":833.09,"message":"Fibonacci is everywhere"}
```

Common field helpers include:

- `Str`, `Bool`, `Int`, `Int64`, `Uint64`
- `Float32`, `Float64`
- `Time`, `Timestamp`, `Dur`
- `Err`, `Dict`, `RawJSON`, `Hex`
- `Interface`, `IPAddr`, `IPPrefix`, `MACAddr`

## Levels and filtering

zero supports the following levels, from highest to lowest:

- `PanicLevel`
- `FatalLevel`
- `ErrorLevel`
- `WarnLevel`
- `InfoLevel`
- `DebugLevel`
- `TraceLevel`

```go
zero.SetGlobalLevel(zero.InfoLevel)

log.Debug().Msg("hidden")
log.Info().Msg("shown")
```

You can also check whether a level is enabled before doing expensive work:

```go
if e := log.Debug(); e.Enabled() {
    value := expensiveComputation()
    e.Str("value", value).Msg("debug detail")
}
```

## Context and sub-loggers

```go
logger := zero.New(os.Stdout)
ctx := logger.WithContext(context.Background())

sub := log.With().Str("component", "http").Logger()
sub.Info().Msg("request processed")

loggerFromCtx := zero.Ctx(ctx)
loggerFromCtx.Info().Msg("context logger")
```

## Error logging

```go
err := errors.New("database unavailable")
log.Error().Err(err).Msg("request failed")
```

Output:

```json
{"level":"error","error":"database unavailable","message":"request failed"}
```

The default error field name is `error`, and it can be overridden by setting `zero.ErrorFieldName`.

## Hooks and sampling

```go
type SeverityHook struct{}

func (h SeverityHook) Run(e *zero.Event, level zero.Level, msg string) {
    if level != zero.NoLevel {
        e.Str("severity", level.String())
    }
}

hooked := log.Hook(SeverityHook{})
hooked.Warn().Msg("attention")
```

Sampling is also supported:

```go
sampled := log.Sample(&zero.BasicSampler{N: 10})
sampled.Info().Msg("logged every 10 messages")
```

## Pretty output

```go
log.Logger = log.Output(zero.TerminalWriter{Out: os.Stderr})
log.Info().Str("foo", "bar").Msg("Hello world")
```

This produces a human-friendly line for interactive terminals while preserving structured fields in the background logger.

## JSON and CBOR

By default, zero writes JSON. You can switch to CBOR per logger:

```go
logger := zero.New(os.Stdout).Encoder(zero.NewCBOREncoder())
logger.Info().Msg("binary output")
```

The terminal and console helpers transparently decode CBOR back to JSON when needed.

## `log/slog` integration

```go
package main

import (
    "log/slog"

    "github.com/malivvan/zero"
    "github.com/malivvan/zero/log"
)

func main() {
    handler := zero.NewSlogHandler(log.Logger)
    logger := slog.New(handler)
    logger.Info("user logged in", "user", "alice", "role", "admin")
}
```

## Migration from zerolog

The project was renamed from the older zerolog package to `zero`, including the Go module path.

Old:

```go
import "github.com/rs/zerolog"
```

New:

```go
import "github.com/malivvan/zero"
```

The fluent API remains familiar, but the package and the module path are now `zero` rather than `zerolog`.

## Caveats

### Field duplication

zero does not de-duplicate fields. Reusing the same key adds multiple keys to the final JSON payload:

```go
logger := zero.New(os.Stderr).With().Timestamp().Logger()
logger.Info().Timestamp().Msg("dup")
```

This may produce output like:

```json
{"level":"info","time":1712345678,"time":1712345678,"message":"dup"}
```

### Concurrency safety

When mutating a logger context, prefer creating a child logger with `With()` instead of modifying a shared logger concurrently.

## Benchmarks

zero is optimized for low allocation and high throughput. See the project benchmarks and the public logbench site for current numbers.

## Related projects

- [grpc-zero](https://github.com/cheapRoc/grpc-zero)
- [overlog](https://github.com/Trendyol/overlog)
- [zeror](https://github.com/go-logr/zeror)
- [logze](https://github.com/maxbolgarin/logze)

## License

This project is licensed under the MIT License. See [LICENSE](LICENSE) for details.
