package compiler

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// DependencyResolver analyzes Go package dependencies
type DependencyResolver struct {
	projectRoot string
	goMod       *GoModInfo
	packages    map[string]*PackageInfo
	graph       *PackageDependencyGraph
	buildOrder  []string
	analyzed    bool
}

// NewDependencyResolver creates a new dependency resolver
func NewDependencyResolver(projectRoot string) *DependencyResolver {
	if projectRoot == "" {
		projectRoot = "."
	}

	return &DependencyResolver{
		projectRoot: projectRoot,
		packages:    make(map[string]*PackageInfo),
		graph:       NewPackageDependencyGraph(),
		analyzed:    false,
	}
}

// Analyze performs complete dependency analysis
func (r *DependencyResolver) Analyze() error {
	if r.analyzed {
		return nil // Already analyzed
	}

	// Phase 1: Parse go.mod
	if err := r.parseGoMod(); err != nil {
		return fmt.Errorf("failed to parse go.mod: %w", err)
	}

	// Phase 2: Scan packages
	if err := r.scanPackages(); err != nil {
		return fmt.Errorf("failed to scan packages: %w", err)
	}

	// Phase 3: Analyze imports
	if err := r.analyzeImports(); err != nil {
		return fmt.Errorf("failed to analyze imports: %w", err)
	}

	// Phase 4: Compute build order
	if err := r.computeBuildOrder(); err != nil {
		return fmt.Errorf("failed to compute build order: %w", err)
	}

	r.analyzed = true
	return nil
}

// parseGoMod parses the go.mod file
func (r *DependencyResolver) parseGoMod() error {
	goModPath := filepath.Join(r.projectRoot, "go.mod")

	// Check if go.mod exists
	if _, err := os.Stat(goModPath); os.IsNotExist(err) {
		return fmt.Errorf("go.mod not found in %s", r.projectRoot)
	}

	parser := NewGoModParser(goModPath)
	goMod, err := parser.Parse()
	if err != nil {
		return err
	}

	if err := parser.Validate(); err != nil {
		return err
	}

	r.goMod = goMod
	return nil
}

// scanPackages discovers all Go packages in the project
func (r *DependencyResolver) scanPackages() error {
	return filepath.Walk(r.projectRoot, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip hidden directories, vendor, testdata
		if info.IsDir() {
			name := info.Name()
			if strings.HasPrefix(name, ".") || name == "vendor" || name == "testdata" {
				return filepath.SkipDir
			}
		}

		// Look for Go files
		if !info.IsDir() && strings.HasSuffix(info.Name(), ".go") && !strings.HasSuffix(info.Name(), "_test.go") {
			// Get package directory
			pkgDir := filepath.Dir(path)

			// Check if we've already scanned this package
			if _, ok := r.packages[pkgDir]; ok {
				return nil
			}

			// Scan package
			pkg, err := r.scanPackage(pkgDir)
			if err != nil {
				// Log warning but continue
				return nil
			}

			// Add to packages map
			r.packages[pkg.ImportPath] = pkg

			// Add to graph
			r.graph.AddNode(pkg)
		}

		return nil
	})
}

// scanPackage scans a single package directory
func (r *DependencyResolver) scanPackage(dir string) (*PackageInfo, error) {
	// Find all Go files in directory
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	files := []string{}
	testFiles := []string{}
	packageName := ""

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()
		if !strings.HasSuffix(name, ".go") {
			continue
		}

		fullPath := filepath.Join(dir, name)

		// Separate test files
		if strings.HasSuffix(name, "_test.go") {
			testFiles = append(testFiles, fullPath)
			continue
		}

		files = append(files, fullPath)

		// Get package name from first file
		if packageName == "" {
			pkgName, err := r.extractPackageName(fullPath)
			if err == nil {
				packageName = pkgName
			}
		}
	}

	// Compute import path
	relPath, err := filepath.Rel(r.projectRoot, dir)
	if err != nil {
		relPath = dir
	}

	importPath := r.goMod.Module
	if relPath != "." {
		importPath = filepath.Join(r.goMod.Module, relPath)
	}

	// Use forward slashes for import paths
	importPath = filepath.ToSlash(importPath)

	pkg := &PackageInfo{
		ImportPath: importPath,
		Dir:        dir,
		Name:       packageName,
		Imports:    []string{},
		Internal:   true,
		Main:       packageName == "main",
		Files:      files,
		TestFiles:  testFiles,
	}

	return pkg, nil
}

// extractPackageName extracts package name from a Go file
func (r *DependencyResolver) extractPackageName(filePath string) (string, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return "", err
	}

	lines := strings.Split(string(content), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "package ") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				return parts[1], nil
			}
		}
	}

	return "", fmt.Errorf("package declaration not found")
}

// analyzeImports analyzes imports for all packages
func (r *DependencyResolver) analyzeImports() error {
	analyzer := NewImportAnalyzer(r.goMod.Module)

	for importPath, pkg := range r.packages {
		// Analyze each file in package
		allImports := make(map[string]bool)

		for _, file := range pkg.Files {
			imports, err := analyzer.AnalyzeFile(file)
			if err != nil {
				// Log warning but continue
				continue
			}

			// Collect internal imports
			for _, imp := range imports {
				if imp.Type == ImportInternal {
					allImports[imp.Path] = true
				}
			}
		}

		// Update package imports
		pkg.Imports = make([]string, 0, len(allImports))
		for imp := range allImports {
			pkg.Imports = append(pkg.Imports, imp)
		}

		// Add edges to graph (only for packages we know about)
		for _, imp := range pkg.Imports {
			if _, ok := r.packages[imp]; ok {
				if err := r.graph.AddEdge(importPath, imp); err != nil {
					// Ignore errors for self-loops, etc.
					continue
				}
			}
		}
	}

	return nil
}

// computeBuildOrder computes the topological build order
func (r *DependencyResolver) computeBuildOrder() error {
	order, err := r.graph.TopologicalSort()
	if err != nil {
		return err
	}

	r.buildOrder = order

	// Update node metadata
	for i, importPath := range order {
		if node, ok := r.graph.nodes[importPath]; ok {
			node.BuildOrder = i
		}
	}

	return nil
}

// BuildOrder returns the computed build order
func (r *DependencyResolver) BuildOrder() ([]string, error) {
	if !r.analyzed {
		return nil, fmt.Errorf("analysis not performed yet")
	}

	return r.buildOrder, nil
}

// GetPackage retrieves a package by import path
func (r *DependencyResolver) GetPackage(importPath string) (*PackageInfo, bool) {
	pkg, ok := r.packages[importPath]
	return pkg, ok
}

// GetGraph returns the dependency graph
func (r *DependencyResolver) GetGraph() *PackageDependencyGraph {
	return r.graph
}

// DetectCycles detects circular dependencies
func (r *DependencyResolver) DetectCycles() ([][]string, error) {
	return r.graph.FindCycles()
}

// GenerateReport generates a dependency analysis report
func (r *DependencyResolver) GenerateReport() *DependencyReport {
	if !r.analyzed {
		return &DependencyReport{}
	}

	cycles, _ := r.DetectCycles()
	levels := r.graph.ComputeLevels()

	maxDepth := len(levels) - 1
	if maxDepth < 0 {
		maxDepth = 0
	}

	internalCount := 0
	for _, pkg := range r.packages {
		if pkg.Internal {
			internalCount++
		}
	}

	return &DependencyReport{
		TotalPackages:    len(r.packages),
		InternalPackages: internalCount,
		ExternalDeps:     len(r.goMod.Requires),
		MaxDepth:         maxDepth,
		Cycles:           cycles,
		BuildOrder:       r.buildOrder,
	}
}
