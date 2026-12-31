package logging

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
)

func TestNewText(t *testing.T) {
	var buf bytes.Buffer
	logger, err := New("debug", "text", &buf)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	logger.Debug("hello", "trace_id", "abc")
	output := buf.String()
	if !strings.Contains(output, "level=DEBUG") {
		t.Fatalf("text output missing level: %s", output)
	}
	if !strings.Contains(output, "msg=hello") {
		t.Fatalf("text output missing message: %s", output)
	}
	if !strings.Contains(output, "trace_id=abc") {
		t.Fatalf("text output missing field: %s", output)
	}
}

func TestNewJSON(t *testing.T) {
	var buf bytes.Buffer
	logger, err := New("info", "json", &buf)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	logger.Debug("ignored")
	logger.Info("hello", "trace_id", "abc")
	var record map[string]any
	if err := json.Unmarshal(buf.Bytes(), &record); err != nil {
		t.Fatalf("json output invalid: %v, output=%s", err, buf.String())
	}
	if record["msg"] != "hello" {
		t.Fatalf("json msg = %v", record["msg"])
	}
	if record["trace_id"] != "abc" {
		t.Fatalf("json trace_id = %v", record["trace_id"])
	}
	if record["level"] != "INFO" {
		t.Fatalf("json level = %v", record["level"])
	}
}

func TestNewInvalidLevel(t *testing.T) {
	var buf bytes.Buffer
	if _, err := New("verbose", "text", &buf); err == nil {
		t.Fatal("New() expected error for invalid level")
	}
}

func TestNewInvalidFormat(t *testing.T) {
	var buf bytes.Buffer
	if _, err := New("info", "xml", &buf); err == nil {
		t.Fatal("New() expected error for invalid format")
	}
}

func TestNewNilOutput(t *testing.T) {
	if _, err := New("info", "text", nil); err == nil {
		t.Fatal("New() expected error for nil output")
	}
}

func TestNewAllLevels(t *testing.T) {
	levels := []string{"debug", "info", "warn", "error", "INFO", " Debug "}
	for _, level := range levels {
		var buf bytes.Buffer
		logger, err := New(level, "text", &buf)
		if err != nil {
			t.Fatalf("New(%q) error = %v", level, err)
		}
		logger.Log(t.Context(), slog.LevelError, "ok")
		if buf.Len() == 0 {
			t.Fatalf("New(%q) did not write log", level)
		}
	}
}
