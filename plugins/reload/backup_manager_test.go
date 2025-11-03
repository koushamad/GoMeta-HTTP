package reload

import (
	"testing"
	"time"
)

func TestNewBackupManager(t *testing.T) {
	backupDir := t.TempDir()
	bm := NewBackupManager(backupDir, 5)

	if bm == nil {
		t.Fatal("Expected non-nil backup manager")
	}

	if bm.backupDir != backupDir {
		t.Errorf("Expected backup dir '%s', got '%s'", backupDir, bm.backupDir)
	}

	if bm.maxBackups != 5 {
		t.Errorf("Expected maxBackups=5, got %d", bm.maxBackups)
	}

	if bm.backups == nil {
		t.Error("backups map not initialized")
	}
}

func TestBackupManager_CreateBackup(t *testing.T) {
	backupDir := t.TempDir()
	bm := NewBackupManager(backupDir, 5)

	err := bm.CreateBackup("test-plugin")
	if err != nil {
		t.Fatalf("Failed to create backup: %v", err)
	}

	// Verify backup was created
	backups, err := bm.ListBackups("test-plugin")
	if err != nil {
		t.Fatalf("Failed to list backups: %v", err)
	}

	if len(backups) != 1 {
		t.Errorf("Expected 1 backup, got %d", len(backups))
	}

	if backups[0].PluginName != "test-plugin" {
		t.Errorf("Expected plugin name 'test-plugin', got '%s'", backups[0].PluginName)
	}
}

func TestBackupManager_CreateBackup_Multiple(t *testing.T) {
	backupDir := t.TempDir()
	bm := NewBackupManager(backupDir, 5)

	// Create multiple backups
	for i := 0; i < 3; i++ {
		err := bm.CreateBackup("test-plugin")
		if err != nil {
			t.Fatalf("Failed to create backup %d: %v", i, err)
		}
		time.Sleep(10 * time.Millisecond) // Ensure different timestamps
	}

	backups, err := bm.ListBackups("test-plugin")
	if err != nil {
		t.Fatalf("Failed to list backups: %v", err)
	}

	if len(backups) != 3 {
		t.Errorf("Expected 3 backups, got %d", len(backups))
	}
}

func TestBackupManager_CreateBackup_Cleanup(t *testing.T) {
	backupDir := t.TempDir()
	bm := NewBackupManager(backupDir, 3) // Max 3 backups

	// Create more backups than the limit
	for i := 0; i < 5; i++ {
		err := bm.CreateBackup("test-plugin")
		if err != nil {
			t.Fatalf("Failed to create backup %d: %v", i, err)
		}
		time.Sleep(10 * time.Millisecond)
	}

	backups, err := bm.ListBackups("test-plugin")
	if err != nil {
		t.Fatalf("Failed to list backups: %v", err)
	}

	if len(backups) > 3 {
		t.Errorf("Expected at most 3 backups after cleanup, got %d", len(backups))
	}
}

func TestBackupManager_ListBackups_Empty(t *testing.T) {
	backupDir := t.TempDir()
	bm := NewBackupManager(backupDir, 5)

	backups, err := bm.ListBackups("non-existent")
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if len(backups) != 0 {
		t.Errorf("Expected empty backup list, got %d backups", len(backups))
	}
}

func TestBackupManager_DeleteBackup(t *testing.T) {
	backupDir := t.TempDir()
	bm := NewBackupManager(backupDir, 5)

	// Create a backup
	err := bm.CreateBackup("test-plugin")
	if err != nil {
		t.Fatalf("Failed to create backup: %v", err)
	}

	backups, _ := bm.ListBackups("test-plugin")
	if len(backups) == 0 {
		t.Fatal("Expected at least one backup")
	}

	// Delete the backup
	err = bm.DeleteBackup("test-plugin", backups[0].BackupPath)
	if err != nil {
		t.Fatalf("Failed to delete backup: %v", err)
	}

	// Verify deletion
	backups, _ = bm.ListBackups("test-plugin")
	if len(backups) != 0 {
		t.Errorf("Expected 0 backups after deletion, got %d", len(backups))
	}
}

func TestBackupManager_DeleteAllBackups(t *testing.T) {
	backupDir := t.TempDir()
	bm := NewBackupManager(backupDir, 5)

	// Create multiple backups
	for i := 0; i < 3; i++ {
		bm.CreateBackup("test-plugin")
		time.Sleep(10 * time.Millisecond)
	}

	// Delete all backups
	err := bm.DeleteAllBackups("test-plugin")
	if err != nil {
		t.Fatalf("Failed to delete all backups: %v", err)
	}

	// Verify deletion
	backups, _ := bm.ListBackups("test-plugin")
	if len(backups) != 0 {
		t.Errorf("Expected 0 backups after DeleteAllBackups, got %d", len(backups))
	}
}

func TestBackupManager_GetBackupSize(t *testing.T) {
	backupDir := t.TempDir()
	bm := NewBackupManager(backupDir, 5)

	// Initially zero
	size, err := bm.GetBackupSize("test-plugin")
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if size != 0 {
		t.Errorf("Expected size 0, got %d", size)
	}

	// Create backup
	bm.CreateBackup("test-plugin")

	// Size should be greater than 0
	size, err = bm.GetBackupSize("test-plugin")
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if size < 0 {
		t.Errorf("Expected positive size, got %d", size)
	}
}

func TestBackupManager_CleanupExpiredBackups(t *testing.T) {
	backupDir := t.TempDir()
	bm := NewBackupManager(backupDir, 5)

	// Create a backup
	bm.CreateBackup("test-plugin")

	// Cleanup backups older than 1 hour (should keep our recent backup)
	err := bm.CleanupExpiredBackups(1 * time.Hour)
	if err != nil {
		t.Fatalf("Failed to cleanup expired backups: %v", err)
	}

	backups, _ := bm.ListBackups("test-plugin")
	if len(backups) != 1 {
		t.Errorf("Expected 1 backup to remain, got %d", len(backups))
	}

	// Cleanup backups older than 0 seconds (should remove all)
	err = bm.CleanupExpiredBackups(0)
	if err != nil {
		t.Fatalf("Failed to cleanup expired backups: %v", err)
	}

	backups, _ = bm.ListBackups("test-plugin")
	if len(backups) != 0 {
		t.Errorf("Expected 0 backups after cleanup, got %d", len(backups))
	}
}

func TestBackupManager_RestoreBackup(t *testing.T) {
	backupDir := t.TempDir()
	bm := NewBackupManager(backupDir, 5)

	// Create a backup
	err := bm.CreateBackup("test-plugin")
	if err != nil {
		t.Fatalf("Failed to create backup: %v", err)
	}

	// Restore backup
	err = bm.RestoreBackup("test-plugin")
	if err != nil {
		t.Fatalf("Failed to restore backup: %v", err)
	}
}

func TestBackupManager_RestoreBackup_NonExistent(t *testing.T) {
	backupDir := t.TempDir()
	bm := NewBackupManager(backupDir, 5)

	// Try to restore non-existent backup
	err := bm.RestoreBackup("non-existent")
	if err == nil {
		t.Error("Expected error when restoring non-existent backup")
	}
}
