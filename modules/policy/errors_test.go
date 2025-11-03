package policy

import (
	"errors"
	"testing"
)

func TestPolicyError_Error(t *testing.T) {
	tests := []struct {
		name     string
		err      *PolicyError
		expected string
	}{
		{
			name: "with underlying error",
			err: &PolicyError{
				Op:      "Evaluate",
				Policy:  "UserPolicy",
				Message: "evaluation failed",
				Err:     errors.New("underlying error"),
			},
			expected: "Evaluate: evaluation failed (policy: UserPolicy): underlying error",
		},
		{
			name: "without underlying error",
			err: &PolicyError{
				Op:      "Parse",
				Policy:  "ArticlePolicy",
				Message: "parsing failed",
				Err:     nil,
			},
			expected: "Parse: parsing failed (policy: ArticlePolicy)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.err.Error()
			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}

func TestPolicyError_Unwrap(t *testing.T) {
	underlyingErr := errors.New("underlying error")

	err := &PolicyError{
		Op:      "Evaluate",
		Policy:  "TestPolicy",
		Message: "test",
		Err:     underlyingErr,
	}

	unwrapped := err.Unwrap()
	if unwrapped != underlyingErr {
		t.Error("expected Unwrap to return underlying error")
	}
}

func TestNewPolicyError(t *testing.T) {
	underlyingErr := errors.New("test error")

	err := NewPolicyError("TestOp", "TestPolicy", "test message", underlyingErr)

	if err.Op != "TestOp" {
		t.Errorf("expected Op TestOp, got %s", err.Op)
	}

	if err.Policy != "TestPolicy" {
		t.Errorf("expected Policy TestPolicy, got %s", err.Policy)
	}

	if err.Message != "test message" {
		t.Errorf("expected Message 'test message', got %s", err.Message)
	}

	if err.Err != underlyingErr {
		t.Error("expected Err to be underlyingErr")
	}
}

func TestPredefinedErrors(t *testing.T) {
	// Test that predefined errors exist
	if ErrPolicyNotFound == nil {
		t.Error("ErrPolicyNotFound should not be nil")
	}

	if ErrInvalidPolicy == nil {
		t.Error("ErrInvalidPolicy should not be nil")
	}

	if ErrPolicyExists == nil {
		t.Error("ErrPolicyExists should not be nil")
	}

	if ErrPermissionDenied == nil {
		t.Error("ErrPermissionDenied should not be nil")
	}

	if ErrInvalidRequest == nil {
		t.Error("ErrInvalidRequest should not be nil")
	}

	if ErrNoRoles == nil {
		t.Error("ErrNoRoles should not be nil")
	}

	if ErrNoPermissions == nil {
		t.Error("ErrNoPermissions should not be nil")
	}
}
