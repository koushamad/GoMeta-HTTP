package testdata

// Invoice is a simple model for testing
type Invoice struct {
	ID     int64
	Amount float64
	Paid   bool
}

// Calculate calculates total (intentionally buggy for tests)
func Calculate(amount float64) float64 {
	// This has a bug - returns wrong value
	return amount * 0.5 // Should be amount, not amount * 0.5
}
