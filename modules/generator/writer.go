package generator

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/kousha/gometa/errors"
)

// ConflictStrategy defines how to handle existing files
type ConflictStrategy int

const (
	// ConflictOverwrite replaces existing files
	ConflictOverwrite ConflictStrategy = iota

	// ConflictSkip leaves existing files unchanged
	ConflictSkip

	// ConflictBackup creates backup of existing file before overwriting
	ConflictBackup

	// ConflictPrompt asks user for action (for future CLI integration)
	ConflictPrompt
)

// String returns string representation of conflict strategy
func (c ConflictStrategy) String() string {
	switch c {
	case ConflictOverwrite:
		return "overwrite"
	case ConflictSkip:
		return "skip"
	case ConflictBackup:
		return "backup"
	case ConflictPrompt:
		return "prompt"
	default:
		return "unknown"
	}
}

// WriteAction represents the action taken when writing a file
type WriteAction int

const (
	// ActionCreated indicates a new file was created
	ActionCreated WriteAction = iota

	// ActionOverwritten indicates an existing file was replaced
	ActionOverwritten

	// ActionSkipped indicates an existing file was left unchanged
	ActionSkipped

	// ActionBackedUp indicates an existing file was backed up
	ActionBackedUp

	// ActionError indicates an error occurred
	ActionError
)

// String returns string representation of write action
func (a WriteAction) String() string {
	switch a {
	case ActionCreated:
		return "created"
	case ActionOverwritten:
		return "overwritten"
	case ActionSkipped:
		return "skipped"
	case ActionBackedUp:
		return "backed_up"
	case ActionError:
		return "error"
	default:
		return "unknown"
	}
}

// WriterConfig holds configuration for the file writer
type WriterConfig struct {
	// BasePath is the base directory for all generated files
	BasePath string

	// ConflictStrategy determines how to handle existing files
	ConflictStrategy ConflictStrategy

	// CreateDirs creates parent directories if they don't exist
	CreateDirs bool

	// AtomicWrites uses atomic write operations (write to temp, then rename)
	AtomicWrites bool

	// BackupExtension is the extension for backup files (e.g., ".bak")
	BackupExtension string

	// FilePermissions is the permission mode for created files
	FilePermissions os.FileMode

	// DirPermissions is the permission mode for created directories
	DirPermissions os.FileMode
}

// DefaultWriterConfig returns a writer config with sensible defaults
func DefaultWriterConfig() *WriterConfig {
	return &WriterConfig{
		BasePath:         "./generated",
		ConflictStrategy: ConflictOverwrite,
		CreateDirs:       true,
		AtomicWrites:     true,
		BackupExtension:  ".bak",
		FilePermissions:  0644,
		DirPermissions:   0755,
	}
}

// Validate checks if the writer config is valid
func (c *WriterConfig) Validate() error {
	if c.BasePath == "" {
		return errors.NewInvalidConfig("writer base path cannot be empty").
			WithModule("generator").
			WithOperation("Validate")
	}

	if c.BackupExtension == "" && c.ConflictStrategy == ConflictBackup {
		return errors.NewInvalidConfig("backup extension required when using backup strategy").
			WithContext("conflict_strategy", c.ConflictStrategy.String()).
			WithModule("generator").
			WithOperation("Validate")
	}

	return nil
}

// FileWriter writes generated code to disk with conflict handling
type FileWriter struct {
	mu     sync.RWMutex
	config *WriterConfig
	stats  *WriteStats
}

// NewFileWriter creates a new file writer with given configuration
func NewFileWriter(config *WriterConfig) *FileWriter {
	if config == nil {
		config = DefaultWriterConfig()
	}

	return &FileWriter{
		config: config,
		stats:  NewWriteStats(),
	}
}

// Write writes a single generation result to disk
func (w *FileWriter) Write(result *GenerationResult) (*WriteResult, error) {
	if result == nil {
		return nil, errors.NewInvalidInput("generation_result", "cannot be nil").
			WithModule("generator").
			WithOperation("Write")
	}

	if !result.Success {
		return nil, errors.NewInternal("cannot write failed generation result").
			WithCause(result.Error).
			WithContext("struct_name", result.StructName).
			WithContext("target", string(result.Target)).
			WithModule("generator").
			WithOperation("Write")
	}

	startTime := time.Now()

	// Determine final file path
	filePath := w.determineFilePath(result)

	// Check if file exists
	fileExists := w.fileExists(filePath)

	// Handle conflict if file exists
	if fileExists {
		action, err := w.handleConflict(filePath)
		if err != nil {
			writeResult := &WriteResult{
				Path:     filePath,
				Action:   ActionError,
				Error:    err,
				Duration: time.Since(startTime),
			}
			w.updateStats(writeResult)
			return writeResult, err
		}

		if action == ActionSkipped {
			writeResult := &WriteResult{
				Path:     filePath,
				Action:   ActionSkipped,
				Duration: time.Since(startTime),
			}
			w.updateStats(writeResult)
			return writeResult, nil
		}
	}

	// Create parent directories if needed
	if w.config.CreateDirs {
		dir := filepath.Dir(filePath)
		if err := os.MkdirAll(dir, w.config.DirPermissions); err != nil {
			fileErr := errors.NewFileSystem("create_directory", dir, "failed to create directory").
				WithCause(err).
				WithContext("permissions", fmt.Sprintf("%o", w.config.DirPermissions)).
				WithModule("generator").
				WithOperation("Write")
			writeResult := &WriteResult{
				Path:     filePath,
				Action:   ActionError,
				Error:    fileErr,
				Duration: time.Since(startTime),
			}
			w.updateStats(writeResult)
			return writeResult, writeResult.Error
		}
	}

	// Write the file
	if err := w.writeFile(filePath, []byte(result.Content)); err != nil {
		fileErr := errors.NewFileSystem("write_file", filePath, "failed to write file").
			WithCause(err).
			WithContext("content_size", len(result.Content)).
			WithContext("atomic_writes", w.config.AtomicWrites).
			WithModule("generator").
			WithOperation("Write")
		writeResult := &WriteResult{
			Path:     filePath,
			Action:   ActionError,
			Error:    fileErr,
			Duration: time.Since(startTime),
		}
		w.updateStats(writeResult)
		return writeResult, writeResult.Error
	}

	// Determine action
	action := ActionCreated
	if fileExists {
		if w.config.ConflictStrategy == ConflictBackup {
			action = ActionBackedUp
		} else {
			action = ActionOverwritten
		}
	}

	writeResult := &WriteResult{
		Path:     filePath,
		Action:   action,
		Size:     len(result.Content),
		Duration: time.Since(startTime),
	}

	w.updateStats(writeResult)

	return writeResult, nil
}

// WriteBatch writes multiple generation results to disk
func (w *FileWriter) WriteBatch(results []*GenerationResult) ([]*WriteResult, error) {
	if len(results) == 0 {
		return nil, nil
	}

	writeResults := make([]*WriteResult, 0, len(results))
	var firstError error

	for _, result := range results {
		if result == nil {
			continue
		}

		writeResult, err := w.Write(result)
		if err != nil && firstError == nil {
			firstError = err
		}

		if writeResult != nil {
			writeResults = append(writeResults, writeResult)
		}
	}

	return writeResults, firstError
}

// determineFilePath resolves the final file path for a generation result
func (w *FileWriter) determineFilePath(result *GenerationResult) string {
	// If result already has absolute path, use it
	if filepath.IsAbs(result.FilePath) {
		return result.FilePath
	}

	// Migrations should be relative to project root, not generated directory
	// This allows migrations to be stored in ./database/migrations instead of ./generated/database/migrations
	if result.Target == TargetMigration {
		return result.FilePath
	}

	// All other generated files go in the generated directory (BasePath)
	return filepath.Join(w.config.BasePath, result.FilePath)
}

// fileExists checks if a file exists
func (w *FileWriter) fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// handleConflict handles file conflicts based on strategy
func (w *FileWriter) handleConflict(path string) (WriteAction, error) {
	switch w.config.ConflictStrategy {
	case ConflictOverwrite:
		return ActionOverwritten, nil

	case ConflictSkip:
		return ActionSkipped, nil

	case ConflictBackup:
		backupPath := path + w.config.BackupExtension
		if err := os.Rename(path, backupPath); err != nil {
			return ActionError, errors.NewFileSystem("backup_file", path, "failed to backup file").
				WithCause(err).
				WithContext("backup_path", backupPath).
				WithModule("generator").
				WithOperation("handleConflict")
		}
		return ActionBackedUp, nil

	case ConflictPrompt:
		// For future implementation with CLI
		return ActionError, errors.NewInternal("prompt strategy not yet implemented").
			WithContext("conflict_strategy", "prompt").
			WithModule("generator").
			WithOperation("handleConflict")

	default:
		return ActionError, errors.NewInvalidInput("conflict_strategy", fmt.Sprintf("unknown: %d", w.config.ConflictStrategy)).
			WithContext("strategy_value", w.config.ConflictStrategy).
			WithModule("generator").
			WithOperation("handleConflict")
	}
}

// writeFile writes content to a file, using atomic writes if enabled
func (w *FileWriter) writeFile(path string, content []byte) error {
	if w.config.AtomicWrites {
		return w.atomicWriteFile(path, content)
	}

	return os.WriteFile(path, content, w.config.FilePermissions)
}

// atomicWriteFile writes to a temporary file, then renames it atomically
func (w *FileWriter) atomicWriteFile(path string, content []byte) error {
	// Create temp file in same directory
	dir := filepath.Dir(path)
	tempFile, err := os.CreateTemp(dir, ".gometa-*.tmp")
	if err != nil {
		return errors.NewFileSystem("create_temp", dir, "failed to create temp file").
			WithCause(err).
			WithContext("target_file", path).
			WithModule("generator").
			WithOperation("atomicWriteFile")
	}

	tempPath := tempFile.Name()

	// Ensure temp file is removed on error
	defer func() {
		if tempFile != nil {
			_ = tempFile.Close()
			_ = os.Remove(tempPath)
		}
	}()

	// Write content to temp file
	if _, err := tempFile.Write(content); err != nil {
		return errors.NewFileSystem("write_temp", tempPath, "failed to write temp file").
			WithCause(err).
			WithContext("content_size", len(content)).
			WithModule("generator").
			WithOperation("atomicWriteFile")
	}

	// Sync to ensure data is written to disk
	if err := tempFile.Sync(); err != nil {
		return fmt.Errorf("failed to sync temp file: %w", err)
	}

	// Close temp file before renaming
	if err := tempFile.Close(); err != nil {
		return fmt.Errorf("failed to close temp file: %w", err)
	}

	// Set correct permissions
	if err := os.Chmod(tempPath, w.config.FilePermissions); err != nil {
		return fmt.Errorf("failed to set file permissions: %w", err)
	}

	// Atomic rename
	if err := os.Rename(tempPath, path); err != nil {
		return fmt.Errorf("failed to rename temp file: %w", err)
	}

	// Mark temp file as nil so deferred cleanup doesn't remove it
	tempFile = nil

	return nil
}

// GetStats returns write statistics
func (w *FileWriter) GetStats() *WriteStats {
	w.mu.RLock()
	defer w.mu.RUnlock()

	return w.stats.Copy()
}

// updateStats updates write statistics (thread-safe)
func (w *FileWriter) updateStats(result *WriteResult) {
	w.mu.Lock()
	defer w.mu.Unlock()

	w.stats.Update(result)
}

// CreateDirectoryStructure creates the complete directory structure for generated files
func (w *FileWriter) CreateDirectoryStructure() error {
	if !w.config.CreateDirs {
		return fmt.Errorf("directory creation disabled in config")
	}

	// Standard directory structure
	dirs := []string{
		"models",
		"handlers",
		"services",
		"repositories",
		"validators",
		"dto",
		"migrations",
		"tests",
	}

	for _, dir := range dirs {
		fullPath := filepath.Join(w.config.BasePath, dir)
		if err := os.MkdirAll(fullPath, w.config.DirPermissions); err != nil {
			return fmt.Errorf("failed to create directory %s: %w", fullPath, err)
		}
	}

	return nil
}

// WriteResult represents the result of writing a single file
type WriteResult struct {
	// Path is the absolute path to the written file
	Path string

	// Action is what action was taken
	Action WriteAction

	// Size is the byte size of the written file
	Size int

	// Error contains any error that occurred
	Error error

	// Duration is how long the write operation took
	Duration time.Duration
}

// String returns formatted result representation
func (r *WriteResult) String() string {
	if r.Error != nil {
		return fmt.Sprintf("WriteResult{Path: %s, Action: %s, Error: %v}", r.Path, r.Action, r.Error)
	}
	return fmt.Sprintf("WriteResult{Path: %s, Action: %s, Size: %d bytes, Duration: %v}",
		r.Path, r.Action, r.Size, r.Duration)
}

// WriteStats aggregates statistics about file write operations
type WriteStats struct {
	mu sync.RWMutex

	// TotalFiles is the total number of write operations
	TotalFiles int

	// Created is the number of new files created
	Created int

	// Overwritten is the number of files overwritten
	Overwritten int

	// Skipped is the number of files skipped
	Skipped int

	// BackedUp is the number of files backed up
	BackedUp int

	// Errors is the number of write errors
	Errors int

	// TotalBytes is the total byte size written
	TotalBytes int64

	// Duration is the total time spent writing
	Duration time.Duration
}

// NewWriteStats creates a new write statistics aggregator
func NewWriteStats() *WriteStats {
	return &WriteStats{}
}

// Update updates statistics with a write result
func (s *WriteStats) Update(result *WriteResult) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.TotalFiles++
	s.Duration += result.Duration

	switch result.Action {
	case ActionCreated:
		s.Created++
		s.TotalBytes += int64(result.Size)
	case ActionOverwritten:
		s.Overwritten++
		s.TotalBytes += int64(result.Size)
	case ActionSkipped:
		s.Skipped++
	case ActionBackedUp:
		s.BackedUp++
		s.TotalBytes += int64(result.Size)
	case ActionError:
		s.Errors++
	}
}

// Copy creates a thread-safe copy of statistics
func (s *WriteStats) Copy() *WriteStats {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return &WriteStats{
		TotalFiles:  s.TotalFiles,
		Created:     s.Created,
		Overwritten: s.Overwritten,
		Skipped:     s.Skipped,
		BackedUp:    s.BackedUp,
		Errors:      s.Errors,
		TotalBytes:  s.TotalBytes,
		Duration:    s.Duration,
	}
}

// String returns formatted statistics
func (s *WriteStats) String() string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return fmt.Sprintf(
		"WriteStats{Total: %d, Created: %d, Overwritten: %d, Skipped: %d, BackedUp: %d, Errors: %d, Size: %d bytes, Duration: %v}",
		s.TotalFiles, s.Created, s.Overwritten, s.Skipped, s.BackedUp, s.Errors, s.TotalBytes, s.Duration,
	)
}

// SuccessCount returns the number of successful writes
func (s *WriteStats) SuccessCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.Created + s.Overwritten + s.BackedUp
}

// SuccessRate returns the success rate as a percentage
func (s *WriteStats) SuccessRate() float64 {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.TotalFiles == 0 {
		return 0.0
	}

	successCount := s.Created + s.Overwritten + s.BackedUp
	return float64(successCount) / float64(s.TotalFiles) * 100.0
}
