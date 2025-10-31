package generator

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestNewFileWriter tests file writer creation
func TestNewFileWriter(t *testing.T) {
	tests := []struct {
		name   string
		config *WriterConfig
	}{
		{
			name:   "with nil config uses defaults",
			config: nil,
		},
		{
			name:   "with custom config",
			config: &WriterConfig{BasePath: "./test-output"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			writer := NewFileWriter(tt.config)
			if writer == nil {
				t.Fatal("expected non-nil writer")
			}

			if writer.config == nil {
				t.Fatal("expected non-nil config")
			}

			if writer.stats == nil {
				t.Fatal("expected non-nil stats")
			}
		})
	}
}

// TestWriterConfigValidate tests writer config validation
func TestWriterConfigValidate(t *testing.T) {
	tests := []struct {
		name      string
		config    *WriterConfig
		expectErr bool
	}{
		{
			name:      "valid config",
			config:    DefaultWriterConfig(),
			expectErr: false,
		},
		{
			name: "empty base path",
			config: &WriterConfig{
				BasePath: "",
			},
			expectErr: true,
		},
		{
			name: "backup strategy without extension",
			config: &WriterConfig{
				BasePath:         "./test",
				ConflictStrategy: ConflictBackup,
				BackupExtension:  "",
			},
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if (err != nil) != tt.expectErr {
				t.Fatalf("got error %v, want error: %v", err, tt.expectErr)
			}
		})
	}
}

// TestFileWriterWrite tests single file writing
func TestFileWriterWrite(t *testing.T) {
	tempDir := t.TempDir()

	tests := []struct {
		name         string
		config       *WriterConfig
		result       *GenerationResult
		expectErr    bool
		expectAction WriteAction
	}{
		{
			name: "create new file",
			config: &WriterConfig{
				BasePath:        tempDir,
				CreateDirs:      true,
				AtomicWrites:    true,
				FilePermissions: 0644,
				DirPermissions:  0755,
			},
			result: &GenerationResult{
				StructName: "User",
				Target:     TargetModel,
				FilePath:   "models/user_model.go",
				Content:    "package models\n\ntype User struct {}",
				Success:    true,
			},
			expectErr:    false,
			expectAction: ActionCreated,
		},
		{
			name: "overwrite existing file",
			config: &WriterConfig{
				BasePath:         tempDir,
				ConflictStrategy: ConflictOverwrite,
				CreateDirs:       true,
				AtomicWrites:     true,
				FilePermissions:  0644,
				DirPermissions:   0755,
			},
			result: &GenerationResult{
				StructName: "User",
				Target:     TargetModel,
				FilePath:   "models/user_model.go",
				Content:    "package models\n\ntype User struct { ID int }",
				Success:    true,
			},
			expectErr:    false,
			expectAction: ActionOverwritten,
		},
		{
			name: "skip existing file",
			config: &WriterConfig{
				BasePath:         tempDir,
				ConflictStrategy: ConflictSkip,
				CreateDirs:       true,
				AtomicWrites:     true,
				FilePermissions:  0644,
				DirPermissions:   0755,
			},
			result: &GenerationResult{
				StructName: "User",
				Target:     TargetModel,
				FilePath:   "models/user_model.go",
				Content:    "package models\n\ntype User struct { Name string }",
				Success:    true,
			},
			expectErr:    false,
			expectAction: ActionSkipped,
		},
		{
			name: "nil result returns error",
			config: &WriterConfig{
				BasePath: tempDir,
			},
			result:    nil,
			expectErr: true,
		},
		{
			name: "failed generation result returns error",
			config: &WriterConfig{
				BasePath: tempDir,
			},
			result: &GenerationResult{
				StructName: "User",
				Target:     TargetModel,
				Success:    false,
				Error:      fmt.Errorf("generation failed"),
			},
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			writer := NewFileWriter(tt.config)

			writeResult, err := writer.Write(tt.result)

			if (err != nil) != tt.expectErr {
				t.Fatalf("got error %v, want error: %v", err, tt.expectErr)
			}

			if tt.expectErr {
				return
			}

			if writeResult == nil {
				t.Fatal("expected non-nil write result")
			}

			if writeResult.Action != tt.expectAction {
				t.Errorf("got action %v, want %v", writeResult.Action, tt.expectAction)
			}

			// Verify file exists (unless skipped)
			if tt.expectAction != ActionSkipped {
				fullPath := filepath.Join(tempDir, tt.result.FilePath)
				if _, err := os.Stat(fullPath); err != nil {
					t.Errorf("file not created: %v", err)
				}
			}
		})
	}
}

// TestFileWriterAtomicWrites tests atomic write operations
func TestFileWriterAtomicWrites(t *testing.T) {
	tempDir := t.TempDir()

	config := &WriterConfig{
		BasePath:        tempDir,
		AtomicWrites:    true,
		CreateDirs:      true,
		FilePermissions: 0644,
		DirPermissions:  0755,
	}

	writer := NewFileWriter(config)

	result := &GenerationResult{
		StructName: "Product",
		Target:     TargetModel,
		FilePath:   "models/product_model.go",
		Content:    "package models\n\ntype Product struct {}",
		Success:    true,
	}

	// Write file
	writeResult, err := writer.Write(result)
	if err != nil {
		t.Fatalf("write failed: %v", err)
	}

	if writeResult.Action != ActionCreated {
		t.Errorf("expected created action, got %v", writeResult.Action)
	}

	// Verify file exists and has correct content
	fullPath := filepath.Join(tempDir, result.FilePath)
	content, err := os.ReadFile(fullPath)
	if err != nil {
		t.Fatalf("failed to read file: %v", err)
	}

	if string(content) != result.Content {
		t.Errorf("content mismatch:\ngot: %s\nwant: %s", string(content), result.Content)
	}

	// Verify no temp files left behind
	entries, err := os.ReadDir(filepath.Dir(fullPath))
	if err != nil {
		t.Fatalf("failed to read directory: %v", err)
	}

	for _, entry := range entries {
		if strings.Contains(entry.Name(), ".tmp") {
			t.Errorf("temp file not cleaned up: %s", entry.Name())
		}
	}
}

// TestFileWriterConflictStrategies tests different conflict handling strategies
func TestFileWriterConflictStrategies(t *testing.T) {
	tempDir := t.TempDir()

	// Create initial file
	initialPath := filepath.Join(tempDir, "models", "test_model.go")
	if err := os.MkdirAll(filepath.Dir(initialPath), 0755); err != nil {
		t.Fatalf("failed to create directory: %v", err)
	}
	if err := os.WriteFile(initialPath, []byte("original content"), 0644); err != nil {
		t.Fatalf("failed to create initial file: %v", err)
	}

	tests := []struct {
		name             string
		strategy         ConflictStrategy
		expectAction     WriteAction
		expectBackup     bool
		expectOverwrite  bool
		expectSkip       bool
	}{
		{
			name:            "overwrite strategy",
			strategy:        ConflictOverwrite,
			expectAction:    ActionOverwritten,
			expectBackup:    false,
			expectOverwrite: true,
			expectSkip:      false,
		},
		{
			name:            "skip strategy",
			strategy:        ConflictSkip,
			expectAction:    ActionSkipped,
			expectBackup:    false,
			expectOverwrite: false,
			expectSkip:      true,
		},
		{
			name:            "backup strategy",
			strategy:        ConflictBackup,
			expectAction:    ActionBackedUp,
			expectBackup:    true,
			expectOverwrite: true,
			expectSkip:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Reset file for each test
			if err := os.WriteFile(initialPath, []byte("original content"), 0644); err != nil {
				t.Fatalf("failed to reset file: %v", err)
			}

			config := &WriterConfig{
				BasePath:         tempDir,
				ConflictStrategy: tt.strategy,
				CreateDirs:       true,
				AtomicWrites:     true,
				BackupExtension:  ".bak",
				FilePermissions:  0644,
				DirPermissions:   0755,
			}

			writer := NewFileWriter(config)

			result := &GenerationResult{
				StructName: "Test",
				Target:     TargetModel,
				FilePath:   "models/test_model.go",
				Content:    "new content",
				Success:    true,
			}

			writeResult, err := writer.Write(result)
			if err != nil {
				t.Fatalf("write failed: %v", err)
			}

			if writeResult.Action != tt.expectAction {
				t.Errorf("got action %v, want %v", writeResult.Action, tt.expectAction)
			}

			// Check backup file
			backupPath := initialPath + ".bak"
			_, backupErr := os.Stat(backupPath)
			if tt.expectBackup && backupErr != nil {
				t.Error("expected backup file to exist")
			}
			if !tt.expectBackup && backupErr == nil {
				t.Error("expected no backup file")
			}

			// Check file content
			content, err := os.ReadFile(initialPath)
			if err != nil {
				t.Fatalf("failed to read file: %v", err)
			}

			if tt.expectSkip {
				if string(content) != "original content" {
					t.Error("file should not have been modified")
				}
			}

			if tt.expectOverwrite {
				if string(content) != "new content" {
					t.Error("file should have been overwritten")
				}
			}
		})
	}
}

// TestFileWriterWriteBatch tests batch writing
func TestFileWriterWriteBatch(t *testing.T) {
	tempDir := t.TempDir()

	config := &WriterConfig{
		BasePath:        tempDir,
		CreateDirs:      true,
		AtomicWrites:    true,
		FilePermissions: 0644,
		DirPermissions:  0755,
	}

	writer := NewFileWriter(config)

	results := []*GenerationResult{
		{
			StructName: "User",
			Target:     TargetModel,
			FilePath:   "models/user_model.go",
			Content:    "package models\n\ntype User struct {}",
			Success:    true,
		},
		{
			StructName: "User",
			Target:     TargetHandler,
			FilePath:   "handlers/user_handler.go",
			Content:    "package handlers\n\ntype UserHandler struct {}",
			Success:    true,
		},
		{
			StructName: "Product",
			Target:     TargetModel,
			FilePath:   "models/product_model.go",
			Content:    "package models\n\ntype Product struct {}",
			Success:    true,
		},
	}

	writeResults, err := writer.WriteBatch(results)
	if err != nil {
		t.Logf("batch write had errors: %v", err)
	}

	if len(writeResults) != 3 {
		t.Fatalf("expected 3 write results, got %d", len(writeResults))
	}

	// Verify all files were created
	for i, writeResult := range writeResults {
		if writeResult.Action != ActionCreated {
			t.Errorf("result %d: expected created action, got %v", i, writeResult.Action)
		}

		fullPath := filepath.Join(tempDir, results[i].FilePath)
		if _, err := os.Stat(fullPath); err != nil {
			t.Errorf("result %d: file not created: %v", i, err)
		}
	}
}

// TestFileWriterConcurrentWrites tests concurrent write operations
func TestFileWriterConcurrentWrites(t *testing.T) {
	tempDir := t.TempDir()

	config := &WriterConfig{
		BasePath:        tempDir,
		CreateDirs:      true,
		AtomicWrites:    true,
		FilePermissions: 0644,
		DirPermissions:  0755,
	}

	writer := NewFileWriter(config)

	// Create multiple results for concurrent writing
	results := make([]*GenerationResult, 100)
	for i := 0; i < 100; i++ {
		results[i] = &GenerationResult{
			StructName: fmt.Sprintf("Model%d", i),
			Target:     TargetModel,
			FilePath:   fmt.Sprintf("models/model_%d.go", i),
			Content:    fmt.Sprintf("package models\n\ntype Model%d struct {}", i),
			Success:    true,
		}
	}

	// Write concurrently
	var wg sync.WaitGroup
	errors := make(chan error, len(results))

	for _, result := range results {
		wg.Add(1)
		go func(r *GenerationResult) {
			defer wg.Done()
			_, err := writer.Write(r)
			if err != nil {
				errors <- err
			}
		}(result)
	}

	wg.Wait()
	close(errors)

	// Check for errors
	for err := range errors {
		t.Errorf("concurrent write error: %v", err)
	}

	// Verify statistics
	stats := writer.GetStats()
	if stats.Created != 100 {
		t.Errorf("expected 100 files created, got %d", stats.Created)
	}

	if stats.Errors != 0 {
		t.Errorf("expected 0 errors, got %d", stats.Errors)
	}
}

// TestFileWriterStats tests statistics tracking
func TestFileWriterStats(t *testing.T) {
	tempDir := t.TempDir()

	config := &WriterConfig{
		BasePath:         tempDir,
		ConflictStrategy: ConflictOverwrite,
		CreateDirs:       true,
		AtomicWrites:     true,
		FilePermissions:  0644,
		DirPermissions:   0755,
	}

	writer := NewFileWriter(config)

	// Write multiple files
	results := []*GenerationResult{
		{
			StructName: "User",
			Target:     TargetModel,
			FilePath:   "models/user_model.go",
			Content:    "package models\n\ntype User struct {}",
			Success:    true,
		},
		{
			StructName: "Product",
			Target:     TargetModel,
			FilePath:   "models/product_model.go",
			Content:    "package models\n\ntype Product struct {}",
			Success:    true,
		},
	}

	for _, result := range results {
		_, err := writer.Write(result)
		if err != nil {
			t.Fatalf("write failed: %v", err)
		}
	}

	stats := writer.GetStats()

	if stats.TotalFiles != 2 {
		t.Errorf("expected 2 total files, got %d", stats.TotalFiles)
	}

	if stats.Created != 2 {
		t.Errorf("expected 2 created files, got %d", stats.Created)
	}

	if stats.Errors != 0 {
		t.Errorf("expected 0 errors, got %d", stats.Errors)
	}

	expectedBytes := int64(len(results[0].Content) + len(results[1].Content))
	if stats.TotalBytes != expectedBytes {
		t.Errorf("expected %d bytes, got %d", expectedBytes, stats.TotalBytes)
	}

	if stats.SuccessRate() != 100.0 {
		t.Errorf("expected 100%% success rate, got %.2f%%", stats.SuccessRate())
	}
}

// TestFileWriterCreateDirectoryStructure tests directory creation
func TestFileWriterCreateDirectoryStructure(t *testing.T) {
	tempDir := t.TempDir()

	config := &WriterConfig{
		BasePath:       tempDir,
		CreateDirs:     true,
		DirPermissions: 0755,
	}

	writer := NewFileWriter(config)

	if err := writer.CreateDirectoryStructure(); err != nil {
		t.Fatalf("failed to create directory structure: %v", err)
	}

	// Verify all standard directories exist
	expectedDirs := []string{
		"models",
		"handlers",
		"services",
		"repositories",
		"validators",
		"dto",
		"migrations",
		"tests",
	}

	for _, dir := range expectedDirs {
		fullPath := filepath.Join(tempDir, dir)
		info, err := os.Stat(fullPath)
		if err != nil {
			t.Errorf("directory %s not created: %v", dir, err)
			continue
		}

		if !info.IsDir() {
			t.Errorf("%s exists but is not a directory", dir)
		}
	}
}

// TestFileWriterDetermineFilePath tests file path determination
func TestFileWriterDetermineFilePath(t *testing.T) {
	tempDir := t.TempDir()

	config := &WriterConfig{
		BasePath: tempDir,
	}

	writer := NewFileWriter(config)

	tests := []struct {
		name         string
		result       *GenerationResult
		expectedPath string
	}{
		{
			name: "relative path",
			result: &GenerationResult{
				FilePath: "models/user_model.go",
			},
			expectedPath: filepath.Join(tempDir, "models/user_model.go"),
		},
		{
			name: "absolute path",
			result: &GenerationResult{
				FilePath: "/absolute/path/file.go",
			},
			expectedPath: "/absolute/path/file.go",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writer.determineFilePath(tt.result)
			if path != tt.expectedPath {
				t.Errorf("got path %s, want %s", path, tt.expectedPath)
			}
		})
	}
}

// TestWriteActionString tests WriteAction string representation
func TestWriteActionString(t *testing.T) {
	tests := []struct {
		action   WriteAction
		expected string
	}{
		{ActionCreated, "created"},
		{ActionOverwritten, "overwritten"},
		{ActionSkipped, "skipped"},
		{ActionBackedUp, "backed_up"},
		{ActionError, "error"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			if got := tt.action.String(); got != tt.expected {
				t.Errorf("got %s, want %s", got, tt.expected)
			}
		})
	}
}

// TestConflictStrategyString tests ConflictStrategy string representation
func TestConflictStrategyString(t *testing.T) {
	tests := []struct {
		strategy ConflictStrategy
		expected string
	}{
		{ConflictOverwrite, "overwrite"},
		{ConflictSkip, "skip"},
		{ConflictBackup, "backup"},
		{ConflictPrompt, "prompt"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			if got := tt.strategy.String(); got != tt.expected {
				t.Errorf("got %s, want %s", got, tt.expected)
			}
		})
	}
}

// TestWriteStatsThreadSafety tests thread-safe statistics updates
func TestWriteStatsThreadSafety(t *testing.T) {
	stats := NewWriteStats()

	var wg sync.WaitGroup
	numGoroutines := 100

	// Update stats concurrently
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			result := &WriteResult{
				Path:     "/test/file.go",
				Action:   ActionCreated,
				Size:     100,
				Duration: time.Millisecond,
			}
			stats.Update(result)
		}()
	}

	wg.Wait()

	// Verify counts
	if stats.TotalFiles != numGoroutines {
		t.Errorf("expected %d total files, got %d", numGoroutines, stats.TotalFiles)
	}

	if stats.Created != numGoroutines {
		t.Errorf("expected %d created files, got %d", numGoroutines, stats.Created)
	}
}

// TestWriteResultString tests WriteResult string representation
func TestWriteResultString(t *testing.T) {
	tests := []struct {
		name           string
		result         *WriteResult
		expectContains string
	}{
		{
			name: "successful write",
			result: &WriteResult{
				Path:     "/test/file.go",
				Action:   ActionCreated,
				Size:     100,
				Duration: time.Millisecond,
			},
			expectContains: "created",
		},
		{
			name: "write with error",
			result: &WriteResult{
				Path:   "/test/file.go",
				Action: ActionError,
				Error:  fmt.Errorf("permission denied"),
			},
			expectContains: "Error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			str := tt.result.String()
			if !strings.Contains(str, tt.expectContains) {
				t.Errorf("expected string to contain %s, got: %s", tt.expectContains, str)
			}
		})
	}
}

// BenchmarkFileWriterWrite benchmarks single file write performance
func BenchmarkFileWriterWrite(b *testing.B) {
	tempDir := b.TempDir()

	config := &WriterConfig{
		BasePath:        tempDir,
		CreateDirs:      true,
		AtomicWrites:    true,
		FilePermissions: 0644,
		DirPermissions:  0755,
	}

	writer := NewFileWriter(config)

	result := &GenerationResult{
		StructName: "User",
		Target:     TargetModel,
		FilePath:   "models/user_model.go",
		Content:    "package models\n\ntype User struct { ID int; Name string }",
		Success:    true,
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		result.FilePath = fmt.Sprintf("models/user_model_%d.go", i)
		_, err := writer.Write(result)
		if err != nil {
			b.Fatalf("write failed: %v", err)
		}
	}
}

// BenchmarkFileWriterBatchWrite benchmarks batch write performance
func BenchmarkFileWriterBatchWrite(b *testing.B) {
	tempDir := b.TempDir()

	config := &WriterConfig{
		BasePath:        tempDir,
		CreateDirs:      true,
		AtomicWrites:    true,
		FilePermissions: 0644,
		DirPermissions:  0755,
	}

	writer := NewFileWriter(config)

	// Create 1000 results for batch writing
	results := make([]*GenerationResult, 1000)
	for i := 0; i < 1000; i++ {
		results[i] = &GenerationResult{
			StructName: fmt.Sprintf("Model%d", i),
			Target:     TargetModel,
			FilePath:   fmt.Sprintf("models/model_%d.go", i),
			Content:    fmt.Sprintf("package models\n\ntype Model%d struct {}", i),
			Success:    true,
		}
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_, err := writer.WriteBatch(results)
		if err != nil {
			b.Fatalf("batch write failed: %v", err)
		}

		// Update file paths for next iteration
		for j := 0; j < len(results); j++ {
			results[j].FilePath = fmt.Sprintf("models/model_%d_%d.go", i, j)
		}
	}
}

// TestWriteStatsString tests WriteStats string representation
func TestWriteStatsString(t *testing.T) {
	stats := NewWriteStats()

	// Add some results
	stats.Update(&WriteResult{
		Path:     "/test/file1.go",
		Action:   ActionCreated,
		Size:     100,
		Duration: time.Millisecond,
	})

	stats.Update(&WriteResult{
		Path:     "/test/file2.go",
		Action:   ActionOverwritten,
		Size:     200,
		Duration: time.Millisecond * 2,
	})

	str := stats.String()
	if !strings.Contains(str, "WriteStats") {
		t.Error("expected string to contain 'WriteStats'")
	}

	if !strings.Contains(str, "Total: 2") {
		t.Error("expected string to contain 'Total: 2'")
	}
}

// TestWriteStatsSuccessCount tests success count calculation
func TestWriteStatsSuccessCount(t *testing.T) {
	stats := NewWriteStats()

	stats.Update(&WriteResult{Action: ActionCreated, Size: 100})
	stats.Update(&WriteResult{Action: ActionOverwritten, Size: 100})
	stats.Update(&WriteResult{Action: ActionBackedUp, Size: 100})
	stats.Update(&WriteResult{Action: ActionSkipped})
	stats.Update(&WriteResult{Action: ActionError})

	successCount := stats.SuccessCount()
	if successCount != 3 {
		t.Errorf("expected success count 3, got %d", successCount)
	}
}

// TestFileWriterWriteBatchWithNilResults tests batch writing with nil results
func TestFileWriterWriteBatchWithNilResults(t *testing.T) {
	tempDir := t.TempDir()

	config := &WriterConfig{
		BasePath:        tempDir,
		CreateDirs:      true,
		FilePermissions: 0644,
		DirPermissions:  0755,
	}

	writer := NewFileWriter(config)

	// Test with empty slice
	results, err := writer.WriteBatch([]*GenerationResult{})
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if results != nil {
		t.Error("expected nil results for empty input")
	}

	// Test with nil elements
	mixedResults := []*GenerationResult{
		nil,
		{
			StructName: "Test",
			Target:     TargetModel,
			FilePath:   "models/test_model.go",
			Content:    "package models",
			Success:    true,
		},
		nil,
	}

	writeResults, err := writer.WriteBatch(mixedResults)
	if err != nil {
		t.Logf("batch write had errors: %v", err)
	}

	// Should only have 1 result (nil elements skipped)
	if len(writeResults) != 1 {
		t.Errorf("expected 1 result, got %d", len(writeResults))
	}
}

// TestFileWriterNonAtomicWrites tests non-atomic write mode
func TestFileWriterNonAtomicWrites(t *testing.T) {
	tempDir := t.TempDir()

	config := &WriterConfig{
		BasePath:        tempDir,
		AtomicWrites:    false, // Disable atomic writes
		CreateDirs:      true,
		FilePermissions: 0644,
		DirPermissions:  0755,
	}

	writer := NewFileWriter(config)

	result := &GenerationResult{
		StructName: "Test",
		Target:     TargetModel,
		FilePath:   "models/test_model.go",
		Content:    "package models\n\ntype Test struct {}",
		Success:    true,
	}

	writeResult, err := writer.Write(result)
	if err != nil {
		t.Fatalf("write failed: %v", err)
	}

	if writeResult.Action != ActionCreated {
		t.Errorf("expected created action, got %v", writeResult.Action)
	}

	// Verify file exists
	fullPath := filepath.Join(tempDir, result.FilePath)
	content, err := os.ReadFile(fullPath)
	if err != nil {
		t.Fatalf("failed to read file: %v", err)
	}

	if string(content) != result.Content {
		t.Errorf("content mismatch")
	}
}

// TestFileWriterCreateDirectoryStructureDisabled tests directory creation when disabled
func TestFileWriterCreateDirectoryStructureDisabled(t *testing.T) {
	tempDir := t.TempDir()

	config := &WriterConfig{
		BasePath:   tempDir,
		CreateDirs: false, // Disable directory creation
	}

	writer := NewFileWriter(config)

	err := writer.CreateDirectoryStructure()
	if err == nil {
		t.Error("expected error when directory creation is disabled")
	}
}

// TestFileWriterPromptStrategy tests unsupported prompt strategy
func TestFileWriterPromptStrategy(t *testing.T) {
	tempDir := t.TempDir()

	// Create initial file
	initialPath := filepath.Join(tempDir, "test.go")
	if err := os.WriteFile(initialPath, []byte("original"), 0644); err != nil {
		t.Fatalf("failed to create initial file: %v", err)
	}

	config := &WriterConfig{
		BasePath:         tempDir,
		ConflictStrategy: ConflictPrompt, // Unsupported strategy
		CreateDirs:       false,
		FilePermissions:  0644,
	}

	writer := NewFileWriter(config)

	result := &GenerationResult{
		StructName: "Test",
		Target:     TargetModel,
		FilePath:   "test.go",
		Content:    "new content",
		Success:    true,
	}

	_, err := writer.Write(result)
	if err == nil {
		t.Error("expected error for unsupported prompt strategy")
	}
	if !strings.Contains(err.Error(), "not yet implemented") {
		t.Errorf("unexpected error message: %v", err)
	}
}
