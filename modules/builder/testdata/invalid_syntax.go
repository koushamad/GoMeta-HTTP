package testdata

// This file contains intentional syntax errors for testing

// Product has invalid syntax
type Product struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"
	Price float64 `json:"price"`  // Missing closing backtick
}

// This function has a syntax error
func Calculate() {
	x := 10
	y = x + 5  // Undefined variable y
	return y   // Return statement in void function
}
