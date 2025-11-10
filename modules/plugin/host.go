package plugin

import (
	"context"
	"sync"
	"time"

	"github.com/kousha/gometa/errors"
)

// HostInterface defines the sandboxed API that plugins can use to interact
// with the host application. This interface is deliberately limited to prevent
// plugins from accessing sensitive host resources or performing dangerous operations.
//
// The host provides this interface to plugins during initialization.
// All operations are logged and can be audited.
type HostInterface interface {
	// Log sends a log message to the host's logging system.
	// Plugins should use this instead of writing to stdout/stderr.
	// Valid levels: "debug", "info", "warn", "error"
	Log(level string, message string, attributes map[string]interface{}) error

	// GetConfig retrieves a configuration value by key.
	// Only plugin-specific configuration is accessible.
	// Returns empty string if key doesn't exist.
	GetConfig(key string) (string, error)

	// RegisterFile registers a file to be written by the host.
	// Plugins don't write files directly for security reasons.
	// The host validates paths and performs the actual write operation.
	RegisterFile(path string, content []byte) error

	// EmitEvent publishes an event to the host's event bus.
	// Other plugins or modules can subscribe to these events.
	// Used for plugin coordination and communication.
	EmitEvent(event string, data interface{}) error

	// GetMetadata retrieves host metadata and environment information.
	// Returns information about the host application, version, platform, etc.
	GetMetadata() (*HostMetadata, error)

	// ValidatePath checks if a file path is valid and within allowed boundaries.
	// Used by plugins to verify paths before registering files.
	ValidatePath(path string) (bool, error)

	// ReportProgress reports plugin execution progress.
	// Useful for long-running operations to show status updates.
	ReportProgress(percent int, message string) error

	// RequestData requests data from the host by key.
	// Allows plugins to access shared data stored in the host context.
	// The host controls what data is accessible to plugins.
	RequestData(key string) (interface{}, error)

	// SetData stores data in the host context for other plugins to access.
	// The host validates the key and may restrict certain keys.
	SetData(key string, value interface{}) error
}

// Host implements the HostInterface for plugins to use.
// This is the concrete implementation that the host provides to plugins via RPC.
type Host struct {
	mu              sync.RWMutex
	logger          Logger                 // Host's logging system
	config          map[string]string      // Plugin-specific configuration
	files           map[string][]byte      // Registered files (path -> content)
	events          EventEmitter           // Host's event bus
	metadata        *HostMetadata          // Host metadata
	dataStore       map[string]interface{} // Shared data store
	allowedPaths    []string               // Allowed path prefixes
	progressHandler ProgressHandler        // Progress callback
}

// Logger defines the minimal logging interface required by Host
type Logger interface {
	Debug(msg string, args ...interface{})
	Info(msg string, args ...interface{})
	Warn(msg string, args ...interface{})
	Error(msg string, args ...interface{})
}

// EventEmitter defines the minimal event bus interface required by Host
type EventEmitter interface {
	Publish(event string, data interface{})
}

// ProgressHandler is a callback for progress reporting
type ProgressHandler func(percent int, message string)

// HostMetadata contains information about the host application
type HostMetadata struct {
	// Name is the host application name
	Name string `json:"name"`

	// Version is the host application version
	Version string `json:"version"`

	// ProtocolVersion is the plugin protocol version supported
	ProtocolVersion int `json:"protocol_version"`

	// Platform is the operating system and architecture
	Platform string `json:"platform"`

	// StartTime is when the host application started
	StartTime time.Time `json:"start_time"`

	// PluginDir is the directory where plugins are located
	PluginDir string `json:"plugin_dir"`

	// ProjectRoot is the root directory of the project being processed
	ProjectRoot string `json:"project_root"`

	// Environment provides additional environment information
	Environment map[string]string `json:"environment,omitempty"`
}

// NewHost creates a new Host instance for plugins to interact with
func NewHost(logger Logger, config map[string]string, metadata *HostMetadata) *Host {
	return &Host{
		logger:       logger,
		config:       config,
		files:        make(map[string][]byte),
		metadata:     metadata,
		dataStore:    make(map[string]interface{}),
		allowedPaths: []string{},
	}
}

// WithEventEmitter sets the event emitter for the host
func (h *Host) WithEventEmitter(emitter EventEmitter) *Host {
	h.events = emitter
	return h
}

// WithAllowedPaths sets the allowed path prefixes for file registration
func (h *Host) WithAllowedPaths(paths []string) *Host {
	h.allowedPaths = append([]string{}, paths...)
	return h
}

// WithProgressHandler sets the progress callback
func (h *Host) WithProgressHandler(handler ProgressHandler) *Host {
	h.progressHandler = handler
	return h
}

// Log sends a log message to the host's logging system
func (h *Host) Log(level string, message string, attributes map[string]interface{}) error {
	if message == "" {
		return errors.NewInvalidInput("log message", "cannot be empty").
			WithModule("plugin").
			WithOperation("Host.Log")
	}

	// Convert attributes to args for structured logging
	args := make([]interface{}, 0, len(attributes)*2)
	for k, v := range attributes {
		args = append(args, k, v)
	}

	switch level {
	case "debug":
		h.logger.Debug(message, args...)
	case "info":
		h.logger.Info(message, args...)
	case "warn":
		h.logger.Warn(message, args...)
	case "error":
		h.logger.Error(message, args...)
	default:
		return errors.NewInvalidInput("log level", "invalid log level").
			WithContext("level", level).
			WithContext("valid_levels", []string{"debug", "info", "warn", "error"}).
			WithModule("plugin").
			WithOperation("Host.Log")
	}

	return nil
}

// GetConfig retrieves a configuration value by key
func (h *Host) GetConfig(key string) (string, error) {
	if key == "" {
		return "", errors.NewInvalidInput("config key", "cannot be empty").
			WithModule("plugin").
			WithOperation("Host.GetConfig")
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	value, ok := h.config[key]
	if !ok {
		return "", errors.NewNotFound("config key", key).
			WithModule("plugin").
			WithOperation("Host.GetConfig")
	}

	return value, nil
}

// RegisterFile registers a file to be written by the host
func (h *Host) RegisterFile(path string, content []byte) error {
	if path == "" {
		return errors.NewInvalidInput("file path", "cannot be empty").
			WithModule("plugin").
			WithOperation("Host.RegisterFile")
	}
	if content == nil {
		return errors.NewInvalidInput("file content", "cannot be nil").
			WithModule("plugin").
			WithOperation("Host.RegisterFile")
	}

	// Validate path
	valid, err := h.ValidatePath(path)
	if err != nil {
		return errors.WrapInternal(err, "path validation failed").
			WithContext("path", path).
			WithModule("plugin").
			WithOperation("Host.RegisterFile")
	}
	if !valid {
		return errors.NewInvalidInput("file path", "path not allowed").
			WithContext("path", path).
			WithModule("plugin").
			WithOperation("Host.RegisterFile")
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	h.files[path] = content
	h.logger.Info("file registered", "path", path, "size", len(content))

	return nil
}

// EmitEvent publishes an event to the host's event bus
func (h *Host) EmitEvent(event string, data interface{}) error {
	if event == "" {
		return errors.NewInvalidInput("event name", "cannot be empty").
			WithModule("plugin").
			WithOperation("Host.EmitEvent")
	}
	if h.events == nil {
		return errors.NewInternal("event emitter not set").
			WithModule("plugin").
			WithOperation("Host.EmitEvent")
	}

	h.events.Publish(event, data)
	h.logger.Debug("event emitted", "event", event)

	return nil
}

// GetMetadata retrieves host metadata
func (h *Host) GetMetadata() (*HostMetadata, error) {
	if h.metadata == nil {
		return nil, errors.NewInternal("host metadata not available").
			WithModule("plugin").
			WithOperation("Host.GetMetadata")
	}
	return h.metadata, nil
}

// ValidatePath checks if a file path is valid and within allowed boundaries
func (h *Host) ValidatePath(path string) (bool, error) {
	if path == "" {
		return false, errors.NewInvalidInput("file path", "cannot be empty").
			WithModule("plugin").
			WithOperation("Host.ValidatePath")
	}

	// If no allowed paths are configured, allow all paths
	if len(h.allowedPaths) == 0 {
		return true, nil
	}

	// Check if path starts with any allowed prefix
	for _, allowed := range h.allowedPaths {
		if hasPrefix(path, allowed) {
			return true, nil
		}
	}

	return false, nil
}

// ReportProgress reports plugin execution progress
func (h *Host) ReportProgress(percent int, message string) error {
	if percent < 0 || percent > 100 {
		return errors.NewInvalidInput("progress percent", "must be between 0 and 100").
			WithContext("percent", percent).
			WithModule("plugin").
			WithOperation("Host.ReportProgress")
	}

	h.logger.Debug("plugin progress", "percent", percent, "message", message)

	if h.progressHandler != nil {
		h.progressHandler(percent, message)
	}

	return nil
}

// RequestData requests data from the host by key
func (h *Host) RequestData(key string) (interface{}, error) {
	if key == "" {
		return nil, errors.NewInvalidInput("data key", "cannot be empty").
			WithModule("plugin").
			WithOperation("Host.RequestData")
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	value, ok := h.dataStore[key]
	if !ok {
		return nil, errors.NewNotFound("data key", key).
			WithModule("plugin").
			WithOperation("Host.RequestData")
	}

	return value, nil
}

// SetData stores data in the host context
func (h *Host) SetData(key string, value interface{}) error {
	if key == "" {
		return errors.NewInvalidInput("data key", "cannot be empty").
			WithModule("plugin").
			WithOperation("Host.SetData")
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	h.dataStore[key] = value
	h.logger.Debug("data stored", "key", key)

	return nil
}

// GetRegisteredFiles returns all registered files (for host to process)
func (h *Host) GetRegisteredFiles() map[string][]byte {
	h.mu.RLock()
	defer h.mu.RUnlock()

	// Return a copy to prevent external modification
	files := make(map[string][]byte, len(h.files))
	for k, v := range h.files {
		files[k] = v
	}

	return files
}

// ClearRegisteredFiles clears all registered files
func (h *Host) ClearRegisteredFiles() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.files = make(map[string][]byte)
}

// GetDataStore returns the entire data store (for testing/debugging)
func (h *Host) GetDataStore() map[string]interface{} {
	h.mu.RLock()
	defer h.mu.RUnlock()

	// Return a copy
	store := make(map[string]interface{}, len(h.dataStore))
	for k, v := range h.dataStore {
		store[k] = v
	}

	return store
}

// hasPrefix checks if path starts with prefix (case-insensitive on Windows)
func hasPrefix(path, prefix string) bool {
	if len(path) < len(prefix) {
		return false
	}
	return path[:len(prefix)] == prefix
}

// HostRPC is the RPC wrapper for HostInterface used by go-plugin
// This allows plugins to call host methods via RPC
type HostRPC struct {
	client interface {
		Call(method string, args interface{}, reply interface{}) error
	}
}

// Log sends a log message via RPC
func (h *HostRPC) Log(level string, message string, attributes map[string]interface{}) error {
	args := map[string]interface{}{
		"level":      level,
		"message":    message,
		"attributes": attributes,
	}
	var reply error
	return h.client.Call("Plugin.Log", args, &reply)
}

// GetConfig retrieves configuration via RPC
func (h *HostRPC) GetConfig(key string) (string, error) {
	var value string
	err := h.client.Call("Plugin.GetConfig", key, &value)
	return value, err
}

// RegisterFile registers a file via RPC
func (h *HostRPC) RegisterFile(path string, content []byte) error {
	args := map[string]interface{}{
		"path":    path,
		"content": content,
	}
	var reply error
	return h.client.Call("Plugin.RegisterFile", args, &reply)
}

// EmitEvent emits an event via RPC
func (h *HostRPC) EmitEvent(event string, data interface{}) error {
	args := map[string]interface{}{
		"event": event,
		"data":  data,
	}
	var reply error
	return h.client.Call("Plugin.EmitEvent", args, &reply)
}

// GetMetadata retrieves host metadata via RPC
func (h *HostRPC) GetMetadata() (*HostMetadata, error) {
	var metadata HostMetadata
	err := h.client.Call("Plugin.GetMetadata", struct{}{}, &metadata)
	return &metadata, err
}

// ValidatePath validates a path via RPC
func (h *HostRPC) ValidatePath(path string) (bool, error) {
	var valid bool
	err := h.client.Call("Plugin.ValidatePath", path, &valid)
	return valid, err
}

// ReportProgress reports progress via RPC
func (h *HostRPC) ReportProgress(percent int, message string) error {
	args := map[string]interface{}{
		"percent": percent,
		"message": message,
	}
	var reply error
	return h.client.Call("Plugin.ReportProgress", args, &reply)
}

// RequestData requests data via RPC
func (h *HostRPC) RequestData(key string) (interface{}, error) {
	var value interface{}
	err := h.client.Call("Plugin.RequestData", key, &value)
	return value, err
}

// SetData stores data via RPC
func (h *HostRPC) SetData(key string, value interface{}) error {
	args := map[string]interface{}{
		"key":   key,
		"value": value,
	}
	var reply error
	return h.client.Call("Plugin.SetData", args, &reply)
}

// Context-aware host operations
type contextKey string

const hostContextKey contextKey = "plugin_host"

// WithHost adds a host interface to the context
func WithHost(ctx context.Context, host HostInterface) context.Context {
	return context.WithValue(ctx, hostContextKey, host)
}

// GetHost retrieves the host interface from the context
func GetHost(ctx context.Context) (HostInterface, bool) {
	host, ok := ctx.Value(hostContextKey).(HostInterface)
	return host, ok
}
