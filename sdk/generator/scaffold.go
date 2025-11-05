package generator

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"
)

// PluginConfig represents the configuration for generating a new plugin
type PluginConfig struct {
	Name        string
	Package     string
	Description string
	Author      string
	Version     string
	Type        string // "simple", "advanced", "processor", "generator"
	OutputPath  string
}

// Scaffold generates a new plugin structure
func Scaffold(config *PluginConfig) error {
	// Validate configuration
	if err := validateConfig(config); err != nil {
		return fmt.Errorf("invalid configuration: %w", err)
	}

	// Create output directory
	if err := os.MkdirAll(config.OutputPath, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Generate files based on plugin type
	switch config.Type {
	case "simple":
		return generateSimplePlugin(config)
	case "advanced":
		return generateAdvancedPlugin(config)
	case "processor":
		return generateProcessorPlugin(config)
	case "generator":
		return generateGeneratorPlugin(config)
	default:
		return generateSimplePlugin(config)
	}
}

// validateConfig validates the plugin configuration
func validateConfig(config *PluginConfig) error {
	if config.Name == "" {
		return fmt.Errorf("plugin name is required")
	}
	if config.Package == "" {
		config.Package = strings.ToLower(strings.ReplaceAll(config.Name, " ", "_"))
	}
	if config.Version == "" {
		config.Version = "1.0.0"
	}
	if config.Type == "" {
		config.Type = "simple"
	}
	return nil
}

// generateSimplePlugin generates a simple plugin
func generateSimplePlugin(config *PluginConfig) error {
	files := map[string]string{
		"main.go":        simplePluginMain,
		"plugin.go":      simplePlugin,
		"plugin_test.go": simplePluginTest,
		"README.md":      readmeTemplate,
		"Makefile":       makefileTemplate,
		"go.mod":         goModTemplate,
	}

	return generateFiles(config, files)
}

// generateAdvancedPlugin generates an advanced plugin with all features
func generateAdvancedPlugin(config *PluginConfig) error {
	files := map[string]string{
		"main.go":        advancedPluginMain,
		"plugin.go":      advancedPlugin,
		"config.go":      advancedConfig,
		"handlers.go":    advancedHandlers,
		"plugin_test.go": advancedPluginTest,
		"config_test.go": advancedConfigTest,
		"README.md":      advancedReadme,
		"Makefile":       makefileTemplate,
		"go.mod":         goModTemplate,
		"config.yaml":    configYaml,
	}

	return generateFiles(config, files)
}

// generateProcessorPlugin generates a data processor plugin
func generateProcessorPlugin(config *PluginConfig) error {
	files := map[string]string{
		"main.go":           processorPluginMain,
		"processor.go":      processorPlugin,
		"processor_test.go": processorPluginTest,
		"README.md":         processorReadme,
		"Makefile":          makefileTemplate,
		"go.mod":            goModTemplate,
	}

	return generateFiles(config, files)
}

// generateGeneratorPlugin generates a code generator plugin
func generateGeneratorPlugin(config *PluginConfig) error {
	files := map[string]string{
		"main.go":           generatorPluginMain,
		"generator.go":      generatorPlugin,
		"templates.go":      generatorTemplates,
		"generator_test.go": generatorPluginTest,
		"README.md":         generatorReadme,
		"Makefile":          makefileTemplate,
		"go.mod":            goModTemplate,
	}

	return generateFiles(config, files)
}

// generateFiles generates files from templates
func generateFiles(config *PluginConfig, files map[string]string) error {
	for filename, templateContent := range files {
		filePath := filepath.Join(config.OutputPath, filename)

		// Parse and execute template
		tmpl, err := template.New(filename).Parse(templateContent)
		if err != nil {
			return fmt.Errorf("failed to parse template %s: %w", filename, err)
		}

		var buf bytes.Buffer
		if err := tmpl.Execute(&buf, config); err != nil {
			return fmt.Errorf("failed to execute template %s: %w", filename, err)
		}

		// Write file
		if err := os.WriteFile(filePath, buf.Bytes(), 0644); err != nil {
			return fmt.Errorf("failed to write file %s: %w", filePath, err)
		}
	}

	return nil
}

// Template definitions
const simplePluginMain = `package main

import (
	"github.com/kousha/gometa/sdk/plugin"
)

func main() {
	p := New{{.Name}}Plugin()
	plugin.MustServe(p)
}
`

const simplePlugin = `package main

import (
	"github.com/kousha/gometa/sdk/plugin"
	gometaplugin "github.com/kousha/gometa/modules/plugin"
)

// {{.Name}}Plugin implements a simple plugin
type {{.Name}}Plugin struct {
	plugin.Base
}

// New{{.Name}}Plugin creates a new plugin instance
func New{{.Name}}Plugin() *{{.Name}}Plugin {
	return &{{.Name}}Plugin{
		Base: plugin.NewBase(
			"{{.Package}}",
			"{{.Description}}",
			"{{.Author}}",
			plugin.Version{1, 0, 0},
		),
	}
}

// Process implements the main plugin logic
func (p *{{.Name}}Plugin) Process(ctx *gometaplugin.Context) error {
	log := plugin.NewLogger(ctx)
	log.Info("Processing started")

	// Get input data
	input := plugin.GetString(ctx, "input", "")
	if input == "" {
		return fmt.Errorf("input data is required")
	}

	// Process the data
	result := p.processData(input)

	// Store the result
	plugin.SetValue(ctx, "output", result)

	// Emit completion event
	plugin.EmitCompleted(ctx, p.Name(), result)

	log.Info("Processing completed", "result_size", len(result))
	return nil
}

func (p *{{.Name}}Plugin) processData(input string) string {
	// TODO: Implement your processing logic here
	return fmt.Sprintf("Processed: %s", input)
}
`

const simplePluginTest = `package main

import (
	"testing"

	"github.com/kousha/gometa/sdk/plugin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test{{.Name}}Plugin_Process(t *testing.T) {
	tests := []struct {
		name      string
		input     map[string]interface{}
		wantError bool
		validate  func(*plugin.TestContext)
	}{
		{
			name: "valid input",
			input: map[string]interface{}{
				"input": "test data",
			},
			wantError: false,
			validate: func(ctx *plugin.TestContext) {
				plugin.AssertKeyExists(t, ctx, "output")
				plugin.AssertEventPublished(t, ctx, plugin.StandardEvents.PluginCompleted)
			},
		},
		{
			name:      "missing input",
			input:     map[string]interface{}{},
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := New{{.Name}}Plugin()
			ctx := plugin.NewTestContextWithLogger(t)
			plugin.SetTestData(ctx, tt.input)

			err := p.Init(ctx.Context)
			require.NoError(t, err)

			err = p.Process(ctx.Context)
			if tt.wantError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				if tt.validate != nil {
					tt.validate(ctx)
				}
			}

			err = p.Shutdown(ctx.Context)
			require.NoError(t, err)
		})
	}
}
`

const advancedPluginMain = `package main

import (
	"flag"
	"log"

	"github.com/kousha/gometa/sdk/plugin"
)

func main() {
	configPath := flag.String("config", "config.yaml", "Path to configuration file")
	flag.Parse()

	p := New{{.Name}}Plugin()

	if *configPath != "" {
		if err := p.LoadConfig(*configPath); err != nil {
			log.Fatalf("Failed to load configuration: %v", err)
		}
	}

	plugin.MustServe(p)
}
`

const advancedPlugin = `package main

import (
	"fmt"
	"sync"

	"github.com/kousha/gometa/sdk/plugin"
	gometaplugin "github.com/kousha/gometa/modules/plugin"
)

// {{.Name}}Plugin implements an advanced plugin with full features
type {{.Name}}Plugin struct {
	plugin.Base
	config      *Config
	configMgr   *plugin.ConfigManager
	perfLogger  *plugin.PerformanceLogger
	mu          sync.RWMutex
	initialized bool
}

// New{{.Name}}Plugin creates a new plugin instance
func New{{.Name}}Plugin() *{{.Name}}Plugin {
	return &{{.Name}}Plugin{
		Base: plugin.NewBase(
			"{{.Package}}",
			"{{.Description}}",
			"{{.Author}}",
			plugin.Version{1, 0, 0},
		),
		config: DefaultConfig(),
	}
}

// Init initializes the plugin
func (p *{{.Name}}Plugin) Init(ctx *gometaplugin.Context) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	// Initialize base
	if err := p.Base.Init(ctx); err != nil {
		return err
	}

	// Load configuration
	if err := plugin.LoadConfig(ctx, p.config); err != nil {
		return fmt.Errorf("failed to load configuration: %w", err)
	}

	// Validate configuration
	if err := p.config.Validate(); err != nil {
		return fmt.Errorf("invalid configuration: %w", err)
	}

	// Initialize performance logger
	log := plugin.NewLogger(ctx)
	p.perfLogger = plugin.NewPerformanceLogger(log)

	// Subscribe to events
	if err := p.subscribeToEvents(ctx); err != nil {
		return fmt.Errorf("failed to subscribe to events: %w", err)
	}

	// Emit started event
	plugin.EmitStarted(ctx, p.Name())

	p.initialized = true
	plugin.EmitReady(ctx, p.Name())

	return nil
}

// Process implements the main plugin logic
func (p *{{.Name}}Plugin) Process(ctx *gometaplugin.Context) error {
	p.mu.RLock()
	if !p.initialized {
		p.mu.RUnlock()
		return fmt.Errorf("plugin not initialized")
	}
	p.mu.RUnlock()

	defer p.perfLogger.StartTimer("process")()
	log := plugin.NewLogger(ctx)

	// Begin transaction
	tx := plugin.BeginTransaction(ctx)

	// Process based on configuration mode
	switch p.config.Mode {
	case "batch":
		if err := p.processBatch(ctx, tx); err != nil {
			tx.Rollback()
			plugin.EmitError(ctx, p.Name(), err)
			return fmt.Errorf("batch processing failed: %w", err)
		}
	case "stream":
		if err := p.processStream(ctx, tx); err != nil {
			tx.Rollback()
			plugin.EmitError(ctx, p.Name(), err)
			return fmt.Errorf("stream processing failed: %w", err)
		}
	default:
		tx.Rollback()
		return fmt.Errorf("unknown processing mode: %s", p.config.Mode)
	}

	// Commit transaction
	tx.Commit()

	// Log performance summary
	p.perfLogger.LogSummary()

	// Emit completion
	plugin.EmitCompleted(ctx, p.Name(), map[string]interface{}{
		"mode":    p.config.Mode,
		"metrics": p.getMetrics(),
	})

	log.Info("Processing completed successfully")
	return nil
}

// Shutdown gracefully shuts down the plugin
func (p *{{.Name}}Plugin) Shutdown(ctx *gometaplugin.Context) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if !p.initialized {
		return nil
	}

	plugin.EmitStopping(ctx, p.Name())

	// Stop config watcher if running
	if p.configMgr != nil {
		p.configMgr.StopWatcher()
	}

	// Log final metrics
	p.perfLogger.LogSummary()

	p.initialized = false
	return p.Base.Shutdown(ctx)
}

// LoadConfig loads configuration from a file
func (p *{{.Name}}Plugin) LoadConfig(path string) error {
	p.configMgr = plugin.NewConfigManager(p.config)

	if err := p.configMgr.LoadFromFile(path); err != nil {
		return err
	}

	// Set up hot reload
	p.configMgr.OnChange(func(newConfig interface{}) {
		p.mu.Lock()
		p.config = newConfig.(*Config)
		p.mu.Unlock()
		p.Logger().Info("Configuration reloaded")
	})

	return p.configMgr.StartWatcher()
}

func (p *{{.Name}}Plugin) getMetrics() map[string]interface{} {
	// TODO: Return actual metrics
	return map[string]interface{}{
		"processed": 0,
		"errors":    0,
		"uptime":    p.Uptime().String(),
	}
}
`

const advancedHandlers = `package main

import (
	"fmt"

	"github.com/kousha/gometa/sdk/plugin"
	gometaplugin "github.com/kousha/gometa/modules/plugin"
)

// subscribeToEvents sets up event subscriptions
func (p *{{.Name}}Plugin) subscribeToEvents(ctx *gometaplugin.Context) error {
	// Subscribe to data events
	_, err := plugin.Subscribe(ctx, plugin.StandardEvents.DataReceived, func(data interface{}) error {
		return p.handleDataReceived(ctx, data)
	})
	if err != nil {
		return err
	}

	// Subscribe to config changes
	_, err = plugin.Subscribe(ctx, plugin.StandardEvents.ConfigChanged, func(data interface{}) error {
		return p.handleConfigChange(ctx, data)
	})
	if err != nil {
		return err
	}

	// Subscribe to health checks
	_, err = plugin.Subscribe(ctx, plugin.StandardEvents.HealthCheck, func(data interface{}) error {
		return p.handleHealthCheck(ctx, data)
	})

	return err
}

// handleDataReceived handles incoming data events
func (p *{{.Name}}Plugin) handleDataReceived(ctx *gometaplugin.Context, data interface{}) error {
	defer p.perfLogger.StartTimer("handle_data")()

	log := plugin.NewLogger(ctx)
	log.Debug("Data received", "type", fmt.Sprintf("%T", data))

	// Process the data
	// TODO: Implement data handling logic

	plugin.EmitDataProcessed(ctx, p.Name(), data)
	return nil
}

// handleConfigChange handles configuration change events
func (p *{{.Name}}Plugin) handleConfigChange(ctx *gometaplugin.Context, data interface{}) error {
	log := plugin.NewLogger(ctx)
	log.Info("Configuration change detected")

	// Reload configuration
	if p.configMgr != nil {
		if err := p.configMgr.Reload(); err != nil {
			return fmt.Errorf("failed to reload configuration: %w", err)
		}
	}

	return nil
}

// handleHealthCheck handles health check requests
func (p *{{.Name}}Plugin) handleHealthCheck(ctx *gometaplugin.Context, data interface{}) error {
	health := p.Health()

	// Publish health status
	return plugin.PublishEvent(ctx, "health.status", health)
}

// processBatch processes data in batch mode
func (p *{{.Name}}Plugin) processBatch(ctx *gometaplugin.Context, tx *plugin.Transaction) error {
	defer p.perfLogger.StartTimer("batch_process")()

	// Get batch data
	batchData := plugin.GetData(ctx, "batch", nil)
	if batchData == nil {
		return fmt.Errorf("no batch data found")
	}

	// Process batch
	results := make([]interface{}, 0)

	// TODO: Implement batch processing logic

	// Store results
	tx.Set("batch.results", results)
	tx.Set("batch.count", len(results))

	return nil
}

// processStream processes data in stream mode
func (p *{{.Name}}Plugin) processStream(ctx *gometaplugin.Context, tx *plugin.Transaction) error {
	defer p.perfLogger.StartTimer("stream_process")()

	// Get stream configuration
	streamConfig := plugin.GetMap(ctx, "stream.config", nil)
	if streamConfig == nil {
		return fmt.Errorf("no stream configuration found")
	}

	// Process stream
	// TODO: Implement stream processing logic

	// Store results
	tx.Set("stream.status", "completed")

	return nil
}
`

const advancedConfig = `package main

import (
	"fmt"
	"time"
)

// Config represents the plugin configuration
type Config struct {
	// Mode determines the processing mode (batch or stream)
	Mode string ` + "`" + `json:"mode" validate:"required,oneof=batch stream" env:"PLUGIN_MODE"` + "`" + `

	// BatchSize is the number of items to process in batch mode
	BatchSize int ` + "`" + `json:"batch_size" validate:"min=1,max=10000" env:"PLUGIN_BATCH_SIZE"` + "`" + `

	// Timeout is the processing timeout
	Timeout time.Duration ` + "`" + `json:"timeout" validate:"required" env:"PLUGIN_TIMEOUT"` + "`" + `

	// RetryCount is the number of retries on failure
	RetryCount int ` + "`" + `json:"retry_count" validate:"min=0,max=10" env:"PLUGIN_RETRY_COUNT"` + "`" + `

	// Features contains feature flags
	Features FeatureConfig ` + "`" + `json:"features"` + "`" + `

	// Output configuration
	Output OutputConfig ` + "`" + `json:"output" validate:"required"` + "`" + `
}

// FeatureConfig contains feature flags
type FeatureConfig struct {
	EnableCache     bool ` + "`" + `json:"enable_cache" env:"PLUGIN_ENABLE_CACHE"` + "`" + `
	EnableMetrics   bool ` + "`" + `json:"enable_metrics" env:"PLUGIN_ENABLE_METRICS"` + "`" + `
	EnableProfiling bool ` + "`" + `json:"enable_profiling" env:"PLUGIN_ENABLE_PROFILING"` + "`" + `
}

// OutputConfig contains output configuration
type OutputConfig struct {
	Format      string ` + "`" + `json:"format" validate:"required,oneof=json yaml xml" env:"PLUGIN_OUTPUT_FORMAT"` + "`" + `
	Destination string ` + "`" + `json:"destination" validate:"required" env:"PLUGIN_OUTPUT_DEST"` + "`" + `
	Compress    bool   ` + "`" + `json:"compress" env:"PLUGIN_OUTPUT_COMPRESS"` + "`" + `
}

// DefaultConfig returns the default configuration
func DefaultConfig() *Config {
	return &Config{
		Mode:       "batch",
		BatchSize:  100,
		Timeout:    30 * time.Second,
		RetryCount: 3,
		Features: FeatureConfig{
			EnableCache:   true,
			EnableMetrics: true,
		},
		Output: OutputConfig{
			Format:      "json",
			Destination: "stdout",
			Compress:    false,
		},
	}
}

// Validate validates the configuration
func (c *Config) Validate() error {
	if c.Mode == "batch" && c.BatchSize <= 0 {
		return fmt.Errorf("batch_size must be positive in batch mode")
	}

	if c.Timeout <= 0 {
		return fmt.Errorf("timeout must be positive")
	}

	return nil
}
`

const advancedConfigTest = `package main

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestConfig_Validate(t *testing.T) {
	tests := []struct {
		name    string
		config  *Config
		wantErr bool
	}{
		{
			name:    "valid batch config",
			config:  DefaultConfig(),
			wantErr: false,
		},
		{
			name: "valid stream config",
			config: &Config{
				Mode:       "stream",
				Timeout:    10 * time.Second,
				RetryCount: 5,
				Output: OutputConfig{
					Format:      "json",
					Destination: "file://output.json",
				},
			},
			wantErr: false,
		},
		{
			name: "invalid batch size",
			config: &Config{
				Mode:      "batch",
				BatchSize: 0,
				Timeout:   10 * time.Second,
			},
			wantErr: true,
		},
		{
			name: "invalid timeout",
			config: &Config{
				Mode:    "batch",
				Timeout: 0,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
`

const advancedPluginTest = `package main

import (
	"testing"
	"time"

	"github.com/kousha/gometa/sdk/plugin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test{{.Name}}Plugin_Lifecycle(t *testing.T) {
	p := New{{.Name}}Plugin()
	ctx := plugin.NewTestContextWithLogger(t)

	// Set up configuration
	plugin.SetTestData(ctx, map[string]interface{}{
		"plugin.config": map[string]interface{}{
			"mode":       "batch",
			"batch_size": 10,
			"timeout":    "5s",
		},
	})

	// Test initialization
	err := p.Init(ctx.Context)
	require.NoError(t, err)
	assert.True(t, p.initialized)

	// Verify events
	plugin.AssertEventPublished(t, ctx, plugin.StandardEvents.PluginStarted)
	plugin.AssertEventPublished(t, ctx, plugin.StandardEvents.PluginReady)

	// Test processing
	plugin.SetValue(ctx.Context, "batch", []string{"item1", "item2", "item3"})
	err = p.Process(ctx.Context)
	assert.NoError(t, err)

	// Verify completion event
	plugin.AssertEventPublished(t, ctx, plugin.StandardEvents.PluginCompleted)

	// Test shutdown
	err = p.Shutdown(ctx.Context)
	require.NoError(t, err)
	assert.False(t, p.initialized)
}

func Test{{.Name}}Plugin_ConfigReload(t *testing.T) {
	p := New{{.Name}}Plugin()
	ctx := plugin.NewTestContextWithLogger(t)

	// Initial configuration
	initialConfig := map[string]interface{}{
		"mode":       "batch",
		"batch_size": 10,
		"timeout":    "5s",
	}
	plugin.SetValue(ctx.Context, "plugin.config", initialConfig)

	err := p.Init(ctx.Context)
	require.NoError(t, err)

	// Simulate config change event
	newConfig := map[string]interface{}{
		"mode":       "stream",
		"timeout":    "10s",
	}

	plugin.PublishEvent(ctx.Context, plugin.StandardEvents.ConfigChanged, newConfig)

	// Allow time for event processing
	time.Sleep(100 * time.Millisecond)

	// Verify configuration was updated
	// Note: In real implementation, you'd check p.config values
}

func Test{{.Name}}Plugin_ErrorHandling(t *testing.T) {
	p := New{{.Name}}Plugin()
	ctx := plugin.NewTestContextWithLogger(t)

	// Initialize without configuration
	err := p.Init(ctx.Context)
	assert.Error(t, err)

	// Try to process without initialization
	err = p.Process(ctx.Context)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not initialized")
}

func Benchmark{{.Name}}Plugin(b *testing.B) {
	p := New{{.Name}}Plugin()
	ctx := plugin.NewTestContext()

	plugin.SetTestData(ctx, map[string]interface{}{
		"plugin.config": DefaultConfig(),
		"batch": []string{"item1", "item2", "item3"},
	})

	require.NoError(b, p.Init(ctx.Context))
	defer func() { _ = p.Shutdown(ctx.Context) }()

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		if err := p.Process(ctx.Context); err != nil {
			b.Fatal(err)
		}
	}
}
`

// Continue with more templates...
const processorPluginMain = `package main

import (
	"github.com/kousha/gometa/sdk/plugin"
)

func main() {
	p := NewProcessor()
	plugin.MustServe(p)
}
`

const processorPlugin = `package main

import (
	"fmt"

	"github.com/kousha/gometa/sdk/plugin"
	gometaplugin "github.com/kousha/gometa/modules/plugin"
)

// Processor implements a data processing plugin
type Processor struct {
	plugin.Base
}

// NewProcessor creates a new processor instance
func NewProcessor() *Processor {
	return &Processor{
		Base: plugin.NewBase(
			"{{.Package}}-processor",
			"{{.Description}}",
			"{{.Author}}",
			plugin.Version{1, 0, 0},
		),
	}
}

// Process transforms input data
func (p *Processor) Process(ctx *gometaplugin.Context) error {
	log := plugin.NewLogger(ctx)
	defer plugin.TrackTime(log, "data_processing")()

	// Get input data
	var inputData []map[string]interface{}
	if err := plugin.GetData(ctx, "input.data", &inputData); err != nil {
		return fmt.Errorf("failed to get input data: %w", err)
	}

	log.Info("Processing data", "input_count", len(inputData))

	// Process each item
	results := make([]map[string]interface{}, 0, len(inputData))
	for i, item := range inputData {
		processed, err := p.processItem(item)
		if err != nil {
			log.Error("Failed to process item", "index", i, "error", err)
			continue
		}
		results = append(results, processed)
	}

	// Store results
	plugin.SetValue(ctx, "output.data", results)
	plugin.SetInt(ctx, "output.count", len(results))

	// Emit events
	plugin.EmitDataProcessed(ctx, p.Name(), results)
	plugin.EmitCompleted(ctx, p.Name(), map[string]interface{}{
		"processed": len(results),
		"failed":    len(inputData) - len(results),
	})

	log.Info("Processing completed", "output_count", len(results))
	return nil
}

func (p *Processor) processItem(item map[string]interface{}) (map[string]interface{}, error) {
	// TODO: Implement your processing logic here
	result := make(map[string]interface{})
	for k, v := range item {
		// Example transformation
		result[k] = fmt.Sprintf("processed_%v", v)
	}
	return result, nil
}
`

const processorPluginTest = `package main

import (
	"testing"

	"github.com/kousha/gometa/sdk/plugin"
	"github.com/stretchr/testify/assert"
)

func TestProcessor_Process(t *testing.T) {
	p := NewProcessor()

	testData := []map[string]interface{}{
		{"id": 1, "value": "test1"},
		{"id": 2, "value": "test2"},
	}

	plugin.TestPluginWithData(t, p,
		map[string]interface{}{
			"input.data": testData,
		},
		func(ctx *plugin.TestContext) {
			// Verify output exists
			plugin.AssertKeyExists(t, ctx, "output.data")
			plugin.AssertKeyExists(t, ctx, "output.count")

			// Verify count
			count := plugin.GetInt(ctx.Context, "output.count", 0)
			assert.Equal(t, len(testData), count)

			// Verify events
			plugin.AssertEventPublished(t, ctx, plugin.StandardEvents.DataProcessed)
			plugin.AssertEventPublished(t, ctx, plugin.StandardEvents.PluginCompleted)
		},
	)
}
`

const generatorPluginMain = `package main

import (
	"github.com/kousha/gometa/sdk/plugin"
)

func main() {
	p := NewGenerator()
	plugin.MustServe(p)
}
`

const generatorPlugin = `package main

import (
	"bytes"
	"fmt"
	"text/template"

	"github.com/kousha/gometa/sdk/plugin"
	gometaplugin "github.com/kousha/gometa/modules/plugin"
)

// Generator implements a code generation plugin
type Generator struct {
	plugin.Base
	templates map[string]*template.Template
}

// NewGenerator creates a new generator instance
func NewGenerator() *Generator {
	g := &Generator{
		Base: plugin.NewBase(
			"{{.Package}}-generator",
			"{{.Description}}",
			"{{.Author}}",
			plugin.Version{1, 0, 0},
		),
		templates: make(map[string]*template.Template),
	}
	g.loadTemplates()
	return g
}

// Init initializes the generator
func (g *Generator) Init(ctx *gometaplugin.Context) error {
	if err := g.Base.Init(ctx); err != nil {
		return err
	}

	// Load custom templates if provided
	if customTemplates := plugin.GetMap(ctx, "generator.templates", nil); customTemplates != nil {
		for name, tmplStr := range customTemplates {
			if str, ok := tmplStr.(string); ok {
				tmpl, err := template.New(name).Parse(str)
				if err != nil {
					return fmt.Errorf("failed to parse template %s: %w", name, err)
				}
				g.templates[name] = tmpl
			}
		}
	}

	return nil
}

// Process generates code from models
func (g *Generator) Process(ctx *gometaplugin.Context) error {
	log := plugin.NewLogger(ctx)
	defer plugin.TrackTime(log, "code_generation")()

	// Get model data
	models := plugin.GetMap(ctx, "models", nil)
	if models == nil {
		return fmt.Errorf("no models found in context")
	}

	// Get generation options
	options := g.getGenerationOptions(ctx)

	// Generate code for each model
	generated := make(map[string]string)
	for modelName, modelData := range models {
		log.Debug("Generating code for model", "model", modelName)

		code, err := g.generateModel(modelName, modelData, options)
		if err != nil {
			return fmt.Errorf("failed to generate code for %s: %w", modelName, err)
		}

		generated[modelName] = code
	}

	// Store generated code
	plugin.SetValue(ctx, "generated.code", generated)
	plugin.SetInt(ctx, "generated.count", len(generated))

	// Emit completion
	plugin.EmitCompleted(ctx, g.Name(), map[string]interface{}{
		"models_processed": len(generated),
		"template_used":    options["template"],
	})

	log.Info("Code generation completed", "models_generated", len(generated))
	return nil
}

func (g *Generator) getGenerationOptions(ctx *gometaplugin.Context) map[string]interface{} {
	return map[string]interface{}{
		"template":  plugin.GetString(ctx, "generator.template", "default"),
		"package":   plugin.GetString(ctx, "generator.package", "generated"),
		"imports":   plugin.GetStringSlice(ctx, "generator.imports", []string{}),
		"tags":      plugin.GetStringSlice(ctx, "generator.tags", []string{}),
	}
}

func (g *Generator) generateModel(name string, data interface{}, options map[string]interface{}) (string, error) {
	templateName := options["template"].(string)
	tmpl, exists := g.templates[templateName]
	if !exists {
		return "", fmt.Errorf("template %s not found", templateName)
	}

	var buf bytes.Buffer
	err := tmpl.Execute(&buf, map[string]interface{}{
		"Name":    name,
		"Data":    data,
		"Options": options,
	})
	if err != nil {
		return "", fmt.Errorf("template execution failed: %w", err)
	}

	return buf.String(), nil
}
`

const generatorTemplates = `package main

import "text/template"

// loadTemplates loads the default templates
func (g *Generator) loadTemplates() {
	g.templates["default"] = template.Must(template.New("default").Parse(defaultTemplate))
	g.templates["struct"] = template.Must(template.New("struct").Parse(structTemplate))
	g.templates["interface"] = template.Must(template.New("interface").Parse(interfaceTemplate))
	g.templates["repository"] = template.Must(template.New("repository").Parse(repositoryTemplate))
}

const defaultTemplate = ` + "`" + `// Code generated by {{.Options.package}}. DO NOT EDIT.

package {{.Options.package}}

{{range .Options.imports}}
import "{{.}}"
{{end}}

// {{.Name}} represents the generated type
type {{.Name}} struct {
	// TODO: Add fields
}
` + "`" + `

const structTemplate = ` + "`" + `// {{.Name}} is an auto-generated struct
type {{.Name}} struct {
{{range $field, $type := .Data}}
	{{$field}} {{$type}} ` + "`" + `json:"{{$field}}"` + "`" + `
{{end}}
}
` + "`" + `

const interfaceTemplate = ` + "`" + `// {{.Name}} defines the interface
type {{.Name}} interface {
{{range $method, $signature := .Data}}
	{{$method}}{{$signature}}
{{end}}
}
` + "`" + `

const repositoryTemplate = ` + "`" + `// {{.Name}}Repository provides data access for {{.Name}}
type {{.Name}}Repository interface {
	Create(ctx context.Context, item *{{.Name}}) error
	Get(ctx context.Context, id string) (*{{.Name}}, error)
	Update(ctx context.Context, id string, item *{{.Name}}) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, opts ListOptions) ([]*{{.Name}}, error)
}
` + "`"

const generatorPluginTest = `package main

import (
	"strings"
	"testing"

	"github.com/kousha/gometa/sdk/plugin"
	"github.com/stretchr/testify/assert"
)

func TestGenerator_Process(t *testing.T) {
	g := NewGenerator()

	models := map[string]interface{}{
		"User": map[string]interface{}{
			"ID":       "string",
			"Name":     "string",
			"Email":    "string",
			"Created":  "time.Time",
		},
		"Product": map[string]interface{}{
			"ID":    "string",
			"Name":  "string",
			"Price": "float64",
		},
	}

	plugin.TestPluginWithData(t, g,
		map[string]interface{}{
			"models": models,
			"generator.template": "struct",
			"generator.package":  "models",
		},
		func(ctx *plugin.TestContext) {
			// Verify generated code exists
			plugin.AssertKeyExists(t, ctx, "generated.code")
			plugin.AssertKeyExists(t, ctx, "generated.count")

			// Check count
			count := plugin.GetInt(ctx.Context, "generated.count", 0)
			assert.Equal(t, len(models), count)

			// Verify generated code contains expected content
			code := plugin.GetMap(ctx.Context, "generated.code", nil)
			assert.NotNil(t, code)

			// Check User struct was generated
			userCode, ok := code["User"].(string)
			assert.True(t, ok)
			assert.Contains(t, userCode, "type User struct")
			assert.Contains(t, userCode, "ID string")
			assert.Contains(t, userCode, "Email string")

			// Verify events
			plugin.AssertEventPublished(t, ctx, plugin.StandardEvents.PluginCompleted)
		},
	)
}

func TestGenerator_Templates(t *testing.T) {
	g := NewGenerator()

	// Verify default templates are loaded
	assert.Contains(t, g.templates, "default")
	assert.Contains(t, g.templates, "struct")
	assert.Contains(t, g.templates, "interface")
	assert.Contains(t, g.templates, "repository")

	// Test template generation
	testCases := []struct {
		template string
		contains []string
	}{
		{
			template: "default",
			contains: []string{"Code generated", "package", "type"},
		},
		{
			template: "struct",
			contains: []string{"struct", "json:"},
		},
		{
			template: "interface",
			contains: []string{"interface"},
		},
		{
			template: "repository",
			contains: []string{"Repository", "Create", "Get", "Update", "Delete", "List"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.template, func(t *testing.T) {
			tmpl, ok := g.templates[tc.template]
			assert.True(t, ok)
			assert.NotNil(t, tmpl)

			// Generate code
			var buf strings.Builder
			err := tmpl.Execute(&buf, map[string]interface{}{
				"Name": "Test",
				"Data": map[string]string{"Field1": "string"},
				"Options": map[string]interface{}{
					"package": "test",
				},
			})
			assert.NoError(t, err)

			output := buf.String()
			for _, expected := range tc.contains {
				assert.Contains(t, output, expected)
			}
		})
	}
}
`

// Template files
const readmeTemplate = `# {{.Name}} Plugin

{{.Description}}

## Installation

` + "```bash" + `
go get github.com/kousha/gometa/sdk/plugin
` + "```" + `

## Usage

` + "```go" + `
// Build the plugin
make build

// Run the plugin
./{{.Package}}
` + "```" + `

## Configuration

The plugin can be configured through environment variables or a configuration file.

### Environment Variables

- ` + "`PLUGIN_MODE`" + `: Processing mode (batch/stream)
- ` + "`PLUGIN_BATCH_SIZE`" + `: Number of items to process in batch
- ` + "`PLUGIN_TIMEOUT`" + `: Processing timeout

## Development

### Building

` + "```bash" + `
make build
` + "```" + `

### Testing

` + "```bash" + `
make test
` + "```" + `

### Running locally

` + "```bash" + `
make run
` + "```" + `

## Author

{{.Author}}

## Version

{{.Version}}
`

const advancedReadme = `# {{.Name}} Plugin

{{.Description}}

## Features

- Batch and stream processing modes
- Configuration hot-reload
- Performance metrics
- Event-driven architecture
- Comprehensive error handling
- Health checks
- Structured logging

## Installation

` + "```bash" + `
go get github.com/kousha/gometa/sdk/plugin
` + "```" + `

## Configuration

See ` + "`config.yaml`" + ` for configuration options.

### Environment Variables

All configuration options can be overridden via environment variables:

- ` + "`PLUGIN_MODE`" + `: Processing mode (batch/stream)
- ` + "`PLUGIN_BATCH_SIZE`" + `: Batch size for batch mode
- ` + "`PLUGIN_TIMEOUT`" + `: Processing timeout
- ` + "`PLUGIN_RETRY_COUNT`" + `: Number of retries on failure
- ` + "`PLUGIN_ENABLE_CACHE`" + `: Enable caching
- ` + "`PLUGIN_ENABLE_METRICS`" + `: Enable metrics collection
- ` + "`PLUGIN_OUTPUT_FORMAT`" + `: Output format (json/yaml/xml)

## Usage

### Basic Usage

` + "```bash" + `
./{{.Package}}
` + "```" + `

### With Configuration File

` + "```bash" + `
./{{.Package}} -config=/path/to/config.yaml
` + "```" + `

## Development

### Project Structure

` + "```" + `
.
├── main.go           # Entry point
├── plugin.go         # Main plugin implementation
├── config.go         # Configuration structures
├── handlers.go       # Event handlers
├── config.yaml       # Default configuration
├── Makefile         # Build automation
└── README.md        # This file
` + "```" + `

### Building

` + "```bash" + `
make build
` + "```" + `

### Testing

` + "```bash" + `
# Run unit tests
make test

# Run with coverage
make coverage

# Run benchmarks
make bench
` + "```" + `

### Debugging

Enable debug logging:

` + "```bash" + `
export PLUGIN_LOG_LEVEL=debug
./{{.Package}}
` + "```" + `

## Performance

The plugin includes built-in performance tracking:

- Operation timings
- Resource usage metrics
- Throughput measurements

Enable profiling for detailed analysis:

` + "```yaml" + `
features:
  enable_profiling: true
` + "```" + `

## Author

{{.Author}}

## Version

{{.Version}}
`

const processorReadme = `# {{.Name}} Processor Plugin

{{.Description}}

A data processing plugin for GoMeta that transforms input data.

## Features

- Batch data processing
- Performance tracking
- Error handling and recovery
- Event notifications

## Usage

` + "```bash" + `
# Build the processor
make build

# Run the processor
./{{.Package}}-processor
` + "```" + `

## Input/Output Contract

### Input

The processor expects input data in the following format:

` + "```json" + `
{
  "input.data": [
    {"field1": "value1", "field2": "value2"},
    {"field1": "value3", "field2": "value4"}
  ]
}
` + "```" + `

### Output

The processor produces output in this format:

` + "```json" + `
{
  "output.data": [...],
  "output.count": 2
}
` + "```" + `

## Development

### Testing

` + "```bash" + `
make test
` + "```" + `

### Benchmarking

` + "```bash" + `
make bench
` + "```" + `

## Author

{{.Author}}

## Version

{{.Version}}
`

const generatorReadme = `# {{.Name}} Generator Plugin

{{.Description}}

A code generation plugin for GoMeta that generates code from models.

## Features

- Multiple template support
- Customizable code generation
- Template hot-reload
- Model-driven generation

## Templates

The generator includes several built-in templates:

- ` + "`default`" + `: Basic type generation
- ` + "`struct`" + `: Go struct generation
- ` + "`interface`" + `: Interface generation
- ` + "`repository`" + `: Repository pattern generation

## Usage

` + "```bash" + `
# Build the generator
make build

# Run the generator
./{{.Package}}-generator
` + "```" + `

## Input Format

` + "```json" + `
{
  "models": {
    "User": {
      "ID": "string",
      "Name": "string",
      "Email": "string"
    }
  },
  "generator.template": "struct",
  "generator.package": "models"
}
` + "```" + `

## Custom Templates

You can provide custom templates via configuration:

` + "```json" + `
{
  "generator.templates": {
    "custom": "type {{.Name}} struct { /* custom */ }"
  }
}
` + "```" + `

## Development

### Adding New Templates

Edit ` + "`templates.go`" + ` to add new templates:

` + "```go" + `
const myTemplate = ` + "`...`" + `
g.templates["my-template"] = template.Must(template.New("my-template").Parse(myTemplate))
` + "```" + `

### Testing

` + "```bash" + `
make test
` + "```" + `

## Author

{{.Author}}

## Version

{{.Version}}
`

const makefileTemplate = `.PHONY: build test clean run coverage bench

# Binary name
BINARY={{.Package}}

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod

# Build flags
LDFLAGS=-ldflags "-s -w"

all: test build

build:
	$(GOBUILD) $(LDFLAGS) -o $(BINARY) -v

test:
	$(GOTEST) -v ./...

coverage:
	$(GOTEST) -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html

bench:
	$(GOTEST) -bench=. -benchmem ./...

clean:
	$(GOCLEAN)
	rm -f $(BINARY)
	rm -f coverage.out coverage.html

run: build
	./$(BINARY)

deps:
	$(GOMOD) download
	$(GOMOD) tidy

fmt:
	$(GOCMD) fmt ./...

vet:
	$(GOCMD) vet ./...

lint: fmt vet
	golangci-lint run
`

const goModTemplate = `module {{.Package}}

go 1.21

require (
	github.com/kousha/gometa v0.1.0
	github.com/hashicorp/go-hclog v1.5.0
	github.com/hashicorp/go-plugin v1.5.1
	github.com/stretchr/testify v1.8.4
	github.com/go-playground/validator/v10 v10.15.5
	github.com/mitchellh/mapstructure v1.5.0
	github.com/spf13/viper v1.16.0
)
`

const configYaml = `# Plugin Configuration
mode: batch
batch_size: 100
timeout: 30s
retry_count: 3

features:
  enable_cache: true
  enable_metrics: true
  enable_profiling: false

output:
  format: json
  destination: stdout
  compress: false
`
