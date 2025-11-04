package parser

import (
	"io/ioutil"
	"os"
	"path/filepath"
	"testing"
)

func TestNewPackageDiscovery(t *testing.T) {
	pd := NewPackageDiscovery()

	if pd == nil {
		t.Fatal("expected package discovery, got nil")
	}

	if pd.BuildContext == nil {
		t.Error("expected build context, got nil")
	}

	if len(pd.IgnoreDirs) == 0 {
		t.Error("expected ignore dirs to be populated")
	}

	// Check common ignore dirs
	if !pd.IgnoreDirs["vendor"] {
		t.Error("expected vendor to be ignored")
	}
	if !pd.IgnoreDirs[".git"] {
		t.Error("expected .git to be ignored")
	}
}

func TestDiscoverPackage(t *testing.T) {
	pd := NewPackageDiscovery()

	// Test discovering the current package
	pkgInfo, err := pd.DiscoverPackage(".")
	if err != nil {
		t.Fatalf("failed to discover package: %v", err)
	}

	if pkgInfo == nil {
		t.Fatal("expected package info, got nil")
	}

	if pkgInfo.Name != "parser" {
		t.Errorf("got package name %s, want parser", pkgInfo.Name)
	}

	if len(pkgInfo.GoFiles) == 0 {
		t.Error("expected Go files, got none")
	}
}

func TestDiscoverPackage_NonExistent(t *testing.T) {
	pd := NewPackageDiscovery()

	_, err := pd.DiscoverPackage("/nonexistent/path")
	if err == nil {
		t.Error("expected error for non-existent path")
	}
}

func TestDiscoverPackage_EmptyPath(t *testing.T) {
	pd := NewPackageDiscovery()

	_, err := pd.DiscoverPackage("")
	if err == nil {
		t.Error("expected error for empty path")
	}
}

func TestIsGoPackage(t *testing.T) {
	pd := NewPackageDiscovery()

	// Current directory should be a Go package
	if !pd.IsGoPackage(".") {
		t.Error("expected current directory to be Go package")
	}

	// Create temp directory without Go files
	tmpDir, err := ioutil.TempDir("", "test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	if pd.IsGoPackage(tmpDir) {
		t.Error("expected empty directory to not be Go package")
	}
}

func TestGetPackageFiles(t *testing.T) {
	pd := NewPackageDiscovery()

	files, err := pd.GetPackageFiles(".")
	if err != nil {
		t.Fatalf("failed to get package files: %v", err)
	}

	if len(files) == 0 {
		t.Error("expected Go files, got none")
	}

	// All files should end with .go
	for _, file := range files {
		if !endsWith(file, ".go") {
			t.Errorf("expected .go file, got %s", file)
		}
	}
}

func TestFindGoFiles(t *testing.T) {
	pd := NewPackageDiscovery()

	// Create temp directory structure
	tmpDir, err := ioutil.TempDir("", "test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create Go files
	file1 := filepath.Join(tmpDir, "file1.go")
	file2 := filepath.Join(tmpDir, "file2.go")
	testFile := filepath.Join(tmpDir, "file_test.go")

	if err := ioutil.WriteFile(file1, []byte("package test"), 0644); err != nil {
		t.Fatalf("failed to write file: %v", err)
	}
	if err := ioutil.WriteFile(file2, []byte("package test"), 0644); err != nil {
		t.Fatalf("failed to write file: %v", err)
	}
	if err := ioutil.WriteFile(testFile, []byte("package test"), 0644); err != nil {
		t.Fatalf("failed to write file: %v", err)
	}

	files, err := pd.FindGoFiles(tmpDir)
	if err != nil {
		t.Fatalf("failed to find Go files: %v", err)
	}

	// Should find 2 non-test files
	if len(files) != 2 {
		t.Errorf("got %d files, want 2", len(files))
	}
}

func TestPackageInfo_String(t *testing.T) {
	pi := &PackageInfo{
		Name:       "test",
		ImportPath: "github.com/test/pkg",
		GoFiles:    []string{"file1.go", "file2.go"},
	}

	str := pi.String()
	if str == "" {
		t.Error("expected non-empty string")
	}

	if !containsSubstring(str, "test") {
		t.Error("expected string to contain package name")
	}
}

func TestPackageInfo_Validate(t *testing.T) {
	tests := []struct {
		name        string
		pi          *PackageInfo
		expectError bool
	}{
		{
			name: "valid",
			pi: &PackageInfo{
				Name: "test",
				Dir:  "/path/to/pkg",
			},
			expectError: false,
		},
		{
			name: "empty name",
			pi: &PackageInfo{
				Name: "",
				Dir:  "/path/to/pkg",
			},
			expectError: true,
		},
		{
			name: "empty dir",
			pi: &PackageInfo{
				Name: "test",
				Dir:  "",
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.pi.Validate()

			if (err != nil) != tt.expectError {
				t.Errorf("got error %v, want error %v", err, tt.expectError)
			}
		})
	}
}

func TestNewRecursiveScanner(t *testing.T) {
	rs := NewRecursiveScanner()

	if rs == nil {
		t.Fatal("expected recursive scanner, got nil")
	}

	if rs.MaxDepth != 0 {
		t.Error("expected MaxDepth to be 0 (unlimited)")
	}

	if rs.FollowSymlinks {
		t.Error("expected FollowSymlinks to be false")
	}

	if len(rs.ExcludePatterns) == 0 {
		t.Error("expected default exclude patterns")
	}
}

func TestRecursiveScanner_Scan(t *testing.T) {
	rs := NewRecursiveScanner()

	// Create temp directory structure
	tmpDir, err := ioutil.TempDir("", "test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create files
	file1 := filepath.Join(tmpDir, "file1.go")
	if err := ioutil.WriteFile(file1, []byte("package test"), 0644); err != nil {
		t.Fatalf("failed to write file: %v", err)
	}

	// Create subdirectory
	subDir := filepath.Join(tmpDir, "subdir")
	if err := os.Mkdir(subDir, 0755); err != nil {
		t.Fatalf("failed to create subdir: %v", err)
	}

	file2 := filepath.Join(subDir, "file2.go")
	if err := ioutil.WriteFile(file2, []byte("package test"), 0644); err != nil {
		t.Fatalf("failed to write file: %v", err)
	}

	// Scan
	count := 0
	err = rs.Scan(tmpDir, func(result *ScanResult) error {
		count++
		return nil
	})

	if err != nil {
		t.Fatalf("scan failed: %v", err)
	}

	// Should find: tmpDir, file1, subdir, file2 = 4 items
	if count < 4 {
		t.Errorf("got %d results, expected at least 4", count)
	}
}

func TestRecursiveScanner_MaxDepth(t *testing.T) {
	rs := NewRecursiveScanner()
	rs.MaxDepth = 1

	// Create temp directory structure
	tmpDir, err := ioutil.TempDir("", "test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create nested directories
	subDir1 := filepath.Join(tmpDir, "level1")
	if err := os.Mkdir(subDir1, 0755); err != nil {
		t.Fatalf("failed to create subdir: %v", err)
	}

	subDir2 := filepath.Join(subDir1, "level2")
	if err := os.Mkdir(subDir2, 0755); err != nil {
		t.Fatalf("failed to create subdir: %v", err)
	}

	// Scan
	depths := make(map[int]bool)
	err = rs.Scan(tmpDir, func(result *ScanResult) error {
		depths[result.Depth] = true
		return nil
	})

	if err != nil {
		t.Fatalf("scan failed: %v", err)
	}

	// Should not scan beyond depth 1
	if depths[2] {
		t.Error("expected max depth 1, but found depth 2")
	}
}

func TestRecursiveScanner_AddExcludePattern(t *testing.T) {
	rs := NewRecursiveScanner()

	initialCount := len(rs.ExcludePatterns)
	rs.AddExcludePattern("*.txt")

	if len(rs.ExcludePatterns) != initialCount+1 {
		t.Error("expected exclude pattern to be added")
	}
}

func TestRecursiveScanner_AddIncludePattern(t *testing.T) {
	rs := NewRecursiveScanner()

	initialCount := len(rs.IncludePatterns)
	rs.AddIncludePattern("*.go")

	if len(rs.IncludePatterns) != initialCount+1 {
		t.Error("expected include pattern to be added")
	}
}

func TestRecursiveScanner_IsExcluded(t *testing.T) {
	rs := NewRecursiveScanner()

	tests := []struct {
		name     string
		path     string
		expected bool
	}{
		{
			name:     "vendor directory",
			path:     "/path/to/vendor/file.go",
			expected: true,
		},
		{
			name:     ".git directory",
			path:     "/path/to/.git/config",
			expected: true,
		},
		{
			name:     "normal file",
			path:     "/path/to/file.go",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := rs.isExcluded(tt.path)
			if result != tt.expected {
				t.Errorf("got %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestRecursiveScanner_IsIncluded(t *testing.T) {
	rs := NewRecursiveScanner()

	// With no include patterns, everything is included
	if !rs.isIncluded("/any/path") {
		t.Error("expected all paths to be included when no patterns set")
	}

	// Add include pattern
	rs.AddIncludePattern("*.go")

	// Now only .go files should be included
	if !rs.isIncluded("file.go") {
		t.Error("expected .go file to be included")
	}
}

// Helper function
func endsWith(s, suffix string) bool {
	return len(s) >= len(suffix) && s[len(s)-len(suffix):] == suffix
}

// TestDiscoverPackages tests discovering all packages in a directory tree
func TestDiscoverPackages(t *testing.T) {
	pd := NewPackageDiscovery()

	// Create temp directory structure with multiple packages
	tmpDir, err := ioutil.TempDir("", "test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create package 1
	pkg1Dir := filepath.Join(tmpDir, "pkg1")
	if err := os.Mkdir(pkg1Dir, 0755); err != nil {
		t.Fatalf("failed to create pkg1: %v", err)
	}
	if err := ioutil.WriteFile(filepath.Join(pkg1Dir, "main.go"), []byte("package pkg1"), 0644); err != nil {
		t.Fatalf("failed to write main.go: %v", err)
	}

	// Create package 2 in subdirectory
	pkg2Dir := filepath.Join(tmpDir, "subdir", "pkg2")
	if err := os.MkdirAll(pkg2Dir, 0755); err != nil {
		t.Fatalf("failed to create pkg2: %v", err)
	}
	if err := ioutil.WriteFile(filepath.Join(pkg2Dir, "lib.go"), []byte("package pkg2"), 0644); err != nil {
		t.Fatalf("failed to write lib.go: %v", err)
	}

	// Create vendor directory (should be ignored)
	vendorDir := filepath.Join(tmpDir, "vendor", "ignored")
	if err := os.MkdirAll(vendorDir, 0755); err != nil {
		t.Fatalf("failed to create vendor: %v", err)
	}
	if err := ioutil.WriteFile(filepath.Join(vendorDir, "vendor.go"), []byte("package vendor"), 0644); err != nil {
		t.Fatalf("failed to write vendor.go: %v", err)
	}

	// Discover all packages
	packages, err := pd.DiscoverPackages(tmpDir)
	if err != nil {
		t.Fatalf("DiscoverPackages failed: %v", err)
	}

	if len(packages) < 2 {
		t.Errorf("expected at least 2 packages, got %d", len(packages))
	}

	// Verify vendor directory was not included
	for _, pkg := range packages {
		if pkg.Name == "vendor" || pkg.Name == "ignored" {
			t.Error("vendor directory should have been ignored")
		}
	}
}

// TestDiscoverPackages_EmptyPath tests error handling for empty path
func TestDiscoverPackages_EmptyPath(t *testing.T) {
	pd := NewPackageDiscovery()

	_, err := pd.DiscoverPackages("")
	if err == nil {
		t.Error("expected error for empty path")
	}
}

// TestScanDirectory tests recursive directory scanning with callback
func TestScanDirectory(t *testing.T) {
	pd := NewPackageDiscovery()

	// Create temp directory structure
	tmpDir, err := ioutil.TempDir("", "test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create packages in nested structure
	pkg1Dir := filepath.Join(tmpDir, "pkg1")
	if err := os.Mkdir(pkg1Dir, 0755); err != nil {
		t.Fatalf("failed to create pkg1: %v", err)
	}
	if err := ioutil.WriteFile(filepath.Join(pkg1Dir, "file1.go"), []byte("package pkg1"), 0644); err != nil {
		t.Fatalf("failed to write file1.go: %v", err)
	}

	pkg2Dir := filepath.Join(tmpDir, "nested", "pkg2")
	if err := os.MkdirAll(pkg2Dir, 0755); err != nil {
		t.Fatalf("failed to create pkg2: %v", err)
	}
	if err := ioutil.WriteFile(filepath.Join(pkg2Dir, "file2.go"), []byte("package pkg2"), 0644); err != nil {
		t.Fatalf("failed to write file2.go: %v", err)
	}

	// Scan with callback
	discoveredPackages := make([]*PackageInfo, 0)
	err = pd.ScanDirectory(tmpDir, func(pkgInfo *PackageInfo) error {
		discoveredPackages = append(discoveredPackages, pkgInfo)
		return nil
	})

	if err != nil {
		t.Fatalf("ScanDirectory failed: %v", err)
	}

	if len(discoveredPackages) < 2 {
		t.Errorf("expected at least 2 packages, got %d", len(discoveredPackages))
	}

	// Verify callback was called for each package
	hasPackage := func(name string) bool {
		for _, pkg := range discoveredPackages {
			if pkg.Name == name {
				return true
			}
		}
		return false
	}

	if !hasPackage("pkg1") {
		t.Error("expected to find pkg1")
	}
	if !hasPackage("pkg2") {
		t.Error("expected to find pkg2")
	}
}

// TestScanDirectory_IgnoreDirs tests that configured ignore directories are skipped
func TestScanDirectory_IgnoreDirs(t *testing.T) {
	pd := NewPackageDiscovery()

	// Create temp directory structure
	tmpDir, err := ioutil.TempDir("", "test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create .git directory (should be ignored)
	gitDir := filepath.Join(tmpDir, ".git", "objects")
	if err := os.MkdirAll(gitDir, 0755); err != nil {
		t.Fatalf("failed to create .git: %v", err)
	}
	if err := ioutil.WriteFile(filepath.Join(gitDir, "file.go"), []byte("package git"), 0644); err != nil {
		t.Fatalf("failed to write file.go: %v", err)
	}

	// Create regular package
	pkgDir := filepath.Join(tmpDir, "regular")
	if err := os.Mkdir(pkgDir, 0755); err != nil {
		t.Fatalf("failed to create regular: %v", err)
	}
	if err := ioutil.WriteFile(filepath.Join(pkgDir, "main.go"), []byte("package regular"), 0644); err != nil {
		t.Fatalf("failed to write main.go: %v", err)
	}

	// Scan
	discoveredPackages := make([]*PackageInfo, 0)
	err = pd.ScanDirectory(tmpDir, func(pkgInfo *PackageInfo) error {
		discoveredPackages = append(discoveredPackages, pkgInfo)
		return nil
	})

	if err != nil {
		t.Fatalf("ScanDirectory failed: %v", err)
	}

	// Verify .git was not scanned
	for _, pkg := range discoveredPackages {
		if pkg.Name == "git" || pkg.Name == "objects" {
			t.Error(".git directory should have been ignored")
		}
	}

	// Verify regular package was found
	found := false
	for _, pkg := range discoveredPackages {
		if pkg.Name == "regular" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected to find regular package")
	}
}

// TestGetPackageName tests extracting package name from directory
func TestGetPackageName(t *testing.T) {
	pd := NewPackageDiscovery()

	// Test getting package name for current directory
	pkgName, err := pd.GetPackageName(".")
	if err != nil {
		t.Fatalf("GetPackageName failed: %v", err)
	}

	if pkgName != "parser" {
		t.Errorf("got package name %s, want parser", pkgName)
	}
}

// TestGetPackageName_NonExistent tests error handling for non-existent directory
func TestGetPackageName_NonExistent(t *testing.T) {
	pd := NewPackageDiscovery()

	_, err := pd.GetPackageName("/nonexistent/path")
	if err == nil {
		t.Error("expected error for non-existent path")
	}
}

// TestGetPackageName_WithTempPackage tests extracting package name from temp package
func TestGetPackageName_WithTempPackage(t *testing.T) {
	pd := NewPackageDiscovery()

	// Create temp directory with Go file
	tmpDir, err := ioutil.TempDir("", "test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create Go file
	goFile := filepath.Join(tmpDir, "test.go")
	if err := ioutil.WriteFile(goFile, []byte("package testpkg\n\nfunc Test() {}\n"), 0644); err != nil {
		t.Fatalf("failed to write Go file: %v", err)
	}

	// Get package name
	pkgName, err := pd.GetPackageName(tmpDir)
	if err != nil {
		t.Fatalf("GetPackageName failed: %v", err)
	}

	if pkgName != "testpkg" {
		t.Errorf("got package name %s, want testpkg", pkgName)
	}
}
