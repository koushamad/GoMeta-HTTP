package events

import (
	"context"
	"fmt"
	"math/rand"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
)

// HookRegistry manages event hook registrations
type HookRegistry struct {
	mu           sync.RWMutex
	hooks        map[string]*HookRegistration // Hook ID -> registration
	patterns     map[string][]*HookRegistration // Pattern -> hooks
	byPriority   []*HookRegistration // Sorted by priority
	byPlugin     map[string][]*HookRegistration // Plugin -> hooks
	stats        *RegistryStats
}

// RegistryStats tracks registry statistics
type RegistryStats struct {
	TotalHooks      atomic.Int64
	ActiveHooks     atomic.Int64
	TotalExecutions atomic.Int64
	TotalErrors     atomic.Int64
	TotalTimeouts   atomic.Int64
}

// NewHookRegistry creates a new hook registry
func NewHookRegistry() *HookRegistry {
	return &HookRegistry{
		hooks:      make(map[string]*HookRegistration),
		patterns:   make(map[string][]*HookRegistration),
		byPlugin:   make(map[string][]*HookRegistration),
		stats:      &RegistryStats{},
	}
}

// Register adds a new hook to the registry
func (r *HookRegistry) Register(registration *HookRegistration) error {
	if err := registration.Validate(); err != nil {
		return fmt.Errorf("invalid registration: %w", err)
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	// Generate ID if not provided
	if registration.ID == "" {
		registration.ID = uuid.New().String()
	}

	// Check for duplicate ID
	if _, exists := r.hooks[registration.ID]; exists {
		return fmt.Errorf("hook with ID %s already exists", registration.ID)
	}

	// Set creation time
	registration.Created = time.Now()

	// Add to maps
	r.hooks[registration.ID] = registration

	// Add to pattern map
	if r.patterns[registration.EventPattern] == nil {
		r.patterns[registration.EventPattern] = make([]*HookRegistration, 0)
	}
	r.patterns[registration.EventPattern] = append(r.patterns[registration.EventPattern], registration)

	// Add to plugin map
	if r.byPlugin[registration.PluginName] == nil {
		r.byPlugin[registration.PluginName] = make([]*HookRegistration, 0)
	}
	r.byPlugin[registration.PluginName] = append(r.byPlugin[registration.PluginName], registration)

	// Add to priority list and sort
	r.byPriority = append(r.byPriority, registration)
	r.sortByPriority()

	// Update stats
	r.stats.TotalHooks.Add(1)
	r.stats.ActiveHooks.Add(1)

	return nil
}

// Unregister removes a hook from the registry
func (r *HookRegistry) Unregister(hookID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	registration, exists := r.hooks[hookID]
	if !exists {
		return fmt.Errorf("hook %s not found", hookID)
	}

	// Remove from all maps
	delete(r.hooks, hookID)

	// Remove from pattern map
	patterns := r.patterns[registration.EventPattern]
	r.removeFromSlice(&patterns, registration)
	r.patterns[registration.EventPattern] = patterns
	if len(r.patterns[registration.EventPattern]) == 0 {
		delete(r.patterns, registration.EventPattern)
	}

	// Remove from plugin map
	plugins := r.byPlugin[registration.PluginName]
	r.removeFromSlice(&plugins, registration)
	r.byPlugin[registration.PluginName] = plugins
	if len(r.byPlugin[registration.PluginName]) == 0 {
		delete(r.byPlugin, registration.PluginName)
	}

	// Remove from priority list
	r.removeFromSlice(&r.byPriority, registration)

	// Update stats
	r.stats.ActiveHooks.Add(-1)

	return nil
}

// GetHook returns a hook by ID
func (r *HookRegistry) GetHook(hookID string) (*HookRegistration, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	hook, exists := r.hooks[hookID]
	return hook, exists
}

// GetHooksForEvent returns all hooks matching an event
func (r *HookRegistry) GetHooksForEvent(eventName string) []*HookRegistration {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var matches []*HookRegistration
	seen := make(map[string]bool)

	// Check each pattern
	for pattern, hooks := range r.patterns {
		if matchesPattern(pattern, eventName) {
			for _, hook := range hooks {
				if !seen[hook.ID] {
					matches = append(matches, hook)
					seen[hook.ID] = true
				}
			}
		}
	}

	// Sort by priority
	sort.Slice(matches, func(i, j int) bool {
		if matches[i].Priority != matches[j].Priority {
			return matches[i].Priority < matches[j].Priority
		}
		// Secondary sort by creation time for stability
		return matches[i].Created.Before(matches[j].Created)
	})

	return matches
}

// GetHooksByPlugin returns all hooks for a plugin
func (r *HookRegistry) GetHooksByPlugin(pluginName string) []*HookRegistration {
	r.mu.RLock()
	defer r.mu.RUnlock()

	hooks := r.byPlugin[pluginName]
	result := make([]*HookRegistration, len(hooks))
	copy(result, hooks)
	return result
}

// GetAllHooks returns all registered hooks
func (r *HookRegistry) GetAllHooks() []*HookRegistration {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]*HookRegistration, len(r.byPriority))
	copy(result, r.byPriority)
	return result
}

// UpdateHookStats updates hook execution statistics
func (r *HookRegistry) UpdateHookStats(hookID string, success bool, duration time.Duration) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if hook, exists := r.hooks[hookID]; exists {
		hook.ExecuteCount++
		hook.LastExecuted = time.Now()

		if !success {
			hook.ErrorCount++
			r.stats.TotalErrors.Add(1)
		}

		r.stats.TotalExecutions.Add(1)
	}
}

// GetStats returns registry statistics
func (r *HookRegistry) GetStats() map[string]interface{} {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return map[string]interface{}{
		"total_hooks":      r.stats.TotalHooks.Load(),
		"active_hooks":     r.stats.ActiveHooks.Load(),
		"total_executions": r.stats.TotalExecutions.Load(),
		"total_errors":     r.stats.TotalErrors.Load(),
		"total_timeouts":   r.stats.TotalTimeouts.Load(),
		"patterns":         len(r.patterns),
		"plugins":          len(r.byPlugin),
	}
}

// ValidateHookDependencies checks for circular dependencies
func (r *HookRegistry) ValidateHookDependencies() error {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Build dependency graph
	dependencies := make(map[string][]string)
	for _, hook := range r.hooks {
		if hook.Metadata != nil {
			if deps, ok := hook.Metadata["depends_on"].([]string); ok {
				dependencies[hook.ID] = deps
			}
		}
	}

	// Check for cycles using DFS
	visited := make(map[string]bool)
	recStack := make(map[string]bool)

	var hasCycle func(string) bool
	hasCycle = func(hookID string) bool {
		visited[hookID] = true
		recStack[hookID] = true

		for _, dep := range dependencies[hookID] {
			if !visited[dep] {
				if hasCycle(dep) {
					return true
				}
			} else if recStack[dep] {
				return true
			}
		}

		recStack[hookID] = false
		return false
	}

	for hookID := range dependencies {
		if !visited[hookID] {
			if hasCycle(hookID) {
				return fmt.Errorf("circular dependency detected involving hook %s", hookID)
			}
		}
	}

	return nil
}

// sortByPriority sorts the priority list
func (r *HookRegistry) sortByPriority() {
	sort.Slice(r.byPriority, func(i, j int) bool {
		if r.byPriority[i].Priority != r.byPriority[j].Priority {
			return r.byPriority[i].Priority < r.byPriority[j].Priority
		}
		return r.byPriority[i].Created.Before(r.byPriority[j].Created)
	})
}

// removeFromSlice removes an item from a slice
func (r *HookRegistry) removeFromSlice(slice *[]*HookRegistration, item *HookRegistration) {
	for i, v := range *slice {
		if v.ID == item.ID {
			*slice = append((*slice)[:i], (*slice)[i+1:]...)
			break
		}
	}
}

// matchesPattern checks if an event name matches a pattern
func matchesPattern(pattern, eventName string) bool {
	// Simple glob matching for now
	// TODO: Implement more sophisticated pattern matching

	// Exact match
	if pattern == eventName {
		return true
	}

	// Wildcard at end (e.g., "plugin.*" matches "plugin.started")
	if strings.HasSuffix(pattern, "*") {
		prefix := strings.TrimSuffix(pattern, "*")
		return strings.HasPrefix(eventName, prefix)
	}

	// Wildcard at beginning (e.g., "*.error" matches "plugin.error")
	if strings.HasPrefix(pattern, "*") {
		suffix := strings.TrimPrefix(pattern, "*")
		return strings.HasSuffix(eventName, suffix)
	}

	// Contains wildcard (e.g., "plugin.*.error")
	if strings.Contains(pattern, "*") {
		parts := strings.Split(pattern, "*")
		if len(parts) == 2 {
			return strings.HasPrefix(eventName, parts[0]) &&
			       strings.HasSuffix(eventName, parts[1])
		}
	}

	return false
}

// HookExecutor handles hook execution with retry and circuit breaker
type HookExecutor struct {
	registry        *HookRegistry
	retryPolicy     *RetryPolicy
	circuitBreakers map[string]*CircuitBreaker
	mu              sync.RWMutex
}

// NewHookExecutor creates a new hook executor
func NewHookExecutor(registry *HookRegistry) *HookExecutor {
	return &HookExecutor{
		registry:        registry,
		retryPolicy:     DefaultRetryPolicy(),
		circuitBreakers: make(map[string]*CircuitBreaker),
	}
}

// ExecuteHook executes a single hook with retry logic
func (he *HookExecutor) ExecuteHook(ctx context.Context, hook *HookRegistration, event Event) error {
	// Check circuit breaker
	if breaker := he.getCircuitBreaker(hook.ID); breaker != nil {
		if breaker.State == CircuitOpen {
			if time.Now().Before(breaker.NextRetry) {
				return fmt.Errorf("circuit breaker open for hook %s", hook.ID)
			}
			// Try half-open
			breaker.State = CircuitHalfOpen
		}
	}

	// Execute with timeout
	var err error
	attempts := 0
	delay := he.retryPolicy.InitialDelay

	for attempts <= he.retryPolicy.MaxAttempts {
		err = he.executeWithTimeout(ctx, hook, event)

		if err == nil {
			he.recordSuccess(hook.ID)
			return nil
		}

		// Check if retryable
		if !isRetryableError(err) {
			break
		}

		attempts++
		if attempts > he.retryPolicy.MaxAttempts {
			break
		}

		// Apply backoff
		if he.retryPolicy.Jitter {
			delay = addJitter(delay)
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
			delay = time.Duration(float64(delay) * he.retryPolicy.Multiplier)
			if delay > he.retryPolicy.MaxDelay {
				delay = he.retryPolicy.MaxDelay
			}
		}
	}

	he.recordFailure(hook.ID)
	return fmt.Errorf("hook execution failed after %d attempts: %w", attempts, err)
}

// executeWithTimeout executes a hook with timeout
func (he *HookExecutor) executeWithTimeout(ctx context.Context, hook *HookRegistration, event Event) error {
	timeout := hook.Timeout
	if timeout == 0 {
		timeout = 5 * time.Second
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	// Run in goroutine to handle timeout
	done := make(chan error, 1)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				done <- fmt.Errorf("hook panic: %v", r)
			}
		}()
		done <- hook.Handler(ctx, event)
	}()

	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		he.registry.stats.TotalTimeouts.Add(1)
		return fmt.Errorf("hook timeout after %v", timeout)
	}
}

// getCircuitBreaker returns the circuit breaker for a hook
func (he *HookExecutor) getCircuitBreaker(hookID string) *CircuitBreaker {
	he.mu.RLock()
	defer he.mu.RUnlock()
	return he.circuitBreakers[hookID]
}

// recordSuccess records a successful hook execution
func (he *HookExecutor) recordSuccess(hookID string) {
	he.mu.Lock()
	defer he.mu.Unlock()

	if breaker, exists := he.circuitBreakers[hookID]; exists {
		breaker.SuccessCount++
		breaker.FailureCount = 0

		if breaker.State == CircuitHalfOpen {
			if breaker.SuccessCount >= breaker.SuccessThreshold {
				breaker.State = CircuitClosed
			}
		}
	}

	he.registry.UpdateHookStats(hookID, true, 0)
}

// recordFailure records a failed hook execution
func (he *HookExecutor) recordFailure(hookID string) {
	he.mu.Lock()
	defer he.mu.Unlock()

	if he.circuitBreakers[hookID] == nil {
		he.circuitBreakers[hookID] = &CircuitBreaker{
			State:            CircuitClosed,
			FailureThreshold: 5,
			SuccessThreshold: 2,
			Timeout:          30 * time.Second,
		}
	}

	breaker := he.circuitBreakers[hookID]
	breaker.FailureCount++
	breaker.LastFailure = time.Now()

	if breaker.FailureCount >= breaker.FailureThreshold {
		breaker.State = CircuitOpen
		breaker.NextRetry = time.Now().Add(breaker.Timeout)
		breaker.SuccessCount = 0
	}

	he.registry.UpdateHookStats(hookID, false, 0)
}

// isRetryableError determines if an error is retryable
func isRetryableError(err error) bool {
	// TODO: Implement more sophisticated error classification
	if err == nil {
		return false
	}

	errStr := err.Error()
	// Check for non-retryable errors
	nonRetryable := []string{
		"invalid",
		"unauthorized",
		"forbidden",
		"not found",
		"bad request",
	}

	for _, nr := range nonRetryable {
		if strings.Contains(strings.ToLower(errStr), nr) {
			return false
		}
	}

	return true
}

// addJitter adds random jitter to a duration
func addJitter(d time.Duration) time.Duration {
	// Add up to 20% jitter
	jitter := time.Duration(float64(d) * 0.2 * (0.5 - rand.Float64()))
	return d + jitter
}