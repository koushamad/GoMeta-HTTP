package builder

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/kousha/gometa/errors"
)

// FileArtifactManager implements the ArtifactManager interface using the file system
type FileArtifactManager struct {
	// baseDir is the root directory for artifacts
	baseDir string
	// enableVersioning enables artifact versioning
	enableVersioning bool
}

// NewFileArtifactManager creates a new file-based artifact manager
func NewFileArtifactManager(baseDir string, enableVersioning bool) (*FileArtifactManager, error) {
	// Create base directory if it doesn't exist
	if err := os.MkdirAll(baseDir, 0755); err != nil {
		return nil, errors.WrapFileSystem(err, "create directory", baseDir).
			WithContext("directory_type", "artifact_base").
			WithModule("builder").
			WithOperation("NewFileArtifactManager")
	}

	return &FileArtifactManager{
		baseDir:          baseDir,
		enableVersioning: enableVersioning,
	}, nil
}

// Store stores an artifact with metadata
func (m *FileArtifactManager) Store(artifactPath string, metadata *ArtifactMetadata) error {
	// Validate inputs
	if artifactPath == "" {
		return errors.NewInvalidInput("artifact path", "cannot be empty").
			WithModule("builder").
			WithOperation("Store")
	}
	if metadata == nil {
		return errors.NewInvalidInput("metadata", "cannot be nil").
			WithModule("builder").
			WithOperation("Store")
	}
	if metadata.Target == "" {
		return errors.NewInvalidInput("metadata target", "cannot be empty").
			WithModule("builder").
			WithOperation("Store")
	}

	// Check if artifact exists
	if _, err := os.Stat(artifactPath); os.IsNotExist(err) {
		return errors.NewNotFound("artifact file", artifactPath).
			WithModule("builder").
			WithOperation("Store")
	}

	// Generate version if not provided
	if metadata.Version == "" {
		metadata.Version = m.generateVersion()
	}

	// Set timestamp if not provided
	if metadata.Timestamp.IsZero() {
		metadata.Timestamp = time.Now()
	}

	// Calculate hash if not provided
	if metadata.Hash == "" {
		hash, err := m.calculateHash(artifactPath)
		if err != nil {
			return errors.WrapInternal(err, "failed to calculate artifact hash").
				WithContext("artifact_path", artifactPath).
				WithModule("builder").
				WithOperation("Store")
		}
		metadata.Hash = hash
	}

	// Get file size if not provided
	if metadata.Size == 0 {
		fileInfo, err := os.Stat(artifactPath)
		if err != nil {
			return errors.WrapFileSystem(err, "stat", artifactPath).
				WithModule("builder").
				WithOperation("Store")
		}
		metadata.Size = fileInfo.Size()
	}

	// Get Go version if not provided
	if metadata.GoVersion == "" {
		goVersion, err := m.getGoVersion()
		if err == nil {
			metadata.GoVersion = goVersion
		}
	}

	// Get platform if not provided
	if metadata.Platform == "" {
		metadata.Platform = runtime.GOOS + "/" + runtime.GOARCH
	}

	// Create target directory
	targetDir := m.getTargetDir(metadata.Target)
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return errors.WrapFileSystem(err, "create directory", targetDir).
			WithContext("target", metadata.Target).
			WithModule("builder").
			WithOperation("Store")
	}

	// Create version directory if versioning is enabled
	var destDir string
	if m.enableVersioning {
		destDir = filepath.Join(targetDir, metadata.Version)
		if err := os.MkdirAll(destDir, 0755); err != nil {
			return errors.WrapFileSystem(err, "create directory", destDir).
				WithContext("target", metadata.Target).
				WithContext("version", metadata.Version).
				WithModule("builder").
				WithOperation("Store")
		}
	} else {
		destDir = targetDir
	}

	// Copy artifact to destination
	destPath := filepath.Join(destDir, filepath.Base(artifactPath))
	if err := m.copyFile(artifactPath, destPath); err != nil {
		return errors.WrapInternal(err, "failed to copy artifact").
			WithContext("source", artifactPath).
			WithContext("destination", destPath).
			WithModule("builder").
			WithOperation("Store")
	}

	// Save metadata
	metadataPath := filepath.Join(destDir, "metadata.json")
	if err := m.saveMetadata(metadata, metadataPath); err != nil {
		return errors.WrapInternal(err, "failed to save metadata").
			WithContext("metadata_path", metadataPath).
			WithModule("builder").
			WithOperation("Store")
	}

	return nil
}

// Get retrieves an artifact by target and version
func (m *FileArtifactManager) Get(target string, version string) (string, error) {
	if target == "" {
		return "", errors.NewInvalidInput("target", "cannot be empty").
			WithModule("builder").
			WithOperation("Get")
	}

	// If version is empty, get latest
	if version == "" {
		version = "latest"
	}

	var artifactDir string
	if m.enableVersioning {
		if version == "latest" {
			// Find latest version
			latestVersion, err := m.getLatestVersion(target)
			if err != nil {
				return "", errors.WrapInternal(err, "failed to get latest version").
					WithContext("target", target).
					WithModule("builder").
					WithOperation("Get")
			}
			version = latestVersion
		}
		artifactDir = filepath.Join(m.getTargetDir(target), version)
	} else {
		artifactDir = m.getTargetDir(target)
	}

	// Check if directory exists
	if _, err := os.Stat(artifactDir); os.IsNotExist(err) {
		return "", errors.NewNotFound("artifact", target).
			WithContext("version", version).
			WithModule("builder").
			WithOperation("Get")
	}

	// Find artifact file (first non-metadata file)
	entries, err := os.ReadDir(artifactDir)
	if err != nil {
		return "", errors.WrapFileSystem(err, "read directory", artifactDir).
			WithContext("target", target).
			WithContext("version", version).
			WithModule("builder").
			WithOperation("Get")
	}

	for _, entry := range entries {
		if entry.IsDir() || entry.Name() == "metadata.json" {
			continue
		}
		return filepath.Join(artifactDir, entry.Name()), nil
	}

	return "", errors.NewNotFound("artifact file", "").
		WithContext("target", target).
		WithContext("version", version).
		WithContext("directory", artifactDir).
		WithModule("builder").
		WithOperation("Get")
}

// List lists all artifacts for a target
func (m *FileArtifactManager) List(target string) ([]*ArtifactMetadata, error) {
	if target == "" {
		return nil, errors.NewInvalidInput("target", "cannot be empty").
			WithModule("builder").
			WithOperation("List")
	}

	targetDir := m.getTargetDir(target)

	// Check if target directory exists
	if _, err := os.Stat(targetDir); os.IsNotExist(err) {
		return []*ArtifactMetadata{}, nil // No artifacts yet
	}

	var metadataList []*ArtifactMetadata

	if m.enableVersioning {
		// List all version directories
		entries, err := os.ReadDir(targetDir)
		if err != nil {
			return nil, errors.WrapFileSystem(err, "read directory", targetDir).
				WithContext("target", target).
				WithModule("builder").
				WithOperation("List")
		}

		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}

			metadataPath := filepath.Join(targetDir, entry.Name(), "metadata.json")
			metadata, err := m.loadMetadata(metadataPath)
			if err != nil {
				continue // Skip if metadata cannot be loaded
			}

			metadataList = append(metadataList, metadata)
		}
	} else {
		// Single metadata file
		metadataPath := filepath.Join(targetDir, "metadata.json")
		metadata, err := m.loadMetadata(metadataPath)
		if err == nil {
			metadataList = append(metadataList, metadata)
		}
	}

	// Sort by timestamp (newest first)
	sort.Slice(metadataList, func(i, j int) bool {
		return metadataList[i].Timestamp.After(metadataList[j].Timestamp)
	})

	return metadataList, nil
}

// Delete deletes an artifact
func (m *FileArtifactManager) Delete(target string, version string) error {
	if target == "" {
		return errors.NewInvalidInput("target", "cannot be empty").
			WithModule("builder").
			WithOperation("Delete")
	}

	var artifactDir string
	if m.enableVersioning {
		if version == "" || version == "latest" {
			return errors.NewInvalidInput("version", "must specify version when deleting, cannot use 'latest'").
				WithContext("target", target).
				WithModule("builder").
				WithOperation("Delete")
		}
		artifactDir = filepath.Join(m.getTargetDir(target), version)
	} else {
		artifactDir = m.getTargetDir(target)
	}

	// Check if directory exists
	if _, err := os.Stat(artifactDir); os.IsNotExist(err) {
		return errors.NewNotFound("artifact", target).
			WithContext("version", version).
			WithModule("builder").
			WithOperation("Delete")
	}

	// Delete directory
	if err := os.RemoveAll(artifactDir); err != nil {
		return errors.WrapFileSystem(err, "remove", artifactDir).
			WithContext("target", target).
			WithContext("version", version).
			WithModule("builder").
			WithOperation("Delete")
	}

	return nil
}

// GetMetadata retrieves artifact metadata
func (m *FileArtifactManager) GetMetadata(target string, version string) (*ArtifactMetadata, error) {
	if target == "" {
		return nil, errors.NewInvalidInput("target", "cannot be empty").
			WithModule("builder").
			WithOperation("GetMetadata")
	}

	// If version is empty, get latest
	if version == "" {
		version = "latest"
	}

	var metadataPath string
	if m.enableVersioning {
		if version == "latest" {
			// Find latest version
			latestVersion, err := m.getLatestVersion(target)
			if err != nil {
				return nil, errors.WrapInternal(err, "failed to get latest version").
					WithContext("target", target).
					WithModule("builder").
					WithOperation("GetMetadata")
			}
			version = latestVersion
		}
		metadataPath = filepath.Join(m.getTargetDir(target), version, "metadata.json")
	} else {
		metadataPath = filepath.Join(m.getTargetDir(target), "metadata.json")
	}

	return m.loadMetadata(metadataPath)
}

// getTargetDir returns the directory path for a target
func (m *FileArtifactManager) getTargetDir(target string) string {
	return filepath.Join(m.baseDir, target)
}

// generateVersion generates a timestamp-based version string
func (m *FileArtifactManager) generateVersion() string {
	return time.Now().Format("20060102_150405")
}

// getLatestVersion finds the latest version for a target
func (m *FileArtifactManager) getLatestVersion(target string) (string, error) {
	targetDir := m.getTargetDir(target)

	entries, err := os.ReadDir(targetDir)
	if err != nil {
		return "", errors.WrapFileSystem(err, "read directory", targetDir).
			WithContext("target", target).
			WithModule("builder").
			WithOperation("getLatestVersion")
	}

	var versions []string
	for _, entry := range entries {
		if entry.IsDir() {
			versions = append(versions, entry.Name())
		}
	}

	if len(versions) == 0 {
		return "", errors.NewNotFound("versions", target).
			WithModule("builder").
			WithOperation("getLatestVersion")
	}

	// Sort versions (lexicographically, works for timestamp format)
	sort.Strings(versions)

	// Return latest (last in sorted list)
	return versions[len(versions)-1], nil
}

// calculateHash calculates SHA-256 hash of a file
func (m *FileArtifactManager) calculateHash(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", errors.WrapFileSystem(err, "open", path).
			WithModule("builder").
			WithOperation("calculateHash")
	}
	defer func() {
		if closeErr := file.Close(); closeErr != nil {
			err = errors.WrapFileSystem(closeErr, "close", path).
				WithModule("builder").
				WithOperation("calculateHash")
		}
	}()

	hasher := sha256.New()
	if _, err := io.Copy(hasher, file); err != nil {
		return "", errors.WrapInternal(err, "failed to calculate hash").
			WithContext("path", path).
			WithModule("builder").
			WithOperation("calculateHash")
	}

	return fmt.Sprintf("%x", hasher.Sum(nil)), nil
}

// copyFile copies a file from src to dst
func (m *FileArtifactManager) copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return errors.WrapFileSystem(err, "open", src).
			WithModule("builder").
			WithOperation("copyFile")
	}
	defer func() {
		if closeErr := sourceFile.Close(); closeErr != nil {
			err = errors.WrapFileSystem(closeErr, "close", src).
				WithModule("builder").
				WithOperation("copyFile")
		}
	}()

	destFile, err := os.Create(dst)
	if err != nil {
		return errors.WrapFileSystem(err, "create", dst).
			WithModule("builder").
			WithOperation("copyFile")
	}
	defer func() {
		if closeErr := destFile.Close(); closeErr != nil {
			err = errors.WrapFileSystem(closeErr, "close", dst).
				WithModule("builder").
				WithOperation("copyFile")
		}
	}()

	if _, err := io.Copy(destFile, sourceFile); err != nil {
		return errors.WrapInternal(err, "failed to copy file").
			WithContext("source", src).
			WithContext("destination", dst).
			WithModule("builder").
			WithOperation("copyFile")
	}

	return nil
}

// saveMetadata saves metadata to a JSON file
func (m *FileArtifactManager) saveMetadata(metadata *ArtifactMetadata, path string) error {
	data, err := json.MarshalIndent(metadata, "", "  ")
	if err != nil {
		return errors.WrapInternal(err, "failed to marshal metadata").
			WithContext("path", path).
			WithModule("builder").
			WithOperation("saveMetadata")
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return errors.WrapFileSystem(err, "write", path).
			WithModule("builder").
			WithOperation("saveMetadata")
	}

	return nil
}

// loadMetadata loads metadata from a JSON file
func (m *FileArtifactManager) loadMetadata(path string) (*ArtifactMetadata, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, errors.WrapFileSystem(err, "read", path).
			WithModule("builder").
			WithOperation("loadMetadata")
	}

	var metadata ArtifactMetadata
	if err := json.Unmarshal(data, &metadata); err != nil {
		return nil, errors.WrapInternal(err, "failed to unmarshal metadata").
			WithContext("path", path).
			WithModule("builder").
			WithOperation("loadMetadata")
	}

	return &metadata, nil
}

// getGoVersion returns the Go version
func (m *FileArtifactManager) getGoVersion() (string, error) {
	cmd := exec.Command("go", "version")
	output, err := cmd.Output()
	if err != nil {
		return "", errors.WrapInternal(err, "failed to get go version").
			WithModule("builder").
			WithOperation("getGoVersion")
	}

	// Parse "go version go1.21.0 darwin/arm64"
	parts := strings.Fields(string(output))
	if len(parts) >= 3 {
		return parts[2], nil // e.g., "go1.21.0"
	}

	return strings.TrimSpace(string(output)), nil
}

// Clean removes all artifacts for a target
func (m *FileArtifactManager) Clean(target string) error {
	if target == "" {
		return errors.NewInvalidInput("target", "cannot be empty").
			WithModule("builder").
			WithOperation("Clean")
	}

	targetDir := m.getTargetDir(target)

	// Check if directory exists
	if _, err := os.Stat(targetDir); os.IsNotExist(err) {
		return nil // Nothing to clean
	}

	// Remove target directory
	if err := os.RemoveAll(targetDir); err != nil {
		return errors.WrapFileSystem(err, "remove", targetDir).
			WithContext("target", target).
			WithModule("builder").
			WithOperation("Clean")
	}

	return nil
}

// CleanAll removes all artifacts
func (m *FileArtifactManager) CleanAll() error {
	// Remove base directory
	if err := os.RemoveAll(m.baseDir); err != nil {
		return errors.WrapFileSystem(err, "remove", m.baseDir).
			WithModule("builder").
			WithOperation("CleanAll")
	}

	// Recreate base directory
	if err := os.MkdirAll(m.baseDir, 0755); err != nil {
		return errors.WrapFileSystem(err, "create directory", m.baseDir).
			WithModule("builder").
			WithOperation("CleanAll")
	}

	return nil
}
