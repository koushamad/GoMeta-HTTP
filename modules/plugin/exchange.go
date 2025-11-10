package plugin

import (
	"encoding/json"
	"time"

	"github.com/kousha/gometa/errors"
)

// This file defines type-specific data exchange formats for plugin operations.
// Each operation type (generate, validate, transform, analyze) has its own
// input and output data structures.

// --- Code Generation Types ---

// GenerateInput contains input data for code generation operations
type GenerateInput struct {
	// Models contains the parsed model definitions to generate code from
	Models []Model `json:"models" validate:"required,min=1"`

	// Templates specifies which templates to use for generation
	Templates []string `json:"templates,omitempty"`

	// OutputDir is the directory where generated code should be placed
	OutputDir string `json:"output_dir" validate:"required"`

	// Options provides generation-specific options
	Options map[string]interface{} `json:"options,omitempty"`
}

// GenerateOutput contains output from code generation operations
type GenerateOutput struct {
	// FilesGenerated lists the files that were generated
	FilesGenerated []GeneratedFile `json:"files_generated"`

	// TotalLines is the total number of lines generated
	TotalLines int `json:"total_lines"`

	// Statistics provides generation statistics
	Statistics *GenerationStatistics `json:"statistics"`
}

// Model represents a parsed model definition
type Model struct {
	// Name is the model name
	Name string `json:"name" validate:"required"`

	// Type is the model type (e.g., "struct", "interface", "enum")
	Type string `json:"type" validate:"required"`

	// Fields contains the model fields (for structs)
	Fields []Field `json:"fields,omitempty"`

	// Methods contains the model methods (for interfaces)
	Methods []Method `json:"methods,omitempty"`

	// Annotations contains model-level annotations
	Annotations map[string]string `json:"annotations,omitempty"`
}

// Field represents a field in a model
type Field struct {
	// Name is the field name
	Name string `json:"name" validate:"required"`

	// Type is the field type
	Type string `json:"type" validate:"required"`

	// Tags contains struct tags
	Tags map[string]string `json:"tags,omitempty"`

	// Annotations contains field-level annotations
	Annotations map[string]string `json:"annotations,omitempty"`
}

// Method represents a method in an interface
type Method struct {
	// Name is the method name
	Name string `json:"name" validate:"required"`

	// Parameters contains method parameters
	Parameters []Parameter `json:"parameters,omitempty"`

	// Returns contains return types
	Returns []string `json:"returns,omitempty"`

	// Annotations contains method-level annotations
	Annotations map[string]string `json:"annotations,omitempty"`
}

// Parameter represents a method parameter
type Parameter struct {
	// Name is the parameter name
	Name string `json:"name" validate:"required"`

	// Type is the parameter type
	Type string `json:"type" validate:"required"`
}

// GeneratedFile represents a generated file
type GeneratedFile struct {
	// Path is the file path (relative to output directory)
	Path string `json:"path" validate:"required"`

	// Lines is the number of lines in the file
	Lines int `json:"lines"`

	// Size is the file size in bytes
	Size int64 `json:"size"`

	// Language is the programming language
	Language string `json:"language,omitempty"`
}

// GenerationStatistics contains statistics about code generation
type GenerationStatistics struct {
	// ModelsProcessed is the number of models processed
	ModelsProcessed int `json:"models_processed"`

	// FilesGenerated is the number of files generated
	FilesGenerated int `json:"files_generated"`

	// TotalLines is the total number of lines generated
	TotalLines int `json:"total_lines"`

	// Duration is the generation duration
	Duration time.Duration `json:"duration"`
}

// --- Validation Types ---

// ValidateInput contains input data for validation operations
type ValidateInput struct {
	// Models contains the models to validate
	Models []Model `json:"models" validate:"required,min=1"`

	// Rules specifies which validation rules to apply
	Rules []string `json:"rules,omitempty"`

	// Strict indicates whether to use strict validation
	Strict bool `json:"strict"`

	// Options provides validation-specific options
	Options map[string]interface{} `json:"options,omitempty"`
}

// ValidateOutput contains output from validation operations
type ValidateOutput struct {
	// Valid indicates whether validation passed
	Valid bool `json:"valid"`

	// Violations contains validation violations
	Violations []Violation `json:"violations,omitempty"`

	// ModelsValidated is the number of models validated
	ModelsValidated int `json:"models_validated"`

	// Statistics provides validation statistics
	Statistics *ValidationStatistics `json:"statistics"`
}

// Violation represents a validation violation
type Violation struct {
	// Severity is the violation severity (error, warning, info)
	Severity string `json:"severity" validate:"required"`

	// Rule is the validation rule that was violated
	Rule string `json:"rule" validate:"required"`

	// Message is the violation message
	Message string `json:"message" validate:"required"`

	// Location identifies where the violation occurred
	Location string `json:"location,omitempty"`

	// Suggestion provides a suggestion for fixing the violation
	Suggestion string `json:"suggestion,omitempty"`
}

// ValidationStatistics contains statistics about validation
type ValidationStatistics struct {
	// ModelsValidated is the number of models validated
	ModelsValidated int `json:"models_validated"`

	// TotalViolations is the total number of violations found
	TotalViolations int `json:"total_violations"`

	// ErrorCount is the number of error-level violations
	ErrorCount int `json:"error_count"`

	// WarningCount is the number of warning-level violations
	WarningCount int `json:"warning_count"`

	// Duration is the validation duration
	Duration time.Duration `json:"duration"`
}

// --- Transformation Types ---

// TransformInput contains input data for transformation operations
type TransformInput struct {
	// Source contains the source data to transform
	Source interface{} `json:"source" validate:"required"`

	// SourceFormat is the format of the source data
	SourceFormat string `json:"source_format" validate:"required"`

	// TargetFormat is the desired output format
	TargetFormat string `json:"target_format" validate:"required"`

	// Options provides transformation-specific options
	Options map[string]interface{} `json:"options,omitempty"`
}

// TransformOutput contains output from transformation operations
type TransformOutput struct {
	// Result contains the transformed data
	Result interface{} `json:"result"`

	// ResultFormat is the format of the transformed data
	ResultFormat string `json:"result_format"`

	// Statistics provides transformation statistics
	Statistics *TransformationStatistics `json:"statistics"`
}

// TransformationStatistics contains statistics about transformation
type TransformationStatistics struct {
	// ItemsTransformed is the number of items transformed
	ItemsTransformed int `json:"items_transformed"`

	// SourceSize is the size of source data in bytes
	SourceSize int64 `json:"source_size"`

	// ResultSize is the size of result data in bytes
	ResultSize int64 `json:"result_size"`

	// Duration is the transformation duration
	Duration time.Duration `json:"duration"`
}

// --- Analysis Types ---

// AnalyzeInput contains input data for code analysis operations
type AnalyzeInput struct {
	// Source contains the source code or models to analyze
	Source interface{} `json:"source" validate:"required"`

	// SourceType identifies the type of source being analyzed
	SourceType string `json:"source_type" validate:"required"`

	// Analyses specifies which analyses to perform
	Analyses []string `json:"analyses,omitempty"`

	// Options provides analysis-specific options
	Options map[string]interface{} `json:"options,omitempty"`
}

// AnalyzeOutput contains output from code analysis operations
type AnalyzeOutput struct {
	// Findings contains analysis findings
	Findings []Finding `json:"findings,omitempty"`

	// Metrics contains code metrics
	Metrics map[string]interface{} `json:"metrics,omitempty"`

	// Statistics provides analysis statistics
	Statistics *AnalysisStatistics `json:"statistics"`
}

// Finding represents an analysis finding
type Finding struct {
	// Type is the finding type (e.g., "complexity", "duplication", "security")
	Type string `json:"type" validate:"required"`

	// Severity is the finding severity (critical, high, medium, low, info)
	Severity string `json:"severity" validate:"required"`

	// Message is the finding message
	Message string `json:"message" validate:"required"`

	// Location identifies where the finding occurred
	Location string `json:"location,omitempty"`

	// Details provides additional finding details
	Details map[string]interface{} `json:"details,omitempty"`
}

// AnalysisStatistics contains statistics about code analysis
type AnalysisStatistics struct {
	// SourcesAnalyzed is the number of source items analyzed
	SourcesAnalyzed int `json:"sources_analyzed"`

	// FindingsCount is the total number of findings
	FindingsCount int `json:"findings_count"`

	// MetricsCount is the number of metrics collected
	MetricsCount int `json:"metrics_count"`

	// Duration is the analysis duration
	Duration time.Duration `json:"duration"`
}

// --- Execution Context ---

// ExecutionContext provides runtime context for plugin execution
// This is passed to the plugin along with the input data
type ExecutionContext struct {
	// RequestID uniquely identifies this execution request
	RequestID string `json:"request_id"`

	// PluginName is the name of the plugin being executed
	PluginName string `json:"plugin_name"`

	// OperationType is the type of operation (generate, validate, etc.)
	OperationType string `json:"operation_type"`

	// ProjectRoot is the root directory of the project
	ProjectRoot string `json:"project_root,omitempty"`

	// SourcePath is the path to the source file being processed
	SourcePath string `json:"source_path,omitempty"`

	// OutputPath is the path where output should be written
	OutputPath string `json:"output_path,omitempty"`

	// Environment provides environment variables
	Environment map[string]string `json:"environment,omitempty"`

	// Metadata provides additional context metadata
	Metadata map[string]interface{} `json:"metadata,omitempty"`

	// StartTime is when execution started
	StartTime time.Time `json:"start_time"`

	// Timeout is the execution timeout
	Timeout time.Duration `json:"timeout"`
}

// --- Helper Functions ---

// MarshalInput marshals typed input to PluginInput
func MarshalInput(inputType string, data interface{}) (*PluginInput, error) {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, errors.WrapInternal(err, "failed to marshal input").
			WithContext("input_type", inputType).
			WithModule("plugin").
			WithOperation("MarshalInput")
	}

	return &PluginInput{
		Type: inputType,
		Data: jsonData,
	}, nil
}

// UnmarshalInput unmarshals PluginInput to typed input
func UnmarshalInput(input *PluginInput, target interface{}) error {
	if input == nil {
		return errors.NewInvalidInput("input", "input is nil").
			WithModule("plugin").
			WithOperation("UnmarshalInput")
	}
	if input.Data == nil {
		return errors.NewInvalidInput("input data", "input data is nil").
			WithModule("plugin").
			WithOperation("UnmarshalInput")
	}

	if err := json.Unmarshal(input.Data, target); err != nil {
		return errors.WrapInternal(err, "failed to unmarshal input").
			WithContext("input_type", input.Type).
			WithModule("plugin").
			WithOperation("UnmarshalInput")
	}

	return nil
}

// MarshalOutput marshals typed output to PluginOutput data field
func MarshalOutput(data interface{}) (json.RawMessage, error) {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, errors.WrapInternal(err, "failed to marshal output").
			WithModule("plugin").
			WithOperation("MarshalOutput")
	}
	return jsonData, nil
}

// UnmarshalOutput unmarshals PluginOutput data to typed output
func UnmarshalOutput(output *PluginOutput, target interface{}) error {
	if output == nil {
		return errors.NewInvalidInput("output", "output is nil").
			WithModule("plugin").
			WithOperation("UnmarshalOutput")
	}
	if output.Data == nil {
		return errors.NewInvalidInput("output data", "output data is nil").
			WithModule("plugin").
			WithOperation("UnmarshalOutput")
	}

	if err := json.Unmarshal(output.Data, target); err != nil {
		return errors.WrapInternal(err, "failed to unmarshal output").
			WithModule("plugin").
			WithOperation("UnmarshalOutput")
	}

	return nil
}

// CreateSuccessOutput creates a successful PluginOutput with data
func CreateSuccessOutput(data interface{}, metrics *ExecutionMetrics) (*PluginOutput, error) {
	jsonData, err := MarshalOutput(data)
	if err != nil {
		return nil, err
	}

	return &PluginOutput{
		Success: true,
		Data:    jsonData,
		Metrics: metrics,
	}, nil
}

// CreateErrorOutput creates a failed PluginOutput with errors
func CreateErrorOutput(errors []string, metrics *ExecutionMetrics) *PluginOutput {
	return &PluginOutput{
		Success: false,
		Errors:  errors,
		Metrics: metrics,
	}
}

// CreateErrorOutputFromError creates a failed PluginOutput from an error
func CreateErrorOutputFromError(err error, metrics *ExecutionMetrics) *PluginOutput {
	if metrics == nil {
		metrics = NewExecutionMetrics()
	}
	metrics.Complete()
	return CreateErrorOutput([]string{err.Error()}, metrics)
}

// AddWarning adds a warning to PluginOutput
func (po *PluginOutput) AddWarning(warning string) {
	if po.Warnings == nil {
		po.Warnings = []string{}
	}
	po.Warnings = append(po.Warnings, warning)
}

// AddError adds an error to PluginOutput
func (po *PluginOutput) AddError(errorMsg string) {
	if po.Errors == nil {
		po.Errors = []string{}
	}
	po.Errors = append(po.Errors, errorMsg)
	po.Success = false
}

// AddArtifact adds an artifact to PluginOutput
func (po *PluginOutput) AddArtifact(artifact Artifact) {
	if po.Artifacts == nil {
		po.Artifacts = []Artifact{}
	}
	po.Artifacts = append(po.Artifacts, artifact)
}

// HasErrors returns true if output has errors
func (po *PluginOutput) HasErrors() bool {
	return len(po.Errors) > 0
}

// HasWarnings returns true if output has warnings
func (po *PluginOutput) HasWarnings() bool {
	return len(po.Warnings) > 0
}

// ErrorCount returns the number of errors
func (po *PluginOutput) ErrorCount() int {
	return len(po.Errors)
}

// WarningCount returns the number of warnings
func (po *PluginOutput) WarningCount() int {
	return len(po.Warnings)
}
