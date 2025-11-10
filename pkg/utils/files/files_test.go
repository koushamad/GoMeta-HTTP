package files

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExists(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")

	// File doesn't exist yet
	if Exists(testFile) {
		t.Error("Expected file to not exist")
	}

	// Create file
	if err := os.WriteFile(testFile, []byte("test"), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// File should exist now
	if !Exists(testFile) {
		t.Error("Expected file to exist")
	}
}

func TestIsFile(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")
	testDir := filepath.Join(tmpDir, "testdir")

	if err := os.WriteFile(testFile, []byte("test"), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}
	if err := os.Mkdir(testDir, 0755); err != nil {
		t.Fatalf("Failed to create test directory: %v", err)
	}

	if !IsFile(testFile) {
		t.Error("Expected IsFile to return true for file")
	}

	if IsFile(testDir) {
		t.Error("Expected IsFile to return false for directory")
	}

	if IsFile(filepath.Join(tmpDir, "nonexistent")) {
		t.Error("Expected IsFile to return false for nonexistent path")
	}
}

func TestIsDir(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")
	testDir := filepath.Join(tmpDir, "testdir")

	if err := os.WriteFile(testFile, []byte("test"), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}
	if err := os.Mkdir(testDir, 0755); err != nil {
		t.Fatalf("Failed to create test directory: %v", err)
	}

	if !IsDir(testDir) {
		t.Error("Expected IsDir to return true for directory")
	}

	if IsDir(testFile) {
		t.Error("Expected IsDir to return false for file")
	}
}

func TestMustExist(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")

	// Should error for nonexistent file
	if err := MustExist(testFile); err == nil {
		t.Error("Expected error for nonexistent file")
	}

	// Create file
	if err := os.WriteFile(testFile, []byte("test"), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Should not error now
	if err := MustExist(testFile); err != nil {
		t.Errorf("Expected no error for existing file: %v", err)
	}
}

func TestIsEmpty(t *testing.T) {
	tmpDir := t.TempDir()
	emptyFile := filepath.Join(tmpDir, "empty.txt")
	fullFile := filepath.Join(tmpDir, "full.txt")
	emptyDir := filepath.Join(tmpDir, "emptydir")
	fullDir := filepath.Join(tmpDir, "fulldir")

	// Create empty file
	if err := os.WriteFile(emptyFile, []byte(""), 0644); err != nil {
		t.Fatalf("Failed to create empty file: %v", err)
	}
	isEmpty, err := IsEmpty(emptyFile)
	if err != nil || !isEmpty {
		t.Error("Expected empty file to be empty")
	}

	// Create file with content
	if err := os.WriteFile(fullFile, []byte("content"), 0644); err != nil {
		t.Fatalf("Failed to create full file: %v", err)
	}
	isEmpty, err = IsEmpty(fullFile)
	if err != nil || isEmpty {
		t.Error("Expected full file to not be empty")
	}

	// Create empty directory
	if err := os.Mkdir(emptyDir, 0755); err != nil {
		t.Fatalf("Failed to create empty directory: %v", err)
	}
	isEmpty, err = IsEmpty(emptyDir)
	if err != nil || !isEmpty {
		t.Error("Expected empty directory to be empty")
	}

	// Create directory with file
	if err := os.Mkdir(fullDir, 0755); err != nil {
		t.Fatalf("Failed to create full directory: %v", err)
	}
	if err := os.WriteFile(filepath.Join(fullDir, "file.txt"), []byte("test"), 0644); err != nil {
		t.Fatalf("Failed to create file in full directory: %v", err)
	}
	isEmpty, err = IsEmpty(fullDir)
	if err != nil || isEmpty {
		t.Error("Expected full directory to not be empty")
	}
}

func TestEnsureDir(t *testing.T) {
	tmpDir := t.TempDir()
	testDir := filepath.Join(tmpDir, "deep", "nested", "dir")

	if err := EnsureDir(testDir); err != nil {
		t.Fatalf("EnsureDir failed: %v", err)
	}

	if !IsDir(testDir) {
		t.Error("Expected directory to be created")
	}

	// Should not error if called again
	if err := EnsureDir(testDir); err != nil {
		t.Errorf("EnsureDir should not error on existing dir: %v", err)
	}
}

func TestEnsureFile(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "deep", "nested", "file.txt")

	if err := EnsureFile(testFile); err != nil {
		t.Fatalf("EnsureFile failed: %v", err)
	}

	if !IsFile(testFile) {
		t.Error("Expected file to be created")
	}
}

func TestWriteFile(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")
	content := []byte("test content")

	if err := WriteFile(testFile, content); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	readContent, err := os.ReadFile(testFile)
	if err != nil {
		t.Fatalf("Failed to read file: %v", err)
	}

	if string(readContent) != string(content) {
		t.Errorf("Content mismatch: got %q, want %q", readContent, content)
	}
}

func TestCopy(t *testing.T) {
	tmpDir := t.TempDir()
	srcFile := filepath.Join(tmpDir, "src.txt")
	dstFile := filepath.Join(tmpDir, "dst.txt")
	content := []byte("test content")

	if err := os.WriteFile(srcFile, content, 0644); err != nil {
		t.Fatalf("Failed to create source file: %v", err)
	}

	if err := Copy(srcFile, dstFile); err != nil {
		t.Fatalf("Copy failed: %v", err)
	}

	readContent, err := os.ReadFile(dstFile)
	if err != nil {
		t.Fatalf("Failed to read destination: %v", err)
	}

	if string(readContent) != string(content) {
		t.Error("Copied content doesn't match")
	}
}

func TestMove(t *testing.T) {
	tmpDir := t.TempDir()
	srcFile := filepath.Join(tmpDir, "src.txt")
	dstFile := filepath.Join(tmpDir, "dst.txt")
	content := []byte("test content")

	if err := os.WriteFile(srcFile, content, 0644); err != nil {
		t.Fatalf("Failed to create source file: %v", err)
	}

	if err := Move(srcFile, dstFile); err != nil {
		t.Fatalf("Move failed: %v", err)
	}

	if Exists(srcFile) {
		t.Error("Source file still exists after move")
	}

	if !Exists(dstFile) {
		t.Error("Destination file doesn't exist after move")
	}
}

func TestExtension(t *testing.T) {
	tests := []struct {
		path string
		want string
	}{
		{"/path/to/file.txt", ".txt"},
		{"/path/to/file.tar.gz", ".gz"},
		{"/path/to/file", ""},
		{"file.go", ".go"},
	}

	for _, tt := range tests {
		if got := Extension(tt.path); got != tt.want {
			t.Errorf("Extension(%q) = %q, want %q", tt.path, got, tt.want)
		}
	}
}

func TestWithoutExtension(t *testing.T) {
	tests := []struct {
		path string
		want string
	}{
		{"/path/to/file.txt", "/path/to/file"},
		{"/path/to/file.tar.gz", "/path/to/file.tar"},
		{"/path/to/file", "/path/to/file"},
	}

	for _, tt := range tests {
		if got := WithoutExtension(tt.path); got != tt.want {
			t.Errorf("WithoutExtension(%q) = %q, want %q", tt.path, got, tt.want)
		}
	}
}

func TestChangeExtension(t *testing.T) {
	tests := []struct {
		path   string
		newExt string
		want   string
	}{
		{"/path/to/file.txt", ".md", "/path/to/file.md"},
		{"/path/to/file.txt", "md", "/path/to/file.md"},
		{"/path/to/file", ".go", "/path/to/file.go"},
	}

	for _, tt := range tests {
		if got := ChangeExtension(tt.path, tt.newExt); got != tt.want {
			t.Errorf("ChangeExtension(%q, %q) = %q, want %q", tt.path, tt.newExt, got, tt.want)
		}
	}
}

func TestBackup(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")
	content := []byte("original content")

	if err := os.WriteFile(testFile, content, 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Test timestamp backup
	backupPath, err := Backup(testFile, BackupTimestamp)
	if err != nil {
		t.Fatalf("Backup failed: %v", err)
	}

	if !Exists(backupPath) {
		t.Error("Backup file doesn't exist")
	}

	// Test number backup
	backupPath2, err := Backup(testFile, BackupNumber)
	if err != nil {
		t.Fatalf("Backup failed: %v", err)
	}

	if !Exists(backupPath2) {
		t.Error("Numbered backup doesn't exist")
	}

	// Test extension backup
	backupPath3, err := Backup(testFile, BackupExtension)
	if err != nil {
		t.Fatalf("Backup failed: %v", err)
	}

	if !Exists(backupPath3) {
		t.Error("Extension backup doesn't exist")
	}
}

func TestHasExtension(t *testing.T) {
	if !HasExtension("file.go", ".go", ".mod") {
		t.Error("Expected file.go to have .go extension")
	}

	if HasExtension("file.txt", ".go", ".mod") {
		t.Error("Expected file.txt to not have .go or .mod extension")
	}
}
