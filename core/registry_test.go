package core

import (
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// DEV-2025-10-29-001: Mock Module Implementations

// mockModule implements the Module interface for testing
type mockModule struct {
	mu           sync.Mutex
	name         string
	dependencies []string // Configurable dependencies for testing
	initCount    int
	procCount    int
	shutCount    int
	initErr      error
	procErr      error
	shutErr      error
}

// newMockModule creates a new mock module with the given name
func newMockModule(name string) *mockModule {
	return &mockModule{
		name:         name,
		dependencies: []string{}, // No dependencies by default
	}
}

// newMockModuleWithErrors creates a mock module that returns specific errors
func newMockModuleWithErrors(name string, initErr, procErr, shutErr error) *mockModule {
	return &mockModule{
		name:         name,
		dependencies: []string{},
		initErr:      initErr,
		procErr:      procErr,
		shutErr:      shutErr,
	}
}

func (m *mockModule) Name() string {
	return m.name
}

func (m *mockModule) DependsOn() []string {
	return m.dependencies // Return configured dependencies
}

func (m *mockModule) Priority() int {
	// Default to PriorityHigh for mock modules
	return PriorityHigh
}

func (m *mockModule) Init(ctx *Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.initCount++
	return m.initErr
}

func (m *mockModule) Process(ctx *Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.procCount++
	return m.procErr
}

func (m *mockModule) Shutdown(ctx *Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.shutCount++
	return m.shutErr
}

// GetInitCount returns the number of times Init was called
func (m *mockModule) GetInitCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.initCount
}

// GetProcessCount returns the number of times Process was called
func (m *mockModule) GetProcessCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.procCount
}

// GetShutdownCount returns the number of times Shutdown was called
func (m *mockModule) GetShutdownCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.shutCount
}

// Specialized mock modules with logical dependencies

// mockParser simulates a parser module (no dependencies)
type mockParser struct {
	*mockModule
}

func newMockParser() *mockParser {
	return &mockParser{mockModule: newMockModule("parser")}
}

func (m *mockParser) DependsOn() []string {
	return []string{} // Parser has no dependencies
}

// mockGenerator simulates a generator module (depends on parser)
type mockGenerator struct {
	*mockModule
}

func newMockGenerator() *mockGenerator {
	return &mockGenerator{mockModule: newMockModule("generator")}
}

func (m *mockGenerator) DependsOn() []string {
	return []string{"parser"} // Generator depends on parser
}

// mockBuilder simulates a builder module (depends on generator)
type mockBuilder struct {
	*mockModule
}

func newMockBuilder() *mockBuilder {
	return &mockBuilder{mockModule: newMockModule("builder")}
}

func (m *mockBuilder) DependsOn() []string {
	return []string{"generator"} // Builder depends on generator
}

// Helper functions (DEV-2025-10-29-006)

// createRegistryWithModules creates a registry with N modules for testing
func createRegistryWithModules(count int) (*Registry, []*mockModule) {
	registry := NewRegistry()
	modules := make([]*mockModule, count)

	for i := 0; i < count; i++ {
		name := fmt.Sprintf("module%d", i)
		module := newMockModule(name)
		modules[i] = module
		registry.Register(module)
	}

	return registry, modules
}

// verifyModuleOrder checks if modules are returned in the expected order
func verifyModuleOrder(t *testing.T, modules []Module, expectedNames []string) {
	if len(modules) != len(expectedNames) {
		t.Errorf("Expected %d modules, got %d", len(expectedNames), len(modules))
		return
	}

	for i, module := range modules {
		if module.Name() != expectedNames[i] {
			t.Errorf("Module at position %d: expected %s, got %s", i, expectedNames[i], module.Name())
		}
	}
}

// generateUniqueModuleName generates a unique module name for concurrent tests
func generateUniqueModuleName(prefix string, id int) string {
	return fmt.Sprintf("%s_%d_%d", prefix, id, time.Now().UnixNano())
}

// DEV-2025-10-29-002: Basic Operation Tests

// TestRegistryRegister tests successful module registration
func TestRegistryRegister(t *testing.T) {
	registry := NewRegistry()
	module := newMockModule("test-module")

	err := registry.Register(module)
	if err != nil {
		t.Fatalf("Register failed: %v", err)
	}

	// Verify module is registered
	retrieved, ok := registry.Get("test-module")
	if !ok {
		t.Error("Module not found after registration")
	}
	if retrieved.Name() != "test-module" {
		t.Errorf("Expected module name 'test-module', got '%s'", retrieved.Name())
	}
}

// TestRegistryGet tests retrieval of registered modules
func TestRegistryGet(t *testing.T) {
	registry := NewRegistry()
	parser := newMockParser()
	generator := newMockGenerator()
	builder := newMockBuilder()

	registry.Register(parser)
	registry.Register(generator)
	registry.Register(builder)

	tests := []struct {
		name     string
		expected Module
	}{
		{"parser", parser},
		{"generator", generator},
		{"builder", builder},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			module, ok := registry.Get(tt.name)
			if !ok {
				t.Errorf("Get(%s) returned not found", tt.name)
			}
			if module != tt.expected {
				t.Errorf("Get(%s) returned wrong module", tt.name)
			}
		})
	}
}

// TestRegistryGetMissing tests retrieval of non-existent modules
func TestRegistryGetMissing(t *testing.T) {
	registry := NewRegistry()
	registry.Register(newMockModule("exists"))

	module, ok := registry.Get("does-not-exist")
	if ok {
		t.Error("Get should return false for non-existent module")
	}
	if module != nil {
		t.Error("Get should return nil module for non-existent module")
	}
}

// TestRegistryGetBeforeRegister tests that Get before Register returns (nil, false)
func TestRegistryGetBeforeRegister(t *testing.T) {
	registry := NewRegistry()

	module, ok := registry.Get("nonexistent")
	if ok {
		t.Error("Get should return false before any registration")
	}
	if module != nil {
		t.Error("Get should return nil module before any registration")
	}
}

// TestRegistryAll tests retrieval of all modules in registration order
func TestRegistryAll(t *testing.T) {
	registry := NewRegistry()

	modules := []Module{
		newMockModule("first"),
		newMockModule("second"),
		newMockModule("third"),
		newMockModule("fourth"),
		newMockModule("fifth"),
	}

	for _, m := range modules {
		err := registry.Register(m)
		if err != nil {
			t.Fatalf("Register failed: %v", err)
		}
	}

	all := registry.All()
	verifyModuleOrder(t, all, []string{"first", "second", "third", "fourth", "fifth"})
}

// TestRegistryEmpty tests empty registry edge cases
func TestRegistryEmpty(t *testing.T) {
	registry := NewRegistry()

	// All() should return empty slice, not nil
	all := registry.All()
	if all == nil {
		t.Error("All() should return empty slice, not nil")
	}
	if len(all) != 0 {
		t.Errorf("All() should return empty slice, got length %d", len(all))
	}

	// Get on empty registry
	module, ok := registry.Get("anything")
	if ok {
		t.Error("Get on empty registry should return false")
	}
	if module != nil {
		t.Error("Get on empty registry should return nil module")
	}
}

// DEV-2025-10-29-003: Duplicate Registration Tests

// TestRegistryDuplicateSequential tests duplicate registration in sequence
func TestRegistryDuplicateSequential(t *testing.T) {
	registry := NewRegistry()
	module1 := newMockModule("duplicate")
	module2 := newMockModule("duplicate")

	err := registry.Register(module1)
	if err != nil {
		t.Fatalf("First Register failed: %v", err)
	}

	err = registry.Register(module2)
	if err == nil {
		t.Error("Second Register with same name should return error")
	}

	// Verify error message contains module name
	expectedMsg := "module already registered: duplicate"
	if err.Error() != expectedMsg {
		t.Errorf("Expected error message '%s', got '%s'", expectedMsg, err.Error())
	}

	// Verify only first module is registered
	retrieved, ok := registry.Get("duplicate")
	if !ok {
		t.Error("Module should be registered")
	}
	if retrieved != module1 {
		t.Error("First registered module should be retrievable")
	}
}

// TestRegistryDuplicateConcurrent tests concurrent duplicate registration attempts
func TestRegistryDuplicateConcurrent(t *testing.T) {
	registry := NewRegistry()
	numGoroutines := 100
	moduleName := "concurrent-duplicate"

	var wg sync.WaitGroup
	var successCount int32
	var errorCount int32

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			module := newMockModule(moduleName)
			err := registry.Register(module)
			if err == nil {
				atomic.AddInt32(&successCount, 1)
			} else {
				atomic.AddInt32(&errorCount, 1)
			}
		}(i)
	}

	wg.Wait()

	// Exactly one registration should succeed
	if successCount != 1 {
		t.Errorf("Expected exactly 1 successful registration, got %d", successCount)
	}

	// All others should fail
	if errorCount != int32(numGoroutines-1) {
		t.Errorf("Expected %d failed registrations, got %d", numGoroutines-1, errorCount)
	}

	// Verify module is registered
	module, ok := registry.Get(moduleName)
	if !ok {
		t.Error("Module should be registered after concurrent attempts")
	}
	if module == nil {
		t.Error("Retrieved module should not be nil")
	}
}

// TestRegistryDuplicateErrorMessage tests exact error message format
func TestRegistryDuplicateErrorMessage(t *testing.T) {
	registry := NewRegistry()
	moduleName := "test-module"

	registry.Register(newMockModule(moduleName))
	err := registry.Register(newMockModule(moduleName))

	if err == nil {
		t.Fatal("Expected error for duplicate registration")
	}

	expectedMsg := fmt.Sprintf("module already registered: %s", moduleName)
	if err.Error() != expectedMsg {
		t.Errorf("Expected error message '%s', got '%s'", expectedMsg, err.Error())
	}
}

// DEV-2025-10-29-004: Concurrency Tests

// TestRegistryConcurrentRegister tests 100 parallel registrations
func TestRegistryConcurrentRegister(t *testing.T) {
	registry := NewRegistry()
	numGoroutines := 100
	var wg sync.WaitGroup
	errors := make(chan error, numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			moduleName := fmt.Sprintf("module-%d", idx)
			module := newMockModule(moduleName)
			err := registry.Register(module)
			if err != nil {
				errors <- fmt.Errorf("goroutine %d: %w", idx, err)
			}
		}(i)
	}

	wg.Wait()
	close(errors)

	// Check for errors
	for err := range errors {
		t.Errorf("Concurrent registration error: %v", err)
	}

	// Verify all modules are registered
	all := registry.All()
	if len(all) != numGoroutines {
		t.Errorf("Expected %d modules registered, got %d", numGoroutines, len(all))
	}
}

// TestRegistryConcurrentGet tests 1000 parallel reads
func TestRegistryConcurrentGet(t *testing.T) {
	registry := NewRegistry()
	numModules := 10
	numReads := 1000

	// Register modules
	moduleNames := make([]string, numModules)
	for i := 0; i < numModules; i++ {
		name := fmt.Sprintf("module-%d", i)
		moduleNames[i] = name
		registry.Register(newMockModule(name))
	}

	var wg sync.WaitGroup
	errors := make(chan error, numReads)

	for i := 0; i < numReads; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			moduleName := moduleNames[idx%numModules]
			module, ok := registry.Get(moduleName)
			if !ok {
				errors <- fmt.Errorf("goroutine %d: module %s not found", idx, moduleName)
				return
			}
			if module.Name() != moduleName {
				errors <- fmt.Errorf("goroutine %d: expected %s, got %s", idx, moduleName, module.Name())
			}
		}(i)
	}

	wg.Wait()
	close(errors)

	// Check for errors
	for err := range errors {
		t.Errorf("Concurrent get error: %v", err)
	}
}

// TestRegistryConcurrentMixed tests mixed read/write operations
func TestRegistryConcurrentMixed(t *testing.T) {
	registry := NewRegistry()
	numGoroutines := 200
	var wg sync.WaitGroup
	errors := make(chan error, numGoroutines)

	// Half goroutines write, half read
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		if i%2 == 0 {
			// Writer
			go func(idx int) {
				defer wg.Done()
				moduleName := fmt.Sprintf("module-%d", idx)
				module := newMockModule(moduleName)
				err := registry.Register(module)
				if err != nil {
					errors <- fmt.Errorf("write goroutine %d: %w", idx, err)
				}
			}(i)
		} else {
			// Reader
			go func(idx int) {
				defer wg.Done()
				// Read all modules multiple times
				for j := 0; j < 10; j++ {
					all := registry.All()
					// Just verify we can read without panicking
					_ = all
				}
			}(i)
		}
	}

	wg.Wait()
	close(errors)

	// Check for errors
	for err := range errors {
		t.Errorf("Concurrent mixed operation error: %v", err)
	}

	// Verify all writer goroutines succeeded
	all := registry.All()
	expectedCount := numGoroutines / 2
	if len(all) != expectedCount {
		t.Errorf("Expected %d modules registered, got %d", expectedCount, len(all))
	}
}

// TestRegistryRaceConditions verifies zero race conditions with the race detector
func TestRegistryRaceConditions(t *testing.T) {
	// This test is designed to be run with -race flag
	// go test ./core -race
	registry := NewRegistry()
	numGoroutines := 100
	var wg sync.WaitGroup

	// Concurrent registrations
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			moduleName := fmt.Sprintf("module-%d", idx)
			module := newMockModule(moduleName)
			registry.Register(module)
		}(i)
	}

	// Concurrent reads
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				registry.Get(fmt.Sprintf("module-%d", idx))
				registry.All()
			}
		}(i)
	}

	wg.Wait()
}

// TestRegistryConcurrentAllCalls tests concurrent All() calls with modifications
func TestRegistryConcurrentAllCalls(t *testing.T) {
	registry := NewRegistry()
	numGoroutines := 100
	var wg sync.WaitGroup

	// Pre-register some modules
	for i := 0; i < 10; i++ {
		registry.Register(newMockModule(fmt.Sprintf("initial-%d", i)))
	}

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()

			// Half call All(), half register new modules
			if idx%2 == 0 {
				all := registry.All()
				// Verify we got a valid slice
				if all == nil {
					t.Error("All() returned nil")
				}
				// Read the modules to trigger potential races
				for _, m := range all {
					_ = m.Name()
				}
			} else {
				moduleName := fmt.Sprintf("concurrent-%d", idx)
				registry.Register(newMockModule(moduleName))
			}
		}(i)
	}

	wg.Wait()
}

// DEV-2025-10-29-007: Additional Tests for Edge Cases

// TestRegistryOrderPreservation tests that registration order is preserved
func TestRegistryOrderPreservation(t *testing.T) {
	registry := NewRegistry()

	// Register modules in specific order
	expectedOrder := []string{"alpha", "beta", "gamma", "delta", "epsilon"}
	for _, name := range expectedOrder {
		err := registry.Register(newMockModule(name))
		if err != nil {
			t.Fatalf("Register(%s) failed: %v", name, err)
		}
	}

	// Verify order is preserved
	all := registry.All()
	verifyModuleOrder(t, all, expectedOrder)

	// Register more modules and verify order is still preserved
	additionalModules := []string{"zeta", "eta", "theta"}
	for _, name := range additionalModules {
		err := registry.Register(newMockModule(name))
		if err != nil {
			t.Fatalf("Register(%s) failed: %v", name, err)
		}
	}

	expectedOrder = append(expectedOrder, additionalModules...)
	all = registry.All()
	verifyModuleOrder(t, all, expectedOrder)
}

// TestRegistryModuleNameConsistency tests that Module.Name() is called and used correctly
func TestRegistryModuleNameConsistency(t *testing.T) {
	registry := NewRegistry()
	module := newMockModule("test-module")

	err := registry.Register(module)
	if err != nil {
		t.Fatalf("Register failed: %v", err)
	}

	// Get by the name returned by Module.Name()
	retrieved, ok := registry.Get(module.Name())
	if !ok {
		t.Error("Module not found by its Name()")
	}
	if retrieved != module {
		t.Error("Retrieved module is not the same instance")
	}
}

// TestRegistryAllReturnsSnapshot tests that All() returns a snapshot
func TestRegistryAllReturnsSnapshot(t *testing.T) {
	registry := NewRegistry()

	registry.Register(newMockModule("module1"))
	registry.Register(newMockModule("module2"))

	snapshot1 := registry.All()
	if len(snapshot1) != 2 {
		t.Errorf("Expected 2 modules in snapshot1, got %d", len(snapshot1))
	}

	// Register another module
	registry.Register(newMockModule("module3"))

	snapshot2 := registry.All()
	if len(snapshot2) != 3 {
		t.Errorf("Expected 3 modules in snapshot2, got %d", len(snapshot2))
	}

	// Original snapshot should be unchanged
	if len(snapshot1) != 2 {
		t.Errorf("Expected snapshot1 to remain at 2 modules, got %d", len(snapshot1))
	}
}

// TestRegistryMultipleGOMAXPROCS tests with different GOMAXPROCS settings
func TestRegistryMultipleGOMAXPROCS(t *testing.T) {
	testCases := []struct {
		name        string
		gomaxprocs  int
		numModules  int
		concurrency int
	}{
		{"GOMAXPROCS=1", 1, 50, 50},
		{"GOMAXPROCS=NumCPU", runtime.NumCPU(), 50, 50},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			oldGOMAXPROCS := runtime.GOMAXPROCS(tc.gomaxprocs)
			defer runtime.GOMAXPROCS(oldGOMAXPROCS)

			registry := NewRegistry()
			var wg sync.WaitGroup
			errors := make(chan error, tc.concurrency)

			for i := 0; i < tc.concurrency; i++ {
				wg.Add(1)
				go func(idx int) {
					defer wg.Done()
					moduleName := fmt.Sprintf("module-%d", idx)
					module := newMockModule(moduleName)
					err := registry.Register(module)
					if err != nil {
						errors <- err
					}
				}(i)
			}

			wg.Wait()
			close(errors)

			// Check for errors
			for err := range errors {
				t.Errorf("Error with GOMAXPROCS=%d: %v", tc.gomaxprocs, err)
			}

			// Verify all modules registered
			all := registry.All()
			if len(all) != tc.numModules {
				t.Errorf("Expected %d modules, got %d", tc.numModules, len(all))
			}
		})
	}
}

// TestRegistryNilModule tests behavior with edge cases (though interface prevents true nil)
func TestRegistryEmptyModuleName(t *testing.T) {
	registry := NewRegistry()
	module := newMockModule("")

	err := registry.Register(module)
	if err != nil {
		t.Fatalf("Register with empty name failed: %v", err)
	}

	// Should be able to retrieve by empty name
	retrieved, ok := registry.Get("")
	if !ok {
		t.Error("Module with empty name should be retrievable")
	}
	if retrieved != module {
		t.Error("Retrieved module is not the same instance")
	}
}

// TestRegistryLargeScale tests with a large number of modules
func TestRegistryLargeScale(t *testing.T) {
	registry := NewRegistry()
	numModules := 1000

	// Register many modules
	for i := 0; i < numModules; i++ {
		name := fmt.Sprintf("module-%05d", i)
		err := registry.Register(newMockModule(name))
		if err != nil {
			t.Fatalf("Register failed at %d: %v", i, err)
		}
	}

	// Verify count
	all := registry.All()
	if len(all) != numModules {
		t.Errorf("Expected %d modules, got %d", numModules, len(all))
	}

	// Verify random access
	for i := 0; i < 100; i++ {
		idx := i * 10
		name := fmt.Sprintf("module-%05d", idx)
		module, ok := registry.Get(name)
		if !ok {
			t.Errorf("Module %s not found", name)
		}
		if module.Name() != name {
			t.Errorf("Expected %s, got %s", name, module.Name())
		}
	}
}

// DEV-2025-10-29-005: Performance Benchmarks

// BenchmarkRegistryRegister benchmarks module registration
func BenchmarkRegistryRegister(b *testing.B) {
	registry := NewRegistry()
	logger := NewLogger(LoggingConfig{Level: "info", Format: "text"})
	ctx := NewContext(&Config{}, logger)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		name := fmt.Sprintf("module-%d", i)
		module := newMockModule(name)
		err := registry.Register(module)
		if err != nil {
			b.Fatalf("Register failed: %v", err)
		}
		// Ensure module is properly initialized for realistic benchmark
		_ = module.Init(ctx)
	}
}

// BenchmarkRegistryGet benchmarks module retrieval
func BenchmarkRegistryGet(b *testing.B) {
	registry := NewRegistry()

	// Pre-register modules
	numModules := 100
	for i := 0; i < numModules; i++ {
		name := fmt.Sprintf("module-%d", i)
		registry.Register(newMockModule(name))
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		name := fmt.Sprintf("module-%d", i%numModules)
		module, ok := registry.Get(name)
		if !ok {
			b.Fatalf("Module %s not found", name)
		}
		_ = module.Name()
	}
}

// BenchmarkRegistryAll benchmarks retrieval of all modules
func BenchmarkRegistryAll(b *testing.B) {
	registry := NewRegistry()

	// Pre-register modules
	numModules := 100
	for i := 0; i < numModules; i++ {
		name := fmt.Sprintf("module-%d", i)
		registry.Register(newMockModule(name))
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		all := registry.All()
		if len(all) != numModules {
			b.Fatalf("Expected %d modules, got %d", numModules, len(all))
		}
	}
}

// BenchmarkRegistryConcurrent benchmarks concurrent operations
func BenchmarkRegistryConcurrent(b *testing.B) {
	registry := NewRegistry()
	numGoroutines := 10

	// Pre-register some modules for reads
	for i := 0; i < 50; i++ {
		registry.Register(newMockModule(fmt.Sprintf("initial-%d", i)))
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var wg sync.WaitGroup
		for j := 0; j < numGoroutines; j++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				if idx%2 == 0 {
					// Register
					name := fmt.Sprintf("bench-%d-%d", i, idx)
					registry.Register(newMockModule(name))
				} else {
					// Get
					registry.Get(fmt.Sprintf("initial-%d", idx%50))
				}
			}(j)
		}
		wg.Wait()
	}
}

// BenchmarkRegistryRegisterParallel benchmarks parallel registrations
func BenchmarkRegistryRegisterParallel(b *testing.B) {
	registry := NewRegistry()

	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			name := generateUniqueModuleName("parallel", i)
			module := newMockModule(name)
			registry.Register(module)
			i++
		}
	})
}

// BenchmarkRegistryGetParallel benchmarks parallel retrievals
func BenchmarkRegistryGetParallel(b *testing.B) {
	registry := NewRegistry()

	// Pre-register modules
	numModules := 100
	for i := 0; i < numModules; i++ {
		name := fmt.Sprintf("module-%d", i)
		registry.Register(newMockModule(name))
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			name := fmt.Sprintf("module-%d", i%numModules)
			registry.Get(name)
			i++
		}
	})
}

// BenchmarkRegistryAllParallel benchmarks parallel All() calls
func BenchmarkRegistryAllParallel(b *testing.B) {
	registry := NewRegistry()

	// Pre-register modules
	for i := 0; i < 100; i++ {
		registry.Register(newMockModule(fmt.Sprintf("module-%d", i)))
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			all := registry.All()
			_ = all
		}
	})
}
