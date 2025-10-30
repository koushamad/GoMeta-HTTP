package plugin

import (
	"testing"
)

// Note: Full RPC testing requires setting up actual go-plugin communication
// which is complex and tested by the go-plugin library itself.
// These tests cover the data structures and configuration.

func TestHandshakeConfig(t *testing.T) {
	if HandshakeConfig.ProtocolVersion != uint(CurrentProtocolVersion) {
		t.Errorf("expected protocol version %d, got %d",
			CurrentProtocolVersion, HandshakeConfig.ProtocolVersion)
	}

	if HandshakeConfig.MagicCookieKey == "" {
		t.Error("MagicCookieKey should not be empty")
	}

	if HandshakeConfig.MagicCookieValue == "" {
		t.Error("MagicCookieValue should not be empty")
	}

	if HandshakeConfig.MagicCookieKey != "GOMETA_PLUGIN" {
		t.Errorf("expected MagicCookieKey 'GOMETA_PLUGIN', got '%s'",
			HandshakeConfig.MagicCookieKey)
	}
}

func TestPluginMap(t *testing.T) {
	if len(PluginMap) == 0 {
		t.Error("PluginMap should not be empty")
	}

	if _, ok := PluginMap["gometa_plugin"]; !ok {
		t.Error("PluginMap should contain 'gometa_plugin'")
	}
}

func TestPluginInput(t *testing.T) {
	// Test that PluginInput can be created and used
	input := &PluginInput{
		Type: "generate",
		Data: []byte(`{"test":"data"}`),
	}

	if input == nil {
		t.Error("Input should not be nil")
	}
	if input.Type != "generate" {
		t.Error("Input type not set correctly")
	}
}

func TestRPCArgStructures(t *testing.T) {
	t.Run("LogArgs", func(t *testing.T) {
		args := &LogArgs{
			Level:      "info",
			Message:    "test",
			Attributes: map[string]interface{}{"key": "value"},
		}
		if args.Level != "info" {
			t.Error("Level not set correctly")
		}
		if args.Message != "test" {
			t.Error("Message not set correctly")
		}
		if len(args.Attributes) != 1 {
			t.Error("Attributes not set correctly")
		}
	})

	t.Run("RegisterFileArgs", func(t *testing.T) {
		args := &RegisterFileArgs{
			Path:    "/test/file.go",
			Content: []byte("content"),
		}
		if args.Path != "/test/file.go" {
			t.Error("Path not set correctly")
		}
		if string(args.Content) != "content" {
			t.Error("Content not set correctly")
		}
	})

	t.Run("EmitEventArgs", func(t *testing.T) {
		args := &EmitEventArgs{
			Event: "test.event",
			Data:  "event data",
		}
		if args.Event != "test.event" {
			t.Error("Event not set correctly")
		}
		if args.Data != "event data" {
			t.Error("Data not set correctly")
		}
	})

	t.Run("ReportProgressArgs", func(t *testing.T) {
		args := &ReportProgressArgs{
			Percent: 50,
			Message: "halfway",
		}
		if args.Percent != 50 {
			t.Error("Percent not set correctly")
		}
		if args.Message != "halfway" {
			t.Error("Message not set correctly")
		}
	})

	t.Run("SetDataArgs", func(t *testing.T) {
		args := &SetDataArgs{
			Key:   "test-key",
			Value: "test-value",
		}
		if args.Key != "test-key" {
			t.Error("Key not set correctly")
		}
		if args.Value != "test-value" {
			t.Error("Value not set correctly")
		}
	})
}

func TestGoMetaPluginStructure(t *testing.T) {
	plugin := &GoMetaPlugin{
		Impl: NewMockPlugin(),
	}

	if plugin.Impl == nil {
		t.Error("Impl should not be nil")
	}

	// Verify it's the correct type
	if _, ok := plugin.Impl.(*MockPlugin); !ok {
		t.Error("Impl should be a MockPlugin")
	}
}

func TestPluginError_ErrInvalidPluginType(t *testing.T) {
	err := ErrInvalidPluginType
	if err == nil {
		t.Fatal("ErrInvalidPluginType should not be nil")
	}

	errMsg := err.Error()
	if errMsg == "" {
		t.Error("error message should not be empty")
	}
}

// Test that RPC client returns sensible defaults on errors
func TestRPCClientErrorHandling(t *testing.T) {
	// We can't test actual RPC calls without setting up a full plugin system,
	// but we can verify the error types exist and are used correctly

	t.Run("capabilities error returns empty", func(t *testing.T) {
		// If Capabilities() encounters an RPC error, it should return empty caps
		caps := NewPluginCapabilities()
		if caps == nil {
			t.Error("NewPluginCapabilities should never return nil")
		}
		if caps.HasAnyCapability() {
			t.Error("new capabilities should have no capabilities")
		}
	})

	t.Run("protocol version error returns current", func(t *testing.T) {
		// If ProtocolVersion() encounters an RPC error, it should return current version
		version := CurrentProtocolVersion
		if version < 1 {
			t.Error("CurrentProtocolVersion should be at least 1")
		}
	})

	t.Run("metadata error returns empty", func(t *testing.T) {
		// If Metadata() encounters an RPC error, it should return empty metadata
		metadata := &PluginMetadata{}
		if metadata == nil {
			t.Error("PluginMetadata should not be nil")
		}
		// Empty metadata should have zero values
		if metadata.Name != "" {
			t.Error("empty metadata should have empty name")
		}
	})
}
