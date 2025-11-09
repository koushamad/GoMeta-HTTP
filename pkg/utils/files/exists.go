// Package files provides file and directory manipulation utilities for GoMeta.
//
// This package contains functions for file existence checks, creation, path
// manipulation, and backup operations commonly needed in code generation.
package files

import (
	"errors"
	"fmt"
	"os"
)

// Exists checks if a file or directory exists at the given path.
//
// Returns true if the path exists (file or directory), false otherwise.
// Permission errors are treated as non-existence.
//
// Example:
//
//	if files.Exists("/path/to/file") {
//	    fmt.Println("File exists")
//	}
func Exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// IsFile checks if the path exists and is a regular file (not a directory).
//
// Returns true only if the path exists and is a regular file.
// Symlinks are followed to check the target type.
//
// Example:
//
//	if files.IsFile("/path/to/file.go") {
//	    fmt.Println("It's a file")
//	}
func IsFile(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return !info.IsDir()
}

// IsDir checks if the path exists and is a directory.
//
// Returns true only if the path exists and is a directory.
// Symlinks are followed to check the target type.
//
// Example:
//
//	if files.IsDir("/path/to/directory") {
//	    fmt.Println("It's a directory")
//	}
func IsDir(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.IsDir()
}

// IsSymlink checks if the path is a symbolic link.
//
// Returns true if the path exists and is a symlink.
// Does NOT follow the symlink.
//
// Example:
//
//	if files.IsSymlink("/path/to/link") {
//	    fmt.Println("It's a symlink")
//	}
func IsSymlink(path string) bool {
	info, err := os.Lstat(path) // Use Lstat to not follow symlinks
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeSymlink != 0
}

// MustExist returns an error if the path does not exist.
//
// Useful for validation and early error detection.
//
// Example:
//
//	if err := files.MustExist("/required/file"); err != nil {
//	    return fmt.Errorf("required file missing: %w", err)
//	}
func MustExist(path string) error {
	if !Exists(path) {
		return fmt.Errorf("path does not exist: %s", path)
	}
	return nil
}

// MustBeFile returns an error if the path does not exist or is not a file.
//
// Example:
//
//	if err := files.MustBeFile("/path/to/config.yaml"); err != nil {
//	    return err
//	}
func MustBeFile(path string) error {
	if !Exists(path) {
		return fmt.Errorf("file does not exist: %s", path)
	}
	if !IsFile(path) {
		return fmt.Errorf("path is not a file: %s", path)
	}
	return nil
}

// MustBeDir returns an error if the path does not exist or is not a directory.
//
// Example:
//
//	if err := files.MustBeDir("/path/to/directory"); err != nil {
//	    return err
//	}
func MustBeDir(path string) error {
	if !Exists(path) {
		return fmt.Errorf("directory does not exist: %s", path)
	}
	if !IsDir(path) {
		return fmt.Errorf("path is not a directory: %s", path)
	}
	return nil
}

// IsEmpty checks if a file or directory is empty.
//
// For files: returns true if file size is 0.
// For directories: returns true if directory contains no entries.
//
// Example:
//
//	isEmpty, err := files.IsEmpty("/path/to/file")
//	if err != nil {
//	    return err
//	}
//	if isEmpty {
//	    fmt.Println("File is empty")
//	}
func IsEmpty(path string) (bool, error) {
	info, err := os.Stat(path)
	if err != nil {
		return false, fmt.Errorf("failed to stat path: %w", err)
	}

	if !info.IsDir() {
		// For files, check if size is 0
		return info.Size() == 0, nil
	}

	// For directories, check if it contains any entries
	f, err := os.Open(path)
	if err != nil {
		return false, fmt.Errorf("failed to open directory: %w", err)
	}
	defer f.Close()

	_, err = f.Readdirnames(1) // Read just one entry
	if errors.Is(err, os.ErrNotExist) {
		return true, nil
	}
	if err != nil {
		return true, nil // Empty directory
	}

	return false, nil // Has entries
}
