package logger

import "github.com/rs/zerolog"

type Config struct {
	Level  zerolog.Level `mapstructure:"level"`
	Pretty bool          `mapstructure:"pretty"`
}
