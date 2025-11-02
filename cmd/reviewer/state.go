package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// State tracks the last reviewed commit for each PR
type State struct {
	// Map of PR number to last reviewed commit hash
	Reviewed map[int]string `json:"reviewed"`
	filePath string
}

// LoadState loads the state from disk, or creates a new one if it doesn't exist
func LoadState(path string) (*State, error) {
	// Ensure directory exists
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create state directory: %w", err)
	}

	// Check if file exists
	if _, err := os.Stat(path); os.IsNotExist(err) {
		// Create new state
		state := &State{
			Reviewed: make(map[int]string),
			filePath: path,
		}
		if err := state.Save(path); err != nil {
			return nil, fmt.Errorf("failed to save initial state: %w", err)
		}
		return state, nil
	}

	// Load existing state
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read state file: %w", err)
	}

	var state State
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, fmt.Errorf("failed to parse state file: %w", err)
	}

	state.filePath = path

	// Ensure map is initialized
	if state.Reviewed == nil {
		state.Reviewed = make(map[int]string)
	}

	return &state, nil
}

// Save writes the state to disk
func (s *State) Save(path string) error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal state: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write state file: %w", err)
	}

	return nil
}

// NeedsReview checks if a PR needs to be reviewed
// Returns (needsReview, reason)
func (s *State) NeedsReview(pr PullRequest) (bool, string) {
	lastReviewedCommit, exists := s.Reviewed[pr.Number]

	if !exists {
		return true, "new PR, never reviewed"
	}

	if lastReviewedCommit != pr.HeadSHA {
		return true, fmt.Sprintf("PR updated (was: %s, now: %s)", shortSHA(lastReviewedCommit), shortSHA(pr.HeadSHA))
	}

	return false, "already reviewed at current commit"
}

// shortSHA returns first 7 characters of SHA, or full SHA if shorter
func shortSHA(sha string) string {
	if len(sha) < 7 {
		return sha
	}
	return sha[:7]
}

// MarkReviewed marks a PR as reviewed at a specific commit
func (s *State) MarkReviewed(prNumber int, commitSHA string) {
	s.Reviewed[prNumber] = commitSHA
}

// GetReviewedCommit returns the last reviewed commit for a PR
func (s *State) GetReviewedCommit(prNumber int) (string, bool) {
	commit, exists := s.Reviewed[prNumber]
	return commit, exists
}

// RemovePR removes a PR from the state (e.g., when it's closed)
func (s *State) RemovePR(prNumber int) {
	delete(s.Reviewed, prNumber)
}

// Count returns the number of tracked PRs
func (s *State) Count() int {
	return len(s.Reviewed)
}
