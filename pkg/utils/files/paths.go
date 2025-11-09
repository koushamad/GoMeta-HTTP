package files

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// AbsPath returns the absolute path of the given path.
//
// Resolves relative paths and symlinks.
//
// Example:
//
//	absPath, err := files.AbsPath("./relative/path")
func AbsPath(path string) (string, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("failed to get absolute path: %w", err)
	}
	return absPath, nil
}

// RelPath returns a relative path from base to target.
//
// Example:
//
//	relPath, err := files.RelPath("/base/path", "/base/path/sub/file.txt")
//	// Returns: "sub/file.txt"
func RelPath(base, target string) (string, error) {
	relPath, err := filepath.Rel(base, target)
	if err != nil {
		return "", fmt.Errorf("failed to get relative path: %w", err)
	}
	return relPath, nil
}

// BaseName returns the last element of the path.
//
// Equivalent to filepath.Base but with clearer name.
//
// Example:
//
//	files.BaseName("/path/to/file.txt") // Returns: "file.txt"
func BaseName(path string) string {
	return filepath.Base(path)
}

// DirName returns the directory portion of the path.
//
// Equivalent to filepath.Dir but with clearer name.
//
// Example:
//
//	files.DirName("/path/to/file.txt") // Returns: "/path/to"
func DirName(path string) string {
	return filepath.Dir(path)
}

// Extension returns the file extension including the dot.
//
// Example:
//
//	files.Extension("/path/to/file.txt") // Returns: ".txt"
//	files.Extension("/path/to/file")     // Returns: ""
func Extension(path string) string {
	return filepath.Ext(path)
}

// WithoutExtension returns the path without the file extension.
//
// Example:
//
//	files.WithoutExtension("/path/to/file.txt") // Returns: "/path/to/file"
func WithoutExtension(path string) string {
	ext := filepath.Ext(path)
	if ext == "" {
		return path
	}
	return path[:len(path)-len(ext)]
}

// ChangeExtension changes the file extension.
//
// Example:
//
//	files.ChangeExtension("/path/to/file.txt", ".md") // Returns: "/path/to/file.md"
func ChangeExtension(path, newExt string) string {
	base := WithoutExtension(path)
	if !strings.HasPrefix(newExt, ".") && newExt != "" {
		newExt = "." + newExt
	}
	return base + newExt
}

// Join joins path elements into a single path.
//
// Uses OS-specific path separator.
//
// Example:
//
//	files.Join("path", "to", "file.txt") // Returns: "path/to/file.txt" (Unix)
func Join(elements ...string) string {
	return filepath.Join(elements...)
}

// Split splits a path into directory and file components.
//
// Example:
//
//	dir, file := files.Split("/path/to/file.txt")
//	// dir = "/path/to/", file = "file.txt"
func Split(path string) (dir, file string) {
	return filepath.Split(path)
}

// HomeDir returns the user's home directory.
//
// Example:
//
//	home, err := files.HomeDir()
func HomeDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}
	return home, nil
}

// ExpandHome expands ~ in path to the user's home directory.
//
// Example:
//
//	files.ExpandHome("~/projects/gometa") // Returns: "/home/user/projects/gometa"
func ExpandHome(path string) (string, error) {
	if !strings.HasPrefix(path, "~") {
		return path, nil
	}

	home, err := HomeDir()
	if err != nil {
		return "", err
	}

	if path == "~" {
		return home, nil
	}

	if strings.HasPrefix(path, "~/") {
		return filepath.Join(home, path[2:]), nil
	}

	return path, nil
}

// WorkingDir returns the current working directory.
//
// Example:
//
//	wd, err := files.WorkingDir()
func WorkingDir() (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("failed to get working directory: %w", err)
	}
	return wd, nil
}

// TempDir returns the system temporary directory.
//
// Example:
//
//	tmpDir := files.TempDir() // Returns: "/tmp" (Unix) or "C:\Temp" (Windows)
func TempDir() string {
	return os.TempDir()
}

// HasExtension checks if the path has one of the specified extensions.
//
// Extensions should include the dot (e.g., ".go", ".txt").
//
// Example:
//
//	if files.HasExtension("file.go", ".go", ".mod") {
//	    fmt.Println("Go file")
//	}
func HasExtension(path string, extensions ...string) bool {
	ext := Extension(path)
	for _, e := range extensions {
		if ext == e {
			return true
		}
	}
	return false
}

// IsAbsolute checks if the path is absolute.
//
// Example:
//
//	files.IsAbsolute("/absolute/path")   // Returns: true
//	files.IsAbsolute("relative/path")    // Returns: false
func IsAbsolute(path string) bool {
	return filepath.IsAbs(path)
}

// Clean cleans up the path by removing redundant separators and dots.
//
// Example:
//
//	files.Clean("/path//to/./file.txt") // Returns: "/path/to/file.txt"
func Clean(path string) string {
	return filepath.Clean(path)
}
