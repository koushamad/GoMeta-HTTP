package context_test

import (
	stdcontext "context"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/context"
	"github.com/kousha/gometa/internal/events"
)

// TestNewContext verifies basic context initialization
func TestNewContext(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	ctx := context.NewContext(cfg, logger)

	if ctx == nil {
		t.Fatal("NewContext returned nil")
	}
	if ctx.Config == nil {
		t.Error("Context.Config is nil")
	}
	if ctx.Logger == nil {
		t.Error("Context.Logger is nil")
	}
	if ctx.EventBus == nil {
		t.Error("Context.EventBus is nil")
	}
	if ctx.Data == nil {
		t.Error("Context.Data is nil")
	}
}

// TestNewContextNilConfig verifies panic when config is nil
func TestNewContextNilConfig(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic with nil config")
		}
	}()

	context.NewContext(nil, logger)
}

// TestNewContextNilLogger verifies panic when logger is nil
func TestNewContextNilLogger(t *testing.T) {
	cfg := core.DefaultConfig()

	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic with nil logger")
		}
	}()

	context.NewContext(cfg, nil)
}

// TestContextConfigIntegration verifies Config integration
func TestContextConfigIntegration(t *testing.T) {
	cfg := core.DefaultConfig()
	cfg.Project.Name = "TestProject"
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	ctx := context.NewContext(cfg, logger)

	// Verify Config is set correctly
	if ctx.Config == nil {
		t.Fatal("Context.Config is nil")
	}

	if ctx.Config.Project.Name != "TestProject" {
		t.Errorf("Expected 'TestProject', got '%s'", ctx.Config.Project.Name)
	}
}

// TestContextLoggerIntegration verifies Logger integration
func TestContextLoggerIntegration(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	ctx := context.NewContext(cfg, logger)

	// Verify logger works (should not panic)
	ctx.Logger.Info("test message")
}

// TestContextEventBusIntegration verifies EventBus integration
func TestContextEventBusIntegration(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	ctx := context.NewContext(cfg, logger)

	done := make(chan bool, 1)
	ctx.EventBus.Subscribe("test.event", func(e events.Event) {
		done <- true
	})

	ctx.EventBus.Publish("test.event", "test", nil)

	select {
	case <-done:
		// Success
	case <-time.After(100 * time.Millisecond):
		t.Error("EventBus not functional - timeout")
	}
}

// TestContextConcurrentCreation verifies concurrent context creation
func TestContextConcurrentCreation(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	done := make(chan bool)

	for i := 0; i < 10; i++ {
		go func() {
			ctx := context.NewContext(cfg, logger)
			if ctx == nil {
				t.Error("NewContext returned nil in goroutine")
			}
			done <- true
		}()
	}

	for i := 0; i < 10; i++ {
		<-done
	}
}

// TestContextFieldAccess verifies all exported fields are accessible
func TestContextFieldAccess(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	ctx := context.NewContext(cfg, logger)

	// Verify all exported fields accessible
	_ = ctx.Config
	_ = ctx.Logger
	_ = ctx.EventBus
	_ = ctx.Data
}

// TestCorrelationIDGeneration verifies correlation IDs are generated
func TestCorrelationIDGeneration(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	ctx := context.NewContext(cfg, logger)

	correlationID := ctx.GetCorrelationID()

	if correlationID == "" {
		t.Error("Expected non-empty correlation ID")
	}

	// Verify format (should be like: "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx")
	if len(correlationID) != 36 {
		t.Errorf("Expected correlation ID length 36, got %d", len(correlationID))
	}

	// Verify contains hyphens at correct positions
	if correlationID[8] != '-' || correlationID[13] != '-' ||
		correlationID[18] != '-' || correlationID[23] != '-' {
		t.Errorf("Correlation ID format incorrect: %s", correlationID)
	}
}

// TestCorrelationIDUniqueness verifies each context gets a unique correlation ID
func TestCorrelationIDUniqueness(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	ids := make(map[string]bool)

	// Create 100 contexts and verify unique correlation IDs
	for i := 0; i < 100; i++ {
		ctx := context.NewContext(cfg, logger)
		id := ctx.GetCorrelationID()

		if ids[id] {
			t.Errorf("Duplicate correlation ID: %s", id)
		}
		ids[id] = true
	}

	if len(ids) != 100 {
		t.Errorf("Expected 100 unique IDs, got %d", len(ids))
	}
}

// TestSetCorrelationID verifies setting custom correlation ID
func TestSetCorrelationID(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	ctx := context.NewContext(cfg, logger)

	customID := "custom-correlation-id-12345"
	ctx.SetCorrelationID(customID)

	id := ctx.GetCorrelationID()
	if id != customID {
		t.Errorf("Expected correlation ID '%s', got '%s'", customID, id)
	}
}

// TestSetCorrelationIDEmpty verifies empty string is ignored
func TestSetCorrelationIDEmpty(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	ctx := context.NewContext(cfg, logger)

	originalID := ctx.GetCorrelationID()

	// Try to set empty string
	ctx.SetCorrelationID("")

	// ID should remain unchanged
	currentID := ctx.GetCorrelationID()
	if currentID != originalID {
		t.Errorf("Expected ID to remain '%s', got '%s'", originalID, currentID)
	}
}

// TestCorrelationIDConcurrentAccess verifies thread safety
func TestCorrelationIDConcurrentAccess(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	ctx := context.NewContext(cfg, logger)

	done := make(chan bool)

	// Multiple readers
	for i := 0; i < 10; i++ {
		go func() {
			for j := 0; j < 100; j++ {
				_ = ctx.GetCorrelationID()
			}
			done <- true
		}()
	}

	// Multiple writers
	for i := 0; i < 10; i++ {
		go func(n int) {
			for j := 0; j < 100; j++ {
				ctx.SetCorrelationID("test-id-" + string(rune(n)) + "-" + string(rune(j)))
			}
			done <- true
		}(i)
	}

	// Wait for all goroutines
	for i := 0; i < 20; i++ {
		<-done
	}

	// Should still have a valid correlation ID
	id := ctx.GetCorrelationID()
	if id == "" {
		t.Error("Expected non-empty correlation ID after concurrent access")
	}
}

// TestCorrelationIDInLogger verifies correlation ID is included in logger
func TestCorrelationIDInLogger(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	ctx := context.NewContext(cfg, logger)

	// Logger should be configured with correlation ID
	// This is implicit - we just verify it doesn't panic
	ctx.Logger.Info("test message")
}

// TestSetCorrelationIDUpdatesLogger verifies logger is updated when correlation ID changes
func TestSetCorrelationIDUpdatesLogger(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	ctx := context.NewContext(cfg, logger)

	// Set custom correlation ID
	customID := "custom-test-id-99999"
	ctx.SetCorrelationID(customID)

	// Logger should be updated with new correlation ID
	// This is implicit - we just verify it doesn't panic and ID is updated
	ctx.Logger.Info("test message with custom correlation ID")

	id := ctx.GetCorrelationID()
	if id != customID {
		t.Errorf("Expected correlation ID '%s', got '%s'", customID, id)
	}
}

// ================================================================================
// Standard Library Context Integration Tests
// ================================================================================

// TestUpdateContextAndGetStdContext verifies context injection and extraction.
func TestUpdateContextAndGetStdContext(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.NewContext(cfg, logger)

	// Initially should have background context
	stdCtx := ctx.GetStdContext()
	if stdCtx == nil {
		t.Fatal("GetStdContext returned nil")
	}

	// Create a new stdlib context with a value
	type contextKey string
	newStdCtx := stdcontext.WithValue(stdcontext.Background(), contextKey("test-key"), "test-value")

	// Update the embedded context
	ctx.UpdateContext(newStdCtx)

	// Verify the context was updated
	retrievedCtx := ctx.GetStdContext()
	if retrievedCtx == nil {
		t.Fatal("GetStdContext returned nil after update")
	}

	// Verify we can retrieve the value
	val := retrievedCtx.Value(contextKey("test-key"))
	if val != "test-value" {
		t.Errorf("Expected 'test-value', got '%v'", val)
	}
}

// TestContextImplementsStdContext verifies Context implements context.Context.
func TestContextImplementsStdContext(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.NewContext(cfg, logger)

	// Verify Context implements context.Context interface
	var _ stdcontext.Context = ctx

	// Verify stdlib context methods work
	deadline, ok := ctx.Deadline()
	if ok {
		t.Error("Background context should not have a deadline")
	}
	if !deadline.IsZero() {
		t.Error("Expected zero deadline for background context")
	}

	done := ctx.Done()
	if done != nil {
		t.Error("Background context should have nil Done channel")
	}

	err := ctx.Err()
	if err != nil {
		t.Errorf("Background context should have nil Err, got %v", err)
	}
}

// TestWithCancel verifies cancellation functionality.
func TestWithCancel(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.NewContext(cfg, logger)

	// Add data before creating derived context
	ctx.Set("original-key", "original-value")

	// Create cancellable context
	cancelCtx, cancel := ctx.WithCancel()
	defer cancel()

	// Verify it's a different context
	if cancelCtx == ctx {
		t.Error("WithCancel should return a new context")
	}

	// Verify Done channel exists
	done := cancelCtx.Done()
	if done == nil {
		t.Fatal("Cancellable context should have a Done channel")
	}

	// Verify Data map was cloned
	val, ok := cancelCtx.Get("original-key")
	if !ok || val != "original-value" {
		t.Error("Cancelled context should have cloned Data map")
	}

	// Cancel the context
	cancel()

	// Verify cancellation
	select {
	case <-done:
		// Expected - context was cancelled
	case <-time.After(100 * time.Millisecond):
		t.Error("Context not cancelled within timeout")
	}

	// Verify error is set
	if cancelCtx.Err() != stdcontext.Canceled {
		t.Errorf("Expected Canceled error, got %v", cancelCtx.Err())
	}
}

// TestWithTimeout verifies timeout functionality.
func TestWithTimeout(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.NewContext(cfg, logger)

	// Create context with short timeout
	timeoutCtx, cancel := ctx.WithTimeout(50 * time.Millisecond)
	defer cancel()

	// Verify Done channel exists
	done := timeoutCtx.Done()
	if done == nil {
		t.Fatal("Timeout context should have a Done channel")
	}

	// Verify deadline is set
	deadline, ok := timeoutCtx.Deadline()
	if !ok {
		t.Fatal("Timeout context should have a deadline")
	}
	if deadline.Before(time.Now()) {
		t.Error("Deadline should be in the future")
	}

	// Wait for timeout
	select {
	case <-done:
		// Expected - context timed out
	case <-time.After(200 * time.Millisecond):
		t.Error("Context did not timeout within expected time")
	}

	// Verify error is DeadlineExceeded
	if timeoutCtx.Err() != stdcontext.DeadlineExceeded {
		t.Errorf("Expected DeadlineExceeded error, got %v", timeoutCtx.Err())
	}
}

// TestWithDeadline verifies deadline functionality.
func TestWithDeadline(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.NewContext(cfg, logger)

	// Create context with deadline
	deadline := time.Now().Add(50 * time.Millisecond)
	deadlineCtx, cancel := ctx.WithDeadline(deadline)
	defer cancel()

	// Verify deadline is set correctly
	retrievedDeadline, ok := deadlineCtx.Deadline()
	if !ok {
		t.Fatal("Deadline context should have a deadline")
	}
	if !retrievedDeadline.Equal(deadline) {
		t.Errorf("Expected deadline %v, got %v", deadline, retrievedDeadline)
	}

	// Wait for deadline
	done := deadlineCtx.Done()
	select {
	case <-done:
		// Expected - context deadline reached
	case <-time.After(200 * time.Millisecond):
		t.Error("Context did not reach deadline within expected time")
	}

	// Verify error is DeadlineExceeded
	if deadlineCtx.Err() != stdcontext.DeadlineExceeded {
		t.Errorf("Expected DeadlineExceeded error, got %v", deadlineCtx.Err())
	}
}

// TestContextClone verifies cloning preserves data but creates new context.
func TestContextClone(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.NewContext(cfg, logger)

	// Add data to original
	ctx.Set("shared-key", "shared-value")

	// Create derived context
	derivedCtx, cancel := ctx.WithCancel()
	defer cancel()

	// Verify data was cloned
	val, ok := derivedCtx.Get("shared-key")
	if !ok || val != "shared-value" {
		t.Error("Derived context should have cloned data")
	}

	// Verify they have independent Data maps
	derivedCtx.Set("derived-key", "derived-value")
	if ctx.Has("derived-key") {
		t.Error("Original context should not have derived context's data")
	}

	// Verify shared fields
	if derivedCtx.Config != ctx.Config {
		t.Error("Config should be shared")
	}
	if derivedCtx.Logger != ctx.Logger {
		t.Error("Logger should be shared")
	}
	if derivedCtx.EventBus != ctx.EventBus {
		t.Error("EventBus should be shared")
	}
}

// TestConcurrentContextOperations verifies thread safety of new methods.
func TestConcurrentContextOperations(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.NewContext(cfg, logger)

	done := make(chan bool)
	iterations := 100

	// Concurrent UpdateContext and GetStdContext
	go func() {
		for i := 0; i < iterations; i++ {
			type contextKey string
			newCtx := stdcontext.WithValue(stdcontext.Background(), contextKey("key"), i)
			ctx.UpdateContext(newCtx)
		}
		done <- true
	}()

	go func() {
		for i := 0; i < iterations; i++ {
			_ = ctx.GetStdContext()
		}
		done <- true
	}()

	// Wait for both goroutines
	<-done
	<-done

	// If we reach here without panic, thread safety is verified
}

// TestContextValuePropagation verifies value propagation through stdlib context.
func TestContextValuePropagation(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.NewContext(cfg, logger)

	// Add value to stdlib context
	type contextKey string
	stdCtx := stdcontext.WithValue(stdcontext.Background(), contextKey("trace-id"), "abc123")
	ctx.UpdateContext(stdCtx)

	// Verify value is accessible through Context
	val := ctx.Value(contextKey("trace-id"))
	if val != "abc123" {
		t.Errorf("Expected 'abc123', got '%v'", val)
	}

	// Create derived context and verify value propagates
	derivedCtx, cancel := ctx.WithCancel()
	defer cancel()

	derivedVal := derivedCtx.Value(contextKey("trace-id"))
	if derivedVal != "abc123" {
		t.Errorf("Value should propagate to derived context, got '%v'", derivedVal)
	}
}
