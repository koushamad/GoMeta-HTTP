package plugin

import (
	"context"
	"sync"
	"time"

	"github.com/kousha/gometa/errors"
)

// EnhancedClient wraps a Plugin with health checking and monitoring capabilities.
// It provides automatic health checking, error recovery, and detailed metrics.
type EnhancedClient struct {
	mu sync.RWMutex

	// plugin is the underlying plugin RPC client
	plugin Plugin

	// process is the plugin process manager (if available)
	process *PluginProcess

	// healthMonitor tracks health over time
	healthMonitor *HealthMonitor

	// healthChecker performs health checks
	healthChecker *HealthChecker

	// autoRestart enables automatic restart on health check failures
	autoRestart bool

	// maxRestarts limits the number of automatic restarts
	maxRestarts int

	// restartCount tracks how many times the plugin has been restarted
	restartCount int

	// lastHealthCheck is the most recent health status
	lastHealthCheck *HealthStatus

	// errorCount tracks consecutive errors
	errorCount int

	// maxErrors is the threshold for marking plugin unhealthy
	maxErrors int
}

// EnhancedClientConfig configures an enhanced client
type EnhancedClientConfig struct {
	// Plugin is the underlying plugin RPC client
	Plugin Plugin

	// Process is the plugin process manager (optional)
	Process *PluginProcess

	// HealthCheckInterval is how often to check health (0 = disabled)
	HealthCheckInterval time.Duration

	// HealthCheckTimeout is the health check timeout
	HealthCheckTimeout time.Duration

	// AutoRestart enables automatic restart on failures
	AutoRestart bool

	// MaxRestarts limits automatic restarts (0 = unlimited)
	MaxRestarts int

	// MaxErrors is the consecutive error threshold
	MaxErrors int
}

// DefaultEnhancedClientConfig returns sensible defaults
func DefaultEnhancedClientConfig(plugin Plugin) *EnhancedClientConfig {
	return &EnhancedClientConfig{
		Plugin:              plugin,
		HealthCheckInterval: 30 * time.Second,
		HealthCheckTimeout:  5 * time.Second,
		AutoRestart:         false,
		MaxRestarts:         3,
		MaxErrors:           5,
	}
}

// NewEnhancedClient creates a new enhanced client with health monitoring
func NewEnhancedClient(cfg *EnhancedClientConfig) *EnhancedClient {
	if cfg == nil {
		cfg = DefaultEnhancedClientConfig(nil)
	}

	ec := &EnhancedClient{
		plugin:       cfg.Plugin,
		process:      cfg.Process,
		autoRestart:  cfg.AutoRestart,
		maxRestarts:  cfg.MaxRestarts,
		maxErrors:    cfg.MaxErrors,
		restartCount: 0,
		errorCount:   0,
	}

	// Set up health checking if interval is configured
	if cfg.HealthCheckInterval > 0 {
		ec.healthChecker = NewHealthChecker(cfg.HealthCheckInterval, cfg.HealthCheckTimeout)

		// Get plugin name for monitor
		pluginName := "unknown"
		if cfg.Plugin != nil {
			metadata := cfg.Plugin.Metadata()
			if metadata != nil {
				pluginName = metadata.Name
			}
		}
		ec.healthMonitor = NewHealthMonitor(pluginName)
	}

	return ec
}

// Init initializes the plugin with configuration
func (ec *EnhancedClient) Init(config *PluginConfig) error {
	ec.mu.Lock()
	defer ec.mu.Unlock()

	if ec.plugin == nil {
		return errors.NewInternal("plugin is not initialized").WithModule("plugin").WithOperation("EnhancedClient.Init")
	}

	err := ec.plugin.Init(config)
	if err != nil {
		ec.recordError()
		return errors.WrapInternal(err, "plugin initialization failed").WithModule("plugin").WithOperation("EnhancedClient.Init")
	}

	ec.resetErrorCount()
	return nil
}

// Execute performs the plugin's main operation with health monitoring
func (ec *EnhancedClient) Execute(ctx context.Context, input *PluginInput) (*PluginOutput, error) {
	ec.mu.RLock()
	plugin := ec.plugin
	ec.mu.RUnlock()

	if plugin == nil {
		return nil, errors.NewInternal("plugin is not initialized").WithModule("plugin").WithOperation("EnhancedClient.Execute")
	}

	// Perform health check before execution if configured
	if ec.healthChecker != nil {
		if err := ec.performHealthCheck(); err != nil {
			// Try to restart if auto-restart is enabled
			if ec.autoRestart && ec.process != nil {
				if err := ec.tryRestart(); err != nil {
					return CreateErrorOutputFromError(
						errors.WrapInternal(err, "plugin unhealthy and restart failed").WithModule("plugin").WithOperation("EnhancedClient.Execute"),
						NewExecutionMetrics(),
					), err
				}
				// Retry execution after restart
				plugin = ec.plugin
			} else {
				return CreateErrorOutputFromError(
					errors.WrapInternal(err, "plugin health check failed").WithModule("plugin").WithOperation("EnhancedClient.Execute"),
					NewExecutionMetrics(),
				), err
			}
		}
	}

	// Execute with timeout from context
	output, err := plugin.Execute(ctx, input)
	if err != nil {
		ec.recordError()
		return CreateErrorOutputFromError(err, NewExecutionMetrics()), err
	}

	ec.resetErrorCount()
	return output, nil
}

// Capabilities returns the plugin's capabilities
func (ec *EnhancedClient) Capabilities() *PluginCapabilities {
	ec.mu.RLock()
	defer ec.mu.RUnlock()

	if ec.plugin == nil {
		return NewPluginCapabilities()
	}

	return ec.plugin.Capabilities()
}

// ProtocolVersion returns the plugin's protocol version
func (ec *EnhancedClient) ProtocolVersion() int {
	ec.mu.RLock()
	defer ec.mu.RUnlock()

	if ec.plugin == nil {
		return CurrentProtocolVersion
	}

	return ec.plugin.ProtocolVersion()
}

// Metadata returns the plugin's metadata
func (ec *EnhancedClient) Metadata() *PluginMetadata {
	ec.mu.RLock()
	defer ec.mu.RUnlock()

	if ec.plugin == nil {
		return &PluginMetadata{}
	}

	return ec.plugin.Metadata()
}

// Shutdown shuts down the plugin gracefully
func (ec *EnhancedClient) Shutdown() error {
	ec.mu.Lock()
	defer ec.mu.Unlock()

	if ec.plugin == nil {
		return nil
	}

	err := ec.plugin.Shutdown()
	if err != nil {
		return errors.WrapInternal(err, "plugin shutdown failed").WithModule("plugin").WithOperation("EnhancedClient.Shutdown")
	}

	return nil
}

// PerformHealthCheck performs an immediate health check
func (ec *EnhancedClient) PerformHealthCheck() (*HealthStatus, error) {
	ec.mu.RLock()
	plugin := ec.plugin
	checker := ec.healthChecker
	ec.mu.RUnlock()

	if plugin == nil {
		return &HealthStatus{
			Healthy:   false,
			Timestamp: time.Now(),
			Error:     errors.NewInternal("plugin is not initialized").WithModule("plugin").WithOperation("EnhancedClient.Execute"),
		}, errors.NewInternal("plugin is not initialized").WithModule("plugin").WithOperation("EnhancedClient.Execute")
	}

	if checker == nil {
		checker = NewHealthChecker(30*time.Second, 5*time.Second)
	}

	status, err := checker.CheckPlugin(plugin)

	ec.mu.Lock()
	ec.lastHealthCheck = status
	if ec.healthMonitor != nil {
		ec.healthMonitor.RecordCheck(status)
	}
	ec.mu.Unlock()

	return status, err
}

// performHealthCheck is internal health check with error tracking
func (ec *EnhancedClient) performHealthCheck() error {
	status, err := ec.PerformHealthCheck()
	if err != nil || !status.Healthy {
		ec.recordError()
		if err != nil {
			return err
		}
		return status.Error
	}

	ec.resetErrorCount()
	return nil
}

// GetHealthReport returns the health monitoring report
func (ec *EnhancedClient) GetHealthReport() *HealthReport {
	ec.mu.RLock()
	defer ec.mu.RUnlock()

	if ec.healthMonitor == nil {
		return nil
	}

	return ec.healthMonitor.GetReport()
}

// GetLastHealthCheck returns the most recent health check result
func (ec *EnhancedClient) GetLastHealthCheck() *HealthStatus {
	ec.mu.RLock()
	defer ec.mu.RUnlock()
	return ec.lastHealthCheck
}

// IsHealthy returns true if the plugin is currently healthy
func (ec *EnhancedClient) IsHealthy() bool {
	ec.mu.RLock()
	defer ec.mu.RUnlock()

	if ec.lastHealthCheck == nil {
		return true // Assume healthy until proven otherwise
	}

	return ec.lastHealthCheck.Healthy
}

// GetErrorCount returns the current consecutive error count
func (ec *EnhancedClient) GetErrorCount() int {
	ec.mu.RLock()
	defer ec.mu.RUnlock()
	return ec.errorCount
}

// GetRestartCount returns how many times the plugin has been restarted
func (ec *EnhancedClient) GetRestartCount() int {
	ec.mu.RLock()
	defer ec.mu.RUnlock()
	return ec.restartCount
}

// recordError increments the consecutive error counter
func (ec *EnhancedClient) recordError() {
	ec.errorCount++
}

// resetErrorCount resets the consecutive error counter
func (ec *EnhancedClient) resetErrorCount() {
	ec.errorCount = 0
}

// tryRestart attempts to restart the plugin process
func (ec *EnhancedClient) tryRestart() error {
	ec.mu.Lock()
	defer ec.mu.Unlock()

	if ec.process == nil {
		return errors.NewInternal("plugin process not available for restart").WithModule("plugin").WithOperation("EnhancedClient.Restart")
	}

	if ec.maxRestarts > 0 && ec.restartCount >= ec.maxRestarts {
		return errors.NewInvalidInput("restart attempt", "max restart limit reached").WithContext("max_restarts", ec.maxRestarts).WithModule("plugin").WithOperation("EnhancedClient.Restart")
	}

	err := ec.process.Restart()
	if err != nil {
		return errors.WrapInternal(err, "plugin restart failed").WithModule("plugin").WithOperation("EnhancedClient.Restart")
	}

	// Update plugin reference after restart
	ec.plugin = ec.process.GetPlugin()
	ec.restartCount++
	ec.errorCount = 0

	return nil
}

// SetAutoRestart enables or disables automatic restart
func (ec *EnhancedClient) SetAutoRestart(enabled bool) {
	ec.mu.Lock()
	defer ec.mu.Unlock()
	ec.autoRestart = enabled
}

// GetAutoRestart returns whether automatic restart is enabled
func (ec *EnhancedClient) GetAutoRestart() bool {
	ec.mu.RLock()
	defer ec.mu.RUnlock()
	return ec.autoRestart
}
