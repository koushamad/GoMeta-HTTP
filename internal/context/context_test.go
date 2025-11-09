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
