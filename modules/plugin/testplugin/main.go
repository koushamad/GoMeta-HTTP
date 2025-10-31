package main

import (
	"github.com/kousha/gometa/modules/plugin"
)

// main is the entry point for the test plugin binary.
// This demonstrates how to create a plugin executable that communicates
// with the host via RPC using hashicorp/go-plugin.
//
// The plugin implements the Plugin interface and serves it via RPC.
// The host can then load this binary and communicate with it.
func main() {
	// Create the plugin implementation
	generatorPlugin := NewGeneratorPlugin()

	// Serve the plugin via RPC
	// This call blocks until the host terminates the connection
	plugin.ServePlugin(generatorPlugin)
}
