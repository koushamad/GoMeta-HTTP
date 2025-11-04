package core

import (
	"fmt"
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

// ExampleContext_Set demonstrates storing data in Context
func ExampleContext_Set() {
	cfg := DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := NewContext(cfg, logger)

	// Store data with module.key naming convention
	ctx.Set("parser.structs", []string{"User", "Post"})
	ctx.Set("parser.count", 2)

	// Retrieve data
	structs, ok := ctx.Get("parser.structs")
	if ok {
		fmt.Println("Found structs:", len(structs.([]string)))
	}

	count, _ := ctx.Get("parser.count")
	fmt.Println("Count:", count.(int))

	// Output:
	// Found structs: 2
	// Count: 2
}

// ExampleContext_transaction demonstrates atomic updates
func ExampleContext_transaction() {
	cfg := DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := NewContext(cfg, logger)

	// Begin transaction
	tx, err := ctx.BeginTransaction()
	if err != nil {
		println("Error:", err.Error())
		return
	}

	// Make multiple updates
	tx.Set("key1", "value1")
	tx.Set("key2", "value2")
	tx.Set("key3", "value3")

	// All updates applied atomically
	tx.Commit()

	// Verify
	val1, _ := ctx.Get("key1")
	val2, _ := ctx.Get("key2")
	fmt.Println(val1.(string), val2.(string))

	// Output:
	// value1 value2
}

// ExampleNewContext demonstrates creating a Context
func ExampleNewContext() {
	// Create configuration
	cfg := DefaultConfig()
	cfg.Project.Name = "MyProject"

	// Create logger
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	// Create context
	ctx := NewContext(cfg, logger)

	// Context is ready to use
	ctx.Set("app.name", cfg.Project.Name)

	name, _ := ctx.Get("app.name")
	fmt.Println("App:", name.(string))

	// Output:
	// App: MyProject
}
