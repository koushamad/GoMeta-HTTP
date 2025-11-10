package plugin

import (
	"time"

	"github.com/hashicorp/go-plugin"
	"github.com/kousha/gometa/errors"
)

// setState updates the plugin state atomically
// This is an internal method used by PluginManager
func (mp *ManagedPlugin) setState(state PluginState) {
	mp.state = state
}

// setError records an error and transitions to error state
func (mp *ManagedPlugin) setError(err error) {
	mp.lastError = err
	mp.state = PluginStateError
}

// setClient stores the plugin client and transitions to loaded state
func (mp *ManagedPlugin) setClient(client *plugin.Client) {
	mp.client = client
	mp.loadedAt = time.Now()
	mp.state = PluginStateLoaded
}

// markStopped records the stop time and transitions to stopped state
func (mp *ManagedPlugin) markStopped() {
	now := time.Now()
	mp.stoppedAt = &now
	mp.state = PluginStateStopped
}

// validateStateTransition checks if a state transition is valid
func validateStateTransition(from, to PluginState) error {
	// Build valid transition map
	validTransitions := map[PluginState][]PluginState{
		PluginStateDiscovered: {PluginStateLoading, PluginStateStopped},
		PluginStateLoading:    {PluginStateLoaded, PluginStateError, PluginStateStopped},
		PluginStateLoaded:     {PluginStateRunning, PluginStateError, PluginStateStopped},
		PluginStateRunning:    {PluginStateError, PluginStateStopped},
		PluginStateError:      {PluginStateLoading, PluginStateStopped}, // Can retry
		PluginStateStopped:    {PluginStateLoading},                     // Can restart
	}

	allowedStates, exists := validTransitions[from]
	if !exists {
		return errors.NewInvalidInput("state transition", "no transitions defined from state").
			WithContext("from_state", from).
			WithModule("plugin").
			WithOperation("ValidateStateTransition")
	}

	for _, allowed := range allowedStates {
		if allowed == to {
			return nil
		}
	}

	return errors.NewInvalidInput("state transition", "invalid state transition").
		WithContext("from_state", from).
		WithContext("to_state", to).
		WithModule("plugin").
		WithOperation("ValidateStateTransition")
}

// PluginStateHistory tracks state changes over time
type PluginStateHistory struct {
	State     PluginState `json:"state"`
	Timestamp time.Time   `json:"timestamp"`
	Error     string      `json:"error,omitempty"`
}

// NewManagedPlugin creates a new ManagedPlugin instance in discovered state
func NewManagedPlugin(metadata *PluginMetadata) *ManagedPlugin {
	return &ManagedPlugin{
		metadata:  metadata,
		state:     PluginStateDiscovered,
		client:    nil,
		lastError: nil,
		loadedAt:  time.Time{},
		stoppedAt: nil,
	}
}

// GetUptime returns how long the plugin has been running
// Returns 0 if not currently running
func (mp *ManagedPlugin) GetUptime() time.Duration {
	if mp.state != PluginStateRunning {
		return 0
	}

	if mp.loadedAt.IsZero() {
		return 0
	}

	return time.Since(mp.loadedAt)
}

// GetStateName returns the human-readable state name
func (mp *ManagedPlugin) GetStateName() string {
	return mp.state.String()
}

// CanTransitionTo checks if the plugin can transition to a new state
func (mp *ManagedPlugin) CanTransitionTo(newState PluginState) bool {
	return validateStateTransition(mp.state, newState) == nil
}

// TransitionTo attempts to transition to a new state
// Returns an error if the transition is invalid
func (mp *ManagedPlugin) TransitionTo(newState PluginState) error {
	if err := validateStateTransition(mp.state, newState); err != nil {
		return err
	}

	mp.setState(newState)
	return nil
}

// Reset clears error state and returns plugin to discovered state
// This allows retry after failure
func (mp *ManagedPlugin) Reset() {
	mp.lastError = nil
	mp.state = PluginStateDiscovered
	mp.stoppedAt = nil
	// Keep loadedAt for historical tracking
}

// IsTerminalState returns true if the plugin is in a final state
func (mp *ManagedPlugin) IsTerminalState() bool {
	return mp.state == PluginStateStopped
}

// NeedsRestart returns true if the plugin should be restarted
func (mp *ManagedPlugin) NeedsRestart() bool {
	return mp.state == PluginStateError && mp.lastError != nil
}
