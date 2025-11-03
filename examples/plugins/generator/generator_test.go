package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	pluginpkg "github.com/kousha/gometa/modules/plugin"
)

func TestGeneratorPlugin_Init(t *testing.T) {
	tmpDir := t.TempDir()
	config := &pluginpkg.PluginConfig{
		Name:     "generator",
		Version:  "1.0.0",
		WorkDir:  tmpDir,
		LogLevel: "info",
	}

	plugin := &GeneratorPlugin{}
	err := plugin.Init(config)

	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	if plugin.generationCount != 0 {
		t.Errorf("Expected generation count 0, got %d", plugin.generationCount)
	}

	if len(plugin.templates) != 3 {
		t.Errorf("Expected 3 built-in templates, got %d", len(plugin.templates))
	}
}

func TestGeneratorPlugin_GenerateStruct(t *testing.T) {
	tmpDir := t.TempDir()
	plugin := &GeneratorPlugin{}
	plugin.Init(&pluginpkg.PluginConfig{
		Name:     "generator",
		Version:  "1.0.0",
		WorkDir:  tmpDir,
		LogLevel: "info",
	})

	req := GenerationRequest{
		Template: "struct",
		Data: map[string]interface{}{
			"Package": "models",
			"Name":    "User",
			"Fields": []map[string]interface{}{
				{"Name": "ID", "Type": "int", "JsonTag": "id"},
				{"Name": "Email", "Type": "string", "JsonTag": "email"},
			},
		},
		Output: "user.go",
	}

	reqJSON, _ := json.Marshal(req)
	input := &pluginpkg.PluginInput{
		Type: "generate",
		Data: reqJSON,
	}

	output, err := plugin.Execute(context.Background(), input)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if !output.Success {
		t.Fatalf("Execute returned failure: %v", output.Errors)
	}

	// Verify file was created
	userPath := filepath.Join(tmpDir, "user.go")
	content, err := os.ReadFile(userPath)
	if err != nil {
		t.Fatalf("Failed to read generated file: %v", err)
	}

	contentStr := string(content)
	if !strings.Contains(contentStr, "package models") {
		t.Error("Generated file missing package declaration")
	}
	if !strings.Contains(contentStr, "type User struct") {
		t.Error("Generated file missing struct declaration")
	}
	if !strings.Contains(contentStr, "ID int") {
		t.Error("Generated file missing ID field")
	}
}

func TestGeneratorPlugin_GenerateInterface(t *testing.T) {
	tmpDir := t.TempDir()
	plugin := &GeneratorPlugin{}
	plugin.Init(&pluginpkg.PluginConfig{
		Name:     "generator",
		Version:  "1.0.0",
		WorkDir:  tmpDir,
		LogLevel: "info",
	})

	req := GenerationRequest{
		Template: "interface",
		Data: map[string]interface{}{
			"Package": "services",
			"Name":    "UserService",
			"Methods": []map[string]interface{}{
				{"Name": "GetUser", "Params": "id int", "Returns": "(*User, error)"},
				{"Name": "CreateUser", "Params": "user *User", "Returns": "error"},
			},
		},
		Output: "service.go",
	}

	reqJSON, _ := json.Marshal(req)
	input := &pluginpkg.PluginInput{
		Type: "generate",
		Data: reqJSON,
	}

	output, _ := plugin.Execute(context.Background(), input)

	if !output.Success {
		t.Fatalf("Execute returned failure: %v", output.Errors)
	}

	servicePath := filepath.Join(tmpDir, "service.go")
	content, _ := os.ReadFile(servicePath)
	contentStr := string(content)

	if !strings.Contains(contentStr, "type UserService interface") {
		t.Error("Generated file missing interface declaration")
	}
	if !strings.Contains(contentStr, "GetUser") {
		t.Error("Generated file missing GetUser method")
	}
}

func TestGeneratorPlugin_GenerateHandler(t *testing.T) {
	tmpDir := t.TempDir()
	plugin := &GeneratorPlugin{}
	plugin.Init(&pluginpkg.PluginConfig{
		Name:     "generator",
		Version:  "1.0.0",
		WorkDir:  tmpDir,
		LogLevel: "info",
	})

	req := GenerationRequest{
		Template: "handler",
		Data: map[string]interface{}{
			"Package": "handlers",
			"Name":    "Login",
		},
		Output: "login_handler.go",
	}

	reqJSON, _ := json.Marshal(req)
	input := &pluginpkg.PluginInput{
		Type: "generate",
		Data: reqJSON,
	}

	output, _ := plugin.Execute(context.Background(), input)

	if !output.Success {
		t.Fatalf("Execute returned failure: %v", output.Errors)
	}

	handlerPath := filepath.Join(tmpDir, "login_handler.go")
	content, _ := os.ReadFile(handlerPath)
	contentStr := string(content)

	if !strings.Contains(contentStr, "func LoginHandler") {
		t.Error("Generated file missing handler function")
	}
}

func TestGeneratorPlugin_InlineTemplate(t *testing.T) {
	tmpDir := t.TempDir()
	plugin := &GeneratorPlugin{}
	plugin.Init(&pluginpkg.PluginConfig{
		Name:     "generator",
		Version:  "1.0.0",
		WorkDir:  tmpDir,
		LogLevel: "info",
	})

	req := GenerationRequest{
		Template: "Hello {{.Name}}!",
		Data: map[string]interface{}{
			"Name": "World",
		},
		Output: "hello.txt",
	}

	reqJSON, _ := json.Marshal(req)
	input := &pluginpkg.PluginInput{
		Type: "generate",
		Data: reqJSON,
	}

	output, _ := plugin.Execute(context.Background(), input)

	if !output.Success {
		t.Fatalf("Execute returned failure: %v", output.Errors)
	}

	helloPath := filepath.Join(tmpDir, "hello.txt")
	content, _ := os.ReadFile(helloPath)

	if string(content) != "Hello World!" {
		t.Errorf("Expected 'Hello World!', got '%s'", string(content))
	}
}

func TestGeneratorPlugin_InvalidInput(t *testing.T) {
	tmpDir := t.TempDir()
	plugin := &GeneratorPlugin{}
	plugin.Init(&pluginpkg.PluginConfig{
		Name:     "generator",
		Version:  "1.0.0",
		WorkDir:  tmpDir,
		LogLevel: "info",
	})

	input := &pluginpkg.PluginInput{
		Type: "generate",
		Data: json.RawMessage(`{invalid json}`),
	}

	output, _ := plugin.Execute(context.Background(), input)

	if output.Success {
		t.Error("Expected failure for invalid JSON")
	}

	if len(output.Errors) == 0 {
		t.Error("Expected error message for invalid JSON")
	}
}

func TestGeneratorPlugin_GenerationCount(t *testing.T) {
	tmpDir := t.TempDir()
	plugin := &GeneratorPlugin{}
	plugin.Init(&pluginpkg.PluginConfig{
		Name:     "generator",
		Version:  "1.0.0",
		WorkDir:  tmpDir,
		LogLevel: "info",
	})

	for i := 1; i <= 3; i++ {
		req := GenerationRequest{
			Template: "Test {{.Num}}",
			Data:     map[string]interface{}{"Num": i},
			Output:   filepath.Join("test", fmt.Sprintf("file%d.txt", i)),
		}

		reqJSON, _ := json.Marshal(req)
		input := &pluginpkg.PluginInput{
			Type: "generate",
			Data: reqJSON,
		}

		output, _ := plugin.Execute(context.Background(), input)

		var result GenerationResult
		json.Unmarshal(output.Data, &result)

		if result.Count != i {
			t.Errorf("Expected count %d, got %d", i, result.Count)
		}
	}
}

func TestGeneratorPlugin_Capabilities(t *testing.T) {
	plugin := &GeneratorPlugin{}
	caps := plugin.Capabilities()

	if !caps.CanGenerate {
		t.Error("Expected CanGenerate to be true")
	}

	if !caps.CustomCapabilities["template-generation"] {
		t.Error("Expected 'template-generation' capability")
	}

	if len(caps.SupportedFormats) == 0 {
		t.Error("Expected supported formats to be non-empty")
	}
}

func TestGeneratorPlugin_Metadata(t *testing.T) {
	plugin := &GeneratorPlugin{}
	metadata := plugin.Metadata()

	if metadata.Name != "generator" {
		t.Errorf("Expected name 'generator', got %s", metadata.Name)
	}

	if metadata.Version != "1.0.0" {
		t.Errorf("Expected version '1.0.0', got %s", metadata.Version)
	}
}

func TestGeneratorPlugin_Metrics(t *testing.T) {
	tmpDir := t.TempDir()
	plugin := &GeneratorPlugin{}
	plugin.Init(&pluginpkg.PluginConfig{
		Name:     "generator",
		Version:  "1.0.0",
		WorkDir:  tmpDir,
		LogLevel: "info",
	})

	req := GenerationRequest{
		Template: "Line 1\nLine 2\nLine 3",
		Data:     map[string]interface{}{},
		Output:   "test.txt",
	}

	reqJSON, _ := json.Marshal(req)
	input := &pluginpkg.PluginInput{
		Type: "generate",
		Data: reqJSON,
	}

	output, _ := plugin.Execute(context.Background(), input)

	if output.Metrics == nil {
		t.Fatal("Expected metrics, got nil")
	}

	if output.Metrics.FilesAffected != 1 {
		t.Errorf("Expected 1 file affected, got %d", output.Metrics.FilesAffected)
	}

	if output.Metrics.LinesProcessed != 3 {
		t.Errorf("Expected 3 lines generated, got %d", output.Metrics.LinesProcessed)
	}
}

func TestGeneratorPlugin_ProtocolVersion(t *testing.T) {
	plugin := &GeneratorPlugin{}
	version := plugin.ProtocolVersion()

	if version != 1 {
		t.Errorf("Expected protocol version 1, got %d", version)
	}
}

func TestGeneratorPlugin_Shutdown(t *testing.T) {
	tmpDir := t.TempDir()
	plugin := &GeneratorPlugin{}
	plugin.Init(&pluginpkg.PluginConfig{
		Name:     "generator",
		Version:  "1.0.0",
		WorkDir:  tmpDir,
		LogLevel: "info",
	})

	err := plugin.Shutdown()

	if err != nil {
		t.Errorf("Shutdown failed: %v", err)
	}
}
