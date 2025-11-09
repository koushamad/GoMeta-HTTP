package core

import (
	"strings"
	"testing"
)

// TestNewBaseModule tests the constructor
func TestNewBaseModule(t *testing.T) {
	tests := []struct {
		name        string
		moduleName  string
		expectPanic bool
	}{
		{
			name:       "valid module name",
			moduleName: "testmodule",
		},
		{
			name:       "empty module name",
			moduleName: "",
		},
		{
			name:       "module name with spaces",
			moduleName: "test module",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			base := NewBaseModule(tt.moduleName)

			if base == nil {
				t.Fatal("expected non-nil BaseModule")
			}

			if base.Name() != tt.moduleName {
				t.Errorf("Name() = %q, want %q", base.Name(), tt.moduleName)
			}

			// Default values
			if len(base.DependsOn()) != 0 {
				t.Errorf("DependsOn() = %v, want empty slice", base.DependsOn())
			}

			if base.Priority() != PriorityNormal {
				t.Errorf("Priority() = %d, want %d", base.Priority(), PriorityNormal)
			}
		})
	}
}

// TestBaseModuleName tests the Name method
func TestBaseModuleName(t *testing.T) {
	tests := []struct {
		name       string
		moduleName string
	}{
		{"simple name", "parser"},
		{"complex name", "template-generator"},
		{"with underscore", "my_module"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			base := NewBaseModule(tt.moduleName)
			if got := base.Name(); got != tt.moduleName {
				t.Errorf("Name() = %q, want %q", got, tt.moduleName)
			}
		})
	}
}

// TestBaseModuleWithDependencies tests the WithDependencies fluent method
func TestBaseModuleWithDependencies(t *testing.T) {
	tests := []struct {
		name string
		deps []string
		want []string
	}{
		{
			name: "single dependency",
			deps: []string{"parser"},
			want: []string{"parser"},
		},
		{
			name: "multiple dependencies",
			deps: []string{"parser", "generator"},
			want: []string{"parser", "generator"},
		},
		{
			name: "no dependencies",
			deps: []string{},
			want: []string{},
		},
		{
			name: "nil dependencies",
			deps: nil,
			want: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			base := NewBaseModule("test").WithDependencies(tt.deps...)

			got := base.DependsOn()
			if len(got) != len(tt.want) {
				t.Fatalf("DependsOn() length = %d, want %d", len(got), len(tt.want))
			}

			for i, dep := range got {
				if dep != tt.want[i] {
					t.Errorf("DependsOn()[%d] = %q, want %q", i, dep, tt.want[i])
				}
			}
		})
	}
}

// TestBaseModuleWithPriority tests the WithPriority fluent method
func TestBaseModuleWithPriority(t *testing.T) {
	tests := []struct {
		name     string
		priority int
	}{
		{"critical priority", PriorityCritical},
		{"high priority", PriorityHigh},
		{"normal priority", PriorityNormal},
		{"low priority", PriorityLow},
		{"custom priority", 99},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			base := NewBaseModule("test").WithPriority(tt.priority)

			if got := base.Priority(); got != tt.priority {
				t.Errorf("Priority() = %d, want %d", got, tt.priority)
			}
		})
	}
}

// TestBaseModuleFluentAPI tests method chaining
func TestBaseModuleFluentAPI(t *testing.T) {
	base := NewBaseModule("testmodule").
		WithDependencies("parser", "generator").
		WithPriority(PriorityHigh)

	if base.Name() != "testmodule" {
		t.Errorf("Name() = %q, want %q", base.Name(), "testmodule")
	}

	deps := base.DependsOn()
	if len(deps) != 2 || deps[0] != "parser" || deps[1] != "generator" {
		t.Errorf("DependsOn() = %v, want [parser generator]", deps)
	}

	if base.Priority() != PriorityHigh {
		t.Errorf("Priority() = %d, want %d", base.Priority(), PriorityHigh)
	}
}

// TestBaseModuleInit tests the Init method
func TestBaseModuleInit(t *testing.T) {
	cfg := DefaultConfig()
	logger := NewLogger(cfg.Logging)
	ctx := NewContext(cfg, logger)

	base := NewBaseModule("test")

	err := base.Init(ctx)
	if err != nil {
		t.Errorf("Init() error = %v, want nil", err)
	}
}

// TestBaseModuleProcess tests the Process method (should panic)
func TestBaseModuleProcess(t *testing.T) {
	cfg := DefaultConfig()
	logger := NewLogger(cfg.Logging)
	ctx := NewContext(cfg, logger)

	base := NewBaseModule("test")

	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("Process() should panic, but didn't")
		}

		// Check panic message contains helpful info
		msg := r.(string)
		if !strings.Contains(msg, "Process") || !strings.Contains(msg, "must be implemented") {
			t.Errorf("panic message = %q, want message about implementing Process", msg)
		}
	}()

	// This should panic
	_ = base.Process(ctx)
}

// TestBaseModuleShutdown tests the Shutdown method
func TestBaseModuleShutdown(t *testing.T) {
	cfg := DefaultConfig()
	logger := NewLogger(cfg.Logging)
	ctx := NewContext(cfg, logger)

	base := NewBaseModule("test")

	err := base.Shutdown(ctx)
	if err != nil {
		t.Errorf("Shutdown() error = %v, want nil", err)
	}
}

// TestBaseModuleImplementsInterface tests that BaseModule implements Module
func TestBaseModuleImplementsInterface(t *testing.T) {
	var _ Module = (*BaseModule)(nil)
}

// TestBaseModuleImmutability tests that the module is immutable after creation
func TestBaseModuleImmutability(t *testing.T) {
	base := NewBaseModule("test").
		WithDependencies("dep1").
		WithPriority(PriorityHigh)

	// Get original values
	origName := base.Name()
	origDeps := base.DependsOn()
	origPriority := base.Priority()

	// Modify returned slice (should not affect internal state)
	deps := base.DependsOn()
	if len(deps) > 0 {
		deps[0] = "modified"
	}

	// Verify original values unchanged
	if base.Name() != origName {
		t.Error("Name changed after construction")
	}

	newDeps := base.DependsOn()
	if len(newDeps) != len(origDeps) || (len(newDeps) > 0 && newDeps[0] != origDeps[0]) {
		t.Error("Dependencies changed after slice modification")
	}

	if base.Priority() != origPriority {
		t.Error("Priority changed after construction")
	}
}

// TestBaseModuleWithDependenciesChaining tests multiple calls to WithDependencies
func TestBaseModuleWithDependenciesChaining(t *testing.T) {
	// Last call should win
	base := NewBaseModule("test").
		WithDependencies("dep1").
		WithDependencies("dep2", "dep3")

	deps := base.DependsOn()
	if len(deps) != 2 || deps[0] != "dep2" || deps[1] != "dep3" {
		t.Errorf("DependsOn() = %v, want [dep2 dep3]", deps)
	}
}

// TestBaseModuleWithPriorityChaining tests multiple calls to WithPriority
func TestBaseModuleWithPriorityChaining(t *testing.T) {
	// Last call should win
	base := NewBaseModule("test").
		WithPriority(PriorityCritical).
		WithPriority(PriorityLow)

	if base.Priority() != PriorityLow {
		t.Errorf("Priority() = %d, want %d", base.Priority(), PriorityLow)
	}
}

// TestBaseModuleUsageExample demonstrates embedding pattern
func TestBaseModuleUsageExample(t *testing.T) {
	// Example module that embeds BaseModule
	type ExampleModule struct {
		*BaseModule
		processCount int
	}

	newExample := func() *ExampleModule {
		return &ExampleModule{
			BaseModule: NewBaseModule("example").
				WithDependencies("parser").
				WithPriority(PriorityHigh),
			processCount: 0,
		}
	}

	// Override Process method
	processFunc := func(m *ExampleModule, ctx *Context) error {
		m.processCount++
		ctx.Logger.Info("Example module processing", "count", m.processCount)
		return nil
	}

	// Create module
	example := newExample()

	// Verify inherited methods work
	if example.Name() != "example" {
		t.Errorf("Name() = %q, want %q", example.Name(), "example")
	}

	deps := example.DependsOn()
	if len(deps) != 1 || deps[0] != "parser" {
		t.Errorf("DependsOn() = %v, want [parser]", deps)
	}

	if example.Priority() != PriorityHigh {
		t.Errorf("Priority() = %d, want %d", example.Priority(), PriorityHigh)
	}

	// Test Init and Shutdown (inherited no-op implementations)
	cfg := DefaultConfig()
	logger := NewLogger(cfg.Logging)
	ctx := NewContext(cfg, logger)

	if err := example.Init(ctx); err != nil {
		t.Errorf("Init() error = %v, want nil", err)
	}

	// Test overridden Process
	if err := processFunc(example, ctx); err != nil {
		t.Errorf("Process() error = %v, want nil", err)
	}

	if example.processCount != 1 {
		t.Errorf("processCount = %d, want 1", example.processCount)
	}

	if err := example.Shutdown(ctx); err != nil {
		t.Errorf("Shutdown() error = %v, want nil", err)
	}
}

// BenchmarkBaseModuleCreation benchmarks module creation
func BenchmarkBaseModuleCreation(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = NewBaseModule("test").
			WithDependencies("dep1", "dep2").
			WithPriority(PriorityHigh)
	}
}

// BenchmarkBaseModuleMethodCalls benchmarks method calls
func BenchmarkBaseModuleMethodCalls(b *testing.B) {
	base := NewBaseModule("test").
		WithDependencies("dep1", "dep2").
		WithPriority(PriorityHigh)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = base.Name()
		_ = base.DependsOn()
		_ = base.Priority()
	}
}
