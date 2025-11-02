package events

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHookRegistry(t *testing.T) {
	SkipInCI(t)

	t.Run("register hook", func(t *testing.T) {
		registry := NewHookRegistry()

		registration := &HookRegistration{
			PluginName:   "test-plugin",
			EventPattern: "test.*",
			Priority:     PriorityDefault,
			Handler: func(ctx context.Context, event Event) error {
				return nil
			},
		}

		err := registry.Register(registration)
		assert.NoError(t, err)
		assert.NotEmpty(t, registration.ID)

		// Verify hook is stored
		hook, exists := registry.GetHook(registration.ID)
		assert.True(t, exists)
		assert.Equal(t, "test-plugin", hook.PluginName)
	})

	t.Run("register with custom ID", func(t *testing.T) {
		registry := NewHookRegistry()

		registration := &HookRegistration{
			ID:           "custom-id-123",
			PluginName:   "test-plugin",
			EventPattern: "test.*",
			Priority:     PriorityDefault,
			Handler: func(ctx context.Context, event Event) error {
				return nil
			},
		}

		err := registry.Register(registration)
		assert.NoError(t, err)
		assert.Equal(t, "custom-id-123", registration.ID)
	})

	t.Run("duplicate ID error", func(t *testing.T) {
		registry := NewHookRegistry()

		registration1 := &HookRegistration{
			ID:           "duplicate-id",
			PluginName:   "plugin1",
			EventPattern: "test.*",
			Priority:     PriorityDefault,
			Handler: func(ctx context.Context, event Event) error {
				return nil
			},
		}

		registration2 := &HookRegistration{
			ID:           "duplicate-id",
			PluginName:   "plugin2",
			EventPattern: "test.*",
			Priority:     PriorityDefault,
			Handler: func(ctx context.Context, event Event) error {
				return nil
			},
		}

		err := registry.Register(registration1)
		assert.NoError(t, err)

		err = registry.Register(registration2)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "already exists")
	})

	t.Run("invalid registration", func(t *testing.T) {
		registry := NewHookRegistry()

		// Missing plugin name
		registration := &HookRegistration{
			EventPattern: "test.*",
			Handler: func(ctx context.Context, event Event) error {
				return nil
			},
		}

		err := registry.Register(registration)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "plugin name is required")
	})

	t.Run("unregister hook", func(t *testing.T) {
		registry := NewHookRegistry()

		registration := &HookRegistration{
			PluginName:   "test-plugin",
			EventPattern: "test.*",
			Priority:     PriorityDefault,
			Handler: func(ctx context.Context, event Event) error {
				return nil
			},
		}

		err := registry.Register(registration)
		require.NoError(t, err)

		// Unregister
		err = registry.Unregister(registration.ID)
		assert.NoError(t, err)

		// Verify hook is removed
		_, exists := registry.GetHook(registration.ID)
		assert.False(t, exists)
	})

	t.Run("unregister non-existent hook", func(t *testing.T) {
		registry := NewHookRegistry()

		err := registry.Unregister("non-existent-id")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "not found")
	})
}

func TestHookRegistryMatching(t *testing.T) {
	SkipInCI(t)

	registry := NewHookRegistry()

	// Register hooks with different patterns and priorities
	hooks := []struct {
		pattern  string
		priority EventPriority
	}{
		{"plugin.*", PriorityCore},
		{"plugin.started", PrioritySystem},
		{"*.error", PriorityUser},
		{"system.*", PriorityDefault},
		{"*", PriorityLow},
	}

	for i, h := range hooks {
		registration := &HookRegistration{
			ID:           fmt.Sprintf("hook-%d", i),
			PluginName:   fmt.Sprintf("plugin-%d", i),
			EventPattern: h.pattern,
			Priority:     h.priority,
			Handler: func(ctx context.Context, event Event) error {
				return nil
			},
		}
		err := registry.Register(registration)
		require.NoError(t, err)
	}

	t.Run("match plugin.started", func(t *testing.T) {
		matches := registry.GetHooksForEvent("plugin.started")
		assert.Len(t, matches, 3) // plugin.*, plugin.started, *

		// Check priority ordering
		assert.Equal(t, EventPriority(0), matches[0].Priority)   // System
		assert.Equal(t, EventPriority(20), matches[1].Priority)  // Core
		assert.Equal(t, EventPriority(80), matches[2].Priority)  // Low
	})

	t.Run("match plugin.error", func(t *testing.T) {
		matches := registry.GetHooksForEvent("plugin.error")
		assert.Len(t, matches, 3) // plugin.*, *.error, *

		// Check priority ordering
		assert.Equal(t, EventPriority(20), matches[0].Priority)  // Core
		assert.Equal(t, EventPriority(60), matches[1].Priority)  // User
		assert.Equal(t, EventPriority(80), matches[2].Priority)  // Low
	})

	t.Run("match system.info", func(t *testing.T) {
		matches := registry.GetHooksForEvent("system.info")
		assert.Len(t, matches, 2) // system.*, *

		assert.Equal(t, EventPriority(50), matches[0].Priority)  // Default
		assert.Equal(t, EventPriority(80), matches[1].Priority)  // Low
	})

	t.Run("no match", func(t *testing.T) {
		matches := registry.GetHooksForEvent("unknown.event")
		assert.Len(t, matches, 1) // Only * matches
		assert.Equal(t, EventPriority(80), matches[0].Priority)
	})
}

func TestHookRegistryByPlugin(t *testing.T) {
	SkipInCI(t)

	registry := NewHookRegistry()

	// Register multiple hooks for same plugin
	for i := 0; i < 3; i++ {
		registration := &HookRegistration{
			PluginName:   "test-plugin",
			EventPattern: fmt.Sprintf("event.%d", i),
			Priority:     PriorityDefault,
			Handler: func(ctx context.Context, event Event) error {
				return nil
			},
		}
		err := registry.Register(registration)
		require.NoError(t, err)
	}

	// Register hooks for another plugin
	registration := &HookRegistration{
		PluginName:   "other-plugin",
		EventPattern: "other.*",
		Priority:     PriorityDefault,
		Handler: func(ctx context.Context, event Event) error {
			return nil
		},
	}
	err := registry.Register(registration)
	require.NoError(t, err)

	// Get hooks by plugin
	hooks := registry.GetHooksByPlugin("test-plugin")
	assert.Len(t, hooks, 3)

	hooks = registry.GetHooksByPlugin("other-plugin")
	assert.Len(t, hooks, 1)

	hooks = registry.GetHooksByPlugin("non-existent")
	assert.Len(t, hooks, 0)
}

func TestHookRegistryStats(t *testing.T) {
	SkipInCI(t)

	registry := NewHookRegistry()

	// Register hooks
	for i := 0; i < 5; i++ {
		registration := &HookRegistration{
			PluginName:   fmt.Sprintf("plugin-%d", i%2),
			EventPattern: fmt.Sprintf("event.%d", i),
			Priority:     PriorityDefault,
			Handler: func(ctx context.Context, event Event) error {
				return nil
			},
		}
		err := registry.Register(registration)
		require.NoError(t, err)
	}

	// Unregister one
	allHooks := registry.GetAllHooks()
	err := registry.Unregister(allHooks[0].ID)
	require.NoError(t, err)

	stats := registry.GetStats()
	assert.Equal(t, int64(5), stats["total_hooks"])
	assert.Equal(t, int64(4), stats["active_hooks"])
	assert.Equal(t, 4, stats["patterns"]) // 4 unique patterns
	assert.Equal(t, 2, stats["plugins"])  // 2 unique plugins
}

func TestHookRegistryDependencies(t *testing.T) {
	SkipInCI(t)

	t.Run("no dependencies", func(t *testing.T) {
		registry := NewHookRegistry()

		registration := &HookRegistration{
			ID:           "hook-1",
			PluginName:   "plugin",
			EventPattern: "test.*",
			Priority:     PriorityDefault,
			Handler: func(ctx context.Context, event Event) error {
				return nil
			},
		}

		err := registry.Register(registration)
		require.NoError(t, err)

		err = registry.ValidateHookDependencies()
		assert.NoError(t, err)
	})

	t.Run("valid dependencies", func(t *testing.T) {
		registry := NewHookRegistry()

		// Register hooks with dependencies
		hook1 := &HookRegistration{
			ID:           "hook-1",
			PluginName:   "plugin1",
			EventPattern: "test.*",
			Priority:     PriorityDefault,
			Metadata: map[string]interface{}{
				"depends_on": []string{"hook-2"},
			},
			Handler: func(ctx context.Context, event Event) error {
				return nil
			},
		}

		hook2 := &HookRegistration{
			ID:           "hook-2",
			PluginName:   "plugin2",
			EventPattern: "test.*",
			Priority:     PriorityDefault,
			Handler: func(ctx context.Context, event Event) error {
				return nil
			},
		}

		err := registry.Register(hook1)
		require.NoError(t, err)
		err = registry.Register(hook2)
		require.NoError(t, err)

		err = registry.ValidateHookDependencies()
		assert.NoError(t, err)
	})

	t.Run("circular dependency", func(t *testing.T) {
		registry := NewHookRegistry()

		// Create circular dependency: hook1 -> hook2 -> hook3 -> hook1
		hook1 := &HookRegistration{
			ID:           "hook-1",
			PluginName:   "plugin1",
			EventPattern: "test.*",
			Priority:     PriorityDefault,
			Metadata: map[string]interface{}{
				"depends_on": []string{"hook-2"},
			},
			Handler: func(ctx context.Context, event Event) error {
				return nil
			},
		}

		hook2 := &HookRegistration{
			ID:           "hook-2",
			PluginName:   "plugin2",
			EventPattern: "test.*",
			Priority:     PriorityDefault,
			Metadata: map[string]interface{}{
				"depends_on": []string{"hook-3"},
			},
			Handler: func(ctx context.Context, event Event) error {
				return nil
			},
		}

		hook3 := &HookRegistration{
			ID:           "hook-3",
			PluginName:   "plugin3",
			EventPattern: "test.*",
			Priority:     PriorityDefault,
			Metadata: map[string]interface{}{
				"depends_on": []string{"hook-1"},
			},
			Handler: func(ctx context.Context, event Event) error {
				return nil
			},
		}

		err := registry.Register(hook1)
		require.NoError(t, err)
		err = registry.Register(hook2)
		require.NoError(t, err)
		err = registry.Register(hook3)
		require.NoError(t, err)

		err = registry.ValidateHookDependencies()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "circular dependency")
	})
}

func TestHookExecutor(t *testing.T) {
	SkipInCI(t)

	t.Run("successful execution", func(t *testing.T) {
		registry := NewHookRegistry()
		executor := NewHookExecutor(registry)

		executed := false
		registration := &HookRegistration{
			PluginName:   "test-plugin",
			EventPattern: "test.*",
			Priority:     PriorityDefault,
			Timeout:      1 * time.Second,
			Handler: func(ctx context.Context, event Event) error {
				executed = true
				return nil
			},
		}

		err := registry.Register(registration)
		require.NoError(t, err)

		event := createTestEvent("test.event", "test", EventTypeSystem)
		err = executor.ExecuteHook(context.Background(), registration, event)

		assert.NoError(t, err)
		assert.True(t, executed)
	})

	t.Run("execution with error", func(t *testing.T) {
		registry := NewHookRegistry()
		executor := NewHookExecutor(registry)

		registration := &HookRegistration{
			PluginName:   "test-plugin",
			EventPattern: "test.*",
			Priority:     PriorityDefault,
			Timeout:      1 * time.Second,
			MaxRetries:   0,
			Handler: func(ctx context.Context, event Event) error {
				return errors.New("handler error")
			},
		}

		err := registry.Register(registration)
		require.NoError(t, err)

		event := createTestEvent("test.event", "test", EventTypeSystem)
		err = executor.ExecuteHook(context.Background(), registration, event)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "handler error")
	})

	t.Run("execution timeout", func(t *testing.T) {
		registry := NewHookRegistry()
		executor := NewHookExecutor(registry)

		registration := &HookRegistration{
			PluginName:   "test-plugin",
			EventPattern: "test.*",
			Priority:     PriorityDefault,
			Timeout:      100 * time.Millisecond,
			MaxRetries:   0,
			Handler: func(ctx context.Context, event Event) error {
				time.Sleep(200 * time.Millisecond)
				return nil
			},
		}

		err := registry.Register(registration)
		require.NoError(t, err)

		event := createTestEvent("test.event", "test", EventTypeSystem)
		err = executor.ExecuteHook(context.Background(), registration, event)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "timeout")
	})

	t.Run("execution with panic", func(t *testing.T) {
		registry := NewHookRegistry()
		executor := NewHookExecutor(registry)

		registration := &HookRegistration{
			PluginName:   "test-plugin",
			EventPattern: "test.*",
			Priority:     PriorityDefault,
			Timeout:      1 * time.Second,
			MaxRetries:   0,
			Handler: func(ctx context.Context, event Event) error {
				panic("handler panic")
			},
		}

		err := registry.Register(registration)
		require.NoError(t, err)

		event := createTestEvent("test.event", "test", EventTypeSystem)
		err = executor.ExecuteHook(context.Background(), registration, event)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "panic")
	})

	t.Run("execution with retry", func(t *testing.T) {
		registry := NewHookRegistry()
		executor := NewHookExecutor(registry)
		executor.retryPolicy = &RetryPolicy{
			MaxAttempts:  2,
			InitialDelay: 10 * time.Millisecond,
			MaxDelay:     100 * time.Millisecond,
			Multiplier:   2.0,
			Jitter:       false,
		}

		attempts := 0
		registration := &HookRegistration{
			PluginName:   "test-plugin",
			EventPattern: "test.*",
			Priority:     PriorityDefault,
			Timeout:      1 * time.Second,
			MaxRetries:   2,
			Handler: func(ctx context.Context, event Event) error {
				attempts++
				if attempts < 3 {
					return errors.New("temporary error")
				}
				return nil
			},
		}

		err := registry.Register(registration)
		require.NoError(t, err)

		event := createTestEvent("test.event", "test", EventTypeSystem)
		err = executor.ExecuteHook(context.Background(), registration, event)

		assert.NoError(t, err)
		assert.Equal(t, 3, attempts)
	})
}

func TestPatternMatching(t *testing.T) {
	SkipInCI(t)

	tests := []struct {
		pattern  string
		event    string
		expected bool
	}{
		{"exact", "exact", true},
		{"exact", "different", false},
		{"prefix*", "prefix.suffix", true},
		{"prefix*", "other.suffix", false},
		{"*suffix", "prefix.suffix", true},
		{"*suffix", "prefix.other", false},
		{"pre*suf", "pre.middle.suf", true},
		{"pre*suf", "pre.middle.other", false},
		{"*", "anything", true},
		{"*.event", "system.event", true},
		{"plugin.*", "plugin.started", true},
		{"plugin.*.error", "plugin.auth.error", true},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("%s matches %s", tt.pattern, tt.event), func(t *testing.T) {
			result := matchesPattern(tt.pattern, tt.event)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestConcurrentRegistration(t *testing.T) {
	SkipInCI(t)

	registry := NewHookRegistry()
	var wg sync.WaitGroup

	// Register hooks concurrently
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			registration := &HookRegistration{
				PluginName:   fmt.Sprintf("plugin-%d", id),
				EventPattern: fmt.Sprintf("event.%d", id),
				Priority:     EventPriority(id % 100),
				Handler: func(ctx context.Context, event Event) error {
					return nil
				},
			}

			err := registry.Register(registration)
			assert.NoError(t, err)
		}(i)
	}

	wg.Wait()

	// Verify all hooks were registered
	allHooks := registry.GetAllHooks()
	assert.Len(t, allHooks, 100)

	stats := registry.GetStats()
	assert.Equal(t, int64(100), stats["total_hooks"])
	assert.Equal(t, int64(100), stats["active_hooks"])
}

func TestCircuitBreaker(t *testing.T) {
	SkipInCI(t)

	t.Run("circuit breaker opens on failures", func(t *testing.T) {
		registry := NewHookRegistry()
		executor := NewHookExecutor(registry)

		failCount := 0
		registration := &HookRegistration{
			ID:           "test-hook",
			PluginName:   "test-plugin",
			EventPattern: "test.*",
			Priority:     PriorityDefault,
			Timeout:      1 * time.Second,
			MaxRetries:   0,
			Handler: func(ctx context.Context, event Event) error {
				failCount++
				return errors.New("failure")
			},
		}

		err := registry.Register(registration)
		require.NoError(t, err)

		event := createTestEvent("test.event", "test", EventTypeSystem)

		// Trigger failures to open circuit
		for i := 0; i < 5; i++ {
			_ = executor.ExecuteHook(context.Background(), registration, event)
		}

		// Circuit should be open now
		breaker := executor.getCircuitBreaker("test-hook")
		assert.NotNil(t, breaker)
		assert.Equal(t, CircuitOpen, breaker.State)

		// Next call should fail immediately
		err = executor.ExecuteHook(context.Background(), registration, event)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "circuit breaker open")
	})
}

// Benchmark tests
func BenchmarkHookRegistry(b *testing.B) {
	registry := NewHookRegistry()

	// Pre-register hooks
	for i := 0; i < 100; i++ {
		registration := &HookRegistration{
			PluginName:   fmt.Sprintf("plugin-%d", i),
			EventPattern: fmt.Sprintf("event.%d", i%10),
			Priority:     EventPriority(i % 100),
			Handler: func(ctx context.Context, event Event) error {
				return nil
			},
		}
		_ = registry.Register(registration)
	}

	b.Run("Register", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			registration := &HookRegistration{
				PluginName:   "bench-plugin",
				EventPattern: "bench.*",
				Priority:     PriorityDefault,
				Handler: func(ctx context.Context, event Event) error {
					return nil
				},
			}
			_ = registry.Register(registration)
		}
	})

	b.Run("GetHooksForEvent", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = registry.GetHooksForEvent("event.5")
		}
	})

	b.Run("GetHooksByPlugin", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = registry.GetHooksByPlugin("plugin-50")
		}
	})
}