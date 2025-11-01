//go:build ignore

// logger/main.go - A production-ready logger plugin demonstrating SDK usage
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/hashicorp/go-hclog"
	"github.com/kousha/gometa/modules/plugin"
)

// LoggerPlugin is a comprehensive logger plugin that demonstrates SDK usage
// with multiple output formats, destinations, and advanced features
type LoggerPlugin struct {
	name        string
	version     string
	description string
	author      string
	logger      hclog.Logger
	config      *LoggerConfig
	outputs     []LogOutput
	buffer      *LogBuffer
	rotator     *LogRotator
	mu          sync.RWMutex
	stats       *LogStats
}

// LoggerConfig defines the configuration for the logger plugin
type LoggerConfig struct {
	// Output configuration
	Outputs []OutputConfig `json:"outputs"`

	// Buffer configuration for performance
	BufferEnabled bool   `json:"buffer_enabled"`
	BufferSize    int    `json:"buffer_size"`
	FlushInterval string `json:"flush_interval"`  // Duration as string (e.g., "5s")

	// Rotation configuration
	RotationEnabled   bool   `json:"rotation_enabled"`
	MaxFileSize       int64  `json:"max_file_size"`       // bytes
	MaxAge            int    `json:"max_age"`            // days
	MaxBackups        int    `json:"max_backups"`
	CompressRotated   bool   `json:"compress_rotated"`

	// Filtering
	MinLevel      string   `json:"min_level"`      // debug, info, warn, error
	IncludeFields []string `json:"include_fields"` // fields to include
	ExcludeFields []string `json:"exclude_fields"` // fields to exclude

	// Performance
	AsyncWrite    bool `json:"async_write"`
	MaxConcurrent int  `json:"max_concurrent"`
}

// OutputConfig defines configuration for a single output destination
type OutputConfig struct {
	Type        string            `json:"type"`        // file, stdout, stderr, syslog
	Format      string            `json:"format"`      // json, text, structured
	Path        string            `json:"path"`        // for file type
	TimeFormat  string            `json:"time_format"` // time format string
	Template    string            `json:"template"`    // for text format
	PrettyPrint bool              `json:"pretty_print"` // for json format
	Fields      map[string]string `json:"fields"`      // additional fields
}

// LogOutput interface for different output destinations
type LogOutput interface {
	Write(entry *LogEntry) error
	Close() error
	Type() string
	Format() string
}

// LogEntry represents a single log entry
type LogEntry struct {
	Timestamp   time.Time              `json:"timestamp"`
	Level       string                 `json:"level"`
	Message     string                 `json:"message"`
	Fields      map[string]interface{} `json:"fields,omitempty"`
	Source      string                 `json:"source,omitempty"`
	Function    string                 `json:"function,omitempty"`
	Line        int                    `json:"line,omitempty"`
}

// LogBuffer provides buffering for performance
type LogBuffer struct {
	entries    []*LogEntry
	maxSize    int
	mu         sync.Mutex
	flushTimer *time.Timer
}

// LogRotator handles log file rotation
type LogRotator struct {
	maxSize       int64
	maxAge        time.Duration
	maxBackups    int
	compress      bool
	currentSize   int64
	currentFile   *os.File
	mu            sync.Mutex
}

// LogStats tracks logging statistics
type LogStats struct {
	TotalEntries   int64
	TotalBytes     int64
	ErrorCount     int64
	DroppedEntries int64
	LastError      error
	StartTime      time.Time
	mu             sync.RWMutex
}

// NewLoggerPlugin creates a new logger plugin instance
func NewLoggerPlugin() *LoggerPlugin {
	return &LoggerPlugin{
		name:        "logger",
		version:     "1.0.0",
		description: "Production-ready logger plugin demonstrating SDK capabilities",
		author:      "GoMeta SDK Examples",
		stats: &LogStats{
			StartTime: time.Now(),
		},
	}
}

// Name returns the plugin name
func (p *LoggerPlugin) Name() string {
	return p.name
}

// Version returns the plugin version
func (p *LoggerPlugin) Version() string {
	return p.version
}

// Metadata returns plugin metadata
func (p *LoggerPlugin) Metadata() *plugin.PluginMetadata {
	return &plugin.PluginMetadata{
		Name:        p.name,
		Version:     p.version,
		Description: p.description,
		Author:      p.author,
	}
}

// ProtocolVersion returns the plugin protocol version
func (p *LoggerPlugin) ProtocolVersion() int {
	return 1
}

// Capabilities returns plugin capabilities
func (p *LoggerPlugin) Capabilities() *plugin.PluginCapabilities {
	return &plugin.PluginCapabilities{
		CanTransform: true,  // Can transform log data
		IsAsync:      true,  // Supports async operations
		CustomCapabilities: map[string]bool{
			"buffering":     true,
			"rotation":      true,
			"multi-output":  true,
			"statistics":    true,
			"filtering":     true,
			"compression":   true,
		},
		SupportedFormats: []string{"json", "text", "structured"},
	}
}

// Init initializes the logger plugin with configuration
func (p *LoggerPlugin) Init(config *plugin.PluginConfig) error {
	// Parse configuration
	cfg := &LoggerConfig{
		BufferSize:    1000,
		FlushInterval: "5s",
		MaxFileSize:   100 * 1024 * 1024, // 100MB
		MaxAge:        7,
		MaxBackups:    3,
		MinLevel:      "info",
		MaxConcurrent: 10,
	}

	if configJSON, ok := config.Options["config"]; ok {
		if err := json.Unmarshal([]byte(configJSON), cfg); err != nil {
			return fmt.Errorf("failed to parse config: %w", err)
		}
	}

	p.config = cfg

	// Initialize outputs
	if err := p.initializeOutputs(); err != nil {
		return fmt.Errorf("failed to initialize outputs: %w", err)
	}

	// Initialize buffer if enabled
	if cfg.BufferEnabled {
		p.buffer = &LogBuffer{
			entries: make([]*LogEntry, 0, cfg.BufferSize),
			maxSize: cfg.BufferSize,
		}
		p.startFlushTimer()
	}

	// Initialize rotator if enabled
	if cfg.RotationEnabled {
		p.rotator = &LogRotator{
			maxSize:    cfg.MaxFileSize,
			maxAge:     time.Duration(cfg.MaxAge) * 24 * time.Hour,
			maxBackups: cfg.MaxBackups,
			compress:   cfg.CompressRotated,
		}
	}

	return nil
}

// Process handles logging requests (internal method)
func (p *LoggerPlugin) Process(input *plugin.PluginInput) error {
	// Parse input data
	var logData struct {
		Level   string                 `json:"level"`
		Message string                 `json:"message"`
		Fields  map[string]interface{} `json:"fields"`
		Source  string                 `json:"source"`
		Function string                `json:"function"`
		Line    int                    `json:"line"`
	}

	if err := json.Unmarshal(input.Data, &logData); err != nil {
		return fmt.Errorf("failed to parse log data: %w", err)
	}

	if logData.Message == "" {
		return fmt.Errorf("no log message provided")
	}

	level := logData.Level
	if level == "" {
		level = "info"
	}

	// Check minimum level
	if !p.shouldLog(level) {
		// Silently skip logs below minimum level
		return nil
	}

	// Create log entry
	entry := &LogEntry{
		Timestamp: time.Now(),
		Level:     level,
		Message:   logData.Message,
		Fields:    make(map[string]interface{}),
	}

	// Add fields from input
	if logData.Fields != nil {
		for k, v := range logData.Fields {
			if p.shouldIncludeField(k) {
				entry.Fields[k] = v
			}
		}
	}

	// Add source information if available
	entry.Source = logData.Source
	entry.Function = logData.Function
	entry.Line = logData.Line

	// Process the entry
	if p.config.BufferEnabled {
		p.bufferEntry(entry)
	} else {
		if err := p.writeEntry(entry); err != nil {
			p.recordError(err)
			return fmt.Errorf("failed to write log entry: %w", err)
		}
	}

	// Update statistics
	p.updateStats(entry)

	return nil
}

// Execute implements the Plugin interface
func (p *LoggerPlugin) Execute(ctx context.Context, input *plugin.PluginInput) (*plugin.PluginOutput, error) {
	metrics := plugin.NewExecutionMetrics()

	// Parse input based on type
	switch input.Type {
	case "log":
		if err := p.Process(input); err != nil {
			metrics.Complete()
			return &plugin.PluginOutput{
				Success:  false,
				Errors:   []string{err.Error()},
				Metrics:  metrics,
			}, nil
		}

	case "flush":
		if err := p.flush(); err != nil {
			metrics.Complete()
			return &plugin.PluginOutput{
				Success:  false,
				Errors:   []string{err.Error()},
				Metrics:  metrics,
			}, nil
		}

	case "rotate":
		if err := p.rotate(); err != nil {
			metrics.Complete()
			return &plugin.PluginOutput{
				Success:  false,
				Errors:   []string{err.Error()},
				Metrics:  metrics,
			}, nil
		}

	case "stats":
		stats := p.getStats()
		data, _ := json.Marshal(stats)
		metrics.Complete()
		return &plugin.PluginOutput{
			Success: true,
			Data:    data,
			Metrics: metrics,
		}, nil

	default:
		metrics.Complete()
		return &plugin.PluginOutput{
			Success:  false,
			Errors:   []string{fmt.Sprintf("unknown operation type: %s", input.Type)},
			Metrics:  metrics,
		}, nil
	}

	metrics.Complete()
	return &plugin.PluginOutput{
		Success: true,
		Metrics: metrics,
	}, nil
}

// Shutdown performs cleanup
func (p *LoggerPlugin) Shutdown() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	// Flush any remaining buffered entries
	if p.buffer != nil {
		p.flush()
	}

	// Close all outputs
	for _, output := range p.outputs {
		if err := output.Close(); err != nil {
			return fmt.Errorf("failed to close output %s: %w", output.Type(), err)
		}
	}

	return nil
}

// initializeOutputs creates output instances based on configuration
func (p *LoggerPlugin) initializeOutputs() error {
	p.outputs = make([]LogOutput, 0, len(p.config.Outputs))

	// Default to stdout if no outputs configured
	if len(p.config.Outputs) == 0 {
		p.config.Outputs = []OutputConfig{
			{
				Type:   "stdout",
				Format: "text",
			},
		}
	}

	for _, cfg := range p.config.Outputs {
		output, err := p.createOutput(cfg)
		if err != nil {
			return fmt.Errorf("failed to create output %s: %w", cfg.Type, err)
		}
		p.outputs = append(p.outputs, output)
	}

	return nil
}

// createOutput creates a specific output instance
func (p *LoggerPlugin) createOutput(cfg OutputConfig) (LogOutput, error) {
	switch cfg.Type {
	case "file":
		return NewFileOutput(cfg)
	case "stdout":
		return NewStreamOutput(os.Stdout, cfg)
	case "stderr":
		return NewStreamOutput(os.Stderr, cfg)
	case "syslog":
		return NewSyslogOutput(cfg)
	default:
		return nil, fmt.Errorf("unsupported output type: %s", cfg.Type)
	}
}

// shouldLog checks if the log level meets minimum threshold
func (p *LoggerPlugin) shouldLog(level string) bool {
	levels := map[string]int{
		"debug": 0,
		"info":  1,
		"warn":  2,
		"error": 3,
	}

	minLevel, ok := levels[p.config.MinLevel]
	if !ok {
		minLevel = 1 // default to info
	}

	currentLevel, ok := levels[level]
	if !ok {
		currentLevel = 1 // default to info
	}

	return currentLevel >= minLevel
}

// shouldIncludeField checks if a field should be included in output
func (p *LoggerPlugin) shouldIncludeField(field string) bool {
	// Check exclude list first
	for _, excluded := range p.config.ExcludeFields {
		if field == excluded {
			return false
		}
	}

	// If include list is empty, include all non-excluded
	if len(p.config.IncludeFields) == 0 {
		return true
	}

	// Check include list
	for _, included := range p.config.IncludeFields {
		if field == included {
			return true
		}
	}

	return false
}

// bufferEntry adds an entry to the buffer
func (p *LoggerPlugin) bufferEntry(entry *LogEntry) {
	p.buffer.mu.Lock()
	defer p.buffer.mu.Unlock()

	p.buffer.entries = append(p.buffer.entries, entry)

	// Flush if buffer is full
	if len(p.buffer.entries) >= p.buffer.maxSize {
		go p.flush()
	}
}

// writeEntry writes a log entry to all outputs
func (p *LoggerPlugin) writeEntry(entry *LogEntry) error {
	var lastErr error

	if p.config.AsyncWrite {
		var wg sync.WaitGroup
		errCh := make(chan error, len(p.outputs))

		for _, output := range p.outputs {
			wg.Add(1)
			go func(out LogOutput) {
				defer wg.Done()
				if err := out.Write(entry); err != nil {
					errCh <- err
				}
			}(output)
		}

		wg.Wait()
		close(errCh)

		for err := range errCh {
			lastErr = err
		}
	} else {
		for _, output := range p.outputs {
			if err := output.Write(entry); err != nil {
				lastErr = err
			}
		}
	}

	return lastErr
}

// flush writes all buffered entries
func (p *LoggerPlugin) flush() error {
	if p.buffer == nil {
		return nil
	}

	p.buffer.mu.Lock()
	entries := p.buffer.entries
	p.buffer.entries = make([]*LogEntry, 0, p.buffer.maxSize)
	p.buffer.mu.Unlock()

	for _, entry := range entries {
		if err := p.writeEntry(entry); err != nil {
			p.recordError(err)
		}
	}

	return nil
}

// rotate performs log rotation
func (p *LoggerPlugin) rotate() error {
	if p.rotator == nil {
		return fmt.Errorf("rotation not enabled")
	}

	// Rotate file outputs
	for _, output := range p.outputs {
		if fileOutput, ok := output.(*FileOutput); ok {
			if err := fileOutput.Rotate(); err != nil {
				return fmt.Errorf("failed to rotate %s: %w", fileOutput.path, err)
			}
		}
	}

	return nil
}

// startFlushTimer starts the periodic flush timer
func (p *LoggerPlugin) startFlushTimer() {
	if p.buffer == nil || p.config.FlushInterval == "" {
		return
	}

	duration, err := time.ParseDuration(p.config.FlushInterval)
	if err != nil {
		// Default to 5 seconds if parsing fails
		duration = 5 * time.Second
	}

	ticker := time.NewTicker(duration)
	go func() {
		for range ticker.C {
			p.flush()
		}
	}()
}

// updateStats updates logging statistics
func (p *LoggerPlugin) updateStats(entry *LogEntry) {
	p.stats.mu.Lock()
	defer p.stats.mu.Unlock()

	p.stats.TotalEntries++

	// Estimate entry size
	data, _ := json.Marshal(entry)
	p.stats.TotalBytes += int64(len(data))
}

// recordError records an error in statistics
func (p *LoggerPlugin) recordError(err error) {
	p.stats.mu.Lock()
	defer p.stats.mu.Unlock()

	p.stats.ErrorCount++
	p.stats.LastError = err
}

// getStats returns current statistics
func (p *LoggerPlugin) getStats() map[string]interface{} {
	p.stats.mu.RLock()
	defer p.stats.mu.RUnlock()

	uptime := time.Since(p.stats.StartTime)

	stats := map[string]interface{}{
		"total_entries":   p.stats.TotalEntries,
		"total_bytes":     p.stats.TotalBytes,
		"error_count":     p.stats.ErrorCount,
		"dropped_entries": p.stats.DroppedEntries,
		"uptime_seconds":  uptime.Seconds(),
		"entries_per_sec": float64(p.stats.TotalEntries) / uptime.Seconds(),
		"bytes_per_sec":   float64(p.stats.TotalBytes) / uptime.Seconds(),
	}

	if p.stats.LastError != nil {
		stats["last_error"] = p.stats.LastError.Error()
	}

	return stats
}

// Example usage - this would typically be in a separate main package
// func main() {
//     plugin := NewLoggerPlugin()
//     // Plugin would be registered with the GoMeta plugin system
// }