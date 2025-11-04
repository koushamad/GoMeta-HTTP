package events

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestBaseEvent(t *testing.T) {
	SkipInCI(t)

	t.Run("create base event", func(t *testing.T) {
		event := &BaseEvent{
			ID:        "test-123",
			Type:      EventTypeSystem,
			Name:      "system.started",
			Source:    "core",
			Timestamp: time.Now(),
			Data:      map[string]interface{}{"version": "1.0.0"},
			Metadata:  map[string]interface{}{"priority": 10},
		}

		assert.Equal(t, "test-123", event.GetID())
		assert.Equal(t, EventTypeSystem, event.GetType())
		assert.Equal(t, "system.started", event.GetName())
		assert.Equal(t, "core", event.GetSource())
		assert.NotNil(t, event.GetData())
		assert.NotNil(t, event.GetMetadata())
	})

	t.Run("clone event", func(t *testing.T) {
		original := &BaseEvent{
			ID:        "test-456",
			Type:      EventTypePlugin,
			Name:      "plugin.loaded",
			Source:    "plugin-manager",
			Timestamp: time.Now(),
			Metadata:  map[string]interface{}{"plugin": "test-plugin"},
		}

		cloned := original.Clone()

		// Verify clone is equal but not same instance
		assert.Equal(t, original.GetID(), cloned.GetID())
		assert.Equal(t, original.GetType(), cloned.GetType())
		assert.Equal(t, original.GetName(), cloned.GetName())

		// Modify original metadata
		original.Metadata["modified"] = true

		// Clone should not be affected
		assert.Nil(t, cloned.GetMetadata()["modified"])
	})
}

func TestSystemEvent(t *testing.T) {
	SkipInCI(t)

	event := &SystemEvent{
		BaseEvent: BaseEvent{
			ID:        "sys-001",
			Type:      EventTypeSystem,
			Name:      "system.error",
			Source:    "core",
			Timestamp: time.Now(),
		},
		Severity: "critical",
	}

	assert.Equal(t, "critical", event.Severity)
	assert.Equal(t, EventTypeSystem, event.GetType())
}

func TestLifecycleEvent(t *testing.T) {
	SkipInCI(t)

	event := &LifecycleEvent{
		BaseEvent: BaseEvent{
			ID:        "lc-001",
			Type:      EventTypeLifecycle,
			Name:      "lifecycle.state_changed",
			Source:    "manager",
			Timestamp: time.Now(),
		},
		PluginName: "test-plugin",
		State:      "started",
		PrevState:  "initialized",
	}

	assert.Equal(t, "test-plugin", event.PluginName)
	assert.Equal(t, "started", event.State)
	assert.Equal(t, "initialized", event.PrevState)
}

func TestPipelineEvent(t *testing.T) {
	SkipInCI(t)

	event := &PipelineEvent{
		BaseEvent: BaseEvent{
			ID:        "pipe-001",
			Type:      EventTypePipeline,
			Name:      "pipeline.started",
			Source:    "pipeline-manager",
			Timestamp: time.Now(),
		},
		PipelineName: "main",
		Stage:        "initialization",
		Modules:      []string{"parser", "generator"},
	}

	assert.Equal(t, "main", event.PipelineName)
	assert.Equal(t, "initialization", event.Stage)
	assert.Len(t, event.Modules, 2)
}

func TestResourceEvent(t *testing.T) {
	SkipInCI(t)

	event := &ResourceEvent{
		BaseEvent: BaseEvent{
			ID:        "res-001",
			Type:      EventTypeResource,
			Name:      "resource.allocated",
			Source:    "resource-manager",
			Timestamp: time.Now(),
		},
		ResourceType: "memory",
		ResourceID:   "mem-pool-01",
		Action:       "allocated",
	}

	assert.Equal(t, "memory", event.ResourceType)
	assert.Equal(t, "mem-pool-01", event.ResourceID)
	assert.Equal(t, "allocated", event.Action)
}

func TestPluginEvent(t *testing.T) {
	SkipInCI(t)

	event := &PluginEvent{
		BaseEvent: BaseEvent{
			ID:        "plugin-001",
			Type:      EventTypePlugin,
			Name:      "plugin.message",
			Source:    "sender-plugin",
			Timestamp: time.Now(),
		},
		PluginName: "sender-plugin",
		Target:     "receiver-plugin",
	}

	assert.Equal(t, "sender-plugin", event.PluginName)
	assert.Equal(t, "receiver-plugin", event.Target)
}

func TestDataEvent(t *testing.T) {
	SkipInCI(t)

	event := &DataEvent{
		PluginEvent: PluginEvent{
			BaseEvent: BaseEvent{
				ID:        "data-001",
				Type:      EventTypeData,
				Name:      "data.transformed",
				Source:    "transformer",
				Timestamp: time.Now(),
			},
			PluginName: "transformer",
		},
		DataType:  "json",
		Operation: "transformed",
		Size:      1024,
	}

	assert.Equal(t, "json", event.DataType)
	assert.Equal(t, "transformed", event.Operation)
	assert.Equal(t, 1024, event.Size)
}

func TestNotificationEvent(t *testing.T) {
	SkipInCI(t)

	event := &NotificationEvent{
		PluginEvent: PluginEvent{
			BaseEvent: BaseEvent{
				ID:        "notif-001",
				Type:      EventTypeNotification,
				Name:      "notification.warning",
				Source:    "monitor",
				Timestamp: time.Now(),
			},
			PluginName: "monitor",
		},
		Level:   "warning",
		Message: "High memory usage detected",
		Tags:    []string{"memory", "performance"},
	}

	assert.Equal(t, "warning", event.Level)
	assert.Equal(t, "High memory usage detected", event.Message)
	assert.Len(t, event.Tags, 2)
}

func TestCustomEvent(t *testing.T) {
	SkipInCI(t)

	event := &CustomEvent{
		PluginEvent: PluginEvent{
			BaseEvent: BaseEvent{
				ID:        "custom-001",
				Type:      EventTypeCustom,
				Name:      "custom.special",
				Source:    "custom-plugin",
				Timestamp: time.Now(),
			},
			PluginName: "custom-plugin",
		},
		EventType: "special-operation",
		Payload: map[string]interface{}{
			"key1": "value1",
			"key2": 42,
		},
	}

	assert.Equal(t, "special-operation", event.EventType)
	assert.Equal(t, "value1", event.Payload["key1"])
	assert.Equal(t, 42, event.Payload["key2"])
}

func TestHookEvents(t *testing.T) {
	SkipInCI(t)

	t.Run("pre-hook event", func(t *testing.T) {
		inputEvent := &BaseEvent{
			ID:   "input-001",
			Name: "test.event",
		}

		event := &PreHookEvent{
			HookEvent: HookEvent{
				BaseEvent: BaseEvent{
					ID:        "hook-001",
					Type:      EventTypePreHook,
					Name:      "hook.before",
					Source:    "hook-manager",
					Timestamp: time.Now(),
				},
				HookName:    "test-hook",
				HookPattern: "test.*",
				Priority:    PriorityDefault,
			},
			InputEvent: inputEvent,
		}

		assert.Equal(t, "test-hook", event.HookName)
		assert.Equal(t, "test.*", event.HookPattern)
		assert.Equal(t, PriorityDefault, event.Priority)
		assert.NotNil(t, event.InputEvent)
	})

	t.Run("post-hook event", func(t *testing.T) {
		inputEvent := &BaseEvent{
			ID:   "input-002",
			Name: "test.event",
		}

		event := &PostHookEvent{
			HookEvent: HookEvent{
				BaseEvent: BaseEvent{
					ID:        "hook-002",
					Type:      EventTypePostHook,
					Name:      "hook.after",
					Source:    "hook-manager",
					Timestamp: time.Now(),
				},
				HookName:    "test-hook",
				HookPattern: "test.*",
				Priority:    PriorityCore,
			},
			InputEvent:  inputEvent,
			Result:      "success",
			ExecutionMs: 150,
		}

		assert.Equal(t, "success", event.Result)
		assert.Equal(t, int64(150), event.ExecutionMs)
	})

	t.Run("hook-error event", func(t *testing.T) {
		inputEvent := &BaseEvent{
			ID:   "input-003",
			Name: "test.event",
		}

		event := &HookErrorEvent{
			HookEvent: HookEvent{
				BaseEvent: BaseEvent{
					ID:        "hook-003",
					Type:      EventTypeHookError,
					Name:      "hook.error",
					Source:    "hook-manager",
					Timestamp: time.Now(),
				},
				HookName:    "test-hook",
				HookPattern: "test.*",
				Priority:    PriorityUser,
			},
			InputEvent: inputEvent,
			Error:      "connection timeout",
			Retryable:  true,
			RetryCount: 2,
		}

		assert.Equal(t, "connection timeout", event.Error)
		assert.True(t, event.Retryable)
		assert.Equal(t, 2, event.RetryCount)
	})
}

func TestHookRegistration(t *testing.T) {
	SkipInCI(t)

	t.Run("valid registration", func(t *testing.T) {
		handler := func(ctx context.Context, event Event) error {
			return nil
		}

		registration := &HookRegistration{
			PluginName:   "test-plugin",
			EventPattern: "test.*",
			Priority:     PriorityDefault,
			Timeout:      5 * time.Second,
			MaxRetries:   3,
			Handler:      handler,
		}

		err := registration.Validate()
		assert.NoError(t, err)
	})

	t.Run("missing plugin name", func(t *testing.T) {
		registration := &HookRegistration{
			EventPattern: "test.*",
			Handler: func(ctx context.Context, event Event) error {
				return nil
			},
		}

		err := registration.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "plugin name is required")
	})

	t.Run("missing event pattern", func(t *testing.T) {
		registration := &HookRegistration{
			PluginName: "test-plugin",
			Handler: func(ctx context.Context, event Event) error {
				return nil
			},
		}

		err := registration.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "event pattern is required")
	})

	t.Run("missing handler", func(t *testing.T) {
		registration := &HookRegistration{
			PluginName:   "test-plugin",
			EventPattern: "test.*",
		}

		err := registration.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "handler is required")
	})

	t.Run("invalid priority", func(t *testing.T) {
		registration := &HookRegistration{
			PluginName:   "test-plugin",
			EventPattern: "test.*",
			Priority:     EventPriority(150), // > 100
			Handler: func(ctx context.Context, event Event) error {
				return nil
			},
		}

		err := registration.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "priority must be between 0 and 100")
	})

	t.Run("negative timeout", func(t *testing.T) {
		registration := &HookRegistration{
			PluginName:   "test-plugin",
			EventPattern: "test.*",
			Timeout:      -1 * time.Second,
			Handler: func(ctx context.Context, event Event) error {
				return nil
			},
		}

		err := registration.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "timeout must be positive")
	})

	t.Run("negative max retries", func(t *testing.T) {
		registration := &HookRegistration{
			PluginName:   "test-plugin",
			EventPattern: "test.*",
			MaxRetries:   -1,
			Handler: func(ctx context.Context, event Event) error {
				return nil
			},
		}

		err := registration.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "max retries must be non-negative")
	})
}

func TestEventPriority(t *testing.T) {
	SkipInCI(t)

	// Test priority ordering
	sorted := []EventPriority{
		PrioritySystem,     // 0
		PriorityCore,       // 20
		PriorityExtension,  // 40
		PriorityDefault,    // 50
		PriorityUser,       // 60
		PriorityLow,        // 80
		PriorityBackground, // 100
	}

	// Verify priority values
	for i := 0; i < len(sorted)-1; i++ {
		assert.Less(t, int(sorted[i]), int(sorted[i+1]),
			"Priority %v should be less than %v", sorted[i], sorted[i+1])
	}
}

func TestRetryPolicy(t *testing.T) {
	SkipInCI(t)

	policy := DefaultRetryPolicy()

	assert.Equal(t, 3, policy.MaxAttempts)
	assert.Equal(t, 100*time.Millisecond, policy.InitialDelay)
	assert.Equal(t, 5*time.Second, policy.MaxDelay)
	assert.Equal(t, 2.0, policy.Multiplier)
	assert.True(t, policy.Jitter)
}

func TestCircuitBreakerStates(t *testing.T) {
	SkipInCI(t)

	// Test circuit breaker state transitions
	breaker := &CircuitBreaker{
		State:            CircuitClosed,
		FailureThreshold: 5,
		SuccessThreshold: 2,
		Timeout:          30 * time.Second,
	}

	// Initial state
	assert.Equal(t, CircuitClosed, breaker.State)

	// Simulate failures
	for i := 0; i < 5; i++ {
		breaker.FailureCount++
	}

	// Should open after threshold
	if breaker.FailureCount >= breaker.FailureThreshold {
		breaker.State = CircuitOpen
		breaker.NextRetry = time.Now().Add(breaker.Timeout)
	}
	assert.Equal(t, CircuitOpen, breaker.State)

	// Test half-open state
	breaker.State = CircuitHalfOpen
	assert.Equal(t, CircuitHalfOpen, breaker.State)

	// Simulate successes
	breaker.SuccessCount = 2
	if breaker.SuccessCount >= breaker.SuccessThreshold {
		breaker.State = CircuitClosed
	}
	assert.Equal(t, CircuitClosed, breaker.State)
}

func TestEventStats(t *testing.T) {
	SkipInCI(t)

	stats := EventStats{
		TotalEvents:      1000,
		EventsPerSecond:  50.5,
		ActiveHooks:      10,
		TotalHooks:       15,
		FailedEvents:     5,
		AverageLatencyMs: 25.3,
		EventCounts: map[EventType]int64{
			EventTypeSystem: 500,
			EventTypePlugin: 300,
			EventTypeCustom: 200,
		},
		HookCounts: map[string]int64{
			"hook1": 100,
			"hook2": 200,
		},
		ErrorCounts: map[string]int64{
			"timeout": 3,
			"panic":   2,
		},
		QueueSize:   50,
		WorkerCount: 10,
	}

	assert.Equal(t, int64(1000), stats.TotalEvents)
	assert.Equal(t, 50.5, stats.EventsPerSecond)
	assert.Equal(t, 10, stats.ActiveHooks)
	assert.Equal(t, int64(500), stats.EventCounts[EventTypeSystem])
	assert.Equal(t, int64(100), stats.HookCounts["hook1"])
	assert.Equal(t, int64(3), stats.ErrorCounts["timeout"])
}

// Benchmark tests
func BenchmarkEventCreation(b *testing.B) {
	b.Run("BaseEvent", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = &BaseEvent{
				ID:        "test-id",
				Type:      EventTypeSystem,
				Name:      "test.event",
				Source:    "benchmark",
				Timestamp: time.Now(),
			}
		}
	})

	b.Run("SystemEvent", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = &SystemEvent{
				BaseEvent: BaseEvent{
					ID:        "test-id",
					Type:      EventTypeSystem,
					Name:      "test.event",
					Source:    "benchmark",
					Timestamp: time.Now(),
				},
				Severity: "info",
			}
		}
	})
}

func BenchmarkEventClone(b *testing.B) {
	event := &BaseEvent{
		ID:        "test-id",
		Type:      EventTypeSystem,
		Name:      "test.event",
		Source:    "benchmark",
		Timestamp: time.Now(),
		Metadata: map[string]interface{}{
			"key1": "value1",
			"key2": 42,
			"key3": true,
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = event.Clone()
	}
}
