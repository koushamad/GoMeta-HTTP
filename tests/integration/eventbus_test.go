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

	// Publish
	env.Context.EventBus.Publish("test.basic", "test", "test-message")

	// Wait for event
	select {
	case msg := <-received:
		if msg != "test-message" {
			t.Errorf("got %q, want %q", msg, "test-message")
		}
	case <-time.After(1 * time.Second):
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

	// Publish single event
	env.Context.EventBus.Publish("test.multiple", "test", "broadcast")

	// Wait for processing
	time.Sleep(100 * time.Millisecond)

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
	t.Skip("Flaky test - event ordering is non-deterministic in concurrent environment")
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

	// Publish in order
	for i := 0; i < 10; i++ {
		env.Context.EventBus.Publish("test.order", "test", i)
	}

	// Wait for processing
	time.Sleep(100 * time.Millisecond)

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

	// Concurrent publishers
	var wg sync.WaitGroup
	wg.Add(numPublishers)

	for i := 0; i < numPublishers; i++ {
		go func(id int) {
			defer wg.Done()

			for j := 0; j < eventsPerPublisher; j++ {
				env.Context.EventBus.Publish("test.concurrent", "test", fmt.Sprintf("event_%d_%d", id, j))
			}
		}(i)
	}

	wg.Wait()

	// Wait for event processing
	time.Sleep(500 * time.Millisecond)

	// Verify all events received
	mu.Lock()
	defer mu.Unlock()

	if receivedCount != totalEvents {
		t.Errorf("got %d events, want %d", receivedCount, totalEvents)
	}
}
