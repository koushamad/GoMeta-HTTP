// Package docgen provides automatic documentation generation for GoMeta plugins.
// It parses plugin source code, extracts metadata and interfaces, and generates
// comprehensive documentation in multiple formats (Markdown, HTML, JSON Schema).
//
// The package uses Go's AST (Abstract Syntax Tree) to analyze plugin implementations,
// extract documentation comments, and generate structured documentation that includes:
//   - API reference with method signatures
//   - Configuration schema with validation rules
//   - Usage examples and code snippets
//   - Dependency and capability information
//   - Installation and setup instructions
//
// Usage:
//
//	// Create a documentation generator
//	gen := docgen.New()
//
//	// Parse plugin source code
//	doc, err := gen.ParsePlugin("path/to/plugin.go")
//	if err != nil {
//	    log.Fatal(err)
//	}
//
//	// Generate markdown documentation
//	markdown, err := gen.GenerateMarkdown(doc)
//	if err != nil {
//	    log.Fatal(err)
//	}
//
//	// Save to file
//	if err := os.WriteFile("README.md", []byte(markdown), 0644); err != nil {
//	    log.Fatal(err)
//	}
//
// The package also provides a CLI tool for batch documentation generation:
//
//	docgen -input plugins/ -format markdown -output docs/
//
// Features:
//   - AST-based parsing for accurate extraction
//   - Support for custom annotations in comments
//   - Multiple output formats (Markdown, HTML, JSON Schema)
//   - Customizable templates
//   - Batch processing for multiple plugins
//   - Watch mode for automatic regeneration
//   - Configuration schema extraction with validation rules
package docgen
