# logger

Shared logging module built on [zerolog](https://github.com/rs/zerolog). Sets the global `log.Logger` used across all packages.

## Setup

Call `InitLogger` once at app startup before any logging occurs.

```go
import "github.com/Siravitt/logger"

func main() {
    err := logger.InitLogger(logger.Config{
        Level:  "info",
        Pretty: false,
    })
    if err != nil {
        log.Err(err).Msg("invalid log level, fallback to info")
    }
}
```

## Config

| Field    | Type   | Description                                      | Default |
|----------|--------|--------------------------------------------------|---------|
| `Level`  | string | Log level: `trace`, `debug`, `info`, `warn`, `error`, `fatal`, `panic` | `info`  |
| `Pretty` | bool   | Human-readable output (dev). JSON output (prod)  | `false` |

Load from YAML via viper:

```yaml
level: info
pretty: false
```

```go
var cfg logger.Config
viper.Unmarshal(&cfg)
logger.InitLogger(cfg)
```

## Log Levels

```
Trace < Debug < Info < Warn < Error < Fatal < Panic
```

Level set in config filters everything below it. Setting `info` suppresses `trace` and `debug`.

## Usage

After `InitLogger`, use `log.Logger` (global) directly or via `CoreContext`:

```go
import "github.com/rs/zerolog/log"

log.Info().Str("key", "value").Msg("message")
log.Err(err).Msg("something failed")
```

With `CoreContext` (includes `ref_id`, `trace_id` automatically):

```go
cc.Logger.Info().Str("key", "value").Msg("message")
cc.Logger.Error().Err(err).Msg("something failed")
```

## Pretty vs JSON

**Pretty** (development):
```
1:37PM INF handler.go:18 ref_id=abc123 key=value message=fetched user
```

**JSON** (production):
```json
{"level":"info","ref_id":"abc123","key":"value","time":"2026-06-22T13:37:37+07:00","caller":"handler.go:18","message":"fetched user"}
```
