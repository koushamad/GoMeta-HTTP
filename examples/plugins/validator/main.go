package main

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	pluginpkg "github.com/kousha/gometa/modules/plugin"
)

// ValidatorPlugin implements the Plugin interface for validation functionality
type ValidatorPlugin struct {
	config          *pluginpkg.PluginConfig
	validationCount int
	rules           map[string]*ValidationRule
}

// ValidationRule represents a validation rule
type ValidationRule struct {
	Field   string      `json:"field"`
	Type    string      `json:"type"` // required, email, regex, minLength, maxLength, range
	Pattern string      `json:"pattern,omitempty"`
	Min     interface{} `json:"min,omitempty"`
	Max     interface{} `json:"max,omitempty"`
	Message string      `json:"message,omitempty"`
}

// ValidationRequest represents input for validation
type ValidationRequest struct {
	Data  map[string]interface{} `json:"data"`
	Rules []ValidationRule       `json:"rules"`
}

// ValidationError represents a validation failure
type ValidationError struct {
	Field   string      `json:"field"`
	Message string      `json:"message"`
	Value   interface{} `json:"value,omitempty"`
}

// ValidationResult represents validation output
type ValidationResult struct {
	Valid  bool              `json:"valid"`
	Errors []ValidationError `json:"errors,omitempty"`
	Count  int               `json:"validated_count"`
}

// Init initializes the validator plugin
func (p *ValidatorPlugin) Init(config *pluginpkg.PluginConfig) error {
	if err := config.ValidateConfig(); err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}

	p.config = config
	p.validationCount = 0
	p.rules = make(map[string]*ValidationRule)

	return nil
}

// Execute processes validation requests
func (p *ValidatorPlugin) Execute(ctx context.Context, input *pluginpkg.PluginInput) (*pluginpkg.PluginOutput, error) {
	metrics := pluginpkg.NewExecutionMetrics()
	defer metrics.Complete()

	if err := input.ValidateInput(); err != nil {
		return &pluginpkg.PluginOutput{
			Success: false,
			Errors:  []string{err.Error()},
			Metrics: metrics,
		}, nil
	}

	// Parse validation request
	var req ValidationRequest
	if err := json.Unmarshal(input.Data, &req); err != nil {
		return &pluginpkg.PluginOutput{
			Success: false,
			Errors:  []string{fmt.Sprintf("invalid request format: %v", err)},
			Metrics: metrics,
		}, nil
	}

	// Perform validation
	result := p.validate(&req)
	p.validationCount++

	metrics.LinesProcessed = len(req.Rules)
	metrics.FilesAffected = 1

	// Return result
	resultData, _ := json.Marshal(result)

	return &pluginpkg.PluginOutput{
		Success: result.Valid,
		Data:    resultData,
		Metrics: metrics,
	}, nil
}

// validate performs the actual validation
func (p *ValidatorPlugin) validate(req *ValidationRequest) *ValidationResult {
	result := &ValidationResult{
		Valid:  true,
		Errors: []ValidationError{},
		Count:  p.validationCount + 1,
	}

	for _, rule := range req.Rules {
		value, exists := req.Data[rule.Field]

		switch rule.Type {
		case "required":
			if !exists || value == nil || value == "" {
				result.Valid = false
				msg := rule.Message
				if msg == "" {
					msg = fmt.Sprintf("field '%s' is required", rule.Field)
				}
				result.Errors = append(result.Errors, ValidationError{
					Field:   rule.Field,
					Message: msg,
					Value:   value,
				})
			}

		case "email":
			if exists && value != nil {
				strVal, ok := value.(string)
				if !ok || !isValidEmail(strVal) {
					result.Valid = false
					msg := rule.Message
					if msg == "" {
						msg = fmt.Sprintf("field '%s' must be a valid email", rule.Field)
					}
					result.Errors = append(result.Errors, ValidationError{
						Field:   rule.Field,
						Message: msg,
						Value:   value,
					})
				}
			}

		case "regex":
			if exists && value != nil {
				strVal, ok := value.(string)
				if !ok {
					result.Valid = false
					result.Errors = append(result.Errors, ValidationError{
						Field:   rule.Field,
						Message: fmt.Sprintf("field '%s' must be a string for regex validation", rule.Field),
						Value:   value,
					})
				} else {
					matched, err := regexp.MatchString(rule.Pattern, strVal)
					if err != nil || !matched {
						result.Valid = false
						msg := rule.Message
						if msg == "" {
							msg = fmt.Sprintf("field '%s' does not match pattern '%s'", rule.Field, rule.Pattern)
						}
						result.Errors = append(result.Errors, ValidationError{
							Field:   rule.Field,
							Message: msg,
							Value:   value,
						})
					}
				}
			}

		case "minLength":
			if exists && value != nil {
				strVal, ok := value.(string)
				minLen, minOk := rule.Min.(float64)
				if ok && minOk && len(strVal) < int(minLen) {
					result.Valid = false
					msg := rule.Message
					if msg == "" {
						msg = fmt.Sprintf("field '%s' must be at least %d characters", rule.Field, int(minLen))
					}
					result.Errors = append(result.Errors, ValidationError{
						Field:   rule.Field,
						Message: msg,
						Value:   value,
					})
				}
			}

		case "maxLength":
			if exists && value != nil {
				strVal, ok := value.(string)
				maxLen, maxOk := rule.Max.(float64)
				if ok && maxOk && len(strVal) > int(maxLen) {
					result.Valid = false
					msg := rule.Message
					if msg == "" {
						msg = fmt.Sprintf("field '%s' must be at most %d characters", rule.Field, int(maxLen))
					}
					result.Errors = append(result.Errors, ValidationError{
						Field:   rule.Field,
						Message: msg,
						Value:   value,
					})
				}
			}

		case "range":
			if exists && value != nil {
				numVal, ok := value.(float64)
				min, minOk := rule.Min.(float64)
				max, maxOk := rule.Max.(float64)
				if ok && minOk && maxOk && (numVal < min || numVal > max) {
					result.Valid = false
					msg := rule.Message
					if msg == "" {
						msg = fmt.Sprintf("field '%s' must be between %v and %v", rule.Field, min, max)
					}
					result.Errors = append(result.Errors, ValidationError{
						Field:   rule.Field,
						Message: msg,
						Value:   value,
					})
				}
			}
		}
	}

	return result
}

// isValidEmail checks if a string is a valid email
func isValidEmail(email string) bool {
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	return emailRegex.MatchString(strings.TrimSpace(email))
}

// Capabilities returns the plugin's capabilities
func (p *ValidatorPlugin) Capabilities() *pluginpkg.PluginCapabilities {
	return pluginpkg.NewPluginCapabilities().
		WithValidate().
		WithCustomCapability("field-validation", true).
		WithCustomCapability("regex-validation", true).
		WithCustomCapability("email-validation", true).
		WithCustomCapability("length-validation", true).
		WithCustomCapability("range-validation", true)
}

// ProtocolVersion returns the supported protocol version
func (p *ValidatorPlugin) ProtocolVersion() int {
	return 1
}

// Metadata returns plugin metadata
func (p *ValidatorPlugin) Metadata() *pluginpkg.PluginMetadata {
	return &pluginpkg.PluginMetadata{
		Name:        "validator",
		Version:     "1.0.0",
		Author:      "GoMeta Team",
		Description: "Example validation plugin that validates data against rules",
		Capabilities: []string{
			"validate",
			"field-validation",
		},
		EntryPoint: "validator",
		Config: map[string]interface{}{
			"type": "validator",
		},
	}
}

// Shutdown cleans up plugin resources
func (p *ValidatorPlugin) Shutdown() error {
	return nil
}

func main() {
	pluginpkg.ServePlugin(&ValidatorPlugin{})
}
