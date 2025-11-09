// Package validation provides input validation utilities for GoMeta.
package validation

import (
	"fmt"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
)

// ValidateName checks if a name is valid (alphanumeric, underscores, hyphens).
func ValidateName(name string) error {
	if name == "" {
		return fmt.Errorf("name cannot be empty")
	}

	if matched, _ := regexp.MatchString(`^[a-zA-Z][a-zA-Z0-9_-]*$`, name); !matched {
		return fmt.Errorf("invalid name %q: must start with letter and contain only letters, numbers, underscores, and hyphens", name)
	}

	return nil
}

// ValidatePath checks if a path is valid and safe.
func ValidatePath(path string) error {
	if path == "" {
		return fmt.Errorf("path cannot be empty")
	}

	// Check for path traversal
	cleaned := filepath.Clean(path)
	if strings.Contains(cleaned, "..") {
		return fmt.Errorf("invalid path %q: contains path traversal", path)
	}

	return nil
}

// ValidateURL checks if a string is a valid URL.
func ValidateURL(rawURL string) error {
	if rawURL == "" {
		return fmt.Errorf("URL cannot be empty")
	}

	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("invalid URL %q: %w", rawURL, err)
	}

	if parsedURL.Scheme == "" {
		return fmt.Errorf("invalid URL %q: missing scheme", rawURL)
	}

	return nil
}

// ValidateRequired checks if a value is not empty.
func ValidateRequired(value, fieldName string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%s is required", fieldName)
	}
	return nil
}

// ValidateEmail checks if a string is a valid email address.
func ValidateEmail(email string) error {
	if email == "" {
		return fmt.Errorf("email cannot be empty")
	}

	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	if !emailRegex.MatchString(email) {
		return fmt.Errorf("invalid email address %q", email)
	}

	return nil
}

// ValidateMinLength checks if a string meets minimum length requirement.
func ValidateMinLength(value string, minLength int, fieldName string) error {
	if len(value) < minLength {
		return fmt.Errorf("%s must be at least %d characters", fieldName, minLength)
	}
	return nil
}

// ValidateMaxLength checks if a string doesn't exceed maximum length.
func ValidateMaxLength(value string, maxLength int, fieldName string) error {
	if len(value) > maxLength {
		return fmt.Errorf("%s must not exceed %d characters", fieldName, maxLength)
	}
	return nil
}

// ValidatePattern checks if a value matches a regex pattern.
func ValidatePattern(value, pattern, fieldName string) error {
	matched, err := regexp.MatchString(pattern, value)
	if err != nil {
		return fmt.Errorf("invalid pattern: %w", err)
	}

	if !matched {
		return fmt.Errorf("%s does not match required pattern", fieldName)
	}

	return nil
}

// ValidateOneOf checks if a value is one of the allowed values.
func ValidateOneOf(value string, allowed []string, fieldName string) error {
	for _, a := range allowed {
		if value == a {
			return nil
		}
	}

	return fmt.Errorf("%s must be one of: %s", fieldName, strings.Join(allowed, ", "))
}
