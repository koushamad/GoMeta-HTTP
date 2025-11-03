package testdata

import "testing"

func TestCalculate(t *testing.T) {
	result := Calculate(100.0)
	expected := 100.0

	if result != expected {
		t.Errorf("Calculate(100.0) = %f, want %f", result, expected)
	}
}

func TestCalculateZero(t *testing.T) {
	result := Calculate(0.0)
	expected := 0.0

	if result != expected {
		t.Errorf("Calculate(0.0) = %f, want %f", result, expected)
	}
}
