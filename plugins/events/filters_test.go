package events

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func createTestEvent(name, source string, eventType EventType) Event {
	return &BaseEvent{
		ID:        "test-001",
		Type:      eventType,
		Name:      name,
		Source:    source,
		Timestamp: time.Now(),
		Metadata:  map[string]interface{}{},
	}
}

func TestPatternFilter(t *testing.T) {
	SkipInCI(t)

	tests := []struct {
		name     string
		pattern  string
		event    string
		expected bool
	}{
		{"exact match", "plugin.started", "plugin.started", true},
		{"exact no match", "plugin.started", "plugin.stopped", false},
		{"wildcard suffix", "plugin.*", "plugin.started", true},
		{"wildcard suffix no match", "plugin.*", "system.started", false},
		{"wildcard prefix", "*.started", "plugin.started", true},
		{"wildcard prefix no match", "*.started", "plugin.stopped", false},
		{"wildcard middle", "plugin.*.error", "plugin.auth.error", true},
		{"wildcard middle no match", "plugin.*.error", "plugin.auth.success", false},
		{"wildcard all", "*", "anything", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filter := NewPatternFilter(tt.pattern)
			event := createTestEvent(tt.event, "test", EventTypePlugin)
			assert.Equal(t, tt.expected, filter.Match(event))
		})
	}
}

func TestPredicateFilter(t *testing.T) {
	SkipInCI(t)

	t.Run("matches predicate", func(t *testing.T) {
		filter := NewPredicateFilter("high-priority", func(e Event) bool {
			if meta := e.GetMetadata(); meta != nil {
				if priority, ok := meta["priority"].(int); ok {
					return priority > 50
				}
			}
			return false
		})

		event := createTestEvent("test.event", "test", EventTypeSystem)
		event.(*BaseEvent).Metadata["priority"] = 60

		assert.True(t, filter.Match(event))
	})

	t.Run("does not match predicate", func(t *testing.T) {
		filter := NewPredicateFilter("high-priority", func(e Event) bool {
			if meta := e.GetMetadata(); meta != nil {
				if priority, ok := meta["priority"].(int); ok {
					return priority > 50
				}
			}
			return false
		})

		event := createTestEvent("test.event", "test", EventTypeSystem)
		event.(*BaseEvent).Metadata["priority"] = 30

		assert.False(t, filter.Match(event))
	})

	t.Run("nil predicate", func(t *testing.T) {
		filter := &PredicateFilter{name: "test"}
		event := createTestEvent("test.event", "test", EventTypeSystem)
		assert.True(t, filter.Match(event))
	})
}

func TestTypeFilter(t *testing.T) {
	SkipInCI(t)

	filter := NewTypeFilter(EventTypeSystem, EventTypePlugin)

	t.Run("matches allowed type", func(t *testing.T) {
		event := createTestEvent("test.event", "test", EventTypeSystem)
		assert.True(t, filter.Match(event))

		event = createTestEvent("test.event", "test", EventTypePlugin)
		assert.True(t, filter.Match(event))
	})

	t.Run("does not match disallowed type", func(t *testing.T) {
		event := createTestEvent("test.event", "test", EventTypeCustom)
		assert.False(t, filter.Match(event))
	})
}

func TestSourceFilter(t *testing.T) {
	SkipInCI(t)

	t.Run("exact source match", func(t *testing.T) {
		filter := NewSourceFilter("plugin1", "plugin2")

		event := createTestEvent("test.event", "plugin1", EventTypePlugin)
		assert.True(t, filter.Match(event))

		event = createTestEvent("test.event", "plugin3", EventTypePlugin)
		assert.False(t, filter.Match(event))
	})

	t.Run("regex source match", func(t *testing.T) {
		filter, err := NewSourceRegexFilter("plugin-.*")
		require.NoError(t, err)

		event := createTestEvent("test.event", "plugin-auth", EventTypePlugin)
		assert.True(t, filter.Match(event))

		event = createTestEvent("test.event", "system-core", EventTypePlugin)
		assert.False(t, filter.Match(event))
	})

	t.Run("invalid regex", func(t *testing.T) {
		_, err := NewSourceRegexFilter("[invalid")
		assert.Error(t, err)
	})
}

func TestMetadataFilter(t *testing.T) {
	SkipInCI(t)

	t.Run("equality operator", func(t *testing.T) {
		filter, err := NewMetadataFilter("status", "eq", "active")
		require.NoError(t, err)

		event := createTestEvent("test.event", "test", EventTypeSystem)
		event.(*BaseEvent).Metadata["status"] = "active"
		assert.True(t, filter.Match(event))

		event.(*BaseEvent).Metadata["status"] = "inactive"
		assert.False(t, filter.Match(event))
	})

	t.Run("not equal operator", func(t *testing.T) {
		filter, err := NewMetadataFilter("status", "ne", "inactive")
		require.NoError(t, err)

		event := createTestEvent("test.event", "test", EventTypeSystem)
		event.(*BaseEvent).Metadata["status"] = "active"
		assert.True(t, filter.Match(event))

		event.(*BaseEvent).Metadata["status"] = "inactive"
		assert.False(t, filter.Match(event))
	})

	t.Run("contains operator", func(t *testing.T) {
		filter, err := NewMetadataFilter("message", "contains", "error")
		require.NoError(t, err)

		event := createTestEvent("test.event", "test", EventTypeSystem)
		event.(*BaseEvent).Metadata["message"] = "critical error occurred"
		assert.True(t, filter.Match(event))

		event.(*BaseEvent).Metadata["message"] = "operation successful"
		assert.False(t, filter.Match(event))
	})

	t.Run("regex operator", func(t *testing.T) {
		filter, err := NewMetadataFilter("code", "regex", "ERR-\\d+")
		require.NoError(t, err)

		event := createTestEvent("test.event", "test", EventTypeSystem)
		event.(*BaseEvent).Metadata["code"] = "ERR-404"
		assert.True(t, filter.Match(event))

		event.(*BaseEvent).Metadata["code"] = "SUCCESS"
		assert.False(t, filter.Match(event))
	})

	t.Run("numeric comparisons", func(t *testing.T) {
		tests := []struct {
			operator string
			value    float64
			test     float64
			expected bool
		}{
			{"gt", 50, 60, true},
			{"gt", 50, 40, false},
			{"gte", 50, 50, true},
			{"gte", 50, 49, false},
			{"lt", 50, 40, true},
			{"lt", 50, 60, false},
			{"lte", 50, 50, true},
			{"lte", 50, 51, false},
		}

		for _, tt := range tests {
			t.Run(tt.operator, func(t *testing.T) {
				filter, err := NewMetadataFilter("count", tt.operator, tt.value)
				require.NoError(t, err)

				event := createTestEvent("test.event", "test", EventTypeSystem)
				event.(*BaseEvent).Metadata["count"] = tt.test
				assert.Equal(t, tt.expected, filter.Match(event))
			})
		}
	})

	t.Run("missing metadata key", func(t *testing.T) {
		filter, err := NewMetadataFilter("missing", "eq", "value")
		require.NoError(t, err)

		event := createTestEvent("test.event", "test", EventTypeSystem)
		assert.False(t, filter.Match(event))
	})

	t.Run("invalid regex pattern", func(t *testing.T) {
		_, err := NewMetadataFilter("field", "regex", "[invalid")
		assert.Error(t, err)
	})
}

func TestCompositeFilter(t *testing.T) {
	SkipInCI(t)

	t.Run("AND logic", func(t *testing.T) {
		filter := NewCompositeFilter(
			NewPatternFilter("plugin.*"),
			NewTypeFilter(EventTypePlugin),
			NewSourceFilter("plugin1"),
		)

		// All conditions match
		event := createTestEvent("plugin.started", "plugin1", EventTypePlugin)
		assert.True(t, filter.Match(event))

		// Pattern doesn't match
		event = createTestEvent("system.started", "plugin1", EventTypePlugin)
		assert.False(t, filter.Match(event))

		// Type doesn't match
		event = createTestEvent("plugin.started", "plugin1", EventTypeSystem)
		assert.False(t, filter.Match(event))

		// Source doesn't match
		event = createTestEvent("plugin.started", "plugin2", EventTypePlugin)
		assert.False(t, filter.Match(event))
	})

	t.Run("OR logic", func(t *testing.T) {
		filter := NewOrFilter(
			NewPatternFilter("plugin.*"),
			NewPatternFilter("system.*"),
			NewPatternFilter("custom.*"),
		)

		// First pattern matches
		event := createTestEvent("plugin.started", "test", EventTypePlugin)
		assert.True(t, filter.Match(event))

		// Second pattern matches
		event = createTestEvent("system.error", "test", EventTypeSystem)
		assert.True(t, filter.Match(event))

		// Third pattern matches
		event = createTestEvent("custom.event", "test", EventTypeCustom)
		assert.True(t, filter.Match(event))

		// No pattern matches
		event = createTestEvent("other.event", "test", EventTypeData)
		assert.False(t, filter.Match(event))
	})

	t.Run("empty composite", func(t *testing.T) {
		filter := NewCompositeFilter()
		event := createTestEvent("test.event", "test", EventTypeSystem)
		assert.True(t, filter.Match(event))
	})

	t.Run("transform chain", func(t *testing.T) {
		transform1 := NewTransformFilter("add-field", func(e Event) Event {
			if base, ok := e.(*BaseEvent); ok {
				base.Metadata["field1"] = "value1"
			}
			return e
		})

		transform2 := NewTransformFilter("add-another", func(e Event) Event {
			if base, ok := e.(*BaseEvent); ok {
				base.Metadata["field2"] = "value2"
			}
			return e
		})

		filter := NewCompositeFilter(transform1, transform2)

		event := createTestEvent("test.event", "test", EventTypeSystem)
		result := filter.Transform(event)

		assert.Equal(t, "value1", result.GetMetadata()["field1"])
		assert.Equal(t, "value2", result.GetMetadata()["field2"])
	})
}

func TestRateLimitFilter(t *testing.T) {
	SkipInCI(t)

	t.Run("rate limiting", func(t *testing.T) {
		filter := NewRateLimitFilter(5) // 5 events per second
		defer filter.Stop()

		event := createTestEvent("test.event", "test", EventTypeSystem)

		// First 5 should pass immediately
		for i := 0; i < 5; i++ {
			assert.True(t, filter.Match(event), "Event %d should pass", i+1)
		}

		// 6th should be rate limited
		assert.False(t, filter.Match(event), "6th event should be rate limited")

		// Wait for token refill
		time.Sleep(250 * time.Millisecond) // Should refill ~1 token

		// Should pass again
		assert.True(t, filter.Match(event), "Event should pass after refill")
	})
}

func TestTransformFilter(t *testing.T) {
	SkipInCI(t)

	filter := NewTransformFilter("uppercase", func(e Event) Event {
		if base, ok := e.(*BaseEvent); ok {
			base.Name = strings.ToUpper(base.Name)
		}
		return e
	})

	event := createTestEvent("test.event", "test", EventTypeSystem)

	// Always matches
	assert.True(t, filter.Match(event))

	// Transforms event
	result := filter.Transform(event)
	assert.Equal(t, "TEST.EVENT", result.GetName())
}

func TestPriorityFilter(t *testing.T) {
	SkipInCI(t)

	filter := NewPriorityFilter(PriorityCore, PriorityUser)

	t.Run("priority in range", func(t *testing.T) {
		event := createTestEvent("test.event", "test", EventTypeSystem)
		event.(*BaseEvent).Metadata["priority"] = PriorityDefault

		assert.True(t, filter.Match(event))
	})

	t.Run("priority too low", func(t *testing.T) {
		event := createTestEvent("test.event", "test", EventTypeSystem)
		event.(*BaseEvent).Metadata["priority"] = PrioritySystem

		assert.False(t, filter.Match(event))
	})

	t.Run("priority too high", func(t *testing.T) {
		event := createTestEvent("test.event", "test", EventTypeSystem)
		event.(*BaseEvent).Metadata["priority"] = PriorityLow

		assert.False(t, filter.Match(event))
	})

	t.Run("priority as int", func(t *testing.T) {
		event := createTestEvent("test.event", "test", EventTypeSystem)
		event.(*BaseEvent).Metadata["priority"] = 45 // Between Core(20) and User(60)

		assert.True(t, filter.Match(event))
	})

	t.Run("no priority metadata", func(t *testing.T) {
		event := createTestEvent("test.event", "test", EventTypeSystem)
		assert.False(t, filter.Match(event))
	})
}

// Benchmark tests
func BenchmarkPatternFilter(b *testing.B) {
	filter := NewPatternFilter("plugin.*.error")
	event := createTestEvent("plugin.auth.error", "test", EventTypePlugin)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		filter.Match(event)
	}
}

func BenchmarkCompositeFilter(b *testing.B) {
	filter := NewCompositeFilter(
		NewPatternFilter("plugin.*"),
		NewTypeFilter(EventTypePlugin),
		NewSourceFilter("plugin1", "plugin2", "plugin3"),
	)
	event := createTestEvent("plugin.started", "plugin2", EventTypePlugin)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		filter.Match(event)
	}
}

func BenchmarkMetadataFilter(b *testing.B) {
	filter, _ := NewMetadataFilter("priority", "gt", 50)
	event := createTestEvent("test.event", "test", EventTypeSystem)
	event.(*BaseEvent).Metadata["priority"] = 75

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		filter.Match(event)
	}
}
