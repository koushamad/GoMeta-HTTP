// Package plugins provides gRPC implementation for plugin communication
package plugins

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/hashicorp/go-plugin"
	"github.com/kousha/gometa/internal/observability"
	"github.com/kousha/gometa/plugins/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/connectivity"
	"google.golang.org/grpc/status"
)

// GRPCPluginClient implements the ExtendedPlugin interface using gRPC
type GRPCPluginClient struct {
	broker           *plugin.GRPCBroker
	client           proto.PluginClient
	conn             *grpc.ClientConn
	metricsCollector *observability.MetricsCollector
	enableMetrics    bool
	pluginName       string
}

// NewGRPCPluginClient creates a new gRPC client for plugin communication
func NewGRPCPluginClient(conn *grpc.ClientConn, broker *plugin.GRPCBroker) *GRPCPluginClient {
	c := &GRPCPluginClient{
		broker:           broker,
		client:           proto.NewPluginClient(conn),
		conn:             conn,
		metricsCollector: observability.NewMetricsCollector(),
		enableMetrics:    true,
	}
	// Get plugin name from the Name() method
	c.pluginName = c.Name()
	if c.pluginName == "" {
		c.pluginName = "unknown"
	}
	return c
}

// Name returns the plugin name via gRPC
func (c *GRPCPluginClient) Name() string {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := c.client.GetName(ctx, &proto.Empty{})
	if err != nil {
		return ""
	}
	return resp.Value
}

// Version returns the plugin version via gRPC
func (c *GRPCPluginClient) Version() string {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := c.client.GetVersion(ctx, &proto.Empty{})
	if err != nil {
		return ""
	}
	return resp.Value
}

// Capabilities returns the plugin capabilities via gRPC
func (c *GRPCPluginClient) Capabilities() []string {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := c.client.GetCapabilities(ctx, &proto.Empty{})
	if err != nil {
		return nil
	}
	return resp.Values
}

// Dependencies returns the plugin dependencies via gRPC
func (c *GRPCPluginClient) Dependencies() []string {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := c.client.GetDependencies(ctx, &proto.Empty{})
	if err != nil {
		return nil
	}
	return resp.Values
}

// Initialize initializes the plugin via gRPC
func (c *GRPCPluginClient) Initialize(ctx context.Context, config PluginConfig) error {
	// Record start time for metrics
	startTime := time.Now()

	timeout := 30 * time.Second
	if deadline, ok := ctx.Deadline(); ok {
		timeout = time.Until(deadline)
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	req := &proto.InitializeRequest{
		Config: &proto.PluginConfig{
			Name:     config.Name,
			Version:  config.Version,
			Settings:  config.Settings,
			Enabled:  config.Enabled,
			Priority: int32(config.Priority),
		},
		Metadata: config.Metadata,
	}

	resp, err := c.client.Initialize(ctx, req)

	// Record metrics
	duration := time.Since(startTime)
	if err != nil {
		c.recordPluginMetrics("initialize", duration, false)
		return fmt.Errorf("gRPC initialize failed: %w", err)
	}

	if !resp.Success {
		c.recordPluginMetrics("initialize", duration, false)
		return fmt.Errorf("plugin initialization failed: %s", resp.Error)
	}

	c.recordPluginMetrics("initialize", duration, true)
	return nil
}

// Execute executes the plugin via gRPC
func (c *GRPCPluginClient) Execute(ctx context.Context, input interface{}) (interface{}, error) {
	// Record start time for metrics
	startTime := time.Now()

	// Serialize input
	inputBytes, err := serializeInput(input)
	if err != nil {
		duration := time.Since(startTime)
		c.recordPluginMetrics("execute", duration, false)
		return nil, fmt.Errorf("failed to serialize input: %w", err)
	}

	timeout := 60 * time.Second
	if deadline, ok := ctx.Deadline(); ok {
		timeout = time.Until(deadline)
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	req := &proto.ExecuteRequest{
		Input:          inputBytes,
		TimeoutSeconds: int32(timeout.Seconds()),
		Metadata:       extractMetadata(ctx),
	}

	resp, err := c.client.Execute(ctx, req)

	// Record metrics on gRPC error
	duration := time.Since(startTime)
	if err != nil {
		c.recordPluginMetrics("execute", duration, false)
		return nil, fmt.Errorf("gRPC execute failed: %w", err)
	}

	if !resp.Success {
		c.recordPluginMetrics("execute", duration, false)
		return nil, fmt.Errorf("plugin execution failed: %s", resp.Error)
	}

	// Deserialize output
	output, err := deserializeOutput(resp.Output)
	if err != nil {
		c.recordPluginMetrics("execute", duration, false)
		return nil, fmt.Errorf("failed to deserialize output: %w", err)
	}

	c.recordPluginMetrics("execute", duration, true)
	return output, nil
}

// Cleanup cleans up the plugin via gRPC
func (c *GRPCPluginClient) Cleanup(ctx context.Context) error {
	timeout := 30 * time.Second
	if deadline, ok := ctx.Deadline(); ok {
		timeout = time.Until(deadline)
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	resp, err := c.client.Cleanup(ctx, &proto.Empty{})
	if err != nil {
		return fmt.Errorf("gRPC cleanup failed: %w", err)
	}

	if !resp.Success {
		return fmt.Errorf("plugin cleanup failed: %s", resp.Error)
	}

	return nil
}

// HealthCheck performs a health check via gRPC
func (c *GRPCPluginClient) HealthCheck(ctx context.Context) error {
	timeout := 10 * time.Second
	if deadline, ok := ctx.Deadline(); ok {
		timeout = time.Until(deadline)
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	resp, err := c.client.HealthCheck(ctx, &proto.Empty{})
	if err != nil {
		return fmt.Errorf("gRPC health check failed: %w", err)
	}

	if !resp.Healthy {
		return fmt.Errorf("plugin unhealthy: %s", resp.Message)
	}

	return nil
}

// Status returns the plugin status via gRPC
func (c *GRPCPluginClient) Status() PluginStatus {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := c.client.GetStatus(ctx, &proto.Empty{})
	if err != nil {
		return PluginStatus{
			Healthy: false,
			Message: fmt.Sprintf("gRPC status failed: %v", err),
		}
	}

	metrics := make(map[string]interface{})
	for k, v := range resp.Metrics {
		metrics[k] = v
	}

	return PluginStatus{
		State:                 resp.State,
		Healthy:               resp.Healthy,
		Message:               resp.Message,
		Metrics:               metrics,
		UptimeSeconds:         resp.UptimeSeconds,
		LastActivityTimestamp: time.Unix(resp.LastActivityTimestamp, 0),
	}
}

// ValidateConfig validates the plugin configuration via gRPC
func (c *GRPCPluginClient) ValidateConfig(config PluginConfig) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	req := &proto.ValidateConfigRequest{
		Config: &proto.PluginConfig{
			Name:     config.Name,
			Version:  config.Version,
			Settings: config.Settings,
			Enabled:  config.Enabled,
			Priority: int32(config.Priority),
		},
	}

	resp, err := c.client.ValidateConfig(ctx, req)
	if err != nil {
		return fmt.Errorf("gRPC validate config failed: %w", err)
	}

	if !resp.Valid {
		var errMsgs []string
		for _, e := range resp.Errors {
			errMsgs = append(errMsgs, fmt.Sprintf("%s: %s", e.Field, e.Message))
		}
		return fmt.Errorf("config validation failed: %v", errMsgs)
	}

	return nil
}

// GetConfigSchema returns the configuration schema via gRPC
func (c *GRPCPluginClient) GetConfigSchema() ConfigSchema {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := c.client.GetConfigSchema(ctx, &proto.Empty{})
	if err != nil {
		return ConfigSchema{}
	}

	fields := make([]FieldSchema, 0, len(resp.Fields))
	for _, f := range resp.Fields {
		fields = append(fields, FieldSchema{
			Name:          f.Name,
			Type:          f.Type,
			Description:   f.Description,
			DefaultValue:  f.DefaultValue,
			Required:      f.Required,
			AllowedValues: f.AllowedValues,
		})
	}

	return ConfigSchema{
		Description: resp.Description,
		Fields:      fields,
		Required:    resp.Required,
	}
}

// ConnectionState returns the current connection state
func (c *GRPCPluginClient) ConnectionState() connectivity.State {
	if c.conn != nil {
		return c.conn.GetState()
	}
	return connectivity.Shutdown
}

// WaitForReady waits for the connection to be ready
func (c *GRPCPluginClient) WaitForReady(ctx context.Context) error {
	if c.conn == nil {
		return fmt.Errorf("no connection available")
	}

	for {
		state := c.conn.GetState()
		if state == connectivity.Ready {
			return nil
		}
		if state == connectivity.Shutdown || state == connectivity.TransientFailure {
			return fmt.Errorf("connection in state: %v", state)
		}

		if !c.conn.WaitForStateChange(ctx, state) {
			return ctx.Err()
		}
	}
}

// GRPCPluginServer implements the proto.PluginServer interface
type GRPCPluginServer struct {
	proto.UnimplementedPluginServer
	broker *plugin.GRPCBroker
	impl   ExtendedPlugin
}

// NewGRPCServer creates a new gRPC server for plugin implementation
func NewGRPCPluginServer(broker *plugin.GRPCBroker, impl ExtendedPlugin) *GRPCPluginServer {
	return &GRPCPluginServer{
		broker: broker,
		impl:   impl,
	}
}

// GetName returns the plugin name
func (s *GRPCPluginServer) GetName(ctx context.Context, req *proto.Empty) (*proto.StringResponse, error) {
	return &proto.StringResponse{Value: s.impl.Name()}, nil
}

// GetVersion returns the plugin version
func (s *GRPCPluginServer) GetVersion(ctx context.Context, req *proto.Empty) (*proto.StringResponse, error) {
	return &proto.StringResponse{Value: s.impl.Version()}, nil
}

// GetCapabilities returns the plugin capabilities
func (s *GRPCPluginServer) GetCapabilities(ctx context.Context, req *proto.Empty) (*proto.StringListResponse, error) {
	return &proto.StringListResponse{Values: s.impl.Capabilities()}, nil
}

// GetDependencies returns the plugin dependencies
func (s *GRPCPluginServer) GetDependencies(ctx context.Context, req *proto.Empty) (*proto.StringListResponse, error) {
	return &proto.StringListResponse{Values: s.impl.Dependencies()}, nil
}

// Initialize initializes the plugin
func (s *GRPCPluginServer) Initialize(ctx context.Context, req *proto.InitializeRequest) (*proto.InitializeResponse, error) {
	config := PluginConfig{
		Name:     req.Config.Name,
		Version:  req.Config.Version,
		Settings: req.Config.Settings,
		Enabled:  req.Config.Enabled,
		Priority: int(req.Config.Priority),
		Metadata: req.Metadata,
	}

	err := s.impl.Initialize(ctx, config)
	if err != nil {
		return &proto.InitializeResponse{
			Success: false,
			Error:   err.Error(),
		}, nil
	}

	return &proto.InitializeResponse{
		Success:  true,
		Metadata: make(map[string]string),
	}, nil
}

// Execute executes the plugin
func (s *GRPCPluginServer) Execute(ctx context.Context, req *proto.ExecuteRequest) (*proto.ExecuteResponse, error) {
	start := time.Now()

	// Deserialize input
	input, err := deserializeOutput(req.Input)
	if err != nil {
		return &proto.ExecuteResponse{
			Success: false,
			Error:   fmt.Sprintf("failed to deserialize input: %v", err),
		}, nil
	}

	// Execute with timeout
	execCtx := ctx
	if req.TimeoutSeconds > 0 {
		var cancel context.CancelFunc
		execCtx, cancel = context.WithTimeout(ctx, time.Duration(req.TimeoutSeconds)*time.Second)
		defer cancel()
	}

	output, err := s.impl.Execute(execCtx, input)
	if err != nil {
		return &proto.ExecuteResponse{
			Success: false,
			Error:   err.Error(),
		}, nil
	}

	// Serialize output
	outputBytes, err := serializeInput(output)
	if err != nil {
		return &proto.ExecuteResponse{
			Success: false,
			Error:   fmt.Sprintf("failed to serialize output: %v", err),
		}, nil
	}

	return &proto.ExecuteResponse{
		Success:         true,
		Output:          outputBytes,
		ExecutionTimeMs: time.Since(start).Milliseconds(),
		Metadata:        req.Metadata,
	}, nil
}

// Cleanup cleans up the plugin
func (s *GRPCPluginServer) Cleanup(ctx context.Context, req *proto.Empty) (*proto.CleanupResponse, error) {
	err := s.impl.Cleanup(ctx)
	if err != nil {
		return &proto.CleanupResponse{
			Success: false,
			Error:   err.Error(),
		}, nil
	}

	return &proto.CleanupResponse{
		Success: true,
	}, nil
}

// HealthCheck performs a health check
func (s *GRPCPluginServer) HealthCheck(ctx context.Context, req *proto.Empty) (*proto.HealthCheckResponse, error) {
	err := s.impl.HealthCheck(ctx)
	if err != nil {
		return &proto.HealthCheckResponse{
			Healthy: false,
			Message: err.Error(),
			Details: make(map[string]string),
		}, nil
	}

	return &proto.HealthCheckResponse{
		Healthy: true,
		Message: "Plugin is healthy",
		Details: make(map[string]string),
	}, nil
}

// GetStatus returns the plugin status
func (s *GRPCPluginServer) GetStatus(ctx context.Context, req *proto.Empty) (*proto.StatusResponse, error) {
	status := s.impl.Status()

	metrics := make(map[string]string)
	for k, v := range status.Metrics {
		metrics[k] = fmt.Sprintf("%v", v)
	}

	return &proto.StatusResponse{
		State:                 status.State,
		Healthy:               status.Healthy,
		Message:               status.Message,
		Metrics:               metrics,
		UptimeSeconds:         status.UptimeSeconds,
		LastActivityTimestamp: status.LastActivityTimestamp.Unix(),
	}, nil
}

// ValidateConfig validates the plugin configuration
func (s *GRPCPluginServer) ValidateConfig(ctx context.Context, req *proto.ValidateConfigRequest) (*proto.ValidateConfigResponse, error) {
	config := PluginConfig{
		Name:     req.Config.Name,
		Version:  req.Config.Version,
		Settings: req.Config.Settings,
		Enabled:  req.Config.Enabled,
		Priority: int(req.Config.Priority),
	}

	err := s.impl.ValidateConfig(config)
	if err != nil {
		// Parse validation errors
		return &proto.ValidateConfigResponse{
			Valid: false,
			Errors: []*proto.ValidationError{
				{
					Field:   "config",
					Message: err.Error(),
					Code:    "INVALID_CONFIG",
				},
			},
		}, nil
	}

	return &proto.ValidateConfigResponse{
		Valid:  true,
		Errors: nil,
	}, nil
}

// GetConfigSchema returns the configuration schema
func (s *GRPCPluginServer) GetConfigSchema(ctx context.Context, req *proto.Empty) (*proto.ConfigSchemaResponse, error) {
	schema := s.impl.GetConfigSchema()

	fields := make([]*proto.FieldSchema, 0, len(schema.Fields))
	for _, f := range schema.Fields {
		fields = append(fields, &proto.FieldSchema{
			Name:          f.Name,
			Type:          f.Type,
			Description:   f.Description,
			DefaultValue:  f.DefaultValue,
			Required:      f.Required,
			AllowedValues: f.AllowedValues,
		})
	}

	return &proto.ConfigSchemaResponse{
		Description: schema.Description,
		Fields:      fields,
		Required:    schema.Required,
	}, nil
}

// StreamExecute handles streaming execution requests
func (s *GRPCPluginServer) StreamExecute(stream proto.Plugin_StreamExecuteServer) error {
	for {
		req, err := stream.Recv()
		if err != nil {
			if err == grpc.ErrClientConnClosing {
				return nil
			}
			return status.Errorf(codes.Internal, "failed to receive request: %v", err)
		}

		// Process request
		input, err := deserializeOutput(req.Input)
		if err != nil {
			resp := &proto.ExecuteResponse{
				Success: false,
				Error:   fmt.Sprintf("failed to deserialize input: %v", err),
			}
			if err := stream.Send(resp); err != nil {
				return status.Errorf(codes.Internal, "failed to send response: %v", err)
			}
			continue
		}

		output, err := s.impl.Execute(stream.Context(), input)
		if err != nil {
			resp := &proto.ExecuteResponse{
				Success: false,
				Error:   err.Error(),
			}
			if err := stream.Send(resp); err != nil {
				return status.Errorf(codes.Internal, "failed to send response: %v", err)
			}
			continue
		}

		outputBytes, err := serializeInput(output)
		if err != nil {
			resp := &proto.ExecuteResponse{
				Success: false,
				Error:   fmt.Sprintf("failed to serialize output: %v", err),
			}
			if err := stream.Send(resp); err != nil {
				return status.Errorf(codes.Internal, "failed to send response: %v", err)
			}
			continue
		}

		resp := &proto.ExecuteResponse{
			Success:  true,
			Output:   outputBytes,
			Metadata: req.Metadata,
		}

		if err := stream.Send(resp); err != nil {
			return status.Errorf(codes.Internal, "failed to send response: %v", err)
		}
	}
}

// StreamEvents handles event streaming
func (s *GRPCPluginServer) StreamEvents(req *proto.EventStreamRequest, stream proto.Plugin_StreamEventsServer) error {
	// This would typically connect to an event bus and stream events
	// For now, we'll just send a placeholder implementation
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-stream.Context().Done():
			return nil
		case <-ticker.C:
			event := &proto.Event{
				Type:      "heartbeat",
				Data:      []byte("{}"),
				Timestamp: time.Now().Unix(),
				Metadata:  make(map[string]string),
			}
			if err := stream.Send(event); err != nil {
				return status.Errorf(codes.Internal, "failed to send event: %v", err)
			}
		}
	}
}

// PluginGRPC implements the plugin.GRPCPlugin interface
type PluginGRPC struct {
	plugin.Plugin
	Impl ExtendedPlugin
}

// GRPCServer returns the gRPC server for this plugin
func (p *PluginGRPC) GRPCServer(broker *plugin.GRPCBroker, s *grpc.Server) error {
	proto.RegisterPluginServer(s, NewGRPCPluginServer(broker, p.Impl))
	return nil
}

// GRPCClient returns the gRPC client for this plugin
func (p *PluginGRPC) GRPCClient(ctx context.Context, broker *plugin.GRPCBroker, c *grpc.ClientConn) (interface{}, error) {
	return NewGRPCPluginClient(c, broker), nil
}

// ConnectionPool manages a pool of gRPC connections
type ConnectionPool struct {
	mu          sync.RWMutex
	connections map[string]*pooledConnection
	maxSize     int
	maxIdle     time.Duration
}

type pooledConnection struct {
	conn     *grpc.ClientConn
	client   *GRPCPluginClient
	lastUsed time.Time
	inUse    bool
}

// NewConnectionPool creates a new connection pool
func NewConnectionPool(maxSize int, maxIdle time.Duration) *ConnectionPool {
	pool := &ConnectionPool{
		connections: make(map[string]*pooledConnection),
		maxSize:     maxSize,
		maxIdle:     maxIdle,
	}

	// Start cleanup goroutine
	go pool.cleanupLoop()

	return pool
}

// Get retrieves or creates a connection from the pool
func (p *ConnectionPool) Get(address string, opts ...grpc.DialOption) (*GRPCPluginClient, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	// Check for existing connection
	if pc, exists := p.connections[address]; exists && !pc.inUse {
		pc.inUse = true
		pc.lastUsed = time.Now()
		return pc.client, nil
	}

	// Check pool size
	if len(p.connections) >= p.maxSize {
		return nil, fmt.Errorf("connection pool at maximum capacity (%d)", p.maxSize)
	}

	// Create new connection
	conn, err := grpc.Dial(address, opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to dial %s: %w", address, err)
	}

	client := NewGRPCPluginClient(conn, nil)
	pc := &pooledConnection{
		conn:     conn,
		client:   client,
		lastUsed: time.Now(),
		inUse:    true,
	}

	p.connections[address] = pc
	return client, nil
}

// Release returns a connection to the pool
func (p *ConnectionPool) Release(address string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if pc, exists := p.connections[address]; exists {
		pc.inUse = false
		pc.lastUsed = time.Now()
	}
}

// Close closes a specific connection
func (p *ConnectionPool) Close(address string) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if pc, exists := p.connections[address]; exists {
		err := pc.conn.Close()
		delete(p.connections, address)
		return err
	}
	return nil
}

// CloseAll closes all connections in the pool
func (p *ConnectionPool) CloseAll() {
	p.mu.Lock()
	defer p.mu.Unlock()

	for address, pc := range p.connections {
		_ = pc.conn.Close() // Best effort close
		delete(p.connections, address)
	}
}

// cleanupLoop periodically removes idle connections
func (p *ConnectionPool) cleanupLoop() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		p.cleanupIdleConnections()
	}
}

// cleanupIdleConnections removes connections that have been idle too long
func (p *ConnectionPool) cleanupIdleConnections() {
	p.mu.Lock()
	defer p.mu.Unlock()

	now := time.Now()
	for address, pc := range p.connections {
		if !pc.inUse && now.Sub(pc.lastUsed) > p.maxIdle {
			_ = pc.conn.Close() // Best effort close
			delete(p.connections, address)
		}
	}
}

// Size returns the current size of the pool
func (p *ConnectionPool) Size() int {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return len(p.connections)
}

// ActiveConnections returns the number of active connections
func (p *ConnectionPool) ActiveConnections() int {
	p.mu.RLock()
	defer p.mu.RUnlock()

	active := 0
	for _, pc := range p.connections {
		if pc.inUse {
			active++
		}
	}
	return active
}
// SetMetricsCollector sets a custom metrics collector for the plugin client.
//
// This allows using a shared metrics collector across multiple plugin clients
// or providing a pre-configured collector.
//
// Parameters:
//   - collector: Custom metrics collector (nil to disable metrics)
//
// Example:
//
//	collector := observability.NewMetricsCollector()
//	client.SetMetricsCollector(collector)
func (c *GRPCPluginClient) SetMetricsCollector(collector *observability.MetricsCollector) {
	c.metricsCollector = collector
	c.enableMetrics = (collector != nil)
}

// GetMetricsCollector returns the current metrics collector.
//
// Returns:
//   - *observability.MetricsCollector: Current collector (nil if metrics disabled)
//
// Example:
//
//	collector := client.GetMetricsCollector()
//	allMetrics := collector.GetAllMetrics()
func (c *GRPCPluginClient) GetMetricsCollector() *observability.MetricsCollector {
	return c.metricsCollector
}

// recordPluginMetrics records plugin call metrics to the metrics collector.
//
// This method records comprehensive metrics for plugin calls:
//   - Counters: Total calls, successes, failures
//   - Histograms: Call duration
//   - Labels: Plugin name and operation type for dimensional filtering
//
// Metrics are only recorded if metrics collection is enabled and a collector is configured.
//
// Metrics Format:
//   - plugin.calls.total{plugin="name",operation="initialize|execute"} - Total call count
//   - plugin.calls.success{plugin="name",operation="initialize|execute"} - Successful call count
//   - plugin.calls.failure{plugin="name",operation="initialize|execute"} - Failed call count
//   - plugin.duration{plugin="name",operation="initialize|execute"} - Call duration (histogram)
//
// Parameters:
//   - operation: Operation type ("initialize" or "execute")
//   - duration: Call duration
//   - success: Whether the call completed successfully
//
// Example:
//
//	c.recordPluginMetrics("execute", duration, true)
func (c *GRPCPluginClient) recordPluginMetrics(operation string, duration time.Duration, success bool) {
	// Skip if metrics disabled
	if !c.enableMetrics || c.metricsCollector == nil {
		return
	}

	// Set labels for this plugin call
	labels := map[string]string{
		"plugin":    c.pluginName,
		"operation": operation,
	}

	// Record total calls counter
	c.metricsCollector.IncrementCounter("plugin.calls.total", 1)
	c.metricsCollector.SetLabels("plugin.calls.total", labels)

	// Record success or failure counter
	if success {
		c.metricsCollector.IncrementCounter("plugin.calls.success", 1)
		c.metricsCollector.SetLabels("plugin.calls.success", labels)
	} else {
		c.metricsCollector.IncrementCounter("plugin.calls.failure", 1)
		c.metricsCollector.SetLabels("plugin.calls.failure", labels)
	}

	// Record duration histogram (in milliseconds)
	c.metricsCollector.RecordHistogram("plugin.duration", float64(duration.Milliseconds()))
	c.metricsCollector.SetLabels("plugin.duration", labels)
}
