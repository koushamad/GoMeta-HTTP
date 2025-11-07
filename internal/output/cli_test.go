package output

import (
	"bytes"
	"log/slog"
	"os"
	"strings"
	"testing"
)

func TestCLIOutput_Success(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	cli := NewCLIOutputWithWriter(buf, logger)

	cli.Success("Operation completed")

	output := buf.String()
	if !strings.Contains(output, "✓") {
		t.Errorf("expected success symbol in output")
	}
	if !strings.Contains(output, "Operation completed") {
		t.Errorf("expected message in output")
	}
}

func TestCLIOutput_Info(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	cli := NewCLIOutputWithWriter(buf, logger)

	cli.Info("Initializing project '%s'", "my-app")

	output := buf.String()
	if !strings.Contains(output, "Initializing project 'my-app'") {
		t.Errorf("expected formatted message in output, got: %s", output)
	}
}

func TestCLIOutput_Warning(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	cli := NewCLIOutputWithWriter(buf, logger)

	cli.Warning("This action may overwrite existing files")

	output := buf.String()
	if !strings.Contains(output, "⚠") {
		t.Errorf("expected warning symbol in output")
	}
	if !strings.Contains(output, "This action may overwrite existing files") {
		t.Errorf("expected message in output")
	}
}

func TestCLIOutput_Step(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	cli := NewCLIOutputWithWriter(buf, logger)

	cli.Step(2, 5, "Creating directories")

	output := buf.String()
	if !strings.Contains(output, "[2/5]") {
		t.Errorf("expected step indicator in output")
	}
	if !strings.Contains(output, "Creating directories") {
		t.Errorf("expected message in output")
	}
}

func TestCLIOutput_Header(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	cli := NewCLIOutputWithWriter(buf, logger)

	cli.Header("Configuration")

	output := buf.String()
	if !strings.Contains(output, "===") {
		t.Errorf("expected header formatting in output")
	}
	if !strings.Contains(output, "Configuration") {
		t.Errorf("expected header text in output")
	}
}

func TestCLIOutput_List(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	cli := NewCLIOutputWithWriter(buf, logger)

	cli.List("First item")
	cli.List("Second item")

	output := buf.String()
	if !strings.Contains(output, "•") {
		t.Errorf("expected bullet point in output")
	}
	if !strings.Contains(output, "First item") || !strings.Contains(output, "Second item") {
		t.Errorf("expected list items in output")
	}
}

func TestCLIOutput_Code(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	cli := NewCLIOutputWithWriter(buf, logger)

	cli.Code("go mod tidy")

	output := buf.String()
	if !strings.Contains(output, "$") {
		t.Errorf("expected command prompt in output")
	}
	if !strings.Contains(output, "go mod tidy") {
		t.Errorf("expected command in output")
	}
}

func TestCLIOutput_Table(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	cli := NewCLIOutputWithWriter(buf, logger)

	rows := map[string]string{
		"Project": "my-app",
		"Port":    "8080",
	}
	cli.Table(rows)

	output := buf.String()
	if !strings.Contains(output, "Project") || !strings.Contains(output, "my-app") {
		t.Errorf("expected table row in output")
	}
	if !strings.Contains(output, "Port") || !strings.Contains(output, "8080") {
		t.Errorf("expected table row in output")
	}
}

func TestCLIOutput_Progress(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	cli := NewCLIOutputWithWriter(buf, logger)

	cli.Progress(50, 100, "Processing files")

	output := buf.String()
	if !strings.Contains(output, "50%") {
		t.Errorf("expected percentage in output, got: %s", output)
	}
	if !strings.Contains(output, "Processing files") {
		t.Errorf("expected message in output")
	}
}

func TestCLIOutput_Blank(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	cli := NewCLIOutputWithWriter(buf, logger)

	cli.Blank()

	output := buf.String()
	if output != "\n" {
		t.Errorf("expected single newline, got: %q", output)
	}
}

func TestNewCLIOutput(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	cli := NewCLIOutput(logger)

	if cli == nil {
		t.Errorf("expected non-nil CLI output")
	}
	if cli.logger != logger {
		t.Errorf("expected logger to be set")
	}
}
