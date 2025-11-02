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
