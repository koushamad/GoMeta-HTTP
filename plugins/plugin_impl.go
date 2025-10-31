// Package plugins provides the plugin interface implementations for GoMeta.
package plugins

import (
	"context"
	"fmt"
	"net/rpc"

	"github.com/hashicorp/go-plugin"
	"github.com/kousha/gometa/plugins/proto"
	"google.golang.org/grpc"
)

// GoMetaPlugin is the base plugin implementation
type GoMetaPlugin struct {
	plugin.Plugin
	Impl ExtendedPlugin
}

// Server returns the RPC server implementation
func (p *GoMetaPlugin) Server(*plugin.MuxBroker) (interface{}, error) {
	return &GoMetaRPCServer{Impl: p.Impl}, nil
}

// Client returns the RPC client implementation
func (p *GoMetaPlugin) Client(b *plugin.MuxBroker, c *rpc.Client) (interface{}, error) {
	return &GoMetaRPCClient{client: c}, nil
}

// GoMetaGRPCPlugin is the gRPC plugin implementation
type GoMetaGRPCPlugin struct {
	plugin.GRPCPlugin
	Impl ExtendedPlugin
}

// GRPCServer registers the gRPC server implementation
func (p *GoMetaGRPCPlugin) GRPCServer(broker *plugin.GRPCBroker, s *grpc.Server) error {
	// Use the existing gRPC implementation from rpc_grpc.go
	proto.RegisterPluginServer(s, NewGRPCPluginServer(broker, p.Impl))
	return nil
}

// GRPCClient returns the gRPC client implementation
func (p *GoMetaGRPCPlugin) GRPCClient(ctx context.Context, broker *plugin.GRPCBroker, c *grpc.ClientConn) (interface{}, error) {
	return NewGRPCPluginClient(c, broker), nil
}

// GoMetaRPCServer is the RPC server implementation
type GoMetaRPCServer struct {
	Impl ExtendedPlugin
}

// Initialize handles the RPC call for Initialize
func (s *GoMetaRPCServer) Initialize(args *InitializeArgs, resp *InitializeResponse) error {
	err := s.Impl.Initialize(context.Background(), args.Config)
	if err != nil {
		resp.Error = err.Error()
	}
	return nil
}

// Execute handles the RPC call for Execute
func (s *GoMetaRPCServer) Execute(args *ExecuteArgs, resp *ExecuteResponse) error {
	result, err := s.Impl.Execute(context.Background(), args.Input)
	if err != nil {
		resp.Error = err.Error()
	} else {
		resp.Output = result
	}
	return nil
}

// GoMetaRPCClient is the RPC client implementation
type GoMetaRPCClient struct {
	client *rpc.Client
}

// Initialize calls the plugin's Initialize method via RPC
func (c *GoMetaRPCClient) Initialize(ctx context.Context, config PluginConfig) error {
	args := &InitializeArgs{Config: config}
	resp := &InitializeResponse{}
	err := c.client.Call("Plugin.Initialize", args, resp)
	if err != nil {
		return err
	}
	if resp.Error != "" {
		return fmt.Errorf("%s", resp.Error)
	}
	return nil
}

// Execute calls the plugin's Execute method via RPC
func (c *GoMetaRPCClient) Execute(ctx context.Context, input interface{}) (interface{}, error) {
	args := &ExecuteArgs{Input: input}
	resp := &ExecuteResponse{}
	err := c.client.Call("Plugin.Execute", args, resp)
	if err != nil {
		return nil, err
	}
	if resp.Error != "" {
		return nil, fmt.Errorf("%s", resp.Error)
	}
	return resp.Output, nil
}

// InitializeResponse represents the response from Initialize RPC call
type InitializeResponse struct {
	Error string
}
