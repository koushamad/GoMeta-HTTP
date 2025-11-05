package compiler

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"
)

// GoModParser parses go.mod files
type GoModParser struct {
	path  string
	goMod *GoModInfo
}

// NewGoModParser creates a new go.mod parser
func NewGoModParser(path string) *GoModParser {
	return &GoModParser{
		path: path,
	}
}

// Parse parses the go.mod file and returns module information
func (p *GoModParser) Parse() (*GoModInfo, error) {
	file, err := os.Open(p.path)
	if err != nil {
		return nil, fmt.Errorf("failed to open go.mod: %w", err)
	}
	defer func() { _ = file.Close() }() // Explicitly ignore close error for read-only file

	goMod := &GoModInfo{
		Requires: []*Dependency{},
		Replaces: make(map[string]string),
		Excludes: []string{},
	}

	scanner := bufio.NewScanner(file)
	lineNum := 0
	inRequireBlock := false
	inReplaceBlock := false

	moduleRegex := regexp.MustCompile(`^module\s+(\S+)`)
	goVersionRegex := regexp.MustCompile(`^go\s+(\S+)`)
	requireRegex := regexp.MustCompile(`^\s*(\S+)\s+(\S+)(?:\s+//\s*(.*))?`)
	replaceRegex := regexp.MustCompile(`^\s*(\S+)\s+=>\s+(\S+)(?:\s+(\S+))?`)
	excludeRegex := regexp.MustCompile(`^exclude\s+(\S+)\s+(\S+)`)

	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}

		// Check for block start
		if strings.HasPrefix(line, "require (") {
			inRequireBlock = true
			continue
		}
		if strings.HasPrefix(line, "replace (") {
			inReplaceBlock = true
			continue
		}

		// Check for block end
		if line == ")" {
			inRequireBlock = false
			inReplaceBlock = false
			continue
		}

		// Parse module directive
		if matches := moduleRegex.FindStringSubmatch(line); matches != nil {
			modulePath := matches[1]
			// Validate that module path doesn't contain spaces (basic validation)
			if strings.Contains(line, " "+modulePath+" ") {
				return nil, fmt.Errorf("invalid module directive at line %d: module path cannot contain spaces", lineNum)
			}
			goMod.Module = modulePath
			continue
		}

		// Parse go version
		if matches := goVersionRegex.FindStringSubmatch(line); matches != nil {
			goMod.GoVersion = matches[1]
			continue
		}

		// Parse require (single line or in block)
		if strings.HasPrefix(line, "require ") || inRequireBlock {
			// Remove "require " prefix if present
			depLine := strings.TrimPrefix(line, "require ")

			if matches := requireRegex.FindStringSubmatch(depLine); matches != nil {
				dep := &Dependency{
					Path:     matches[1],
					Version:  matches[2],
					Indirect: false,
				}

				// Check if indirect
				if len(matches) > 3 && strings.Contains(matches[3], "indirect") {
					dep.Indirect = true
				}

				goMod.Requires = append(goMod.Requires, dep)
			}
			continue
		}

		// Parse replace (single line or in block)
		if strings.HasPrefix(line, "replace ") || inReplaceBlock {
			// Remove "replace " prefix if present
			replaceLine := strings.TrimPrefix(line, "replace ")

			if matches := replaceRegex.FindStringSubmatch(replaceLine); matches != nil {
				old := matches[1]
				new := matches[2]
				if len(matches) > 3 && matches[3] != "" {
					// Has version
					new = new + " " + matches[3]
				}
				goMod.Replaces[old] = new
			}
			continue
		}

		// Parse exclude
		if matches := excludeRegex.FindStringSubmatch(line); matches != nil {
			exclude := matches[1] + " " + matches[2]
			goMod.Excludes = append(goMod.Excludes, exclude)
			continue
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, &ParseError{
			File:    p.path,
			Message: err.Error(),
		}
	}

	// Validate basic requirements
	if goMod.Module == "" {
		return nil, &ParseError{
			File:    p.path,
			Message: "missing module directive",
		}
	}

	p.goMod = goMod
	return goMod, nil
}

// Validate validates the parsed go.mod
func (p *GoModParser) Validate() error {
	if p.goMod == nil {
		return fmt.Errorf("go.mod not parsed yet")
	}

	if p.goMod.Module == "" {
		return &ValidationError{
			Field:   "module",
			Message: "module path is required",
		}
	}

	if p.goMod.GoVersion == "" {
		return &ValidationError{
			Field:   "go",
			Message: "go version is required",
		}
	}

	return nil
}
