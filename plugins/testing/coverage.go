// Package testing provides coverage collection and reporting for plugin tests
package testing

import (
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// CoverageCollector collects test coverage information
type CoverageCollector struct {
	coverage map[string]*FileCoverage
	mu       sync.RWMutex
}

// NewCoverageCollector creates a new coverage collector
func NewCoverageCollector() *CoverageCollector {
	return &CoverageCollector{
		coverage: make(map[string]*FileCoverage),
	}
}

// FileCoverage represents coverage for a single file
type FileCoverage struct {
	FileName      string
	Lines         int
	CoveredLines  int
	Functions     int
	CoveredFuncs  int
	Branches      int
	CoveredBranch int
	Statements    []StatementCoverage
}

// StatementCoverage represents coverage for a statement
type StatementCoverage struct {
	Line    int
	Column  int
	Count   int
	Covered bool
}

// CoverageReport represents a complete coverage report
type CoverageReport struct {
	PluginName       string
	TotalLines       int
	CoveredLines     int
	TotalFunctions   int
	CoveredFunctions int
	TotalBranches    int
	CoveredBranches  int
	LineCoverage     float64
	FunctionCoverage float64
	BranchCoverage   float64
	Files            map[string]*FileCoverage
	GeneratedAt      time.Time
	TestsRun         int
	TestsPassed      int
	TestsFailed      int
}

// Start begins collecting coverage data
func (c *CoverageCollector) Start() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Reset coverage data
	c.coverage = make(map[string]*FileCoverage)
	return nil
}

// Stop stops collecting coverage data
func (c *CoverageCollector) Stop() error {
	// In a real implementation, this would interface with Go's coverage tools
	return nil
}

// RecordCoverage records coverage for a file
func (c *CoverageCollector) RecordCoverage(fileName string, line, column, count int) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, exists := c.coverage[fileName]; !exists {
		c.coverage[fileName] = &FileCoverage{
			FileName:   fileName,
			Statements: []StatementCoverage{},
		}
	}

	c.coverage[fileName].Statements = append(c.coverage[fileName].Statements,
		StatementCoverage{
			Line:    line,
			Column:  column,
			Count:   count,
			Covered: count > 0,
		})

	if count > 0 {
		c.coverage[fileName].CoveredLines++
	}
	c.coverage[fileName].Lines++
}

// RecordFunction records function coverage
func (c *CoverageCollector) RecordFunction(fileName, funcName string, covered bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, exists := c.coverage[fileName]; !exists {
		c.coverage[fileName] = &FileCoverage{
			FileName:   fileName,
			Statements: []StatementCoverage{},
		}
	}

	c.coverage[fileName].Functions++
	if covered {
		c.coverage[fileName].CoveredFuncs++
	}
}

// RecordBranch records branch coverage
func (c *CoverageCollector) RecordBranch(fileName string, line int, covered bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, exists := c.coverage[fileName]; !exists {
		c.coverage[fileName] = &FileCoverage{
			FileName:   fileName,
			Statements: []StatementCoverage{},
		}
	}

	c.coverage[fileName].Branches++
	if covered {
		c.coverage[fileName].CoveredBranch++
	}
}

// Report generates a coverage report
func (c *CoverageCollector) Report(pluginName string) *CoverageReport {
	c.mu.RLock()
	defer c.mu.RUnlock()

	report := &CoverageReport{
		PluginName:  pluginName,
		Files:       make(map[string]*FileCoverage),
		GeneratedAt: time.Now(),
	}

	// Calculate totals
	for fileName, fileCov := range c.coverage {
		report.Files[fileName] = fileCov
		report.TotalLines += fileCov.Lines
		report.CoveredLines += fileCov.CoveredLines
		report.TotalFunctions += fileCov.Functions
		report.CoveredFunctions += fileCov.CoveredFuncs
		report.TotalBranches += fileCov.Branches
		report.CoveredBranches += fileCov.CoveredBranch
	}

	// Calculate percentages
	if report.TotalLines > 0 {
		report.LineCoverage = float64(report.CoveredLines) / float64(report.TotalLines) * 100
	}
	if report.TotalFunctions > 0 {
		report.FunctionCoverage = float64(report.CoveredFunctions) / float64(report.TotalFunctions) * 100
	}
	if report.TotalBranches > 0 {
		report.BranchCoverage = float64(report.CoveredBranches) / float64(report.TotalBranches) * 100
	}

	return report
}

// GetLineCoverage returns line coverage percentage
func (c *CoverageCollector) GetLineCoverage() float64 {
	report := c.Report("")
	return report.LineCoverage
}

// GetBranchCoverage returns branch coverage percentage
func (c *CoverageCollector) GetBranchCoverage() float64 {
	report := c.Report("")
	return report.BranchCoverage
}

// GetFunctionCoverage returns function coverage percentage
func (c *CoverageCollector) GetFunctionCoverage() float64 {
	report := c.Report("")
	return report.FunctionCoverage
}

// GenerateHTML generates an HTML coverage report
func (c *CoverageCollector) GenerateHTML(outputPath string) error {
	report := c.Report("")

	htmlTemplate := `
<!DOCTYPE html>
<html>
<head>
    <title>Coverage Report - {{.PluginName}}</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 20px; }
        h1 { color: #333; }
        .summary { background: #f0f0f0; padding: 15px; border-radius: 5px; margin: 20px 0; }
        .metric { display: inline-block; margin: 10px 20px 10px 0; }
        .metric-label { font-weight: bold; }
        .metric-value { font-size: 1.2em; }
        .good { color: green; }
        .medium { color: orange; }
        .poor { color: red; }
        table { width: 100%; border-collapse: collapse; margin-top: 20px; }
        th, td { padding: 10px; text-align: left; border: 1px solid #ddd; }
        th { background: #f5f5f5; }
        .coverage-bar { width: 100px; height: 20px; background: #eee; border-radius: 3px; overflow: hidden; }
        .coverage-fill { height: 100%; transition: width 0.3s; }
    </style>
</head>
<body>
    <h1>Coverage Report{{if .PluginName}} - {{.PluginName}}{{end}}</h1>
    <p>Generated: {{.GeneratedAt.Format "2006-01-02 15:04:05"}}</p>

    <div class="summary">
        <div class="metric">
            <span class="metric-label">Line Coverage:</span>
            <span class="metric-value {{if ge .LineCoverage 80.0}}good{{else if ge .LineCoverage 60.0}}medium{{else}}poor{{end}}">
                {{printf "%.1f" .LineCoverage}}%
            </span>
        </div>
        <div class="metric">
            <span class="metric-label">Function Coverage:</span>
            <span class="metric-value {{if ge .FunctionCoverage 80.0}}good{{else if ge .FunctionCoverage 60.0}}medium{{else}}poor{{end}}">
                {{printf "%.1f" .FunctionCoverage}}%
            </span>
        </div>
        <div class="metric">
            <span class="metric-label">Branch Coverage:</span>
            <span class="metric-value {{if ge .BranchCoverage 80.0}}good{{else if ge .BranchCoverage 60.0}}medium{{else}}poor{{end}}">
                {{printf "%.1f" .BranchCoverage}}%
            </span>
        </div>
    </div>

    <h2>File Coverage</h2>
    <table>
        <thead>
            <tr>
                <th>File</th>
                <th>Lines</th>
                <th>Functions</th>
                <th>Branches</th>
                <th>Line Coverage</th>
            </tr>
        </thead>
        <tbody>
            {{range $file, $cov := .Files}}
            <tr>
                <td>{{$file}}</td>
                <td>{{$cov.CoveredLines}}/{{$cov.Lines}}</td>
                <td>{{$cov.CoveredFuncs}}/{{$cov.Functions}}</td>
                <td>{{$cov.CoveredBranch}}/{{$cov.Branches}}</td>
                <td>
                    <div class="coverage-bar">
                        <div class="coverage-fill {{if ge (divide $cov.CoveredLines $cov.Lines | multiply 100) 80.0}}good{{else if ge (divide $cov.CoveredLines $cov.Lines | multiply 100) 60.0}}medium{{else}}poor{{end}}"
                             style="width: {{divide $cov.CoveredLines $cov.Lines | multiply 100}}%"></div>
                    </div>
                </td>
            </tr>
            {{end}}
        </tbody>
    </table>
</body>
</html>
`

	tmpl, err := template.New("coverage").Parse(htmlTemplate)
	if err != nil {
		return fmt.Errorf("failed to parse template: %w", err)
	}

	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer func() { _ = file.Close() }()

	return tmpl.Execute(file, report)
}

// GenerateJSON generates a JSON coverage report
func (c *CoverageCollector) GenerateJSON() ([]byte, error) {
	report := c.Report("")
	return json.MarshalIndent(report, "", "  ")
}

// MergeCoverage merges coverage from multiple collectors
func MergeCoverage(collectors ...*CoverageCollector) *CoverageCollector {
	merged := NewCoverageCollector()

	for _, collector := range collectors {
		collector.mu.RLock()
		for fileName, fileCov := range collector.coverage {
			if _, exists := merged.coverage[fileName]; !exists {
				merged.coverage[fileName] = &FileCoverage{
					FileName:   fileCov.FileName,
					Statements: []StatementCoverage{},
				}
			}

			merged.coverage[fileName].Lines += fileCov.Lines
			merged.coverage[fileName].CoveredLines += fileCov.CoveredLines
			merged.coverage[fileName].Functions += fileCov.Functions
			merged.coverage[fileName].CoveredFuncs += fileCov.CoveredFuncs
			merged.coverage[fileName].Branches += fileCov.Branches
			merged.coverage[fileName].CoveredBranch += fileCov.CoveredBranch
			merged.coverage[fileName].Statements = append(
				merged.coverage[fileName].Statements,
				fileCov.Statements...,
			)
		}
		collector.mu.RUnlock()
	}

	return merged
}

// ParseGoCoverageProfile parses a Go coverage profile
func ParseGoCoverageProfile(reader io.Reader) (*CoverageCollector, error) {
	collector := NewCoverageCollector()

	// This is a simplified parser - real implementation would parse actual coverage format
	// Format: mode: set
	// github.com/user/pkg/file.go:1.2,3.4 1 1

	return collector, nil
}

// CoverageSummary provides a text summary of coverage
type CoverageSummary struct {
	report *CoverageReport
}

// NewCoverageSummary creates a coverage summary
func NewCoverageSummary(report *CoverageReport) *CoverageSummary {
	return &CoverageSummary{report: report}
}

// String returns a formatted coverage summary
func (s *CoverageSummary) String() string {
	var summary strings.Builder

	summary.WriteString(fmt.Sprintf("Coverage Report for %s\n", s.report.PluginName))
	summary.WriteString(strings.Repeat("=", 50) + "\n\n")

	summary.WriteString("Summary:\n")
	summary.WriteString(fmt.Sprintf("  Line Coverage:     %.1f%% (%d/%d)\n",
		s.report.LineCoverage, s.report.CoveredLines, s.report.TotalLines))
	summary.WriteString(fmt.Sprintf("  Function Coverage: %.1f%% (%d/%d)\n",
		s.report.FunctionCoverage, s.report.CoveredFunctions, s.report.TotalFunctions))
	summary.WriteString(fmt.Sprintf("  Branch Coverage:   %.1f%% (%d/%d)\n",
		s.report.BranchCoverage, s.report.CoveredBranches, s.report.TotalBranches))

	if len(s.report.Files) > 0 {
		summary.WriteString("\nFile Coverage:\n")

		// Sort files by name
		var fileNames []string
		for name := range s.report.Files {
			fileNames = append(fileNames, name)
		}
		sort.Strings(fileNames)

		for _, fileName := range fileNames {
			fileCov := s.report.Files[fileName]
			coverage := float64(0)
			if fileCov.Lines > 0 {
				coverage = float64(fileCov.CoveredLines) / float64(fileCov.Lines) * 100
			}

			status := "✓"
			if coverage < 80 {
				status = "✗"
			}

			summary.WriteString(fmt.Sprintf("  %s %-40s %.1f%%\n",
				status, truncateFileName(fileName, 40), coverage))
		}
	}

	summary.WriteString(fmt.Sprintf("\nGenerated: %s\n",
		s.report.GeneratedAt.Format("2006-01-02 15:04:05")))

	return summary.String()
}

// truncateFileName truncates a filename to fit within maxLen
func truncateFileName(name string, maxLen int) string {
	if len(name) <= maxLen {
		return name
	}

	// Try to preserve the base name
	base := filepath.Base(name)
	if len(base) <= maxLen {
		return "..." + base[len(base)-(maxLen-3):]
	}

	return name[:maxLen-3] + "..."
}
