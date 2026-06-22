package logger

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func TestInitLogger_DefaultLevel(t *testing.T) {
	err := InitLogger(Config{Level: "info", Pretty: false})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if log.Logger.GetLevel() != zerolog.InfoLevel {
		t.Errorf("expected info level, got %s", log.Logger.GetLevel())
	}
}

func TestInitLogger_InvalidLevel(t *testing.T) {
	err := InitLogger(Config{Level: "invalid", Pretty: false})
	if err == nil {
		t.Fatal("expected error for invalid level")
	}
	if log.Logger.GetLevel() != zerolog.InfoLevel {
		t.Errorf("expected fallback to info level, got %s", log.Logger.GetLevel())
	}
}

func TestInitLogger_DebugLevel(t *testing.T) {
	err := InitLogger(Config{Level: "debug", Pretty: false})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if log.Logger.GetLevel() != zerolog.DebugLevel {
		t.Errorf("expected debug level, got %s", log.Logger.GetLevel())
	}
}

func TestInitLogger_JSONOutput(t *testing.T) {
	var buf bytes.Buffer
	err := InitLogger(Config{Level: "info", Pretty: false})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// redirect output to buffer
	log.Logger = log.Logger.Output(&buf)
	log.Info().Str("key", "value").Msg("test")

	var out map[string]any
	if err := json.Unmarshal(buf.Bytes(), &out); err != nil {
		t.Fatalf("output is not valid JSON: %v", err)
	}
	if out["level"] != "info" {
		t.Errorf("expected level=info, got %v", out["level"])
	}
	if out["message"] != "test" {
		t.Errorf("expected message=test, got %v", out["message"])
	}
}
