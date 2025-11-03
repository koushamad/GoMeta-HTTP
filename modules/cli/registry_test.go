package cli

import (
	"testing"
	"time"
)

func TestNewCLIRegistry(t *testing.T) {
	registry := NewCLIRegistry()

	if registry == nil {
		t.Fatal("NewCLIRegistry returned nil")
	}

	if registry.commands == nil {
		t.Error("registry.commands is nil")
	}

	if registry.Count() != 0 {
		t.Errorf("Count() = %d, want 0", registry.Count())
	}
}

func TestCLIRegistry_Register(t *testing.T) {
	registry := NewCLIRegistry()

	tests := []struct {
		name    string
		command *Command
		wantErr bool
	}{
		{
			name: "valid command",
			command: &Command{
				Name:        "user",
				Description: "User management",
				CreatedAt:   time.Now(),
			},
			wantErr: false,
		},
		{
			name:    "nil command",
			command: nil,
			wantErr: true,
		},
		{
			name: "empty name",
			command: &Command{
				Name:        "",
				Description: "Test",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := registry.Register(tt.command)
			if (err != nil) != tt.wantErr {
				t.Errorf("Register() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestCLIRegistry_RegisterDuplicate(t *testing.T) {
	registry := NewCLIRegistry()

	cmd := &Command{
		Name:        "user",
		Description: "User management",
		CreatedAt:   time.Now(),
	}

	// First registration should succeed
	if err := registry.Register(cmd); err != nil {
		t.Fatalf("First Register() failed: %v", err)
	}

	// Second registration should fail (duplicate)
	cmd2 := &Command{
		Name:        "user",
		Description: "Another user command",
		CreatedAt:   time.Now(),
	}

	if err := registry.Register(cmd2); err == nil {
		t.Error("Expected error for duplicate command, got nil")
	}
}

func TestCLIRegistry_Get(t *testing.T) {
	registry := NewCLIRegistry()

	cmd := &Command{
		Name:        "user",
		Description: "User management",
		CreatedAt:   time.Now(),
	}

	if err := registry.Register(cmd); err != nil {
		t.Fatalf("Register() failed: %v", err)
	}

	// Test Get existing command
	got, ok := registry.Get("user")
	if !ok {
		t.Error("Get() returned false for existing command")
	}

	if got == nil {
		t.Fatal("Get() returned nil command")
	}

	if got.Name != "user" {
		t.Errorf("Get() name = %s, want user", got.Name)
	}

	// Test Get non-existing command
	_, ok = registry.Get("nonexistent")
	if ok {
		t.Error("Get() returned true for non-existing command")
	}
}

func TestCLIRegistry_GetAll(t *testing.T) {
	registry := NewCLIRegistry()

	commands := []*Command{
		{Name: "user", Description: "User management", CreatedAt: time.Now()},
		{Name: "post", Description: "Post management", CreatedAt: time.Now()},
		{Name: "comment", Description: "Comment management", CreatedAt: time.Now()},
	}

	for _, cmd := range commands {
		if err := registry.Register(cmd); err != nil {
			t.Fatalf("Register() failed: %v", err)
		}
	}

	all := registry.GetAll()

	if len(all) != 3 {
		t.Errorf("GetAll() len = %d, want 3", len(all))
	}

	for _, cmd := range commands {
		if _, ok := all[cmd.Name]; !ok {
			t.Errorf("GetAll() missing command %s", cmd.Name)
		}
	}
}

func TestCLIRegistry_GetByCategory(t *testing.T) {
	registry := NewCLIRegistry()

	commands := []*Command{
		{Name: "user", Description: "User management", Category: "management", CreatedAt: time.Now()},
		{Name: "post", Description: "Post management", Category: "management", CreatedAt: time.Now()},
		{Name: "export", Description: "Export data", Category: "tools", CreatedAt: time.Now()},
	}

	for _, cmd := range commands {
		if err := registry.Register(cmd); err != nil {
			t.Fatalf("Register() failed: %v", err)
		}
	}

	managementCmds := registry.GetByCategory("management")
	if len(managementCmds) != 2 {
		t.Errorf("GetByCategory(management) len = %d, want 2", len(managementCmds))
	}

	toolsCmds := registry.GetByCategory("tools")
	if len(toolsCmds) != 1 {
		t.Errorf("GetByCategory(tools) len = %d, want 1", len(toolsCmds))
	}

	nonexistentCmds := registry.GetByCategory("nonexistent")
	if len(nonexistentCmds) != 0 {
		t.Errorf("GetByCategory(nonexistent) len = %d, want 0", len(nonexistentCmds))
	}
}

func TestCLIRegistry_Count(t *testing.T) {
	registry := NewCLIRegistry()

	if registry.Count() != 0 {
		t.Errorf("Count() = %d, want 0", registry.Count())
	}

	cmd1 := &Command{Name: "user", Description: "User management", CreatedAt: time.Now()}
	if err := registry.Register(cmd1); err != nil {
		t.Fatalf("Register() failed: %v", err)
	}

	if registry.Count() != 1 {
		t.Errorf("Count() = %d, want 1", registry.Count())
	}

	cmd2 := &Command{Name: "post", Description: "Post management", CreatedAt: time.Now()}
	if err := registry.Register(cmd2); err != nil {
		t.Fatalf("Register() failed: %v", err)
	}

	if registry.Count() != 2 {
		t.Errorf("Count() = %d, want 2", registry.Count())
	}
}

func TestCLIRegistry_Clear(t *testing.T) {
	registry := NewCLIRegistry()

	commands := []*Command{
		{Name: "user", Description: "User management", CreatedAt: time.Now()},
		{Name: "post", Description: "Post management", CreatedAt: time.Now()},
	}

	for _, cmd := range commands {
		if err := registry.Register(cmd); err != nil {
			t.Fatalf("Register() failed: %v", err)
		}
	}

	if registry.Count() != 2 {
		t.Errorf("Count() before Clear() = %d, want 2", registry.Count())
	}

	registry.Clear()

	if registry.Count() != 0 {
		t.Errorf("Count() after Clear() = %d, want 0", registry.Count())
	}

	// Verify commands are actually removed
	_, ok := registry.Get("user")
	if ok {
		t.Error("Get(user) returned true after Clear()")
	}
}

func TestCLIRegistry_ConcurrentAccess(t *testing.T) {
	registry := NewCLIRegistry()

	// Test concurrent writes
	done := make(chan bool)
	for i := 0; i < 10; i++ {
		go func(id int) {
			cmd := &Command{
				Name:        string(rune('a' + id)),
				Description: "Test command",
				CreatedAt:   time.Now(),
			}
			registry.Register(cmd)
			done <- true
		}(i)
	}

	// Wait for all goroutines
	for i := 0; i < 10; i++ {
		<-done
	}

	// Test concurrent reads
	for i := 0; i < 10; i++ {
		go func() {
			registry.GetAll()
			registry.Count()
			done <- true
		}()
	}

	// Wait for all goroutines
	for i := 0; i < 10; i++ {
		<-done
	}

	if registry.Count() == 0 {
		t.Error("Registry should have commands after concurrent access")
	}
}
