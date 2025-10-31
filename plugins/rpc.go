// Package plugins provides RPC implementation for plugin communication
package plugins

import (
	"context"
	"fmt"
	"net/rpc"

	"github.com/hashicorp/go-plugin"
)

// RPCClient is the client implementation for RPC-based plugins
type RPCClient struct {
	client *rpc.Client
}

// RPCServer is the server implementation for RPC-based plugins
type RPCServer struct {
	Impl ExtendedPlugin
}

// PluginRPC implements the plugin.Plugin interface for RPC communication
type PluginRPC struct {
	Impl ExtendedPlugin
}

// Server returns the RPC server for this plugin
func (p *PluginRPC) Server(*plugin.MuxBroker) (interface{}, error) {
	return &RPCServer{Impl: p.Impl}, nil
}

// Client returns the RPC client for this plugin
func (p *PluginRPC) Client(b *plugin.MuxBroker, c *rpc.Client) (interface{}, error) {
	return &RPCClient{client: c}, nil
}

// RPCClient method implementations

// Name returns the plugin name via RPC
func (c *RPCClient) Name() string {
	var resp string
	err := c.client.Call("Plugin.Name", new(interface{}), &resp)
	if err != nil {
		return ""
	}
	return resp
}

// Version returns the plugin version via RPC
func (c *RPCClient) Version() string {
	var resp string
	err := c.client.Call("Plugin.Version", new(interface{}), &resp)
	if err != nil {
		return ""
	}
	return resp
}

// Capabilities returns the plugin capabilities via RPC
func (c *RPCClient) Capabilities() []string {
	var resp []string
	err := c.client.Call("Plugin.Capabilities", new(interface{}), &resp)
	if err != nil {
		return nil
	}
	return resp
}

// Dependencies returns the plugin dependencies via RPC
func (c *RPCClient) Dependencies() []string {
	var resp []string
	err := c.client.Call("Plugin.Dependencies", new(interface{}), &resp)
	if err != nil {
		return nil
	}
	return resp
}

// InitializeArgs contains arguments for the Initialize RPC call
type InitializeArgs struct {
	Config PluginConfig
}

// Initialize initializes the plugin via RPC
func (c *RPCClient) Initialize(ctx context.Context, config PluginConfig) error {
	args := InitializeArgs{Config: config}
	var resp error
	return c.client.Call("Plugin.Initialize", args, &resp)
}

// ExecuteArgs contains arguments for the Execute RPC call
type ExecuteArgs struct {
	Input interface{}
}

// ExecuteResponse contains the response from the Execute RPC call
type ExecuteResponse struct {
	Output interface{}
	Error  string // Error as string for RPC marshaling
}

// Execute executes the plugin via RPC
func (c *RPCClient) Execute(ctx context.Context, input interface{}) (interface{}, error) {
	args := ExecuteArgs{Input: input}
	var resp ExecuteResponse
	err := c.client.Call("Plugin.Execute", args, &resp)
	if err != nil {
		return nil, err
	}
	if resp.Error != "" {
		return nil, fmt.Errorf("%s", resp.Error)
	}
	return resp.Output, nil
}

// Cleanup cleans up the plugin via RPC
func (c *RPCClient) Cleanup(ctx context.Context) error {
	var resp error
	return c.client.Call("Plugin.Cleanup", new(interface{}), &resp)
}

// HealthCheck performs a health check via RPC
func (c *RPCClient) HealthCheck(ctx context.Context) error {
	var resp error
	return c.client.Call("Plugin.HealthCheck", new(interface{}), &resp)
}

// Status returns the plugin status via RPC
func (c *RPCClient) Status() PluginStatus {
	var resp PluginStatus
	err := c.client.Call("Plugin.Status", new(interface{}), &resp)
	if err != nil {
		return PluginStatus{Healthy: false, Message: err.Error()}
	}
	return resp
}

// ValidateConfig validates the plugin configuration via RPC
func (c *RPCClient) ValidateConfig(config PluginConfig) error {
	var resp error
	return c.client.Call("Plugin.ValidateConfig", config, &resp)
}

// GetConfigSchema returns the configuration schema via RPC
func (c *RPCClient) GetConfigSchema() ConfigSchema {
	var resp ConfigSchema
	err := c.client.Call("Plugin.GetConfigSchema", new(interface{}), &resp)
	if err != nil {
		return ConfigSchema{}
	}
	return resp
}

// RPCServer method implementations

// Name returns the plugin name
func (s *RPCServer) Name(args interface{}, resp *string) error {
	*resp = s.Impl.Name()
	return nil
}

// Version returns the plugin version
func (s *RPCServer) Version(args interface{}, resp *string) error {
	*resp = s.Impl.Version()
	return nil
}

// Capabilities returns the plugin capabilities
func (s *RPCServer) Capabilities(args interface{}, resp *[]string) error {
	*resp = s.Impl.Capabilities()
	return nil
}

// Dependencies returns the plugin dependencies
func (s *RPCServer) Dependencies(args interface{}, resp *[]string) error {
	*resp = s.Impl.Dependencies()
	return nil
}

// Initialize initializes the plugin
func (s *RPCServer) Initialize(args InitializeArgs, resp *error) error {
	*resp = s.Impl.Initialize(context.Background(), args.Config)
	return nil
}

// Execute executes the plugin
func (s *RPCServer) Execute(args ExecuteArgs, resp *ExecuteResponse) error {
	output, err := s.Impl.Execute(context.Background(), args.Input)
	resp.Output = output
	if err != nil {
		resp.Error = err.Error()
	}
	return nil
}

// Cleanup cleans up the plugin
func (s *RPCServer) Cleanup(args interface{}, resp *error) error {
	*resp = s.Impl.Cleanup(context.Background())
	return nil
}

// HealthCheck performs a health check
func (s *RPCServer) HealthCheck(args interface{}, resp *error) error {
	*resp = s.Impl.HealthCheck(context.Background())
	return nil
}

// Status returns the plugin status
func (s *RPCServer) Status(args interface{}, resp *PluginStatus) error {
	*resp = s.Impl.Status()
	return nil
}

// ValidateConfig validates the plugin configuration
func (s *RPCServer) ValidateConfig(args PluginConfig, resp *error) error {
	*resp = s.Impl.ValidateConfig(args)
	return nil
}

// GetConfigSchema returns the configuration schema
func (s *RPCServer) GetConfigSchema(args interface{}, resp *ConfigSchema) error {
	*resp = s.Impl.GetConfigSchema()
	return nil
}

// GRPCClient is the gRPC client implementation (placeholder for future gRPC support)
type GRPCClient struct {
	// Will be implemented when gRPC support is added
}

// GRPCServer is the gRPC server implementation (placeholder for future gRPC support)
type GRPCServer struct {
	// Will be implemented when gRPC support is added
}
