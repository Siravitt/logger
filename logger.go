package logger

import (
	"io"
	"os"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

// Trace < Debug < Info < Warn < Error < Fatal < Panic

func InitLogger(cfg Config) error {
	zerolog.TimeFieldFormat = time.RFC3339

	var w io.Writer
	if cfg.Pretty {
		w = zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.RFC3339}
	} else {
		w = os.Stdout
	}

	log.Logger = zerolog.New(w).With().Timestamp().Caller().Logger()

	level, err := zerolog.ParseLevel(cfg.Level)
	if err != nil {
		level = zerolog.InfoLevel
	}

	log.Logger = log.Logger.Level(level)

	return err
}
