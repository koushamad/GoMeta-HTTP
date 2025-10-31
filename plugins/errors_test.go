package plugins

import (
	"errors"
	"testing"
	"time"

	"github.com/kousha/gometa/plugins/manager"
	"github.com/stretchr/testify/assert"
)

func TestPluginError(t *testing.T) {
	baseErr := errors.New("base error")

	t.Run("with cause", func(t *testing.T) {
		err := NewPluginError("test-plugin", manager.ErrorTypeLoad, "failed to load", baseErr)
		assert.Contains(t, err.Error(), "test-plugin")
		assert.Contains(t, err.Error(), "LoadError")
		assert.Contains(t, err.Error(), "failed to load")
		assert.Contains(t, err.Error(), "base error")
		assert.Equal(t, baseErr, err.Unwrap())
	})

	t.Run("without cause", func(t *testing.T) {
		err := NewPluginError("test-plugin", manager.ErrorTypeStart, "failed to start", nil)
		assert.Contains(t, err.Error(), "test-plugin")
		assert.Contains(t, err.Error(), "StartError")
		assert.Contains(t, err.Error(), "failed to start")
		assert.NotContains(t, err.Error(), "caused by")
		assert.Nil(t, err.Unwrap())
	})

	t.Run("with context", func(t *testing.T) {
		err := NewPluginError("test-plugin", manager.ErrorTypeHealth, "health check failed", nil)
		err.WithContext("attempts", 3).WithContext("timeout", "30s")

		assert.Equal(t, 3, err.Context["attempts"])
		assert.Equal(t, "30s", err.Context["timeout"])
	})

	t.Run("timestamp is set", func(t *testing.T) {
		err := NewPluginError("test-plugin", manager.ErrorTypeValidation, "validation failed", nil)
		assert.NotZero(t, err.Timestamp)
		assert.True(t, err.Timestamp.Before(time.Now().Add(time.Second)))
	})
}

func TestErrorTypeToString(t *testing.T) {
	tests := []struct {
		errorType manager.ErrorType
		expected  string
	}{
		{manager.ErrorTypeLoad, "LoadError"},
		{manager.ErrorTypeStart, "StartError"},
		{manager.ErrorTypeStop, "StopError"},
		{manager.ErrorTypeHealth, "HealthCheckError"},
		{manager.ErrorTypeCommunication, "CommunicationError"},
		{manager.ErrorTypeValidation, "ValidationError"},
		{manager.ErrorType(999), "UnknownError"}, // Unknown type
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			result := ErrorTypeToString(tt.errorType)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestValidationError(t *testing.T) {
	t.Run("with field", func(t *testing.T) {
		err := &ValidationError{
			Field:      "timeout",
			Value:      500,
			Constraint: "max=300",
			Message:    "value exceeds maximum",
		}
		errStr := err.Error()
		assert.Contains(t, errStr, "timeout")
		assert.Contains(t, errStr, "500")
		assert.Contains(t, errStr, "max=300")
		assert.Contains(t, errStr, "value exceeds maximum")
	})

	t.Run("without field", func(t *testing.T) {
		err := &ValidationError{
			Message: "general validation error",
		}
		assert.Equal(t, "validation failed: general validation error", err.Error())
	})
}

func TestConfigurationError(t *testing.T) {
	baseErr := errors.New("file not found")

	t.Run("with field", func(t *testing.T) {
		err := &ConfigurationError{
			ConfigFile: "/path/to/config.yaml",
			Field:      "database.url",
			Message:    "invalid URL format",
			Cause:      baseErr,
		}
		errStr := err.Error()
		assert.Contains(t, errStr, "/path/to/config.yaml")
		assert.Contains(t, errStr, "database.url")
		assert.Contains(t, errStr, "invalid URL format")
		assert.Equal(t, baseErr, err.Unwrap())
	})

	t.Run("without field", func(t *testing.T) {
		err := &ConfigurationError{
			ConfigFile: "/path/to/config.yaml",
			Message:    "file corrupted",
		}
		errStr := err.Error()
		assert.Contains(t, errStr, "/path/to/config.yaml")
		assert.Contains(t, errStr, "file corrupted")
		assert.NotContains(t, errStr, "field:")
	})
}

func TestDependencyError(t *testing.T) {
	t.Run("with versions", func(t *testing.T) {
		err := &DependencyError{
			PluginName:      "my-plugin",
			DependencyName:  "dep-plugin",
			RequiredVersion: "2.0.0",
			ActualVersion:   "1.0.0",
		}
		errStr := err.Error()
		assert.Contains(t, errStr, "my-plugin")
		assert.Contains(t, errStr, "dep-plugin")
		assert.Contains(t, errStr, "2.0.0")
		assert.Contains(t, errStr, "1.0.0")
	})

	t.Run("without versions", func(t *testing.T) {
		err := &DependencyError{
			PluginName: "my-plugin",
			Message:    "dependency not found",
		}
		assert.Equal(t, "dependency error for my-plugin: dependency not found", err.Error())
	})
}

func TestExecutionError(t *testing.T) {
	baseErr := errors.New("execution failed")
	err := &ExecutionError{
		PluginName: "test-plugin",
		Method:     "Execute",
		Input:      "test-input",
		Message:    "processing failed",
		Cause:      baseErr,
		Duration:   5 * time.Second,
	}

	errStr := err.Error()
	assert.Contains(t, errStr, "test-plugin")
	assert.Contains(t, errStr, "Execute")
	assert.Contains(t, errStr, "5s")
	assert.Contains(t, errStr, "processing failed")
	assert.Equal(t, baseErr, err.Unwrap())
}

func TestTimeoutError(t *testing.T) {
	err := &TimeoutError{
		PluginName: "slow-plugin",
		Operation:  "Initialize",
		Timeout:    30 * time.Second,
		Message:    "initialization took too long",
	}

	errStr := err.Error()
	assert.Contains(t, errStr, "slow-plugin")
	assert.Contains(t, errStr, "Initialize")
	assert.Contains(t, errStr, "30s")
	assert.Contains(t, errStr, "initialization took too long")
}

func TestCommunicationError(t *testing.T) {
	baseErr := errors.New("connection refused")
	err := &CommunicationError{
		PluginName: "remote-plugin",
		Method:     "Execute",
		Message:    "RPC call failed",
		Cause:      baseErr,
	}

	errStr := err.Error()
	assert.Contains(t, errStr, "remote-plugin")
	assert.Contains(t, errStr, "Execute")
	assert.Contains(t, errStr, "RPC call failed")
	assert.Equal(t, baseErr, err.Unwrap())
}

func TestVersionError(t *testing.T) {
	err := &VersionError{
		PluginName:      "versioned-plugin",
		RequiredVersion: "2.0.0",
		ActualVersion:   "1.5.0",
		Message:         "major version mismatch",
	}

	errStr := err.Error()
	assert.Contains(t, errStr, "versioned-plugin")
	assert.Contains(t, errStr, "2.0.0")
	assert.Contains(t, errStr, "1.5.0")
	assert.Contains(t, errStr, "major version mismatch")
}

func TestCircularDependencyError(t *testing.T) {
	err := &CircularDependencyError{
		Cycle:   []string{"plugin-a", "plugin-b", "plugin-c", "plugin-a"},
		Message: "cannot resolve dependencies",
	}

	errStr := err.Error()
	assert.Contains(t, errStr, "plugin-a -> plugin-b -> plugin-c -> plugin-a")
	assert.Contains(t, errStr, "cannot resolve dependencies")
}

func TestNotFoundError(t *testing.T) {
	t.Run("with search path", func(t *testing.T) {
		err := &NotFoundError{
			PluginName: "missing-plugin",
			SearchPath: "/usr/local/lib/plugins",
			Message:    "file does not exist",
		}
		errStr := err.Error()
		assert.Contains(t, errStr, "missing-plugin")
		assert.Contains(t, errStr, "/usr/local/lib/plugins")
		assert.Contains(t, errStr, "file does not exist")
	})

	t.Run("without search path", func(t *testing.T) {
		err := &NotFoundError{
			PluginName: "missing-plugin",
			Message:    "not registered",
		}
		errStr := err.Error()
		assert.Contains(t, errStr, "missing-plugin")
		assert.Contains(t, errStr, "not registered")
		assert.NotContains(t, errStr, " in ")
	})
}

func TestStateError(t *testing.T) {
	err := &StateError{
		PluginName:         "stateful-plugin",
		CurrentState:       "stopped",
		RequestedOperation: "execute",
		Message:            "must be active to execute",
	}

	errStr := err.Error()
	assert.Contains(t, errStr, "stateful-plugin")
	assert.Contains(t, errStr, "stopped")
	assert.Contains(t, errStr, "execute")
	assert.Contains(t, errStr, "must be active to execute")
}

func TestErrorCollection(t *testing.T) {
	collection := &ErrorCollection{
		Message: "Multiple errors occurred",
		Errors:  []error{},
	}

	t.Run("empty collection", func(t *testing.T) {
		assert.False(t, collection.HasErrors())
		assert.Equal(t, 0, collection.Count())
		assert.Equal(t, "Multiple errors occurred", collection.Error())
	})

	t.Run("add errors", func(t *testing.T) {
		collection.Add(errors.New("error 1"))
		collection.Add(errors.New("error 2"))
		collection.Add(nil) // Should be ignored

		assert.True(t, collection.HasErrors())
		assert.Equal(t, 2, collection.Count())
		errStr := collection.Error()
		assert.Contains(t, errStr, "Multiple errors occurred")
		assert.Contains(t, errStr, "(2 errors)")
		assert.Contains(t, errStr, "error 1")
	})
}
