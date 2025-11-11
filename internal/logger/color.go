package logger

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
)

// ANSI color codes
const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorYellow = "\033[33m"
	colorBlue   = "\033[34m"
	colorGray   = "\033[90m"
	colorCyan   = "\033[36m"
	colorGreen  = "\033[32m"
	colorBold   = "\033[1m"
)

// ColoredHandler wraps slog.Handler and adds colors to log output
type ColoredHandler struct {
	handler slog.Handler
	w       io.Writer
	opts    *slog.HandlerOptions
}

// NewColoredHandler creates a handler that outputs colored logs
func NewColoredHandler(w io.Writer, opts *slog.HandlerOptions) slog.Handler {
	if opts == nil {
		opts = &slog.HandlerOptions{}
	}
	return &ColoredHandler{
		handler: slog.NewTextHandler(w, opts),
		w:       w,
		opts:    opts,
	}
}

// Enabled reports whether the handler handles records at the given level
func (h *ColoredHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.handler.Enabled(ctx, level)
}

// Handle formats the record with colors and writes it
func (h *ColoredHandler) Handle(ctx context.Context, r slog.Record) error {
	// Get level color
	levelColor := getLevelColor(r.Level)

	// Format time
	timeStr := r.Time.Format("15:04:05")

	// Format level
	levelStr := r.Level.String()

	// Build colored output
	var output string
	if isTerminal(h.w) {
		output = fmt.Sprintf("%s%s%s %s%-5s%s %s",
			colorGray, timeStr, colorReset,
			levelColor, levelStr, colorReset,
			r.Message,
		)

		// Add attributes with colors
		if r.NumAttrs() > 0 {
			r.Attrs(func(a slog.Attr) bool {
				// Special color for correlation_id
				if a.Key == "correlation_id" {
					output += fmt.Sprintf(" %s%s%s=%s%v%s",
						colorGray, a.Key, colorReset,
						colorGray, a.Value, colorReset,
					)
				} else {
					output += fmt.Sprintf(" %s%s%s=%s",
						colorCyan, a.Key, colorReset,
						formatValue(a.Value),
					)
				}
				return true
			})
		}

		output += "\n"
		_, err := h.w.Write([]byte(output))
		return err
	}

	// Fall back to standard handler if not a terminal
	return h.handler.Handle(ctx, r)
}

// formatValue formats a value with appropriate color
func formatValue(v slog.Value) string {
	val := v.String()
	// Color numbers differently
	if v.Kind() == slog.KindInt64 || v.Kind() == slog.KindFloat64 || v.Kind() == slog.KindDuration {
		return fmt.Sprintf("%s%s%s", colorYellow, val, colorReset)
	}
	// Default gray for strings
	return fmt.Sprintf("%s%s%s", colorGray, val, colorReset)
}

// WithAttrs returns a new handler with the given attributes
func (h *ColoredHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &ColoredHandler{
		handler: h.handler.WithAttrs(attrs),
		w:       h.w,
		opts:    h.opts,
	}
}

// WithGroup returns a new handler with the given group
func (h *ColoredHandler) WithGroup(name string) slog.Handler {
	return &ColoredHandler{
		handler: h.handler.WithGroup(name),
		w:       h.w,
		opts:    h.opts,
	}
}

// getLevelColor returns the ANSI color code for a log level
func getLevelColor(level slog.Level) string {
	switch {
	case level >= slog.LevelError:
		return colorRed
	case level >= slog.LevelWarn:
		return colorYellow
	case level >= slog.LevelInfo:
		return colorGreen
	default:
		return colorBlue
	}
}

// isTerminal checks if the writer is a terminal
func isTerminal(w io.Writer) bool {
	if f, ok := w.(*os.File); ok {
		// Check if it's stdout or stderr
		if f == os.Stdout || f == os.Stderr {
			return true
		}
	}
	// Check if it's our stdOut/stdErr variable
	if w == stdOut || w == stdErr {
		return true
	}
	return false
}
