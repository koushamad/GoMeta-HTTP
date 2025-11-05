package compiler

// Package dependency management types

// PackageInfo represents a Go package discovered in the project
type PackageInfo struct {
	ImportPath string   // Full import path (e.g., "github.com/user/proj/pkg/foo")
	Dir        string   // Directory path on filesystem
	Name       string   // Package name from package declaration
	Imports    []string // Import paths from all Go files in package
	Internal   bool     // True if package is internal to project
	Main       bool     // True if package is a main package
	Files      []string // Go source files (*.go, excluding *_test.go)
	TestFiles  []string // Test files (*_test.go)
}

// GoModInfo represents parsed go.mod file content
type GoModInfo struct {
	Module    string            // Module path
	GoVersion string            // Go version requirement
	Requires  []*Dependency     // Direct dependencies
	Replaces  map[string]string // Module replacements (old → new)
	Excludes  []string          // Excluded module versions
}

// Dependency represents a module dependency
type Dependency struct {
	Path     string // Module path
	Version  string // Required version
	Indirect bool   // True if indirect dependency
}

// ImportInfo represents an import statement in a Go file
type ImportInfo struct {
	Path     string     // Import path
	Name     string     // Import name/alias (empty if not aliased)
	Type     ImportType // Classification of import
	Position int        // Line number in source file
}

// ImportType classifies imports into categories
type ImportType int

const (
	ImportStdlib   ImportType = iota // Standard library import
	ImportExternal                   // External dependency
	ImportInternal                   // Internal project package
	ImportUnknown                    // Cannot classify
)

// String returns human-readable import type
func (t ImportType) String() string {
	switch t {
	case ImportStdlib:
		return "stdlib"
	case ImportExternal:
		return "external"
	case ImportInternal:
		return "internal"
	case ImportUnknown:
		return "unknown"
	default:
		return "invalid"
	}
}

// DependencyReport provides analysis summary
type DependencyReport struct {
	TotalPackages    int        // Total packages discovered
	InternalPackages int        // Internal packages
	ExternalDeps     int        // External dependencies
	MaxDepth         int        // Maximum dependency depth
	Cycles           [][]string // Circular dependencies found
	BuildOrder       []string   // Computed build order
}
