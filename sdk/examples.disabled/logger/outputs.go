//go:build ignore

// outputs.go - Output implementations for the logger plugin
package main

import (
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"log/syslog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"text/template"
	"time"
)

// FileOutput writes logs to a file with rotation support
type FileOutput struct {
	path        string
	format      string
	formatter   LogFormatter
	file        *os.File
	mu          sync.Mutex
	size        int64
	maxSize     int64
	rotateIndex int
	config      OutputConfig
}

// NewFileOutput creates a new file output
func NewFileOutput(cfg OutputConfig) (*FileOutput, error) {
	if cfg.Path == "" {
		return nil, fmt.Errorf("file path is required")
	}

	// Ensure directory exists
	dir := filepath.Dir(cfg.Path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create directory %s: %w", dir, err)
	}

	// Open file for appending
	file, err := os.OpenFile(cfg.Path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return nil, fmt.Errorf("failed to open file %s: %w", cfg.Path, err)
	}

	// Get file size
	info, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, fmt.Errorf("failed to stat file: %w", err)
	}

	// Create formatter
	formatter, err := createFormatter(cfg)
	if err != nil {
		file.Close()
		return nil, fmt.Errorf("failed to create formatter: %w", err)
	}

	return &FileOutput{
		path:      cfg.Path,
		format:    cfg.Format,
		formatter: formatter,
		file:      file,
		size:      info.Size(),
		maxSize:   100 * 1024 * 1024, // 100MB default
		config:    cfg,
	}, nil
}

// Write writes a log entry to the file
func (o *FileOutput) Write(entry *LogEntry) error {
	o.mu.Lock()
	defer o.mu.Unlock()

	// Format the entry
	data, err := o.formatter.Format(entry)
	if err != nil {
		return fmt.Errorf("failed to format entry: %w", err)
	}

	// Write to file
	n, err := o.file.Write(data)
	if err != nil {
		return fmt.Errorf("failed to write to file: %w", err)
	}

	o.size += int64(n)

	// Check if rotation is needed
	if o.maxSize > 0 && o.size >= o.maxSize {
		return o.Rotate()
	}

	return nil
}

// Rotate performs file rotation
func (o *FileOutput) Rotate() error {
	// Close current file
	if err := o.file.Close(); err != nil {
		return fmt.Errorf("failed to close file: %w", err)
	}

	// Generate rotation filename
	timestamp := time.Now().Format("20060102-150405")
	ext := filepath.Ext(o.path)
	base := strings.TrimSuffix(o.path, ext)
	rotatedPath := fmt.Sprintf("%s.%s%s", base, timestamp, ext)

	// Rename current file
	if err := os.Rename(o.path, rotatedPath); err != nil {
		return fmt.Errorf("failed to rotate file: %w", err)
	}

	// Compress if needed (in background)
	go o.compressRotated(rotatedPath)

	// Open new file
	file, err := os.OpenFile(o.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("failed to open new file: %w", err)
	}

	o.file = file
	o.size = 0
	o.rotateIndex++

	return nil
}

// compressRotated compresses a rotated log file
func (o *FileOutput) compressRotated(path string) {
	// Open source file
	src, err := os.Open(path)
	if err != nil {
		return
	}
	defer src.Close()

	// Create compressed file
	dst, err := os.Create(path + ".gz")
	if err != nil {
		return
	}
	defer dst.Close()

	// Create gzip writer
	gz := gzip.NewWriter(dst)
	defer gz.Close()

	// Copy data
	if _, err := io.Copy(gz, src); err != nil {
		return
	}

	// Close gzip writer
	if err := gz.Close(); err != nil {
		return
	}

	// Remove original file
	os.Remove(path)
}

// Close closes the file
func (o *FileOutput) Close() error {
	o.mu.Lock()
	defer o.mu.Unlock()

	if o.file != nil {
		return o.file.Close()
	}
	return nil
}

// Type returns the output type
func (o *FileOutput) Type() string {
	return "file"
}

// Format returns the output format
func (o *FileOutput) Format() string {
	return o.format
}

// StreamOutput writes logs to an io.Writer (stdout/stderr)
type StreamOutput struct {
	writer    io.Writer
	format    string
	formatter LogFormatter
	mu        sync.Mutex
	config    OutputConfig
}

// NewStreamOutput creates a new stream output
func NewStreamOutput(w io.Writer, cfg OutputConfig) (*StreamOutput, error) {
	formatter, err := createFormatter(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create formatter: %w", err)
	}

	return &StreamOutput{
		writer:    w,
		format:    cfg.Format,
		formatter: formatter,
		config:    cfg,
	}, nil
}

// Write writes a log entry to the stream
func (o *StreamOutput) Write(entry *LogEntry) error {
	o.mu.Lock()
	defer o.mu.Unlock()

	data, err := o.formatter.Format(entry)
	if err != nil {
		return fmt.Errorf("failed to format entry: %w", err)
	}

	if _, err := o.writer.Write(data); err != nil {
		return fmt.Errorf("failed to write to stream: %w", err)
	}

	return nil
}

// Close is a no-op for stream outputs
func (o *StreamOutput) Close() error {
	return nil
}

// Type returns the output type
func (o *StreamOutput) Type() string {
	if o.writer == os.Stdout {
		return "stdout"
	} else if o.writer == os.Stderr {
		return "stderr"
	}
	return "stream"
}

// Format returns the output format
func (o *StreamOutput) Format() string {
	return o.format
}

// SyslogOutput writes logs to syslog
type SyslogOutput struct {
	writer    *syslog.Writer
	format    string
	formatter LogFormatter
	config    OutputConfig
}

// NewSyslogOutput creates a new syslog output
func NewSyslogOutput(cfg OutputConfig) (*SyslogOutput, error) {
	// Connect to syslog
	writer, err := syslog.New(syslog.LOG_INFO|syslog.LOG_LOCAL0, "gometa-logger")
	if err != nil {
		return nil, fmt.Errorf("failed to connect to syslog: %w", err)
	}

	formatter, err := createFormatter(cfg)
	if err != nil {
		writer.Close()
		return nil, fmt.Errorf("failed to create formatter: %w", err)
	}

	return &SyslogOutput{
		writer:    writer,
		format:    cfg.Format,
		formatter: formatter,
		config:    cfg,
	}, nil
}

// Write writes a log entry to syslog
func (o *SyslogOutput) Write(entry *LogEntry) error {
	// Format the entry (without timestamp for syslog)
	entryWithoutTime := *entry
	data, err := o.formatter.Format(&entryWithoutTime)
	if err != nil {
		return fmt.Errorf("failed to format entry: %w", err)
	}

	// Write to syslog based on level
	message := strings.TrimSpace(string(data))
	switch entry.Level {
	case "debug":
		return o.writer.Debug(message)
	case "info":
		return o.writer.Info(message)
	case "warn":
		return o.writer.Warning(message)
	case "error":
		return o.writer.Err(message)
	default:
		return o.writer.Info(message)
	}
}

// Close closes the syslog connection
func (o *SyslogOutput) Close() error {
	if o.writer != nil {
		return o.writer.Close()
	}
	return nil
}

// Type returns the output type
func (o *SyslogOutput) Type() string {
	return "syslog"
}

// Format returns the output format
func (o *SyslogOutput) Format() string {
	return o.format
}

// LogFormatter interface for different log formats
type LogFormatter interface {
	Format(entry *LogEntry) ([]byte, error)
}

// createFormatter creates a formatter based on configuration
func createFormatter(cfg OutputConfig) (LogFormatter, error) {
	switch cfg.Format {
	case "json":
		return &JSONFormatter{
			prettyPrint: cfg.PrettyPrint,
			fields:      cfg.Fields,
		}, nil
	case "text":
		return &TextFormatter{
			template:   cfg.Template,
			timeFormat: cfg.TimeFormat,
			fields:     cfg.Fields,
		}, nil
	case "structured":
		return &StructuredFormatter{
			timeFormat: cfg.TimeFormat,
			fields:     cfg.Fields,
		}, nil
	default:
		// Default to text
		return &TextFormatter{
			timeFormat: cfg.TimeFormat,
			fields:     cfg.Fields,
		}, nil
	}
}

// JSONFormatter formats logs as JSON
type JSONFormatter struct {
	prettyPrint bool
	fields      map[string]string
}

// Format formats an entry as JSON
func (f *JSONFormatter) Format(entry *LogEntry) ([]byte, error) {
	// Merge additional fields
	if f.fields != nil {
		if entry.Fields == nil {
			entry.Fields = make(map[string]interface{})
		}
		for k, v := range f.fields {
			entry.Fields[k] = v
		}
	}

	if f.prettyPrint {
		return json.MarshalIndent(entry, "", "  ")
	}

	data, err := json.Marshal(entry)
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

// TextFormatter formats logs as plain text
type TextFormatter struct {
	template   string
	timeFormat string
	fields     map[string]string
	tmpl       *template.Template
}

// Format formats an entry as text
func (f *TextFormatter) Format(entry *LogEntry) ([]byte, error) {
	if f.timeFormat == "" {
		f.timeFormat = "2006-01-02 15:04:05"
	}

	// Use template if provided
	if f.template != "" {
		if f.tmpl == nil {
			tmpl, err := template.New("log").Parse(f.template)
			if err != nil {
				return nil, fmt.Errorf("invalid template: %w", err)
			}
			f.tmpl = tmpl
		}

		var buf strings.Builder
		if err := f.tmpl.Execute(&buf, entry); err != nil {
			return nil, fmt.Errorf("template execution failed: %w", err)
		}
		return []byte(buf.String() + "\n"), nil
	}

	// Default format
	var buf strings.Builder

	// Write timestamp
	buf.WriteString(entry.Timestamp.Format(f.timeFormat))
	buf.WriteString(" ")

	// Write level
	buf.WriteString(fmt.Sprintf("[%-5s]", strings.ToUpper(entry.Level)))
	buf.WriteString(" ")

	// Write message
	buf.WriteString(entry.Message)

	// Write fields
	if len(entry.Fields) > 0 || len(f.fields) > 0 {
		buf.WriteString(" ")
		first := true

		// Write entry fields
		for k, v := range entry.Fields {
			if !first {
				buf.WriteString(" ")
			}
			buf.WriteString(fmt.Sprintf("%s=%v", k, v))
			first = false
		}

		// Write formatter fields
		for k, v := range f.fields {
			if !first {
				buf.WriteString(" ")
			}
			buf.WriteString(fmt.Sprintf("%s=%s", k, v))
			first = false
		}
	}

	// Write source info if available
	if entry.Source != "" {
		buf.WriteString(fmt.Sprintf(" [%s", entry.Source))
		if entry.Function != "" {
			buf.WriteString(fmt.Sprintf(":%s", entry.Function))
		}
		if entry.Line > 0 {
			buf.WriteString(fmt.Sprintf(":%d", entry.Line))
		}
		buf.WriteString("]")
	}

	buf.WriteString("\n")

	return []byte(buf.String()), nil
}

// StructuredFormatter formats logs in a structured key=value format
type StructuredFormatter struct {
	timeFormat string
	fields     map[string]string
}

// Format formats an entry in structured format
func (f *StructuredFormatter) Format(entry *LogEntry) ([]byte, error) {
	if f.timeFormat == "" {
		f.timeFormat = "2006-01-02T15:04:05.000Z07:00"
	}

	var buf strings.Builder

	// Write standard fields
	buf.WriteString(fmt.Sprintf("time=%s ", entry.Timestamp.Format(f.timeFormat)))
	buf.WriteString(fmt.Sprintf("level=%s ", entry.Level))
	buf.WriteString(fmt.Sprintf("msg=%q ", entry.Message))

	// Write entry fields
	for k, v := range entry.Fields {
		buf.WriteString(fmt.Sprintf("%s=%v ", k, v))
	}

	// Write formatter fields
	for k, v := range f.fields {
		buf.WriteString(fmt.Sprintf("%s=%s ", k, v))
	}

	// Write source info
	if entry.Source != "" {
		buf.WriteString(fmt.Sprintf("source=%s ", entry.Source))
	}
	if entry.Function != "" {
		buf.WriteString(fmt.Sprintf("function=%s ", entry.Function))
	}
	if entry.Line > 0 {
		buf.WriteString(fmt.Sprintf("line=%d ", entry.Line))
	}

	buf.WriteString("\n")

	return []byte(buf.String()), nil
}
