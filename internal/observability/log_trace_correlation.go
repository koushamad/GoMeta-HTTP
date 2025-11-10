// Package observability provides log-trace correlation functionality.
//
// This file implements correlation between log entries and trace spans,
// allowing logs to be associated with spans for complete observability.
package observability

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"
)

// SpanLogger is a logger that automatically correlates logs with a span.
//
// It extends ObservableLogger to:
//   - Associate logs with a specific span
//   - Store log events in the span
//   - Provide span-aware logging methods
//
// Example:
//
//	spanLogger := observability.NewSpanLogger(obsLogger, span)
//	spanLogger.Info("processing item", "item_id", 123)
//	// Log is both written to output AND stored in span events
type SpanLogger struct {
	logger *ObservableLogger
	span   *Span
	mu     sync.RWMutex
}

// NewSpanLogger creates a logger that correlates logs with a span.
//
// Parameters:
//   - logger: ObservableLogger for actual logging
//   - span: Span to associate logs with
//
// Returns:
//   - *SpanLogger: Logger that correlates with span
//
// Example:
//
//	spanLogger := NewSpanLogger(obsLogger, span)
//	spanLogger.Info("operation started")
func NewSpanLogger(logger *ObservableLogger, span *Span) *SpanLogger {
	return &SpanLogger{
		logger: logger,
		span:   span,
	}
}

// Debug logs a debug message correlated with the span.
//
// Parameters:
//   - msg: Log message
//   - args: Key-value pairs
//
// Example:
//
//	spanLogger.Debug("cache lookup", "key", "user:123", "hit", true)
func (sl *SpanLogger) Debug(msg string, args ...any) {
	sl.logWithLevel(slog.LevelDebug, msg, args...)
}

// Info logs an info message correlated with the span.
//
// Parameters:
//   - msg: Log message
//   - args: Key-value pairs
//
// Example:
//
//	spanLogger.Info("request processed", "status", 200)
func (sl *SpanLogger) Info(msg string, args ...any) {
	sl.logWithLevel(slog.LevelInfo, msg, args...)
}

// Warn logs a warning message correlated with the span.
//
// Parameters:
//   - msg: Log message
//   - args: Key-value pairs
//
// Example:
//
//	spanLogger.Warn("rate limit approaching", "current", 950, "limit", 1000)
func (sl *SpanLogger) Warn(msg string, args ...any) {
	sl.logWithLevel(slog.LevelWarn, msg, args...)
}

// Error logs an error message correlated with the span.
//
// Parameters:
//   - msg: Log message
//   - args: Key-value pairs
//
// Example:
//
//	spanLogger.Error("database query failed", "error", err, "query", sql)
func (sl *SpanLogger) Error(msg string, args ...any) {
	sl.logWithLevel(slog.LevelError, msg, args...)
}

// logWithLevel performs the actual logging with span correlation.
func (sl *SpanLogger) logWithLevel(level slog.Level, msg string, args ...any) {
	sl.mu.RLock()
	span := sl.span
	logger := sl.logger
	sl.mu.RUnlock()

	if logger == nil {
		return
	}

	// Create context with trace information (if span available)
	var ctx context.Context
	if span != nil {
		ctx = WithTraceContext(context.Background(), span.TraceID, span.SpanID)
	} else {
		ctx = context.Background()
	}

	// Log via observable logger
	switch level {
	case slog.LevelDebug:
		logger.DebugContext(ctx, msg, args...)
	case slog.LevelInfo:
		logger.InfoContext(ctx, msg, args...)
	case slog.LevelWarn:
		logger.WarnContext(ctx, msg, args...)
	case slog.LevelError:
		logger.ErrorContext(ctx, msg, args...)
	}

	// Add log event to span (if span available)
	if span != nil {
		sl.addLogEventToSpan(level, msg, args)
	}
}

// addLogEventToSpan adds a log as a span event.
func (sl *SpanLogger) addLogEventToSpan(level slog.Level, msg string, args []any) {
	sl.mu.RLock()
	span := sl.span
	sl.mu.RUnlock()

	if span == nil {
		return
	}

	// Convert args to map
	attrs := make(map[string]interface{})
	attrs["log.level"] = levelToString(level)
	attrs["log.message"] = msg

	for i := 0; i < len(args); i += 2 {
		if i+1 < len(args) {
			key := fmt.Sprintf("%v", args[i])
			attrs[key] = args[i+1]
		}
	}

	// Add event to span
	eventName := fmt.Sprintf("log.%s", levelToString(level))
	span.AddEvent(eventName, attrs)
}

// levelToString converts slog.Level to string.
func levelToString(level slog.Level) string {
	switch level {
	case slog.LevelDebug:
		return "debug"
	case slog.LevelInfo:
		return "info"
	case slog.LevelWarn:
		return "warn"
	case slog.LevelError:
		return "error"
	default:
		return "unknown"
	}
}

// LogCorrelationQuery provides querying capabilities for log-trace correlation.
type LogCorrelationQuery struct {
	collector *TraceCollector
}

// NewLogCorrelationQuery creates a new query engine for log-trace correlation.
//
// Parameters:
//   - collector: TraceCollector to query
//
// Returns:
//   - *LogCorrelationQuery: Query engine
//
// Example:
//
//	query := NewLogCorrelationQuery(traceCollector)
//	spans := query.FindSpansWithLogs("error", "database")
func NewLogCorrelationQuery(collector *TraceCollector) *LogCorrelationQuery {
	return &LogCorrelationQuery{
		collector: collector,
	}
}

// FindSpansWithLogs finds spans that contain log events matching criteria.
//
// Parameters:
//   - level: Log level to match (empty = all levels)
//   - messageSubstring: Substring to match in log messages (empty = all messages)
//
// Returns:
//   - []*Span: Spans containing matching log events
//
// Example:
//
//	// Find spans with error logs
//	spans := query.FindSpansWithLogs("error", "")
//
//	// Find spans with logs about database
//	spans := query.FindSpansWithLogs("", "database")
func (q *LogCorrelationQuery) FindSpansWithLogs(level, messageSubstring string) []*Span {
	if q.collector == nil {
		return nil
	}

	allSpans := q.collector.GetAllSpans()
	matching := make([]*Span, 0)

	for _, span := range allSpans {
		if q.spanMatchesLogCriteria(span, level, messageSubstring) {
			matching = append(matching, span)
		}
	}

	return matching
}

// spanMatchesLogCriteria checks if a span has log events matching criteria.
func (q *LogCorrelationQuery) spanMatchesLogCriteria(span *Span, level, messageSubstring string) bool {
	if len(span.Events) == 0 {
		return false
	}

	for _, event := range span.Events {
		// Check if event is a log event
		if !isLogEvent(event.Name) {
			continue
		}

		// Check level if specified
		if level != "" {
			eventLevel, ok := event.Attributes["log.level"].(string)
			if !ok || eventLevel != level {
				continue
			}
		}

		// Check message substring if specified
		if messageSubstring != "" {
			eventMsg, ok := event.Attributes["log.message"].(string)
			if !ok {
				continue
			}
			if !contains(eventMsg, messageSubstring) {
				continue
			}
		}

		// Matches criteria
		return true
	}

	return false
}

// isLogEvent checks if an event name indicates a log event.
func isLogEvent(name string) bool {
	return name == "log.debug" || name == "log.info" ||
		name == "log.warn" || name == "log.error"
}

// contains checks if s contains substr (case-sensitive).
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (len(substr) == 0 || indexSubstring(s, substr) >= 0)
}

// indexSubstring returns the index of substr in s, or -1 if not found.
func indexSubstring(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

// GetLogsForSpan extracts all log events from a span.
//
// Parameters:
//   - span: Span to extract logs from
//
// Returns:
//   - []*LogEntry: Log entries from span events
//
// Example:
//
//	logs := query.GetLogsForSpan(span)
//	for _, log := range logs {
//	    fmt.Printf("[%s] %s\n", log.Level, log.Message)
//	}
func (q *LogCorrelationQuery) GetLogsForSpan(span *Span) []*LogEntry {
	if span == nil {
		return nil
	}

	logs := make([]*LogEntry, 0)

	for _, event := range span.Events {
		if !isLogEvent(event.Name) {
			continue
		}

		log := &LogEntry{
			Timestamp: event.Timestamp,
			TraceID:   span.TraceID,
			SpanID:    span.SpanID,
			Fields:    make(map[string]interface{}),
		}

		// Extract level
		if levelStr, ok := event.Attributes["log.level"].(string); ok {
			log.Level = LogLevel(levelStr)
		}

		// Extract message
		if msg, ok := event.Attributes["log.message"].(string); ok {
			log.Message = msg
		}

		// Extract other fields
		for key, value := range event.Attributes {
			if key != "log.level" && key != "log.message" {
				log.Fields[key] = value
			}
		}

		logs = append(logs, log)
	}

	return logs
}

// GetLogsForTrace retrieves all logs across all spans in a trace.
//
// Parameters:
//   - traceID: Trace ID to query
//
// Returns:
//   - []*LogEntry: All log entries in the trace, sorted by timestamp
//
// Example:
//
//	logs := query.GetLogsForTrace("trace_abc123")
//	for _, log := range logs {
//	    fmt.Printf("%s [%s] %s\n", log.Timestamp, log.Level, log.Message)
//	}
func (q *LogCorrelationQuery) GetLogsForTrace(traceID string) []*LogEntry {
	if q.collector == nil {
		return nil
	}

	spans := q.collector.GetTraceSpans(traceID)
	if len(spans) == 0 {
		return nil
	}

	// Collect all logs from all spans
	allLogs := make([]*LogEntry, 0)
	for _, span := range spans {
		logs := q.GetLogsForSpan(span)
		allLogs = append(allLogs, logs...)
	}

	// Sort by timestamp
	sortLogsByTimestamp(allLogs)

	return allLogs
}

// sortLogsByTimestamp sorts log entries by timestamp (oldest first).
func sortLogsByTimestamp(logs []*LogEntry) {
	// Simple bubble sort - sufficient for small log collections
	n := len(logs)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			if logs[j].Timestamp.After(logs[j+1].Timestamp) {
				logs[j], logs[j+1] = logs[j+1], logs[j]
			}
		}
	}
}

// LogStats represents statistics about logs in a span or trace.
type LogStats struct {
	// Total number of log events
	TotalLogs int `json:"total_logs"`

	// Log counts by level
	DebugCount int `json:"debug_count"`
	InfoCount  int `json:"info_count"`
	WarnCount  int `json:"warn_count"`
	ErrorCount int `json:"error_count"`

	// Time range
	FirstLogTime time.Time `json:"first_log_time,omitempty"`
	LastLogTime  time.Time `json:"last_log_time,omitempty"`
}

// GetLogStatsForSpan calculates log statistics for a span.
//
// Parameters:
//   - span: Span to analyze
//
// Returns:
//   - *LogStats: Log statistics
//
// Example:
//
//	stats := query.GetLogStatsForSpan(span)
//	fmt.Printf("Span has %d logs (%d errors)\n", stats.TotalLogs, stats.ErrorCount)
func (q *LogCorrelationQuery) GetLogStatsForSpan(span *Span) *LogStats {
	logs := q.GetLogsForSpan(span)
	return calculateLogStats(logs)
}

// GetLogStatsForTrace calculates log statistics for an entire trace.
//
// Parameters:
//   - traceID: Trace ID to analyze
//
// Returns:
//   - *LogStats: Log statistics
//
// Example:
//
//	stats := query.GetLogStatsForTrace("trace_abc123")
//	if stats.ErrorCount > 0 {
//	    fmt.Println("Trace has errors!")
//	}
func (q *LogCorrelationQuery) GetLogStatsForTrace(traceID string) *LogStats {
	logs := q.GetLogsForTrace(traceID)
	return calculateLogStats(logs)
}

// calculateLogStats computes statistics from log entries.
func calculateLogStats(logs []*LogEntry) *LogStats {
	stats := &LogStats{}

	if len(logs) == 0 {
		return stats
	}

	stats.TotalLogs = len(logs)
	stats.FirstLogTime = logs[0].Timestamp
	stats.LastLogTime = logs[len(logs)-1].Timestamp

	for _, log := range logs {
		switch log.Level {
		case LogLevelDebug:
			stats.DebugCount++
		case LogLevelInfo:
			stats.InfoCount++
		case LogLevelWarn:
			stats.WarnCount++
		case LogLevelError:
			stats.ErrorCount++
		}
	}

	return stats
}

// FindTracesWithErrorLogs finds traces that contain error logs.
//
// Returns:
//   - []string: Trace IDs that have error logs
//
// Example:
//
//	traceIDs := query.FindTracesWithErrorLogs()
//	for _, tid := range traceIDs {
//	    fmt.Printf("Trace %s has errors\n", tid)
//	}
func (q *LogCorrelationQuery) FindTracesWithErrorLogs() []string {
	if q.collector == nil {
		return nil
	}

	allSpans := q.collector.GetAllSpans()
	traceIDsWithErrors := make(map[string]bool)

	for _, span := range allSpans {
		if q.spanMatchesLogCriteria(span, "error", "") {
			traceIDsWithErrors[span.TraceID] = true
		}
	}

	// Convert map to slice
	result := make([]string, 0, len(traceIDsWithErrors))
	for traceID := range traceIDsWithErrors {
		result = append(result, traceID)
	}

	return result
}
