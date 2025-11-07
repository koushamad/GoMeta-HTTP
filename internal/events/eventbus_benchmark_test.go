package events

import (
	"io"
	"log/slog"
	"testing"
)

// BenchmarkEventBusSubscribe measures subscription latency
func BenchmarkEventBusSubscribe(b *testing.B) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	eb := NewEventBus(logger)

	handler := func(e Event) {}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		eb.Subscribe("bench.event", handler)
	}
}

// BenchmarkEventBusPublish measures publish latency (not including handler execution)
func BenchmarkEventBusPublish(b *testing.B) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	eb := NewEventBus(logger)

	// No subscribers - pure publish overhead
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		eb.Publish("bench.event", "bench", nil)
	}
}

// BenchmarkEventBusPublishWithHandlers measures throughput with multiple handlers
func BenchmarkEventBusPublishWithHandlers(b *testing.B) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	eb := NewEventBus(logger)

	// Add 10 handlers
	for i := 0; i < 10; i++ {
		eb.Subscribe("bench.event", func(e Event) {
			// Minimal work
			_ = e.Data
		})
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		eb.Publish("bench.event", "bench", i)
	}
}

// BenchmarkEventBusConcurrentPublish measures concurrent publish throughput
func BenchmarkEventBusConcurrentPublish(b *testing.B) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	eb := NewEventBus(logger)

	eb.Subscribe("bench.event", func(e Event) {
		// Minimal work
		_ = e.Data
	})

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			eb.Publish("bench.event", "bench", nil)
		}
	})
}

// BenchmarkEventBusPublishWithMultipleSubscribers measures scalability
func BenchmarkEventBusPublishWithMultipleSubscribers(b *testing.B) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	eb := NewEventBus(logger)

	// Test with varying numbers of subscribers
	subscribers := []int{1, 10, 50, 100}

	for _, count := range subscribers {
		b.Run(string(rune('0'+count/10))+"_subscribers", func(b *testing.B) {
			// Reset EventBus
			eb.Clear()

			// Add subscribers
			for i := 0; i < count; i++ {
				eb.Subscribe("bench.event", func(e Event) {
					_ = e.Data
				})
			}

			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				eb.Publish("bench.event", "bench", nil)
			}
		})
	}
}

// BenchmarkEventBusSubscribeWithContention measures subscription under lock contention
func BenchmarkEventBusSubscribeWithContention(b *testing.B) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	eb := NewEventBus(logger)

	handler := func(e Event) {}

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			eb.Subscribe("bench.event", handler)
		}
	})
}

// BenchmarkEventBusMetricsAccess measures metrics retrieval performance
func BenchmarkEventBusMetricsAccess(b *testing.B) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	eb := NewEventBus(logger)

	// Publish some events to populate metrics
	eb.Subscribe("test", func(e Event) {})
	eb.Publish("test", "bench", nil)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _, _, _ = eb.GetMetrics()
	}
}
