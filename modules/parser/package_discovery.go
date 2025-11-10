package parser

import (
	"fmt"
	"go/build"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"

	"github.com/kousha/gometa/errors"
)

// PackageDiscovery handles Go package discovery and scanning
type PackageDiscovery struct {
	// BuildContext is the build context for package discovery
	BuildContext *build.Context

	// IgnoreDirs are directories to skip during scanning
	IgnoreDirs map[string]bool
}

// NewPackageDiscovery creates a new package discovery instance
func NewPackageDiscovery() *PackageDiscovery {
	return &PackageDiscovery{
		BuildContext: &build.Default,
		IgnoreDirs: map[string]bool{
			"vendor":       true,
			"node_modules": true,
			".git":         true,
			".idea":        true,
			"testdata":     true,
		},
	}
}

// PackageInfo contains discovered package information
type PackageInfo struct {
	// ImportPath is the package import path
	ImportPath string

	// Dir is the directory path
	Dir string

	// Name is the package name
	Name string

	// GoFiles are the Go source files
	GoFiles []string

	// IsStdLib indicates if this is a standard library package
	IsStdLib bool

	// Imports are the package imports
	Imports []string

	// TestFiles are the test files
	TestFiles []string
}

// DiscoverPackage discovers a single package at the given path
func (pd *PackageDiscovery) DiscoverPackage(path string) (*PackageInfo, error) {
	if path == "" {
		return nil, errors.NewInvalidInput("path", "cannot be empty").
			WithModule("parser").
			WithOperation("DiscoverPackage")
	}

	// Check if path exists
	if _, err := os.Stat(path); err != nil {
		return nil, errors.WrapFileSystem(err, "stat", path).
			WithModule("parser").
			WithOperation("DiscoverPackage")
	}

	// Import the package
	pkg, err := pd.BuildContext.ImportDir(path, build.ImportComment)
	if err != nil {
		return nil, errors.WrapInternal(err, "failed to import package").
			WithContext("path", path).
			WithModule("parser").
			WithOperation("DiscoverPackage")
	}

	return &PackageInfo{
		ImportPath: pkg.ImportPath,
		Dir:        pkg.Dir,
		Name:       pkg.Name,
		GoFiles:    pkg.GoFiles,
		IsStdLib:   pkg.Goroot,
		Imports:    pkg.Imports,
		TestFiles:  pkg.TestGoFiles,
	}, nil
}

// DiscoverPackages discovers all packages in a directory tree
func (pd *PackageDiscovery) DiscoverPackages(rootPath string) ([]*PackageInfo, error) {
	if rootPath == "" {
		return nil, errors.NewInvalidInput("root path", "cannot be empty").
			WithModule("parser").
			WithOperation("DiscoverPackages")
	}

	packages := make([]*PackageInfo, 0)

	err := pd.ScanDirectory(rootPath, func(pkgInfo *PackageInfo) error {
		packages = append(packages, pkgInfo)
		return nil
	})

	if err != nil {
		return nil, err
	}

	return packages, nil
}

// ScanDirectory recursively scans a directory for packages
func (pd *PackageDiscovery) ScanDirectory(rootPath string, callback func(*PackageInfo) error) error {
	return filepath.Walk(rootPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip non-directories
		if !info.IsDir() {
			return nil
		}

		// Skip ignored directories
		dirName := filepath.Base(path)
		if pd.IgnoreDirs[dirName] {
			return filepath.SkipDir
		}

		// Try to discover package in this directory
		pkgInfo, err := pd.DiscoverPackage(path)
		if err != nil {
			// Not a Go package, continue scanning
			return nil
		}

		// Skip if no Go files
		if len(pkgInfo.GoFiles) == 0 {
			return nil
		}

		// Call callback
		if callback != nil {
			if err := callback(pkgInfo); err != nil {
				return err
			}
		}

		return nil
	})
}

// FindGoFiles recursively finds all Go files in directory
func (pd *PackageDiscovery) FindGoFiles(rootPath string) ([]string, error) {
	files := make([]string, 0)

	err := filepath.Walk(rootPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip directories in ignore list
		if info.IsDir() {
			dirName := filepath.Base(path)
			if pd.IgnoreDirs[dirName] {
				return filepath.SkipDir
			}
			return nil
		}

		// Check if Go file
		if strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go") {
			files = append(files, path)
		}

		return nil
	})

	if err != nil {
		return nil, errors.WrapInternal(err, "failed to walk directory").
			WithContext("root_path", rootPath).
			WithModule("parser").
			WithOperation("FindGoFiles")
	}

	return files, nil
}

// GetPackageFiles returns all Go files in a package directory
func (pd *PackageDiscovery) GetPackageFiles(pkgPath string) ([]string, error) {
	files, err := ioutil.ReadDir(pkgPath)
	if err != nil {
		return nil, errors.WrapFileSystem(err, "read directory", pkgPath).
			WithModule("parser").
			WithOperation("GetPackageFiles")
	}

	goFiles := make([]string, 0)
	for _, file := range files {
		if file.IsDir() {
			continue
		}

		if strings.HasSuffix(file.Name(), ".go") && !strings.HasSuffix(file.Name(), "_test.go") {
			goFiles = append(goFiles, filepath.Join(pkgPath, file.Name()))
		}
	}

	return goFiles, nil
}

// IsGoPackage checks if directory contains a Go package
func (pd *PackageDiscovery) IsGoPackage(path string) bool {
	files, err := ioutil.ReadDir(path)
	if err != nil {
		return false
	}

	for _, file := range files {
		if !file.IsDir() && strings.HasSuffix(file.Name(), ".go") && !strings.HasSuffix(file.Name(), "_test.go") {
			return true
		}
	}

	return false
}

// GetPackageName extracts package name from directory
func (pd *PackageDiscovery) GetPackageName(path string) (string, error) {
	pkg, err := pd.BuildContext.ImportDir(path, 0)
	if err != nil {
		return "", errors.WrapInternal(err, "failed to get package name").
			WithContext("path", path).
			WithModule("parser").
			WithOperation("GetPackageName")
	}
	return pkg.Name, nil
}

// String returns formatted package info representation
func (pi *PackageInfo) String() string {
	return fmt.Sprintf("Package{Name: %s, Path: %s, Files: %d}",
		pi.Name, pi.ImportPath, len(pi.GoFiles))
}

// Validate checks PackageInfo validity
func (pi *PackageInfo) Validate() error {
	if pi.Name == "" {
		return errors.NewInvalidInput("package name", "cannot be empty").
			WithModule("parser").
			WithOperation("Validate")
	}
	if pi.Dir == "" {
		return errors.NewInvalidInput("package directory", "cannot be empty").
			WithModule("parser").
			WithOperation("Validate")
	}
	return nil
}

// RecursiveScanner provides recursive directory scanning
type RecursiveScanner struct {
	// MaxDepth limits recursion depth (0 = unlimited)
	MaxDepth int

	// FollowSymlinks enables symlink following
	FollowSymlinks bool

	// ExcludePatterns are glob patterns to exclude
	ExcludePatterns []string

	// IncludePatterns are glob patterns to include (if empty, include all)
	IncludePatterns []string

	// currentDepth tracks current recursion depth
	currentDepth int
}

// NewRecursiveScanner creates a new recursive scanner
func NewRecursiveScanner() *RecursiveScanner {
	return &RecursiveScanner{
		MaxDepth:        0, // unlimited
		FollowSymlinks:  false,
		ExcludePatterns: []string{"*/vendor/*", "*/.git/*", "*/node_modules/*"},
		IncludePatterns: []string{},
	}
}

// ScanResult represents a scan result
type ScanResult struct {
	Path     string
	IsDir    bool
	Size     int64
	ModTime  string
	Depth    int
	Package  string
	IsGoFile bool
}

// Scan recursively scans directory
func (rs *RecursiveScanner) Scan(rootPath string, callback func(*ScanResult) error) error {
	rs.currentDepth = 0
	return rs.scanRecursive(rootPath, callback, 0)
}

// scanRecursive implements recursive scanning
func (rs *RecursiveScanner) scanRecursive(path string, callback func(*ScanResult) error, depth int) error {
	// Check depth limit
	if rs.MaxDepth > 0 && depth >= rs.MaxDepth {
		return nil
	}

	// Get file info
	info, err := os.Lstat(path)
	if err != nil {
		return errors.WrapFileSystem(err, "stat", path).
			WithModule("parser").
			WithOperation("scanRecursive")
	}

	// Handle symlinks
	if info.Mode()&os.ModeSymlink != 0 {
		if !rs.FollowSymlinks {
			return nil
		}

		// Resolve symlink
		realPath, err := filepath.EvalSymlinks(path)
		if err != nil {
			return errors.WrapFileSystem(err, "resolve symlink", path).
				WithModule("parser").
				WithOperation("scanRecursive")
		}

		info, err = os.Stat(realPath)
		if err != nil {
			return errors.WrapFileSystem(err, "stat symlink target", realPath).
				WithContext("symlink", path).
				WithModule("parser").
				WithOperation("scanRecursive")
		}
	}

	// Check exclusion patterns
	if rs.isExcluded(path) {
		if info.IsDir() {
			return filepath.SkipDir
		}
		return nil
	}

	// Check inclusion patterns
	if len(rs.IncludePatterns) > 0 && !rs.isIncluded(path) {
		return nil
	}

	// Create scan result
	result := &ScanResult{
		Path:     path,
		IsDir:    info.IsDir(),
		Size:     info.Size(),
		ModTime:  info.ModTime().Format("2006-01-02 15:04:05"),
		Depth:    depth,
		IsGoFile: strings.HasSuffix(path, ".go"),
	}

	// Call callback
	if callback != nil {
		if err := callback(result); err != nil {
			return err
		}
	}

	// Recurse into directories
	if info.IsDir() {
		entries, err := ioutil.ReadDir(path)
		if err != nil {
			return errors.WrapFileSystem(err, "read directory", path).
				WithModule("parser").
				WithOperation("scanRecursive")
		}

		for _, entry := range entries {
			entryPath := filepath.Join(path, entry.Name())
			if err := rs.scanRecursive(entryPath, callback, depth+1); err != nil {
				if err == filepath.SkipDir {
					continue
				}
				return err
			}
		}
	}

	return nil
}

// isExcluded checks if path matches exclusion patterns
func (rs *RecursiveScanner) isExcluded(path string) bool {
	for _, pattern := range rs.ExcludePatterns {
		matched, _ := filepath.Match(pattern, path)
		if matched {
			return true
		}

		// Also check if path contains pattern
		if strings.Contains(path, strings.Trim(pattern, "*")) {
			return true
		}
	}
	return false
}

// isIncluded checks if path matches inclusion patterns
func (rs *RecursiveScanner) isIncluded(path string) bool {
	if len(rs.IncludePatterns) == 0 {
		return true
	}

	for _, pattern := range rs.IncludePatterns {
		matched, _ := filepath.Match(pattern, path)
		if matched {
			return true
		}
	}
	return false
}

// AddExcludePattern adds an exclusion pattern
func (rs *RecursiveScanner) AddExcludePattern(pattern string) {
	rs.ExcludePatterns = append(rs.ExcludePatterns, pattern)
}

// AddIncludePattern adds an inclusion pattern
func (rs *RecursiveScanner) AddIncludePattern(pattern string) {
	rs.IncludePatterns = append(rs.IncludePatterns, pattern)
}
