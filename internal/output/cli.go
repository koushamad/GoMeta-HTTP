package output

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
	var message string
	if len(args) > 0 {
		message = fmt.Sprintf(format, args...)
	} else {
		message = format
	}
	_, _ = fmt.Fprintf(c.writer, "✓ %s\n", message) // Error ignored: CLI output
	c.logger.Info("CLI success", "message", message)
}

// Info prints an informational message to stdout and logs it
func (c *CLIOutput) Info(format string, args ...interface{}) {
	var message string
	if len(args) > 0 {
		message = fmt.Sprintf(format, args...)
	} else {
		message = format
	}
	_, _ = fmt.Fprintf(c.writer, "%s\n", message) // Error ignored: CLI output
	c.logger.Info("CLI info", "message", message)
}

// Warning prints a warning message to stdout and logs it
func (c *CLIOutput) Warning(format string, args ...interface{}) {
	var message string
	if len(args) > 0 {
		message = fmt.Sprintf(format, args...)
	} else {
		message = format
	}
	_, _ = fmt.Fprintf(c.writer, "⚠ %s\n", message) // Error ignored: CLI output
	c.logger.Warn("CLI warning", "message", message)
}

// Error prints an error message to stderr and logs it
func (c *CLIOutput) Error(format string, args ...interface{}) {
	var message string
	if len(args) > 0 {
		message = fmt.Sprintf(format, args...)
	} else {
		message = format
	}
	_, _ = fmt.Fprintf(os.Stderr, "✗ %s\n", message) // Error ignored: CLI output
	c.logger.Error("CLI error", "message", message)
}

// Step prints a step message for multi-step operations
func (c *CLIOutput) Step(step int, total int, format string, args ...interface{}) {
	message := fmt.Sprintf(format, args...)
	_, _ = fmt.Fprintf(c.writer, "[%d/%d] %s\n", step, total, message) // Error ignored: CLI output
	c.logger.Info("CLI step", "step", step, "total", total, "message", message)
}

// Header prints a section header
func (c *CLIOutput) Header(text string) {
	_, _ = fmt.Fprintf(c.writer, "\n=== %s ===\n\n", text) // Error ignored: CLI output
	c.logger.Info("CLI header", "text", text)
}

// List prints a bulleted list item
func (c *CLIOutput) List(format string, args ...interface{}) {
	message := fmt.Sprintf(format, args...)
	_, _ = fmt.Fprintf(c.writer, "  • %s\n", message) // Error ignored: CLI output
}

// Code prints a code snippet or command
func (c *CLIOutput) Code(code string) {
	_, _ = fmt.Fprintf(c.writer, "  $ %s\n", code) // Error ignored: CLI output
}

// Blank prints a blank line
func (c *CLIOutput) Blank() {
	_, _ = fmt.Fprintln(c.writer) // Error ignored: CLI output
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
		_, _ = fmt.Fprintf(c.writer, "  %s:%*s %s\n", key, padding+1, "", value) // Error ignored: CLI output
	}
}

// Progress prints a progress indicator
func (c *CLIOutput) Progress(current, total int, message string) {
	percentage := (current * 100) / total
	_, _ = fmt.Fprintf(c.writer, "\r[%3d%%] %s", percentage, message) // Error ignored: CLI output
	if current == total {
		_, _ = fmt.Fprintln(c.writer) // Error ignored: CLI output
	}
}

// Ask prints a question and waits for user input
func (c *CLIOutput) Ask(question string) (string, error) {
	_, _ = fmt.Fprintf(c.writer, "? %s: ", question) // Error ignored: CLI output
	var answer string
	_, err := fmt.Scanln(&answer)
	return answer, err
}

// Confirm asks a yes/no question
func (c *CLIOutput) Confirm(question string) bool {
	_, _ = fmt.Fprintf(c.writer, "? %s [y/N]: ", question) // Error ignored: CLI output
	var answer string
	_, _ = fmt.Scanln(&answer) // Error ignored: empty means "no"
	return answer == "y" || answer == "Y" || answer == "yes" || answer == "Yes"
}
