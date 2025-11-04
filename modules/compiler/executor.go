package compiler

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// BuildExecutor executes go build commands
type BuildExecutor struct {
	verbose bool
	timeout time.Duration
}

// NewBuildExecutor creates a new build executor
func NewBuildExecutor(verbose bool, timeout time.Duration) *BuildExecutor {
	return &BuildExecutor{
		verbose: verbose,
		timeout: timeout,
	}
}

// Execute executes a single build command
func (e *BuildExecutor) Execute(cmd *BuildCommand) *BuildOutput {
	start := time.Now()

	output := &BuildOutput{
		Success:  false,
		Duration: 0,
	}

	// Build the command
	args := []string{"build"}
	args = append(args, cmd.BuildFlags...)

	// Add linker flags
	if len(cmd.LDFlags) > 0 {
		ldflags := strings.Join(cmd.LDFlags, " ")
		args = append(args, "-ldflags", ldflags)
	}

	// Add output path
	if cmd.Output != "" {
		args = append(args, "-o", cmd.Output)
	}

	// Add package
	args = append(args, cmd.Package)

	// Create command
	var buildCmd *exec.Cmd
	if e.timeout > 0 {
		ctx, cancel := context.WithTimeout(context.Background(), e.timeout)
		defer cancel()
		buildCmd = exec.CommandContext(ctx, "go", args...)
	} else {
		buildCmd = exec.Command("go", args...)
	}

	// Set working directory
	if cmd.WorkDir != "" {
		buildCmd.Dir = cmd.WorkDir
	}

	// Set environment
	env := os.Environ()
	for key, value := range cmd.Env {
		env = append(env, fmt.Sprintf("%s=%s", key, value))
	}
	buildCmd.Env = env

	// Capture output
	var stdout, stderr bytes.Buffer
	buildCmd.Stdout = &stdout
	buildCmd.Stderr = &stderr

	// Execute
	err := buildCmd.Run()

	output.Stdout = stdout.String()
	output.Stderr = stderr.String()
	output.Duration = time.Since(start)

	if err != nil {
		output.Error = fmt.Errorf("build failed: %w", err)
		output.Success = false
		return output
	}

	// Get binary info
	if cmd.Output != "" {
		binary, err := e.getBinaryInfo(cmd.Output)
		if err != nil {
			output.Error = fmt.Errorf("failed to get binary info: %w", err)
			output.Success = false
			return output
		}
		output.Binary = binary
	}

	output.Success = true
	return output
}

// ExecuteParallel executes multiple build commands in parallel
func (e *BuildExecutor) ExecuteParallel(cmds []*BuildCommand, maxParallel int) []*BuildOutput {
	results := make([]*BuildOutput, len(cmds))
	sem := make(chan struct{}, maxParallel)

	for i, cmd := range cmds {
		sem <- struct{}{} // Acquire semaphore
		go func(idx int, command *BuildCommand) {
			defer func() { <-sem }() // Release semaphore
			results[idx] = e.Execute(command)
		}(i, cmd)
	}

	// Wait for all to complete
	for i := 0; i < cap(sem); i++ {
		sem <- struct{}{}
	}

	return results
}

// getBinaryInfo retrieves information about a compiled binary
func (e *BuildExecutor) getBinaryInfo(path string) (*BinaryInfo, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("stat failed: %w", err)
	}

	// Calculate checksum
	checksum, err := e.calculateChecksum(path)
	if err != nil {
		return nil, fmt.Errorf("checksum calculation failed: %w", err)
	}

	return &BinaryInfo{
		Name:      filepath.Base(path),
		Path:      path,
		Size:      info.Size(),
		Checksum:  checksum,
		BuildTime: time.Now(),
	}, nil
}

// calculateChecksum calculates the SHA256 checksum of a file
func (e *BuildExecutor) calculateChecksum(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer func() { _ = file.Close() }() // Explicitly ignore close error for read-only operations

	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}

	return fmt.Sprintf("%x", hash.Sum(nil)), nil
}
