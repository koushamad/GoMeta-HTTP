package files

import (
	"fmt"
	"os"
	"path/filepath"
)

// EnsureDir creates a directory and all parent directories if they don't exist.
//
// Equivalent to mkdir -p. Does nothing if the directory already exists.
//
// Example:
//
//	if err := files.EnsureDir("/path/to/deep/directory"); err != nil {
//	    return err
//	}
func EnsureDir(path string) error {
	if IsDir(path) {
		return nil // Already exists
	}

	if err := os.MkdirAll(path, 0755); err != nil {
		return fmt.Errorf("failed to create directory %s: %w", path, err)
	}

	return nil
}

// EnsureFile creates an empty file if it doesn't exist.
//
// Creates parent directories if needed. Does nothing if file already exists.
//
// Example:
//
//	if err := files.EnsureFile("/path/to/file.txt"); err != nil {
//	    return err
//	}
func EnsureFile(path string) error {
	if IsFile(path) {
		return nil // Already exists
	}

	// Ensure parent directory exists
	dir := filepath.Dir(path)
	if err := EnsureDir(dir); err != nil {
		return err
	}

	// Create empty file
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("failed to create file %s: %w", path, err)
	}
	defer f.Close()

	return nil
}

// WriteFile writes content to a file, creating it if needed.
//
// Creates parent directories if needed. Overwrites existing file.
//
// Example:
//
//	if err := files.WriteFile("/path/to/file.txt", []byte("content")); err != nil {
//	    return err
//	}
func WriteFile(path string, content []byte) error {
	// Ensure parent directory exists
	dir := filepath.Dir(path)
	if err := EnsureDir(dir); err != nil {
		return err
	}

	// Write file
	if err := os.WriteFile(path, content, 0644); err != nil {
		return fmt.Errorf("failed to write file %s: %w", path, err)
	}

	return nil
}

// WriteFileString writes string content to a file.
//
// Convenience wrapper around WriteFile for string content.
//
// Example:
//
//	if err := files.WriteFileString("/path/to/file.txt", "content"); err != nil {
//	    return err
//	}
func WriteFileString(path string, content string) error {
	return WriteFile(path, []byte(content))
}

// AppendFile appends content to a file, creating it if needed.
//
// Example:
//
//	if err := files.AppendFile("/path/to/log.txt", []byte("new line\n")); err != nil {
//	    return err
//	}
func AppendFile(path string, content []byte) error {
	// Ensure parent directory exists
	dir := filepath.Dir(path)
	if err := EnsureDir(dir); err != nil {
		return err
	}

	// Open file in append mode
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("failed to open file for append %s: %w", path, err)
	}
	defer f.Close()

	// Write content
	if _, err := f.Write(content); err != nil {
		return fmt.Errorf("failed to append to file %s: %w", path, err)
	}

	return nil
}

// Copy copies a file from src to dst.
//
// Creates parent directories if needed. Preserves file permissions.
//
// Example:
//
//	if err := files.Copy("/src/file.txt", "/dst/file.txt"); err != nil {
//	    return err
//	}
func Copy(src, dst string) error {
	// Check source exists
	if err := MustBeFile(src); err != nil {
		return err
	}

	// Read source file
	content, err := os.ReadFile(src)
	if err != nil {
		return fmt.Errorf("failed to read source file %s: %w", src, err)
	}

	// Get source file permissions
	srcInfo, err := os.Stat(src)
	if err != nil {
		return fmt.Errorf("failed to stat source file %s: %w", src, err)
	}

	// Ensure destination directory exists
	dstDir := filepath.Dir(dst)
	if err := EnsureDir(dstDir); err != nil {
		return err
	}

	// Write to destination with same permissions
	if err := os.WriteFile(dst, content, srcInfo.Mode()); err != nil {
		return fmt.Errorf("failed to write destination file %s: %w", dst, err)
	}

	return nil
}

// Move moves a file or directory from src to dst.
//
// Creates parent directories if needed.
//
// Example:
//
//	if err := files.Move("/old/path", "/new/path"); err != nil {
//	    return err
//	}
func Move(src, dst string) error {
	if !Exists(src) {
		return fmt.Errorf("source does not exist: %s", src)
	}

	// Ensure destination directory exists
	dstDir := filepath.Dir(dst)
	if err := EnsureDir(dstDir); err != nil {
		return err
	}

	// Rename (move) the file
	if err := os.Rename(src, dst); err != nil {
		return fmt.Errorf("failed to move %s to %s: %w", src, dst, err)
	}

	return nil
}

// Remove removes a file or directory.
//
// For directories, removes recursively (like rm -rf).
//
// Example:
//
//	if err := files.Remove("/path/to/remove"); err != nil {
//	    return err
//	}
func Remove(path string) error {
	if !Exists(path) {
		return nil // Already removed
	}

	if err := os.RemoveAll(path); err != nil {
		return fmt.Errorf("failed to remove %s: %w", path, err)
	}

	return nil
}
