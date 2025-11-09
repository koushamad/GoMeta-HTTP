package validator

import "testing"

func TestValidateField(t *testing.T) {
	v := New()
	
	// Test required validation
	if err := v.ValidateField("test", "", []string{"required"}); err == nil {
		t.Error("Expected error for empty required field")
	}
	
	if err := v.ValidateField("test", "value", []string{"required"}); err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
}
