package plugin

import (
	"context"
	"os/exec"
	"sync"
	"time"

	goplug "github.com/hashicorp/go-plugin"
	"github.com/kousha/gometa/errors"
)

// PluginProcess manages a single plugin process lifecycle.
// It handles starting, monitoring, health checking, restarting, and stopping
// a plugin that runs in a separate process via RPC.
type PluginProcess struct {
	mu sync.RWMutex

	// path is the absolute path to the plugin executable
	path string

	// config is the plugin configuration
	config *PluginConfig

	// client is the go-plugin client managing the RPC connection
	client *goplug.Client

	// plugin is the RPC client interface to the plugin
	plugin Plugin

	// cmd is the underlying process command
	cmd *exec.Cmd

	// state tracks the current process state
	state PluginState

	// started is when the process was started
	started time.Time

	// healthy indicates if the plugin passed recent health check
	healthy bool

	// lastHealth is when the last health check occurred
	lastHealth time.Time

	// lastError stores the most recent error
	lastError error

	// healthChecker performs periodic health checks
	healthChecker *HealthChecker

	// stopChan signals the process to stop monitoring
	stopChan chan struct{}

	// doneChan signals when monitoring has stopped
	doneChan chan struct{}
}

// PluginProcessConfig holds configuration for starting a plugin process
type PluginProcessConfig struct {
	// Path is the absolute path to the plugin executable
	Path string

	// PluginConfig is the plugin initialization configuration
	PluginConfig *PluginConfig

	// HealthCheckInterval is how often to check plugin health
	// Zero disables health checking
	HealthCheckInterval time.Duration

	// HealthCheckTimeout is the timeout for health checks
	HealthCheckTimeout time.Duration

	// StartupTimeout is the maximum time to wait for plugin to start
	StartupTimeout time.Duration
}

// DefaultPluginProcessConfig returns sensible defaults for plugin processes
func DefaultPluginProcessConfig(path string, config *PluginConfig) *PluginProcessConfig {
	return &PluginProcessConfig{
		Path:                path,
		PluginConfig:        config,
		HealthCheckInterval: 30 * time.Second,
		HealthCheckTimeout:  5 * time.Second,
		StartupTimeout:      30 * time.Second,
	}
}

// StartPlugin starts a new plugin process and establishes RPC connection.
// It waits for the plugin to initialize successfully before returning.
func StartPlugin(cfg *PluginProcessConfig) (*PluginProcess, error) {
	if cfg == nil {
		return nil, errors.NewInvalidInput("plugin process config", "cannot be nil").
			WithModule("plugin").
			WithOperation("StartPlugin")
	}
	if cfg.Path == "" {
		return nil, errors.NewInvalidInput("plugin path", "cannot be empty").
			WithModule("plugin").
			WithOperation("StartPlugin")
	}
	if cfg.PluginConfig == nil {
		return nil, errors.NewInvalidInput("plugin config", "cannot be nil").
			WithModule("plugin").
			WithOperation("StartPlugin")
	}

	// Validate plugin config
	if err := cfg.PluginConfig.ValidateConfig(); err != nil {
		return nil, errors.WrapInternal(err, "invalid plugin config").
			WithContext("path", cfg.Path).
			WithModule("plugin").
			WithOperation("StartPlugin")
	}

	pp := &PluginProcess{
		path:     cfg.Path,
		config:   cfg.PluginConfig,
		state:    PluginStateLoading,
		stopChan: make(chan struct{}),
		doneChan: make(chan struct{}),
	}

	// Create go-plugin client
	client := goplug.NewClient(&goplug.ClientConfig{
		HandshakeConfig: HandshakeConfig,
		Plugins:         PluginMap,
		Cmd:             exec.Command(cfg.Path),
		AllowedProtocols: []goplug.Protocol{
			goplug.ProtocolNetRPC,
		},
	})

	pp.mu.Lock()
	pp.client = client
	pp.mu.Unlock()

	// Start the plugin with timeout
	ctx, cancel := context.WithTimeout(context.Background(), cfg.StartupTimeout)
	defer cancel()

	done := make(chan error, 1)
	go func() {
		plugin, err := NewPluginClient(client)
		if err != nil {
			done <- errors.WrapInternal(err, "failed to create plugin client").
				WithContext("path", cfg.Path).
				WithModule("plugin").
				WithOperation("StartPlugin")
			return
		}

		pp.mu.Lock()
		pp.plugin = plugin
		pp.state = PluginStateLoaded
		pp.mu.Unlock()

		// Initialize the plugin
		if err := plugin.Init(cfg.PluginConfig); err != nil {
			done <- errors.WrapInternal(err, "plugin initialization failed").
				WithContext("path", cfg.Path).
				WithModule("plugin").
				WithOperation("StartPlugin")
			return
		}

		pp.mu.Lock()
		pp.state = PluginStateRunning
		pp.started = time.Now()
		pp.healthy = true
		pp.lastHealth = time.Now()
		pp.mu.Unlock()

		done <- nil
	}()

	select {
	case err := <-done:
		if err != nil {
			client.Kill()
			pp.mu.Lock()
			pp.state = PluginStateError
			pp.lastError = err
			pp.mu.Unlock()
			return nil, err
		}
	case <-ctx.Done():
		client.Kill()
		timeoutErr := errors.NewInternal("plugin startup timeout").
			WithContext("path", cfg.Path).
			WithContext("timeout", cfg.StartupTimeout.String()).
			WithModule("plugin").
			WithOperation("StartPlugin")
		pp.mu.Lock()
		pp.state = PluginStateError
		pp.lastError = timeoutErr
		pp.mu.Unlock()
		return nil, timeoutErr
	}

	// Set up health checker if configured
	if cfg.HealthCheckInterval > 0 {
		pp.healthChecker = NewHealthChecker(cfg.HealthCheckInterval, cfg.HealthCheckTimeout)
		go pp.monitorHealth()
	}

	return pp, nil
}

// monitorHealth runs periodic health checks in a background goroutine
func (pp *PluginProcess) monitorHealth() {
	defer close(pp.doneChan)

	ticker := time.NewTicker(pp.healthChecker.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			status, err := pp.healthChecker.CheckPlugin(pp.plugin)
			pp.mu.Lock()
			pp.lastHealth = time.Now()
			if err != nil {
				pp.healthy = false
				pp.lastError = err
				if pp.state == PluginStateRunning {
					pp.state = PluginStateError
				}
			} else {
				pp.healthy = status.Healthy
				if !status.Healthy {
					pp.lastError = status.Error
					if pp.state == PluginStateRunning {
						pp.state = PluginStateError
					}
				}
			}
			pp.mu.Unlock()

		case <-pp.stopChan:
			return
		}
	}
}

// HealthCheck performs an immediate health check on the plugin.
// Returns nil if healthy, error otherwise.
func (pp *PluginProcess) HealthCheck() error {
	pp.mu.RLock()
	plugin := pp.plugin
	path := pp.path
	pp.mu.RUnlock()

	if plugin == nil {
		return errors.NewInternal("plugin not initialized").
			WithContext("path", path).
			WithModule("plugin").
			WithOperation("HealthCheck")
	}

	// Use health checker if available, otherwise just check protocol version
	if pp.healthChecker != nil {
		status, err := pp.healthChecker.CheckPlugin(plugin)
		if err != nil {
			return err
		}
		if !status.Healthy {
			return status.Error
		}
		return nil
	}

	// Simple health check: verify plugin responds to RPC
	version := plugin.ProtocolVersion()
	if !IsVersionSupported(version) {
		return errors.NewInvalidInput("protocol version", "unsupported protocol version").
			WithContext("version", version).
			WithContext("path", path).
			WithModule("plugin").
			WithOperation("HealthCheck")
	}

	return nil
}

// Restart stops the current plugin process and starts a new one.
// The new process will use the same configuration as the original.
func (pp *PluginProcess) Restart() error {
	pp.mu.Lock()
	path := pp.path
	config := pp.config
	healthChecker := pp.healthChecker
	pp.mu.Unlock()

	// Stop current process
	if err := pp.Stop(); err != nil {
		return errors.WrapInternal(err, "failed to stop plugin").
			WithContext("path", path).
			WithModule("plugin").
			WithOperation("Restart")
	}

	// Create new process config
	cfg := &PluginProcessConfig{
		Path:           path,
		PluginConfig:   config,
		StartupTimeout: 30 * time.Second,
	}

	if healthChecker != nil {
		cfg.HealthCheckInterval = healthChecker.interval
		cfg.HealthCheckTimeout = healthChecker.timeout
	}

	// Start new process
	newProcess, err := StartPlugin(cfg)
	if err != nil {
		return errors.WrapInternal(err, "failed to restart plugin").
			WithContext("path", path).
			WithModule("plugin").
			WithOperation("Restart")
	}

	// Replace current process with new one
	pp.mu.Lock()
	pp.client = newProcess.client
	pp.plugin = newProcess.plugin
	pp.cmd = newProcess.cmd
	pp.state = newProcess.state
	pp.started = newProcess.started
	pp.healthy = newProcess.healthy
	pp.lastHealth = newProcess.lastHealth
	pp.lastError = nil
	pp.stopChan = newProcess.stopChan
	pp.doneChan = newProcess.doneChan
	pp.healthChecker = newProcess.healthChecker
	pp.mu.Unlock()

	return nil
}

// Stop gracefully shuts down the plugin process.
// It calls the plugin's Shutdown method and then kills the process.
func (pp *PluginProcess) Stop() error {
	pp.mu.Lock()
	if pp.state == PluginStateStopped {
		pp.mu.Unlock()
		return nil
	}

	// Signal health monitoring to stop
	close(pp.stopChan)

	plugin := pp.plugin
	client := pp.client
	pp.state = PluginStateStopped
	pp.mu.Unlock()

	// Wait for health monitoring to finish
	if pp.healthChecker != nil {
		select {
		case <-pp.doneChan:
		case <-time.After(5 * time.Second):
			// Continue anyway if health monitoring doesn't stop
		}
	}

	// Try graceful shutdown first
	if plugin != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		done := make(chan error, 1)
		go func() {
			done <- plugin.Shutdown()
		}()

		select {
		case err := <-done:
			if err != nil {
				// Log but don't fail on shutdown error
				pp.mu.Lock()
				pp.lastError = errors.WrapInternal(err, "shutdown error").
					WithContext("path", pp.path).
					WithModule("plugin").
					WithOperation("Stop")
				pp.mu.Unlock()
			}
		case <-ctx.Done():
			// Shutdown timed out, will kill below
			pp.mu.Lock()
			pp.lastError = errors.NewInternal("shutdown timeout").
				WithContext("path", pp.path).
				WithModule("plugin").
				WithOperation("Stop")
			pp.mu.Unlock()
		}
	}

	// Kill the process
	if client != nil {
		client.Kill()
	}

	return nil
}

// GetPlugin returns the Plugin interface for RPC communication
func (pp *PluginProcess) GetPlugin() Plugin {
	pp.mu.RLock()
	defer pp.mu.RUnlock()
	return pp.plugin
}

// GetState returns the current process state
func (pp *PluginProcess) GetState() PluginState {
	pp.mu.RLock()
	defer pp.mu.RUnlock()
	return pp.state
}

// IsHealthy returns true if the plugin is healthy
func (pp *PluginProcess) IsHealthy() bool {
	pp.mu.RLock()
	defer pp.mu.RUnlock()
	return pp.healthy && pp.state == PluginStateRunning
}

// GetLastError returns the most recent error
func (pp *PluginProcess) GetLastError() error {
	pp.mu.RLock()
	defer pp.mu.RUnlock()
	return pp.lastError
}

// GetStartTime returns when the plugin process started
func (pp *PluginProcess) GetStartTime() time.Time {
	pp.mu.RLock()
	defer pp.mu.RUnlock()
	return pp.started
}

// GetLastHealthCheck returns when the last health check occurred
func (pp *PluginProcess) GetLastHealthCheck() time.Time {
	pp.mu.RLock()
	defer pp.mu.RUnlock()
	return pp.lastHealth
}

// GetUptime returns how long the plugin has been running
func (pp *PluginProcess) GetUptime() time.Duration {
	pp.mu.RLock()
	defer pp.mu.RUnlock()
	if pp.started.IsZero() {
		return 0
	}
	return time.Since(pp.started)
}

// GetConfig returns the plugin configuration
func (pp *PluginProcess) GetConfig() *PluginConfig {
	pp.mu.RLock()
	defer pp.mu.RUnlock()
	return pp.config
}

// GetPath returns the plugin executable path
func (pp *PluginProcess) GetPath() string {
	pp.mu.RLock()
	defer pp.mu.RUnlock()
	return pp.path
}
