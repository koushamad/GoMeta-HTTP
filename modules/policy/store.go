package policy

import (
	"fmt"
	"sync"
)

// PolicyStore provides thread-safe in-memory storage for policies
type PolicyStore struct {
	mu       sync.RWMutex
	policies map[string]*Policy  // key: policy name
	index    map[string][]string // resource -> policy names
}

// NewPolicyStore creates a new policy store
func NewPolicyStore() *PolicyStore {
	return &PolicyStore{
		policies: make(map[string]*Policy),
		index:    make(map[string][]string),
	}
}

// AddPolicy adds a policy to the store
func (s *PolicyStore) AddPolicy(policy *Policy) error {
	if policy == nil {
		return fmt.Errorf("policy cannot be nil")
	}

	if policy.Name == "" {
		return fmt.Errorf("policy name cannot be empty")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// Store policy
	s.policies[policy.Name] = policy

	// Update index
	if _, ok := s.index[policy.Resource]; !ok {
		s.index[policy.Resource] = []string{}
	}

	// Check if policy name already in index
	found := false
	for _, name := range s.index[policy.Resource] {
		if name == policy.Name {
			found = true
			break
		}
	}

	if !found {
		s.index[policy.Resource] = append(s.index[policy.Resource], policy.Name)
	}

	return nil
}

// GetPolicy retrieves a policy by name
func (s *PolicyStore) GetPolicy(name string) (*Policy, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	policy, ok := s.policies[name]
	if !ok {
		return nil, fmt.Errorf("policy %s not found", name)
	}

	return policy, nil
}

// GetPoliciesByResource retrieves all policies for a resource
func (s *PolicyStore) GetPoliciesByResource(resource string) ([]*Policy, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	names, ok := s.index[resource]
	if !ok {
		return []*Policy{}, nil
	}

	policies := make([]*Policy, 0, len(names))
	for _, name := range names {
		if policy, ok := s.policies[name]; ok {
			policies = append(policies, policy)
		}
	}

	return policies, nil
}

// ListPolicies returns all policies
func (s *PolicyStore) ListPolicies() []*Policy {
	s.mu.RLock()
	defer s.mu.RUnlock()

	policies := make([]*Policy, 0, len(s.policies))
	for _, policy := range s.policies {
		policies = append(policies, policy)
	}

	return policies
}

// DeletePolicy removes a policy by name
func (s *PolicyStore) DeletePolicy(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	policy, ok := s.policies[name]
	if !ok {
		return fmt.Errorf("policy %s not found", name)
	}

	// Remove from policies map
	delete(s.policies, name)

	// Remove from index
	if names, ok := s.index[policy.Resource]; ok {
		newNames := make([]string, 0, len(names)-1)
		for _, n := range names {
			if n != name {
				newNames = append(newNames, n)
			}
		}
		s.index[policy.Resource] = newNames
	}

	return nil
}

// Count returns the number of policies
func (s *PolicyStore) Count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return len(s.policies)
}

// Clear removes all policies
func (s *PolicyStore) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.policies = make(map[string]*Policy)
	s.index = make(map[string][]string)
}

// HasPolicy checks if a policy exists
func (s *PolicyStore) HasPolicy(name string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	_, ok := s.policies[name]
	return ok
}
