package core

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"sync"

	"github.com/go-playground/validator/v10"
)

var (
	validate     *validator.Validate
	validateOnce sync.Once
)

// getValidator returns the global validator instance, initializing it if necessary.
// Thread-safe lazy initialization using sync.Once ensures validators are registered exactly once.
func getValidator() *validator.Validate {
	validateOnce.Do(func() {
		validate = validator.New()

		// Register custom validators - panic on failure as these are critical for validation
		if err := validate.RegisterValidation("direxists", validateDirExists); err != nil {
			panic(fmt.Sprintf("failed to register direxists validator: %v", err))
		}
		if err := validate.RegisterValidation("dirreadable", validateDirReadable); err != nil {
			panic(fmt.Sprintf("failed to register dirreadable validator: %v", err))
		}
		if err := validate.RegisterValidation("dirwritable", validateDirWritable); err != nil {
			panic(fmt.Sprintf("failed to register dirwritable validator: %v", err))
		}
		if err := validate.RegisterValidation("loglevel", validateLogLevel); err != nil {
			panic(fmt.Sprintf("failed to register loglevel validator: %v", err))
		}
		if err := validate.RegisterValidation("logformat", validateLogFormat); err != nil {
			panic(fmt.Sprintf("failed to register logformat validator: %v", err))
		}
		if err := validate.RegisterValidation("logoutput", validateLogOutput); err != nil {
			panic(fmt.Sprintf("failed to register logoutput validator: %v", err))
		}
		if err := validate.RegisterValidation("alphanum_dash", validateAlphanumDash); err != nil {
			panic(fmt.Sprintf("failed to register alphanum_dash validator: %v", err))
		}
	})
	return validate
}

// validateDirExists checks if a directory exists at the given path.
// Empty strings are considered valid (let the "required" tag handle empty values).
func validateDirExists(fl validator.FieldLevel) bool {
	path := fl.Field().String()
	if path == "" {
		return true // Let "required" handle empty
	}

	info, err := os.Stat(path)
	if err != nil {
		return false
	}

	return info.IsDir()
}

// validateDirReadable checks if a directory exists and is readable.
// Empty strings are considered valid (let the "required" tag handle empty values).
func validateDirReadable(fl validator.FieldLevel) bool {
	path := fl.Field().String()
	if path == "" {
		return true // Let "required" handle empty
	}

	info, err := os.Stat(path)
	if err != nil {
		return false
	}

	if !info.IsDir() {
		return false
	}

	// Check read permissions by attempting to open the directory
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	defer func() { _ = file.Close() }() // Explicitly ignore close error in validation context

	// Try to read directory entries
	_, err = file.Readdir(1)
	if err != nil && err.Error() != "EOF" {
		return false
	}

	return true
}

// validateDirWritable checks if a directory exists and is writable.
// Empty strings are considered valid (let the "required" tag handle empty values).
func validateDirWritable(fl validator.FieldLevel) bool {
	path := fl.Field().String()
	if path == "" {
		return true // Let "required" handle empty
	}

	info, err := os.Stat(path)
	if err != nil {
		return false
	}

	if !info.IsDir() {
		return false
	}

	// Check write permissions by checking Unix permissions
	// This is a simplified check; actual write access may depend on ACLs
	mode := info.Mode()
	return mode.Perm()&0200 != 0
}

// validateLogLevel checks if the log level is one of: debug, info, warn, error.
// Empty strings are considered valid (let the "required" tag handle empty values).
func validateLogLevel(fl validator.FieldLevel) bool {
	level := fl.Field().String()
	if level == "" {
		return true // Let "required" handle empty
	}

	validLevels := map[string]bool{
		"debug": true,
		"info":  true,
		"warn":  true,
		"error": true,
	}

	return validLevels[strings.ToLower(level)]
}

// validateLogFormat checks if the log format is one of: text, json.
// Empty strings are considered valid (let the "required" tag handle empty values).
func validateLogFormat(fl validator.FieldLevel) bool {
	format := fl.Field().String()
	if format == "" {
		return true // Let "required" handle empty
	}

	validFormats := map[string]bool{
		"text": true,
		"json": true,
	}

	return validFormats[strings.ToLower(format)]
}

// validateLogOutput checks if the log output is one of: stdout, stderr.
// Empty strings are considered valid (let the "required" tag handle empty values).
func validateLogOutput(fl validator.FieldLevel) bool {
	output := fl.Field().String()
	if output == "" {
		return true // Let "required" handle empty
	}

	validOutputs := map[string]bool{
		"stdout": true,
		"stderr": true,
	}

	return validOutputs[strings.ToLower(output)]
}

// validateAlphanumDash checks if a string contains only alphanumeric characters and dashes.
// Used for project names which must match the pattern [a-zA-Z0-9-]+.
// Empty strings are considered valid (let the "required" tag handle empty values).
func validateAlphanumDash(fl validator.FieldLevel) bool {
	value := fl.Field().String()
	if value == "" {
		return true // Let "required" handle empty
	}

	// Match alphanumeric and dash only
	matched, _ := regexp.MatchString(`^[a-zA-Z0-9-]+$`, value)
	return matched
}

// structFieldToYAMLPath converts a struct field path to a YAML path.
// Example: "Config.PathsConfig.Models" -> "paths.models"
func structFieldToYAMLPath(namespace string) string {
	// Remove "Config." prefix if present
	path := strings.TrimPrefix(namespace, "Config.")

	// Split by dots
	parts := strings.Split(path, ".")

	// Convert each part to lowercase and handle special cases
	var yamlParts []string
	for _, part := range parts {
		// Remove "Config" suffix from nested config types
		part = strings.TrimSuffix(part, "Config")

		// Convert to lowercase
		yamlParts = append(yamlParts, strings.ToLower(part))
	}

	return strings.Join(yamlParts, ".")
}

// formatFieldError formats a single validation error with user-friendly message and suggestions.
func formatFieldError(fe validator.FieldError) string {
	yamlPath := structFieldToYAMLPath(fe.Namespace())
	fieldName := fe.Field()
	tag := fe.Tag()
	value := fe.Value()

	var message string
	var suggestion string

	switch tag {
	case "required":
		message = fmt.Sprintf("%s: field is required but was not provided", yamlPath)
		suggestion = fmt.Sprintf("Add '%s' to your configuration file", yamlPath)

	case "direxists":
		message = fmt.Sprintf("%s: directory '%v' does not exist", yamlPath, value)
		suggestion = fmt.Sprintf("Create it with: mkdir -p %v", value)

	case "dirreadable":
		message = fmt.Sprintf("%s: directory '%v' is not readable", yamlPath, value)
		suggestion = fmt.Sprintf("Check permissions with: ls -la %v", value)

	case "dirwritable":
		message = fmt.Sprintf("%s: directory '%v' is not writable", yamlPath, value)
		suggestion = fmt.Sprintf("Fix permissions with: chmod u+w %v", value)

	case "loglevel":
		message = fmt.Sprintf("%s: must be one of [debug, info, warn, error], got '%v'", yamlPath, value)
		suggestion = "Change to a valid log level"

	case "logformat":
		message = fmt.Sprintf("%s: must be one of [text, json], got '%v'", yamlPath, value)
		suggestion = "Change to a valid log format"

	case "logoutput":
		message = fmt.Sprintf("%s: must be one of [stdout, stderr], got '%v'", yamlPath, value)
		suggestion = "Change to a valid log output"

	case "alphanum_dash":
		message = fmt.Sprintf("%s: must contain only alphanumeric characters and dashes, got '%v'", yamlPath, value)
		suggestion = "Use only letters, numbers, and dashes (e.g., 'my-project-123')"

	default:
		message = fmt.Sprintf("%s: validation failed on tag '%s' for field '%s'", yamlPath, tag, fieldName)
		suggestion = "Check the field value and format"
	}

	// Format with suggestion
	if suggestion != "" {
		return fmt.Sprintf("%s\n    Suggested fix: %s", message, suggestion)
	}

	return message
}

// formatValidationErrors formats multiple validation errors into a user-friendly error message.
func formatValidationErrors(errs validator.ValidationErrors) string {
	if len(errs) == 0 {
		return ""
	}

	var formattedErrors []string
	for _, err := range errs {
		formattedErrors = append(formattedErrors, formatFieldError(err))
	}

	return fmt.Sprintf("Configuration validation failed:\n  - %s",
		strings.Join(formattedErrors, "\n  - "))
}
