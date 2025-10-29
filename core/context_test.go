package core

import (
	"log/slog"
	"os"
	"testing"
	"time"
)

// TestNewContext verifies basic context initialization
func TestNewContext(t *testing.T) {
	config := DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	ctx := NewContext(config, logger)

	if ctx == nil {
		t.Fatal("NewContext returned nil")
	}
	if ctx.Config == nil {
		t.Error("Context.Config is nil")
	}
	if ctx.Logger == nil {
		t.Error("Context.Logger is nil")
	}
	if ctx.Data == nil {
		t.Error("Context.Data is nil")
	}
}

// TestContextSetGet verifies Set and Get methods
func TestContextSetGet(t *testing.T) {
	config := DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := NewContext(config, logger)

	// Test Set and Get
	ctx.Set("test_key", "test_value")
	value, ok := ctx.Get("test_key")

	if !ok {
		t.Error("key not found after Set")
	}
	if value != "test_value" {
		t.Errorf("expected 'test_value', got '%v'", value)
	}
}

// TestContextMustGet verifies MustGet method
func TestContextMustGet(t *testing.T) {
	config := DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := NewContext(config, logger)

	ctx.Set("test_key", 42)
	value := ctx.MustGet("test_key")

	if value != 42 {
		t.Errorf("expected 42, got %v", value)
	}
}

// TestContextMustGetPanic verifies MustGet panics on missing key
func TestContextMustGetPanic(t *testing.T) {
	config := DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := NewContext(config, logger)

	defer func() {
		if r := recover(); r == nil {
			t.Error("MustGet did not panic on missing key")
		}
	}()

	ctx.MustGet("nonexistent_key")
}

// TestContextEventBus verifies EventBus initialization
func TestContextEventBus(t *testing.T) {
	config := DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := NewContext(config, logger)

	if ctx.EventBus == nil {
		t.Fatal("Context.EventBus should not be nil")
	}

	// Verify EventBus is functional
	done := make(chan bool, 1)
	ctx.EventBus.Subscribe("test.event", func(e Event) {
		done <- true
	})

	ctx.EventBus.Publish("test.event", "context-test", nil)

	// Wait for event with timeout
	select {
	case <-done:
		// Success
	case <-time.After(100 * time.Millisecond):
		t.Error("EventBus not functional in Context - timeout waiting for event")
	}
}

// TestContextConcurrentAccess verifies thread-safe operations
func TestContextConcurrentAccess(t *testing.T) {
	config := DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := NewContext(config, logger)

	done := make(chan bool)

	// Writer goroutine
	go func() {
		for i := 0; i < 100; i++ {
			ctx.Set("counter", i)
		}
		done <- true
	}()

	// Reader goroutine
	go func() {
		for i := 0; i < 100; i++ {
			_, _ = ctx.Get("counter")
		}
		done <- true
	}()

	<-done
	<-done
}
