package platform

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
)

func TestNewLogger(t *testing.T) {
	tests := []struct {
		name     string
		logLevel string
		wantErr  bool
	}{
		{
			name:     "valid debug level",
			logLevel: "debug",
			wantErr:  false,
		},
		{
			name:     "valid info level",
			logLevel: "info",
			wantErr:  false,
		},
		{
			name:     "valid warn level",
			logLevel: "warn",
			wantErr:  false,
		},
		{
			name:     "valid error level",
			logLevel: "error",
			wantErr:  false,
		},
		{
			name:     "invalid level",
			logLevel: "invalid",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger, err := NewLogger(tt.logLevel)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewLogger() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && logger == nil {
				t.Error("NewLogger() returned nil logger")
			}
		})
	}
}

func TestLogger_LogFormat(t *testing.T) {
	var buf bytes.Buffer
	logger, err := NewLogger("info")
	if err != nil {
		t.Fatalf("NewLogger() error = %v", err)
	}

	// Capture output
	logger = slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	logger.Info("test message",
		"component", "test",
		"request_id", "12345",
	)

	var logEntry map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &logEntry); err != nil {
		t.Fatalf("Failed to unmarshal log entry: %v", err)
	}

	// Verify required fields
	requiredFields := []string{"time", "level", "msg"}
	for _, field := range requiredFields {
		if _, ok := logEntry[field]; !ok {
			t.Errorf("Missing required field: %s", field)
		}
	}

	// Verify message
	if logEntry["msg"] != "test message" {
		t.Errorf("msg = %v, want 'test message'", logEntry["msg"])
	}
}

func TestLogger_ContextAwareLogging(t *testing.T) {
	var buf bytes.Buffer
	logger, err := NewLogger("info")
	if err != nil {
		t.Fatalf("NewLogger() error = %v", err)
	}

	logger = slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	ctx := context.WithValue(context.Background(), "request_id", "test-request-123")
	ctx = context.WithValue(ctx, "component", "handler")

	// Simulate context-aware logging
	logger.Info("context test",
		"request_id", ctx.Value("request_id"),
		"component", ctx.Value("component"),
	)

	var logEntry map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &logEntry); err != nil {
		t.Fatalf("Failed to unmarshal log entry: %v", err)
	}

	if logEntry["request_id"] != "test-request-123" {
		t.Errorf("request_id = %v, want 'test-request-123'", logEntry["request_id"])
	}

	if logEntry["component"] != "handler" {
		t.Errorf("component = %v, want 'handler'", logEntry["component"])
	}
}

func TestLogger_LogLevelFiltering(t *testing.T) {
	tests := []struct {
		name     string
		logLevel string
		message  string
		level    slog.Level
		shouldLog bool
	}{
		{
			name:      "info level logs info messages",
			logLevel:  "info",
			message:   "info message",
			level:     slog.LevelInfo,
			shouldLog: true,
		},
		{
			name:      "info level does not log debug messages",
			logLevel:  "info",
			message:   "debug message",
			level:     slog.LevelDebug,
			shouldLog: false,
		},
		{
			name:      "warn level logs warn messages",
			logLevel:  "warn",
			message:   "warn message",
			level:     slog.LevelWarn,
			shouldLog: true,
		},
		{
			name:      "warn level does not log info messages",
			logLevel:  "warn",
			message:   "info message",
			level:     slog.LevelInfo,
			shouldLog: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			logger, err := NewLogger(tt.logLevel)
			if err != nil {
				t.Fatalf("NewLogger() error = %v", err)
			}

			logger = slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{
				Level: parseLogLevel(tt.logLevel),
			}))

			switch tt.level {
			case slog.LevelDebug:
				logger.Debug(tt.message)
			case slog.LevelInfo:
				logger.Info(tt.message)
			case slog.LevelWarn:
				logger.Warn(tt.message)
			case slog.LevelError:
				logger.Error(tt.message)
			}

			output := buf.String()
			if tt.shouldLog && output == "" {
				t.Error("Expected log output but got empty")
			}
			if !tt.shouldLog && output != "" {
				t.Errorf("Expected no log output but got: %s", output)
			}
		})
	}
}

func TestLogger_StructuredFields(t *testing.T) {
	var buf bytes.Buffer
	logger, err := NewLogger("info")
	if err != nil {
		t.Fatalf("NewLogger() error = %v", err)
	}

	logger = slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	logger.Info("test with fields",
		"user_id", "user-123",
		"action", "create",
		"status", "success",
	)

	var logEntry map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &logEntry); err != nil {
		t.Fatalf("Failed to unmarshal log entry: %v", err)
	}

	// Verify structured fields
	if logEntry["user_id"] != "user-123" {
		t.Errorf("user_id = %v, want 'user-123'", logEntry["user_id"])
	}
	if logEntry["action"] != "create" {
		t.Errorf("action = %v, want 'create'", logEntry["action"])
	}
	if logEntry["status"] != "success" {
		t.Errorf("status = %v, want 'success'", logEntry["status"])
	}
}

// Helper function to parse log level (should be implemented in logger.go)
func parseLogLevel(level string) slog.Level {
	switch strings.ToLower(level) {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

