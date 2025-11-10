package context_test

import (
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
