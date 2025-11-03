package cli

import (
	"fmt"
	"sync"
)

// CLIRegistry manages registered CLI commands
type CLIRegistry struct {
	commands map[string]*Command // Command name -> Command
	mu       sync.RWMutex
}

// NewCLIRegistry creates a new CLI registry
func NewCLIRegistry() *CLIRegistry {
	return &CLIRegistry{
		commands: make(map[string]*Command),
	}
}

// Register adds a command to the registry
func (r *CLIRegistry) Register(command *Command) error {
	if command == nil {
		return fmt.Errorf("command cannot be nil")
	}

	if command.Name == "" {
		return fmt.Errorf("command name cannot be empty")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	// Check for duplicate
	if _, exists := r.commands[command.Name]; exists {
		return fmt.Errorf("command %s already registered", command.Name)
	}

	r.commands[command.Name] = command
	return nil
}

// Get retrieves a command by name
func (r *CLIRegistry) Get(name string) (*Command, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	command, exists := r.commands[name]
	return command, exists
}

// GetAll returns all registered commands
func (r *CLIRegistry) GetAll() map[string]*Command {
	r.mu.RLock()
	defer r.mu.RUnlock()

	commands := make(map[string]*Command, len(r.commands))
	for k, v := range r.commands {
		commands[k] = v
	}

	return commands
}

// GetByCategory returns commands in a specific category
func (r *CLIRegistry) GetByCategory(category string) []*Command {
	r.mu.RLock()
	defer r.mu.RUnlock()

	commands := make([]*Command, 0)
	for _, cmd := range r.commands {
		if cmd.Category == category {
			commands = append(commands, cmd)
		}
	}

	return commands
}

// Count returns the number of registered commands
func (r *CLIRegistry) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.commands)
}

// Clear removes all commands
func (r *CLIRegistry) Clear() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.commands = make(map[string]*Command)
}
