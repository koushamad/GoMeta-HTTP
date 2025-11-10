package plugin

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"syscall"
	"time"

	"github.com/kousha/gometa/errors"
)

// ResourceLimiter enforces resource limits on plugins
type ResourceLimiter struct {
	// CPU Limits
	cpuQuota  int64 // CPU time in microseconds per period
	cpuPeriod int64 // CPU period in microseconds (default 100000)
	cpuShares int   // CPU shares (relative weight, 1024 = normal)

	// Memory Limits
	memoryLimit    int64 // Maximum memory in bytes
	memorySwap     int64 // Maximum swap in bytes
	oomKillDisable bool  //nolint:unused // Disable OOM killer (reserved for future use)

	// I/O Limits
	diskReadBPS   int64 // Disk read bytes per second
	diskWriteBPS  int64 // Disk write bytes per second
	diskReadIOPS  int64 // Disk read I/O per second
	diskWriteIOPS int64 // Disk write I/O per second

	// Process Limits
	maxProcesses int // Maximum number of processes
	maxOpenFiles int // Maximum open file descriptors
	maxThreads   int // Maximum threads

	// Network Limits
	netInBPS  int64 // Network ingress bytes per second
	netOutBPS int64 // Network egress bytes per second

	// Enforcement
	enforcer ResourceEnforcer
	monitor  *ResourceMonitor //nolint:unused // Reserved for resource monitoring integration
	mu       sync.RWMutex
}

// ResourceEnforcer is the interface for platform-specific resource enforcement
type ResourceEnforcer interface {
	ApplyCPULimits(pid int, quota, period int64, shares int) error
	ApplyMemoryLimits(pid int, limit, swap int64) error
	ApplyIOLimits(pid int, readBPS, writeBPS, readIOPS, writeIOPS int64) error
	ApplyProcessLimits(pid int, maxProcs, maxFiles, maxThreads int) error
	ApplyNetworkLimits(pid int, inBPS, outBPS int64) error
	GetResourceUsage(pid int) (*ResourceUsage, error)
	Cleanup(pid int) error
}

// ResourceUsage represents current resource usage
type ResourceUsage struct {
	CPUPercent      float64
	MemoryBytes     uint64
	MemoryPercent   float64
	DiskReadBytes   uint64
	DiskWriteBytes  uint64
	NetworkInBytes  uint64
	NetworkOutBytes uint64
	NumThreads      int
	NumFDs          int
	Timestamp       time.Time
}

// ResourceLimiterConfig configures resource limits
type ResourceLimiterConfig struct {
	// CPU Limits
	CPUPercent int // Percentage of one CPU core (0-100)

	// Memory Limits
	MemoryMB int // Maximum memory in megabytes

	// I/O Limits
	DiskReadMBPS  int // Disk read MB per second
	DiskWriteMBPS int // Disk write MB per second

	// Process Limits
	MaxProcesses int // Maximum number of processes
	MaxOpenFiles int // Maximum open file descriptors
	MaxThreads   int // Maximum threads

	// Network Limits
	NetworkInMBPS  int // Network ingress MB per second
	NetworkOutMBPS int // Network egress MB per second
}

// NewResourceLimiter creates a new resource limiter
func NewResourceLimiter(config *ResourceLimiterConfig) (*ResourceLimiter, error) {
	if config == nil {
		config = DefaultResourceLimiterConfig()
	}

	// Create platform-specific enforcer
	// Note: Platform-specific enforcers are defined in separate files with build tags
	// For now, use the basic enforcer that works across platforms
	enforcer := NewBasicResourceEnforcer()

	limiter := &ResourceLimiter{
		// Convert percentages and MB to appropriate units
		cpuQuota:  int64(config.CPUPercent * 1000), // Convert to microseconds (100% = 100000)
		cpuPeriod: 100000,                          // 100ms period
		cpuShares: 1024 * config.CPUPercent / 100,  // Normal = 1024

		memoryLimit: int64(config.MemoryMB) * 1024 * 1024,
		memorySwap:  int64(config.MemoryMB) * 1024 * 1024 * 2, // 2x memory for swap

		diskReadBPS:   int64(config.DiskReadMBPS) * 1024 * 1024,
		diskWriteBPS:  int64(config.DiskWriteMBPS) * 1024 * 1024,
		diskReadIOPS:  1000, // Default IOPS limit
		diskWriteIOPS: 1000, // Default IOPS limit

		maxProcesses: config.MaxProcesses,
		maxOpenFiles: config.MaxOpenFiles,
		maxThreads:   config.MaxThreads,

		netInBPS:  int64(config.NetworkInMBPS) * 1024 * 1024,
		netOutBPS: int64(config.NetworkOutMBPS) * 1024 * 1024,

		enforcer: enforcer,
	}

	return limiter, nil
}

// DefaultResourceLimiterConfig returns default resource limits
func DefaultResourceLimiterConfig() *ResourceLimiterConfig {
	return &ResourceLimiterConfig{
		CPUPercent:     25,  // 25% of one CPU core
		MemoryMB:       128, // 128MB RAM
		DiskReadMBPS:   10,  // 10MB/s read
		DiskWriteMBPS:  10,  // 10MB/s write
		MaxProcesses:   10,  // 10 processes
		MaxOpenFiles:   100, // 100 file descriptors
		MaxThreads:     50,  // 50 threads
		NetworkInMBPS:  5,   // 5MB/s ingress
		NetworkOutMBPS: 5,   // 5MB/s egress
	}
}

// ApplyLimits applies resource limits to a process
func (l *ResourceLimiter) ApplyLimits(pid int) error {
	l.mu.RLock()
	defer l.mu.RUnlock()

	// Apply CPU limits
	if err := l.enforcer.ApplyCPULimits(pid, l.cpuQuota, l.cpuPeriod, l.cpuShares); err != nil {
		return errors.WrapInternal(err, "failed to apply CPU limits").
			WithContext("pid", pid).
			WithContext("cpu_quota", l.cpuQuota).
			WithContext("cpu_period", l.cpuPeriod).
			WithModule("plugin").
			WithOperation("ResourceLimiter.ApplyLimits")
	}

	// Apply memory limits
	if err := l.enforcer.ApplyMemoryLimits(pid, l.memoryLimit, l.memorySwap); err != nil {
		return errors.WrapInternal(err, "failed to apply memory limits").
			WithContext("pid", pid).
			WithContext("memory_limit", l.memoryLimit).
			WithModule("plugin").
			WithOperation("ResourceLimiter.ApplyLimits")
	}

	// Apply I/O limits
	if err := l.enforcer.ApplyIOLimits(pid, l.diskReadBPS, l.diskWriteBPS, l.diskReadIOPS, l.diskWriteIOPS); err != nil {
		return errors.WrapInternal(err, "failed to apply I/O limits").
			WithContext("pid", pid).
			WithContext("disk_read_bps", l.diskReadBPS).
			WithContext("disk_write_bps", l.diskWriteBPS).
			WithModule("plugin").
			WithOperation("ResourceLimiter.ApplyLimits")
	}

	// Apply process limits
	if err := l.enforcer.ApplyProcessLimits(pid, l.maxProcesses, l.maxOpenFiles, l.maxThreads); err != nil {
		return errors.WrapInternal(err, "failed to apply process limits").
			WithContext("pid", pid).
			WithContext("max_processes", l.maxProcesses).
			WithContext("max_open_files", l.maxOpenFiles).
			WithModule("plugin").
			WithOperation("ResourceLimiter.ApplyLimits")
	}

	// Apply network limits
	if err := l.enforcer.ApplyNetworkLimits(pid, l.netInBPS, l.netOutBPS); err != nil {
		return errors.WrapInternal(err, "failed to apply network limits").
			WithContext("pid", pid).
			WithContext("net_in_bps", l.netInBPS).
			WithContext("net_out_bps", l.netOutBPS).
			WithModule("plugin").
			WithOperation("ResourceLimiter.ApplyLimits")
	}

	return nil
}

// GetUsage returns current resource usage for a process
func (l *ResourceLimiter) GetUsage(pid int) (*ResourceUsage, error) {
	return l.enforcer.GetResourceUsage(pid)
}

// Cleanup removes resource limits for a process
func (l *ResourceLimiter) Cleanup(pid int) error {
	return l.enforcer.Cleanup(pid)
}

// CheckLimits checks if a process is within resource limits
func (l *ResourceLimiter) CheckLimits(pid int) ([]string, error) {
	usage, err := l.enforcer.GetResourceUsage(pid)
	if err != nil {
		return nil, errors.WrapInternal(err, "failed to get resource usage").
			WithContext("pid", pid).
			WithModule("plugin").
			WithOperation("ResourceLimiter.CheckLimits")
	}

	violations := []string{}

	l.mu.RLock()
	defer l.mu.RUnlock()

	// Check CPU usage
	if usage.CPUPercent > float64(l.cpuQuota)/1000 {
		violations = append(violations, fmt.Sprintf("CPU usage %.2f%% exceeds limit %d%%",
			usage.CPUPercent, l.cpuQuota/1000))
	}

	// Check memory usage
	if usage.MemoryBytes > uint64(l.memoryLimit) {
		violations = append(violations, fmt.Sprintf("Memory usage %dMB exceeds limit %dMB",
			usage.MemoryBytes/1024/1024, l.memoryLimit/1024/1024))
	}

	// Check file descriptors
	if l.maxOpenFiles > 0 && usage.NumFDs > l.maxOpenFiles {
		violations = append(violations, fmt.Sprintf("Open files %d exceeds limit %d",
			usage.NumFDs, l.maxOpenFiles))
	}

	// Check threads
	if l.maxThreads > 0 && usage.NumThreads > l.maxThreads {
		violations = append(violations, fmt.Sprintf("Threads %d exceeds limit %d",
			usage.NumThreads, l.maxThreads))
	}

	return violations, nil
}

// BasicResourceEnforcer provides basic resource enforcement using setrlimit
type BasicResourceEnforcer struct {
	limits map[int]*syscall.Rlimit
	mu     sync.Mutex
}

// NewBasicResourceEnforcer creates a basic resource enforcer
func NewBasicResourceEnforcer() *BasicResourceEnforcer {
	return &BasicResourceEnforcer{
		limits: make(map[int]*syscall.Rlimit),
	}
}

// ApplyCPULimits applies CPU limits (basic implementation)
func (e *BasicResourceEnforcer) ApplyCPULimits(pid int, quota, period int64, shares int) error {
	// Basic implementation doesn't support CPU quotas
	// This would require cgroups on Linux or similar mechanisms
	return nil
}

// ApplyMemoryLimits applies memory limits using setrlimit
func (e *BasicResourceEnforcer) ApplyMemoryLimits(pid int, limit, swap int64) error {
	rlim := &syscall.Rlimit{
		Cur: uint64(limit),
		Max: uint64(limit),
	}

	// Note: This affects the current process, not the target pid
	// For per-process limits, we need platform-specific mechanisms
	if err := syscall.Setrlimit(syscall.RLIMIT_AS, rlim); err != nil {
		return errors.WrapInternal(err, "setrlimit RLIMIT_AS failed").
			WithContext("pid", pid).
			WithContext("limit", limit).
			WithModule("plugin").
			WithOperation("BasicResourceEnforcer.ApplyMemoryLimits")
	}

	e.mu.Lock()
	e.limits[pid] = rlim
	e.mu.Unlock()

	return nil
}

// ApplyIOLimits applies I/O limits (not supported in basic implementation)
func (e *BasicResourceEnforcer) ApplyIOLimits(pid int, readBPS, writeBPS, readIOPS, writeIOPS int64) error {
	// I/O limits require cgroups or similar mechanisms
	return nil
}

// ApplyProcessLimits applies process limits using setrlimit
func (e *BasicResourceEnforcer) ApplyProcessLimits(pid int, maxProcs, maxFiles, maxThreads int) error {
	// Set max file descriptors
	if maxFiles > 0 {
		rlim := &syscall.Rlimit{
			Cur: uint64(maxFiles),
			Max: uint64(maxFiles),
		}
		if err := syscall.Setrlimit(syscall.RLIMIT_NOFILE, rlim); err != nil {
			return errors.WrapInternal(err, "setrlimit RLIMIT_NOFILE failed").
				WithContext("pid", pid).
				WithContext("max_files", maxFiles).
				WithModule("plugin").
				WithOperation("BasicResourceEnforcer.ApplyProcessLimits")
		}
	}

	// Set max processes (only on platforms that support it)
	// Note: RLIMIT_NPROC is not available on all platforms
	// This would be handled in platform-specific implementations

	return nil
}

// ApplyNetworkLimits applies network limits (not supported in basic implementation)
func (e *BasicResourceEnforcer) ApplyNetworkLimits(pid int, inBPS, outBPS int64) error {
	// Network limits require traffic control or similar mechanisms
	return nil
}

// GetResourceUsage gets current resource usage
func (e *BasicResourceEnforcer) GetResourceUsage(pid int) (*ResourceUsage, error) {
	// Basic implementation using runtime stats
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	return &ResourceUsage{
		CPUPercent:    0, // Not available in basic implementation
		MemoryBytes:   m.Alloc,
		MemoryPercent: float64(m.Alloc) / float64(m.Sys) * 100,
		NumThreads:    runtime.NumGoroutine(),
		Timestamp:     time.Now(),
	}, nil
}

// Cleanup removes resource limits
func (e *BasicResourceEnforcer) Cleanup(pid int) error {
	e.mu.Lock()
	delete(e.limits, pid)
	e.mu.Unlock()
	return nil
}

// MonitorResourceUsage monitors resource usage and enforces limits
func (l *ResourceLimiter) MonitorResourceUsage(ctx context.Context, pid int, violationHandler func([]string)) {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			violations, err := l.CheckLimits(pid)
			if err != nil {
				continue
			}

			if len(violations) > 0 && violationHandler != nil {
				violationHandler(violations)
			}
		}
	}
}

// UpdateLimits updates resource limits dynamically
func (l *ResourceLimiter) UpdateLimits(config *ResourceLimiterConfig) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	// Update limits
	l.cpuQuota = int64(config.CPUPercent * 1000)
	l.cpuShares = 1024 * config.CPUPercent / 100
	l.memoryLimit = int64(config.MemoryMB) * 1024 * 1024
	l.memorySwap = int64(config.MemoryMB) * 1024 * 1024 * 2
	l.diskReadBPS = int64(config.DiskReadMBPS) * 1024 * 1024
	l.diskWriteBPS = int64(config.DiskWriteMBPS) * 1024 * 1024
	l.maxProcesses = config.MaxProcesses
	l.maxOpenFiles = config.MaxOpenFiles
	l.maxThreads = config.MaxThreads
	l.netInBPS = int64(config.NetworkInMBPS) * 1024 * 1024
	l.netOutBPS = int64(config.NetworkOutMBPS) * 1024 * 1024

	return nil
}

// GetLimits returns current resource limits
func (l *ResourceLimiter) GetLimits() map[string]interface{} {
	l.mu.RLock()
	defer l.mu.RUnlock()

	return map[string]interface{}{
		"cpu_percent":      l.cpuQuota / 1000,
		"memory_mb":        l.memoryLimit / 1024 / 1024,
		"disk_read_mbps":   l.diskReadBPS / 1024 / 1024,
		"disk_write_mbps":  l.diskWriteBPS / 1024 / 1024,
		"max_processes":    l.maxProcesses,
		"max_open_files":   l.maxOpenFiles,
		"max_threads":      l.maxThreads,
		"network_in_mbps":  l.netInBPS / 1024 / 1024,
		"network_out_mbps": l.netOutBPS / 1024 / 1024,
	}
}
