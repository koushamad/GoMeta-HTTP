package files

import (
	"fmt"
	"path/filepath"
	"time"
)

// BackupStrategy defines how backup files are named.
type BackupStrategy int

const (
	// BackupTimestamp appends timestamp to filename (file.txt -> file.txt.2025-01-15-120530)
	BackupTimestamp BackupStrategy = iota
	// BackupNumber appends incrementing number (file.txt -> file.txt.1, file.txt.2, etc.)
	BackupNumber
	// BackupExtension appends .bak extension (file.txt -> file.txt.bak)
	BackupExtension
)

// Backup creates a backup copy of the file using the specified strategy.
//
// Returns the path to the backup file.
//
// Example:
//
//	backupPath, err := files.Backup("/path/to/file.txt", files.BackupTimestamp)
func Backup(path string, strategy BackupStrategy) (string, error) {
	if err := MustBeFile(path); err != nil {
		return "", err
	}

	var backupPath string

	switch strategy {
	case BackupTimestamp:
		timestamp := time.Now().Format("2006-01-02-150405")
		backupPath = fmt.Sprintf("%s.%s", path, timestamp)

	case BackupNumber:
		backupPath = findNextNumberedBackup(path)

	case BackupExtension:
		backupPath = path + ".bak"
		// If .bak already exists, use numbered strategy
		if Exists(backupPath) {
			backupPath = findNextNumberedBackup(path + ".bak")
		}

	default:
		return "", fmt.Errorf("unknown backup strategy: %d", strategy)
	}

	// Copy the file to backup location
	if err := Copy(path, backupPath); err != nil {
		return "", fmt.Errorf("failed to create backup: %w", err)
	}

	return backupPath, nil
}

// BackupWithSuffix creates a backup with a custom suffix.
//
// Example:
//
//	backupPath, err := files.BackupWithSuffix("/path/to/file.txt", ".old")
//	// Creates: /path/to/file.txt.old
func BackupWithSuffix(path, suffix string) (string, error) {
	if err := MustBeFile(path); err != nil {
		return "", err
	}

	backupPath := path + suffix

	// If backup already exists, add number
	if Exists(backupPath) {
		backupPath = findNextNumberedBackup(backupPath)
	}

	if err := Copy(path, backupPath); err != nil {
		return "", fmt.Errorf("failed to create backup: %w", err)
	}

	return backupPath, nil
}

// RestoreBackup restores a file from its backup.
//
// Removes the original file and renames the backup.
//
// Example:
//
//	if err := files.RestoreBackup("/path/to/file.txt.bak", "/path/to/file.txt"); err != nil {
//	    return err
//	}
func RestoreBackup(backupPath, originalPath string) error {
	if err := MustBeFile(backupPath); err != nil {
		return fmt.Errorf("backup file not found: %w", err)
	}

	// Remove original if it exists
	if Exists(originalPath) {
		if err := Remove(originalPath); err != nil {
			return fmt.Errorf("failed to remove original file: %w", err)
		}
	}

	// Move backup to original location
	if err := Move(backupPath, originalPath); err != nil {
		return fmt.Errorf("failed to restore backup: %w", err)
	}

	return nil
}

// CleanBackups removes backup files matching the pattern.
//
// Example:
//
//	// Remove all timestamped backups of file.txt
//	files.CleanBackups("/path/to", "file.txt.*")
func CleanBackups(dir, pattern string) error {
	matches, err := filepath.Glob(filepath.Join(dir, pattern))
	if err != nil {
		return fmt.Errorf("failed to find backup files: %w", err)
	}

	for _, match := range matches {
		if err := Remove(match); err != nil {
			return fmt.Errorf("failed to remove backup %s: %w", match, err)
		}
	}

	return nil
}

// findNextNumberedBackup finds the next available numbered backup filename.
//
// Example: file.txt -> file.txt.1, file.txt.2, etc.
func findNextNumberedBackup(basePath string) string {
	for i := 1; ; i++ {
		candidate := fmt.Sprintf("%s.%d", basePath, i)
		if !Exists(candidate) {
			return candidate
		}
	}
}
