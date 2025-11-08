package core

import (
	"io"
	"log/slog"

	"github.com/kousha/gometa/internal/output"
)

// Type alias for backward compatibility with code using core.CLIOutput
type CLIOutput = output.CLIOutput

// NewCLIOutput creates a new CLI output handler.
// This is a convenience wrapper around internal/output.NewCLIOutput.
func NewCLIOutput(logger *slog.Logger) *CLIOutput {
	return output.NewCLIOutput(logger)
}

// NewCLIOutputWithWriter creates a CLI output handler with a custom writer.
// This is a convenience wrapper around internal/output.NewCLIOutputWithWriter.
func NewCLIOutputWithWriter(writer io.Writer, logger *slog.Logger) *CLIOutput {
	return output.NewCLIOutputWithWriter(writer, logger)
}
