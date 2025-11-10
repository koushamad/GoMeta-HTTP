package generator

import (
	"fmt"
	"time"

	"github.com/kousha/gometa/errors"
	"github.com/kousha/gometa/modules/parser"
)

// GenerationTarget represents a type of code to generate
type GenerationTarget string

const (
	// TargetModel generates model structs
	TargetModel GenerationTarget = "model"

	// TargetHandler generates HTTP handlers
	TargetHandler GenerationTarget = "handler"

	// TargetService generates service layer code
	TargetService GenerationTarget = "service"

	// TargetMigration generates database migrations
	TargetMigration GenerationTarget = "migration"

	// TargetRepository generates repository/data access layer
	TargetRepository GenerationTarget = "repository"

	// TargetValidator generates validation logic
	TargetValidator GenerationTarget = "validator"

	// TargetDTO generates data transfer objects
	TargetDTO GenerationTarget = "dto"

	// TargetTest generates test code
	TargetTest GenerationTarget = "test"
)

// AllTargets returns all available generation targets
func AllTargets() []GenerationTarget {
	return []GenerationTarget{
		TargetModel,
		TargetHandler,
		TargetService,
		TargetMigration,
		TargetRepository,
		TargetValidator,
		TargetDTO,
		TargetTest,
	}
}

// IsValidTarget checks if a target is valid
func IsValidTarget(target GenerationTarget) bool {
	for _, t := range AllTargets() {
		if t == target {
			return true
		}
	}
	return false
}

// GeneratorConfig holds configuration for the generator
type GeneratorConfig struct {
	// OutputDir is the base directory for generated files
	OutputDir string

	// Targets specifies which types of code to generate
	// If empty, all targets are generated
	Targets []GenerationTarget

	// TemplateOverrides allows custom template names per target
	// Map of target -> template name
	TemplateOverrides map[GenerationTarget]string

	// EnableFormatting runs gofmt on generated code
	EnableFormatting bool

	// EnableImports runs goimports to fix imports
	EnableImports bool

	// DryRun performs generation but doesn't write files
	DryRun bool

	// Overwrite controls whether to overwrite existing files
	Overwrite bool

	// Layout specifies the project layout style (standard, iraven)
	Layout string

	// MigrationsPath is the custom path for migration files
	MigrationsPath string
}

// DefaultGeneratorConfig returns a config with sensible defaults
func DefaultGeneratorConfig() *GeneratorConfig {
	return &GeneratorConfig{
		OutputDir:        "./generated",
		Targets:          AllTargets(),
		EnableFormatting: true,
		EnableImports:    true,
		DryRun:           false,
		Overwrite:        false,
	}
}

// Validate checks if the generator config is valid
func (c *GeneratorConfig) Validate() error {
	if c == nil {
		return errors.NewInvalidConfig("generator config cannot be nil").
			WithModule("generator").
			WithOperation("Validate")
	}

	if c.OutputDir == "" {
		return errors.NewInvalidConfig("output directory cannot be empty").
			WithModule("generator").
			WithOperation("Validate")
	}

	// Validate targets
	for _, target := range c.Targets {
		if !IsValidTarget(target) {
			return errors.NewInvalidInput("generation_target", fmt.Sprintf("invalid target: %s", target)).
				WithContext("target", string(target)).
				WithContext("valid_targets", AllTargets()).
				WithModule("generator").
				WithOperation("Validate")
		}
	}

	return nil
}

// HasTarget checks if a specific target is enabled
func (c *GeneratorConfig) HasTarget(target GenerationTarget) bool {
	if len(c.Targets) == 0 {
		return true // Empty means all targets
	}

	for _, t := range c.Targets {
		if t == target {
			return true
		}
	}
	return false
}

// GetTemplateName returns the template name for a target
// Uses override if specified, otherwise returns default template name
func (c *GeneratorConfig) GetTemplateName(target GenerationTarget) string {
	if c.TemplateOverrides != nil {
		if override, ok := c.TemplateOverrides[target]; ok {
			return override
		}
	}

	// Default template naming convention: target name without extension
	// (LoadFromDirectory strips the .tmpl extension when registering templates)
	return string(target)
}

// GenerationResult represents the result of generating code for a single struct
type GenerationResult struct {
	// StructName is the name of the struct this was generated from
	StructName string

	// Target is the type of code generated
	Target GenerationTarget

	// TemplateName is the template used
	TemplateName string

	// FilePath is the output file path
	FilePath string

	// Content is the generated code
	Content string

	// Size is the byte size of generated content
	Size int

	// Success indicates if generation succeeded
	Success bool

	// Error contains any error that occurred
	Error error

	// Duration is how long generation took
	Duration time.Duration

	// Metadata contains additional generation metadata
	Metadata map[string]interface{}
}

// NewGenerationResult creates a new result for successful generation
func NewGenerationResult(structName string, target GenerationTarget, templateName, filePath, content string, duration time.Duration) *GenerationResult {
	return &GenerationResult{
		StructName:   structName,
		Target:       target,
		TemplateName: templateName,
		FilePath:     filePath,
		Content:      content,
		Size:         len(content),
		Success:      true,
		Error:        nil,
		Duration:     duration,
		Metadata:     make(map[string]interface{}),
	}
}

// NewGenerationError creates a result for failed generation
func NewGenerationError(structName string, target GenerationTarget, templateName string, err error, duration time.Duration) *GenerationResult {
	return &GenerationResult{
		StructName:   structName,
		Target:       target,
		TemplateName: templateName,
		Success:      false,
		Error:        err,
		Duration:     duration,
		Metadata:     make(map[string]interface{}),
	}
}

// String returns formatted result representation
func (r *GenerationResult) String() string {
	if r.Success {
		return fmt.Sprintf("GenerationResult{Struct: %s, Target: %s, File: %s, Size: %d bytes}",
			r.StructName, r.Target, r.FilePath, r.Size)
	}
	return fmt.Sprintf("GenerationResult{Struct: %s, Target: %s, Error: %v}",
		r.StructName, r.Target, r.Error)
}

// GenerationContext holds data passed to templates during generation
type GenerationContext struct {
	// Struct is the enriched struct being generated
	Struct *parser.EnrichedStruct

	// Metadata is the full struct metadata including relationships
	Metadata *parser.StructMetadata

	// Config is the project configuration
	Config map[string]interface{}

	// Target is the current generation target
	Target GenerationTarget

	// Additional custom data for templates
	Data map[string]interface{}
}

// NewGenerationContext creates a new generation context
func NewGenerationContext(enrichedStruct *parser.EnrichedStruct, metadata *parser.StructMetadata, target GenerationTarget) *GenerationContext {
	return &GenerationContext{
		Struct:   enrichedStruct,
		Metadata: metadata,
		Config:   make(map[string]interface{}),
		Target:   target,
		Data:     make(map[string]interface{}),
	}
}

// Set stores a value in the context data
func (c *GenerationContext) Set(key string, value interface{}) {
	c.Data[key] = value
}

// Get retrieves a value from context data
func (c *GenerationContext) Get(key string) (interface{}, bool) {
	val, ok := c.Data[key]
	return val, ok
}

// SetConfig stores configuration values
func (c *GenerationContext) SetConfig(key string, value interface{}) {
	c.Config[key] = value
}

// GetConfig retrieves configuration value
func (c *GenerationContext) GetConfig(key string) (interface{}, bool) {
	val, ok := c.Config[key]
	return val, ok
}

// GenerationStats aggregates statistics about generation process
type GenerationStats struct {
	// TotalStructs is the total number of structs processed
	TotalStructs int

	// TotalTargets is the total number of generation targets
	TotalTargets int

	// SuccessCount is number of successful generations
	SuccessCount int

	// ErrorCount is number of failed generations
	ErrorCount int

	// TotalFiles is the total number of files generated
	TotalFiles int

	// TotalSize is the total byte size of generated code
	TotalSize int

	// TotalDuration is the total time spent generating
	TotalDuration time.Duration

	// ResultsByTarget groups results by generation target
	ResultsByTarget map[GenerationTarget][]*GenerationResult

	// ResultsByStruct groups results by struct name
	ResultsByStruct map[string][]*GenerationResult

	// Errors contains all errors that occurred
	Errors []error
}

// NewGenerationStats creates a new statistics aggregator
func NewGenerationStats() *GenerationStats {
	return &GenerationStats{
		ResultsByTarget: make(map[GenerationTarget][]*GenerationResult),
		ResultsByStruct: make(map[string][]*GenerationResult),
		Errors:          make([]error, 0),
	}
}

// AddResult adds a generation result to statistics
func (s *GenerationStats) AddResult(result *GenerationResult) {
	// Update counters
	if result.Success {
		s.SuccessCount++
		s.TotalFiles++
		s.TotalSize += result.Size
	} else {
		s.ErrorCount++
		if result.Error != nil {
			s.Errors = append(s.Errors, result.Error)
		}
	}

	s.TotalDuration += result.Duration

	// Group by target
	s.ResultsByTarget[result.Target] = append(s.ResultsByTarget[result.Target], result)

	// Group by struct
	s.ResultsByStruct[result.StructName] = append(s.ResultsByStruct[result.StructName], result)
}

// String returns formatted statistics
func (s *GenerationStats) String() string {
	return fmt.Sprintf("GenerationStats{Structs: %d, Targets: %d, Success: %d, Errors: %d, Files: %d, Size: %d bytes, Duration: %v}",
		s.TotalStructs, s.TotalTargets, s.SuccessCount, s.ErrorCount, s.TotalFiles, s.TotalSize, s.TotalDuration)
}

// SuccessRate returns the success rate as a percentage
func (s *GenerationStats) SuccessRate() float64 {
	total := s.SuccessCount + s.ErrorCount
	if total == 0 {
		return 0.0
	}
	return float64(s.SuccessCount) / float64(total) * 100.0
}

// HasErrors returns true if any errors occurred
func (s *GenerationStats) HasErrors() bool {
	return s.ErrorCount > 0
}
