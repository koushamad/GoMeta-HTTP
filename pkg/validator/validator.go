// Package validator provides configuration validation for GoMeta.
package validator

import (
	"fmt"
	"github.com/kousha/gometa/pkg/utils/validation"
)

// Validator validates GoMeta configuration.
type Validator struct{}

// New creates a new validator instance.
func New() *Validator {
	return &Validator{}
}

// ValidateConfig validates a configuration struct.
func (v *Validator) ValidateConfig(cfg interface{}) error {
	// Placeholder for configuration validation
	// In real implementation, this would use struct tags and reflection
	return nil
}

// ValidateField validates a single configuration field.
func (v *Validator) ValidateField(name, value string, rules []string) error {
	for _, rule := range rules {
		switch rule {
		case "required":
			if err := validation.ValidateRequired(value, name); err != nil {
				return err
			}
		case "url":
			if value != "" {
				if err := validation.ValidateURL(value); err != nil {
					return err
				}
			}
		case "path":
			if value != "" {
				if err := validation.ValidatePath(value); err != nil {
					return err
				}
			}
		default:
			return fmt.Errorf("unknown validation rule: %s", rule)
		}
	}
	return nil
}
