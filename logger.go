package logger

import (
	"io"
	"os"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func DefaultConfig() Config {
	return Config{
		Level:  zerolog.InfoLevel,
		Pretty: false,
	}
}

func InitLogger(cfg Config) {
	zerolog.TimeFieldFormat = time.RFC3339

	var w io.Writer
	if cfg.Pretty {
		w = zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.RFC3339}
	} else {
		w = os.Stdout
	}

	logger := zerolog.New(w).With().Timestamp().Caller().Logger()
	logger = logger.Level(cfg.Level)

	// set global
	log.Logger = logger
}
