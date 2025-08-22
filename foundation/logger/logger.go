// Package logger provides structured logging capabilities
package logger

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"runtime"
	"strings"
	"time"
)

// Level represents the log level
type Level int

const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarn
	LevelError
)

// String returns the string representation of the level
func (l Level) String() string {
	switch l {
	case LevelDebug:
		return "DEBUG"
	case LevelInfo:
		return "INFO"
	case LevelWarn:
		return "WARN"
	case LevelError:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}

// Logger provides structured logging
type Logger struct {
	output    io.Writer
	level     Level
	service   string
	build     string
	stdLogger *log.Logger
}

// Record represents a log record
type Record struct {
	Time       time.Time              `json:"time"`
	Level      string                 `json:"level"`
	Service    string                 `json:"service"`
	Build      string                 `json:"build"`
	Message    string                 `json:"message"`
	TraceID    string                 `json:"trace_id,omitempty"`
	Caller     string                 `json:"caller,omitempty"`
	Fields     map[string]interface{} `json:"fields,omitempty"`
}

// New creates a new logger
func New(output io.Writer, level Level, service, build string) *Logger {
	return &Logger{
		output:    output,
		level:     level,
		service:   service,
		build:     build,
		stdLogger: log.New(output, "", 0),
	}
}

// NewStdLogger creates a standard library logger that writes to this logger
func NewStdLogger(logger *Logger, level Level) *log.Logger {
	return log.New(&stdLogWriter{logger: logger, level: level}, "", 0)
}

// Info logs an info level message
func (l *Logger) Info(ctx context.Context, msg string, args ...interface{}) {
	l.log(ctx, LevelInfo, msg, args...)
}

// Debug logs a debug level message
func (l *Logger) Debug(ctx context.Context, msg string, args ...interface{}) {
	l.log(ctx, LevelDebug, msg, args...)
}

// Warn logs a warning level message
func (l *Logger) Warn(ctx context.Context, msg string, args ...interface{}) {
	l.log(ctx, LevelWarn, msg, args...)
}

// Error logs an error level message
func (l *Logger) Error(ctx context.Context, msg string, args ...interface{}) {
	l.log(ctx, LevelError, msg, args...)
}

// BuildInfo logs build information
func (l *Logger) BuildInfo(ctx context.Context) {
	l.Info(ctx, "build info",
		"version", l.build,
		"go_version", runtime.Version(),
		"go_os", runtime.GOOS,
		"go_arch", runtime.GOARCH,
		"num_cpu", runtime.NumCPU(),
		"max_procs", runtime.GOMAXPROCS(0))
}

// log is the internal logging method
func (l *Logger) log(ctx context.Context, level Level, msg string, args ...interface{}) {
	// Check if we should log at this level
	if level < l.level {
		return
	}

	// Build fields from args
	fields := make(map[string]interface{})
	for i := 0; i < len(args)-1; i += 2 {
		if key, ok := args[i].(string); ok && i+1 < len(args) {
			fields[key] = args[i+1]
		}
	}

	// Get caller information
	caller := l.getCaller()

	// Get trace ID from context if available
	traceID := getTraceID(ctx)

	record := Record{
		Time:    time.Now().UTC(),
		Level:   level.String(),
		Service: l.service,
		Build:   l.build,
		Message: msg,
		TraceID: traceID,
		Caller:  caller,
		Fields:  fields,
	}

	// Write the log record
	l.writeRecord(record)
}

// writeRecord writes a log record to the output
func (l *Logger) writeRecord(record Record) {
	data, err := json.Marshal(record)
	if err != nil {
		// Fallback to simple text output
		fmt.Fprintf(l.output, "[%s] %s %s: %s\n",
			record.Time.Format(time.RFC3339),
			record.Level,
			record.Service,
			record.Message)
		return
	}

	fmt.Fprintln(l.output, string(data))
}

// getCaller returns information about the calling function
func (l *Logger) getCaller() string {
	// Skip frames: getCaller -> log -> Info/Debug/Warn/Error -> user code
	_, file, line, ok := runtime.Caller(3)
	if !ok {
		return ""
	}

	// Get just the filename, not the full path
	parts := strings.Split(file, "/")
	filename := parts[len(parts)-1]

	return fmt.Sprintf("%s:%d", filename, line)
}

// getTraceID extracts trace ID from context
func getTraceID(ctx context.Context) string {
	if ctx == nil {
		return ""
	}

	// Try to get trace ID from context
	// This would integrate with OpenTelemetry or other tracing systems
	if traceID, ok := ctx.Value("trace_id").(string); ok {
		return traceID
	}

	return ""
}

// stdLogWriter adapts the logger for use with the standard library
type stdLogWriter struct {
	logger *Logger
	level  Level
}

// Write implements io.Writer for standard library log compatibility
func (w *stdLogWriter) Write(p []byte) (n int, err error) {
	msg := strings.TrimSpace(string(p))
	w.logger.log(context.Background(), w.level, msg)
	return len(p), nil
}