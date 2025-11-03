// Package testing provides test logging utilities for plugin testing
package testing

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

// LogEntry represents a single log entry
type LogEntry struct {
	Level     string
	Message   string
	Fields    map[string]interface{}
	Timestamp time.Time
}

// TestLogger provides logging for tests
type TestLogger struct {
	logs   []LogEntry
	mu     sync.RWMutex
	silent bool
}

// NewTestLogger creates a new test logger
func NewTestLogger() *TestLogger {
	return &TestLogger{
		logs:   []LogEntry{},
		silent: true, // Silent by default in tests
	}
}

// SetSilent configures whether to suppress output
func (l *TestLogger) SetSilent(silent bool) {
	l.silent = silent
}

// Debug logs a debug message
func (l *TestLogger) Debug(msg string, fields ...interface{}) {
	l.log("DEBUG", msg, fields...)
}

// Info logs an info message
func (l *TestLogger) Info(msg string, fields ...interface{}) {
	l.log("INFO", msg, fields...)
}

// Warn logs a warning message
func (l *TestLogger) Warn(msg string, fields ...interface{}) {
	l.log("WARN", msg, fields...)
}

// Error logs an error message
func (l *TestLogger) Error(msg string, fields ...interface{}) {
	l.log("ERROR", msg, fields...)
}

// Fatal logs a fatal message (doesn't exit in test mode)
func (l *TestLogger) Fatal(msg string, fields ...interface{}) {
	l.log("FATAL", msg, fields...)
}

// log records a log entry
func (l *TestLogger) log(level, msg string, fields ...interface{}) {
	entry := LogEntry{
		Level:     level,
		Message:   msg,
		Fields:    l.parseFields(fields...),
		Timestamp: time.Now(),
	}

	l.mu.Lock()
	l.logs = append(l.logs, entry)
	l.mu.Unlock()

	if !l.silent {
		fmt.Printf("[%s] %s %s %v\n", entry.Timestamp.Format("15:04:05"), level, msg, entry.Fields)
	}
}

// parseFields converts field pairs to a map
func (l *TestLogger) parseFields(fields ...interface{}) map[string]interface{} {
	result := make(map[string]interface{})

	for i := 0; i < len(fields)-1; i += 2 {
		key := fmt.Sprintf("%v", fields[i])
		value := fields[i+1]
		result[key] = value
	}

	// Handle odd number of fields
	if len(fields)%2 != 0 {
		result["extra"] = fields[len(fields)-1]
	}

	return result
}

// GetLogs returns all log entries
func (l *TestLogger) GetLogs() []LogEntry {
	l.mu.RLock()
	defer l.mu.RUnlock()

	// Return a copy to prevent external modification
	logs := make([]LogEntry, len(l.logs))
	copy(logs, l.logs)
	return logs
}

// GetLogsByLevel returns logs of a specific level
func (l *TestLogger) GetLogsByLevel(level string) []LogEntry {
	l.mu.RLock()
	defer l.mu.RUnlock()

	var filtered []LogEntry
	for _, entry := range l.logs {
		if entry.Level == level {
			filtered = append(filtered, entry)
		}
	}
	return filtered
}

// ContainsMessage checks if any log contains the message
func (l *TestLogger) ContainsMessage(message string) bool {
	l.mu.RLock()
	defer l.mu.RUnlock()

	for _, entry := range l.logs {
		if strings.Contains(entry.Message, message) {
			return true
		}
	}
	return false
}

// ContainsError checks if any error was logged
func (l *TestLogger) ContainsError() bool {
	l.mu.RLock()
	defer l.mu.RUnlock()

	for _, entry := range l.logs {
		if entry.Level == "ERROR" || entry.Level == "FATAL" {
			return true
		}
	}
	return false
}

// Reset clears all logs
func (l *TestLogger) Reset() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.logs = []LogEntry{}
}

// Count returns the total number of log entries
func (l *TestLogger) Count() int {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return len(l.logs)
}

// CountByLevel returns the count of logs for a specific level
func (l *TestLogger) CountByLevel(level string) int {
	l.mu.RLock()
	defer l.mu.RUnlock()

	count := 0
	for _, entry := range l.logs {
		if entry.Level == level {
			count++
		}
	}
	return count
}

// String returns a formatted string of all logs
func (l *TestLogger) String() string {
	l.mu.RLock()
	defer l.mu.RUnlock()

	var builder strings.Builder
	for _, entry := range l.logs {
		builder.WriteString(fmt.Sprintf("[%s] %s: %s",
			entry.Timestamp.Format("15:04:05"),
			entry.Level,
			entry.Message))

		if len(entry.Fields) > 0 {
			builder.WriteString(fmt.Sprintf(" %v", entry.Fields))
		}
		builder.WriteString("\n")
	}
	return builder.String()
}

// TestMetrics provides metrics collection for tests
type TestMetrics struct {
	metrics map[string]interface{}
	timers  map[string]*Timer
	mu      sync.RWMutex
}

// NewTestMetrics creates a new test metrics collector
func NewTestMetrics() *TestMetrics {
	return &TestMetrics{
		metrics: make(map[string]interface{}),
		timers:  make(map[string]*Timer),
	}
}

// Record records a metric value
func (m *TestMetrics) Record(name string, value interface{}) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.metrics[name] = value
}

// Increment increments a counter metric
func (m *TestMetrics) Increment(name string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if val, exists := m.metrics[name]; exists {
		if count, ok := val.(int); ok {
			m.metrics[name] = count + 1
			return
		}
	}
	m.metrics[name] = 1
}

// StartTimer starts a timer for a metric
func (m *TestMetrics) StartTimer(name string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.timers[name] = &Timer{
		start: time.Now(),
	}
}

// StopTimer stops a timer and records the duration
func (m *TestMetrics) StopTimer(name string) time.Duration {
	m.mu.Lock()
	defer m.mu.Unlock()

	timer, exists := m.timers[name]
	if !exists {
		return 0
	}

	duration := time.Since(timer.start)
	m.metrics[name+"_duration"] = duration
	delete(m.timers, name)
	return duration
}

// Get retrieves a metric value
func (m *TestMetrics) Get(name string) (interface{}, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	value, exists := m.metrics[name]
	return value, exists
}

// GetAll returns all metrics
func (m *TestMetrics) GetAll() map[string]interface{} {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// Return a copy
	result := make(map[string]interface{})
	for k, v := range m.metrics {
		result[k] = v
	}
	return result
}

// Reset clears all metrics
func (m *TestMetrics) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.metrics = make(map[string]interface{})
	m.timers = make(map[string]*Timer)
}

// Timer represents a timing measurement
type Timer struct {
	start time.Time
}

// MetricsSummary provides a summary of collected metrics
type MetricsSummary struct {
	metrics *TestMetrics
}

// NewMetricsSummary creates a new metrics summary
func NewMetricsSummary(metrics *TestMetrics) *MetricsSummary {
	return &MetricsSummary{metrics: metrics}
}

// String returns a formatted metrics summary
func (s *MetricsSummary) String() string {
	metrics := s.metrics.GetAll()

	var builder strings.Builder
	builder.WriteString("Metrics Summary:\n")
	builder.WriteString(strings.Repeat("-", 40) + "\n")

	// Sort keys for consistent output
	var keys []string
	for k := range metrics {
		keys = append(keys, k)
	}

	for _, key := range keys {
		value := metrics[key]

		switch v := value.(type) {
		case time.Duration:
			builder.WriteString(fmt.Sprintf("  %-30s: %v\n", key, v))
		case float64:
			builder.WriteString(fmt.Sprintf("  %-30s: %.2f\n", key, v))
		case int:
			builder.WriteString(fmt.Sprintf("  %-30s: %d\n", key, v))
		default:
			builder.WriteString(fmt.Sprintf("  %-30s: %v\n", key, v))
		}
	}

	return builder.String()
}

// LogAnalyzer analyzes log entries for patterns
type LogAnalyzer struct {
	logger *TestLogger
}

// NewLogAnalyzer creates a new log analyzer
func NewLogAnalyzer(logger *TestLogger) *LogAnalyzer {
	return &LogAnalyzer{logger: logger}
}

// AnalyzeErrors analyzes error patterns in logs
func (a *LogAnalyzer) AnalyzeErrors() map[string]int {
	errors := make(map[string]int)

	for _, entry := range a.logger.GetLogsByLevel("ERROR") {
		errors[entry.Message]++
	}

	return errors
}

// GetTimeline returns a timeline of log events
func (a *LogAnalyzer) GetTimeline() []TimelineEvent {
	logs := a.logger.GetLogs()
	timeline := make([]TimelineEvent, 0, len(logs))

	for _, entry := range logs {
		timeline = append(timeline, TimelineEvent{
			Time:    entry.Timestamp,
			Level:   entry.Level,
			Message: entry.Message,
		})
	}

	return timeline
}

// TimelineEvent represents an event in the timeline
type TimelineEvent struct {
	Time    time.Time
	Level   string
	Message string
}

// GetDuration returns the duration between first and last log
func (a *LogAnalyzer) GetDuration() time.Duration {
	logs := a.logger.GetLogs()
	if len(logs) < 2 {
		return 0
	}

	return logs[len(logs)-1].Timestamp.Sub(logs[0].Timestamp)
}
