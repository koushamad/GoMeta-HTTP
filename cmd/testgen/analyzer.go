package main

import (
	"bufio"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
)

// File represents a changed file in the PR
type File struct {
	Path       string
	IsGoFile   bool
	IsTestFile bool
	Package    string
}

// analyzeChangedFiles gets the list of changed files from git diff
func analyzeChangedFiles(baseBranch string) ([]File, error) {
	// Get changed files using git diff
	cmd := exec.Command("git", "diff", "--name-only", baseBranch+"...HEAD")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git diff failed: %w", err)
	}

	var files []File
	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	for scanner.Scan() {
		path := strings.TrimSpace(scanner.Text())
		if path == "" {
			continue
		}

		file := File{
			Path:       path,
			IsGoFile:   strings.HasSuffix(path, ".go"),
			IsTestFile: strings.HasSuffix(path, "_test.go"),
		}

		if file.IsGoFile {
			file.Package = extractPackage(path)
		}

		files = append(files, file)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scanner error: %w", err)
	}

	return files, nil
}

// extractPackage extracts the Go package path from a file path
func extractPackage(path string) string {
	dir := filepath.Dir(path)

	// Handle special cases
	if dir == "." {
		return "main"
	}

	// Extract package name from directory path
	// e.g., "modules/parser/parser.go" -> "modules/parser"
	return dir
}

// Module represents an affected Go module
type Module struct {
	Path                string
	Name                string
	Files               []File
	HasTests            bool
	HasIntegrationTests bool
	TestFiles           []string
}

// identifyAffectedModules groups changed files by module
func identifyAffectedModules(files []File) ([]Module, error) {
	moduleMap := make(map[string]*Module)

	for _, file := range files {
		if !file.IsGoFile {
			continue
		}

		// Get module path (package directory)
		modulePath := file.Package

		module, exists := moduleMap[modulePath]
		if !exists {
			module = &Module{
				Path:      modulePath,
				Name:      filepath.Base(modulePath),
				Files:     []File{},
				TestFiles: []string{},
			}
			moduleMap[modulePath] = module
		}

		module.Files = append(module.Files, file)

		if file.IsTestFile {
			module.HasTests = true
			module.TestFiles = append(module.TestFiles, file.Path)

			// Check if it's an integration test (contains "Integration" in name)
			if strings.Contains(file.Path, "_integration_test.go") ||
				strings.Contains(file.Path, "integration_test.go") {
				module.HasIntegrationTests = true
			}
		}
	}

	var modules []Module
	for _, module := range moduleMap {
		modules = append(modules, *module)
	}

	return modules, nil
}
