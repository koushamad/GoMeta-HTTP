// Package testing_test provides tests for the test harness functionality
package testing_test

import (
	"context"
	"testing"
	"time"

	"github.com/kousha/gometa/plugins"
	plugintesting "github.com/kousha/gometa/plugins/testing"
	"github.com/stretchr/testify/assert"
)

func TestTestHarness_Lifecycle(t *testing.T) {
	plugins.SkipInCI(t)

	framework := plugintesting.NewFramework()

	t.Run("initialize_execute_cleanup", func(t *testing.T) {
		plugin := plugintesting.NewSimpleFixturePlugin()
		harness := framework.NewHarness(plugin)

		// Initialize
		config := plugins.PluginConfig{
			Name:    "test",
			Version: "1.0.0",
			Enabled: true,
		}
		err := harness.Initialize(config)
		assert.NoError(t, err)

		// Verify initialized
		err = harness.AssertInitialized()
		assert.NoError(t, err)

		// Execute
		output, err := harness.Execute("test input")
		assert.NoError(t, err)
		assert.NotNil(t, output)

		// Verify executed
		err = harness.AssertExecuted(1)
		assert.NoError(t, err)

		// Execute again
		output2, err := harness.Execute("test input 2")
		assert.NoError(t, err)
		assert.NotNil(t, output2)

		err = harness.AssertExecuted(2)
		assert.NoError(t, err)

		// Cleanup
		err = harness.Cleanup()
		assert.NoError(t, err)

		// Verify cleaned
		err = harness.AssertCleaned()
		assert.NoError(t, err)
	})

	t.Run("cannot_execute_before_init", func(t *testing.T) {
		plugin := plugintesting.NewSimpleFixturePlugin()
		harness := framework.NewHarness(plugin)

		_, err := harness.Execute("test")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "not initialized")
	})

	t.Run("cannot_cleanup_before_init", func(t *testing.T) {
		plugin := plugintesting.NewSimpleFixturePlugin()
		harness := framework.NewHarness(plugin)

		err := harness.Cleanup()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "not initialized")
	})

	t.Run("cannot_initialize_twice", func(t *testing.T) {
		plugin := plugintesting.NewSimpleFixturePlugin()
		harness := framework.NewHarness(plugin)

		config := plugins.PluginConfig{Name: "test", Version: "1.0.0"}

		err := harness.Initialize(config)
		assert.NoError(t, err)

		err = harness.Initialize(config)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "already initialized")
	})

	t.Run("cannot_cleanup_twice", func(t *testing.T) {
		plugin := plugintesting.NewSimpleFixturePlugin()
		harness := framework.NewHarness(plugin)

		config := plugins.PluginConfig{Name: "test", Version: "1.0.0"}

		err := harness.Initialize(config)
		assert.NoError(t, err)

		err = harness.Cleanup()
		assert.NoError(t, err)

		err = harness.Cleanup()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "already cleaned")
	})
}

func TestTestHarness_StateTracking(t *testing.T) {
	plugins.SkipInCI(t)

	framework := plugintesting.NewFramework()

	t.Run("tracks_state_changes", func(t *testing.T) {
		plugin := plugintesting.NewSimpleFixturePlugin()
		harness := framework.NewHarness(plugin)

		// Initial state
		state := harness.GetState()
		assert.Equal(t, "", state.Status)
		assert.Equal(t, 0, state.ExecuteCount)

		// After initialization
		config := plugins.PluginConfig{Name: "test", Version: "1.0.0"}
		harness.Initialize(config)

		state = harness.GetState()
		assert.Equal(t, "initialized", state.Status)

		// After execution
		harness.Execute("test")
		state = harness.GetState()
		assert.Equal(t, 1, state.ExecuteCount)
		assert.NotZero(t, state.LastExecuted)

		// After cleanup
		harness.Cleanup()
		state = harness.GetState()
		assert.Equal(t, "cleaned", state.Status)
	})

	t.Run("tracks_errors", func(t *testing.T) {
		plugin := plugintesting.NewFailingFixturePlugin()
		harness := framework.NewHarness(plugin)

		config := plugins.PluginConfig{Name: "test", Version: "1.0.0"}
		harness.Initialize(config)

		// Execute should fail
		_, err := harness.Execute("test")
		assert.Error(t, err)

		state := harness.GetState()
		assert.Len(t, state.Errors, 1)
		assert.Contains(t, state.Errors[0].Error(), "intentional")
	})

	t.Run("tracks_outputs", func(t *testing.T) {
		plugin := plugintesting.NewSimpleFixturePlugin()
		harness := framework.NewHarness(plugin)

		config := plugins.PluginConfig{Name: "test", Version: "1.0.0"}
		harness.Initialize(config)

		// Execute multiple times
		harness.Execute("input1")
		harness.Execute("input2")
		harness.Execute("input3")

		outputs := harness.GetAllOutputs()
		assert.Len(t, outputs, 3)

		lastOutput := harness.GetLastOutput()
		assert.Equal(t, "processed: input3", lastOutput)
	})
}

func TestTestHarness_EventTracking(t *testing.T) {
	plugins.SkipInCI(t)

	framework := plugintesting.NewFramework()

	t.Run("records_lifecycle_events", func(t *testing.T) {
		plugin := plugintesting.NewSimpleFixturePlugin()
		harness := framework.NewHarness(plugin)

		config := plugins.PluginConfig{Name: "test", Version: "1.0.0"}

		harness.Initialize(config)
		harness.Execute("test")
		harness.Cleanup()

		events := harness.RecordedEvents
		assert.Greater(t, len(events), 0)

		// Check for expected events
		eventNames := make([]string, len(events))
		for i, event := range events {
			eventNames[i] = event.Name
		}

		assert.Contains(t, eventNames, "initialize.start")
		assert.Contains(t, eventNames, "initialize.complete")
		assert.Contains(t, eventNames, "execute.start")
		assert.Contains(t, eventNames, "execute.complete")
		assert.Contains(t, eventNames, "cleanup.start")
		assert.Contains(t, eventNames, "cleanup.complete")
	})

	t.Run("verifies_expected_events", func(t *testing.T) {
		plugin := plugintesting.NewSimpleFixturePlugin()
		harness := framework.NewHarness(plugin)

		// Set expectations
		harness.ExpectEvent("initialize.start")
		harness.ExpectEvent("initialize.complete")

		config := plugins.PluginConfig{Name: "test", Version: "1.0.0"}
		harness.Initialize(config)

		// Verify events occurred
		err := harness.VerifyEvents()
		assert.NoError(t, err)
	})

	t.Run("detects_missing_events", func(t *testing.T) {
		plugin := plugintesting.NewSimpleFixturePlugin()
		harness := framework.NewHarness(plugin)

		// Expect events that won't occur
		harness.ExpectEvent("initialize.start")
		harness.ExpectEvent("execute.start")
		harness.ExpectEvent("cleanup.start")

		// Only initialize
		config := plugins.PluginConfig{Name: "test", Version: "1.0.0"}
		harness.Initialize(config)

		// Should detect missing events
		err := harness.VerifyEvents()
		assert.Error(t, err)
	})
}

func TestTestHarness_Logging(t *testing.T) {
	plugins.SkipInCI(t)

	framework := plugintesting.NewFramework()

	t.Run("captures_logs", func(t *testing.T) {
		plugin := plugintesting.NewSimpleFixturePlugin()
		harness := framework.NewHarness(plugin)

		config := plugins.PluginConfig{Name: "test", Version: "1.0.0"}
		harness.Initialize(config)
		harness.Execute("test")

		logs := harness.GetLogs()
		assert.Greater(t, len(logs), 0)

		// Check for expected log messages
		found := false
		for _, log := range logs {
			if log.Message == "Plugin initialized" {
				found = true
				break
			}
		}
		assert.True(t, found, "Expected log message not found")
	})
}

func TestTestHarness_Metrics(t *testing.T) {
	plugins.SkipInCI(t)

	framework := plugintesting.NewFramework()

	t.Run("records_metrics", func(t *testing.T) {
		plugin := plugintesting.NewSimpleFixturePlugin()
		harness := framework.NewHarness(plugin)

		config := plugins.PluginConfig{Name: "test", Version: "1.0.0"}
		harness.Initialize(config)
		harness.Execute("test")

		metrics := harness.GetMetrics()
		assert.NotEmpty(t, metrics)

		// Check for expected metrics
		executeCount, exists := metrics["execute_count"]
		assert.True(t, exists)
		assert.Equal(t, float64(1), executeCount)
	})
}

func TestTestHarness_Context(t *testing.T) {
	plugins.SkipInCI(t)

	framework := plugintesting.NewFramework()

	t.Run("with_custom_context", func(t *testing.T) {
		plugin := plugintesting.NewSimpleFixturePlugin()
		harness := framework.NewHarness(plugin)

		// Use custom context with custom type to avoid collisions
		type contextKey string
		ctx := context.WithValue(context.Background(), contextKey("key"), "value")
		harness = harness.WithContext(ctx)

		config := plugins.PluginConfig{Name: "test", Version: "1.0.0"}
		err := harness.Initialize(config)
		assert.NoError(t, err)
	})

	t.Run("with_timeout", func(t *testing.T) {
		plugin := plugintesting.NewComplexFixturePlugin()
		harness := framework.NewHarness(plugin)

		// Set a short timeout
		harness = harness.WithTimeout(100 * time.Millisecond)

		config := plugins.PluginConfig{
			Name:    "test",
			Version: "1.0.0",
			Settings: map[string]string{
				"delay": "200ms", // Longer than timeout
			},
		}

		harness.Initialize(config)

		// Should timeout
		_, err := harness.Execute("test")
		assert.Error(t, err)
	})
}

func TestTestHarness_SimulateFailure(t *testing.T) {
	plugins.SkipInCI(t)

	framework := plugintesting.NewFramework()

	tests := []struct {
		name        string
		failureType string
		validate    func(t *testing.T, harness *plugintesting.TestHarness)
	}{
		{
			name:        "simulate_init_failure",
			failureType: "initialize",
			validate: func(t *testing.T, harness *plugintesting.TestHarness) {
				err := harness.AssertInitialized()
				assert.Error(t, err)
			},
		},
		{
			name:        "simulate_execute_failure",
			failureType: "execute",
			validate: func(t *testing.T, harness *plugintesting.TestHarness) {
				state := harness.GetState()
				assert.Equal(t, "execution_failed", state.Status)
				assert.Greater(t, len(state.Errors), 0)
			},
		},
		{
			name:        "simulate_cleanup_failure",
			failureType: "cleanup",
			validate: func(t *testing.T, harness *plugintesting.TestHarness) {
				err := harness.AssertCleaned()
				assert.Error(t, err)
			},
		},
		{
			name:        "simulate_timeout",
			failureType: "timeout",
			validate: func(t *testing.T, harness *plugintesting.TestHarness) {
				// Context should be cancelled
				select {
				case <-harness.Context.Done():
					// Expected
				default:
					t.Fatal("context should be cancelled")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plugin := plugintesting.NewSimpleFixturePlugin()
			harness := framework.NewHarness(plugin)

			// Initialize first
			config := plugins.PluginConfig{Name: "test", Version: "1.0.0"}
			harness.Initialize(config)

			// Simulate failure
			harness.SimulateFailure(tt.failureType)

			// Validate
			tt.validate(t, harness)
		})
	}
}

func TestTestHarness_Reset(t *testing.T) {
	plugins.SkipInCI(t)

	framework := plugintesting.NewFramework()

	t.Run("resets_harness_state", func(t *testing.T) {
		plugin := plugintesting.NewSimpleFixturePlugin()
		harness := framework.NewHarness(plugin)

		// Setup some state
		config := plugins.PluginConfig{Name: "test", Version: "1.0.0"}
		harness.Initialize(config)
		harness.Execute("test")
		harness.ExpectEvent("test.event")

		// Reset
		harness.Reset()

		// Verify reset
		state := harness.GetState()
		assert.Equal(t, "", state.Status)
		assert.Equal(t, 0, state.ExecuteCount)
		assert.Empty(t, harness.RecordedEvents)
		assert.Empty(t, harness.ExpectedEvents)

		// Create a new plugin instance after reset to test re-initialization
		newPlugin := plugintesting.NewSimpleFixturePlugin()
		harness.Plugin = newPlugin

		// Can initialize again after reset with new plugin
		err := harness.Initialize(config)
		assert.NoError(t, err)
	})
}

func TestTestHarness_Validation(t *testing.T) {
	plugins.SkipInCI(t)

	framework := plugintesting.NewFramework()

	t.Run("validates_health_check", func(t *testing.T) {
		plugin := plugintesting.NewSimpleFixturePlugin()
		harness := framework.NewHarness(plugin)

		config := plugins.PluginConfig{Name: "test", Version: "1.0.0"}
		harness.Initialize(config)

		err := harness.ValidateHealthCheck()
		assert.NoError(t, err)
	})

	t.Run("validates_config_schema", func(t *testing.T) {
		plugin := plugintesting.NewSimpleFixturePlugin()
		harness := framework.NewHarness(plugin)

		err := harness.ValidateConfigSchema()
		assert.NoError(t, err)
	})
}

func TestTestHarness_AssertNoErrors(t *testing.T) {
	plugins.SkipInCI(t)

	framework := plugintesting.NewFramework()

	t.Run("passes_when_no_errors", func(t *testing.T) {
		plugin := plugintesting.NewSimpleFixturePlugin()
		harness := framework.NewHarness(plugin)

		config := plugins.PluginConfig{Name: "test", Version: "1.0.0"}
		harness.Initialize(config)
		harness.Execute("test")

		err := harness.AssertNoErrors()
		assert.NoError(t, err)
	})

	t.Run("fails_when_errors_exist", func(t *testing.T) {
		plugin := plugintesting.NewFailingFixturePlugin()
		harness := framework.NewHarness(plugin)

		config := plugins.PluginConfig{Name: "test", Version: "1.0.0"}
		harness.Initialize(config)
		harness.Execute("test") // Will fail

		err := harness.AssertNoErrors()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unexpected errors")
	})
}
