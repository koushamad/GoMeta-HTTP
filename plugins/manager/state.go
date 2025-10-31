package manager

import (
	"fmt"
	"sync"
	"time"
)

// StateHandler is a function that handles a state transition
type StateHandler func(entry *PluginEntry, transition StateTransition) error

// StateMachine manages plugin state transitions and validates state changes
type StateMachine struct {
	mu          sync.RWMutex
	transitions map[PluginState][]PluginState
	handlers    map[string]StateHandler
	validators  map[string]StateValidator
}

// StateValidator validates if a state transition is allowed
type StateValidator func(entry *PluginEntry, from, to PluginState) error

// NewStateMachine creates a new state machine with valid transitions
func NewStateMachine() *StateMachine {
	sm := &StateMachine{
		transitions: make(map[PluginState][]PluginState),
		handlers:    make(map[string]StateHandler),
		validators:  make(map[string]StateValidator),
	}

	// Define valid state transitions
	sm.defineTransitions()
	sm.defineValidators()

	return sm
}

// defineTransitions sets up the valid state transitions
func (sm *StateMachine) defineTransitions() {
	// From Unloaded
	sm.transitions[StateUnloaded] = []PluginState{
		StateLoading, // Can start loading
		StateFailed,  // Can fail directly
	}

	// From Loading
	sm.transitions[StateLoading] = []PluginState{
		StateLoaded, // Successfully loaded
		StateFailed, // Failed to load
	}

	// From Loaded
	sm.transitions[StateLoaded] = []PluginState{
		StateActive,   // Can be activated
		StateUnloaded, // Can be unloaded
		StateFailed,   // Can fail
	}

	// From Active
	sm.transitions[StateActive] = []PluginState{
		StateStopping, // Can start stopping
		StateFailed,   // Can fail while active
	}

	// From Stopping
	sm.transitions[StateStopping] = []PluginState{
		StateStopped, // Successfully stopped
		StateFailed,  // Failed to stop properly
	}

	// From Stopped
	sm.transitions[StateStopped] = []PluginState{
		StateUnloaded, // Can be unloaded
		StateLoading,  // Can be reloaded
	}

	// From Failed
	sm.transitions[StateFailed] = []PluginState{
		StateUnloaded, // Can be unloaded for retry
		StateLoading,  // Can attempt reload
		StateStopped,  // Can be marked as stopped
	}
}

// defineValidators sets up state transition validators
func (sm *StateMachine) defineValidators() {
	// Validate loading transition
	sm.validators["loading"] = func(entry *PluginEntry, from, to PluginState) error {
		if to == StateLoading {
			// Check dependencies are loaded
			// This would need access to the registry to check dependency states
			// For now, we'll assume dependencies are checked elsewhere
			if entry.ErrorCount > 5 {
				return fmt.Errorf("plugin has too many errors (%d), manual intervention required", entry.ErrorCount)
			}
		}
		return nil
	}

	// Validate activation transition
	sm.validators["activation"] = func(entry *PluginEntry, from, to PluginState) error {
		if to == StateActive {
			if entry.Client == nil {
				return fmt.Errorf("cannot activate plugin without RPC client")
			}
			if entry.Metadata.LoadedAt.IsZero() {
				return fmt.Errorf("plugin has not been properly loaded")
			}
		}
		return nil
	}

	// Validate stopping transition
	sm.validators["stopping"] = func(entry *PluginEntry, from, to PluginState) error {
		if to == StateStopping {
			if from != StateActive {
				return fmt.Errorf("can only stop active plugins")
			}
		}
		return nil
	}
}

// CanTransition checks if a state transition is valid
func (sm *StateMachine) CanTransition(from, to PluginState) bool {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	validStates, exists := sm.transitions[from]
	if !exists {
		return false
	}

	for _, state := range validStates {
		if state == to {
			return true
		}
	}

	return false
}

// Transition performs a state transition with validation
func (sm *StateMachine) Transition(entry *PluginEntry, to PluginState, reason string) error {
	if entry == nil {
		return fmt.Errorf("plugin entry cannot be nil")
	}

	sm.mu.Lock()
	defer sm.mu.Unlock()

	from := entry.State

	// Check if transition is valid
	if !sm.canTransitionInternal(from, to) {
		return fmt.Errorf("invalid state transition from %s to %s", from, to)
	}

	// Run validators
	for name, validator := range sm.validators {
		if err := validator(entry, from, to); err != nil {
			return fmt.Errorf("validation '%s' failed: %w", name, err)
		}
	}

	// Create transition record
	transition := StateTransition{
		From:      from,
		To:        to,
		Timestamp: time.Now(),
		Reason:    reason,
	}

	// Run transition handlers
	handlerKey := fmt.Sprintf("%s->%s", from, to)
	if handler, exists := sm.handlers[handlerKey]; exists {
		if err := handler(entry, transition); err != nil {
			transition.Error = err
			entry.StateHistory = append(entry.StateHistory, transition)
			return fmt.Errorf("transition handler failed: %w", err)
		}
	}

	// Update state
	entry.State = to
	entry.StateHistory = append(entry.StateHistory, transition)

	// Clear errors on successful activation
	if to == StateActive {
		entry.ErrorCount = 0
		entry.LastError = nil
	}

	return nil
}

// canTransitionInternal is an internal helper for checking transitions
func (sm *StateMachine) canTransitionInternal(from, to PluginState) bool {
	validStates, exists := sm.transitions[from]
	if !exists {
		return false
	}

	for _, state := range validStates {
		if state == to {
			return true
		}
	}

	return false
}

// RegisterHandler registers a handler for a specific state transition
func (sm *StateMachine) RegisterHandler(from, to PluginState, handler StateHandler) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	key := fmt.Sprintf("%s->%s", from, to)
	sm.handlers[key] = handler
}

// RegisterValidator registers a validator for state transitions
func (sm *StateMachine) RegisterValidator(name string, validator StateValidator) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	sm.validators[name] = validator
}

// GetValidTransitions returns the valid transitions from a given state
func (sm *StateMachine) GetValidTransitions(from PluginState) []PluginState {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	transitions, exists := sm.transitions[from]
	if !exists {
		return []PluginState{}
	}

	// Return a copy to prevent external modification
	result := make([]PluginState, len(transitions))
	copy(result, transitions)

	return result
}

// ForceTransition forces a state transition without validation (emergency use only)
func (sm *StateMachine) ForceTransition(entry *PluginEntry, to PluginState, reason string) {
	if entry == nil {
		return
	}

	sm.mu.Lock()
	defer sm.mu.Unlock()

	from := entry.State

	// Create transition record
	transition := StateTransition{
		From:      from,
		To:        to,
		Timestamp: time.Now(),
		Reason:    fmt.Sprintf("FORCED: %s", reason),
	}

	// Update state
	entry.State = to
	entry.StateHistory = append(entry.StateHistory, transition)
}

// GetStateStats returns statistics about state transitions
func (sm *StateMachine) GetStateStats(entry *PluginEntry) map[string]interface{} {
	if entry == nil {
		return nil
	}

	sm.mu.RLock()
	defer sm.mu.RUnlock()

	stats := map[string]interface{}{
		"current_state":     entry.State.String(),
		"total_transitions": len(entry.StateHistory),
		"error_count":       entry.ErrorCount,
	}

	// Calculate time in each state
	timeInState := make(map[string]time.Duration)
	for i := 0; i < len(entry.StateHistory)-1; i++ {
		current := entry.StateHistory[i]
		next := entry.StateHistory[i+1]
		duration := next.Timestamp.Sub(current.Timestamp)
		state := current.To.String()
		timeInState[state] += duration
	}

	// Add time in current state
	if len(entry.StateHistory) > 0 {
		last := entry.StateHistory[len(entry.StateHistory)-1]
		currentDuration := time.Since(last.Timestamp)
		timeInState[last.To.String()] += currentDuration
	}

	stats["time_in_state"] = timeInState

	// Count transitions by type
	transitionCounts := make(map[string]int)
	for _, transition := range entry.StateHistory {
		key := fmt.Sprintf("%s->%s", transition.From, transition.To)
		transitionCounts[key]++
	}
	stats["transition_counts"] = transitionCounts

	// Find longest state duration
	var longestState string
	var longestDuration time.Duration
	for state, duration := range timeInState {
		if duration > longestDuration {
			longestState = state
			longestDuration = duration
		}
	}
	stats["longest_state"] = longestState
	stats["longest_duration_ms"] = longestDuration.Milliseconds()

	return stats
}
