package plugin

import (
	"context"
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/kousha/gometa/errors"
)

// SecurityPolicy defines the security constraints for a plugin
type SecurityPolicy struct {
	// Resource limits
	MaxMemoryMB   int           `json:"max_memory_mb" yaml:"max_memory_mb"`
	MaxCPUPercent int           `json:"max_cpu_percent" yaml:"max_cpu_percent"`
	MaxGoroutines int           `json:"max_goroutines" yaml:"max_goroutines"`
	Timeout       time.Duration `json:"timeout" yaml:"timeout"`

	// Filesystem access
	AllowedPaths []PathPermission `json:"allowed_paths" yaml:"allowed_paths"`
	DeniedPaths  []string         `json:"denied_paths" yaml:"denied_paths"`

	// Network access
	NetworkEnabled   bool     `json:"network_enabled" yaml:"network_enabled"`
	AllowedDomains   []string `json:"allowed_domains" yaml:"allowed_domains"`
	AllowedProtocols []string `json:"allowed_protocols" yaml:"allowed_protocols"`

	// Capabilities
	Capabilities []string `json:"capabilities" yaml:"capabilities"`
}

// PathPermission defines filesystem access permissions
type PathPermission struct {
	Path     string `json:"path" yaml:"path"`
	ReadOnly bool   `json:"read_only" yaml:"read_only"`
}

// SecurityViolation represents a security policy violation
type SecurityViolation struct {
	Type      string                 `json:"type"`
	Message   string                 `json:"message"`
	Timestamp time.Time              `json:"timestamp"`
	PluginID  string                 `json:"plugin_id"`
	Details   map[string]interface{} `json:"details,omitempty"`
}

// SecuritySandbox manages plugin security enforcement
type SecuritySandbox struct {
	policy       *SecurityPolicy
	violations   []SecurityViolation
	violationsMu sync.Mutex // Separate mutex for violations to avoid deadlock
	mu           sync.RWMutex
	monitors     map[string]*ResourceMonitor
	auditLog     *SecurityAuditLog
}

// ResourceMonitor tracks resource usage for a plugin
type ResourceMonitor struct {
	pluginID       string
	startTime      time.Time
	memoryUsage    uint64
	cpuUsage       float64
	goroutineCount int
	lastCheck      time.Time
	ctx            context.Context
	cancel         context.CancelFunc
	mu             sync.RWMutex
}

// SecurityAuditLog manages security event logging
type SecurityAuditLog struct {
	entries []AuditEntry
	mu      sync.RWMutex
	maxSize int
}

// AuditEntry represents a security audit log entry
type AuditEntry struct {
	Timestamp time.Time              `json:"timestamp"`
	PluginID  string                 `json:"plugin_id"`
	Action    string                 `json:"action"`
	Resource  string                 `json:"resource"`
	Allowed   bool                   `json:"allowed"`
	Reason    string                 `json:"reason,omitempty"`
	Details   map[string]interface{} `json:"details,omitempty"`
}

// NewSecuritySandbox creates a new security sandbox with the given policy
func NewSecuritySandbox(policy *SecurityPolicy) *SecuritySandbox {
	if policy == nil {
		policy = DefaultSecurityPolicy()
	}

	return &SecuritySandbox{
		policy:     policy,
		violations: make([]SecurityViolation, 0),
		monitors:   make(map[string]*ResourceMonitor),
		auditLog:   NewSecurityAuditLog(1000), // Keep last 1000 entries
	}
}

// DefaultSecurityPolicy returns a restrictive default security policy
func DefaultSecurityPolicy() *SecurityPolicy {
	return &SecurityPolicy{
		MaxMemoryMB:   256, // 256MB default
		MaxCPUPercent: 50,  // 50% of one core
		MaxGoroutines: 100, // 100 goroutines max
		Timeout:       30 * time.Second,

		// By default, only allow access to plugin's own directory
		AllowedPaths: []PathPermission{
			{Path: "./plugins/", ReadOnly: false},
			{Path: "/tmp/gometa-plugins/", ReadOnly: false},
		},
		DeniedPaths: []string{
			"/etc/",
			"/sys/",
			"/proc/",
			"~/.ssh/",
			"~/.aws/",
		},

		NetworkEnabled:   false, // Disabled by default
		AllowedDomains:   []string{},
		AllowedProtocols: []string{"https"},

		Capabilities: []string{}, // No capabilities by default
	}
}

// ValidatePath checks if a path access is allowed by the security policy
func (s *SecuritySandbox) ValidatePath(pluginID, path string, write bool) error {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// Clean and resolve the path
	cleanPath := filepath.Clean(path)
	absPath, err := filepath.Abs(cleanPath)
	if err != nil {
		s.recordViolation(pluginID, "filesystem", fmt.Sprintf("invalid path: %s", path), nil)
		return errors.WrapInternal(err, "invalid path").
			WithContext("path", path).
			WithContext("plugin_id", pluginID).
			WithModule("plugin").
			WithOperation("SecuritySandbox.ValidatePath")
	}

	// Check denied paths first
	for _, denied := range s.policy.DeniedPaths {
		deniedAbs, _ := filepath.Abs(denied)
		if strings.HasPrefix(absPath, deniedAbs) {
			s.recordViolation(pluginID, "filesystem", fmt.Sprintf("access to denied path: %s", absPath), nil)
			s.auditLog.Record(pluginID, "filesystem_access", absPath, false, "denied path")
			return errors.NewUnauthorized(fmt.Sprintf("access denied: path %s is restricted", absPath)).
				WithContext("path", absPath).
				WithContext("plugin_id", pluginID).
				WithModule("plugin").
				WithOperation("SecuritySandbox.ValidatePath")
		}
	}

	// Check allowed paths
	allowed := false
	for _, perm := range s.policy.AllowedPaths {
		allowedAbs, _ := filepath.Abs(perm.Path)
		if strings.HasPrefix(absPath, allowedAbs) {
			if write && perm.ReadOnly {
				s.recordViolation(pluginID, "filesystem", fmt.Sprintf("write access denied to read-only path: %s", absPath), nil)
				s.auditLog.Record(pluginID, "filesystem_write", absPath, false, "read-only path")
				return errors.NewUnauthorized(fmt.Sprintf("write access denied: path %s is read-only", absPath)).
					WithContext("path", absPath).
					WithContext("plugin_id", pluginID).
					WithModule("plugin").
					WithOperation("SecuritySandbox.ValidatePath")
			}
			allowed = true
			break
		}
	}

	if !allowed {
		s.recordViolation(pluginID, "filesystem", fmt.Sprintf("access to non-whitelisted path: %s", absPath), nil)
		s.auditLog.Record(pluginID, "filesystem_access", absPath, false, "not in whitelist")
		return errors.NewUnauthorized(fmt.Sprintf("access denied: path %s is not in the allowed list", absPath)).
			WithContext("path", absPath).
			WithContext("plugin_id", pluginID).
			WithModule("plugin").
			WithOperation("SecuritySandbox.ValidatePath")
	}

	s.auditLog.Record(pluginID, "filesystem_access", absPath, true, "")
	return nil
}

// ValidateNetwork checks if network access is allowed
func (s *SecuritySandbox) ValidateNetwork(pluginID, domain, protocol string) error {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if !s.policy.NetworkEnabled {
		s.recordViolation(pluginID, "network", "network access disabled", map[string]interface{}{
			"domain":   domain,
			"protocol": protocol,
		})
		s.auditLog.Record(pluginID, "network_access", domain, false, "network disabled")
		return errors.NewUnauthorized("network access is disabled").
			WithContext("plugin_id", pluginID).
			WithContext("domain", domain).
			WithContext("protocol", protocol).
			WithModule("plugin").
			WithOperation("SecuritySandbox.ValidateNetwork")
	}

	// Check protocol
	protocolAllowed := false
	for _, allowed := range s.policy.AllowedProtocols {
		if strings.EqualFold(protocol, allowed) {
			protocolAllowed = true
			break
		}
	}

	if !protocolAllowed {
		s.recordViolation(pluginID, "network", fmt.Sprintf("protocol %s not allowed", protocol), map[string]interface{}{
			"domain": domain,
		})
		s.auditLog.Record(pluginID, "network_protocol", protocol, false, "protocol not allowed")
		return errors.NewUnauthorized(fmt.Sprintf("protocol %s is not allowed", protocol)).
			WithContext("plugin_id", pluginID).
			WithContext("protocol", protocol).
			WithContext("domain", domain).
			WithModule("plugin").
			WithOperation("SecuritySandbox.ValidateNetwork")
	}

	// Check domain - if allowed domains are specified, domain must be in list
	// Empty AllowedDomains means no domains are allowed (deny all)
	domainAllowed := false
	for _, allowed := range s.policy.AllowedDomains {
		// Support wildcards like *.example.com
		if strings.HasPrefix(allowed, "*.") {
			// Wildcard subdomain matching
			suffix := allowed[2:] // Remove "*."
			if domain == suffix || strings.HasSuffix(domain, "."+suffix) {
				domainAllowed = true
				break
			}
		} else if domain == allowed {
			// Exact match
			domainAllowed = true
			break
		}
	}

	if !domainAllowed {
		s.recordViolation(pluginID, "network", fmt.Sprintf("domain %s not in whitelist", domain), nil)
		s.auditLog.Record(pluginID, "network_domain", domain, false, "domain not whitelisted")
		return errors.NewUnauthorized(fmt.Sprintf("domain %s is not in the allowed list", domain)).
			WithContext("plugin_id", pluginID).
			WithContext("domain", domain).
			WithModule("plugin").
			WithOperation("SecuritySandbox.ValidateNetwork")
	}

	s.auditLog.Record(pluginID, "network_access", domain, true, "")
	return nil
}

// ValidateCapability checks if a plugin has a specific capability
func (s *SecuritySandbox) ValidateCapability(pluginID, capability string) error {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, cap := range s.policy.Capabilities {
		if cap == capability {
			s.auditLog.Record(pluginID, "capability_check", capability, true, "")
			return nil
		}
	}

	s.recordViolation(pluginID, "capability", fmt.Sprintf("capability %s not granted", capability), nil)
	s.auditLog.Record(pluginID, "capability_check", capability, false, "capability not granted")
	return errors.NewUnauthorized("plugin does not have capability").
		WithContext("plugin_id", pluginID).
		WithContext("capability", capability).
		WithModule("plugin").
		WithOperation("SecuritySandbox.ValidateCapability")
}

// StartMonitoring begins resource monitoring for a plugin
func (s *SecuritySandbox) StartMonitoring(pluginID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.monitors[pluginID]; exists {
		return errors.NewInvalidInput("plugin monitoring", "monitoring already started for plugin").
			WithContext("plugin_id", pluginID).
			WithModule("plugin").
			WithOperation("SecuritySandbox.StartMonitoring")
	}

	ctx, cancel := context.WithCancel(context.Background())
	monitor := &ResourceMonitor{
		pluginID:  pluginID,
		startTime: time.Now(),
		lastCheck: time.Now(),
		ctx:       ctx,
		cancel:    cancel,
	}

	s.monitors[pluginID] = monitor

	// Start monitoring goroutine
	go s.monitorResources(monitor)

	return nil
}

// StopMonitoring stops resource monitoring for a plugin
func (s *SecuritySandbox) StopMonitoring(pluginID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	monitor, exists := s.monitors[pluginID]
	if !exists {
		return errors.NewNotFound("plugin monitoring", pluginID).
			WithModule("plugin").
			WithOperation("SecuritySandbox.StopMonitoring")
	}

	monitor.cancel()
	delete(s.monitors, pluginID)
	return nil
}

// monitorResources continuously monitors resource usage
func (s *SecuritySandbox) monitorResources(monitor *ResourceMonitor) {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-monitor.ctx.Done():
			return
		case <-ticker.C:
			s.checkResourceLimits(monitor)
		}
	}
}

// checkResourceLimits verifies resource usage is within limits
func (s *SecuritySandbox) checkResourceLimits(monitor *ResourceMonitor) {
	monitor.mu.Lock()
	defer monitor.mu.Unlock()

	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	// Check memory usage (simplified - in production would track per-process)
	memoryMB := m.Alloc / 1024 / 1024
	if s.policy.MaxMemoryMB > 0 && int(memoryMB) > s.policy.MaxMemoryMB {
		s.recordViolation(monitor.pluginID, "resource", "memory limit exceeded", map[string]interface{}{
			"limit_mb": s.policy.MaxMemoryMB,
			"usage_mb": memoryMB,
		})
	}

	// Check goroutine count
	goroutineCount := runtime.NumGoroutine()
	if s.policy.MaxGoroutines > 0 && goroutineCount > s.policy.MaxGoroutines {
		s.recordViolation(monitor.pluginID, "resource", "goroutine limit exceeded", map[string]interface{}{
			"limit": s.policy.MaxGoroutines,
			"count": goroutineCount,
		})
	}

	monitor.memoryUsage = m.Alloc
	monitor.goroutineCount = goroutineCount
	monitor.lastCheck = time.Now()
}

// recordViolation records a security violation
func (s *SecuritySandbox) recordViolation(pluginID, violationType, message string, details map[string]interface{}) {
	violation := SecurityViolation{
		Type:      violationType,
		Message:   message,
		Timestamp: time.Now(),
		PluginID:  pluginID,
		Details:   details,
	}

	s.violationsMu.Lock()
	defer s.violationsMu.Unlock()

	s.violations = append(s.violations, violation)

	// Keep only last 100 violations in memory
	if len(s.violations) > 100 {
		s.violations = s.violations[len(s.violations)-100:]
	}
}

// GetViolations returns all recorded security violations
func (s *SecuritySandbox) GetViolations() []SecurityViolation {
	s.violationsMu.Lock()
	defer s.violationsMu.Unlock()

	result := make([]SecurityViolation, len(s.violations))
	copy(result, s.violations)
	return result
}

// GetResourceUsage returns current resource usage for a plugin
func (s *SecuritySandbox) GetResourceUsage(pluginID string) (map[string]interface{}, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	monitor, exists := s.monitors[pluginID]
	if !exists {
		return nil, errors.NewNotFound("monitoring data for plugin", pluginID).
			WithModule("plugin").
			WithOperation("SecuritySandbox.GetResourceUsage")
	}

	monitor.mu.RLock()
	defer monitor.mu.RUnlock()

	return map[string]interface{}{
		"memory_bytes":   monitor.memoryUsage,
		"goroutines":     monitor.goroutineCount,
		"cpu_percent":    monitor.cpuUsage,
		"uptime_seconds": time.Since(monitor.startTime).Seconds(),
		"last_check":     monitor.lastCheck,
	}, nil
}

// EnforceTimeout creates a context with timeout enforcement
func (s *SecuritySandbox) EnforceTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	if s.policy.Timeout > 0 {
		return context.WithTimeout(ctx, s.policy.Timeout)
	}
	return ctx, func() {}
}

// NewSecurityAuditLog creates a new audit log
func NewSecurityAuditLog(maxSize int) *SecurityAuditLog {
	return &SecurityAuditLog{
		entries: make([]AuditEntry, 0, maxSize),
		maxSize: maxSize,
	}
}

// Record adds an entry to the audit log
func (log *SecurityAuditLog) Record(pluginID, action, resource string, allowed bool, reason string) {
	log.mu.Lock()
	defer log.mu.Unlock()

	entry := AuditEntry{
		Timestamp: time.Now(),
		PluginID:  pluginID,
		Action:    action,
		Resource:  resource,
		Allowed:   allowed,
		Reason:    reason,
	}

	log.entries = append(log.entries, entry)

	// Rotate log if it exceeds max size
	if len(log.entries) > log.maxSize {
		log.entries = log.entries[len(log.entries)-log.maxSize:]
	}
}

// GetEntries returns all audit log entries
func (log *SecurityAuditLog) GetEntries() []AuditEntry {
	log.mu.RLock()
	defer log.mu.RUnlock()

	result := make([]AuditEntry, len(log.entries))
	copy(result, log.entries)
	return result
}

// GetEntriesForPlugin returns audit log entries for a specific plugin
func (log *SecurityAuditLog) GetEntriesForPlugin(pluginID string) []AuditEntry {
	log.mu.RLock()
	defer log.mu.RUnlock()

	var result []AuditEntry
	for _, entry := range log.entries {
		if entry.PluginID == pluginID {
			result = append(result, entry)
		}
	}
	return result
}
