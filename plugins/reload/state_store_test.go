package reload

import (
	"testing"
	"time"
)

func TestNewPluginState(t *testing.T) {
	state := NewPluginState()

	if state == nil {
		t.Fatal("Expected non-nil state")
	}

	if state.GetTimestamp().IsZero() {
		t.Error("Expected non-zero timestamp")
	}
}

func TestDefaultPluginState_Getters(t *testing.T) {
	state := &DefaultPluginState{
		Version:   "1.0.0",
		Timestamp: time.Now(),
		Data:      "test-data",
		Metadata:  map[string]string{"key": "value"},
	}

	if state.GetVersion() != "1.0.0" {
		t.Errorf("Expected version '1.0.0', got '%s'", state.GetVersion())
	}

	if state.GetData() != "test-data" {
		t.Errorf("Expected data 'test-data', got '%v'", state.GetData())
	}

	if state.GetTimestamp().IsZero() {
		t.Error("Expected non-zero timestamp")
	}
}

func TestDefaultPluginState_SetData(t *testing.T) {
	state := NewPluginState()
	testData := map[string]string{"key": "value"}

	state.SetData(testData)

	if state.GetData() == nil {
		t.Fatal("Expected non-nil data")
	}

	data, ok := state.GetData().(map[string]string)
	if !ok {
		t.Fatal("Expected data to be map[string]string")
	}

	if data["key"] != "value" {
		t.Errorf("Expected key='value', got '%s'", data["key"])
	}
}

func TestDefaultPluginState_Validate(t *testing.T) {
	tests := []struct {
		name      string
		state     *DefaultPluginState
		expectErr bool
	}{
		{
			name: "valid state",
			state: &DefaultPluginState{
				Version:   "1.0.0",
				Timestamp: time.Now(),
				Data:      "test-data",
			},
			expectErr: false,
		},
		{
			name: "missing version",
			state: &DefaultPluginState{
				Timestamp: time.Now(),
				Data:      "test-data",
			},
			expectErr: true,
		},
		{
			name: "missing timestamp",
			state: &DefaultPluginState{
				Version: "1.0.0",
				Data:    "test-data",
			},
			expectErr: true,
		},
		{
			name: "missing data",
			state: &DefaultPluginState{
				Version:   "1.0.0",
				Timestamp: time.Now(),
			},
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.state.Validate()
			if (err != nil) != tt.expectErr {
				t.Errorf("Expected error=%v, got error=%v", tt.expectErr, err != nil)
			}
		})
	}
}

func TestDefaultPluginState_Serialize(t *testing.T) {
	state := &DefaultPluginState{
		Version:   "1.0.0",
		Timestamp: time.Now(),
		Data:      map[string]string{"key": "value"},
		Metadata:  map[string]string{"meta": "data"},
	}

	data, err := state.Serialize()
	if err != nil {
		t.Fatalf("Failed to serialize state: %v", err)
	}

	if len(data) == 0 {
		t.Error("Expected non-empty serialized data")
	}
}

func TestDefaultPluginState_Deserialize(t *testing.T) {
	// Create and serialize a state
	original := &DefaultPluginState{
		Version:   "1.0.0",
		Timestamp: time.Now(),
		Data:      map[string]interface{}{"key": "value"},
		Metadata:  map[string]string{"meta": "data"},
	}

	data, err := original.Serialize()
	if err != nil {
		t.Fatalf("Failed to serialize: %v", err)
	}

	// Deserialize into new state
	deserialized := &DefaultPluginState{}
	err = deserialized.Deserialize(data)
	if err != nil {
		t.Fatalf("Failed to deserialize: %v", err)
	}

	if deserialized.Version != original.Version {
		t.Errorf("Expected version '%s', got '%s'", original.Version, deserialized.Version)
	}
}

func TestFileStateStore_SaveAndLoad(t *testing.T) {
	tempDir := t.TempDir()
	store := NewFileStateStore(tempDir)

	state := &DefaultPluginState{
		Version:   "1.0.0",
		Timestamp: time.Now(),
		Data:      map[string]string{"key": "value"},
		Metadata:  map[string]string{"meta": "data"},
	}

	// Save state
	err := store.SaveState("test-plugin", state)
	if err != nil {
		t.Fatalf("Failed to save state: %v", err)
	}

	// Verify file exists
	if !store.HasState("test-plugin") {
		t.Error("Expected state to exist after saving")
	}

	// Load state
	loaded, err := store.LoadState("test-plugin")
	if err != nil {
		t.Fatalf("Failed to load state: %v", err)
	}

	if loaded.GetVersion() != state.Version {
		t.Errorf("Expected version '%s', got '%s'", state.Version, loaded.GetVersion())
	}
}

func TestFileStateStore_Delete(t *testing.T) {
	tempDir := t.TempDir()
	store := NewFileStateStore(tempDir)

	state := &DefaultPluginState{
		Version:   "1.0.0",
		Timestamp: time.Now(),
		Data:      "test-data",
	}

	// Save state
	err := store.SaveState("test-plugin", state)
	if err != nil {
		t.Fatalf("Failed to save state: %v", err)
	}

	// Delete state
	err = store.DeleteState("test-plugin")
	if err != nil {
		t.Fatalf("Failed to delete state: %v", err)
	}

	// Verify deleted
	if store.HasState("test-plugin") {
		t.Error("Expected state to not exist after deletion")
	}
}

func TestFileStateStore_ListStates(t *testing.T) {
	tempDir := t.TempDir()
	store := NewFileStateStore(tempDir)

	// Initially empty
	states := store.ListStates()
	if len(states) != 0 {
		t.Errorf("Expected empty list, got %d states", len(states))
	}

	// Save multiple states
	plugins := []string{"plugin1", "plugin2", "plugin3"}
	for _, plugin := range plugins {
		state := &DefaultPluginState{
			Version:   "1.0.0",
			Timestamp: time.Now(),
			Data:      "test-data",
		}
		store.SaveState(plugin, state)
	}

	// List states
	states = store.ListStates()
	if len(states) != len(plugins) {
		t.Errorf("Expected %d states, got %d", len(plugins), len(states))
	}
}

func TestMemoryStateStore_SaveAndLoad(t *testing.T) {
	store := NewMemoryStateStore()

	state := &DefaultPluginState{
		Version:   "1.0.0",
		Timestamp: time.Now(),
		Data:      "test-data",
	}

	// Save state
	err := store.SaveState("test-plugin", state)
	if err != nil {
		t.Fatalf("Failed to save state: %v", err)
	}

	// Load state
	loaded, err := store.LoadState("test-plugin")
	if err != nil {
		t.Fatalf("Failed to load state: %v", err)
	}

	if loaded.GetVersion() != state.Version {
		t.Errorf("Expected version '%s', got '%s'", state.Version, loaded.GetVersion())
	}
}

func TestMemoryStateStore_HasState(t *testing.T) {
	store := NewMemoryStateStore()

	// Initially false
	if store.HasState("test-plugin") {
		t.Error("Expected HasState to return false initially")
	}

	// Save state
	state := &DefaultPluginState{
		Version:   "1.0.0",
		Timestamp: time.Now(),
		Data:      "test-data",
	}
	store.SaveState("test-plugin", state)

	// Now true
	if !store.HasState("test-plugin") {
		t.Error("Expected HasState to return true after saving")
	}
}

func TestStateMigrator_DefaultMigration(t *testing.T) {
	migrator := NewStateMigrator()

	oldState := &DefaultPluginState{
		Version:   "1.0.0",
		Timestamp: time.Now(),
		Data:      "test-data",
		Metadata:  map[string]string{"key": "value"},
	}

	// Migrate using default migration
	newState, err := migrator.Migrate(oldState, "1.0.0", "2.0.0")
	if err != nil {
		t.Fatalf("Migration failed: %v", err)
	}

	if newState.GetVersion() != "2.0.0" {
		t.Errorf("Expected version '2.0.0', got '%s'", newState.GetVersion())
	}
}

func TestStateMigrator_RegisterMigration(t *testing.T) {
	migrator := NewStateMigrator()

	// Register a custom migration
	called := false
	migrator.RegisterMigration("1.0.0", "2.0.0", func(oldState PluginState, newVersion string) (PluginState, error) {
		called = true
		newState := NewPluginState()
		newState.SetData(oldState.GetData())
		if defaultState, ok := newState.(*DefaultPluginState); ok {
			defaultState.Version = newVersion
			defaultState.Timestamp = time.Now()
		}
		return newState, nil
	})

	oldState := &DefaultPluginState{
		Version:   "1.0.0",
		Timestamp: time.Now(),
		Data:      "test-data",
	}

	_, err := migrator.Migrate(oldState, "1.0.0", "2.0.0")
	if err != nil {
		t.Fatalf("Migration failed: %v", err)
	}

	if !called {
		t.Error("Expected custom migration function to be called")
	}
}

func TestStateValidator_ValidateState(t *testing.T) {
	validator := NewStateValidator()

	tests := []struct {
		name      string
		state     PluginState
		expectErr bool
	}{
		{
			name: "valid state",
			state: &DefaultPluginState{
				Version:   "1.0.0",
				Timestamp: time.Now(),
				Data:      "test-data",
			},
			expectErr: false,
		},
		{
			name:      "nil state",
			state:     nil,
			expectErr: true,
		},
		{
			name: "invalid state",
			state: &DefaultPluginState{
				Version: "", // Missing version
			},
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.ValidateState(tt.state)
			if (err != nil) != tt.expectErr {
				t.Errorf("Expected error=%v, got error=%v", tt.expectErr, err != nil)
			}
		})
	}
}

func TestStateValidator_ValidateTransition(t *testing.T) {
	validator := NewStateValidator()

	oldState := &DefaultPluginState{
		Version:   "1.0.0",
		Timestamp: time.Now().Add(-1 * time.Hour),
		Data:      "old-data",
	}

	newState := &DefaultPluginState{
		Version:   "2.0.0",
		Timestamp: time.Now(),
		Data:      "new-data",
	}

	err := validator.ValidateTransition(oldState, newState)
	if err != nil {
		t.Errorf("Expected valid transition, got error: %v", err)
	}
}

func TestStateValidator_ValidateTransition_SameVersion(t *testing.T) {
	validator := NewStateValidator()

	oldState := &DefaultPluginState{
		Version:   "1.0.0",
		Timestamp: time.Now(),
		Data:      "data",
	}

	newState := &DefaultPluginState{
		Version:   "1.0.0", // Same version
		Timestamp: time.Now(),
		Data:      "data",
	}

	err := validator.ValidateTransition(oldState, newState)
	if err == nil {
		t.Error("Expected error for same version transition")
	}
}
