// Package observability provides logging integration with observability features.
//
// This file implements correlation between logs, traces, and metrics.
package observability

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"
)

// LogLevel represents log severity levels.
type LogLevel string

const (
	// LogLevelDebug for detailed debugging information
	LogLevelDebug LogLevel = "debug"
	// LogLevelInfo for general informational messages
	LogLevelInfo LogLevel = "info"
	// LogLevelWarn for warning messages
	LogLevelWarn LogLevel = "warn"
	// LogLevelError for error messages
	LogLevelError LogLevel = "error"
)

// LogEntry represents a single log entry with observability context.
type LogEntry struct {
	// Timestamp when log was created
	Timestamp time.Time `json:"timestamp"`

	// Level is the log severity level
	Level LogLevel `json:"level"`

	// Message is the log message
	Message string `json:"message"`

	// TraceID associates log with a trace (if available)
	TraceID string `json:"trace_id,omitempty"`

	// SpanID associates log with a span (if available)
	SpanID string `json:"span_id,omitempty"`

	// Fields contains structured log fields
	Fields map[string]interface{} `json:"fields,omitempty"`
}

// ObservableLogger extends logger functionality with observability features.
//
// It provides:
//   - Automatic trace ID injection
//   - Log level metrics collection
//   - Log correlation with spans
//   - Log history for debugging
//
// Example:
//
//	obsLogger := observability.NewObservableLogger(logger, tracker)
//	obsLogger.InfoContext(ctx, "operation started", "user_id", 123)
//	// Automatically includes trace_id from context
type ObservableLogger struct {
	handler       slog.Handler
	tracker       *PerformanceTracker
	metrics       *MetricsCollector
	mu            sync.RWMutex
	logHistory    []*LogEntry
	maxHistory    int
	enableHistory bool
}

// NewObservableLogger creates a new logger with observability features.
//
// Parameters:
//   - handler: slog.Handler for actual log output
//   - tracker: PerformanceTracker for trace correlation (optional)
//
// Returns:
//   - *ObservableLogger: Logger with observability integration
//
// Example:
//
//	handler := slog.NewJSONHandler(os.Stdout, nil)
//	obsLogger := NewObservableLogger(handler, tracker)
func NewObservableLogger(handler slog.Handler, tracker *PerformanceTracker) *ObservableLogger {
	var metrics *MetricsCollector
	if tracker != nil {
		metrics = tracker.GetMetricsCollector()
	}

	return &ObservableLogger{
		handler:       handler,
		tracker:       tracker,
		metrics:       metrics,
		logHistory:    make([]*LogEntry, 0, 1000),
		maxHistory:    1000,
		enableHistory: false,
	}
}

// EnableHistory enables log history collection.
//
// Parameters:
//   - maxEntries: Maximum number of log entries to retain
//
// Example:
//
//	obsLogger.EnableHistory(1000)
//	// Last 1000 log entries will be retained
func (l *ObservableLogger) EnableHistory(maxEntries int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.enableHistory = true
	l.maxHistory = maxEntries
}

// DisableHistory disables log history collection.
//
// Example:
//
//	obsLogger.DisableHistory()
func (l *ObservableLogger) DisableHistory() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.enableHistory = false
}

// GetHistory returns recent log entries.
//
// Returns:
//   - []*LogEntry: Recent log entries
//
// Example:
//
//	history := obsLogger.GetHistory()
//	for _, entry := range history {
//	    fmt.Printf("%s: %s\n", entry.Level, entry.Message)
//	}
func (l *ObservableLogger) GetHistory() []*LogEntry {
	l.mu.RLock()
	defer l.mu.RUnlock()

	// Return a copy to prevent concurrent modification
	history := make([]*LogEntry, len(l.logHistory))
	copy(history, l.logHistory)
	return history
}

// ClearHistory clears all log history.
//
// Example:
//
//	obsLogger.ClearHistory()
func (l *ObservableLogger) ClearHistory() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.logHistory = make([]*LogEntry, 0, l.maxHistory)
}

// DebugContext logs a debug message with trace context.
//
// Parameters:
//   - ctx: Context (may contain trace information)
//   - msg: Log message
//   - args: Key-value pairs
//
// Example:
//
//	obsLogger.DebugContext(ctx, "cache hit", "key", "user:123")
func (l *ObservableLogger) DebugContext(ctx context.Context, msg string, args ...any) {
	l.logWithContext(ctx, slog.LevelDebug, msg, args...)
}

// InfoContext logs an info message with trace context.
//
// Parameters:
//   - ctx: Context (may contain trace information)
//   - msg: Log message
//   - args: Key-value pairs
//
// Example:
//
//	obsLogger.InfoContext(ctx, "request processed", "duration_ms", 123)
func (l *ObservableLogger) InfoContext(ctx context.Context, msg string, args ...any) {
	l.logWithContext(ctx, slog.LevelInfo, msg, args...)
}

// WarnContext logs a warning message with trace context.
//
// Parameters:
//   - ctx: Context (may contain trace information)
//   - msg: Log message
//   - args: Key-value pairs
//
// Example:
//
//	obsLogger.WarnContext(ctx, "rate limit approaching", "requests", 950, "limit", 1000)
func (l *ObservableLogger) WarnContext(ctx context.Context, msg string, args ...any) {
	l.logWithContext(ctx, slog.LevelWarn, msg, args...)
}

// ErrorContext logs an error message with trace context.
//
// Parameters:
//   - ctx: Context (may contain trace information)
//   - msg: Log message
//   - args: Key-value pairs
//
// Example:
//
//	obsLogger.ErrorContext(ctx, "database connection failed", "error", err)
func (l *ObservableLogger) ErrorContext(ctx context.Context, msg string, args ...any) {
	l.logWithContext(ctx, slog.LevelError, msg, args...)
}

// logWithContext performs the actual logging with trace correlation.
func (l *ObservableLogger) logWithContext(ctx context.Context, level slog.Level, msg string, args ...any) {
	// Extract trace information from context
	traceID, spanID := l.extractTraceContext(ctx)

	// Add trace information to log attributes
	attrs := make([]slog.Attr, 0, len(args)/2+2)
	if traceID != "" {
		attrs = append(attrs, slog.String("trace_id", traceID))
	}
	if spanID != "" {
		attrs = append(attrs, slog.String("span_id", spanID))
	}

	// Convert args to slog.Attr
	for i := 0; i < len(args); i += 2 {
		if i+1 < len(args) {
			key := fmt.Sprintf("%v", args[i])
			value := args[i+1]
			attrs = append(attrs, slog.Any(key, value))
		}
	}

	// Create record
	record := slog.NewRecord(time.Now(), level, msg, 0)
	record.AddAttrs(attrs...)

	// Log via handler
	_ = l.handler.Handle(ctx, record)

	// Record metrics
	l.recordLogMetrics(level)

	// Store in history if enabled
	if l.enableHistory {
		l.addToHistory(level, msg, traceID, spanID, args)
	}
}

// extractTraceContext extracts trace ID and span ID from context.
func (l *ObservableLogger) extractTraceContext(ctx context.Context) (traceID, spanID string) {
	if ctx == nil {
		return "", ""
	}

	// Try to get trace ID from context
	if tid := ctx.Value(traceIDKey); tid != nil {
		if tidStr, ok := tid.(string); ok {
			traceID = tidStr
		}
	}

	// Try to get span ID from context
	if sid := ctx.Value(spanIDKey); sid != nil {
		if sidStr, ok := sid.(string); ok {
			spanID = sidStr
		}
	}

	return traceID, spanID
}

// recordLogMetrics records log level metrics.
func (l *ObservableLogger) recordLogMetrics(level slog.Level) {
	if l.metrics == nil {
		return
	}

	var metricName string
	switch level {
	case slog.LevelDebug:
		metricName = "logs.debug.count"
	case slog.LevelInfo:
		metricName = "logs.info.count"
	case slog.LevelWarn:
		metricName = "logs.warn.count"
	case slog.LevelError:
		metricName = "logs.error.count"
	default:
		metricName = "logs.unknown.count"
	}

	l.metrics.IncrementCounter(metricName, 1)
}

// addToHistory adds a log entry to the history buffer.
func (l *ObservableLogger) addToHistory(level slog.Level, msg string, traceID, spanID string, args []any) {
	l.mu.Lock()
	defer l.mu.Unlock()

	// Convert slog.Level to LogLevel
	var logLevel LogLevel
	switch level {
	case slog.LevelDebug:
		logLevel = LogLevelDebug
	case slog.LevelInfo:
		logLevel = LogLevelInfo
	case slog.LevelWarn:
		logLevel = LogLevelWarn
	case slog.LevelError:
		logLevel = LogLevelError
	default:
		logLevel = LogLevelInfo
	}

	// Convert args to map
	fields := make(map[string]interface{})
	for i := 0; i < len(args); i += 2 {
		if i+1 < len(args) {
			key := fmt.Sprintf("%v", args[i])
			fields[key] = args[i+1]
		}
	}

	entry := &LogEntry{
		Timestamp: time.Now(),
		Level:     logLevel,
		Message:   msg,
		TraceID:   traceID,
		SpanID:    spanID,
		Fields:    fields,
	}

	// Add to history
	l.logHistory = append(l.logHistory, entry)

	// Trim if exceeds max
	if len(l.logHistory) > l.maxHistory {
		l.logHistory = l.logHistory[len(l.logHistory)-l.maxHistory:]
	}
}

// WithTraceContext creates a new context with trace information.
//
// Parameters:
//   - ctx: Base context
//   - traceID: Trace ID to inject
//   - spanID: Span ID to inject
//
// Returns:
//   - context.Context: Context with trace information
//
// Example:
//
//	ctx = observability.WithTraceContext(ctx, "trace123", "span456")
//	obsLogger.InfoContext(ctx, "operation") // Includes trace_id and span_id
func WithTraceContext(ctx context.Context, traceID, spanID string) context.Context {
	ctx = context.WithValue(ctx, traceIDKey, traceID)
	ctx = context.WithValue(ctx, spanIDKey, spanID)
	return ctx
}

// GetTraceIDFromContext extracts trace ID from context.
//
// Parameters:
//   - ctx: Context to extract from
//
// Returns:
//   - string: Trace ID (empty if not found)
//
// Example:
//
//	traceID := observability.GetTraceIDFromContext(ctx)
//	if traceID != "" {
//	    fmt.Println("Trace ID:", traceID)
//	}
func GetTraceIDFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if tid := ctx.Value(traceIDKey); tid != nil {
		if tidStr, ok := tid.(string); ok {
			return tidStr
		}
	}
	return ""
}

// GetSpanIDFromContext extracts span ID from context.
//
// Parameters:
//   - ctx: Context to extract from
//
// Returns:
//   - string: Span ID (empty if not found)
//
// Example:
//
//	spanID := observability.GetSpanIDFromContext(ctx)
//	if spanID != "" {
//	    fmt.Println("Span ID:", spanID)
//	}
func GetSpanIDFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if sid := ctx.Value(spanIDKey); sid != nil {
		if sidStr, ok := sid.(string); ok {
			return sidStr
		}
	}
	return ""
}

// Context keys for trace information
type contextKey string

const (
	traceIDKey contextKey = "trace_id"
	spanIDKey  contextKey = "span_id"
)

// LogMetrics represents aggregated log metrics.
type LogMetrics struct {
	// DebugCount is the number of debug logs
	DebugCount int64 `json:"debug_count"`

	// InfoCount is the number of info logs
	InfoCount int64 `json:"info_count"`

	// WarnCount is the number of warning logs
	WarnCount int64 `json:"warn_count"`

	// ErrorCount is the number of error logs
	ErrorCount int64 `json:"error_count"`

	// TotalCount is the total number of logs
	TotalCount int64 `json:"total_count"`
}

// GetLogMetrics retrieves aggregated log metrics from metrics collector.
//
// Parameters:
//   - metrics: MetricsCollector to extract log metrics from
//
// Returns:
//   - *LogMetrics: Aggregated log metrics
//
// Example:
//
//	logMetrics := observability.GetLogMetrics(metricsCollector)
//	fmt.Printf("Errors: %d, Warnings: %d\n", logMetrics.ErrorCount, logMetrics.WarnCount)
func GetLogMetrics(metrics *MetricsCollector) *LogMetrics {
	if metrics == nil {
		return &LogMetrics{}
	}

	debugCount := metrics.GetCounter("logs.debug.count")
	infoCount := metrics.GetCounter("logs.info.count")
	warnCount := metrics.GetCounter("logs.warn.count")
	errorCount := metrics.GetCounter("logs.error.count")

	return &LogMetrics{
		DebugCount: debugCount,
		InfoCount:  infoCount,
		WarnCount:  warnCount,
		ErrorCount: errorCount,
		TotalCount: debugCount + infoCount + warnCount + errorCount,
	}
}
