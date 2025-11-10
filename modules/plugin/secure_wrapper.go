package plugin

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/kousha/gometa/errors"
)

// SecurePluginWrapper wraps plugin execution with comprehensive security controls
type SecurePluginWrapper struct {
	pluginID   string
	pluginPath string
	plugin     *Plugin //nolint:unused // Reserved for direct plugin reference
	config     *SecureWrapperConfig

	// Security components
	sandbox       *SecuritySandbox
	isolator      *ProcessIsolator
	limiter       *ResourceLimiter
	networkFilter *NetworkFilter

	// Monitoring
	monitor    *SecurityMonitor
	metrics    *SecurityMetrics
	violations []SecurityViolation

	// State
	running   bool
	startTime time.Time
	mu        sync.RWMutex
}

// SecureWrapperConfig configures the secure plugin wrapper
type SecureWrapperConfig struct {
	// Security Policy
	Policy *SecurityPolicy

	// Isolation Configuration
	IsolationConfig *IsolationConfig

	// Resource Limits
	ResourceConfig *ResourceLimiterConfig

	// Network Configuration
	NetworkConfig *NetworkConfig

	// Execution Settings
	Timeout         time.Duration
	KillOnViolation bool
	MaxViolations   int
	ViolationWindow time.Duration

	// Monitoring
	EnableMonitoring bool
	MonitorInterval  time.Duration

	// Audit
	EnableAudit  bool
	AuditLogPath string
}

// NetworkConfig configures network isolation
type NetworkConfig struct {
	Enabled          bool
	Mode             NetworkMode
	AllowedDomains   []string
	AllowedProtocols []string
	DenyDomains      []string
	RateLimitPerSec  int
}

// NetworkMode defines network access modes
type NetworkMode int

const (
	NetworkModeNone NetworkMode = iota
	NetworkModeRestricted
	NetworkModeFull
)

// NetworkFilter manages network access control
type NetworkFilter struct {
	config    *NetworkConfig
	requests  map[string]int // domain -> request count
	lastReset time.Time
	mu        sync.Mutex
}

// SecurityMonitor monitors plugin security
type SecurityMonitor struct {
	wrapper     *SecurePluginWrapper
	ctx         context.Context
	cancel      context.CancelFunc
	interval    time.Duration
	violationCh chan SecurityViolation
	metricsCh   chan SecurityMetrics
}

// SecurityMetrics tracks security-related metrics
type SecurityMetrics struct {
	// Resource usage
	CPUUsage     float64
	MemoryUsage  int64
	DiskIOBytes  int64
	NetworkBytes int64

	// Violations
	TotalViolations  int
	ViolationsByType map[string]int

	// Security events
	AuditEvents      int
	SyscallsDenied   int
	NetworkBlocked   int
	FilesystemDenied int

	// Performance
	ExecutionTime   time.Duration
	OverheadPercent float64

	Timestamp time.Time
}

// NewSecurePluginWrapper creates a new secure plugin wrapper
func NewSecurePluginWrapper(pluginID, pluginPath string, config *SecureWrapperConfig) (*SecurePluginWrapper, error) {
	if config == nil {
		config = DefaultSecureWrapperConfig()
	}

	// Create security components
	sandbox := NewSecuritySandbox(config.Policy)

	isolator := NewProcessIsolator(config.IsolationConfig)

	limiter, err := NewResourceLimiter(config.ResourceConfig)
	if err != nil {
		return nil, errors.WrapInternal(err, "failed to create resource limiter").
			WithContext("plugin_id", pluginID).
			WithModule("plugin").
			WithOperation("NewSecurePluginWrapper")
	}

	networkFilter := &NetworkFilter{
		config:    config.NetworkConfig,
		requests:  make(map[string]int),
		lastReset: time.Now(),
	}

	wrapper := &SecurePluginWrapper{
		pluginID:      pluginID,
		pluginPath:    pluginPath,
		config:        config,
		sandbox:       sandbox,
		isolator:      isolator,
		limiter:       limiter,
		networkFilter: networkFilter,
		violations:    []SecurityViolation{},
		metrics: &SecurityMetrics{
			ViolationsByType: make(map[string]int),
		},
	}

	// Create monitor if enabled
	if config.EnableMonitoring {
		wrapper.monitor = &SecurityMonitor{
			wrapper:     wrapper,
			interval:    config.MonitorInterval,
			violationCh: make(chan SecurityViolation, 100),
			metricsCh:   make(chan SecurityMetrics, 10),
		}
	}

	return wrapper, nil
}

// DefaultSecureWrapperConfig returns default secure wrapper configuration
func DefaultSecureWrapperConfig() *SecureWrapperConfig {
	return &SecureWrapperConfig{
		Policy:          DefaultSecurityPolicy(),
		IsolationConfig: DefaultIsolationConfig(),
		ResourceConfig:  DefaultResourceLimiterConfig(),
		NetworkConfig: &NetworkConfig{
			Enabled:          false,
			Mode:             NetworkModeNone,
			AllowedDomains:   []string{},
			AllowedProtocols: []string{"https"},
			RateLimitPerSec:  10,
		},
		Timeout:          30 * time.Second,
		KillOnViolation:  true,
		MaxViolations:    10,
		ViolationWindow:  1 * time.Minute,
		EnableMonitoring: true,
		MonitorInterval:  1 * time.Second,
		EnableAudit:      true,
	}
}

// Execute runs the plugin with security controls
func (w *SecurePluginWrapper) Execute(ctx context.Context, args []string) error {
	w.mu.Lock()
	if w.running {
		w.mu.Unlock()
		return errors.NewInvalidInput("plugin state", "plugin is already running").
			WithContext("plugin_id", w.pluginID).
			WithModule("plugin").
			WithOperation("Execute")
	}
	w.running = true
	w.startTime = time.Now()
	w.mu.Unlock()

	defer func() {
		w.mu.Lock()
		w.running = false
		w.mu.Unlock()
	}()

	// 1. Setup execution context with timeout
	execCtx, cancel := context.WithTimeout(ctx, w.config.Timeout)
	defer cancel()

	// 2. Start monitoring
	if w.monitor != nil {
		monCtx, monCancel := context.WithCancel(context.Background())
		w.monitor.ctx = monCtx
		w.monitor.cancel = monCancel
		go w.monitor.run()
		defer monCancel()
	}

	// 3. Start isolated process
	if err := w.isolator.StartIsolatedPlugin(execCtx, w.pluginID, w.pluginPath, args, w.sandbox); err != nil {
		return errors.WrapInternal(err, "failed to start isolated plugin").
			WithContext("plugin_id", w.pluginID).
			WithContext("plugin_path", w.pluginPath).
			WithModule("plugin").
			WithOperation("Execute")
	}

	// Get process info
	processInfo, err := w.isolator.GetProcessInfo(w.pluginID)
	if err != nil {
		return errors.WrapInternal(err, "failed to get process info").
			WithContext("plugin_id", w.pluginID).
			WithModule("plugin").
			WithOperation("Execute")
	}

	pid, ok := processInfo["pid"].(int)
	if !ok {
		return errors.NewInternal("failed to get process PID").
			WithContext("plugin_id", w.pluginID).
			WithModule("plugin").
			WithOperation("Execute")
	}

	// 4. Apply resource limits
	if err := w.limiter.ApplyLimits(pid); err != nil {
		// Log warning but continue - limits might not be fully supported
		w.recordViolation("resource", fmt.Sprintf("failed to apply resource limits: %v", err), nil)
	}

	// 5. Setup violation handler
	violationHandler := func(violations []string) {
		for _, v := range violations {
			w.recordViolation("resource", v, nil)
		}

		// Check if we should kill the plugin
		if w.config.KillOnViolation && len(w.violations) >= w.config.MaxViolations {
			_ = w.isolator.StopIsolatedPlugin(w.pluginID, 5*time.Second)
		}
	}

	// 6. Start resource monitoring
	go w.limiter.MonitorResourceUsage(execCtx, pid, violationHandler)

	// 7. Wait for plugin to complete or timeout
	done := make(chan error, 1)
	go func() {
		// Wait for process to exit
		for w.isolator.IsRunning(w.pluginID) {
			select {
			case <-execCtx.Done():
				done <- execCtx.Err()
				return
			case <-time.After(100 * time.Millisecond):
				// Check periodically
			}
		}
		done <- nil
	}()

	// 8. Wait for completion
	select {
	case err := <-done:
		if err != nil {
			return errors.WrapInternal(err, "plugin execution failed").
				WithContext("plugin_id", w.pluginID).
				WithModule("plugin").
				WithOperation("Execute")
		}
	case <-execCtx.Done():
		// Timeout or cancellation
		_ = w.isolator.StopIsolatedPlugin(w.pluginID, 5*time.Second)
		return errors.NewInternal("plugin execution timeout").
			WithContext("plugin_id", w.pluginID).
			WithContext("timeout", w.config.Timeout.String()).
			WithModule("plugin").
			WithOperation("Execute")
	}

	// 9. Cleanup
	if err := w.limiter.Cleanup(pid); err != nil {
		// Log warning but don't fail
		w.recordViolation("cleanup", fmt.Sprintf("failed to cleanup resources: %v", err), nil)
	}

	// 10. Collect final metrics
	w.collectFinalMetrics()

	return nil
}

// Stop stops the plugin execution
func (w *SecurePluginWrapper) Stop(timeout time.Duration) error {
	w.mu.RLock()
	if !w.running {
		w.mu.RUnlock()
		return errors.NewInvalidInput("plugin state", "plugin is not running").
			WithContext("plugin_id", w.pluginID).
			WithModule("plugin").
			WithOperation("Stop")
	}
	w.mu.RUnlock()

	// Stop the isolated process
	if err := w.isolator.StopIsolatedPlugin(w.pluginID, timeout); err != nil {
		return errors.WrapInternal(err, "failed to stop plugin").
			WithContext("plugin_id", w.pluginID).
			WithContext("timeout", timeout.String()).
			WithModule("plugin").
			WithOperation("Stop")
	}

	// Stop monitoring
	if w.monitor != nil && w.monitor.cancel != nil {
		w.monitor.cancel()
	}

	return nil
}

// ValidateFileAccess checks if file access is allowed
func (w *SecurePluginWrapper) ValidateFileAccess(path string, write bool) error {
	return w.sandbox.ValidatePath(w.pluginID, path, write)
}

// ValidateNetworkAccess checks if network access is allowed
func (w *SecurePluginWrapper) ValidateNetworkAccess(domain, protocol string) error {
	// Check with sandbox first
	if err := w.sandbox.ValidateNetwork(w.pluginID, domain, protocol); err != nil {
		return err
	}

	// Apply additional network filtering
	return w.networkFilter.checkAccess(domain, protocol)
}

// ValidateCapability checks if plugin has a capability
func (w *SecurePluginWrapper) ValidateCapability(capability string) error {
	return w.sandbox.ValidateCapability(w.pluginID, capability)
}

// recordViolation records a security violation
func (w *SecurePluginWrapper) recordViolation(violationType, message string, details map[string]interface{}) {
	violation := SecurityViolation{
		Type:      violationType,
		Message:   message,
		Timestamp: time.Now(),
		PluginID:  w.pluginID,
		Details:   details,
	}

	w.mu.Lock()
	w.violations = append(w.violations, violation)
	w.metrics.TotalViolations++
	w.metrics.ViolationsByType[violationType]++
	w.mu.Unlock()

	// Send to monitor if available
	if w.monitor != nil && w.monitor.violationCh != nil {
		select {
		case w.monitor.violationCh <- violation:
		default:
			// Channel full, drop violation
		}
	}
}

// GetViolations returns all violations
func (w *SecurePluginWrapper) GetViolations() []SecurityViolation {
	w.mu.RLock()
	defer w.mu.RUnlock()

	result := make([]SecurityViolation, len(w.violations))
	copy(result, w.violations)
	return result
}

// GetMetrics returns current security metrics
func (w *SecurePluginWrapper) GetMetrics() *SecurityMetrics {
	w.mu.RLock()
	defer w.mu.RUnlock()

	metrics := *w.metrics
	metrics.Timestamp = time.Now()
	if w.running {
		metrics.ExecutionTime = time.Since(w.startTime)
	}

	return &metrics
}

// collectFinalMetrics collects final execution metrics
func (w *SecurePluginWrapper) collectFinalMetrics() {
	w.mu.Lock()
	defer w.mu.Unlock()

	w.metrics.ExecutionTime = time.Since(w.startTime)

	// Calculate overhead percentage (simplified)
	// In production, compare with non-sandboxed execution time
	w.metrics.OverheadPercent = 5.0 // Estimated 5% overhead

	w.metrics.Timestamp = time.Now()
}

// checkAccess checks network access with rate limiting
func (f *NetworkFilter) checkAccess(domain, protocol string) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	// Check if network is enabled
	if !f.config.Enabled {
		return errors.NewInvalidInput("network access", "network access is disabled").
			WithContext("domain", domain).
			WithContext("protocol", protocol).
			WithModule("plugin").
			WithOperation("checkAccess")
	}

	// Check mode
	if f.config.Mode == NetworkModeNone {
		return errors.NewInvalidInput("network mode", "network mode is set to none").
			WithContext("domain", domain).
			WithContext("protocol", protocol).
			WithModule("plugin").
			WithOperation("checkAccess")
	}

	// Check deny list
	for _, denied := range f.config.DenyDomains {
		if domain == denied || strings.HasSuffix(domain, "."+denied) {
			return errors.NewInvalidInput("network access", "domain is denied").
				WithContext("domain", domain).
				WithContext("denied_domain", denied).
				WithModule("plugin").
				WithOperation("checkAccess")
		}
	}

	// Check allow list if in restricted mode
	if f.config.Mode == NetworkModeRestricted {
		allowed := false
		for _, allowedDomain := range f.config.AllowedDomains {
			// Handle wildcard patterns (e.g., "*.google.com")
			if strings.HasPrefix(allowedDomain, "*.") {
				baseDomain := strings.TrimPrefix(allowedDomain, "*.")
				if domain == baseDomain || strings.HasSuffix(domain, "."+baseDomain) {
					allowed = true
					break
				}
			} else if domain == allowedDomain || strings.HasSuffix(domain, "."+allowedDomain) {
				allowed = true
				break
			}
		}
		if !allowed {
			return errors.NewInvalidInput("network access", "domain is not in allow list").
				WithContext("domain", domain).
				WithContext("allowed_domains", f.config.AllowedDomains).
				WithModule("plugin").
				WithOperation("checkAccess")
		}
	}

	// Check protocol
	protocolAllowed := false
	for _, allowedProto := range f.config.AllowedProtocols {
		if protocol == allowedProto {
			protocolAllowed = true
			break
		}
	}
	if !protocolAllowed {
		return errors.NewInvalidInput("network access", "protocol is not allowed").
			WithContext("protocol", protocol).
			WithContext("allowed_protocols", f.config.AllowedProtocols).
			WithModule("plugin").
			WithOperation("checkAccess")
	}

	// Check rate limit
	if f.config.RateLimitPerSec > 0 {
		// Reset counter if window passed
		if time.Since(f.lastReset) > time.Second {
			f.requests = make(map[string]int)
			f.lastReset = time.Now()
		}

		f.requests[domain]++
		if f.requests[domain] > f.config.RateLimitPerSec {
			return errors.NewInvalidInput("network access", "rate limit exceeded for domain").
				WithContext("domain", domain).
				WithContext("requests", f.requests[domain]).
				WithContext("rate_limit", f.config.RateLimitPerSec).
				WithModule("plugin").
				WithOperation("checkAccess")
		}
	}

	return nil
}

// run is the monitoring loop
func (m *SecurityMonitor) run() {
	ticker := time.NewTicker(m.interval)
	defer ticker.Stop()

	for {
		select {
		case <-m.ctx.Done():
			return
		case <-ticker.C:
			m.collectMetrics()
		case violation := <-m.violationCh:
			m.handleViolation(violation)
		}
	}
}

// collectMetrics collects security metrics
func (m *SecurityMonitor) collectMetrics() {
	// Collect metrics from various sources
	if processInfo, err := m.wrapper.isolator.GetProcessInfo(m.wrapper.pluginID); err == nil {
		if pid, ok := processInfo["pid"].(int); ok {
			if usage, err := m.wrapper.limiter.GetUsage(pid); err == nil {
				m.wrapper.mu.Lock()
				m.wrapper.metrics.CPUUsage = usage.CPUPercent
				m.wrapper.metrics.MemoryUsage = int64(usage.MemoryBytes)
				m.wrapper.metrics.DiskIOBytes = int64(usage.DiskReadBytes + usage.DiskWriteBytes)
				m.wrapper.metrics.NetworkBytes = int64(usage.NetworkInBytes + usage.NetworkOutBytes)
				m.wrapper.mu.Unlock()
			}
		}
	}
}

// handleViolation handles security violations
func (m *SecurityMonitor) handleViolation(violation SecurityViolation) {
	// Log the violation
	// In production, this would write to audit log

	// Check if we should take action
	m.wrapper.mu.RLock()
	totalViolations := m.wrapper.metrics.TotalViolations
	m.wrapper.mu.RUnlock()

	if m.wrapper.config.KillOnViolation && totalViolations >= m.wrapper.config.MaxViolations {
		// Stop the plugin
		_ = m.wrapper.Stop(5 * time.Second)
	}
}
