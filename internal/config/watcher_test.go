package config

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func createTestDirs(t *testing.T, tmpDir string) {
	t.Helper()
	for _, dir := range []string{"models", "generated", "templates"} {
		os.MkdirAll(filepath.Join(tmpDir, dir), 0755)
	}
}

func makeConfig(tmpDir, ver string) string {
	return fmt.Sprintf(`version: "%s"
project:
  name: "test"
  module: "github.com/test/test"
  root: "%s"
paths:
  models: "%s"
  generated: "%s"
  templates: "%s"
logging:
  level: "info"
  format: "text"
modules:
  parser:
    enabled: true
  generator:
    enabled: true
`, ver, tmpDir, filepath.Join(tmpDir, "models"), filepath.Join(tmpDir, "generated"), filepath.Join(tmpDir, "templates"))
}

func TestConfigWatch_FileChange(t *testing.T) {
	tmpDir := t.TempDir()
	createTestDirs(t, tmpDir)
	cfgFile := filepath.Join(tmpDir, "config.yaml")

	os.WriteFile(cfgFile, []byte(makeConfig(tmpDir, "1.0.0")), 0644)
	cfg, _ := Load(cfgFile)

	var called atomic.Bool
	var rcvd *Config
	var mu sync.Mutex

	onChange := func(c *Config) {
		mu.Lock()
		rcvd = c
		mu.Unlock()
		called.Store(true)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	errc := make(chan error, 1)
	go func() { errc <- cfg.Watch(ctx, onChange) }()

	time.Sleep(100 * time.Millisecond)
	os.WriteFile(cfgFile, []byte(makeConfig(tmpDir, "2.0.0")), 0644)
	time.Sleep(600 * time.Millisecond)

	if !called.Load() {
		t.Fatal("onChange not called")
	}

	mu.Lock()
	if rcvd == nil || rcvd.Version != "2.0.0" {
		t.Errorf("wrong version: %v", rcvd)
	}
	mu.Unlock()

	cancel()
	<-errc
}

func TestConfigWatch_InvalidConfig(t *testing.T) {
	tmpDir := t.TempDir()
	createTestDirs(t, tmpDir)
	cfgFile := filepath.Join(tmpDir, "config.yaml")

	os.WriteFile(cfgFile, []byte(makeConfig(tmpDir, "1.0.0")), 0644)
	cfg, _ := Load(cfgFile)

	var called atomic.Bool
	onChange := func(c *Config) { called.Store(true) }

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() { cfg.Watch(ctx, onChange) }()

	time.Sleep(100 * time.Millisecond)
	os.WriteFile(cfgFile, []byte("invalid: [yaml"), 0644)
	time.Sleep(600 * time.Millisecond)

	if called.Load() {
		t.Error("onChange should not be called for invalid YAML")
	}
}

func TestConfigWatch_RapidChanges(t *testing.T) {
	tmpDir := t.TempDir()
	createTestDirs(t, tmpDir)
	cfgFile := filepath.Join(tmpDir, "config.yaml")

	os.WriteFile(cfgFile, []byte(makeConfig(tmpDir, "1.0.0")), 0644)
	cfg, _ := Load(cfgFile)

	var count atomic.Int32
	onChange := func(c *Config) { count.Add(1) }

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() { cfg.Watch(ctx, onChange) }()

	time.Sleep(100 * time.Millisecond)
	for i := 1; i <= 10; i++ {
		os.WriteFile(cfgFile, []byte(makeConfig(tmpDir, fmt.Sprintf("%d.0.0", i))), 0644)
		time.Sleep(10 * time.Millisecond)
	}
	time.Sleep(700 * time.Millisecond)

	c := count.Load()
	if c == 0 || c > 3 {
		t.Errorf("expected 1-3 calls, got %d", c)
	}
}

func TestConfigWatch_ContextCancellation(t *testing.T) {
	tmpDir := t.TempDir()
	createTestDirs(t, tmpDir)
	cfgFile := filepath.Join(tmpDir, "config.yaml")

	os.WriteFile(cfgFile, []byte(makeConfig(tmpDir, "1.0.0")), 0644)
	cfg, _ := Load(cfgFile)

	ctx, cancel := context.WithCancel(context.Background())
	errc := make(chan error, 1)
	go func() { errc <- cfg.Watch(ctx, func(*Config) {}) }()

	time.Sleep(100 * time.Millisecond)
	cancel()

	select {
	case <-errc:
	case <-time.After(2 * time.Second):
		t.Fatal("Watch() did not return")
	}
}

func TestConfigWatch_CallbackPanic(t *testing.T) {
	tmpDir := t.TempDir()
	createTestDirs(t, tmpDir)
	cfgFile := filepath.Join(tmpDir, "config.yaml")

	os.WriteFile(cfgFile, []byte(makeConfig(tmpDir, "1.0.0")), 0644)
	cfg, _ := Load(cfgFile)

	onChange := func(c *Config) { panic("test") }

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	errc := make(chan error, 1)
	go func() { errc <- cfg.Watch(ctx, onChange) }()

	time.Sleep(100 * time.Millisecond)
	os.WriteFile(cfgFile, []byte(makeConfig(tmpDir, "2.0.0")), 0644)
	time.Sleep(700 * time.Millisecond)

	select {
	case <-errc:
		t.Fatal("Watch() should not exit on callback panic")
	default:
	}

	cancel()
}

func TestConfigWatch_NoFilePath(t *testing.T) {
	cfg := &Config{Version: "1.0.0"}
	err := cfg.Watch(context.Background(), func(*Config) {})
	if err == nil || !strings.Contains(err.Error(), "metadata") {
		t.Errorf("expected metadata error, got: %v", err)
	}
}

func TestConfigWatch_FileNotExists(t *testing.T) {
	tmpDir := t.TempDir()
	cfg := &Config{Version: "1.0.0"}
	SetMetadata(cfg, filepath.Join(tmpDir, "none.yaml"), nil, nil)

	err := cfg.Watch(context.Background(), func(*Config) {})
	if err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestConfigWatch_ReloadMetrics(t *testing.T) {
	tmpDir := t.TempDir()
	createTestDirs(t, tmpDir)
	cfgFile := filepath.Join(tmpDir, "config.yaml")

	os.WriteFile(cfgFile, []byte(makeConfig(tmpDir, "1.0.0")), 0644)
	cfg, _ := Load(cfgFile)

	cnt, errs, last := cfg.ReloadMetrics()
	if cnt != 0 || errs != 0 || !last.IsZero() {
		t.Error("initial metrics should be zero")
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() { cfg.Watch(ctx, func(*Config) {}) }()

	time.Sleep(100 * time.Millisecond)
	os.WriteFile(cfgFile, []byte(makeConfig(tmpDir, "2.0.0")), 0644)

	// Wait for watcher to detect change with retry logic (up to 1 second)
	for i := 0; i < 10; i++ {
		time.Sleep(100 * time.Millisecond)
		cnt, errs, last = cfg.ReloadMetrics()
		if cnt > 0 && !last.IsZero() {
			break
		}
	}

	if cnt != 1 || last.IsZero() {
		t.Errorf("metrics: count=%d, last=%v", cnt, last)
	}
}
