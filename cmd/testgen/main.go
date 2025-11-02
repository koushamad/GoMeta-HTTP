package main

import (
	"flag"
	"fmt"
	"log"
	"os"
)

const version = "1.0.0"

func main() {
	// Command line flags
	prNumber := flag.Int("pr", 0, "Pull request number")
	baseBranch := flag.String("base", "main", "Base branch to compare against")
	generateTests := flag.Bool("generate", false, "Generate missing integration tests")
	dryRun := flag.Bool("dry-run", false, "Dry run - show what would be generated without writing files")
	showVersion := flag.Bool("version", false, "Show version information")
	flag.Parse()

	if *showVersion {
		fmt.Printf("testgen version %s\n", version)
		os.Exit(0)
	}

	log.Printf("Starting testgen v%s", version)
	log.Printf("PR: %d, Base: %s, Generate: %v, DryRun: %v", *prNumber, *baseBranch, *generateTests, *dryRun)

	// Main workflow
	if err := run(*prNumber, *baseBranch, *generateTests, *dryRun); err != nil {
		log.Fatalf("Error: %v", err)
	}

	log.Println("testgen completed successfully")
}

func run(prNumber int, baseBranch string, generateTests bool, dryRun bool) error {
	log.Println("Step 1: Analyzing file changes...")
	changedFiles, err := analyzeChangedFiles(baseBranch)
	if err != nil {
		return fmt.Errorf("failed to analyze changed files: %w", err)
	}
	log.Printf("Found %d changed files", len(changedFiles))

	log.Println("Step 2: Identifying affected modules...")
	affectedModules, err := identifyAffectedModules(changedFiles)
	if err != nil {
		return fmt.Errorf("failed to identify affected modules: %w", err)
	}
	log.Printf("Identified %d affected modules", len(affectedModules))

	log.Println("Step 3: Checking existing test coverage...")
	missingTests, err := checkTestCoverage(affectedModules)
	if err != nil {
		return fmt.Errorf("failed to check test coverage: %w", err)
	}
	log.Printf("Found %d modules missing integration tests", len(missingTests))

	if len(missingTests) == 0 {
		log.Println("✅ All affected modules have integration tests!")
		return nil
	}

	if !generateTests {
		log.Println("⚠️  Missing integration tests found. Use --generate to create them.")
		for _, module := range missingTests {
			log.Printf("  - %s", module.Path)
		}
		return fmt.Errorf("missing integration tests")
	}

	log.Println("Step 4: Generating missing integration tests...")
	generatedTests, err := generateIntegrationTests(missingTests, dryRun)
	if err != nil {
		return fmt.Errorf("failed to generate tests: %w", err)
	}

	if dryRun {
		log.Println("Dry run mode - would generate:")
		for _, test := range generatedTests {
			log.Printf("  - %s", test.Path)
		}
	} else {
		log.Printf("✅ Generated %d integration test files", len(generatedTests))
		for _, test := range generatedTests {
			log.Printf("  - %s", test.Path)
		}
	}

	return nil
}
