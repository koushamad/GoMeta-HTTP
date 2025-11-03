//go:build ignore
// +build ignore

     File: logger.go
   1 package plugin
   2 
   3 import (
   4     "github.com/kousha/gometa/core"
   5     "fmt"
   6     "runtime"
   7     "strings"
   8     "time"
   9 
  10     "github.com/hashicorp/go-hclog"
  11     pluginmod "github.com/kousha/gometa/modules/plugin"
  12 )
  13 
  14 // Logger wraps the plugin context logger with additional functionality
  15 type Logger struct {
  16     logger hclog.Logger
  17     fields map[string]interface{}
  18 }
  19 
  20 // NewLogger creates a new logger from the plugin context
  21 func NewLogger(ctx *core.Context) *Logger {
  22     return &Logger{
  23         logger: ctx.Logger,
  24         fields: make(map[string]interface{}),
  25     }
  26 }
  27 
  28 // NewNamedLogger creates a new named logger
  29 func NewNamedLogger(ctx *core.Context, name string) *Logger {
  30     return &Logger{
  31         logger: ctx.Logger.Named(name),
  32         fields: make(map[string]interface{}),
  33     }
  34 }
  35 
  36 // WithField returns a new logger with an additional field
  37 func (l *Logger) WithField(key string, value interface{}) *Logger {
  38     newLogger := &Logger{
  39         logger: l.logger,
  40         fields: make(map[string]interface{}),
  41     }
  42     for k, v := range l.fields {
  43         newLogger.fields[k] = v
  44     }
  45     newLogger.fields[key] = value
  46     return newLogger
  47 }
  48 
  49 // WithFields returns a new logger with additional fields
  50 func (l *Logger) WithFields(fields map[string]interface{}) *Logger {
  51     newLogger := &Logger{
  52         logger: l.logger,
  53         fields: make(map[string]interface{}),
  54     }
  55     for k, v := range l.fields {
  56         newLogger.fields[k] = v
  57     }
  58     for k, v := range fields {
  59         newLogger.fields[k] = v
  60     }
  61     return newLogger
  62 }
  63 
  64 // formatArgs combines message fields with logger fields
  65 func (l *Logger) formatArgs(args ...interface{}) []interface{} {
  66     result := make([]interface{}, 0, len(args)+len(l.fields)*2)
  67     result = append(result, args...)
  68     for k, v := range l.fields {
  69         result = append(result, k, v)
  70     }
  71     return result
  72 }
  73 
  74 // Trace logs at trace level
  75 func (l *Logger) Trace(msg string, args ...interface{}) {
  76     l.logger.Trace(msg, l.formatArgs(args...)...)
  77 }
  78 
  79 // Debug logs at debug level
  80 func (l *Logger) Debug(msg string, args ...interface{}) {
  81     l.logger.Debug(msg, l.formatArgs(args...)...)
  82 }
  83 
  84 // Info logs at info level
  85 func (l *Logger) Info(msg string, args ...interface{}) {
  86     l.logger.Info(msg, l.formatArgs(args...)...)
  87 }
  88 
  89 // Warn logs at warning level
  90 func (l *Logger) Warn(msg string, args ...interface{}) {
  91     l.logger.Warn(msg, l.formatArgs(args...)...)
  92 }
  93 
  94 // Error logs at error level
  95 func (l *Logger) Error(msg string, args ...interface{}) {
  96     l.logger.Error(msg, l.formatArgs(args...)...)
  97 }
  98 
  99 // Fatal logs at fatal level and exits
 100 func (l *Logger) Fatal(msg string, args ...interface{}) {
 101     l.logger.Error(msg, l.formatArgs(args...)...)
 102     panic(fmt.Sprintf("Fatal error: %s", msg))
 103 }
 104 
 105 // IsTrace returns whether trace level is enabled
 106 func (l *Logger) IsTrace() bool {
 107     return l.logger.IsTrace()
 108 }
 109 
 110 // IsDebug returns whether debug level is enabled
 111 func (l *Logger) IsDebug() bool {
 112     return l.logger.IsDebug()
 113 }
 114 
 115 // IsInfo returns whether info level is enabled
 116 func (l *Logger) IsInfo() bool {
 117     return l.logger.IsInfo()
 118 }
 119 
 120 // IsWarn returns whether warn level is enabled
 121 func (l *Logger) IsWarn() bool {
 122     return l.logger.IsWarn()
 123 }
 124 
 125 // IsError returns whether error level is enabled
 126 func (l *Logger) IsError() bool {
 127     return l.logger.IsError()
 128 }
 129 
 130 // Named returns a new logger with a name
 131 func (l *Logger) Named(name string) *Logger {
 132     return &Logger{
 133         logger: l.logger.Named(name),
 134         fields: l.fields,
 135     }
 136 }
 137 
 138 // TrackTime tracks execution time for a function
 139 // Usage: defer TrackTime(logger, "operation")()
 140 func TrackTime(log *Logger, operation string) func() {
 141     start := time.Now()
 142     log.Debug("Starting operation", "operation", operation)
 143     return func() {
 144         duration := time.Since(start)
 145         log.Info("Operation completed",
 146             "operation", operation,
 147             "duration_ms", duration.Milliseconds(),
 148             "duration", duration.String(),
 149         )
 150     }
 151 }
 152 
 153 // LogError logs an error with context
 154 func LogError(log *Logger, err error, msg string, args ...interface{}) {
 155     allArgs := append([]interface{}{"error", err}, args...)
 156     log.Error(msg, allArgs...)
 157 }
 158 
 159 // LogPanic recovers from panic and logs it
 160 func LogPanic(log *Logger) {
 161     if r := recover(); r != nil {
 162         // Get stack trace
 163         stack := make([]byte, 4096)
 164         n := runtime.Stack(stack, false)
 165         stackStr := string(stack[:n])
 166 
 167         log.Error("Panic recovered",
 168             "panic", r,
 169             "stack", stackStr,
 170         )
 171     }
 172 }
 173 
 174 // PerformanceLogger tracks performance metrics
 175 type PerformanceLogger struct {
 176     logger    *Logger
 177     metrics   map[string]*PerformanceMetric
 178     startTime time.Time
 179 }
 180 
 181 // PerformanceMetric represents a performance measurement
 182 type PerformanceMetric struct {
 183     Name      string
 184     Count     int64
 185     TotalTime time.Duration
 186     MinTime   time.Duration
 187     MaxTime   time.Duration
 188     LastTime  time.Duration
 189 }
 190 
 191 // NewPerformanceLogger creates a new performance logger
 192 func NewPerformanceLogger(logger *Logger) *PerformanceLogger {
 193     return &PerformanceLogger{
 194         logger:    logger,
 195         metrics:   make(map[string]*PerformanceMetric),
 196         startTime: time.Now(),
 197     }
 198 }
 199 
 200 // Track tracks a performance metric
 201 func (p *PerformanceLogger) Track(name string, duration time.Duration) {
 202     metric, exists := p.metrics[name]
 203     if !exists {
 204         metric = &PerformanceMetric{
 205             Name:    name,
 206             MinTime: duration,
 207             MaxTime: duration,
 208         }
 209         p.metrics[name] = metric
 210     }
 211 
 212     metric.Count++
 213     metric.TotalTime += duration
 214     metric.LastTime = duration
 215 
 216     if duration < metric.MinTime {
 217         metric.MinTime = duration
 218     }
 219     if duration > metric.MaxTime {
 220         metric.MaxTime = duration
 221     }
 222 
 223     p.logger.Debug("Performance tracked",
 224         "metric", name,
 225         "duration_ms", duration.Milliseconds(),
 226         "count", metric.Count,
 227     )
 228 }
 229 
 230 // StartTimer starts a timer for a metric
 231 func (p *PerformanceLogger) StartTimer(name string) func() {
 232     start := time.Now()
 233     return func() {
 234         p.Track(name, time.Since(start))
 235     }
 236 }
 237 
 238 // LogSummary logs a summary of all metrics
 239 func (p *PerformanceLogger) LogSummary() {
 240     totalRuntime := time.Since(p.startTime)
 241 
 242     p.logger.Info("Performance Summary",
 243         "total_runtime", totalRuntime.String(),
 244         "metric_count", len(p.metrics),
 245     )
 246 
 247     for name, metric := range p.metrics {
 248         avgTime := time.Duration(0)
 249         if metric.Count > 0 {
 250             avgTime = metric.TotalTime / time.Duration(metric.Count)
 251         }
 252 
 253         p.logger.Info("Metric details",
 254             "metric", name,
 255             "count", metric.Count,
 256             "total_ms", metric.TotalTime.Milliseconds(),
 257             "avg_ms", avgTime.Milliseconds(),
 258             "min_ms", metric.MinTime.Milliseconds(),
 259             "max_ms", metric.MaxTime.Milliseconds(),
 260             "last_ms", metric.LastTime.Milliseconds(),
 261         )
 262     }
 263 }
 264 
 265 // Reset resets all metrics
 266 func (p *PerformanceLogger) Reset() {
 267     p.metrics = make(map[string]*PerformanceMetric)
 268     p.startTime = time.Now()
 269 }
 270 
 271 // StructuredLogger provides structured logging with context
 272 type StructuredLogger struct {
 273     logger  *Logger
 274     context map[string]interface{}
 275 }
 276 
 277 // NewStructuredLogger creates a new structured logger
 278 func NewStructuredLogger(logger *Logger) *StructuredLogger {
 279     return &StructuredLogger{
 280         logger:  logger,
 281         context: make(map[string]interface{}),
 282     }
 283 }
 284 
 285 // AddContext adds context that will be included in all log messages
 286 func (s *StructuredLogger) AddContext(key string, value interface{}) {
 287     s.context[key] = value
 288 }
 289 
 290 // RemoveContext removes context
 291 func (s *StructuredLogger) RemoveContext(key string) {
 292     delete(s.context, key)
 293 }
 294 
 295 // Log logs a message with the accumulated context
 296 func (s *StructuredLogger) Log(level string, msg string, fields map[string]interface{}) {
 297     // Merge context with provided fields
 298     allFields := make(map[string]interface{})
 299     for k, v := range s.context {
 300         allFields[k] = v
 301     }
 302     for k, v := range fields {
 303         allFields[k] = v
 304     }
 305 
 306     // Convert to args array
 307     args := make([]interface{}, 0, len(allFields)*2)
 308     for k, v := range allFields {
 309         args = append(args, k, v)
 310     }
 311 
 312     // Log at appropriate level
 313     switch strings.ToLower(level) {
 314     case "trace":
 315         s.logger.Trace(msg, args...)
 316     case "debug":
 317         s.logger.Debug(msg, args...)
 318     case "info":
 319         s.logger.Info(msg, args...)
 320     case "warn":
 321         s.logger.Warn(msg, args...)
 322     case "error":
 323         s.logger.Error(msg, args...)
 324     default:
 325         s.logger.Info(msg, args...)
 326     }
 327 }
 328 
 329 // LogLevel represents the logging level
 330 type LogLevel int
 331 
 332 const (
 333     // LogLevelTrace is the trace log level
 334     LogLevelTrace LogLevel = iota
 335     // LogLevelDebug is the debug log level
 336     LogLevelDebug
 337     // LogLevelInfo is the info log level
 338     LogLevelInfo
 339     // LogLevelWarn is the warning log level
 340     LogLevelWarn
 341     // LogLevelError is the error log level
 342     LogLevelError
 343     // LogLevelFatal is the fatal log level
 344     LogLevelFatal
 345 )
 346 
 347 // String returns the string representation of the log level
 348 func (l LogLevel) String() string {
 349     switch l {
 350     case LogLevelTrace:
 351         return "trace"
 352     case LogLevelDebug:
 353         return "debug"
 354     case LogLevelInfo:
 355         return "info"
 356     case LogLevelWarn:
 357         return "warn"
 358     case LogLevelError:
 359         return "error"
 360     case LogLevelFatal:
 361         return "fatal"
 362     default:
 363         return "unknown"
 364     }
 365 }
 366 
 367 // ParseLogLevel parses a log level from a string
 368 func ParseLogLevel(level string) LogLevel {
 369     switch strings.ToLower(level) {
 370     case "trace":
 371         return LogLevelTrace
 372     case "debug":
 373         return LogLevelDebug
 374     case "info":
 375         return LogLevelInfo
 376     case "warn", "warning":
 377         return LogLevelWarn
 378     case "error":
 379         return LogLevelError
 380     case "fatal":
 381         return LogLevelFatal
 382     default:
 383         return LogLevelInfo
 384     }
 385 }
 386 
 387 // SetLogLevel sets the global log level
 388 func SetLogLevel(logger hclog.Logger, level LogLevel) {
 389     switch level {
 390     case LogLevelTrace:
 391         logger.SetLevel(hclog.Trace)
 392     case LogLevelDebug:
 393         logger.SetLevel(hclog.Debug)
 394     case LogLevelInfo:
 395         logger.SetLevel(hclog.Info)
 396     case LogLevelWarn:
 397         logger.SetLevel(hclog.Warn)
 398     case LogLevelError:
 399         logger.SetLevel(hclog.Error)
 400     default:
 401         logger.SetLevel(hclog.Info)
 402     }
 403 }
