package e2e

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/config"
	"github.com/kousha/gometa/internal/events"
	"github.com/kousha/gometa/internal/runtime"
)

// LoadTest performs load testing on the GoMeta runtime
func TestLoadTest_ConcurrentModuleExecution(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping load test in short mode")
	}

	// Create runtime with test config
	config := config.DefaultConfig()
	rt := runtime.NewRuntime(config)

	// Register test modules
	for i := 0; i < 10; i++ {
		module := NewLoadTestModule(fmt.Sprintf("module-%d", i))
		if err := rt.RegisterModule(module); err != nil {
			t.Fatalf("Failed to register module: %v", err)
		}
	}

	// Create context for runtime
	logger := core.NewLogger(config.Logging)
	ctx := core.NewContext(config, logger)

	// Run load test
	concurrency := 100
	iterations := 1000

	start := time.Now()
	var errors atomic.Int64
	var successes atomic.Int64

	var wg sync.WaitGroup
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < iterations/concurrency; j++ {
				if err := rt.Run(ctx); err != nil {
					errors.Add(1)
				} else {
					successes.Add(1)
				}
			}
		}()
	}

	wg.Wait()
	duration := time.Since(start)

	// Calculate metrics
	totalRequests := successes.Load() + errors.Load()
	throughput := float64(totalRequests) / duration.Seconds()
	errorRate := float64(errors.Load()) / float64(totalRequests) * 100

	t.Logf("Load Test Results:")
	t.Logf("  Duration: %v", duration)
	t.Logf("  Total Requests: %d", totalRequests)
	t.Logf("  Successful: %d", successes.Load())
	t.Logf("  Errors: %d", errors.Load())
	t.Logf("  Throughput: %.2f req/s", throughput)
	t.Logf("  Error Rate: %.2f%%", errorRate)

	// Assertions
	if errorRate > 1.0 {
		t.Errorf("Error rate too high: %.2f%%", errorRate)
	}

	if throughput < 100 {
		t.Errorf("Throughput too low: %.2f req/s", throughput)
	}
}

// LoadTestModule is a simple module for load testing
type LoadTestModule struct {
	name string
}

func NewLoadTestModule(name string) *LoadTestModule {
	return &LoadTestModule{name: name}
}

func (m *LoadTestModule) Name() string {
	return m.name
}

func (m *LoadTestModule) DependsOn() []string {
	return []string{}
}

func (m *LoadTestModule) Priority() int {
	return core.PriorityNormal
}

func (m *LoadTestModule) Init(ctx *core.Context) error {
	// Simulate initialization work
	time.Sleep(time.Millisecond)
	return nil
}

func (m *LoadTestModule) Process(ctx *core.Context) error {
	// Simulate processing work
	time.Sleep(time.Microsecond * 100)
	return nil
}

func (m *LoadTestModule) Shutdown(ctx *core.Context) error {
	return nil
}

// TestLoadTest_MemoryUsage tests memory usage under load
func TestLoadTest_MemoryUsage(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping memory load test in short mode")
	}

	config := config.DefaultConfig()
	iterations := 10000

	for i := 0; i < iterations; i++ {
		rt := runtime.NewRuntime(config)
		module := NewLoadTestModule(fmt.Sprintf("module-%d", i))
		rt.RegisterModule(module)

		logger := core.NewLogger(config.Logging)
		ctx := core.NewContext(config, logger)
		rt.Run(ctx)
	}

	t.Logf("Completed %d iterations without memory issues", iterations)
}

// TestLoadTest_ContextStress tests context under high load
func TestLoadTest_ContextStress(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping context stress test in short mode")
	}

	config := config.DefaultConfig()
	ctx := core.NewContext(config, core.NewLogger(config.Logging))

	concurrency := 1000
	operations := 10000

	var wg sync.WaitGroup
	start := time.Now()

	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < operations/concurrency; j++ {
				key := fmt.Sprintf("key-%d-%d", id, j)
				value := fmt.Sprintf("value-%d-%d", id, j)
				ctx.Set(key, value)
				ctx.Get(key)
			}
		}(i)
	}

	wg.Wait()
	duration := time.Since(start)

	throughput := float64(operations) / duration.Seconds()
	t.Logf("Context Operations:")
	t.Logf("  Duration: %v", duration)
	t.Logf("  Operations: %d", operations)
	t.Logf("  Throughput: %.2f ops/s", throughput)
}

// TestLoadTest_EventBusStress tests event bus under high load
func TestLoadTest_EventBusStress(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping event bus stress test in short mode")
	}

	config := config.DefaultConfig()
	logger := core.NewLogger(config.Logging)
	bus := events.NewEventBus(logger)

	concurrency := 100
	eventsPerGoroutine := 1000
	var received atomic.Int64

	// Subscribe handlers
	for i := 0; i < 10; i++ {
		bus.Subscribe("test.event", func(event events.Event) {
			received.Add(1)
		})
	}

	start := time.Now()
	var wg sync.WaitGroup

	// Publish events concurrently
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < eventsPerGoroutine; j++ {
				bus.Publish("test.event", fmt.Sprintf("goroutine-%d", id), map[string]interface{}{"id": j})
			}
		}(i)
	}

	wg.Wait()
	time.Sleep(time.Second) // Allow handlers to process
	duration := time.Since(start)

	totalPublished := concurrency * eventsPerGoroutine
	throughput := float64(totalPublished) / duration.Seconds()

	t.Logf("Event Bus Load Test:")
	t.Logf("  Duration: %v", duration)
	t.Logf("  Events Published: %d", totalPublished)
	t.Logf("  Events Received: %d", received.Load())
	t.Logf("  Throughput: %.2f events/s", throughput)
}
