package ui

import (
	"fmt"
	"io"
	"os"
	"time"

	"github.com/briandowns/spinner"
	"github.com/fatih/color"
)

// ProgressTracker tracks progress of operations with spinners and colors
type ProgressTracker struct {
	spinner *spinner.Spinner
	enabled bool
	verbose bool
}

// NewProgressTracker creates a new progress tracker
func NewProgressTracker(verbose bool) *ProgressTracker {
	// Check if terminal supports colors and animations
	enabled := isTerminal(os.Stdout) && !verbose

	s := spinner.New(
		spinner.CharSets[14], // Dots spinner
		100*time.Millisecond,
		spinner.WithWriter(os.Stdout),
	)
	s.HideCursor = true

	return &ProgressTracker{
		spinner: s,
		enabled: enabled,
		verbose: verbose,
	}
}

// Start starts a spinner with a message
func (p *ProgressTracker) Start(message string) {
	if !p.enabled {
		return
	}

	p.spinner.Suffix = " " + message
	p.spinner.Color("cyan", "bold")
	p.spinner.Start()
}

// Update updates the spinner message
func (p *ProgressTracker) Update(message string) {
	if !p.enabled {
		return
	}

	p.spinner.Suffix = " " + message
}

// Success shows a success message and stops the spinner
func (p *ProgressTracker) Success(message string) {
	if !p.enabled {
		return
	}

	p.spinner.Stop()
	green := color.New(color.FgGreen, color.Bold).SprintFunc()
	fmt.Printf("%s %s\n", green("✓"), message)
}

// Error shows an error message and stops the spinner
func (p *ProgressTracker) Error(message string) {
	if !p.enabled {
		return
	}

	p.spinner.Stop()
	red := color.New(color.FgRed, color.Bold).SprintFunc()
	fmt.Printf("%s %s\n", red("✗"), message)
}

// Warning shows a warning message
func (p *ProgressTracker) Warning(message string) {
	if !p.enabled {
		return
	}

	yellow := color.New(color.FgYellow, color.Bold).SprintFunc()
	fmt.Printf("%s %s\n", yellow("⚠"), message)
}

// Info shows an info message
func (p *ProgressTracker) Info(message string) {
	if !p.enabled {
		return
	}

	cyan := color.New(color.FgCyan).SprintFunc()
	fmt.Printf("%s %s\n", cyan("ℹ"), message)
}

// Stop stops the spinner
func (p *ProgressTracker) Stop() {
	if !p.enabled {
		return
	}
	p.spinner.Stop()
}

// isTerminal checks if the writer is a terminal
func isTerminal(w io.Writer) bool {
	if f, ok := w.(*os.File); ok {
		if f == os.Stdout || f == os.Stderr {
			// Check if it's a real terminal (not redirected)
			stat, _ := f.Stat()
			return (stat.Mode() & os.ModeCharDevice) != 0
		}
	}
	return false
}

// StepTracker tracks multi-step operations
type StepTracker struct {
	current int
	total   int
	prefix  string
	enabled bool
}

// NewStepTracker creates a step tracker
func NewStepTracker(total int, prefix string, verbose bool) *StepTracker {
	return &StepTracker{
		current: 0,
		total:   total,
		prefix:  prefix,
		enabled: isTerminal(os.Stdout) && !verbose,
	}
}

// Step advances to the next step
func (s *StepTracker) Step(message string) {
	if !s.enabled {
		return
	}

	s.current++
	cyan := color.New(color.FgCyan, color.Bold).SprintFunc()
	gray := color.New(color.FgHiBlack).SprintFunc()

	fmt.Printf("%s %s %s\n",
		cyan(fmt.Sprintf("[%d/%d]", s.current, s.total)),
		message,
		gray("..."),
	)
}

// Complete marks all steps as complete
func (s *StepTracker) Complete() {
	if !s.enabled {
		return
	}

	green := color.New(color.FgGreen, color.Bold).SprintFunc()
	fmt.Printf("\n%s %s completed!\n", green("✓"), s.prefix)
}

// ProgressBar shows a simple progress bar
type ProgressBar struct {
	total   int
	current int
	width   int
	enabled bool
}

// NewProgressBar creates a progress bar
func NewProgressBar(total int, verbose bool) *ProgressBar {
	return &ProgressBar{
		total:   total,
		current: 0,
		width:   40,
		enabled: isTerminal(os.Stdout) && !verbose,
	}
}

// Increment increments the progress
func (p *ProgressBar) Increment(message string) {
	if !p.enabled {
		return
	}

	p.current++
	p.render(message)
}

// render renders the progress bar
func (p *ProgressBar) render(message string) {
	percent := float64(p.current) / float64(p.total)
	filled := int(float64(p.width) * percent)

	bar := "["
	for i := 0; i < p.width; i++ {
		if i < filled {
			bar += "█"
		} else {
			bar += "░"
		}
	}
	bar += "]"

	cyan := color.New(color.FgCyan, color.Bold).SprintFunc()
	green := color.New(color.FgGreen).SprintFunc()
	gray := color.New(color.FgHiBlack).SprintFunc()

	fmt.Printf("\r%s %s %s %s",
		cyan(bar),
		green(fmt.Sprintf("%3.0f%%", percent*100)),
		message,
		gray("              "),
	)

	if p.current >= p.total {
		fmt.Println()
	}
}
