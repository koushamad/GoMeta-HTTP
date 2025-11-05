// Package reload provides backup management for plugin hot reload
package reload

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

// BackupManager manages plugin backups for rollback capability
type BackupManager struct {
	mu                 sync.RWMutex
	backupDir          string
	maxBackups         int
	backups            map[string][]*BackupInfo
	compressionEnabled bool
}

// BackupInfo contains information about a plugin backup
type BackupInfo struct {
	// PluginName is the name of the plugin
	PluginName string `json:"plugin_name"`
	// Version is the plugin version
	Version string `json:"version"`
	// BackupPath is the path to the backup file
	BackupPath string `json:"backup_path"`
	// CreatedAt is when the backup was created
	CreatedAt time.Time `json:"created_at"`
	// Size is the backup file size in bytes
	Size int64 `json:"size"`
	// Checksum is the backup file checksum
	Checksum string `json:"checksum"`
	// Metadata contains additional backup metadata
	Metadata map[string]string `json:"metadata"`
}

// NewBackupManager creates a new backup manager
func NewBackupManager(backupDir string, maxBackups int) *BackupManager {
	return &BackupManager{
		backupDir:          backupDir,
		maxBackups:         maxBackups,
		backups:            make(map[string][]*BackupInfo),
		compressionEnabled: false,
	}
}

// CreateBackup creates a backup of a plugin
func (bm *BackupManager) CreateBackup(pluginName string) error {
	bm.mu.Lock()
	defer bm.mu.Unlock()

	// Ensure backup directory exists
	if err := os.MkdirAll(bm.backupDir, 0755); err != nil {
		return fmt.Errorf("failed to create backup directory: %w", err)
	}

	// Generate backup filename with timestamp
	timestamp := time.Now().Format("20060102-150405")
	backupFilename := fmt.Sprintf("%s-%s.backup", pluginName, timestamp)
	backupPath := filepath.Join(bm.backupDir, backupFilename)

	// In a real implementation, this would copy the plugin binary
	// For now, we create a placeholder file
	file, err := os.Create(backupPath)
	if err != nil {
		return fmt.Errorf("failed to create backup file: %w", err)
	}
	defer func() { _ = file.Close() }()

	// Get file info
	info, err := file.Stat()
	if err != nil {
		return fmt.Errorf("failed to stat backup file: %w", err)
	}

	// Create backup info
	backup := &BackupInfo{
		PluginName: pluginName,
		BackupPath: backupPath,
		CreatedAt:  time.Now(),
		Size:       info.Size(),
		Metadata:   make(map[string]string),
	}

	// Add to backups map
	if _, exists := bm.backups[pluginName]; !exists {
		bm.backups[pluginName] = []*BackupInfo{}
	}
	bm.backups[pluginName] = append(bm.backups[pluginName], backup)

	// Cleanup old backups
	bm.cleanupOldBackups(pluginName)

	return nil
}

// RestoreBackup restores a plugin from backup
func (bm *BackupManager) RestoreBackup(pluginName string) error {
	bm.mu.RLock()
	defer bm.mu.RUnlock()

	// Get latest backup
	backup, err := bm.getLatestBackup(pluginName)
	if err != nil {
		return fmt.Errorf("failed to get latest backup: %w", err)
	}

	// Verify backup file exists
	if _, err := os.Stat(backup.BackupPath); err != nil {
		return fmt.Errorf("backup file not found: %w", err)
	}

	// In a real implementation, this would restore the plugin binary
	// For now, we just verify the backup exists

	return nil
}

// RestoreBackupByVersion restores a specific version from backup
func (bm *BackupManager) RestoreBackupByVersion(pluginName, version string) error {
	bm.mu.RLock()
	defer bm.mu.RUnlock()

	backups, exists := bm.backups[pluginName]
	if !exists || len(backups) == 0 {
		return fmt.Errorf("no backups found for plugin '%s'", pluginName)
	}

	// Find backup with matching version
	var targetBackup *BackupInfo
	for _, backup := range backups {
		if backup.Version == version {
			targetBackup = backup
			break
		}
	}

	if targetBackup == nil {
		return fmt.Errorf("no backup found for version '%s'", version)
	}

	// Verify backup file exists
	if _, err := os.Stat(targetBackup.BackupPath); err != nil {
		return fmt.Errorf("backup file not found: %w", err)
	}

	// Restore the backup (placeholder implementation)
	return nil
}

// ListBackups returns all backups for a plugin
func (bm *BackupManager) ListBackups(pluginName string) ([]*BackupInfo, error) {
	bm.mu.RLock()
	defer bm.mu.RUnlock()

	backups, exists := bm.backups[pluginName]
	if !exists {
		return []*BackupInfo{}, nil
	}

	// Return copy of backups
	result := make([]*BackupInfo, len(backups))
	copy(result, backups)
	return result, nil
}

// DeleteBackup deletes a specific backup
func (bm *BackupManager) DeleteBackup(pluginName, backupPath string) error {
	bm.mu.Lock()
	defer bm.mu.Unlock()

	backups, exists := bm.backups[pluginName]
	if !exists {
		return fmt.Errorf("no backups found for plugin '%s'", pluginName)
	}

	// Find and remove backup from list
	found := false
	newBackups := []*BackupInfo{}
	for _, backup := range backups {
		if backup.BackupPath == backupPath {
			found = true
			// Delete backup file
			if err := os.Remove(backupPath); err != nil && !os.IsNotExist(err) {
				return fmt.Errorf("failed to delete backup file: %w", err)
			}
		} else {
			newBackups = append(newBackups, backup)
		}
	}

	if !found {
		return fmt.Errorf("backup not found: %s", backupPath)
	}

	bm.backups[pluginName] = newBackups
	return nil
}

// DeleteAllBackups deletes all backups for a plugin
func (bm *BackupManager) DeleteAllBackups(pluginName string) error {
	bm.mu.Lock()
	defer bm.mu.Unlock()

	backups, exists := bm.backups[pluginName]
	if !exists {
		return nil
	}

	// Delete all backup files
	for _, backup := range backups {
		if err := os.Remove(backup.BackupPath); err != nil && !os.IsNotExist(err) {
			// Log error but continue with other backups
			log.Printf("Warning: failed to remove backup file %s: %v", backup.BackupPath, err)
			continue
		}
	}

	// Remove from map
	delete(bm.backups, pluginName)
	return nil
}

// GetBackupSize returns the total size of backups for a plugin
func (bm *BackupManager) GetBackupSize(pluginName string) (int64, error) {
	bm.mu.RLock()
	defer bm.mu.RUnlock()

	backups, exists := bm.backups[pluginName]
	if !exists {
		return 0, nil
	}

	var totalSize int64
	for _, backup := range backups {
		totalSize += backup.Size
	}

	return totalSize, nil
}

// CleanupExpiredBackups removes backups older than the specified duration
func (bm *BackupManager) CleanupExpiredBackups(maxAge time.Duration) error {
	bm.mu.Lock()
	defer bm.mu.Unlock()

	cutoffTime := time.Now().Add(-maxAge)

	for pluginName, backups := range bm.backups {
		newBackups := []*BackupInfo{}
		for _, backup := range backups {
			if backup.CreatedAt.Before(cutoffTime) {
				// Delete expired backup
				if err := os.Remove(backup.BackupPath); err != nil && !os.IsNotExist(err) {
					// Log error but continue with other backups
					log.Printf("Warning: failed to remove expired backup %s: %v", backup.BackupPath, err)
					continue
				}
			} else {
				newBackups = append(newBackups, backup)
			}
		}
		bm.backups[pluginName] = newBackups
	}

	return nil
}

// getLatestBackup returns the most recent backup for a plugin
func (bm *BackupManager) getLatestBackup(pluginName string) (*BackupInfo, error) {
	backups, exists := bm.backups[pluginName]
	if !exists || len(backups) == 0 {
		return nil, fmt.Errorf("no backups found for plugin '%s'", pluginName)
	}

	// Sort backups by creation time (descending)
	sort.Slice(backups, func(i, j int) bool {
		return backups[i].CreatedAt.After(backups[j].CreatedAt)
	})

	return backups[0], nil
}

// cleanupOldBackups removes old backups exceeding the max limit
func (bm *BackupManager) cleanupOldBackups(pluginName string) {
	backups, exists := bm.backups[pluginName]
	if !exists {
		return
	}

	if len(backups) <= bm.maxBackups {
		return
	}

	// Sort by creation time (descending)
	sort.Slice(backups, func(i, j int) bool {
		return backups[i].CreatedAt.After(backups[j].CreatedAt)
	})

	// Keep only maxBackups, delete the rest
	toDelete := backups[bm.maxBackups:]
	for _, backup := range toDelete {
		_ = os.Remove(backup.BackupPath)
	}

	bm.backups[pluginName] = backups[:bm.maxBackups]
}

// CopyFile copies a file from src to dst
func CopyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("failed to open source file: %w", err)
	}
	defer func() { _ = sourceFile.Close() }()

	// Create destination file
	destFile, err := os.Create(dst)
	if err != nil {
		return fmt.Errorf("failed to create destination file: %w", err)
	}
	defer func() { _ = destFile.Close() }()

	// Copy contents
	if _, err := io.Copy(destFile, sourceFile); err != nil {
		return fmt.Errorf("failed to copy file: %w", err)
	}

	// Sync to disk
	if err := destFile.Sync(); err != nil {
		return fmt.Errorf("failed to sync file: %w", err)
	}

	// Copy file permissions
	sourceInfo, err := os.Stat(src)
	if err != nil {
		return fmt.Errorf("failed to stat source file: %w", err)
	}

	if err := os.Chmod(dst, sourceInfo.Mode()); err != nil {
		return fmt.Errorf("failed to set file permissions: %w", err)
	}

	return nil
}
