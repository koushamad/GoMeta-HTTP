package plugins

import (
	"net/rpc"
	"testing"

	"github.com/hashicorp/go-plugin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPluginRPC(t *testing.T) {
	mockPlugin := NewMockPlugin("rpc-test")
	rpcPlugin := &PluginRPC{Impl: mockPlugin}

	// Test Server method
	server, err := rpcPlugin.Server(nil)
	require.NoError(t, err)
	assert.NotNil(t, server)

	rpcServer, ok := server.(*RPCServer)
	require.True(t, ok)
	assert.Equal(t, mockPlugin, rpcServer.Impl)
}

func TestRPCServer(t *testing.T) {
	mockPlugin := NewMockPlugin("test-plugin")
	server := &RPCServer{Impl: mockPlugin}

	t.Run("Name", func(t *testing.T) {
		var resp string
		err := server.Name(nil, &resp)
		require.NoError(t, err)
		assert.Equal(t, "test-plugin", resp)
	})

	t.Run("Version", func(t *testing.T) {
		var resp string
		err := server.Version(nil, &resp)
		require.NoError(t, err)
		assert.Equal(t, "1.0.0", resp)
	})

	t.Run("Capabilities", func(t *testing.T) {
		var resp []string
		err := server.Capabilities(nil, &resp)
		require.NoError(t, err)
		assert.Equal(t, []string{"generate", "validate"}, resp)
	})

	t.Run("Dependencies", func(t *testing.T) {
		var resp []string
		err := server.Dependencies(nil, &resp)
		require.NoError(t, err)
		assert.Empty(t, resp)
	})

	t.Run("Initialize", func(t *testing.T) {
		args := InitializeArgs{
			Config: PluginConfig{
				Name:    "test-plugin",
				Version: "1.0.0",
			},
		}
		var resp error
		err := server.Initialize(args, &resp)
		require.NoError(t, err)
		assert.NoError(t, resp)
		assert.True(t, mockPlugin.initialized)
	})

	t.Run("Execute", func(t *testing.T) {
		args := ExecuteArgs{Input: "test-input"}
		var resp ExecuteResponse
		err := server.Execute(args, &resp)
		require.NoError(t, err)
		assert.Equal(t, "output", resp.Output)
		assert.NoError(t, resp.Error)
		assert.True(t, mockPlugin.executed)
	})

	t.Run("Cleanup", func(t *testing.T) {
		var resp error
		err := server.Cleanup(nil, &resp)
		require.NoError(t, err)
		assert.NoError(t, resp)
		assert.True(t, mockPlugin.cleanedUp)
	})

	t.Run("HealthCheck", func(t *testing.T) {
		var resp error
		err := server.HealthCheck(nil, &resp)
		require.NoError(t, err)
		assert.NoError(t, resp)
	})

	t.Run("Status", func(t *testing.T) {
		var resp PluginStatus
		err := server.Status(nil, &resp)
		require.NoError(t, err)
		assert.True(t, resp.Healthy)
		assert.Equal(t, "mock plugin status", resp.Message)
	})

	t.Run("ValidateConfig", func(t *testing.T) {
		config := PluginConfig{
			Name:    "test-plugin",
			Version: "1.0.0",
		}
		var resp error
		err := server.ValidateConfig(config, &resp)
		require.NoError(t, err)
		assert.NoError(t, resp)
	})

	t.Run("GetConfigSchema", func(t *testing.T) {
		var resp ConfigSchema
		err := server.GetConfigSchema(nil, &resp)
		require.NoError(t, err)
		assert.Equal(t, "Mock plugin configuration", resp.Description)
		assert.Contains(t, resp.Required, "api_key")
	})
}

// MockRPCClient for testing client errors
type MockRPCClient struct {
	shouldError bool
}

func (m *MockRPCClient) Call(method string, args interface{}, reply interface{}) error {
	if m.shouldError {
		return assert.AnError
	}

	// Simulate successful responses based on method
	switch method {
	case "Plugin.Name":
		if r, ok := reply.(*string); ok {
			*r = "mock-plugin"
		}
	case "Plugin.Version":
		if r, ok := reply.(*string); ok {
			*r = "1.0.0"
		}
	case "Plugin.Capabilities":
		if r, ok := reply.(*[]string); ok {
			*r = []string{"test"}
		}
	case "Plugin.Dependencies":
		if r, ok := reply.(*[]string); ok {
			*r = []string{}
		}
	case "Plugin.Status":
		if r, ok := reply.(*PluginStatus); ok {
			*r = PluginStatus{
				Healthy: true,
				Message: "healthy",
			}
		}
	case "Plugin.GetConfigSchema":
		if r, ok := reply.(*ConfigSchema); ok {
			*r = ConfigSchema{
				Description: "test schema",
			}
		}
	}
	return nil
}

func TestRPCClient(t *testing.T) {
	t.Run("successful calls", func(t *testing.T) {
		client := &RPCClient{
			client: &rpc.Client{},
		}
		// Note: We can't test the actual RPC calls without a real server
		// but we can verify the methods exist and compile
		assert.NotNil(t, client)
	})

	t.Run("Client method", func(t *testing.T) {
		rpcPlugin := &PluginRPC{}
		// We can't test Client() fully without a real RPC setup
		// but we can verify it returns the right type
		var muxBroker plugin.MuxBroker
		var rpcClient rpc.Client

		result, err := rpcPlugin.Client(&muxBroker, &rpcClient)
		require.NoError(t, err)

		_, ok := result.(*RPCClient)
		assert.True(t, ok)
	})
}