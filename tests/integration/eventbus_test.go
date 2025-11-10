//go:build integration

package integration

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/kousha/gometa/core"
)

func TestEventBus_PublishSubscribe(t *testing.T) {
	t.Parallel()

	env := NewIntegrationEnvironment(t)

	received := make(chan string, 1)

	// Subscribe
	env.Context.EventBus.Subscribe("test.basic", func(event core.Event) {
		received <- event.Data.(string)
	})

	// Publish synchronously to avoid timing issues
	env.Context.EventBus.PublishSync("test.basic", "test", "test-message")

	// Event should be received immediately after PublishSync returns
	select {
	case msg := <-received:
		if msg != "test-message" {
			t.Errorf("got %q, want %q", msg, "test-message")
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("timeout waiting for event")
	}
}

func TestEventBus_MultipleSubscribers(t *testing.T) {
	t.Parallel()

	env := NewIntegrationEnvironment(t)

	const numSubscribers = 10
	received := make([]bool, numSubscribers)
	var mu sync.Mutex

	// Multiple subscribers
	for i := 0; i < numSubscribers; i++ {
		subscriberID := i
		env.Context.EventBus.Subscribe("test.multiple", func(event core.Event) {
			mu.Lock()
			received[subscriberID] = true
			mu.Unlock()
		})
	}

	// Publish single event synchronously
	env.Context.EventBus.PublishSync("test.multiple", "test", "broadcast")

	// All handlers complete before PublishSync returns
	// Verify all subscribers received
	mu.Lock()
	defer mu.Unlock()

	for i, got := range received {
		if !got {
			t.Errorf("subscriber %d did not receive event", i)
		}
	}
}

func TestEventBus_EventOrdering(t *testing.T) {
	t.Parallel()

	env := NewIntegrationEnvironment(t)

	var receivedOrder []int
	var mu sync.Mutex

	// Single subscriber
	env.Context.EventBus.Subscribe("test.order", func(event core.Event) {
		mu.Lock()
		receivedOrder = append(receivedOrder, event.Data.(int))
		mu.Unlock()
	})

	// Publish in order using PublishSync for deterministic execution
	for i := 0; i < 10; i++ {
		env.Context.EventBus.PublishSync("test.order", "test", i)
	}

	// All events processed synchronously
	// Verify order
	mu.Lock()
	defer mu.Unlock()

	if len(receivedOrder) != 10 {
		t.Errorf("got %d events, want 10", len(receivedOrder))
	}

	for i, val := range receivedOrder {
		if val != i {
			t.Errorf("at position %d: got %d, want %d", i, val, i)
		}
	}
}

func TestEventBus_ConcurrentPublish(t *testing.T) {
	t.Parallel()

	env := NewIntegrationEnvironment(t)

	const numPublishers = 50
	const eventsPerPublisher = 100

	totalEvents := numPublishers * eventsPerPublisher
	receivedCount := 0
	var mu sync.Mutex

	// Single subscriber counting events
	env.Context.EventBus.Subscribe("test.concurrent", func(event core.Event) {
		mu.Lock()
		receivedCount++
		mu.Unlock()
	})

	// Concurrent publishers using PublishSync for reliable counting
	var wg sync.WaitGroup
	wg.Add(numPublishers)

	for i := 0; i < numPublishers; i++ {
		go func(id int) {
			defer wg.Done()

			for j := 0; j < eventsPerPublisher; j++ {
				env.Context.EventBus.PublishSync("test.concurrent", "test", fmt.Sprintf("event_%d_%d", id, j))
			}
		}(i)
	}

	// Wait for all publishers to complete
	wg.Wait()

	// All events processed synchronously, no sleep needed
	// Verify all events received
	mu.Lock()
	defer mu.Unlock()

	if receivedCount != totalEvents {
		t.Errorf("got %d events, want %d", receivedCount, totalEvents)
	}
}
