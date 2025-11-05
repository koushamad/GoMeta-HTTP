package compiler

import (
	"fmt"
	"strings"
)

// CircularImportError indicates circular package dependencies
type CircularImportError struct {
	Cycle []string // Package import paths forming the cycle
}

// Error returns a human-readable error message with cycle visualization
func (e *CircularImportError) Error() string {
	if len(e.Cycle) == 0 {
		return "circular import detected"
	}

	// Format: A → B → C → A
	cycleStr := strings.Join(e.Cycle, " → ")

	// Build detailed explanation
	var explanation strings.Builder
	explanation.WriteString(fmt.Sprintf("Circular import detected\nCycle: %s\n\n", cycleStr))

	// Add "This means:" section explaining each dependency
	if len(e.Cycle) > 1 {
		explanation.WriteString("This means:\n")
		for i := 0; i < len(e.Cycle)-1; i++ {
			from := e.Cycle[i]
			to := e.Cycle[i+1]

			// Special handling for the cycle-closing edge
			if i == len(e.Cycle)-2 && to == e.Cycle[0] {
				explanation.WriteString(fmt.Sprintf("  - '%s' imports '%s' (creates cycle)\n", from, to))
			} else {
				explanation.WriteString(fmt.Sprintf("  - '%s' imports '%s'\n", from, to))
			}
		}
		explanation.WriteString("\n")
	}

	// Add fix suggestion
	explanation.WriteString("To fix: Remove one of these imports to break the cycle")

	return explanation.String()
}

// MissingPackageError indicates a required package is not found
type MissingPackageError struct {
	ImportPath string // Missing package import path
	Importer   string // Package that tried to import it
}

// Error returns a helpful error message with troubleshooting steps
func (e *MissingPackageError) Error() string {
	return fmt.Sprintf("package '%s' not found\nImported by: %s\n\n"+
		"Possible causes:\n"+
		"  1. Package not created yet\n"+
		"  2. Import path typo\n"+
		"  3. Package outside project root\n\n"+
		"To fix: Verify the import path is correct",
		e.ImportPath, e.Importer)
}

// ParseError indicates go.mod or Go file parse failure
type ParseError struct {
	File    string // File path that failed to parse
	Line    int    // Line number (0 if unknown)
	Message string // Error message
}

// Error returns formatted parse error
func (e *ParseError) Error() string {
	if e.Line > 0 {
		return fmt.Sprintf("%s:%d: %s", e.File, e.Line, e.Message)
	}
	return fmt.Sprintf("%s: %s", e.File, e.Message)
}

// ValidationError indicates invalid go.mod or configuration
type ValidationError struct {
	Field   string // Field that failed validation
	Message string // Validation error message
}

// Error returns formatted validation error
func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error: %s: %s", e.Field, e.Message)
}
