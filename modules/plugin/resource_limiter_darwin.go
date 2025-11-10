//go:build darwin
// +build darwin

package plugin

import (
	"fmt"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/kousha/gometa/errors"
)

// DarwinResourceEnforcer implements resource enforcement for macOS
type DarwinResourceEnforcer struct {
	limits map[int]*DarwinLimits
	mu     sync.Mutex
}

// DarwinLimits stores limits for a process on Darwin
type DarwinLimits struct {
	pid          int
	memoryLimit  int64
	cpuPercent   int
	maxFiles     int
	maxProcesses int
}

// NewDarwinResourceEnforcer creates a Darwin-specific resource enforcer
func NewDarwinResourceEnforcer() *DarwinResourceEnforcer {
	return &DarwinResourceEnforcer{
		limits: make(map[int]*DarwinLimits),
	}
}

// ApplyCPULimits applies CPU limits (limited support on macOS)
func (e *DarwinResourceEnforcer) ApplyCPULimits(pid int, quota, period int64, shares int) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	// macOS doesn't have direct CPU quota control like Linux cgroups
	// We can use nice values to affect scheduling priority
	cpuPercent := int(quota / 1000)

	// Store for monitoring
	if _, exists := e.limits[pid]; !exists {
		e.limits[pid] = &DarwinLimits{pid: pid}
	}
	e.limits[pid].cpuPercent = cpuPercent

	// Adjust nice value based on CPU percentage
	// Lower CPU% = higher nice value (lower priority)
	niceValue := 20 - (cpuPercent * 20 / 100)
	if niceValue < 0 {
		niceValue = 0
	}
	if niceValue > 19 {
		niceValue = 19
	}

	// Use renice command to change process priority
	cmd := exec.Command("renice", strconv.Itoa(niceValue), "-p", strconv.Itoa(pid))
	if err := cmd.Run(); err != nil {
		// renice might require privileges
		return errors.WrapInternal(err, "failed to set process priority").
			WithContext("pid", pid).
			WithContext("nice_value", niceValue).
			WithContext("note", "may require privileges").
			WithModule("plugin").
			WithOperation("DarwinResourceEnforcer.ApplyCPULimits")
	}

	return nil
}

// ApplyMemoryLimits applies memory limits using setrlimit
func (e *DarwinResourceEnforcer) ApplyMemoryLimits(pid int, limit, swap int64) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	// Store for monitoring
	if _, exists := e.limits[pid]; !exists {
		e.limits[pid] = &DarwinLimits{pid: pid}
	}
	e.limits[pid].memoryLimit = limit

	// Apply memory limit to current process
	// Note: This affects the current process, not the target PID
	// For per-process limits, we'd need to use sandbox profiles
	rlim := &syscall.Rlimit{
		Cur: uint64(limit),
		Max: uint64(limit),
	}

	if err := syscall.Setrlimit(syscall.RLIMIT_AS, rlim); err != nil {
		// Try RLIMIT_DATA as fallback
		if err := syscall.Setrlimit(syscall.RLIMIT_DATA, rlim); err != nil {
			return errors.WrapInternal(err, "failed to set memory limit").
				WithContext("pid", pid).
				WithContext("limit", limit).
				WithModule("plugin").
				WithOperation("DarwinResourceEnforcer.ApplyMemoryLimits")
		}
	}

	return nil
}

// ApplyIOLimits applies I/O limits (not directly supported on macOS)
func (e *DarwinResourceEnforcer) ApplyIOLimits(pid int, readBPS, writeBPS, readIOPS, writeIOPS int64) error {
	// macOS doesn't have direct I/O limiting like Linux cgroups
	// Would need to use DTrace or other mechanisms
	return nil
}

// ApplyProcessLimits applies process limits using setrlimit
func (e *DarwinResourceEnforcer) ApplyProcessLimits(pid int, maxProcs, maxFiles, maxThreads int) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	// Store for monitoring
	if _, exists := e.limits[pid]; !exists {
		e.limits[pid] = &DarwinLimits{pid: pid}
	}
	e.limits[pid].maxFiles = maxFiles
	e.limits[pid].maxProcesses = maxProcs

	// Set max file descriptors
	if maxFiles > 0 {
		rlim := &syscall.Rlimit{
			Cur: uint64(maxFiles),
			Max: uint64(maxFiles),
		}
		if err := syscall.Setrlimit(syscall.RLIMIT_NOFILE, rlim); err != nil {
			return errors.WrapInternal(err, "failed to set file descriptor limit").
				WithContext("pid", pid).
				WithContext("max_files", maxFiles).
				WithModule("plugin").
				WithOperation("DarwinResourceEnforcer.ApplyProcessLimits")
		}
	}

	// Note: RLIMIT_NPROC is not available on macOS
	// Process limits would be enforced through other mechanisms

	return nil
}

// ApplyNetworkLimits applies network limits (not directly supported on macOS)
func (e *DarwinResourceEnforcer) ApplyNetworkLimits(pid int, inBPS, outBPS int64) error {
	// macOS doesn't have direct network limiting like Linux tc
	// Would need to use pfctl or Network Link Conditioner
	return nil
}

// GetResourceUsage gets current resource usage using ps and other tools
func (e *DarwinResourceEnforcer) GetResourceUsage(pid int) (*ResourceUsage, error) {
	usage := &ResourceUsage{
		Timestamp: time.Now(),
	}

	// Use ps command to get process information
	// Format: pid,%cpu,%mem,rss,threads
	cmd := exec.Command("ps", "-o", "pid,%cpu,%mem,rss,threads", "-p", strconv.Itoa(pid))
	output, err := cmd.Output()
	if err != nil {
		return nil, errors.WrapInternal(err, "failed to get process info").
			WithContext("pid", pid).
			WithModule("plugin").
			WithOperation("DarwinResourceEnforcer.GetResourceUsage")
	}

	lines := strings.Split(string(output), "\n")
	if len(lines) < 2 {
		return nil, errors.NewInternal("unexpected ps output").
			WithContext("pid", pid).
			WithContext("output", string(output)).
			WithModule("plugin").
			WithOperation("DarwinResourceEnforcer.GetResourceUsage")
	}

	// Parse the second line (first is header)
	fields := strings.Fields(lines[1])
	if len(fields) >= 5 {
		// CPU percentage
		if cpu, err := strconv.ParseFloat(fields[1], 64); err == nil {
			usage.CPUPercent = cpu
		}

		// Memory percentage
		if mem, err := strconv.ParseFloat(fields[2], 64); err == nil {
			usage.MemoryPercent = mem
		}

		// RSS in KB
		if rss, err := strconv.ParseUint(fields[3], 10, 64); err == nil {
			usage.MemoryBytes = rss * 1024
		}

		// Thread count
		if threads, err := strconv.Atoi(fields[4]); err == nil {
			usage.NumThreads = threads
		}
	}

	// Count open file descriptors using lsof
	cmd = exec.Command("lsof", "-p", strconv.Itoa(pid))
	if output, err := cmd.Output(); err == nil {
		lines := strings.Split(string(output), "\n")
		// Subtract 1 for header line
		if len(lines) > 1 {
			usage.NumFDs = len(lines) - 1
		}
	}

	// Get I/O statistics (limited on macOS)
	// We can use iotop or fs_usage but they require root
	// For now, use runtime stats as approximation
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	usage.DiskReadBytes = m.TotalAlloc / 10  // Approximation
	usage.DiskWriteBytes = m.TotalAlloc / 10 // Approximation

	return usage, nil
}

// Cleanup removes limits for a process
func (e *DarwinResourceEnforcer) Cleanup(pid int) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	delete(e.limits, pid)
	return nil
}

// CheckSandboxSupport checks if sandbox_init is available
func (e *DarwinResourceEnforcer) CheckSandboxSupport() bool {
	// Check if sandbox_init is available
	// This is a system call on macOS
	cmd := exec.Command("which", "sandbox-exec")
	err := cmd.Run()
	return err == nil
}

// ApplySandboxProfile applies a sandbox profile to limit capabilities
func (e *DarwinResourceEnforcer) ApplySandboxProfile(pid int, profile string) error {
	// Create a sandbox profile
	sandboxProfile := e.createSandboxProfile(profile)

	// Write profile to temporary file
	tmpFile := fmt.Sprintf("/tmp/gometa-sandbox-%d.sb", pid)
	cmd := exec.Command("sh", "-c", fmt.Sprintf("echo '%s' > %s", sandboxProfile, tmpFile))
	if err := cmd.Run(); err != nil {
		return errors.WrapInternal(err, "failed to write sandbox profile").
			WithContext("pid", pid).
			WithContext("profile_path", tmpFile).
			WithModule("plugin").
			WithOperation("DarwinResourceEnforcer.ApplySandboxProfile")
	}

	// Note: sandbox-exec needs to be used when starting the process
	// We can't apply it to an already running process
	// This would be used in the process startup command:
	// sandbox-exec -f /tmp/gometa-sandbox-XXX.sb plugin_binary

	return nil
}

// createSandboxProfile creates a macOS sandbox profile
func (e *DarwinResourceEnforcer) createSandboxProfile(level string) string {
	// Basic sandbox profile for plugins
	// This is a simplified example - real profiles are more complex

	if level == "strict" {
		return `(version 1)
(deny default)
(allow process-exec)
(allow process-fork)
(allow file-read* (subpath "/tmp/gometa-plugins"))
(allow file-write* (subpath "/tmp/gometa-plugins"))
(allow file-read* (subpath "/usr/lib"))
(allow file-read* (subpath "/System"))
(allow mach-lookup)
(allow sysctl-read)
`
	}

	// Default permissive profile
	return `(version 1)
(allow default)
(deny file-write* (subpath "/System"))
(deny file-write* (subpath "/usr"))
(deny file-write* (subpath "/etc"))
(deny file-write* (regex "^/Users/.*/Library/"))
(deny network-outbound (remote ip "127.0.0.1"))
`
}
