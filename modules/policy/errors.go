package policy

import "fmt"

// Error types for policy module
var (
	// ErrPolicyNotFound is returned when a policy is not found
	ErrPolicyNotFound = fmt.Errorf("policy not found")

	// ErrInvalidPolicy is returned when a policy is invalid
	ErrInvalidPolicy = fmt.Errorf("invalid policy")

	// ErrPolicyExists is returned when a policy already exists
	ErrPolicyExists = fmt.Errorf("policy already exists")

	// ErrPermissionDenied is returned when a permission is denied
	ErrPermissionDenied = fmt.Errorf("permission denied")

	// ErrInvalidRequest is returned when a policy request is invalid
	ErrInvalidRequest = fmt.Errorf("invalid policy request")

	// ErrNoRoles is returned when no roles are specified
	ErrNoRoles = fmt.Errorf("no roles specified")

	// ErrNoPermissions is returned when no permissions are found
	ErrNoPermissions = fmt.Errorf("no permissions found")
)

// PolicyError represents a policy-specific error
type PolicyError struct {
	Op      string // Operation that failed
	Policy  string // Policy name
	Message string // Error message
	Err     error  // Underlying error
}

// Error implements the error interface
func (e *PolicyError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s (policy: %s): %v", e.Op, e.Message, e.Policy, e.Err)
	}
	return fmt.Sprintf("%s: %s (policy: %s)", e.Op, e.Message, e.Policy)
}

// Unwrap implements error unwrapping
func (e *PolicyError) Unwrap() error {
	return e.Err
}

// NewPolicyError creates a new PolicyError
func NewPolicyError(op, policy, message string, err error) *PolicyError {
	return &PolicyError{
		Op:      op,
		Policy:  policy,
		Message: message,
		Err:     err,
	}
}
