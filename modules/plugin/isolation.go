package plugin

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"sync"
	"syscall"
	"time"

	"github.com/kousha/gometa/errors"
)

// ProcessIsolator provides process-level isolation for plugins
type ProcessIsolator struct {
	// Configuration
	enabled   bool
	uid       int    // User ID to run as
	gid       int    // Group ID to run as
	workDir   string // Working directory for plugin
	chrootDir string // Chroot jail directory (if supported)

	// Platform-specific options
	useNamespaces bool     // Linux: use namespaces
	useSandbox    bool     // macOS: use sandbox_init
	capabilities  []string // Linux: capabilities to retain

	// Process management
	processes map[string]*isolatedProcess
	mu        sync.RWMutex
}

// isolatedProcess represents an isolated plugin process
type isolatedProcess struct {
	pluginID  string
	cmd       *exec.Cmd
	pid       int
	startTime time.Time
	sandbox   *SecuritySandbox
	monitor   *ProcessMonitor

	// Communication
	stdin  *os.File
	stdout *os.File
	stderr *os.File

	// State
	running bool
	mu      sync.Mutex
}

// ProcessMonitor monitors an isolated process
type ProcessMonitor struct {
	pid         int
	cpuUsage    float64
	memoryUsage uint64
	lastCheck   time.Time
	ctx         context.Context
	cancel      context.CancelFunc
}

// IsolationConfig configures process isolation
type IsolationConfig struct {
	Enabled       bool
	UID           int
	GID           int
	WorkDir       string
	ChrootDir     string
	UseNamespaces bool
	UseSandbox    bool
	Capabilities  []string
}

// NewProcessIsolator creates a new process isolator
func NewProcessIsolator(config *IsolationConfig) *ProcessIsolator {
	if config == nil {
		config = DefaultIsolationConfig()
	}

	return &ProcessIsolator{
		enabled:       config.Enabled,
		uid:           config.UID,
		gid:           config.GID,
		workDir:       config.WorkDir,
		chrootDir:     config.ChrootDir,
		useNamespaces: config.UseNamespaces && runtime.GOOS == "linux",
		useSandbox:    config.UseSandbox && runtime.GOOS == "darwin",
		capabilities:  config.Capabilities,
		processes:     make(map[string]*isolatedProcess),
	}
}

// DefaultIsolationConfig returns default isolation configuration
func DefaultIsolationConfig() *IsolationConfig {
	return &IsolationConfig{
		Enabled:       true,
		UID:           -1, // Don't change by default
		GID:           -1, // Don't change by default
		WorkDir:       "/tmp/gometa-plugins",
		UseNamespaces: runtime.GOOS == "linux",
		UseSandbox:    runtime.GOOS == "darwin",
		Capabilities:  []string{}, // No special capabilities by default
	}
}

// StartIsolatedPlugin starts a plugin in an isolated process
func (i *ProcessIsolator) StartIsolatedPlugin(ctx context.Context, pluginID string, pluginPath string, args []string, sandbox *SecuritySandbox) error {
	if !i.enabled {
		return errors.NewInvalidInput("process isolation", "process isolation is disabled").
			WithContext("plugin_id", pluginID).
			WithModule("plugin").
			WithOperation("ProcessIsolator.StartIsolatedPlugin")
	}

	i.mu.Lock()
	defer i.mu.Unlock()

	// Check if already running
	if proc, exists := i.processes[pluginID]; exists && proc.running {
		return errors.NewInvalidInput("plugin state", "plugin is already running").
			WithContext("plugin_id", pluginID).
			WithModule("plugin").
			WithOperation("ProcessIsolator.StartIsolatedPlugin")
	}

	// Create work directory
	workDir := fmt.Sprintf("%s/%s", i.workDir, pluginID)
	if err := os.MkdirAll(workDir, 0755); err != nil {
		return errors.WrapFileSystem(err, "mkdir", workDir).
			WithContext("plugin_id", pluginID).
			WithModule("plugin").
			WithOperation("ProcessIsolator.StartIsolatedPlugin")
	}

	// Build command
	cmd := exec.CommandContext(ctx, pluginPath, args...)
	cmd.Dir = workDir

	// Apply isolation based on platform
	if err := i.applyIsolation(cmd); err != nil {
		return errors.WrapInternal(err, "failed to apply isolation").
			WithContext("plugin_id", pluginID).
			WithContext("plugin_path", pluginPath).
			WithModule("plugin").
			WithOperation("ProcessIsolator.StartIsolatedPlugin")
	}

	// Setup pipes for communication
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return errors.WrapInternal(err, "failed to create stdin pipe").
			WithContext("plugin_id", pluginID).
			WithModule("plugin").
			WithOperation("ProcessIsolator.StartIsolatedPlugin")
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return errors.WrapInternal(err, "failed to create stdout pipe").
			WithContext("plugin_id", pluginID).
			WithModule("plugin").
			WithOperation("ProcessIsolator.StartIsolatedPlugin")
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		return errors.WrapInternal(err, "failed to create stderr pipe").
			WithContext("plugin_id", pluginID).
			WithModule("plugin").
			WithOperation("ProcessIsolator.StartIsolatedPlugin")
	}

	// Start the process
	if err := cmd.Start(); err != nil {
		return errors.WrapInternal(err, "failed to start plugin process").
			WithContext("plugin_id", pluginID).
			WithContext("plugin_path", pluginPath).
			WithModule("plugin").
			WithOperation("ProcessIsolator.StartIsolatedPlugin")
	}

	// Create process monitor
	monCtx, monCancel := context.WithCancel(context.Background())
	monitor := &ProcessMonitor{
		pid:       cmd.Process.Pid,
		lastCheck: time.Now(),
		ctx:       monCtx,
		cancel:    monCancel,
	}

	// Store process info
	proc := &isolatedProcess{
		pluginID:  pluginID,
		cmd:       cmd,
		pid:       cmd.Process.Pid,
		startTime: time.Now(),
		sandbox:   sandbox,
		monitor:   monitor,
		stdin:     stdin.(*os.File),
		stdout:    stdout.(*os.File),
		stderr:    stderr.(*os.File),
		running:   true,
	}

	i.processes[pluginID] = proc

	// Start monitoring
	go i.monitorProcess(proc)

	return nil
}

// StopIsolatedPlugin stops an isolated plugin process
func (i *ProcessIsolator) StopIsolatedPlugin(pluginID string, timeout time.Duration) error {
	i.mu.Lock()
	proc, exists := i.processes[pluginID]
	if !exists {
		i.mu.Unlock()
		return errors.NewNotFound("plugin process", pluginID).
			WithModule("plugin").
			WithOperation("ProcessIsolator.StopIsolatedPlugin")
	}
	i.mu.Unlock()

	proc.mu.Lock()
	defer proc.mu.Unlock()

	if !proc.running {
		return errors.NewInvalidInput("plugin state", "plugin is not running").
			WithContext("plugin_id", pluginID).
			WithModule("plugin").
			WithOperation("ProcessIsolator.StopIsolatedPlugin")
	}

	// Try graceful shutdown first
	if proc.cmd.Process != nil {
		// Send SIGTERM
		if err := proc.cmd.Process.Signal(syscall.SIGTERM); err != nil {
			// Process might already be dead
			proc.running = false
			return nil
		}

		// Wait for timeout
		done := make(chan error, 1)
		go func() {
			done <- proc.cmd.Wait()
		}()

		select {
		case <-done:
			// Process exited gracefully
		case <-time.After(timeout):
			// Force kill after timeout (ignore kill errors)
			_ = proc.cmd.Process.Kill()
			<-done
		}
	}

	// Stop monitoring
	if proc.monitor != nil {
		proc.monitor.cancel()
	}

	// Cleanup
	proc.running = false
	i.mu.Lock()
	delete(i.processes, pluginID)
	i.mu.Unlock()

	// Clean up work directory
	workDir := fmt.Sprintf("%s/%s", i.workDir, pluginID)
	_ = os.RemoveAll(workDir)

	return nil
}

// applyIsolation applies platform-specific isolation to the command
func (i *ProcessIsolator) applyIsolation(cmd *exec.Cmd) error {
	// Set user and group if specified
	if i.uid >= 0 || i.gid >= 0 {
		if cmd.SysProcAttr == nil {
			cmd.SysProcAttr = &syscall.SysProcAttr{}
		}

		if i.uid >= 0 {
			cmd.SysProcAttr.Credential = &syscall.Credential{
				Uid: uint32(i.uid),
			}
		}
		if i.gid >= 0 {
			if cmd.SysProcAttr.Credential == nil {
				cmd.SysProcAttr.Credential = &syscall.Credential{}
			}
			cmd.SysProcAttr.Credential.Gid = uint32(i.gid)
		}
	}

	// Apply platform-specific isolation
	switch runtime.GOOS {
	case "linux":
		return i.applyLinuxIsolation(cmd)
	case "darwin":
		return i.applyDarwinIsolation(cmd)
	default:
		// Basic isolation for other platforms
		return i.applyBasicIsolation(cmd)
	}
}

// applyLinuxIsolation applies Linux-specific isolation
func (i *ProcessIsolator) applyLinuxIsolation(cmd *exec.Cmd) error {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}

	// Note: Linux namespace isolation would be implemented here
	// but requires build tags and Linux-specific syscalls
	// This is a placeholder for cross-platform compatibility

	// Set process group for easier management
	cmd.SysProcAttr.Setpgid = true
	cmd.SysProcAttr.Pgid = 0

	return nil
}

// applyDarwinIsolation applies macOS-specific isolation
func (i *ProcessIsolator) applyDarwinIsolation(cmd *exec.Cmd) error {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}

	// Set process group for easier management
	cmd.SysProcAttr.Setpgid = true
	cmd.SysProcAttr.Pgid = 0

	// macOS sandbox will be applied via sandbox_init in a wrapper
	// This requires using a separate binary that calls sandbox_init
	if i.useSandbox {
		// Add environment variable to trigger sandboxing in wrapper
		cmd.Env = append(cmd.Env, "GOMETA_SANDBOX=1")
	}

	return nil
}

// applyBasicIsolation applies basic isolation for other platforms
func (i *ProcessIsolator) applyBasicIsolation(cmd *exec.Cmd) error {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}

	// Set process group for easier management
	cmd.SysProcAttr.Setpgid = true
	cmd.SysProcAttr.Pgid = 0

	return nil
}

// monitorProcess monitors an isolated process
func (i *ProcessIsolator) monitorProcess(proc *isolatedProcess) {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-proc.monitor.ctx.Done():
			return
		case <-ticker.C:
			if !i.checkProcessHealth(proc) {
				// Process died unexpectedly
				proc.mu.Lock()
				proc.running = false
				proc.mu.Unlock()

				// Notify sandbox about the failure
				if proc.sandbox != nil {
					proc.sandbox.recordViolation(proc.pluginID, "process", "process died unexpectedly", map[string]interface{}{
						"pid":    proc.pid,
						"uptime": time.Since(proc.startTime).Seconds(),
					})
				}

				// Cleanup
				i.mu.Lock()
				delete(i.processes, proc.pluginID)
				i.mu.Unlock()

				return
			}

			// Update resource usage stats
			i.updateResourceStats(proc)
		}
	}
}

// checkProcessHealth checks if a process is still alive
func (i *ProcessIsolator) checkProcessHealth(proc *isolatedProcess) bool {
	if proc.cmd.Process == nil {
		return false
	}

	// Try to send signal 0 (doesn't actually send a signal, just checks if process exists)
	err := proc.cmd.Process.Signal(syscall.Signal(0))
	return err == nil
}

// updateResourceStats updates resource usage statistics for a process
func (i *ProcessIsolator) updateResourceStats(proc *isolatedProcess) {
	// This is a simplified version
	// In production, we would read from /proc/[pid]/stat on Linux
	// or use platform-specific APIs

	proc.monitor.lastCheck = time.Now()

	// Update stats in sandbox if available
	if proc.sandbox != nil {
		usage, _ := proc.sandbox.GetResourceUsage(proc.pluginID)
		if usage != nil {
			// Update with actual process stats
			usage["process_uptime_seconds"] = time.Since(proc.startTime).Seconds()
			usage["pid"] = proc.pid
		}
	}
}

// GetProcessInfo returns information about an isolated process
func (i *ProcessIsolator) GetProcessInfo(pluginID string) (map[string]interface{}, error) {
	i.mu.RLock()
	proc, exists := i.processes[pluginID]
	i.mu.RUnlock()

	if !exists {
		return nil, errors.NewNotFound("plugin process", pluginID).
			WithModule("plugin").
			WithOperation("ProcessIsolator.GetProcessInfo")
	}

	proc.mu.Lock()
	defer proc.mu.Unlock()

	return map[string]interface{}{
		"plugin_id":      proc.pluginID,
		"pid":            proc.pid,
		"running":        proc.running,
		"start_time":     proc.startTime,
		"uptime_seconds": time.Since(proc.startTime).Seconds(),
		"cpu_usage":      proc.monitor.cpuUsage,
		"memory_usage":   proc.monitor.memoryUsage,
		"last_check":     proc.monitor.lastCheck,
	}, nil
}

// IsRunning checks if a plugin is running in isolation
func (i *ProcessIsolator) IsRunning(pluginID string) bool {
	i.mu.RLock()
	proc, exists := i.processes[pluginID]
	i.mu.RUnlock()

	if !exists {
		return false
	}

	proc.mu.Lock()
	defer proc.mu.Unlock()

	return proc.running
}

// StopAll stops all isolated plugin processes
func (i *ProcessIsolator) StopAll(timeout time.Duration) error {
	i.mu.RLock()
	pluginIDs := make([]string, 0, len(i.processes))
	for id := range i.processes {
		pluginIDs = append(pluginIDs, id)
	}
	i.mu.RUnlock()

	var lastErr error
	for _, id := range pluginIDs {
		if err := i.StopIsolatedPlugin(id, timeout); err != nil {
			lastErr = err
		}
	}

	return lastErr
}
