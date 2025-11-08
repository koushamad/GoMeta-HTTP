package config_test

import (
	"testing"
	
	"github.com/kousha/gometa/internal/config"
)

func TestLoadGometaExampleYAML(t *testing.T) {
	cfg, err := config.Load("../../gometa.example.yaml")
	if err != nil {
		t.Fatalf("Failed to load gometa.example.yaml: %v", err)
	}
	
	// Verify expected values from gometa.example.yaml
	if cfg.Version != "1.0" {
		t.Errorf("Expected version '1.0', got %s", cfg.Version)
	}
	if cfg.Project.Name != "myapp" {
		t.Errorf("Expected project name 'myapp', got %s", cfg.Project.Name)
	}
	if cfg.Project.Module != "github.com/user/myapp" {
		t.Errorf("Expected module 'github.com/user/myapp', got %s", cfg.Project.Module)
	}
	if cfg.Paths.Models != "./app/models" {
		t.Errorf("Expected models path './app/models', got %s", cfg.Paths.Models)
	}
	if cfg.Logging.Level != "info" {
		t.Errorf("Expected logging level 'info', got %s", cfg.Logging.Level)
	}
	
	t.Logf("✓ Successfully loaded and validated gometa.example.yaml")
	t.Logf("  Project: %s", cfg.Project.Name)
	t.Logf("  Module: %s", cfg.Project.Module)
	t.Logf("  Models: %s", cfg.Paths.Models)
	t.Logf("  Logging: %s/%s", cfg.Logging.Level, cfg.Logging.Format)
}
