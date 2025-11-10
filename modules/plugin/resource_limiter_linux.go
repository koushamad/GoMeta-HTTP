//go:build linux
// +build linux

package plugin

import (
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/kousha/gometa/errors"
)

// LinuxResourceEnforcer implements resource enforcement using cgroups v2
type LinuxResourceEnforcer struct {
	cgroupPath string
	pids       map[int]string // pid -> cgroup path mapping
	mu         sync.Mutex
}

// NewLinuxResourceEnforcer creates a Linux-specific resource enforcer
func NewLinuxResourceEnforcer() *LinuxResourceEnforcer {
	return &LinuxResourceEnforcer{
		cgroupPath: "/sys/fs/cgroup",
		pids:       make(map[int]string),
	}
}

// ApplyCPULimits applies CPU limits using cgroups
func (e *LinuxResourceEnforcer) ApplyCPULimits(pid int, quota, period int64, shares int) error {
	cgroupPath, err := e.ensureCgroup(pid)
	if err != nil {
		return err
	}

	// Set CPU quota and period (cgroups v2)
	cpuMaxPath := filepath.Join(cgroupPath, "cpu.max")
	cpuMaxValue := fmt.Sprintf("%d %d", quota, period)
	if err := ioutil.WriteFile(cpuMaxPath, []byte(cpuMaxValue), 0644); err != nil {
		// Try cgroups v1 format
		cpuQuotaPath := filepath.Join(cgroupPath, "cpu.cfs_quota_us")
		cpuPeriodPath := filepath.Join(cgroupPath, "cpu.cfs_period_us")

		if err := ioutil.WriteFile(cpuQuotaPath, []byte(strconv.FormatInt(quota, 10)), 0644); err != nil {
			return errors.WrapFileSystem(err, "write", cpuQuotaPath).
				WithContext("pid", pid).
				WithContext("quota", quota).
				WithModule("plugin").
				WithOperation("LinuxResourceEnforcer.ApplyCPULimits")
		}
		if err := ioutil.WriteFile(cpuPeriodPath, []byte(strconv.FormatInt(period, 10)), 0644); err != nil {
			return errors.WrapFileSystem(err, "write", cpuPeriodPath).
				WithContext("pid", pid).
				WithContext("period", period).
				WithModule("plugin").
				WithOperation("LinuxResourceEnforcer.ApplyCPULimits")
		}
	}

	// Add process to cgroup
	return e.addProcessToCgroup(pid, cgroupPath)
}

// ApplyMemoryLimits applies memory limits using cgroups
func (e *LinuxResourceEnforcer) ApplyMemoryLimits(pid int, limit, swap int64) error {
	cgroupPath, err := e.ensureCgroup(pid)
	if err != nil {
		return err
	}

	// Set memory limit (cgroups v2)
	memMaxPath := filepath.Join(cgroupPath, "memory.max")
	if err := ioutil.WriteFile(memMaxPath, []byte(strconv.FormatInt(limit, 10)), 0644); err != nil {
		// Try cgroups v1 format
		memLimitPath := filepath.Join(cgroupPath, "memory.limit_in_bytes")
		if err := ioutil.WriteFile(memLimitPath, []byte(strconv.FormatInt(limit, 10)), 0644); err != nil {
			return errors.WrapFileSystem(err, "write", memLimitPath).
				WithContext("pid", pid).
				WithContext("limit", limit).
				WithModule("plugin").
				WithOperation("LinuxResourceEnforcer.ApplyMemoryLimits")
		}
	}

	// Set swap limit (if supported)
	swapMaxPath := filepath.Join(cgroupPath, "memory.swap.max")
	if _, err := os.Stat(swapMaxPath); err == nil {
		_ = ioutil.WriteFile(swapMaxPath, []byte(strconv.FormatInt(swap, 10)), 0644)
	}

	return e.addProcessToCgroup(pid, cgroupPath)
}

// ApplyIOLimits applies I/O limits using cgroups
func (e *LinuxResourceEnforcer) ApplyIOLimits(pid int, readBPS, writeBPS, readIOPS, writeIOPS int64) error {
	cgroupPath, err := e.ensureCgroup(pid)
	if err != nil {
		return err
	}

	// Get the major:minor device numbers for the root device
	// This is simplified - in production, you'd determine the actual device
	device := "8:0" // Typical for /dev/sda

	// Set I/O limits (cgroups v2)
	ioMaxPath := filepath.Join(cgroupPath, "io.max")

	// Format: <device> rbps=<bytes> wbps=<bytes> riops=<iops> wiops=<iops>
	ioLimits := []string{}
	if readBPS > 0 {
		ioLimits = append(ioLimits, fmt.Sprintf("%s rbps=%d", device, readBPS))
	}
	if writeBPS > 0 {
		ioLimits = append(ioLimits, fmt.Sprintf("%s wbps=%d", device, writeBPS))
	}
	if readIOPS > 0 {
		ioLimits = append(ioLimits, fmt.Sprintf("%s riops=%d", device, readIOPS))
	}
	if writeIOPS > 0 {
		ioLimits = append(ioLimits, fmt.Sprintf("%s wiops=%d", device, writeIOPS))
	}

	if len(ioLimits) > 0 {
		ioConfig := strings.Join(ioLimits, "\n")
		if err := ioutil.WriteFile(ioMaxPath, []byte(ioConfig), 0644); err != nil {
			// I/O limits might not be available on all systems
			// Log warning but don't fail
			return nil
		}
	}

	return e.addProcessToCgroup(pid, cgroupPath)
}

// ApplyProcessLimits applies process limits using both cgroups and setrlimit
func (e *LinuxResourceEnforcer) ApplyProcessLimits(pid int, maxProcs, maxFiles, maxThreads int) error {
	cgroupPath, err := e.ensureCgroup(pid)
	if err != nil {
		return err
	}

	// Set PID limit (cgroups v2)
	pidsMaxPath := filepath.Join(cgroupPath, "pids.max")
	if err := ioutil.WriteFile(pidsMaxPath, []byte(strconv.Itoa(maxProcs)), 0644); err != nil {
		// Try cgroups v1
		pidsMaxPath = filepath.Join(cgroupPath, "pids", "pids.max")
		if err := os.MkdirAll(filepath.Dir(pidsMaxPath), 0755); err == nil {
			_ = ioutil.WriteFile(pidsMaxPath, []byte(strconv.Itoa(maxProcs)), 0644)
		}
	}

	// Also use setrlimit for the current process
	if maxFiles > 0 {
		rlim := &syscall.Rlimit{
			Cur: uint64(maxFiles),
			Max: uint64(maxFiles),
		}
		_ = syscall.Setrlimit(syscall.RLIMIT_NOFILE, rlim)
	}

	if maxProcs > 0 {
		rlim := &syscall.Rlimit{
			Cur: uint64(maxProcs),
			Max: uint64(maxProcs),
		}
		// RLIMIT_NPROC: const defined as 6 on Linux
		// Using constant directly as syscall.RLIMIT_NPROC is not available on all platforms
		const RLIMIT_NPROC = 6
		_ = syscall.Setrlimit(RLIMIT_NPROC, rlim)
	}

	return e.addProcessToCgroup(pid, cgroupPath)
}

// ApplyNetworkLimits applies network limits (requires tc or eBPF)
func (e *LinuxResourceEnforcer) ApplyNetworkLimits(pid int, inBPS, outBPS int64) error {
	// Network limits are complex and typically require:
	// 1. Network namespaces
	// 2. Traffic control (tc) commands
	// 3. Or eBPF programs
	// This is a simplified placeholder
	return nil
}

// GetResourceUsage gets current resource usage from /proc
func (e *LinuxResourceEnforcer) GetResourceUsage(pid int) (*ResourceUsage, error) {
	usage := &ResourceUsage{
		Timestamp: time.Now(),
	}

	// Read CPU stats from /proc/[pid]/stat
	statPath := fmt.Sprintf("/proc/%d/stat", pid)
	statData, err := ioutil.ReadFile(statPath)
	if err != nil {
		return nil, errors.WrapFileSystem(err, "read", statPath).
			WithContext("pid", pid).
			WithModule("plugin").
			WithOperation("LinuxResourceEnforcer.GetResourceUsage")
	}

	// Parse stat file (simplified - actual parsing is more complex)
	fields := strings.Fields(string(statData))
	if len(fields) > 14 {
		// Field 14 is utime (user CPU time)
		// Field 15 is stime (system CPU time)
		utime, _ := strconv.ParseUint(fields[13], 10, 64)
		stime, _ := strconv.ParseUint(fields[14], 10, 64)

		// Convert to percentage (simplified calculation)
		totalTime := utime + stime
		usage.CPUPercent = float64(totalTime) / 100.0
	}

	// Read memory stats from /proc/[pid]/status
	statusPath := fmt.Sprintf("/proc/%d/status", pid)
	statusData, err := ioutil.ReadFile(statusPath)
	if err != nil {
		return usage, nil
	}

	lines := strings.Split(string(statusData), "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "VmRSS:") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				memKB, _ := strconv.ParseUint(fields[1], 10, 64)
				usage.MemoryBytes = memKB * 1024
			}
		} else if strings.HasPrefix(line, "Threads:") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				usage.NumThreads, _ = strconv.Atoi(fields[1])
			}
		}
	}

	// Count file descriptors
	fdPath := fmt.Sprintf("/proc/%d/fd", pid)
	if fds, err := ioutil.ReadDir(fdPath); err == nil {
		usage.NumFDs = len(fds)
	}

	// Read I/O stats from /proc/[pid]/io (if available)
	ioPath := fmt.Sprintf("/proc/%d/io", pid)
	if ioData, err := ioutil.ReadFile(ioPath); err == nil {
		lines := strings.Split(string(ioData), "\n")
		for _, line := range lines {
			if strings.HasPrefix(line, "read_bytes:") {
				fields := strings.Fields(line)
				if len(fields) >= 2 {
					usage.DiskReadBytes, _ = strconv.ParseUint(fields[1], 10, 64)
				}
			} else if strings.HasPrefix(line, "write_bytes:") {
				fields := strings.Fields(line)
				if len(fields) >= 2 {
					usage.DiskWriteBytes, _ = strconv.ParseUint(fields[1], 10, 64)
				}
			}
		}
	}

	return usage, nil
}

// Cleanup removes cgroup for a process
func (e *LinuxResourceEnforcer) Cleanup(pid int) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	cgroupPath, exists := e.pids[pid]
	if !exists {
		return nil
	}

	// Remove process from cgroup
	delete(e.pids, pid)

	// Try to remove the cgroup directory
	// This will fail if there are still processes in it
	_ = os.RemoveAll(cgroupPath)

	return nil
}

// ensureCgroup creates a cgroup for the process if it doesn't exist
func (e *LinuxResourceEnforcer) ensureCgroup(pid int) (string, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	// Check if we already have a cgroup for this PID
	if cgroupPath, exists := e.pids[pid]; exists {
		return cgroupPath, nil
	}

	// Create a new cgroup for this plugin
	cgroupName := fmt.Sprintf("gometa-plugin-%d", pid)
	cgroupPath := filepath.Join(e.cgroupPath, cgroupName)

	// Create the cgroup directory
	if err := os.MkdirAll(cgroupPath, 0755); err != nil {
		// Might need root privileges
		return "", errors.WrapFileSystem(err, "mkdir", cgroupPath).
			WithContext("pid", pid).
			WithContext("note", "may need root privileges").
			WithModule("plugin").
			WithOperation("LinuxResourceEnforcer.ensureCgroup")
	}

	// Enable controllers (cgroups v2)
	subtreeControlPath := filepath.Join(e.cgroupPath, "cgroup.subtree_control")
	if _, err := os.Stat(subtreeControlPath); err == nil {
		controllers := "+cpu +memory +io +pids"
		_ = ioutil.WriteFile(subtreeControlPath, []byte(controllers), 0644)
	}

	e.pids[pid] = cgroupPath
	return cgroupPath, nil
}

// addProcessToCgroup adds a process to a cgroup
func (e *LinuxResourceEnforcer) addProcessToCgroup(pid int, cgroupPath string) error {
	// Write PID to cgroup.procs (cgroups v2) or tasks (cgroups v1)
	procsPath := filepath.Join(cgroupPath, "cgroup.procs")
	if err := ioutil.WriteFile(procsPath, []byte(strconv.Itoa(pid)), 0644); err != nil {
		// Try cgroups v1
		tasksPath := filepath.Join(cgroupPath, "tasks")
		if err := ioutil.WriteFile(tasksPath, []byte(strconv.Itoa(pid)), 0644); err != nil {
			return errors.WrapFileSystem(err, "write", tasksPath).
				WithContext("pid", pid).
				WithContext("cgroup_path", cgroupPath).
				WithModule("plugin").
				WithOperation("LinuxResourceEnforcer.addProcessToCgroup")
		}
	}
	return nil
}
