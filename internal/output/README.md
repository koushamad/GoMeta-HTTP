# internal/output

CLI output formatting package for GoMeta providing structured, user-friendly command-line output.

## Package Overview

This package provides the `CLIOutput` type for formatting various types of CLI output including success messages, errors, warnings, progress indicators, tables, and more.

## Features

- **Status Messages**: Success (✓), Info, Warning (⚠), Error (✗)
- **Progress Tracking**: Step indicators, progress bars, percentages
- **Formatted Output**: Headers, lists, code blocks, tables
- **Interactive**: Ask questions, confirm prompts
- **Flexible**: Custom writers for testing, logging integration

## Usage

```go
import (
    "log/slog"
    "github.com/kousha/gometa/internal/output"
)

logger := slog.Default()
cli := output.NewCLIOutput(logger)

// Success message
cli.Success("Project created successfully")
// Output: ✓ Project created successfully

// Multi-step operation
cli.Step(1, 3, "Parsing models")
cli.Step(2, 3, "Generating code")
cli.Step(3, 3, "Writing files")
// Output: [1/3] Parsing models
//         [2/3] Generating code
//         [3/3] Writing files

// Formatted list
cli.Header("Configuration")
cli.List("Project: my-app")
cli.List("Port: 8080")
// Output: === Configuration ===
//           • Project: my-app
//           • Port: 8080

// Table output
cli.Table(map[string]string{
    "Name": "GoMeta",
    "Version": "1.0.0",
})
// Output:   Name:    GoMeta
//           Version: 1.0.0
```

## API Reference

### Creating Output Handler

```go
// With default stdout writer
cli := output.NewCLIOutput(logger)

// With custom writer (useful for testing)
buf := &bytes.Buffer{}
cli := output.NewCLIOutputWithWriter(buf, logger)
```

### Message Methods

- `Success(format, args...)` - Success message with ✓ symbol
- `Info(format, args...)` - Informational message
- `Warning(format, args...)` - Warning with ⚠ symbol
- `Error(format, args...)` - Error message with ✗ symbol (to stderr)

### Formatting Methods

- `Header(text)` - Section header with === markers
- `List(format, args...)` - Bulleted list item with •
- `Code(code)` - Code snippet with $ prompt
- `Table(rows)` - Simple two-column table
- `Blank()` - Blank line for spacing

### Progress Methods

- `Step(current, total, message)` - Step indicator [N/M]
- `Progress(current, total, message)` - Progress bar with percentage

### Interactive Methods

- `Ask(question)` - Ask for user input
- `Confirm(question)` - Yes/no confirmation

## Status

✅ **Complete** - Migrated from core/cli_output.go with full test coverage (11 tests passing)

## Testing

```bash
go test ./internal/output -v
```

Coverage: 100%

All output methods are tested with captured buffer output.

## Related

- Public API: `core/cli_output_aliases.go` provides backward compatibility
- Phase 1 Core Foundation Refactoring
