package core

import (
	"log/slog"

	"github.com/kousha/gometa/internal/logger"
)

// NewLogger creates an slog.Logger with the specified configuration.
// This function now delegates to internal/logger package.
//
// Deprecated: This function is maintained for backward compatibility.
// New code should use internal/logger.New() directly with logger.Logger interface.
//
// Example migration:
//
//	// Old:
//	log := core.NewLogger(config.Logging)
//
//	// New:
//	log := logger.New(logger.Config{
//	    Level:  config.Logging.Level,
//	    Format: config.Logging.Format,
//	    Output: config.Logging.Output,
//	})
func NewLogger(config LoggingConfig) *slog.Logger {
	// Create internal logger config
	loggerConfig := logger.Config{
		Level:  config.Level,
		Format: config.Format,
	}

	// Set Output if provided (it's a pointer in config.LoggingConfig)
	if config.Output != nil {
		loggerConfig.Output = *config.Output
	}

	internalLogger := logger.New(loggerConfig)

	// Extract underlying slog.Logger from SlogAdapter
	// This maintains backward compatibility by returning *slog.Logger
	if adapter, ok := internalLogger.(*logger.SlogAdapter); ok {
		return adapter.Slog()
	}

	// Fallback: create slog logger directly (shouldn't happen)
	return slog.Default()
}

// WithModule creates a logger with module context.
//
// Deprecated: Use logger.WithModule() from internal/logger package instead.
//
// Example migration:
//
//	// Old:
//	moduleLogger := core.WithModule(log, "parser")
//
//	// New:
//	moduleLogger := logger.WithModule(log, "parser")
func WithModule(log *slog.Logger, moduleName string) *slog.Logger {
	return log.WithGroup("module").With(slog.String("name", moduleName))
}

// WithFields adds contextual fields to a logger.
//
// Deprecated: Use logger.WithFields() from internal/logger package instead.
//
// Example migration:
//
//	// Old:
//	contextLogger := core.WithFields(log, slog.String("key", "value"))
//
//	// New:
//	contextLogger := logger.WithFields(log, "key", "value")
func WithFields(log *slog.Logger, fields ...any) *slog.Logger {
	return log.With(fields...)
}
