//go:build ignore

// Package main implements the Validator plugin for GoMeta.
// This plugin provides comprehensive validation capabilities for Go structs,
// demonstrating advanced usage of the GoMeta Plugin SDK.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/hashicorp/go-plugin"
	pluginpkg "github.com/kousha/gometa/modules/plugin"
	"github.com/kousha/gometa/plugins/examples/validator/config"
	"github.com/kousha/gometa/plugins/examples/validator/reporters"
	"github.com/kousha/gometa/plugins/examples/validator/rules"
	"github.com/kousha/gometa/plugins/examples/validator/validators"
	"github.com/kousha/gometa/plugins/shared"
	sdkplugin "github.com/kousha/gometa/sdk/plugin"
)

// ValidatorPlugin implements comprehensive validation for GoMeta.
// It demonstrates advanced SDK usage including custom validators,
// rules engine, and multiple report formats.
type ValidatorPlugin struct {
	sdkplugin.Base                         // Embed SDK base functionality
	config         *config.ValidatorConfig // Plugin configuration
	registry       *validators.Registry    // Validator registry
	engine         *rules.Engine           // Rules engine
	reporter       reporters.Reporter      // Report generator
	metrics        *MetricsCollector       // Performance metrics
	logger         *sdkplugin.Logger       // Structured logger
}

// MetricsCollector tracks validation performance metrics
type MetricsCollector struct {
	startTime      time.Time
	validationTime time.Duration
	itemsValidated int
	errorsFound    int
	warningsFound  int
}

// NewValidatorPlugin creates a new validator plugin instance
func NewValidatorPlugin() *ValidatorPlugin {
	return &ValidatorPlugin{
		metrics: &MetricsCollector{},
	}
}

// Init initializes the plugin with configuration
func (v *ValidatorPlugin) Init(cfg *pluginpkg.PluginConfig) error {
	// Initialize base
	if err := v.Base.Init(cfg); err != nil {
		return fmt.Errorf("base init failed: %w", err)
	}

	// Create logger
	v.logger = &sdkplugin.Logger{
		Level: cfg.LogLevel,
	}
	v.logger.Info("Initializing Validator plugin", "version", v.Version())

	// Load configuration
	v.config = config.DefaultConfig()
	if cfg.Options != nil {
		if err := v.config.LoadFromMap(cfg.Options); err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}
	}

	// Initialize validator registry
	v.registry = validators.NewRegistry()
	if err := v.registerBuiltinValidators(); err != nil {
		return fmt.Errorf("failed to register validators: %w", err)
	}

	// Initialize rules engine
	v.engine = rules.NewEngine(v.registry, v.config)

	// Load rules from configuration
	if v.config.RuleFiles != nil {
		for _, ruleFile := range v.config.RuleFiles {
			if err := v.engine.LoadRulesFromFile(ruleFile); err != nil {
				v.logger.Warn("Failed to load rule file", "file", ruleFile, "error", err)
			}
		}
	}

	// Initialize reporter
	var err error
	v.reporter, err = reporters.NewReporter(v.config.Reporting.Format)
	if err != nil {
		return fmt.Errorf("failed to create reporter: %w", err)
	}

	v.logger.Info("Validator plugin initialized successfully")
	return nil
}

// Execute performs validation based on input
func (v *ValidatorPlugin) Execute(ctx context.Context, input *pluginpkg.PluginInput) (*pluginpkg.PluginOutput, error) {
	v.metrics.startTime = time.Now()
	defer v.metrics.collect()

	v.logger.Info("Starting validation", "type", input.Type)

	// Parse validation request
	var request ValidationRequest
	if err := json.Unmarshal(input.Data, &request); err != nil {
		return v.errorOutput(fmt.Errorf("invalid input: %w", err)), nil
	}

	// Perform validation based on type
	var report *ValidationReport
	var err error

	switch input.Type {
	case "validate_struct":
		report, err = v.validateStruct(ctx, request)
	case "validate_model":
		report, err = v.validateModel(ctx, request)
	case "validate_batch":
		report, err = v.validateBatch(ctx, request)
	case "validate_rules":
		report, err = v.validateWithRules(ctx, request)
	default:
		return v.errorOutput(fmt.Errorf("unknown validation type: %s", input.Type)), nil
	}

	if err != nil {
		return v.errorOutput(err), nil
	}

	// Update metrics
	v.metrics.itemsValidated = report.ItemsValidated
	v.metrics.errorsFound = len(report.Errors)
	v.metrics.warningsFound = len(report.Warnings)

	// Generate output
	return v.successOutput(report)
}

// validateStruct validates a single struct
func (v *ValidatorPlugin) validateStruct(ctx context.Context, request ValidationRequest) (*ValidationReport, error) {
	v.logger.Debug("Validating struct", "target", request.Target)

	report := &ValidationReport{
		Timestamp:      time.Now(),
		Target:         request.Target,
		ItemsValidated: 1,
	}

	// Build validation chain
	chain := validators.NewChain(v.registry)
	if request.Validators != nil {
		for _, validatorName := range request.Validators {
			chain.Add(validatorName)
		}
	} else {
		// Use default validators
		chain.Add("required", "type", "format")
	}

	// Execute validation
	results := chain.Validate(ctx, request.Data)
	for _, result := range results {
		if !result.Valid {
			for _, err := range result.Errors {
				report.Errors = append(report.Errors, err)
			}
			for _, warn := range result.Warnings {
				report.Warnings = append(report.Warnings, warn)
			}
		}
	}

	report.Valid = len(report.Errors) == 0
	return report, nil
}

// validateModel validates a parsed GoMeta model
func (v *ValidatorPlugin) validateModel(ctx context.Context, request ValidationRequest) (*ValidationReport, error) {
	v.logger.Debug("Validating model", "target", request.Target)

	// Extract model from request
	var model map[string]interface{}
	if err := json.Unmarshal(request.Data, &model); err != nil {
		return nil, fmt.Errorf("failed to parse model: %w", err)
	}

	// Apply model-specific validation rules
	report := &ValidationReport{
		Timestamp:      time.Now(),
		Target:         request.Target,
		ItemsValidated: 1,
	}

	// Validate model structure
	modelValidator := validators.NewModelValidator(v.registry)
	results := modelValidator.Validate(ctx, model)

	for _, result := range results {
		if !result.Valid {
			report.Errors = append(report.Errors, result.Errors...)
			report.Warnings = append(report.Warnings, result.Warnings...)
		}
	}

	report.Valid = len(report.Errors) == 0
	return report, nil
}

// validateBatch validates multiple items
func (v *ValidatorPlugin) validateBatch(ctx context.Context, request ValidationRequest) (*ValidationReport, error) {
	v.logger.Debug("Validating batch", "count", request.BatchSize)

	// Parse batch data
	var items []json.RawMessage
	if err := json.Unmarshal(request.Data, &items); err != nil {
		return nil, fmt.Errorf("failed to parse batch: %w", err)
	}

	report := &ValidationReport{
		Timestamp:      time.Now(),
		Target:         request.Target,
		ItemsValidated: len(items),
	}

	// Process in parallel if enabled
	if v.config.Performance.Parallel && len(items) > 1 {
		results := v.validateParallel(ctx, items, request)
		for _, result := range results {
			report.Errors = append(report.Errors, result.Errors...)
			report.Warnings = append(report.Warnings, result.Warnings...)
		}
	} else {
		// Sequential processing
		for i, item := range items {
			req := request
			req.Data = item
			itemReport, err := v.validateStruct(ctx, req)
			if err != nil {
				v.logger.Error("Failed to validate item", "index", i, "error", err)
				continue
			}
			report.Errors = append(report.Errors, itemReport.Errors...)
			report.Warnings = append(report.Warnings, itemReport.Warnings...)
		}
	}

	report.Valid = len(report.Errors) == 0
	return report, nil
}

// validateWithRules applies defined rules
func (v *ValidatorPlugin) validateWithRules(ctx context.Context, request ValidationRequest) (*ValidationReport, error) {
	v.logger.Debug("Validating with rules", "target", request.Target)

	// Apply rules engine
	results, err := v.engine.Execute(ctx, request.Target, request.Data)
	if err != nil {
		return nil, fmt.Errorf("rules execution failed: %w", err)
	}

	report := &ValidationReport{
		Timestamp:      time.Now(),
		Target:         request.Target,
		ItemsValidated: 1,
		RulesApplied:   results.RulesExecuted,
	}

	// Collect results
	for _, violation := range results.Violations {
		if violation.Severity == "error" {
			report.Errors = append(report.Errors, validators.ValidationError{
				Field:     violation.Field,
				Validator: violation.Rule,
				Message:   violation.Message,
				Code:      violation.Code,
				Severity:  violation.Severity,
			})
		} else {
			report.Warnings = append(report.Warnings, validators.ValidationWarning{
				Field:   violation.Field,
				Message: violation.Message,
				Code:    violation.Code,
			})
		}
	}

	report.Valid = len(report.Errors) == 0
	return report, nil
}

// validateParallel performs parallel validation
func (v *ValidatorPlugin) validateParallel(ctx context.Context, items []json.RawMessage, request ValidationRequest) []*ValidationReport {
	results := make([]*ValidationReport, len(items))
	ch := make(chan struct {
		index  int
		report *ValidationReport
	}, len(items))

	// Worker pool
	workerCount := v.config.Performance.MaxGoroutines
	if workerCount > len(items) {
		workerCount = len(items)
	}

	for i := 0; i < workerCount; i++ {
		go func() {
			for i, item := range items {
				req := request
				req.Data = item
				report, _ := v.validateStruct(ctx, req)
				ch <- struct {
					index  int
					report *ValidationReport
				}{i, report}
			}
		}()
	}

	// Collect results
	for i := 0; i < len(items); i++ {
		result := <-ch
		results[result.index] = result.report
	}

	return results
}

// registerBuiltinValidators registers all built-in validators
func (v *ValidatorPlugin) registerBuiltinValidators() error {
	// Register required validator
	v.registry.Register("required", validators.NewRequiredValidator())

	// Register type validators
	v.registry.Register("string", validators.NewStringValidator())
	v.registry.Register("int", validators.NewIntValidator())
	v.registry.Register("float", validators.NewFloatValidator())
	v.registry.Register("bool", validators.NewBoolValidator())
	v.registry.Register("time", validators.NewTimeValidator())

	// Register format validators
	v.registry.Register("email", validators.NewEmailValidator())
	v.registry.Register("url", validators.NewURLValidator())
	v.registry.Register("uuid", validators.NewUUIDValidator())
	v.registry.Register("json", validators.NewJSONValidator())
	v.registry.Register("regex", validators.NewRegexValidator())

	// Register relationship validators
	v.registry.Register("depends", validators.NewDependencyValidator())
	v.registry.Register("excludes", validators.NewExclusionValidator())

	v.logger.Info("Registered built-in validators", "count", v.registry.Count())
	return nil
}

// Capabilities returns plugin capabilities
func (v *ValidatorPlugin) Capabilities() *pluginpkg.PluginCapabilities {
	return &pluginpkg.PluginCapabilities{
		Operations: []string{
			"validate_struct",
			"validate_model",
			"validate_batch",
			"validate_rules",
		},
		InputFormats:  []string{"json"},
		OutputFormats: []string{"json", "text", "html"},
		Features: map[string]bool{
			"parallel_execution":  true,
			"custom_validators":   true,
			"rules_engine":        true,
			"multiple_reporters":  true,
			"performance_metrics": true,
		},
	}
}

// Metadata returns plugin metadata
func (v *ValidatorPlugin) Metadata() *pluginpkg.PluginMetadata {
	return &pluginpkg.PluginMetadata{
		Name:        "validator",
		Version:     "1.0.0",
		Author:      "GoMeta Team",
		Description: "Advanced validation plugin demonstrating SDK capabilities",
		Tags:        []string{"validation", "rules", "quality"},
		Homepage:    "https://github.com/kousha/gometa/plugins/examples/validator",
		License:     "MIT",
	}
}

// ProtocolVersion returns the plugin protocol version
func (v *ValidatorPlugin) ProtocolVersion() int {
	return 1
}

// Shutdown performs cleanup
func (v *ValidatorPlugin) Shutdown() error {
	v.logger.Info("Shutting down Validator plugin")
	// Cleanup resources
	if v.reporter != nil {
		if err := v.reporter.Close(); err != nil {
			v.logger.Error("Failed to close reporter", "error", err)
		}
	}
	return v.Base.Shutdown()
}

// Helper methods

func (v *ValidatorPlugin) errorOutput(err error) *pluginpkg.PluginOutput {
	return &pluginpkg.PluginOutput{
		Success: false,
		Errors:  []string{err.Error()},
		Metrics: v.collectMetrics(),
	}
}

func (v *ValidatorPlugin) successOutput(report *ValidationReport) *pluginpkg.PluginOutput {
	data, _ := json.Marshal(report)

	warnings := make([]string, len(report.Warnings))
	for i, w := range report.Warnings {
		warnings[i] = w.Message
	}

	return &pluginpkg.PluginOutput{
		Success:  report.Valid,
		Data:     data,
		Warnings: warnings,
		Metrics:  v.collectMetrics(),
	}
}

func (v *ValidatorPlugin) collectMetrics() *pluginpkg.ExecutionMetrics {
	metrics := pluginpkg.NewExecutionMetrics()
	metrics.Complete()
	metrics.LinesProcessed = v.metrics.itemsValidated
	return metrics
}

func (mc *MetricsCollector) collect() {
	mc.validationTime = time.Since(mc.startTime)
}

// ValidationRequest represents a validation request
type ValidationRequest struct {
	Target     string            `json:"target"`
	Data       json.RawMessage   `json:"data"`
	Validators []string          `json:"validators,omitempty"`
	Options    map[string]string `json:"options,omitempty"`
	BatchSize  int               `json:"batch_size,omitempty"`
}

// ValidationReport represents validation results
type ValidationReport struct {
	Valid          bool                           `json:"valid"`
	Timestamp      time.Time                      `json:"timestamp"`
	Target         string                         `json:"target"`
	ItemsValidated int                            `json:"items_validated"`
	RulesApplied   int                            `json:"rules_applied,omitempty"`
	Errors         []validators.ValidationError   `json:"errors,omitempty"`
	Warnings       []validators.ValidationWarning `json:"warnings,omitempty"`
	Summary        map[string]interface{}         `json:"summary,omitempty"`
}

func main() {
	// Create plugin instance
	p := NewValidatorPlugin()

	// Serve plugin
	plugin.Serve(&plugin.ServeConfig{
		HandshakeConfig: shared.HandshakeConfig,
		Plugins: map[string]plugin.Plugin{
			"validator": &shared.GoMetaPlugin{Impl: p},
		},
		GRPCServer: plugin.DefaultGRPCServer,
	})
}
