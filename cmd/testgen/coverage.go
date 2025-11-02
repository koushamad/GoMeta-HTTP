package main

import (
	"fmt"
	"os"
	"path/filepath"
)

// checkTestCoverage identifies modules that are missing integration tests
func checkTestCoverage(modules []Module) ([]Module, error) {
	var missingTests []Module

	for _, module := range modules {
		// Skip test-only changes
		if hasOnlyTestFiles(module.Files) {
			continue
		}

		// Check if module has integration tests
		if !module.HasIntegrationTests {
			// Double-check by scanning the directory for integration test files
			hasIntegTests, err := scanForIntegrationTests(module.Path)
			if err != nil {
				return nil, fmt.Errorf("failed to scan %s: %w", module.Path, err)
			}

			if !hasIntegTests {
				missingTests = append(missingTests, module)
			}
		}
	}

	return missingTests, nil
}

// hasOnlyTestFiles checks if all files in the module are test files
func hasOnlyTestFiles(files []File) bool {
	nonTestCount := 0
	for _, file := range files {
		if file.IsGoFile && !file.IsTestFile {
			nonTestCount++
		}
	}
	return nonTestCount == 0
}

// scanForIntegrationTests scans a directory for integration test files
func scanForIntegrationTests(modulePath string) (bool, error) {
	// Check if directory exists
	if _, err := os.Stat(modulePath); os.IsNotExist(err) {
		return false, nil
	}

	// Look for integration test files
	pattern := filepath.Join(modulePath, "*integration_test.go")
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return false, fmt.Errorf("glob failed: %w", err)
	}

	return len(matches) > 0, nil
}

// getModuleFunctions scans a module to find exported functions/methods
// that should be tested
func getModuleFunctions(modulePath string) ([]string, error) {
	pattern := filepath.Join(modulePath, "*.go")
	files, err := filepath.Glob(pattern)
	if err != nil {
		return nil, fmt.Errorf("glob failed: %w", err)
	}

	var functions []string

	for _, file := range files {
		// Skip test files
		if filepath.Base(file) == filepath.Base(file)+"_test.go" {
			continue
		}

		// Parse file to find exported functions
		// For now, we'll use a simple heuristic
		// In a full implementation, we'd use go/parser to properly parse the AST
		functions = append(functions, extractFunctions(file)...)
	}

	return functions, nil
}

// extractFunctions is a placeholder for proper AST parsing
// In production, this should use go/parser to extract exported functions
func extractFunctions(filePath string) []string {
	// For now, return a placeholder
	// Real implementation would parse the Go file and extract exported function names
	return []string{}
}
