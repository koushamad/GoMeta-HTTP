// Package plugin provides a comprehensive plugin system for GoMeta
// This file implements plugin dependency resolution and version compatibility checking
package plugin

import (
	"fmt"
	"log/slog"
	"strings"
	"sync"

	"github.com/Masterminds/semver/v3"
	"github.com/kousha/gometa/errors"
)

// DependencyResolver manages plugin dependencies and determines load order
type DependencyResolver struct {
	mu           sync.RWMutex
	plugins      map[string]*PluginDependencyInfo
	resolved     []string
	logger       *slog.Logger
	visitedStack map[string]bool // For circular dependency detection
}

// PluginDependencyInfo extends PluginMetadata with dependency information
type PluginDependencyInfo struct {
	*PluginMetadata
	Dependencies    []PluginDependency `json:"dependencies,omitempty"`
	LoadPriority    int                `json:"load_priority,omitempty"`  // Lower values load first
	ConflictsWith   []string           `json:"conflicts_with,omitempty"` // Incompatible plugins
	RequiredVersion *semver.Version    `json:"-"`                        // Parsed semantic version
}

// PluginDependency represents a dependency requirement
type PluginDependency struct {
	Name       string              `json:"name" validate:"required"`    // Plugin name
	Version    string              `json:"version" validate:"required"` // Version constraint (e.g., ">=1.0.0", "^2.0.0")
	Optional   bool                `json:"optional,omitempty"`          // If true, missing dependency is not fatal
	LoadBefore bool                `json:"load_before,omitempty"`       // If true, this plugin must load before the dependency
	constraint *semver.Constraints `json:"-"`                           // Parsed version constraint
}

// DependencyResolutionResult contains the results of dependency resolution
type DependencyResolutionResult struct {
	LoadOrder          []string             `json:"load_order"`                    // Ordered list of plugin names to load
	Dependencies       map[string][]string  `json:"dependencies"`                  // Map of plugin -> its dependencies
	Conflicts          []DependencyConflict `json:"conflicts"`                     // Detected conflicts
	MissingPlugins     []MissingDependency  `json:"missing_plugins"`               // Required but not found
	OptionalMissing    []MissingDependency  `json:"optional_missing"`              // Optional dependencies not found
	CyclicDependencies [][]string           `json:"cyclic_dependencies,omitempty"` // Detected cycles
}

// DependencyConflict represents a conflict between plugins
type DependencyConflict struct {
	Plugin1    string `json:"plugin1"`
	Plugin2    string `json:"plugin2"`
	Reason     string `json:"reason"`
	Resolution string `json:"resolution,omitempty"`
}

// MissingDependency represents a dependency that couldn't be satisfied
type MissingDependency struct {
	Plugin           string `json:"plugin"`                      // Plugin that has the dependency
	DependencyName   string `json:"dependency_name"`             // Name of missing dependency
	RequiredVersion  string `json:"required_version"`            // Version constraint that couldn't be met
	AvailableVersion string `json:"available_version,omitempty"` // Version available (if any)
}

// NewDependencyResolver creates a new dependency resolver instance
func NewDependencyResolver(logger *slog.Logger) *DependencyResolver {
	return &DependencyResolver{
		plugins:      make(map[string]*PluginDependencyInfo),
		resolved:     []string{},
		logger:       logger,
		visitedStack: make(map[string]bool),
	}
}

// AddPlugin registers a plugin with its dependencies
func (dr *DependencyResolver) AddPlugin(info *PluginDependencyInfo) error {
	dr.mu.Lock()
	defer dr.mu.Unlock()

	if info == nil || info.PluginMetadata == nil {
		return errors.NewInvalidInput("plugin info", "cannot be nil").
			WithModule("plugin").
			WithOperation("DependencyResolver.AddPlugin")
	}

	// Parse and validate version
	version, err := semver.NewVersion(info.Version)
	if err != nil {
		return errors.WrapInternal(err, "invalid plugin version").
			WithContext("version", info.Version).
			WithContext("plugin", info.Name).
			WithModule("plugin").
			WithOperation("DependencyResolver.AddPlugin")
	}
	info.RequiredVersion = version

	// Parse dependency version constraints
	for i := range info.Dependencies {
		dep := &info.Dependencies[i]
		constraint, err := semver.NewConstraint(dep.Version)
		if err != nil {
			return errors.WrapInternal(err, "invalid dependency version constraint").
				WithContext("constraint", dep.Version).
				WithContext("dependency", dep.Name).
				WithContext("plugin", info.Name).
				WithModule("plugin").
				WithOperation("DependencyResolver.AddPlugin")
		}
		dep.constraint = constraint
	}

	dr.plugins[info.Name] = info
	dr.logger.Debug("plugin registered for dependency resolution",
		"name", info.Name,
		"version", info.Version,
		"dependencies", len(info.Dependencies))

	return nil
}

// Resolve analyzes all registered plugins and determines the load order
func (dr *DependencyResolver) Resolve() (*DependencyResolutionResult, error) {
	dr.mu.Lock()
	defer dr.mu.Unlock()

	result := &DependencyResolutionResult{
		LoadOrder:          []string{},
		Dependencies:       make(map[string][]string),
		Conflicts:          []DependencyConflict{},
		MissingPlugins:     []MissingDependency{},
		OptionalMissing:    []MissingDependency{},
		CyclicDependencies: [][]string{},
	}

	// Step 1: Check for version compatibility and conflicts
	if err := dr.checkCompatibility(result); err != nil {
		return result, err
	}

	// Step 2: Check for missing dependencies
	if err := dr.checkMissingDependencies(result); err != nil {
		return result, err
	}

	// Step 3: Build dependency graph
	graph := dr.buildDependencyGraph()
	result.Dependencies = graph

	// Step 4: Detect circular dependencies
	cycles := dr.detectCycles(graph)
	if len(cycles) > 0 {
		result.CyclicDependencies = cycles
		return result, errors.NewInvalidInput("plugin dependencies", "circular dependencies detected").
			WithContext("cycles", cycles).
			WithModule("plugin").
			WithOperation("DependencyResolver.Resolve")
	}

	// Step 5: Perform topological sort to determine load order
	loadOrder, err := dr.topologicalSort(graph)
	if err != nil {
		return result, errors.WrapInternal(err, "failed to determine load order").
			WithModule("plugin").
			WithOperation("DependencyResolver.Resolve")
	}

	// Step 6: Apply priority-based optimization
	optimizedOrder := dr.optimizeLoadOrder(loadOrder)
	result.LoadOrder = optimizedOrder

	dr.resolved = optimizedOrder
	dr.logger.Info("dependency resolution completed",
		"plugins", len(dr.plugins),
		"load_order", len(optimizedOrder),
		"conflicts", len(result.Conflicts),
		"missing", len(result.MissingPlugins))

	return result, nil
}

// checkCompatibility verifies version compatibility and detects conflicts
func (dr *DependencyResolver) checkCompatibility(result *DependencyResolutionResult) error {
	// Check for explicit conflicts
	for name, info := range dr.plugins {
		for _, conflictName := range info.ConflictsWith {
			if _, exists := dr.plugins[conflictName]; exists {
				conflict := DependencyConflict{
					Plugin1:    name,
					Plugin2:    conflictName,
					Reason:     "plugins are marked as conflicting",
					Resolution: fmt.Sprintf("Remove either %s or %s", name, conflictName),
				}
				result.Conflicts = append(result.Conflicts, conflict)
			}
		}
	}

	// Check version constraints for all dependencies
	for pluginName, info := range dr.plugins {
		for _, dep := range info.Dependencies {
			if depPlugin, exists := dr.plugins[dep.Name]; exists {
				// Check if the available version satisfies the constraint
				if !dep.constraint.Check(depPlugin.RequiredVersion) {
					conflict := DependencyConflict{
						Plugin1: pluginName,
						Plugin2: dep.Name,
						Reason: fmt.Sprintf("version mismatch: %s requires %s %s, but %s is available",
							pluginName, dep.Name, dep.Version, depPlugin.Version),
						Resolution: fmt.Sprintf("Update %s to version %s", dep.Name, dep.Version),
					}
					result.Conflicts = append(result.Conflicts, conflict)
				}
			}
		}
	}

	return nil
}

// checkMissingDependencies identifies missing required and optional dependencies
func (dr *DependencyResolver) checkMissingDependencies(result *DependencyResolutionResult) error {
	hasRequired := false

	for pluginName, info := range dr.plugins {
		for _, dep := range info.Dependencies {
			depPlugin, exists := dr.plugins[dep.Name]

			missing := MissingDependency{
				Plugin:          pluginName,
				DependencyName:  dep.Name,
				RequiredVersion: dep.Version,
			}

			if !exists {
				// Dependency not found at all
				if dep.Optional {
					result.OptionalMissing = append(result.OptionalMissing, missing)
					dr.logger.Debug("optional dependency not found",
						"plugin", pluginName,
						"dependency", dep.Name)
				} else {
					result.MissingPlugins = append(result.MissingPlugins, missing)
					hasRequired = true
					dr.logger.Warn("required dependency not found",
						"plugin", pluginName,
						"dependency", dep.Name)
				}
			} else if !dep.constraint.Check(depPlugin.RequiredVersion) {
				// Dependency exists but version doesn't match
				missing.AvailableVersion = depPlugin.Version
				if !dep.Optional {
					result.MissingPlugins = append(result.MissingPlugins, missing)
					hasRequired = true
				} else {
					result.OptionalMissing = append(result.OptionalMissing, missing)
				}
			}
		}
	}

	if hasRequired {
		return errors.NewInvalidInput("plugin dependencies", "required dependencies are missing").
			WithContext("missing_count", len(result.MissingPlugins)).
			WithModule("plugin").
			WithOperation("DependencyResolver.checkMissingDependencies")
	}

	return nil
}

// buildDependencyGraph creates a map of plugin -> dependencies
func (dr *DependencyResolver) buildDependencyGraph() map[string][]string {
	graph := make(map[string][]string)

	// Initialize all plugins in the graph
	for name := range dr.plugins {
		graph[name] = []string{}
	}

	for name, info := range dr.plugins {
		for _, dep := range info.Dependencies {
			// Only include dependencies that exist
			if _, exists := dr.plugins[dep.Name]; exists {
				if dep.LoadBefore {
					// Reverse dependency: this plugin must load before its dependency
					// So the dependency depends on this plugin
					graph[dep.Name] = append(graph[dep.Name], name)
				} else {
					// Normal dependency: this plugin depends on another
					graph[name] = append(graph[name], dep.Name)
				}
			}
		}
	}

	return graph
}

// detectCycles uses DFS to find circular dependencies
func (dr *DependencyResolver) detectCycles(graph map[string][]string) [][]string {
	visited := make(map[string]bool)
	recStack := make(map[string]bool)
	var cycles [][]string
	var currentPath []string

	var dfs func(node string) bool
	dfs = func(node string) bool {
		visited[node] = true
		recStack[node] = true
		currentPath = append(currentPath, node)

		for _, neighbor := range graph[node] {
			if !visited[neighbor] {
				if dfs(neighbor) {
					return true
				}
			} else if recStack[neighbor] {
				// Found a cycle
				cycleStart := -1
				for i, n := range currentPath {
					if n == neighbor {
						cycleStart = i
						break
					}
				}
				if cycleStart >= 0 {
					cycle := append([]string{}, currentPath[cycleStart:]...)
					cycle = append(cycle, neighbor) // Complete the cycle
					cycles = append(cycles, cycle)
				}
				return true
			}
		}

		recStack[node] = false
		currentPath = currentPath[:len(currentPath)-1]
		return false
	}

	for node := range graph {
		if !visited[node] {
			currentPath = []string{}
			dfs(node)
		}
	}

	return cycles
}

// topologicalSort performs Kahn's algorithm for topological sorting
// Returns plugins in the order they should be loaded (dependencies first)
func (dr *DependencyResolver) topologicalSort(graph map[string][]string) ([]string, error) {
	// Create reverse graph for proper dependency order
	// If A depends on B, then B must be loaded before A
	reverseGraph := make(map[string][]string)
	inDegree := make(map[string]int)

	// Initialize all nodes
	for node := range graph {
		reverseGraph[node] = []string{}
		inDegree[node] = 0
	}

	// Build reverse graph: if A depends on B, add A to B's list
	for node, deps := range graph {
		for _, dep := range deps {
			reverseGraph[dep] = append(reverseGraph[dep], node)
			inDegree[node]++
		}
	}

	// Find nodes with no dependencies (can be loaded first)
	var queue []string
	for node, degree := range inDegree {
		if degree == 0 {
			queue = append(queue, node)
		}
	}

	// Sort initial queue for deterministic results
	sortStrings(queue)

	var result []string
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		result = append(result, node)

		// Process all nodes that depend on this one
		for _, dependent := range reverseGraph[node] {
			inDegree[dependent]--
			if inDegree[dependent] == 0 {
				queue = append(queue, dependent)
			}
		}

		// Sort queue after additions for deterministic results
		if len(queue) > 1 {
			sortStrings(queue)
		}
	}

	if len(result) != len(graph) {
		return nil, errors.NewInvalidInput("plugin dependencies", "circular dependency detected during topological sort").
			WithContext("resolved_count", len(result)).
			WithContext("total_plugins", len(graph)).
			WithModule("plugin").
			WithOperation("DependencyResolver.topologicalSort")
	}

	return result, nil
}

// sortStrings sorts a string slice in place
func sortStrings(s []string) {
	for i := 0; i < len(s)-1; i++ {
		for j := i + 1; j < len(s); j++ {
			if s[i] > s[j] {
				s[i], s[j] = s[j], s[i]
			}
		}
	}
}

// optimizeLoadOrder applies priority-based optimization to the load order
func (dr *DependencyResolver) optimizeLoadOrder(baseOrder []string) []string {
	// Group plugins by priority while maintaining dependency order
	type priorityPlugin struct {
		name     string
		priority int
		index    int // Original index in topological sort
	}

	plugins := make([]priorityPlugin, 0, len(baseOrder))
	for i, name := range baseOrder {
		if info, exists := dr.plugins[name]; exists {
			plugins = append(plugins, priorityPlugin{
				name:     name,
				priority: info.LoadPriority,
				index:    i,
			})
		}
	}

	// Sort by priority, then by original order to maintain dependencies
	for i := 0; i < len(plugins)-1; i++ {
		for j := i + 1; j < len(plugins); j++ {
			swap := false
			if plugins[i].priority > plugins[j].priority {
				swap = true
			} else if plugins[i].priority == plugins[j].priority && plugins[i].index > plugins[j].index {
				swap = true
			}
			if swap {
				plugins[i], plugins[j] = plugins[j], plugins[i]
			}
		}
	}

	// Verify the optimized order doesn't violate dependencies
	optimized := make([]string, len(plugins))
	for i, p := range plugins {
		optimized[i] = p.name
	}

	if dr.validateLoadOrder(optimized) {
		return optimized
	}

	// If optimization breaks dependencies, return original order
	dr.logger.Debug("optimization would break dependencies, using original order")
	return baseOrder
}

// validateLoadOrder checks if a load order respects all dependencies
func (dr *DependencyResolver) validateLoadOrder(order []string) bool {
	position := make(map[string]int)
	for i, name := range order {
		position[name] = i
	}

	for name, info := range dr.plugins {
		namePos, exists := position[name]
		if !exists {
			continue
		}

		for _, dep := range info.Dependencies {
			if dep.Optional {
				continue
			}

			depPos, depExists := position[dep.Name]
			if !depExists {
				continue
			}

			// Check if dependency comes before the plugin (unless LoadBefore is set)
			if !dep.LoadBefore && depPos > namePos {
				return false
			}
			if dep.LoadBefore && depPos < namePos {
				return false
			}
		}
	}

	return true
}

// GetLoadOrder returns the resolved load order (empty if not yet resolved)
func (dr *DependencyResolver) GetLoadOrder() []string {
	dr.mu.RLock()
	defer dr.mu.RUnlock()

	return append([]string{}, dr.resolved...)
}

// GetPluginDependencies returns the dependencies for a specific plugin
func (dr *DependencyResolver) GetPluginDependencies(pluginName string) ([]PluginDependency, error) {
	dr.mu.RLock()
	defer dr.mu.RUnlock()

	info, exists := dr.plugins[pluginName]
	if !exists {
		return nil, errors.NewNotFound("plugin", pluginName).
			WithModule("plugin").
			WithOperation("DependencyResolver.GetPluginDependencies")
	}

	return append([]PluginDependency{}, info.Dependencies...), nil
}

// ValidateVersionCompatibility checks if two plugin versions are compatible
func ValidateVersionCompatibility(plugin1, version1, plugin2, version2 string) error {
	v1, err := semver.NewVersion(version1)
	if err != nil {
		return errors.WrapInternal(err, "invalid plugin version").
			WithContext("version", version1).
			WithContext("plugin", plugin1).
			WithModule("plugin").
			WithOperation("ValidateVersionCompatibility")
	}

	v2, err := semver.NewVersion(version2)
	if err != nil {
		return errors.WrapInternal(err, "invalid plugin version").
			WithContext("version", version2).
			WithContext("plugin", plugin2).
			WithModule("plugin").
			WithOperation("ValidateVersionCompatibility")
	}

	// Check major version compatibility (semantic versioning)
	if v1.Major() != v2.Major() {
		return errors.NewInvalidInput("version compatibility", "major version mismatch").
			WithContext("plugin1", plugin1).
			WithContext("version1", version1).
			WithContext("plugin2", plugin2).
			WithContext("version2", version2).
			WithModule("plugin").
			WithOperation("ValidateVersionCompatibility")
	}

	return nil
}

// ParseVersionConstraint parses and validates a version constraint string
func ParseVersionConstraint(constraint string) (*semver.Constraints, error) {
	// Handle common constraint patterns
	constraint = strings.TrimSpace(constraint)

	// If no operator, assume exact match
	if !strings.ContainsAny(constraint, "<>=^~") {
		constraint = "=" + constraint
	}

	return semver.NewConstraint(constraint)
}
