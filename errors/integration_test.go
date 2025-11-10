package errors

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"testing"
)

// TestScenario1InvalidConfigError tests scenario where invalid config error is encountered
func TestScenario1InvalidConfigError(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))

	// Simulate config file parsing
	filePath := "/etc/gometa/config.yaml"
	parseConfigFile := func(path string) error {
		// Simulate parsing error
		parseErr := fmt.Errorf("yaml syntax error on line 42")

		// Wrap with context
		var err error = WrapInvalidConfig(parseErr, "failed to parse configuration file")
		err = EnrichContext(err, "file", path)
		err = EnrichContext(err, "stage", "initialization")

		return err
	}

	err := parseConfigFile(filePath)
	if err == nil {
		t.Fatalf("expected error")
	}

	// Verify error properties
	if !IsType(err, ErrCodeInvalidConfig) {
		t.Errorf("expected invalid config error")
	}

	if Code(err) != ErrCodeInvalidConfig {
		t.Errorf("expected invalid config code")
	}

	if !IsCategory(err, CategoryConfiguration) {
		t.Errorf("expected configuration category")
	}

	// Verify context
	ctx := GetContext(err)
	if ctx["file"] != filePath {
		t.Errorf("expected file in context")
	}

	if ctx["stage"] != "initialization" {
		t.Errorf("expected stage in context")
	}

	// Verify error chain
	if errors.Unwrap(err) == nil {
		t.Errorf("expected wrapped cause")
	}

	logger.Error("Configuration error",
		slog.String("error", err.Error()),
		slog.String("error_code", string(Code(err))),
		slog.Any("context", GetContext(err)),
	)
}

// TestScenario2ModuleNotFoundError tests module not found with dependency context
func TestScenario2ModuleNotFoundError(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))

	// Simulate module dependency resolution
	requester := "app"
	resolveModule := func(moduleName string, requester string) error {
		// Simulate module resolution failure
		var err error = NewModuleNotFound(moduleName)
		err = EnrichContext(err, "requester", requester)
		err = EnrichContext(err, "search_paths", []string{"/modules", "/plugins"})

		return err
	}

	err := resolveModule("parser", requester)
	if err == nil {
		t.Fatalf("expected error")
	}

	// Verify error properties
	if !IsType(err, ErrCodeModuleNotFound) {
		t.Errorf("expected module not found error")
	}

	if !IsRecoverable(err) {
		t.Errorf("expected recoverable error")
	}

	if GetRecoverySuggestion(err) != SuggestionFallback {
		t.Errorf("expected fallback recovery suggestion")
	}

	// Verify context
	ctx := GetContext(err)
	if ctx["requester"] != requester {
		t.Errorf("expected requester in context")
	}

	// Test graceful recovery
	result, recoveryErr := TryRecover(err, nil, logger)

	if result != nil {
		t.Errorf("expected nil result on recovery")
	}

	if recoveryErr != nil {
		t.Errorf("expected nil error on recovery")
	}

	logger.Info("Module loading failed but recovered",
		slog.String("module", "parser"),
		slog.String("recovery_strategy", "use_default"),
	)
}

// TestScenario3GracefulRecoveryFromNonCriticalError tests graceful recovery
func TestScenario3GracefulRecoveryFromNonCriticalError(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))

	// Simulate loading optional plugin with graceful degradation
	loadOptionalPlugin := func(name string) (interface{}, error) {
		// Simulate plugin not found error (which is recoverable)
		err := NewModuleNotFound(name)

		// For non-critical plugins, we can recover
		if IsRecoverable(err) {
			logger.Warn("optional plugin not available",
				slog.String("plugin", name),
				slog.String("error", err.Error()),
			)
			// Return nil plugin and nil error (graceful degradation)
			return nil, nil
		}

		// For critical failures, propagate
		return nil, err
	}

	plugin, err := loadOptionalPlugin("reporting")

	// Verify graceful degradation
	if plugin != nil {
		t.Errorf("expected nil plugin")
	}

	if err != nil {
		t.Errorf("expected nil error after graceful recovery")
	}

	// Verify warning was logged
	logger.Info("Application initialized with reduced functionality",
		slog.String("status", "degraded"),
	)
}

// TestScenario4ErrorWrappingAndUnwrapping tests error chain preservation
func TestScenario4ErrorWrappingAndUnwrapping(t *testing.T) {
	// Simulate error chain through multiple layers

	// Layer 1: Low-level file I/O error
	layer1Err := fmt.Errorf("permission denied")

	// Layer 2: File system wrapper
	layer2Err := WrapFileSystem(layer1Err, "read", "/config/db.yaml")

	// Layer 3: Module loading wrapper
	layer3Err := WrapModuleLoadFailed(layer2Err, "database")

	// Verify the chain
	if Code(layer3Err) != ErrCodeModuleLoadFailed {
		t.Errorf("top level should be module load failed")
	}

	// Unwrap and check chain
	unwrapped := errors.Unwrap(layer3Err)
	if Code(unwrapped) != ErrCodeFileSystem {
		t.Errorf("second level should be file system error")
	}

	// Continue unwrapping
	unwrapped2 := errors.Unwrap(unwrapped)
	if unwrapped2.Error() != "permission denied" {
		t.Errorf("third level should be original error")
	}

	// Verify chain string representation
	chainStr := ChainString(layer3Err)
	if !contains(chainStr, "ERR_MODULE_LOAD_FAILED") {
		t.Errorf("chain should contain module load failed")
	}
	if !contains(chainStr, "ERR_FILE_SYSTEM") {
		t.Errorf("chain should contain file system error")
	}
	if !contains(chainStr, "permission denied") {
		t.Errorf("chain should contain root cause")
	}
}

// TestScenario5ErrorTypeMatching tests matching errors by code
func TestScenario5ErrorTypeMatching(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))

	// Create different error types
	configErr := NewInvalidConfig("missing required field")
	notFoundErr := NewNotFound("Config", "default.yaml")
	internalErr := NewInternal("unexpected state")

	// Test type matching
	if !MatchError(configErr, ErrCodeInvalidConfig, ErrCodeNotFound) {
		t.Errorf("should match config error")
	}

	if !MatchError(notFoundErr, ErrCodeInvalidConfig, ErrCodeNotFound) {
		t.Errorf("should match not found error")
	}

	if !MatchError(internalErr, ErrCodeInternal) {
		t.Errorf("should match internal error")
	}

	// Test recovery decisions based on error type
	errorHandler := func(err error) string {
		switch {
		case IsType(err, ErrCodeInvalidConfig):
			return "fail_fast"
		case IsType(err, ErrCodeNotFound):
			return "use_fallback"
		case IsRecoverable(err):
			return "retry"
		default:
			return "escalate"
		}
	}

	if errorHandler(configErr) != "fail_fast" {
		t.Errorf("config error should fail fast")
	}

	if errorHandler(notFoundErr) != "use_fallback" {
		t.Errorf("not found error should use fallback")
	}

	if errorHandler(internalErr) != "escalate" {
		t.Errorf("internal error should escalate")
	}

	logger.Info("Error routing decision made",
		slog.String("error_code", string(Code(configErr))),
		slog.String("decision", errorHandler(configErr)),
	)
}

// TestScenario6MultipleErrorTypesWithContext tests multiple error types with rich context
func TestScenario6MultipleErrorTypesWithContext(t *testing.T) {
	testCases := []struct {
		name string
		err  error
		code ErrorCode
	}{
		{
			"database connection",
			NewDatabase("connect", "connection timeout"),
			ErrCodeDatabase,
		},
		{
			"validation failure",
			NewValidationFailed("user", "email format invalid"),
			ErrCodeValidationFailed,
		},
		{
			"circular dependency",
			NewCircularDependency([]string{"moduleA", "moduleB", "moduleA"}),
			ErrCodeCircularDep,
		},
		{
			"unauthorized access",
			NewUnauthorized("admin_panel"),
			ErrCodeUnauthorized,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if Code(tc.err) != tc.code {
				t.Errorf("expected code %v, got %v", tc.code, Code(tc.err))
			}

			if GetContext(tc.err) == nil {
				t.Errorf("expected non-nil context")
			}

			// Verify error has proper message
			if tc.err.Error() == "" {
				t.Errorf("error message should not be empty")
			}
		})
	}
}

// TestScenario7ErrorRecoveryWithHandler tests recovery handler pattern
func TestScenario7ErrorRecoveryWithHandler(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	recovery := NewRecovery(logger)

	// Register handlers for specific error types
	recovery.Register(ErrCodeModuleNotFound, func(err error) error {
		logger.Info("Module not found, using fallback module")
		return nil
	})

	recovery.Register(ErrCodeDatabase, func(err error) error {
		logger.Info("Database error, will retry connection",
			slog.String("error", err.Error()),
		)
		return nil
	})

	// Test recovery flow
	err1 := NewModuleNotFound("analytics")
	if recovery.Handle(err1) != nil {
		t.Errorf("handler should return nil for module not found")
	}

	err2 := NewDatabase("query", "connection reset")
	if recovery.Handle(err2) != nil {
		t.Errorf("handler should return nil for database error")
	}

	// Test unhandled error type
	err3 := NewInvalidConfig("bad config")
	if recovery.Handle(err3) == nil {
		t.Errorf("unhandled error should be returned")
	}
}

// TestIntegrationWithLogging tests error integration with structured logging
func TestIntegrationWithLogging(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))

	var err error = NewModuleLoadFailed("plugin-system", "configuration not found")
	err = EnrichContext(err, "plugin_dir", "/usr/lib/gometa/plugins")
	err = EnrichContext(err, "retry_count", 0)

	// Log error with all context
	logger.Error("Module initialization failed",
		slog.String("error", err.Error()),
		slog.String("error_code", string(Code(err))),
		slog.String("category", string(Category(err))),
		slog.Bool("recoverable", IsRecoverable(err)),
		slog.Any("context", GetContext(err)),
	)

	// Verify we can extract all information
	if Code(err) != ErrCodeModuleLoadFailed {
		t.Errorf("expected correct error code")
	}

	ctx := GetContext(err)
	if ctx["plugin_dir"] != "/usr/lib/gometa/plugins" {
		t.Errorf("expected plugin_dir in context")
	}
}
