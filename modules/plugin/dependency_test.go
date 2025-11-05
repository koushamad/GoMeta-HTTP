package plugin

import (
	"log/slog"
	"os"
	"testing"

	"github.com/Masterminds/semver/v3"
)

func TestNewDependencyResolver(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	dr := NewDependencyResolver(logger)

	if dr == nil {
		t.Fatal("NewDependencyResolver returned nil")
	}

	if dr.plugins == nil {
		t.Error("plugins map not initialized")
	}

	if dr.resolved == nil {
		t.Error("resolved slice not initialized")
	}

	if dr.visitedStack == nil {
		t.Error("visitedStack map not initialized")
	}

	if dr.logger == nil {
		t.Error("logger not set")
	}
}

func TestAddPlugin(t *testing.T) {
	tests := []struct {
		name        string
		plugin      *PluginDependencyInfo
		expectError bool
		errorMsg    string
	}{
		{
			name:        "nil plugin info",
			plugin:      nil,
			expectError: true,
			errorMsg:    "plugin info cannot be nil",
		},
		{
			name: "nil plugin metadata",
			plugin: &PluginDependencyInfo{
				PluginMetadata: nil,
			},
			expectError: true,
			errorMsg:    "plugin info cannot be nil",
		},
		{
			name: "invalid version",
			plugin: &PluginDependencyInfo{
				PluginMetadata: &PluginMetadata{
					Name:    "test-plugin",
					Version: "invalid",
				},
			},
			expectError: true,
			errorMsg:    "invalid version",
		},
		{
			name: "valid plugin",
			plugin: &PluginDependencyInfo{
				PluginMetadata: &PluginMetadata{
					Name:    "test-plugin",
					Version: "1.0.0",
				},
			},
			expectError: false,
		},
		{
			name: "plugin with dependencies",
			plugin: &PluginDependencyInfo{
				PluginMetadata: &PluginMetadata{
					Name:    "test-plugin-2",
					Version: "2.0.0",
				},
				Dependencies: []PluginDependency{
					{
						Name:    "dep1",
						Version: ">=1.0.0",
					},
				},
			},
			expectError: false,
		},
		{
			name: "plugin with invalid dependency constraint",
			plugin: &PluginDependencyInfo{
				PluginMetadata: &PluginMetadata{
					Name:    "test-plugin-3",
					Version: "1.0.0",
				},
				Dependencies: []PluginDependency{
					{
						Name:    "dep1",
						Version: "invalid-constraint",
					},
				},
			},
			expectError: true,
			errorMsg:    "invalid version constraint",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
			dr := NewDependencyResolver(logger)

			err := dr.AddPlugin(tt.plugin)

			if tt.expectError {
				if err == nil {
					t.Error("expected error but got none")
				} else if tt.errorMsg != "" && !containsString(err.Error(), tt.errorMsg) {
					t.Errorf("expected error containing '%s', got '%s'", tt.errorMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				// Verify plugin was added
				if tt.plugin != nil && tt.plugin.PluginMetadata != nil {
					if _, exists := dr.plugins[tt.plugin.Name]; !exists {
						t.Error("plugin not added to resolver")
					}
				}
			}
		})
	}
}

func TestResolveSimple(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	dr := NewDependencyResolver(logger)

	// Add plugins without dependencies
	plugins := []*PluginDependencyInfo{
		{
			PluginMetadata: &PluginMetadata{
				Name:    "plugin-a",
				Version: "1.0.0",
			},
		},
		{
			PluginMetadata: &PluginMetadata{
				Name:    "plugin-b",
				Version: "1.0.0",
			},
		},
		{
			PluginMetadata: &PluginMetadata{
				Name:    "plugin-c",
				Version: "1.0.0",
			},
		},
	}

	for _, p := range plugins {
		if err := dr.AddPlugin(p); err != nil {
			t.Fatalf("failed to add plugin %s: %v", p.Name, err)
		}
	}

	result, err := dr.Resolve()
	if err != nil {
		t.Fatalf("resolve failed: %v", err)
	}

	if len(result.LoadOrder) != 3 {
		t.Errorf("expected 3 plugins in load order, got %d", len(result.LoadOrder))
	}

	if len(result.Conflicts) != 0 {
		t.Errorf("expected no conflicts, got %d", len(result.Conflicts))
	}

	if len(result.MissingPlugins) != 0 {
		t.Errorf("expected no missing plugins, got %d", len(result.MissingPlugins))
	}
}

func TestResolveWithDependencies(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	dr := NewDependencyResolver(logger)

	// Create plugins with dependencies: C depends on B, B depends on A
	plugins := []*PluginDependencyInfo{
		{
			PluginMetadata: &PluginMetadata{
				Name:    "plugin-c",
				Version: "1.0.0",
			},
			Dependencies: []PluginDependency{
				{Name: "plugin-b", Version: ">=1.0.0"},
			},
		},
		{
			PluginMetadata: &PluginMetadata{
				Name:    "plugin-b",
				Version: "1.0.0",
			},
			Dependencies: []PluginDependency{
				{Name: "plugin-a", Version: ">=1.0.0"},
			},
		},
		{
			PluginMetadata: &PluginMetadata{
				Name:    "plugin-a",
				Version: "1.0.0",
			},
		},
	}

	for _, p := range plugins {
		if err := dr.AddPlugin(p); err != nil {
			t.Fatalf("failed to add plugin %s: %v", p.Name, err)
		}
	}

	result, err := dr.Resolve()
	if err != nil {
		t.Fatalf("resolve failed: %v", err)
	}

	// Check that dependencies are satisfied in order
	position := make(map[string]int)
	for i, name := range result.LoadOrder {
		position[name] = i
	}

	// A must come before B (B depends on A)
	if position["plugin-a"] >= position["plugin-b"] {
		t.Errorf("plugin-a should load before plugin-b: order=%v", result.LoadOrder)
	}

	// B must come before C (C depends on B)
	if position["plugin-b"] >= position["plugin-c"] {
		t.Errorf("plugin-b should load before plugin-c: order=%v", result.LoadOrder)
	}

	// Check dependency map
	if deps := result.Dependencies["plugin-c"]; len(deps) != 1 || deps[0] != "plugin-b" {
		t.Errorf("expected plugin-c to depend on plugin-b, got %v", deps)
	}

	if deps := result.Dependencies["plugin-b"]; len(deps) != 1 || deps[0] != "plugin-a" {
		t.Errorf("expected plugin-b to depend on plugin-a, got %v", deps)
	}
}

func TestCircularDependencyDetection(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	dr := NewDependencyResolver(logger)

	// Create circular dependency: A -> B -> C -> A
	plugins := []*PluginDependencyInfo{
		{
			PluginMetadata: &PluginMetadata{
				Name:    "plugin-a",
				Version: "1.0.0",
			},
			Dependencies: []PluginDependency{
				{Name: "plugin-b", Version: ">=1.0.0"},
			},
		},
		{
			PluginMetadata: &PluginMetadata{
				Name:    "plugin-b",
				Version: "1.0.0",
			},
			Dependencies: []PluginDependency{
				{Name: "plugin-c", Version: ">=1.0.0"},
			},
		},
		{
			PluginMetadata: &PluginMetadata{
				Name:    "plugin-c",
				Version: "1.0.0",
			},
			Dependencies: []PluginDependency{
				{Name: "plugin-a", Version: ">=1.0.0"},
			},
		},
	}

	for _, p := range plugins {
		if err := dr.AddPlugin(p); err != nil {
			t.Fatalf("failed to add plugin %s: %v", p.Name, err)
		}
	}

	result, err := dr.Resolve()
	if err == nil {
		t.Error("expected error for circular dependency, got none")
	}

	if len(result.CyclicDependencies) == 0 {
		t.Error("expected cyclic dependencies to be detected")
	}

	// Check that the cycle was properly identified
	foundCycle := false
	for _, cycle := range result.CyclicDependencies {
		if len(cycle) >= 3 {
			foundCycle = true
			break
		}
	}
	if !foundCycle {
		t.Error("circular dependency not properly identified")
	}
}

func TestVersionCompatibility(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	dr := NewDependencyResolver(logger)

	// Plugin B requires Plugin A version 2.x.x, but only 1.0.0 is available
	plugins := []*PluginDependencyInfo{
		{
			PluginMetadata: &PluginMetadata{
				Name:    "plugin-a",
				Version: "1.0.0",
			},
		},
		{
			PluginMetadata: &PluginMetadata{
				Name:    "plugin-b",
				Version: "1.0.0",
			},
			Dependencies: []PluginDependency{
				{Name: "plugin-a", Version: ">=2.0.0"},
			},
		},
	}

	for _, p := range plugins {
		if err := dr.AddPlugin(p); err != nil {
			t.Fatalf("failed to add plugin %s: %v", p.Name, err)
		}
	}

	result, err := dr.Resolve()
	if err == nil {
		t.Error("expected error for version incompatibility")
	}

	// Check for version conflicts
	if len(result.Conflicts) == 0 && len(result.MissingPlugins) == 0 {
		t.Error("expected version conflict or missing plugin to be reported")
	}
}

func TestOptionalDependencies(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	dr := NewDependencyResolver(logger)

	// Plugin A has an optional dependency on Plugin B (which doesn't exist)
	plugins := []*PluginDependencyInfo{
		{
			PluginMetadata: &PluginMetadata{
				Name:    "plugin-a",
				Version: "1.0.0",
			},
			Dependencies: []PluginDependency{
				{Name: "plugin-b", Version: ">=1.0.0", Optional: true},
			},
		},
		{
			PluginMetadata: &PluginMetadata{
				Name:    "plugin-c",
				Version: "1.0.0",
			},
			Dependencies: []PluginDependency{
				{Name: "plugin-a", Version: ">=1.0.0"},
			},
		},
	}

	for _, p := range plugins {
		if err := dr.AddPlugin(p); err != nil {
			t.Fatalf("failed to add plugin %s: %v", p.Name, err)
		}
	}

	result, err := dr.Resolve()
	if err != nil {
		t.Fatalf("resolve should succeed with optional dependencies missing: %v", err)
	}

	// Should report the optional dependency as missing
	if len(result.OptionalMissing) != 1 {
		t.Errorf("expected 1 optional missing dependency, got %d", len(result.OptionalMissing))
	}

	// But should still resolve successfully
	if len(result.LoadOrder) != 2 {
		t.Errorf("expected 2 plugins in load order, got %d", len(result.LoadOrder))
	}
}

func TestConflictingPlugins(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	dr := NewDependencyResolver(logger)

	// Plugin A and Plugin B conflict with each other
	plugins := []*PluginDependencyInfo{
		{
			PluginMetadata: &PluginMetadata{
				Name:    "plugin-a",
				Version: "1.0.0",
			},
			ConflictsWith: []string{"plugin-b"},
		},
		{
			PluginMetadata: &PluginMetadata{
				Name:    "plugin-b",
				Version: "1.0.0",
			},
			ConflictsWith: []string{"plugin-a"},
		},
	}

	for _, p := range plugins {
		if err := dr.AddPlugin(p); err != nil {
			t.Fatalf("failed to add plugin %s: %v", p.Name, err)
		}
	}

	result, _ := dr.Resolve()

	// Should report the conflict
	if len(result.Conflicts) == 0 {
		t.Error("expected conflict to be reported")
	}

	foundConflict := false
	for _, conflict := range result.Conflicts {
		if (conflict.Plugin1 == "plugin-a" && conflict.Plugin2 == "plugin-b") ||
			(conflict.Plugin1 == "plugin-b" && conflict.Plugin2 == "plugin-a") {
			foundConflict = true
			break
		}
	}
	if !foundConflict {
		t.Error("expected conflict between plugin-a and plugin-b")
	}
}

func TestLoadPriorityOptimization(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	dr := NewDependencyResolver(logger)

	// Plugins with different priorities but no dependencies
	plugins := []*PluginDependencyInfo{
		{
			PluginMetadata: &PluginMetadata{
				Name:    "plugin-low",
				Version: "1.0.0",
			},
			LoadPriority: 10,
		},
		{
			PluginMetadata: &PluginMetadata{
				Name:    "plugin-high",
				Version: "1.0.0",
			},
			LoadPriority: 1,
		},
		{
			PluginMetadata: &PluginMetadata{
				Name:    "plugin-medium",
				Version: "1.0.0",
			},
			LoadPriority: 5,
		},
	}

	for _, p := range plugins {
		if err := dr.AddPlugin(p); err != nil {
			t.Fatalf("failed to add plugin %s: %v", p.Name, err)
		}
	}

	result, err := dr.Resolve()
	if err != nil {
		t.Fatalf("resolve failed: %v", err)
	}

	// Check that high priority loads before low priority
	highIdx := indexOf(result.LoadOrder, "plugin-high")
	mediumIdx := indexOf(result.LoadOrder, "plugin-medium")
	lowIdx := indexOf(result.LoadOrder, "plugin-low")

	if highIdx >= mediumIdx {
		t.Error("high priority plugin should load before medium priority")
	}
	if mediumIdx >= lowIdx {
		t.Error("medium priority plugin should load before low priority")
	}
}

func TestLoadBeforeDependency(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	dr := NewDependencyResolver(logger)

	// Plugin A has a LoadBefore dependency on Plugin B
	// This means A must load before B
	plugins := []*PluginDependencyInfo{
		{
			PluginMetadata: &PluginMetadata{
				Name:    "plugin-a",
				Version: "1.0.0",
			},
			Dependencies: []PluginDependency{
				{Name: "plugin-b", Version: ">=1.0.0", LoadBefore: true},
			},
		},
		{
			PluginMetadata: &PluginMetadata{
				Name:    "plugin-b",
				Version: "1.0.0",
			},
		},
	}

	for _, p := range plugins {
		if err := dr.AddPlugin(p); err != nil {
			t.Fatalf("failed to add plugin %s: %v", p.Name, err)
		}
	}

	result, err := dr.Resolve()
	if err != nil {
		t.Fatalf("resolve failed: %v", err)
	}

	// Check that A loads before B
	aIdx := indexOf(result.LoadOrder, "plugin-a")
	bIdx := indexOf(result.LoadOrder, "plugin-b")

	if aIdx >= bIdx {
		t.Errorf("plugin-a should load before plugin-b, but order is %v", result.LoadOrder)
	}
}

func TestComplexDependencyGraph(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	dr := NewDependencyResolver(logger)

	// Complex dependency graph:
	// A depends on nothing
	// B depends on A
	// C depends on A
	// D depends on B and C
	// E depends on D
	// F depends on C (optional)
	plugins := []*PluginDependencyInfo{
		{
			PluginMetadata: &PluginMetadata{
				Name:    "plugin-e",
				Version: "1.0.0",
			},
			Dependencies: []PluginDependency{
				{Name: "plugin-d", Version: ">=1.0.0"},
			},
		},
		{
			PluginMetadata: &PluginMetadata{
				Name:    "plugin-d",
				Version: "1.0.0",
			},
			Dependencies: []PluginDependency{
				{Name: "plugin-b", Version: ">=1.0.0"},
				{Name: "plugin-c", Version: ">=1.0.0"},
			},
		},
		{
			PluginMetadata: &PluginMetadata{
				Name:    "plugin-b",
				Version: "1.0.0",
			},
			Dependencies: []PluginDependency{
				{Name: "plugin-a", Version: ">=1.0.0"},
			},
		},
		{
			PluginMetadata: &PluginMetadata{
				Name:    "plugin-c",
				Version: "1.0.0",
			},
			Dependencies: []PluginDependency{
				{Name: "plugin-a", Version: ">=1.0.0"},
			},
		},
		{
			PluginMetadata: &PluginMetadata{
				Name:    "plugin-a",
				Version: "1.0.0",
			},
		},
		{
			PluginMetadata: &PluginMetadata{
				Name:    "plugin-f",
				Version: "1.0.0",
			},
			Dependencies: []PluginDependency{
				{Name: "plugin-c", Version: ">=1.0.0", Optional: true},
			},
		},
	}

	for _, p := range plugins {
		if err := dr.AddPlugin(p); err != nil {
			t.Fatalf("failed to add plugin %s: %v", p.Name, err)
		}
	}

	result, err := dr.Resolve()
	if err != nil {
		t.Fatalf("resolve failed: %v", err)
	}

	// Validate the order satisfies all dependencies
	position := make(map[string]int)
	for i, name := range result.LoadOrder {
		position[name] = i
	}

	// A should come before B and C
	if position["plugin-a"] >= position["plugin-b"] {
		t.Error("plugin-a should load before plugin-b")
	}
	if position["plugin-a"] >= position["plugin-c"] {
		t.Error("plugin-a should load before plugin-c")
	}

	// B and C should come before D
	if position["plugin-b"] >= position["plugin-d"] {
		t.Error("plugin-b should load before plugin-d")
	}
	if position["plugin-c"] >= position["plugin-d"] {
		t.Error("plugin-c should load before plugin-d")
	}

	// D should come before E
	if position["plugin-d"] >= position["plugin-e"] {
		t.Error("plugin-d should load before plugin-e")
	}

	// F can be anywhere since its dependency is optional
}

func TestGetPluginDependencies(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	dr := NewDependencyResolver(logger)

	plugin := &PluginDependencyInfo{
		PluginMetadata: &PluginMetadata{
			Name:    "test-plugin",
			Version: "1.0.0",
		},
		Dependencies: []PluginDependency{
			{Name: "dep1", Version: ">=1.0.0"},
			{Name: "dep2", Version: "^2.0.0", Optional: true},
		},
	}

	if err := dr.AddPlugin(plugin); err != nil {
		t.Fatalf("failed to add plugin: %v", err)
	}

	deps, err := dr.GetPluginDependencies("test-plugin")
	if err != nil {
		t.Fatalf("failed to get dependencies: %v", err)
	}

	if len(deps) != 2 {
		t.Errorf("expected 2 dependencies, got %d", len(deps))
	}

	// Test non-existent plugin
	_, err = dr.GetPluginDependencies("non-existent")
	if err == nil {
		t.Error("expected error for non-existent plugin")
	}
}

func TestValidateVersionCompatibility(t *testing.T) {
	tests := []struct {
		name        string
		plugin1     string
		version1    string
		plugin2     string
		version2    string
		expectError bool
	}{
		{
			name:        "same major version",
			plugin1:     "plugin-a",
			version1:    "1.0.0",
			plugin2:     "plugin-b",
			version2:    "1.5.0",
			expectError: false,
		},
		{
			name:        "different major version",
			plugin1:     "plugin-a",
			version1:    "1.0.0",
			plugin2:     "plugin-b",
			version2:    "2.0.0",
			expectError: true,
		},
		{
			name:        "invalid version 1",
			plugin1:     "plugin-a",
			version1:    "invalid",
			plugin2:     "plugin-b",
			version2:    "1.0.0",
			expectError: true,
		},
		{
			name:        "invalid version 2",
			plugin1:     "plugin-a",
			version1:    "1.0.0",
			plugin2:     "plugin-b",
			version2:    "invalid",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateVersionCompatibility(tt.plugin1, tt.version1, tt.plugin2, tt.version2)
			if tt.expectError && err == nil {
				t.Error("expected error but got none")
			} else if !tt.expectError && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestParseVersionConstraint(t *testing.T) {
	tests := []struct {
		name        string
		constraint  string
		testVersion string
		shouldMatch bool
		expectError bool
	}{
		{
			name:        "exact version",
			constraint:  "1.0.0",
			testVersion: "1.0.0",
			shouldMatch: true,
			expectError: false,
		},
		{
			name:        "greater than or equal",
			constraint:  ">=1.0.0",
			testVersion: "1.5.0",
			shouldMatch: true,
			expectError: false,
		},
		{
			name:        "caret range",
			constraint:  "^1.0.0",
			testVersion: "1.9.0",
			shouldMatch: true,
			expectError: false,
		},
		{
			name:        "caret range major mismatch",
			constraint:  "^1.0.0",
			testVersion: "2.0.0",
			shouldMatch: false,
			expectError: false,
		},
		{
			name:        "tilde range",
			constraint:  "~1.2.0",
			testVersion: "1.2.5",
			shouldMatch: true,
			expectError: false,
		},
		{
			name:        "invalid constraint",
			constraint:  "invalid",
			testVersion: "",
			shouldMatch: false,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			constraint, err := ParseVersionConstraint(tt.constraint)

			if tt.expectError {
				if err == nil {
					t.Error("expected error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if tt.testVersion != "" {
				v, _ := semver.NewVersion(tt.testVersion)
				matches := constraint.Check(v)
				if matches != tt.shouldMatch {
					t.Errorf("expected match=%v for version %s against constraint %s",
						tt.shouldMatch, tt.testVersion, tt.constraint)
				}
			}
		})
	}
}

func TestValidateLoadOrder(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	dr := NewDependencyResolver(logger)

	// Setup plugins with dependencies
	plugins := []*PluginDependencyInfo{
		{
			PluginMetadata: &PluginMetadata{
				Name:    "plugin-a",
				Version: "1.0.0",
			},
		},
		{
			PluginMetadata: &PluginMetadata{
				Name:    "plugin-b",
				Version: "1.0.0",
			},
			Dependencies: []PluginDependency{
				{Name: "plugin-a", Version: ">=1.0.0"},
			},
		},
		{
			PluginMetadata: &PluginMetadata{
				Name:    "plugin-c",
				Version: "1.0.0",
			},
			Dependencies: []PluginDependency{
				{Name: "plugin-b", Version: ">=1.0.0"},
			},
		},
	}

	for _, p := range plugins {
		if err := dr.AddPlugin(p); err != nil {
			t.Fatalf("failed to add plugin: %v", err)
		}
	}

	// Test valid order
	validOrder := []string{"plugin-a", "plugin-b", "plugin-c"}
	if !dr.validateLoadOrder(validOrder) {
		t.Error("valid order should pass validation")
	}

	// Test invalid order (c before b)
	invalidOrder := []string{"plugin-a", "plugin-c", "plugin-b"}
	if dr.validateLoadOrder(invalidOrder) {
		t.Error("invalid order should fail validation")
	}
}

func TestGetLoadOrder(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	dr := NewDependencyResolver(logger)

	// Initially empty
	order := dr.GetLoadOrder()
	if len(order) != 0 {
		t.Error("expected empty load order before resolution")
	}

	// Add plugins and resolve
	plugin := &PluginDependencyInfo{
		PluginMetadata: &PluginMetadata{
			Name:    "test-plugin",
			Version: "1.0.0",
		},
	}
	dr.AddPlugin(plugin)
	dr.Resolve()

	// Should have order after resolution
	order = dr.GetLoadOrder()
	if len(order) != 1 {
		t.Error("expected load order after resolution")
	}

	// Test that returned slice is a copy (modifying it shouldn't affect internal state)
	if len(order) > 0 {
		originalFirst := order[0]
		order[0] = "modified"
		newOrder := dr.GetLoadOrder()
		if newOrder[0] != originalFirst {
			t.Error("GetLoadOrder should return a copy of the internal slice")
		}
	}
}

func TestMultipleDependenciesOnSamePlugin(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	dr := NewDependencyResolver(logger)

	// Both B and C depend on A, D depends on both B and C
	plugins := []*PluginDependencyInfo{
		{
			PluginMetadata: &PluginMetadata{
				Name:    "plugin-a",
				Version: "1.0.0",
			},
		},
		{
			PluginMetadata: &PluginMetadata{
				Name:    "plugin-b",
				Version: "1.0.0",
			},
			Dependencies: []PluginDependency{
				{Name: "plugin-a", Version: ">=1.0.0"},
			},
		},
		{
			PluginMetadata: &PluginMetadata{
				Name:    "plugin-c",
				Version: "1.0.0",
			},
			Dependencies: []PluginDependency{
				{Name: "plugin-a", Version: ">=1.0.0"},
			},
		},
		{
			PluginMetadata: &PluginMetadata{
				Name:    "plugin-d",
				Version: "1.0.0",
			},
			Dependencies: []PluginDependency{
				{Name: "plugin-b", Version: ">=1.0.0"},
				{Name: "plugin-c", Version: ">=1.0.0"},
			},
		},
	}

	for _, p := range plugins {
		if err := dr.AddPlugin(p); err != nil {
			t.Fatalf("failed to add plugin: %v", err)
		}
	}

	result, err := dr.Resolve()
	if err != nil {
		t.Fatalf("resolve failed: %v", err)
	}

	// A should come first, D should come last
	if result.LoadOrder[0] != "plugin-a" {
		t.Error("plugin-a should load first")
	}

	if result.LoadOrder[len(result.LoadOrder)-1] != "plugin-d" {
		t.Error("plugin-d should load last")
	}
}

// Helper functions
func containsString(s, substr string) bool {
	if len(substr) == 0 {
		return false
	}
	// Check if substr is contained anywhere in s
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func indexOf(slice []string, item string) int {
	for i, s := range slice {
		if s == item {
			return i
		}
	}
	return -1
}
