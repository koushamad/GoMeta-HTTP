package core

import (
	"bytes"
	"log/slog"
	"testing"
)

// ============================================================================
// DEV-2025-10-29-004: Performance Benchmarks for Logger
//
// These benchmarks verify:
// 1. Logger creation overhead
// 2. Log statement performance with enabled levels
// 3. Zero-allocation for disabled log levels
// 4. Performance comparison between text and JSON formats
// 5. WithModule and WithFields helper overhead
// ============================================================================

// discardWriter is an io.Writer that discards all writes
// Used for benchmarking without I/O overhead
type discardWriter struct{}

func (d discardWriter) Write(p []byte) (n int, err error) {
	return len(p), nil
}

// BenchmarkLoggerCreation_Text benchmarks logger creation with text format
func BenchmarkLoggerCreation_Text(b *testing.B) {
	config := LoggingConfig{
		Level:  "info",
		Format: "text",
		Output: "stdout",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = NewLogger(config)
	}
}

// BenchmarkLoggerCreation_JSON benchmarks logger creation with JSON format
func BenchmarkLoggerCreation_JSON(b *testing.B) {
	config := LoggingConfig{
		Level:  "info",
		Format: "json",
		Output: "stdout",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = NewLogger(config)
	}
}

// BenchmarkLogStatement_Text_NoFields benchmarks simple text logging
func BenchmarkLogStatement_Text_NoFields(b *testing.B) {
	handler := slog.NewTextHandler(discardWriter{}, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	logger := slog.New(handler)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logger.Info("simple message")
	}
}

// BenchmarkLogStatement_JSON_NoFields benchmarks simple JSON logging
func BenchmarkLogStatement_JSON_NoFields(b *testing.B) {
	handler := slog.NewJSONHandler(discardWriter{}, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	logger := slog.New(handler)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logger.Info("simple message")
	}
}

// BenchmarkLogStatement_Text_WithFields benchmarks text logging with fields
func BenchmarkLogStatement_Text_WithFields(b *testing.B) {
	handler := slog.NewTextHandler(discardWriter{}, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	logger := slog.New(handler)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logger.Info("message with fields",
			slog.String("module", "parser"),
			slog.String("file", "test.go"),
			slog.Int("line", 42),
		)
	}
}

// BenchmarkLogStatement_JSON_WithFields benchmarks JSON logging with fields
func BenchmarkLogStatement_JSON_WithFields(b *testing.B) {
	handler := slog.NewJSONHandler(discardWriter{}, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	logger := slog.New(handler)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logger.Info("message with fields",
			slog.String("module", "parser"),
			slog.String("file", "test.go"),
			slog.Int("line", 42),
		)
	}
}

// BenchmarkLogStatement_DisabledLevel verifies zero-allocation for disabled levels
func BenchmarkLogStatement_DisabledLevel(b *testing.B) {
	handler := slog.NewTextHandler(discardWriter{}, &slog.HandlerOptions{
		Level: slog.LevelError, // Only ERROR and above
	})
	logger := slog.New(handler)

	b.ResetTimer()
	b.ReportAllocs() // Report allocations to verify zero-alloc
	for i := 0; i < b.N; i++ {
		// These should not allocate since they're below threshold
		logger.Debug("debug message",
			slog.String("module", "parser"),
			slog.Int("count", i),
		)
	}
}

// BenchmarkLogStatement_DisabledLevel_Info verifies zero-allocation for disabled info level
func BenchmarkLogStatement_DisabledLevel_Info(b *testing.B) {
	handler := slog.NewTextHandler(discardWriter{}, &slog.HandlerOptions{
		Level: slog.LevelError, // Only ERROR and above
	})
	logger := slog.New(handler)

	b.ResetTimer()
	b.ReportAllocs() // Report allocations to verify zero-alloc
	for i := 0; i < b.N; i++ {
		logger.Info("info message",
			slog.String("module", "parser"),
			slog.Int("count", i),
		)
	}
}

// BenchmarkWithModule benchmarks WithModule helper overhead
func BenchmarkWithModule(b *testing.B) {
	handler := slog.NewTextHandler(discardWriter{}, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	baseLogger := slog.New(handler)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = WithModule(baseLogger, "parser")
	}
}

// BenchmarkWithFields benchmarks WithFields helper overhead
func BenchmarkWithFields(b *testing.B) {
	handler := slog.NewTextHandler(discardWriter{}, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	baseLogger := slog.New(handler)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = WithFields(baseLogger,
			slog.String("request_id", "req-123"),
			slog.String("user_id", "user-456"),
		)
	}
}

// BenchmarkModuleLogger_LogStatement benchmarks logging with module context
func BenchmarkModuleLogger_LogStatement(b *testing.B) {
	handler := slog.NewTextHandler(discardWriter{}, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	baseLogger := slog.New(handler)
	moduleLogger := WithModule(baseLogger, "parser")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		moduleLogger.Info("parsing file",
			slog.String("file", "user.go"),
			slog.Int("line", 42),
		)
	}
}

// BenchmarkContextLogger_LogStatement benchmarks logging with field context
func BenchmarkContextLogger_LogStatement(b *testing.B) {
	handler := slog.NewTextHandler(discardWriter{}, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	baseLogger := slog.New(handler)
	contextLogger := WithFields(baseLogger,
		slog.String("request_id", "req-123"),
		slog.String("user_id", "user-456"),
	)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		contextLogger.Info("processing request")
	}
}

// BenchmarkParseLogLevel benchmarks log level parsing
func BenchmarkParseLogLevel(b *testing.B) {
	levels := []string{"debug", "info", "warn", "error"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = parseLogLevel(levels[i%len(levels)])
	}
}

// BenchmarkLoggerWithBuffer benchmarks logging to a buffer (realistic I/O)
func BenchmarkLoggerWithBuffer(b *testing.B) {
	buf := &bytes.Buffer{}
	handler := slog.NewTextHandler(buf, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	logger := slog.New(handler)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logger.Info("test message",
			slog.String("module", "parser"),
			slog.Int("count", i),
		)
		buf.Reset() // Reset buffer to avoid unbounded growth
	}
}

// BenchmarkLoggerConcurrent benchmarks concurrent logging (simulates real usage)
func BenchmarkLoggerConcurrent(b *testing.B) {
	handler := slog.NewTextHandler(discardWriter{}, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	logger := slog.New(handler)

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			logger.Info("concurrent message",
				slog.String("module", "parser"),
				slog.Int("id", i),
			)
			i++
		}
	})
}

// BenchmarkLoggerAllLevels benchmarks all log levels
func BenchmarkLoggerAllLevels(b *testing.B) {
	handler := slog.NewTextHandler(discardWriter{}, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	})
	logger := slog.New(handler)

	b.Run("Debug", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			logger.Debug("debug message", slog.Int("count", i))
		}
	})

	b.Run("Info", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			logger.Info("info message", slog.Int("count", i))
		}
	})

	b.Run("Warn", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			logger.Warn("warn message", slog.Int("count", i))
		}
	})

	b.Run("Error", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			logger.Error("error message", slog.Int("count", i))
		}
	})
}

// BenchmarkNewLogger_AllConfigurations benchmarks logger creation with all configs
func BenchmarkNewLogger_AllConfigurations(b *testing.B) {
	configs := []LoggingConfig{
		{Level: "debug", Format: "text", Output: "stdout"},
		{Level: "debug", Format: "json", Output: "stdout"},
		{Level: "info", Format: "text", Output: "stdout"},
		{Level: "info", Format: "json", Output: "stdout"},
		{Level: "warn", Format: "text", Output: "stderr"},
		{Level: "warn", Format: "json", Output: "stderr"},
		{Level: "error", Format: "text", Output: "stderr"},
		{Level: "error", Format: "json", Output: "stderr"},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		config := configs[i%len(configs)]
		_ = NewLogger(config)
	}
}

// BenchmarkComplexLogging benchmarks realistic complex logging scenario
func BenchmarkComplexLogging(b *testing.B) {
	handler := slog.NewTextHandler(discardWriter{}, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	baseLogger := slog.New(handler)
	moduleLogger := WithModule(baseLogger, "parser")
	contextLogger := WithFields(moduleLogger,
		slog.String("request_id", "req-123"),
		slog.String("user_id", "user-456"),
	)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		contextLogger.Info("processing file",
			slog.String("file", "user.go"),
			slog.Int("line", i),
			slog.String("operation", "parse"),
			slog.Bool("success", true),
		)
	}
}

// BenchmarkLoggerMemoryFootprint measures memory usage of logger instances
func BenchmarkLoggerMemoryFootprint(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		config := LoggingConfig{
			Level:  "info",
			Format: "text",
			Output: "stdout",
		}
		logger := NewLogger(config)

		// Use the logger to prevent optimization
		if logger == nil {
			b.Fatal("logger is nil")
		}
	}
}

// BenchmarkHelperChaining benchmarks chaining multiple helpers
func BenchmarkHelperChaining(b *testing.B) {
	handler := slog.NewTextHandler(discardWriter{}, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	baseLogger := slog.New(handler)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logger := WithModule(baseLogger, "parser")
		logger = WithFields(logger, slog.String("file", "test.go"))
		logger = WithFields(logger, slog.Int("line", 42))
		logger.Info("chained logging")
	}
}

// BenchmarkComparisonTextVsJSON compares text and JSON format performance
func BenchmarkComparisonTextVsJSON(b *testing.B) {
	b.Run("Text", func(b *testing.B) {
		handler := slog.NewTextHandler(discardWriter{}, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		})
		logger := slog.New(handler)

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			logger.Info("benchmark message",
				slog.String("key1", "value1"),
				slog.String("key2", "value2"),
				slog.Int("count", i),
			)
		}
	})

	b.Run("JSON", func(b *testing.B) {
		handler := slog.NewJSONHandler(discardWriter{}, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		})
		logger := slog.New(handler)

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			logger.Info("benchmark message",
				slog.String("key1", "value1"),
				slog.String("key2", "value2"),
				slog.Int("count", i),
			)
		}
	})
}

// BenchmarkWriterPerformance compares different output targets
func BenchmarkWriterPerformance(b *testing.B) {
	b.Run("Discard", func(b *testing.B) {
		handler := slog.NewTextHandler(discardWriter{}, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		})
		logger := slog.New(handler)

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			logger.Info("test message", slog.Int("count", i))
		}
	})

	b.Run("Buffer", func(b *testing.B) {
		buf := &bytes.Buffer{}
		handler := slog.NewTextHandler(buf, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		})
		logger := slog.New(handler)

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			logger.Info("test message", slog.Int("count", i))
			if buf.Len() > 10000 {
				buf.Reset()
			}
		}
	})
}
