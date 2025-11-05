package compiler

import (
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"runtime"
	"strings"
)

// ImportAnalyzer analyzes Go imports
type ImportAnalyzer struct {
	modulePath string          // Current module path
	goroot     string          // GOROOT for stdlib detection
	stdlibMap  map[string]bool // Cached stdlib packages
}

// NewImportAnalyzer creates a new import analyzer
func NewImportAnalyzer(modulePath string) *ImportAnalyzer {
	analyzer := &ImportAnalyzer{
		modulePath: modulePath,
		goroot:     runtime.GOROOT(),
		stdlibMap:  make(map[string]bool),
	}

	// Pre-populate common stdlib packages for fast lookup
	analyzer.initStdlibMap()

	return analyzer
}

// initStdlibMap initializes the standard library package map
func (a *ImportAnalyzer) initStdlibMap() {
	// Common stdlib packages
	stdlibs := []string{
		"fmt", "os", "io", "net", "http", "time", "strings", "bytes",
		"encoding", "json", "xml", "sync", "context", "errors", "flag",
		"log", "math", "sort", "regexp", "path", "filepath", "bufio",
		"crypto", "database", "html", "image", "mime", "reflect",
		"runtime", "strconv", "testing", "text", "unicode", "C",
	}

	for _, pkg := range stdlibs {
		a.stdlibMap[pkg] = true
	}

	// Add common stdlib subpackages
	subpackages := []string{
		"net/http", "net/url", "encoding/json", "encoding/xml",
		"path/filepath", "crypto/sha256", "crypto/md5", "text/template",
	}

	for _, pkg := range subpackages {
		a.stdlibMap[pkg] = true
	}
}

// AnalyzeFile extracts import statements from a Go source file
func (a *ImportAnalyzer) AnalyzeFile(filePath string) ([]*ImportInfo, error) {
	// Read file
	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	// Parse file
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filePath, content, parser.ImportsOnly)
	if err != nil {
		return nil, &ParseError{
			File:    filePath,
			Message: err.Error(),
		}
	}

	// Extract imports
	imports := make([]*ImportInfo, 0, len(file.Imports))

	for _, imp := range file.Imports {
		// Get import path (remove quotes)
		importPath := strings.Trim(imp.Path.Value, `"`)

		// Get import name/alias
		importName := ""
		if imp.Name != nil {
			importName = imp.Name.Name
		}

		// Get position
		position := fset.Position(imp.Pos()).Line

		// Classify import
		importType := a.ClassifyImport(importPath)

		imports = append(imports, &ImportInfo{
			Path:     importPath,
			Name:     importName,
			Type:     importType,
			Position: position,
		})
	}

	return imports, nil
}

// ClassifyImport classifies an import path as stdlib, external, or internal
func (a *ImportAnalyzer) ClassifyImport(importPath string) ImportType {
	if importPath == "" {
		return ImportUnknown
	}

	// Check for relative imports (not supported in modules)
	if strings.HasPrefix(importPath, ".") {
		return ImportUnknown
	}

	// Check if stdlib
	if a.IsStdlib(importPath) {
		return ImportStdlib
	}

	// Check if internal to current module
	if strings.HasPrefix(importPath, a.modulePath) {
		return ImportInternal
	}

	// Must be external
	if strings.Contains(importPath, "/") || strings.Contains(importPath, ".") {
		return ImportExternal
	}

	// Unknown
	return ImportUnknown
}

// IsStdlib checks if an import path is from the standard library
func (a *ImportAnalyzer) IsStdlib(importPath string) bool {
	// Check cache first
	if _, ok := a.stdlibMap[importPath]; ok {
		return true
	}

	// Special cases
	if importPath == "C" {
		return true // cgo
	}

	// Stdlib packages don't have dots in their first path component
	// (before the first slash)
	parts := strings.SplitN(importPath, "/", 2)
	firstPart := parts[0]

	// If first part contains a dot, it's likely external (e.g., github.com)
	if strings.Contains(firstPart, ".") {
		return false
	}

	// Check for internal stdlib paths
	if strings.HasPrefix(importPath, "internal/") {
		return true
	}

	// Common stdlib package prefixes
	stdlibPrefixes := []string{
		"archive/", "bufio", "builtin", "bytes", "compress/", "container/",
		"context", "crypto/", "database/", "debug/", "embed", "encoding/",
		"errors", "expvar", "flag", "fmt", "go/", "hash/", "html/", "image/",
		"index/", "io", "log", "math", "mime", "net/", "os", "path",
		"plugin", "reflect", "regexp", "runtime", "sort", "strconv",
		"strings", "sync", "syscall", "testing", "text/", "time",
		"unicode", "unsafe",
	}

	for _, prefix := range stdlibPrefixes {
		if strings.HasPrefix(importPath, prefix) {
			// Cache for next time
			a.stdlibMap[importPath] = true
			return true
		}
	}

	// If it has no slashes and no dots, might be stdlib
	if !strings.Contains(importPath, "/") && !strings.Contains(importPath, ".") {
		// Cache and return true
		a.stdlibMap[importPath] = true
		return true
	}

	return false
}
