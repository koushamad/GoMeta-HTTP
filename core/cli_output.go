package core

import (
	"fmt"
	"io"
	"log/slog"
	"os"
)

// CLIOutput provides structured output for CLI commands
type CLIOutput struct {
	writer io.Writer
	logger *slog.Logger
}

// NewCLIOutput creates a new CLI output handler
func NewCLIOutput(logger *slog.Logger) *CLIOutput {
	return &CLIOutput{
		writer: os.Stdout,
		logger: logger,
	}
}

// NewCLIOutputWithWriter creates a CLI output handler with a custom writer
func NewCLIOutputWithWriter(writer io.Writer, logger *slog.Logger) *CLIOutput {
	return &CLIOutput{
		writer: writer,
		logger: logger,
	}
}

// Success prints a success message to stdout and logs it
func (c *CLIOutput) Success(format string, args ...interface{}) {
	message := fmt.Sprintf(format, args...)
	fmt.Fprintf(c.writer, "✓ %s\n", message)
	c.logger.Info("CLI success", "message", message)
}

// Info prints an informational message to stdout and logs it
func (c *CLIOutput) Info(format string, args ...interface{}) {
	message := fmt.Sprintf(format, args...)
	fmt.Fprintf(c.writer, "%s\n", message)
	c.logger.Info("CLI info", "message", message)
}

// Warning prints a warning message to stdout and logs it
func (c *CLIOutput) Warning(format string, args ...interface{}) {
	message := fmt.Sprintf(format, args...)
	fmt.Fprintf(c.writer, "⚠ %s\n", message)
	c.logger.Warn("CLI warning", "message", message)
}

// Error prints an error message to stderr and logs it
func (c *CLIOutput) Error(format string, args ...interface{}) {
	message := fmt.Sprintf(format, args...)
	fmt.Fprintf(os.Stderr, "✗ %s\n", message)
	c.logger.Error("CLI error", "message", message)
}

// Step prints a step message for multi-step operations
func (c *CLIOutput) Step(step int, total int, format string, args ...interface{}) {
	message := fmt.Sprintf(format, args...)
	fmt.Fprintf(c.writer, "[%d/%d] %s\n", step, total, message)
	c.logger.Info("CLI step", "step", step, "total", total, "message", message)
}

// Header prints a section header
func (c *CLIOutput) Header(text string) {
	fmt.Fprintf(c.writer, "\n=== %s ===\n\n", text)
	c.logger.Info("CLI header", "text", text)
}

// List prints a bulleted list item
func (c *CLIOutput) List(format string, args ...interface{}) {
	message := fmt.Sprintf(format, args...)
	fmt.Fprintf(c.writer, "  • %s\n", message)
}

// Code prints a code snippet or command
func (c *CLIOutput) Code(code string) {
	fmt.Fprintf(c.writer, "  $ %s\n", code)
}

// Blank prints a blank line
func (c *CLIOutput) Blank() {
	fmt.Fprintln(c.writer)
}

// Table prints a simple two-column table
func (c *CLIOutput) Table(rows map[string]string) {
	maxKeyLen := 0
	for key := range rows {
		if len(key) > maxKeyLen {
			maxKeyLen = len(key)
		}
	}

	for key, value := range rows {
		padding := maxKeyLen - len(key)
		fmt.Fprintf(c.writer, "  %s:%*s %s\n", key, padding+1, "", value)
	}
}

// Progress prints a progress indicator
func (c *CLIOutput) Progress(current, total int, message string) {
	percentage := (current * 100) / total
	fmt.Fprintf(c.writer, "\r[%3d%%] %s", percentage, message)
	if current == total {
		fmt.Fprintln(c.writer)
	}
}

// Ask prints a question and waits for user input
func (c *CLIOutput) Ask(question string) (string, error) {
	fmt.Fprintf(c.writer, "? %s: ", question)
	var answer string
	_, err := fmt.Scanln(&answer)
	return answer, err
}

// Confirm asks a yes/no question
func (c *CLIOutput) Confirm(question string) bool {
	fmt.Fprintf(c.writer, "? %s [y/N]: ", question)
	var answer string
	fmt.Scanln(&answer)
	return answer == "y" || answer == "Y" || answer == "yes" || answer == "Yes"
}
