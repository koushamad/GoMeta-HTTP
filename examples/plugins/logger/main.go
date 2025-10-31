package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	pluginpkg "github.com/kousha/gometa/modules/plugin"
)

// LoggerPlugin implements the Plugin interface for logging functionality
type LoggerPlugin struct {
	config     *pluginpkg.PluginConfig
	logFile    *os.File
	entryCount int
}

// LogEntry represents a single log entry
type LogEntry struct {
	Timestamp time.Time              `json:"timestamp"`
	Level     string                 `json:"level"`
	Message   string                 `json:"message"`
	Fields    map[string]interface{} `json:"fields,omitempty"`
}

// Init initializes the logger plugin
func (p *LoggerPlugin) Init(config *pluginpkg.PluginConfig) error {
	if err := config.ValidateConfig(); err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}

	p.config = config

	// Open log file
	logPath := fmt.Sprintf("%s/plugin.log", config.WorkDir)
	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return fmt.Errorf("failed to open log file: %w", err)
	}

	p.logFile = f
	p.entryCount = 0

	log.Printf("[Logger Plugin] Initialized with log file: %s\n", logPath)
	return nil
}

// Execute processes logging requests
func (p *LoggerPlugin) Execute(ctx context.Context, input *pluginpkg.PluginInput) (*pluginpkg.PluginOutput, error) {
	metrics := pluginpkg.NewExecutionMetrics()
	defer metrics.Complete()

	if err := input.ValidateInput(); err != nil {
		return &pluginpkg.PluginOutput{
			Success: false,
			Errors:  []string{err.Error()},
			Metrics: metrics,
		}, nil
	}

	// Parse log entry from input data
	var entry LogEntry
	if err := json.Unmarshal(input.Data, &entry); err != nil {
		return &pluginpkg.PluginOutput{
			Success: false,
			Errors:  []string{fmt.Sprintf("invalid log entry format: %v", err)},
			Metrics: metrics,
		}, nil
	}

	// Set timestamp if not provided
	if entry.Timestamp.IsZero() {
		entry.Timestamp = time.Now()
	}

	// Write log entry
	if err := p.writeLogEntry(&entry); err != nil {
		return &pluginpkg.PluginOutput{
			Success: false,
			Errors:  []string{fmt.Sprintf("failed to write log: %v", err)},
			Metrics: metrics,
		}, nil
	}

	p.entryCount++
	metrics.LinesProcessed = 1
	metrics.FilesAffected = 1

	// Return success with entry count
	resultData, _ := json.Marshal(map[string]interface{}{
		"entries_logged": p.entryCount,
		"log_file":       fmt.Sprintf("%s/plugin.log", p.config.WorkDir),
	})

	return &pluginpkg.PluginOutput{
		Success: true,
		Data:    resultData,
		Metrics: metrics,
	}, nil
}

// writeLogEntry writes a log entry to the log file
func (p *LoggerPlugin) writeLogEntry(entry *LogEntry) error {
	// Format: [TIMESTAMP] LEVEL: MESSAGE {fields}
	logLine := fmt.Sprintf("[%s] %s: %s",
		entry.Timestamp.Format(time.RFC3339),
		entry.Level,
		entry.Message)

	if len(entry.Fields) > 0 {
		fieldsJSON, _ := json.Marshal(entry.Fields)
		logLine += fmt.Sprintf(" %s", fieldsJSON)
	}

	logLine += "\n"

	_, err := p.logFile.WriteString(logLine)
	if err != nil {
		return err
	}

	return p.logFile.Sync()
}

// Capabilities returns the plugin's capabilities
func (p *LoggerPlugin) Capabilities() *pluginpkg.PluginCapabilities {
	return pluginpkg.NewPluginCapabilities().
		WithCustomCapability("log", true).
		WithCustomCapability("structured-logging", true).
		WithCustomCapability("file-output", true).
		WithCustomCapability("timestamp-auto", true).
		WithCustomCapability("field-support", true).
		WithAsync()
}

// ProtocolVersion returns the supported protocol version
func (p *LoggerPlugin) ProtocolVersion() int {
	return 1
}

// Metadata returns plugin metadata
func (p *LoggerPlugin) Metadata() *pluginpkg.PluginMetadata {
	return &pluginpkg.PluginMetadata{
		Name:        "logger",
		Version:     "1.0.0",
		Author:      "GoMeta Team",
		Description: "Example logging plugin that writes structured logs to a file",
		Capabilities: []string{
			"log",
			"structured-logging",
		},
		EntryPoint: "logger",
		Config: map[string]interface{}{
			"type": "logger",
		},
	}
}

// Shutdown cleans up plugin resources
func (p *LoggerPlugin) Shutdown() error {
	log.Printf("[Logger Plugin] Shutting down (logged %d entries)\n", p.entryCount)

	if p.logFile != nil {
		return p.logFile.Close()
	}

	return nil
}

func main() {
	pluginpkg.ServePlugin(&LoggerPlugin{})
}
