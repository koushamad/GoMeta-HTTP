package builder

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestNewFileArtifactManager(t *testing.T) {
	tests := []struct {
		name             string
		baseDir          string
		enableVersioning bool
		expectErr        bool
	}{
		{
			name:             "create with versioning enabled",
			baseDir:          filepath.Join(t.TempDir(), "artifacts"),
			enableVersioning: true,
			expectErr:        false,
		},
		{
			name:             "create without versioning",
			baseDir:          filepath.Join(t.TempDir(), "artifacts"),
			enableVersioning: false,
			expectErr:        false,
		},
		{
			name:             "create nested directory",
			baseDir:          filepath.Join(t.TempDir(), "deep", "nested", "artifacts"),
			enableVersioning: true,
			expectErr:        false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manager, err := NewFileArtifactManager(tt.baseDir, tt.enableVersioning)

			if (err != nil) != tt.expectErr {
				t.Fatalf("NewFileArtifactManager() error = %v, expectErr %v", err, tt.expectErr)
			}

			if !tt.expectErr {
				if manager == nil {
					t.Fatal("NewFileArtifactManager() returned nil")
				}
				if manager.baseDir != tt.baseDir {
					t.Errorf("baseDir = %s, want %s", manager.baseDir, tt.baseDir)
				}
				if manager.enableVersioning != tt.enableVersioning {
					t.Errorf("enableVersioning = %v, want %v", manager.enableVersioning, tt.enableVersioning)
				}
				// Verify directory was created
				if _, err := os.Stat(tt.baseDir); os.IsNotExist(err) {
					t.Error("Base directory was not created")
				}
			}
		})
	}
}

func TestFileArtifactManagerStore(t *testing.T) {
	tests := []struct {
		name          string
		setupFunc     func(t *testing.T) (string, *ArtifactMetadata)
		versioning    bool
		expectErr     bool
		errorContains string
	}{
		{
			name: "store artifact with versioning",
			setupFunc: func(t *testing.T) (string, *ArtifactMetadata) {
				tempDir := t.TempDir()
				artifactPath := filepath.Join(tempDir, "binary")
				if err := os.WriteFile(artifactPath, []byte("test binary"), 0644); err != nil {
					t.Fatal(err)
				}
				metadata := &ArtifactMetadata{
					Target:  "testapp",
					Version: "1.0.0",
				}
				return artifactPath, metadata
			},
			versioning: true,
			expectErr:  false,
		},
		{
			name: "store artifact without versioning",
			setupFunc: func(t *testing.T) (string, *ArtifactMetadata) {
				tempDir := t.TempDir()
				artifactPath := filepath.Join(tempDir, "binary")
				if err := os.WriteFile(artifactPath, []byte("test binary"), 0644); err != nil {
					t.Fatal(err)
				}
				metadata := &ArtifactMetadata{
					Target: "testapp",
				}
				return artifactPath, metadata
			},
			versioning: false,
			expectErr:  false,
		},
		{
			name: "store artifact with empty path",
			setupFunc: func(t *testing.T) (string, *ArtifactMetadata) {
				metadata := &ArtifactMetadata{Target: "testapp"}
				return "", metadata
			},
			versioning:    true,
			expectErr:     true,
			errorContains: "artifact path cannot be empty",
		},
		{
			name: "store artifact with nil metadata",
			setupFunc: func(t *testing.T) (string, *ArtifactMetadata) {
				tempDir := t.TempDir()
				artifactPath := filepath.Join(tempDir, "binary")
				if err := os.WriteFile(artifactPath, []byte("test"), 0644); err != nil {
					t.Fatal(err)
				}
				return artifactPath, nil
			},
			versioning:    true,
			expectErr:     true,
			errorContains: "metadata cannot be nil",
		},
		{
			name: "store artifact with empty target",
			setupFunc: func(t *testing.T) (string, *ArtifactMetadata) {
				tempDir := t.TempDir()
				artifactPath := filepath.Join(tempDir, "binary")
				if err := os.WriteFile(artifactPath, []byte("test"), 0644); err != nil {
					t.Fatal(err)
				}
				metadata := &ArtifactMetadata{Target: ""}
				return artifactPath, metadata
			},
			versioning:    true,
			expectErr:     true,
			errorContains: "target cannot be empty",
		},
		{
			name: "store non-existent artifact",
			setupFunc: func(t *testing.T) (string, *ArtifactMetadata) {
				metadata := &ArtifactMetadata{Target: "testapp"}
				return "/nonexistent/path", metadata
			},
			versioning:    true,
			expectErr:     true,
			errorContains: "artifact file does not exist",
		},
		{
			name: "store with auto-generated version",
			setupFunc: func(t *testing.T) (string, *ArtifactMetadata) {
				tempDir := t.TempDir()
				artifactPath := filepath.Join(tempDir, "binary")
				if err := os.WriteFile(artifactPath, []byte("test"), 0644); err != nil {
					t.Fatal(err)
				}
				metadata := &ArtifactMetadata{
					Target: "testapp",
					// Version will be auto-generated
				}
				return artifactPath, metadata
			},
			versioning: true,
			expectErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			baseDir := t.TempDir()
			manager, err := NewFileArtifactManager(baseDir, tt.versioning)
			if err != nil {
				t.Fatalf("NewFileArtifactManager() failed: %v", err)
			}

			artifactPath, metadata := tt.setupFunc(t)
			err = manager.Store(artifactPath, metadata)

			if (err != nil) != tt.expectErr {
				t.Fatalf("Store() error = %v, expectErr %v", err, tt.expectErr)
			}

			if tt.expectErr && tt.errorContains != "" {
				if !strings.Contains(err.Error(), tt.errorContains) {
					t.Errorf("Error = %v, should contain %s", err, tt.errorContains)
				}
			}

			if !tt.expectErr && metadata != nil {
				// Verify artifact was stored
				targetDir := filepath.Join(baseDir, metadata.Target)
				if _, err := os.Stat(targetDir); os.IsNotExist(err) {
					t.Error("Target directory was not created")
				}

				// Verify metadata file was created
				var metadataPath string
				if tt.versioning && metadata.Version != "" {
					metadataPath = filepath.Join(targetDir, metadata.Version, "metadata.json")
				} else if tt.versioning {
					// Version was auto-generated, find it
					entries, _ := os.ReadDir(targetDir)
					if len(entries) > 0 {
						metadataPath = filepath.Join(targetDir, entries[0].Name(), "metadata.json")
					}
				} else {
					metadataPath = filepath.Join(targetDir, "metadata.json")
				}

				if metadataPath != "" {
					if _, err := os.Stat(metadataPath); os.IsNotExist(err) {
						t.Error("Metadata file was not created")
					}
				}
			}
		})
	}
}

func TestFileArtifactManagerGet(t *testing.T) {
	tests := []struct {
		name      string
		setupFunc func(t *testing.T, manager *FileArtifactManager)
		target    string
		version   string
		expectErr bool
		checkFunc func(*testing.T, string)
	}{
		{
			name: "get existing artifact with version",
			setupFunc: func(t *testing.T, manager *FileArtifactManager) {
				tempDir := t.TempDir()
				artifactPath := filepath.Join(tempDir, "app")
				if err := os.WriteFile(artifactPath, []byte("binary"), 0644); err != nil {
					t.Fatal(err)
				}
				metadata := &ArtifactMetadata{
					Target:  "myapp",
					Version: "1.0.0",
				}
				if err := manager.Store(artifactPath, metadata); err != nil {
					t.Fatal(err)
				}
			},
			target:    "myapp",
			version:   "1.0.0",
			expectErr: false,
			checkFunc: func(t *testing.T, path string) {
				if path == "" {
					t.Error("Get() returned empty path")
				}
				if _, err := os.Stat(path); os.IsNotExist(err) {
					t.Error("Artifact file does not exist at returned path")
				}
			},
		},
		{
			name: "get latest version",
			setupFunc: func(t *testing.T, manager *FileArtifactManager) {
				tempDir := t.TempDir()
				// Store multiple versions
				for _, version := range []string{"1.0.0", "1.1.0", "2.0.0"} {
					artifactPath := filepath.Join(tempDir, "app-"+version)
					if err := os.WriteFile(artifactPath, []byte("binary-"+version), 0644); err != nil {
						t.Fatal(err)
					}
					metadata := &ArtifactMetadata{
						Target:  "myapp",
						Version: version,
					}
					if err := manager.Store(artifactPath, metadata); err != nil {
						t.Fatal(err)
					}
					time.Sleep(10 * time.Millisecond) // Ensure different timestamps
				}
			},
			target:    "myapp",
			version:   "", // Empty means latest
			expectErr: false,
			checkFunc: func(t *testing.T, path string) {
				if path == "" {
					t.Error("Get() returned empty path for latest version")
				}
			},
		},
		{
			name:      "get with empty target",
			setupFunc: func(t *testing.T, manager *FileArtifactManager) {},
			target:    "",
			version:   "1.0.0",
			expectErr: true,
		},
		{
			name:      "get non-existent artifact",
			setupFunc: func(t *testing.T, manager *FileArtifactManager) {},
			target:    "nonexistent",
			version:   "1.0.0",
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			baseDir := t.TempDir()
			manager, err := NewFileArtifactManager(baseDir, true)
			if err != nil {
				t.Fatalf("NewFileArtifactManager() failed: %v", err)
			}

			tt.setupFunc(t, manager)

			path, err := manager.Get(tt.target, tt.version)

			if (err != nil) != tt.expectErr {
				t.Fatalf("Get() error = %v, expectErr %v", err, tt.expectErr)
			}

			if !tt.expectErr && tt.checkFunc != nil {
				tt.checkFunc(t, path)
			}
		})
	}
}

func TestFileArtifactManagerList(t *testing.T) {
	tests := []struct {
		name      string
		setupFunc func(t *testing.T, manager *FileArtifactManager)
		target    string
		expectErr bool
		checkFunc func(*testing.T, []*ArtifactMetadata)
	}{
		{
			name: "list artifacts for target",
			setupFunc: func(t *testing.T, manager *FileArtifactManager) {
				tempDir := t.TempDir()
				for i, version := range []string{"1.0.0", "1.1.0", "2.0.0"} {
					artifactPath := filepath.Join(tempDir, "app-"+version)
					if err := os.WriteFile(artifactPath, []byte("binary"), 0644); err != nil {
						t.Fatal(err)
					}
					metadata := &ArtifactMetadata{
						Target:  "myapp",
						Version: version,
					}
					if err := manager.Store(artifactPath, metadata); err != nil {
						t.Fatal(err)
					}
					// Sleep to ensure different timestamps
					if i < 2 {
						time.Sleep(10 * time.Millisecond)
					}
				}
			},
			target:    "myapp",
			expectErr: false,
			checkFunc: func(t *testing.T, metadata []*ArtifactMetadata) {
				if len(metadata) != 3 {
					t.Errorf("List() returned %d items, want 3", len(metadata))
				}
			},
		},
		{
			name:      "list for non-existent target",
			setupFunc: func(t *testing.T, manager *FileArtifactManager) {},
			target:    "nonexistent",
			expectErr: false,
			checkFunc: func(t *testing.T, metadata []*ArtifactMetadata) {
				if len(metadata) != 0 {
					t.Errorf("List() for non-existent target should return empty slice, got %d items", len(metadata))
				}
			},
		},
		{
			name:      "list with empty target",
			setupFunc: func(t *testing.T, manager *FileArtifactManager) {},
			target:    "",
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			baseDir := t.TempDir()
			manager, err := NewFileArtifactManager(baseDir, true)
			if err != nil {
				t.Fatalf("NewFileArtifactManager() failed: %v", err)
			}

			tt.setupFunc(t, manager)

			metadata, err := manager.List(tt.target)

			if (err != nil) != tt.expectErr {
				t.Fatalf("List() error = %v, expectErr %v", err, tt.expectErr)
			}

			if !tt.expectErr && tt.checkFunc != nil {
				tt.checkFunc(t, metadata)
			}
		})
	}
}

func TestFileArtifactManagerDelete(t *testing.T) {
	tests := []struct {
		name      string
		setupFunc func(t *testing.T, manager *FileArtifactManager)
		target    string
		version   string
		expectErr bool
	}{
		{
			name: "delete specific version",
			setupFunc: func(t *testing.T, manager *FileArtifactManager) {
				tempDir := t.TempDir()
				artifactPath := filepath.Join(tempDir, "app")
				if err := os.WriteFile(artifactPath, []byte("binary"), 0644); err != nil {
					t.Fatal(err)
				}
				metadata := &ArtifactMetadata{
					Target:  "myapp",
					Version: "1.0.0",
				}
				if err := manager.Store(artifactPath, metadata); err != nil {
					t.Fatal(err)
				}
			},
			target:    "myapp",
			version:   "1.0.0",
			expectErr: false,
		},
		{
			name:      "delete with empty target",
			setupFunc: func(t *testing.T, manager *FileArtifactManager) {},
			target:    "",
			version:   "1.0.0",
			expectErr: true,
		},
		{
			name:      "delete non-existent version",
			setupFunc: func(t *testing.T, manager *FileArtifactManager) {},
			target:    "myapp",
			version:   "9.9.9",
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			baseDir := t.TempDir()
			manager, err := NewFileArtifactManager(baseDir, true)
			if err != nil {
				t.Fatalf("NewFileArtifactManager() failed: %v", err)
			}

			tt.setupFunc(t, manager)

			err = manager.Delete(tt.target, tt.version)

			if (err != nil) != tt.expectErr {
				t.Fatalf("Delete() error = %v, expectErr %v", err, tt.expectErr)
			}
		})
	}
}

func TestFileArtifactManagerGetMetadata(t *testing.T) {
	baseDir := t.TempDir()
	manager, err := NewFileArtifactManager(baseDir, true)
	if err != nil {
		t.Fatalf("NewFileArtifactManager() failed: %v", err)
	}

	// Store an artifact
	tempDir := t.TempDir()
	artifactPath := filepath.Join(tempDir, "app")
	if err := os.WriteFile(artifactPath, []byte("binary content"), 0644); err != nil {
		t.Fatal(err)
	}

	originalMetadata := &ArtifactMetadata{
		Target:    "myapp",
		Version:   "1.0.0",
		Platform:  "linux/amd64",
		GoVersion: "go1.21.0",
	}

	if err := manager.Store(artifactPath, originalMetadata); err != nil {
		t.Fatalf("Store() failed: %v", err)
	}

	// Retrieve metadata
	metadata, err := manager.GetMetadata("myapp", "1.0.0")
	if err != nil {
		t.Fatalf("GetMetadata() error = %v", err)
	}

	if metadata == nil {
		t.Fatal("GetMetadata() returned nil")
	}

	if metadata.Target != "myapp" {
		t.Errorf("Target = %s, want myapp", metadata.Target)
	}

	if metadata.Version != "1.0.0" {
		t.Errorf("Version = %s, want 1.0.0", metadata.Version)
	}
}

func TestFileArtifactManagerClean(t *testing.T) {
	baseDir := t.TempDir()
	manager, err := NewFileArtifactManager(baseDir, true)
	if err != nil {
		t.Fatalf("NewFileArtifactManager() failed: %v", err)
	}

	// Store multiple versions
	tempDir := t.TempDir()
	for i := 1; i <= 5; i++ {
		artifactPath := filepath.Join(tempDir, "app")
		if err := os.WriteFile(artifactPath, []byte("binary"), 0644); err != nil {
			t.Fatal(err)
		}
		metadata := &ArtifactMetadata{
			Target:  "myapp",
			Version: "1.0." + string(rune('0'+i)),
		}
		if err := manager.Store(artifactPath, metadata); err != nil {
			t.Fatal(err)
		}
		time.Sleep(10 * time.Millisecond)
	}

	// Clean all old versions
	err = manager.Clean("myapp")
	if err != nil {
		t.Fatalf("Clean() error = %v", err)
	}

	// Verify target directory was removed by Clean()
	targetDir := filepath.Join(baseDir, "myapp")
	if _, err := os.Stat(targetDir); err == nil {
		t.Error("Clean() should remove target directory")
	}
}

func TestFileArtifactManagerCleanAll(t *testing.T) {
	baseDir := t.TempDir()
	manager, err := NewFileArtifactManager(baseDir, true)
	if err != nil {
		t.Fatalf("NewFileArtifactManager() failed: %v", err)
	}

	// Store artifacts for multiple targets
	tempDir := t.TempDir()
	for _, target := range []string{"app1", "app2", "app3"} {
		artifactPath := filepath.Join(tempDir, target)
		if err := os.WriteFile(artifactPath, []byte("binary"), 0644); err != nil {
			t.Fatal(err)
		}
		metadata := &ArtifactMetadata{
			Target:  target,
			Version: "1.0.0",
		}
		if err := manager.Store(artifactPath, metadata); err != nil {
			t.Fatal(err)
		}
	}

	// Clean all
	err = manager.CleanAll()
	if err != nil {
		t.Fatalf("CleanAll() error = %v", err)
	}

	// Verify all artifacts are gone
	entries, err := os.ReadDir(baseDir)
	if err != nil {
		t.Fatalf("ReadDir() error = %v", err)
	}

	if len(entries) > 0 {
		t.Errorf("CleanAll() should remove all artifacts, found %d entries", len(entries))
	}
}

func TestFileArtifactManagerHashCalculation(t *testing.T) {
	baseDir := t.TempDir()
	manager, err := NewFileArtifactManager(baseDir, true)
	if err != nil {
		t.Fatalf("NewFileArtifactManager() failed: %v", err)
	}

	// Create test file
	tempDir := t.TempDir()
	artifactPath := filepath.Join(tempDir, "app")
	content := []byte("test binary content")
	if err := os.WriteFile(artifactPath, content, 0644); err != nil {
		t.Fatal(err)
	}

	metadata := &ArtifactMetadata{
		Target:  "myapp",
		Version: "1.0.0",
	}

	if err := manager.Store(artifactPath, metadata); err != nil {
		t.Fatalf("Store() failed: %v", err)
	}

	// Retrieve and verify hash was calculated
	retrievedMetadata, err := manager.GetMetadata("myapp", "1.0.0")
	if err != nil {
		t.Fatalf("GetMetadata() error = %v", err)
	}

	if retrievedMetadata.Hash == "" {
		t.Error("Hash should be calculated automatically")
	}

	// Verify hash length (SHA-256 is 64 hex characters)
	if len(retrievedMetadata.Hash) != 64 {
		t.Errorf("Hash length = %d, want 64", len(retrievedMetadata.Hash))
	}
}

func TestFileArtifactManagerSizeCalculation(t *testing.T) {
	baseDir := t.TempDir()
	manager, err := NewFileArtifactManager(baseDir, true)
	if err != nil {
		t.Fatalf("NewFileArtifactManager() failed: %v", err)
	}

	// Create test file with known size
	tempDir := t.TempDir()
	artifactPath := filepath.Join(tempDir, "app")
	content := []byte("test content with specific length")
	if err := os.WriteFile(artifactPath, content, 0644); err != nil {
		t.Fatal(err)
	}

	metadata := &ArtifactMetadata{
		Target:  "myapp",
		Version: "1.0.0",
	}

	if err := manager.Store(artifactPath, metadata); err != nil {
		t.Fatalf("Store() failed: %v", err)
	}

	// Retrieve and verify size was calculated
	retrievedMetadata, err := manager.GetMetadata("myapp", "1.0.0")
	if err != nil {
		t.Fatalf("GetMetadata() error = %v", err)
	}

	if retrievedMetadata.Size != int64(len(content)) {
		t.Errorf("Size = %d, want %d", retrievedMetadata.Size, len(content))
	}
}

func TestFileArtifactManagerWithoutVersioning(t *testing.T) {
	baseDir := t.TempDir()
	manager, err := NewFileArtifactManager(baseDir, false) // Versioning disabled
	if err != nil {
		t.Fatalf("NewFileArtifactManager() failed: %v", err)
	}

	// Store artifact
	tempDir := t.TempDir()
	artifactPath := filepath.Join(tempDir, "app")
	if err := os.WriteFile(artifactPath, []byte("binary"), 0644); err != nil {
		t.Fatal(err)
	}

	metadata := &ArtifactMetadata{
		Target:  "myapp",
		Version: "1.0.0", // Version provided but should be ignored
	}

	if err := manager.Store(artifactPath, metadata); err != nil {
		t.Fatalf("Store() failed: %v", err)
	}

	// Get without version (should work without versioning)
	path, err := manager.Get("myapp", "")
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if path == "" {
		t.Error("Get() should return path even without versioning")
	}
}
