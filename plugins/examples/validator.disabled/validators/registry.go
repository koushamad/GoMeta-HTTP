//go:build ignore

// Package validators provides the validator registry and built-in validators
package validators

import (
	"context"
	"fmt"
	"reflect"
	"sync"
)

// Validator defines the interface for all validators
type Validator interface {
	// Name returns the validator identifier
	Name() string

	// Validate performs validation on the given value
	Validate(ctx context.Context, value interface{}, params Parameters) *ValidationResult

	// Priority returns the execution priority (lower runs first)
	Priority() int

	// SupportsType checks if the validator supports the given type
	SupportsType(t reflect.Type) bool

	// Description returns a human-readable description
	Description() string
}

// Parameters holds validator configuration parameters
type Parameters map[string]interface{}

// ValidationResult contains the result of validation
type ValidationResult struct {
	Valid    bool                   `json:"valid"`
	Errors   []ValidationError      `json:"errors,omitempty"`
	Warnings []ValidationWarning    `json:"warnings,omitempty"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// ValidationError represents a validation error
type ValidationError struct {
	Field     string                 `json:"field"`
	Value     interface{}            `json:"value,omitempty"`
	Validator string                 `json:"validator"`
	Message   string                 `json:"message"`
	Code      string                 `json:"code"`
	Severity  string                 `json:"severity"`
	Context   map[string]interface{} `json:"context,omitempty"`
	Location  *Location              `json:"location,omitempty"`
}

// ValidationWarning represents a validation warning
type ValidationWarning struct {
	Field   string `json:"field"`
	Message string `json:"message"`
	Code    string `json:"code"`
}

// Location represents a source code location
type Location struct {
	File   string `json:"file"`
	Line   int    `json:"line"`
	Column int    `json:"column"`
}

// Registry manages all registered validators
type Registry struct {
	validators map[string]Validator
	mu         sync.RWMutex
}

// NewRegistry creates a new validator registry
func NewRegistry() *Registry {
	return &Registry{
		validators: make(map[string]Validator),
	}
}

// Register adds a validator to the registry
func (r *Registry) Register(name string, validator Validator) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.validators[name]; exists {
		return fmt.Errorf("validator '%s' already registered", name)
	}

	r.validators[name] = validator
	return nil
}

// Get retrieves a validator by name
func (r *Registry) Get(name string) (Validator, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	validator, ok := r.validators[name]
	if !ok {
		return nil, fmt.Errorf("validator '%s' not found", name)
	}

	return validator, nil
}

// List returns all registered validator names
func (r *Registry) List() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	names := make([]string, 0, len(r.validators))
	for name := range r.validators {
		names = append(names, name)
	}
	return names
}

// Count returns the number of registered validators
func (r *Registry) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.validators)
}

// Has checks if a validator is registered
func (r *Registry) Has(name string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	_, exists := r.validators[name]
	return exists
}

// Chain represents a validation chain
type Chain struct {
	registry    *Registry
	validators  []string
	stopOnFirst bool
	parallel    bool
	results     []*ValidationResult
}

// NewChain creates a new validation chain
func NewChain(registry *Registry) *Chain {
	return &Chain{
		registry:   registry,
		validators: []string{},
		results:    []*ValidationResult{},
	}
}

// Add adds a validator to the chain
func (c *Chain) Add(validators ...string) *Chain {
	c.validators = append(c.validators, validators...)
	return c
}

// StopOnFirstError configures the chain to stop on first error
func (c *Chain) StopOnFirstError() *Chain {
	c.stopOnFirst = true
	return c
}

// Parallel enables parallel validation
func (c *Chain) Parallel() *Chain {
	c.parallel = true
	return c
}

// Validate executes the validation chain
func (c *Chain) Validate(ctx context.Context, value interface{}) []*ValidationResult {
	if c.parallel {
		return c.validateParallel(ctx, value)
	}
	return c.validateSequential(ctx, value)
}

// validateSequential runs validators in sequence
func (c *Chain) validateSequential(ctx context.Context, value interface{}) []*ValidationResult {
	results := []*ValidationResult{}

	for _, name := range c.validators {
		validator, err := c.registry.Get(name)
		if err != nil {
			results = append(results, &ValidationResult{
				Valid: false,
				Errors: []ValidationError{
					{
						Validator: name,
						Message:   err.Error(),
						Code:      "VALIDATOR_NOT_FOUND",
						Severity:  "error",
					},
				},
			})
			if c.stopOnFirst {
				break
			}
			continue
		}

		result := validator.Validate(ctx, value, nil)
		results = append(results, result)

		if !result.Valid && c.stopOnFirst {
			break
		}
	}

	return results
}

// validateParallel runs validators in parallel
func (c *Chain) validateParallel(ctx context.Context, value interface{}) []*ValidationResult {
	results := make([]*ValidationResult, len(c.validators))
	var wg sync.WaitGroup
	wg.Add(len(c.validators))

	for i, name := range c.validators {
		go func(index int, validatorName string) {
			defer wg.Done()

			validator, err := c.registry.Get(validatorName)
			if err != nil {
				results[index] = &ValidationResult{
					Valid: false,
					Errors: []ValidationError{
						{
							Validator: validatorName,
							Message:   err.Error(),
							Code:      "VALIDATOR_NOT_FOUND",
							Severity:  "error",
						},
					},
				}
				return
			}

			results[index] = validator.Validate(ctx, value, nil)
		}(i, name)
	}

	wg.Wait()
	return results
}

// CustomValidator allows users to define custom validators
type CustomValidator struct {
	name           string
	validateFn     func(ctx context.Context, value interface{}, params Parameters) *ValidationResult
	priority       int
	description    string
	supportedTypes []reflect.Type
}

// NewCustomValidator creates a new custom validator
func NewCustomValidator(
	name string,
	validateFn func(ctx context.Context, value interface{}, params Parameters) *ValidationResult,
) *CustomValidator {
	return &CustomValidator{
		name:        name,
		validateFn:  validateFn,
		priority:    100,
		description: fmt.Sprintf("Custom validator: %s", name),
	}
}

// Name returns the validator name
func (cv *CustomValidator) Name() string {
	return cv.name
}

// Validate performs the validation
func (cv *CustomValidator) Validate(ctx context.Context, value interface{}, params Parameters) *ValidationResult {
	return cv.validateFn(ctx, value, params)
}

// Priority returns the execution priority
func (cv *CustomValidator) Priority() int {
	return cv.priority
}

// SupportsType checks if the validator supports the type
func (cv *CustomValidator) SupportsType(t reflect.Type) bool {
	if len(cv.supportedTypes) == 0 {
		return true // Supports all types by default
	}
	for _, supportedType := range cv.supportedTypes {
		if t == supportedType {
			return true
		}
	}
	return false
}

// Description returns the validator description
func (cv *CustomValidator) Description() string {
	return cv.description
}

// SetPriority sets the validator priority
func (cv *CustomValidator) SetPriority(priority int) *CustomValidator {
	cv.priority = priority
	return cv
}

// SetDescription sets the validator description
func (cv *CustomValidator) SetDescription(desc string) *CustomValidator {
	cv.description = desc
	return cv
}

// SetSupportedTypes sets the supported types
func (cv *CustomValidator) SetSupportedTypes(types ...reflect.Type) *CustomValidator {
	cv.supportedTypes = types
	return cv
}
