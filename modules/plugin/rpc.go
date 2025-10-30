package plugin

import (
	"context"
	"net/rpc"

	goplug "github.com/hashicorp/go-plugin"
)

// This file implements the RPC layer for plugin communication using
// hashicorp/go-plugin. It provides both client and server implementations
// that enable plugins to run in separate processes.

// HandshakeConfig is used by go-plugin for version negotiation
// Both host and plugin must use the same handshake configuration
var HandshakeConfig = goplug.HandshakeConfig{
	// ProtocolVersion must match between host and plugin
	ProtocolVersion: uint(CurrentProtocolVersion),

	// MagicCookieKey and MagicCookieValue provide additional validation
	// These must match exactly between host and plugin
	MagicCookieKey:   "GOMETA_PLUGIN",
	MagicCookieValue: "gometa_plugin_20251030",
}

// PluginMap defines the RPC plugins available for communication
// The host and plugin both use this map to establish communication
var PluginMap = map[string]goplug.Plugin{
	"gometa_plugin": &GoMetaPlugin{},
}

// GoMetaPlugin is the implementation of plugin.Plugin (from go-plugin)
// It defines how to create the RPC client and server
type GoMetaPlugin struct {
	// Impl is the concrete implementation of the Plugin interface
	// This is set on the plugin side
	Impl Plugin
}

// Server returns the RPC server implementation
// Called on the plugin side to serve the plugin via RPC
func (p *GoMetaPlugin) Server(*goplug.MuxBroker) (interface{}, error) {
	return &PluginRPCServer{Impl: p.Impl}, nil
}

// Client returns the RPC client implementation
// Called on the host side to create an RPC client for the plugin
func (p *GoMetaPlugin) Client(b *goplug.MuxBroker, c *rpc.Client) (interface{}, error) {
	return &PluginRPCClient{client: c}, nil
}

// --- RPC Server (Plugin Side) ---

// PluginRPCServer is the RPC server that exposes a Plugin implementation
// This runs in the plugin process and handles RPC calls from the host
type PluginRPCServer struct {
	// Impl is the actual plugin implementation
	Impl Plugin
}

// Init handles the Init RPC call
func (s *PluginRPCServer) Init(config *PluginConfig, resp *error) error {
	*resp = s.Impl.Init(config)
	return nil
}

// Execute handles the Execute RPC call
func (s *PluginRPCServer) Execute(input *PluginInput, output *PluginOutput) error {
	// Create a background context for the plugin execution
	// Context cannot be passed through gob encoding
	ctx := context.Background()

	result, err := s.Impl.Execute(ctx, input)
	if err != nil {
		// Return execution error
		*output = *CreateErrorOutputFromError(err, NewExecutionMetrics())
		return nil
	}
	*output = *result
	return nil
}

// Capabilities handles the Capabilities RPC call
func (s *PluginRPCServer) Capabilities(args interface{}, caps *PluginCapabilities) error {
	*caps = *s.Impl.Capabilities()
	return nil
}

// ProtocolVersion handles the ProtocolVersion RPC call
func (s *PluginRPCServer) ProtocolVersion(args interface{}, version *int) error {
	*version = s.Impl.ProtocolVersion()
	return nil
}

// Metadata handles the Metadata RPC call
func (s *PluginRPCServer) Metadata(args interface{}, metadata *PluginMetadata) error {
	*metadata = *s.Impl.Metadata()
	return nil
}

// Shutdown handles the Shutdown RPC call
func (s *PluginRPCServer) Shutdown(args interface{}, resp *error) error {
	*resp = s.Impl.Shutdown()
	return nil
}

// --- RPC Client (Host Side) ---

// PluginRPCClient is the RPC client that implements the Plugin interface
// This runs in the host process and makes RPC calls to the plugin
type PluginRPCClient struct {
	client *rpc.Client
}

// Init calls the plugin's Init method via RPC
func (c *PluginRPCClient) Init(config *PluginConfig) error {
	var resp error
	err := c.client.Call("Plugin.Init", config, &resp)
	if err != nil {
		return err
	}
	return resp
}

// Execute calls the plugin's Execute method via RPC
func (c *PluginRPCClient) Execute(ctx context.Context, input *PluginInput) (*PluginOutput, error) {
	// Note: Context is not passed through RPC, plugin will use background context
	// This is a limitation of gob encoding used by hashicorp/go-plugin
	var output PluginOutput
	err := c.client.Call("Plugin.Execute", input, &output)
	if err != nil {
		return nil, err
	}
	return &output, nil
}

// Capabilities calls the plugin's Capabilities method via RPC
func (c *PluginRPCClient) Capabilities() *PluginCapabilities {
	var caps PluginCapabilities
	err := c.client.Call("Plugin.Capabilities", struct{}{}, &caps)
	if err != nil {
		// Return empty capabilities on error
		return NewPluginCapabilities()
	}
	return &caps
}

// ProtocolVersion calls the plugin's ProtocolVersion method via RPC
func (c *PluginRPCClient) ProtocolVersion() int {
	var version int
	err := c.client.Call("Plugin.ProtocolVersion", struct{}{}, &version)
	if err != nil {
		// Return current protocol version on error
		return CurrentProtocolVersion
	}
	return version
}

// Metadata calls the plugin's Metadata method via RPC
func (c *PluginRPCClient) Metadata() *PluginMetadata {
	var metadata PluginMetadata
	err := c.client.Call("Plugin.Metadata", struct{}{}, &metadata)
	if err != nil {
		// Return empty metadata on error
		return &PluginMetadata{}
	}
	return &metadata
}

// Shutdown calls the plugin's Shutdown method via RPC
func (c *PluginRPCClient) Shutdown() error {
	var resp error
	err := c.client.Call("Plugin.Shutdown", struct{}{}, &resp)
	if err != nil {
		return err
	}
	return resp
}

// --- Plugin Client Factory ---

// ServePlugin serves a plugin implementation via RPC
// This should be called from the plugin's main() function
//
// Example plugin main.go:
//
//	func main() {
//	    plugin.ServePlugin(&MyPlugin{})
//	}
func ServePlugin(impl Plugin) {
	goplug.Serve(&goplug.ServeConfig{
		HandshakeConfig: HandshakeConfig,
		Plugins: map[string]goplug.Plugin{
			"gometa_plugin": &GoMetaPlugin{Impl: impl},
		},
	})
}

// NewPluginClient creates a new plugin client from a go-plugin client
// This is used by PluginManager to create Plugin instances from loaded binaries
func NewPluginClient(client *goplug.Client) (Plugin, error) {
	// Get the RPC client
	rpcClient, err := client.Client()
	if err != nil {
		return nil, err
	}

	// Dispense the plugin
	raw, err := rpcClient.Dispense("gometa_plugin")
	if err != nil {
		return nil, err
	}

	// Type assert to Plugin interface
	plugin, ok := raw.(Plugin)
	if !ok {
		return nil, ErrInvalidPluginType
	}

	return plugin, nil
}

// --- Host Interface RPC ---

// HostRPCServer is the RPC server that exposes a Host implementation
// This allows plugins to call back to the host via RPC
type HostRPCServer struct {
	Impl HostInterface
}

// Log handles the Log RPC call
func (s *HostRPCServer) Log(args *LogArgs, resp *error) error {
	*resp = s.Impl.Log(args.Level, args.Message, args.Attributes)
	return nil
}

// LogArgs bundles Log arguments for RPC
type LogArgs struct {
	Level      string
	Message    string
	Attributes map[string]interface{}
}

// GetConfig handles the GetConfig RPC call
func (s *HostRPCServer) GetConfig(key string, value *string) error {
	result, err := s.Impl.GetConfig(key)
	if err != nil {
		return err
	}
	*value = result
	return nil
}

// RegisterFile handles the RegisterFile RPC call
func (s *HostRPCServer) RegisterFile(args *RegisterFileArgs, resp *error) error {
	*resp = s.Impl.RegisterFile(args.Path, args.Content)
	return nil
}

// RegisterFileArgs bundles RegisterFile arguments for RPC
type RegisterFileArgs struct {
	Path    string
	Content []byte
}

// EmitEvent handles the EmitEvent RPC call
func (s *HostRPCServer) EmitEvent(args *EmitEventArgs, resp *error) error {
	*resp = s.Impl.EmitEvent(args.Event, args.Data)
	return nil
}

// EmitEventArgs bundles EmitEvent arguments for RPC
type EmitEventArgs struct {
	Event string
	Data  interface{}
}

// GetMetadata handles the GetMetadata RPC call
func (s *HostRPCServer) GetMetadata(args interface{}, metadata *HostMetadata) error {
	result, err := s.Impl.GetMetadata()
	if err != nil {
		return err
	}
	*metadata = *result
	return nil
}

// ValidatePath handles the ValidatePath RPC call
func (s *HostRPCServer) ValidatePath(path string, valid *bool) error {
	result, err := s.Impl.ValidatePath(path)
	if err != nil {
		return err
	}
	*valid = result
	return nil
}

// ReportProgress handles the ReportProgress RPC call
func (s *HostRPCServer) ReportProgress(args *ReportProgressArgs, resp *error) error {
	*resp = s.Impl.ReportProgress(args.Percent, args.Message)
	return nil
}

// ReportProgressArgs bundles ReportProgress arguments for RPC
type ReportProgressArgs struct {
	Percent int
	Message string
}

// RequestData handles the RequestData RPC call
func (s *HostRPCServer) RequestData(key string, value *interface{}) error {
	result, err := s.Impl.RequestData(key)
	if err != nil {
		return err
	}
	*value = result
	return nil
}

// SetData handles the SetData RPC call
func (s *HostRPCServer) SetData(args *SetDataArgs, resp *error) error {
	*resp = s.Impl.SetData(args.Key, args.Value)
	return nil
}

// SetDataArgs bundles SetData arguments for RPC
type SetDataArgs struct {
	Key   string
	Value interface{}
}

// --- Error Definitions ---

var (
	// ErrInvalidPluginType indicates the dispensed plugin is not the correct type
	ErrInvalidPluginType = newPluginError("dispensed plugin is not a valid Plugin")
)
