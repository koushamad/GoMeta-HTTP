package manager

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"
)

// LifecycleConfig configures lifecycle management behavior
type LifecycleConfig struct {
	// Timeout configurations
	InitTimeout     time.Duration
	StartTimeout    time.Duration
	StopTimeout     time.Duration
	DestroyTimeout  time.Duration
	HealthTimeout   time.Duration

	// Health check configurations
	HealthInterval    time.Duration
	HealthMaxFailures int

	// Shutdown configurations
	GracefulShutdownTimeout time.Duration
	ForceKillTimeout        time.Duration

	// Resource limits
	MaxMemoryMB     int64
	MaxCPUPercent   float64
	MaxFileHandles  int
	MaxConnections  int

	// Event configurations
	EnableEvents    bool
	EventBufferSize int
	EventWorkers    int
	AsyncEvents     bool
}

// DefaultLifecycleConfig returns default lifecycle configuration
func DefaultLifecycleConfig() *LifecycleConfig {
	return &LifecycleConfig{
		InitTimeout:     30 * time.Second,
		StartTimeout:    60 * time.Second,
		StopTimeout:     30 * time.Second,
		DestroyTimeout:  10 * time.Second,
		HealthTimeout:   5 * time.Second,

		HealthInterval:    30 * time.Second,
		HealthMaxFailures: 3,

		GracefulShutdownTimeout: 30 * time.Second,
		ForceKillTimeout:        5 * time.Second,

		MaxMemoryMB:     1024, // 1GB
		MaxCPUPercent:   80.0,
		MaxFileHandles:  1000,
		MaxConnections:  100,

		EnableEvents:    true,
		EventBufferSize: 1000,
		EventWorkers:    4,
		AsyncEvents:     true,
	}
}

// ResourceTracker tracks resource usage for plugins
type ResourceTracker struct {
	mu        sync.RWMutex
	resources map[string]*ResourceUsage
	limits    *ResourceLimits
}

// ResourceUsage represents current resource usage
type ResourceUsage struct {
	MemoryBytes   int64
	CPUPercent    float64
	FileHandles   int
	Connections   int
	AllocatedAt   time.Time
	LastUpdated   time.Time
	Resources     map[string]interface{} // Custom resources
}

// ResourceLimits defines resource limits
type ResourceLimits struct {
	MaxMemoryBytes int64
	MaxCPUPercent  float64
	MaxFileHandles int
	MaxConnections int
}

// NewResourceTracker creates a new resource tracker
func NewResourceTracker(config *LifecycleConfig) *ResourceTracker {
	return &ResourceTracker{
		resources: make(map[string]*ResourceUsage),
		limits: &ResourceLimits{
			MaxMemoryBytes: config.MaxMemoryMB * 1024 * 1024,
			MaxCPUPercent:  config.MaxCPUPercent,
			MaxFileHandles: config.MaxFileHandles,
			MaxConnections: config.MaxConnections,
		},
	}
}

// AllocateResources allocates resources for a plugin
func (rt *ResourceTracker) AllocateResources(plugin string) error {
	rt.mu.Lock()
	defer rt.mu.Unlock()

	if _, exists := rt.resources[plugin]; exists {
		return fmt.Errorf("resources already allocated for plugin %s", plugin)
	}

	rt.resources[plugin] = &ResourceUsage{
		AllocatedAt:  time.Now(),
		LastUpdated:  time.Now(),
		Resources:    make(map[string]interface{}),
	}

	return nil
}

// ReleaseResources releases resources for a plugin
func (rt *ResourceTracker) ReleaseResources(plugin string) error {
	rt.mu.Lock()
	defer rt.mu.Unlock()

	if _, exists := rt.resources[plugin]; !exists {
		return fmt.Errorf("no resources allocated for plugin %s", plugin)
	}

	delete(rt.resources, plugin)
	return nil
}

// UpdateUsage updates resource usage for a plugin
func (rt *ResourceTracker) UpdateUsage(plugin string, usage *ResourceUsage) error {
	rt.mu.Lock()
	defer rt.mu.Unlock()

	current, exists := rt.resources[plugin]
	if !exists {
		return fmt.Errorf("no resources allocated for plugin %s", plugin)
	}

	// Check limits
	if usage.MemoryBytes > rt.limits.MaxMemoryBytes {
		return fmt.Errorf("memory usage %d exceeds limit %d", usage.MemoryBytes, rt.limits.MaxMemoryBytes)
	}
	if usage.CPUPercent > rt.limits.MaxCPUPercent {
		return fmt.Errorf("CPU usage %.2f%% exceeds limit %.2f%%", usage.CPUPercent, rt.limits.MaxCPUPercent)
	}
	if usage.FileHandles > rt.limits.MaxFileHandles {
		return fmt.Errorf("file handles %d exceeds limit %d", usage.FileHandles, rt.limits.MaxFileHandles)
	}
	if usage.Connections > rt.limits.MaxConnections {
		return fmt.Errorf("connections %d exceeds limit %d", usage.Connections, rt.limits.MaxConnections)
	}

	// Update usage
	current.MemoryBytes = usage.MemoryBytes
	current.CPUPercent = usage.CPUPercent
	current.FileHandles = usage.FileHandles
	current.Connections = usage.Connections
	current.LastUpdated = time.Now()

	return nil
}

// GetUsage returns current resource usage for a plugin
func (rt *ResourceTracker) GetUsage(plugin string) (*ResourceUsage, error) {
	rt.mu.RLock()
	defer rt.mu.RUnlock()

	usage, exists := rt.resources[plugin]
	if !exists {
		return nil, fmt.Errorf("no resources allocated for plugin %s", plugin)
	}

	// Return a copy to prevent external modification
	copy := &ResourceUsage{
		MemoryBytes:   usage.MemoryBytes,
		CPUPercent:    usage.CPUPercent,
		FileHandles:   usage.FileHandles,
		Connections:   usage.Connections,
		AllocatedAt:   usage.AllocatedAt,
		LastUpdated:   usage.LastUpdated,
		Resources:     make(map[string]interface{}),
	}

	for k, v := range usage.Resources {
		copy.Resources[k] = v
	}

	return copy, nil
}

// CheckLimits checks if a plugin is within resource limits
func (rt *ResourceTracker) CheckLimits(plugin string) error {
	rt.mu.RLock()
	defer rt.mu.RUnlock()

	usage, exists := rt.resources[plugin]
	if !exists {
		return fmt.Errorf("no resources allocated for plugin %s", plugin)
	}

	if usage.MemoryBytes > rt.limits.MaxMemoryBytes {
		return fmt.Errorf("memory usage exceeds limit")
	}
	if usage.CPUPercent > rt.limits.MaxCPUPercent {
		return fmt.Errorf("CPU usage exceeds limit")
	}
	if usage.FileHandles > rt.limits.MaxFileHandles {
		return fmt.Errorf("file handles exceed limit")
	}
	if usage.Connections > rt.limits.MaxConnections {
		return fmt.Errorf("connections exceed limit")
	}

	return nil
}

// GetStats returns resource tracker statistics
func (rt *ResourceTracker) GetStats() map[string]interface{} {
	rt.mu.RLock()
	defer rt.mu.RUnlock()

	stats := map[string]interface{}{
		"tracked_plugins": len(rt.resources),
		"limits": map[string]interface{}{
			"max_memory_mb":     rt.limits.MaxMemoryBytes / (1024 * 1024),
			"max_cpu_percent":   rt.limits.MaxCPUPercent,
			"max_file_handles":  rt.limits.MaxFileHandles,
			"max_connections":   rt.limits.MaxConnections,
		},
	}

	// Calculate total resource usage
	var totalMemory int64
	var totalCPU float64
	var totalHandles int
	var totalConnections int

	pluginUsage := make(map[string]map[string]interface{})
	for name, usage := range rt.resources {
		totalMemory += usage.MemoryBytes
		totalCPU += usage.CPUPercent
		totalHandles += usage.FileHandles
		totalConnections += usage.Connections

		pluginUsage[name] = map[string]interface{}{
			"memory_mb":    usage.MemoryBytes / (1024 * 1024),
			"cpu_percent":  usage.CPUPercent,
			"file_handles": usage.FileHandles,
			"connections":  usage.Connections,
			"allocated_at": usage.AllocatedAt,
			"last_updated": usage.LastUpdated,
		}
	}

	stats["total_usage"] = map[string]interface{}{
		"memory_mb":    totalMemory / (1024 * 1024),
		"cpu_percent":  totalCPU,
		"file_handles": totalHandles,
		"connections":  totalConnections,
	}
	stats["plugin_usage"] = pluginUsage

	return stats
}

// EnhancedLifecycleManager extends LifecycleManager with events and resource tracking
type EnhancedLifecycleManager struct {
	*LifecycleManager
	config          *LifecycleConfig
	eventBus        *LifecycleEventBus
	hookManager     *LifecycleHookManager
	resourceTracker *ResourceTracker
}

// NewEnhancedLifecycleManager creates an enhanced lifecycle manager
func NewEnhancedLifecycleManager(registry *Registry, stateMachine *StateMachine, errorHandler *ErrorHandler, config *LifecycleConfig) *EnhancedLifecycleManager {
	if config == nil {
		config = DefaultLifecycleConfig()
	}

	base := NewLifecycleManager(registry, stateMachine, errorHandler)

	elm := &EnhancedLifecycleManager{
		LifecycleManager: base,
		config:           config,
		hookManager:      NewLifecycleHookManager(),
		resourceTracker:  NewResourceTracker(config),
	}

	if config.EnableEvents {
		elm.eventBus = NewLifecycleEventBus(config.AsyncEvents, config.EventBufferSize, config.EventWorkers)
	}

	return elm
}

// StartWithTimeout starts a plugin with configured timeout
func (elm *EnhancedLifecycleManager) StartWithTimeout(name string) error {
	ctx, cancel := context.WithTimeout(context.Background(), elm.config.StartTimeout)
	defer cancel()

	// Pre-start validation
	if err := elm.hookManager.Validate(name, "start"); err != nil {
		return err
	}

	// Allocate resources
	if err := elm.resourceTracker.AllocateResources(name); err != nil {
		return fmt.Errorf("failed to allocate resources: %w", err)
	}

	// Execute before-start hooks
	metadata := map[string]interface{}{"operation": "start", "timeout": elm.config.StartTimeout}
	if err := elm.hookManager.ExecuteBeforeStart(name, metadata); err != nil {
		// Cleanup on failure (log error but continue with original error)
		if releaseErr := elm.resourceTracker.ReleaseResources(name); releaseErr != nil {
			// Log but don't fail on cleanup error
			_ = releaseErr
		}
		return fmt.Errorf("before-start hooks failed: %w", err)
	}

	// Publish before-start event
	if elm.eventBus != nil {
		elm.eventBus.Publish(LifecycleEvent{
			Type:      EventBeforeStart,
			Plugin:    name,
			Timestamp: time.Now(),
			Metadata:  metadata,
		})
	}

	// Start operation with timeout
	done := make(chan error, 1)
	go func() {
		done <- elm.LifecycleManager.Start(name)
	}()

	select {
	case err := <-done:
		if err != nil {
			// Cleanup on failure (ignore cleanup errors)
			_ = elm.resourceTracker.ReleaseResources(name)

			// Publish start-failed event
			if elm.eventBus != nil {
				elm.eventBus.Publish(LifecycleEvent{
					Type:      EventStartFailed,
					Plugin:    name,
					Timestamp: time.Now(),
					Error:     err,
				})
			}
			return err
		}

		// Execute after-start hooks
		if err := elm.hookManager.ExecuteAfterStart(name, metadata); err != nil {
			// Log but don't fail the operation
			log.Printf("Warning: after-start hooks failed: %v", err)
		}

		// Publish after-start event
		if elm.eventBus != nil {
			elm.eventBus.Publish(LifecycleEvent{
				Type:      EventAfterStart,
				Plugin:    name,
				Timestamp: time.Now(),
				Metadata:  metadata,
			})
		}

		return nil

	case <-ctx.Done():
		// Timeout exceeded (ignore cleanup errors)
		_ = elm.resourceTracker.ReleaseResources(name)
		return fmt.Errorf("start timeout exceeded for plugin %s", name)
	}
}

// StopWithTimeout stops a plugin with configured timeout
func (elm *EnhancedLifecycleManager) StopWithTimeout(name string) error {
	ctx, cancel := context.WithTimeout(context.Background(), elm.config.StopTimeout)
	defer cancel()

	// Pre-stop validation
	if err := elm.hookManager.Validate(name, "stop"); err != nil {
		return err
	}

	// Execute before-stop hooks
	metadata := map[string]interface{}{"operation": "stop", "timeout": elm.config.StopTimeout}
	if err := elm.hookManager.ExecuteBeforeStop(name, metadata); err != nil {
		return fmt.Errorf("before-stop hooks failed: %w", err)
	}

	// Publish before-stop event
	if elm.eventBus != nil {
		elm.eventBus.Publish(LifecycleEvent{
			Type:      EventBeforeStop,
			Plugin:    name,
			Timestamp: time.Now(),
			Metadata:  metadata,
		})
	}

	// Stop operation with timeout
	done := make(chan error, 1)
	go func() {
		done <- elm.LifecycleManager.Stop(name)
	}()

	select {
	case err := <-done:
		// Release resources regardless of error (ignore cleanup errors)
		_ = elm.resourceTracker.ReleaseResources(name)

		if err != nil {
			// Publish stop-failed event
			if elm.eventBus != nil {
				elm.eventBus.Publish(LifecycleEvent{
					Type:      EventStopFailed,
					Plugin:    name,
					Timestamp: time.Now(),
					Error:     err,
				})
			}
			return err
		}

		// Execute after-stop hooks
		if err := elm.hookManager.ExecuteAfterStop(name, metadata); err != nil {
			// Log but don't fail the operation
			log.Printf("Warning: after-stop hooks failed: %v", err)
		}

		// Publish after-stop event
		if elm.eventBus != nil {
			elm.eventBus.Publish(LifecycleEvent{
				Type:      EventAfterStop,
				Plugin:    name,
				Timestamp: time.Now(),
				Metadata:  metadata,
			})
		}

		return nil

	case <-ctx.Done():
		// Force stop on timeout (ignore cleanup errors)
		_ = elm.resourceTracker.ReleaseResources(name)

		// Try force kill
		forceCtx, forceCancel := context.WithTimeout(context.Background(), elm.config.ForceKillTimeout)
		defer forceCancel()

		forceDone := make(chan struct{})
		go func() {
			// Force transition to stopped state
			if entry, err := elm.registry.Get(name); err == nil {
				elm.stateMachine.ForceTransition(entry, StateStopped, "Force stopped due to timeout")
			}
			close(forceDone)
		}()

		select {
		case <-forceDone:
			return fmt.Errorf("stop timeout exceeded, force stopped plugin %s", name)
		case <-forceCtx.Done():
			return fmt.Errorf("force kill timeout exceeded for plugin %s", name)
		}
	}
}

// GracefulShutdown performs a graceful shutdown with resource cleanup
func (elm *EnhancedLifecycleManager) GracefulShutdown() error {
	// Create timeout context
	ctx, cancel := context.WithTimeout(context.Background(), elm.config.GracefulShutdownTimeout)
	defer cancel()

	// Stop event bus from accepting new events
	if elm.eventBus != nil {
		defer elm.eventBus.Shutdown()
	}

	// Execute before-destroy hooks for all plugins
	for _, entry := range elm.registry.List() {
		if err := elm.hookManager.ExecuteBeforeDestroy(entry.Plugin.Name(), nil); err != nil {
			// Log but continue shutdown
			log.Printf("Warning: before-destroy hook failed for %s: %v", entry.Plugin.Name(), err)
		}
	}

	// Shutdown operation with timeout
	done := make(chan error, 1)
	go func() {
		done <- elm.LifecycleManager.Shutdown()
	}()

	select {
	case err := <-done:
		// Execute after-destroy hooks
		for _, entry := range elm.registry.List() {
			if err := elm.hookManager.ExecuteAfterDestroy(entry.Plugin.Name(), nil); err != nil {
				// Log but don't fail
				log.Printf("Warning: after-destroy hook failed for %s: %v", entry.Plugin.Name(), err)
			}

			// Release all resources (ignore cleanup errors)
			_ = elm.resourceTracker.ReleaseResources(entry.Plugin.Name())
		}

		return err

	case <-ctx.Done():
		// Force shutdown on timeout
		return fmt.Errorf("graceful shutdown timeout exceeded")
	}
}

// GetEnhancedStats returns comprehensive statistics
func (elm *EnhancedLifecycleManager) GetEnhancedStats() map[string]interface{} {
	stats := elm.LifecycleManager.GetLifecycleStats()

	// Add resource stats
	stats["resources"] = elm.resourceTracker.GetStats()

	// Add hook stats
	stats["hooks"] = elm.hookManager.GetStats()

	// Add event stats
	if elm.eventBus != nil {
		stats["events"] = elm.eventBus.GetStats()
	}

	// Add config info
	stats["config"] = map[string]interface{}{
		"init_timeout_ms":     elm.config.InitTimeout.Milliseconds(),
		"start_timeout_ms":    elm.config.StartTimeout.Milliseconds(),
		"stop_timeout_ms":     elm.config.StopTimeout.Milliseconds(),
		"destroy_timeout_ms":  elm.config.DestroyTimeout.Milliseconds(),
		"health_timeout_ms":   elm.config.HealthTimeout.Milliseconds(),
		"health_interval_ms":  elm.config.HealthInterval.Milliseconds(),
		"health_max_failures": elm.config.HealthMaxFailures,
	}

	return stats
}