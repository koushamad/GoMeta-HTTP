package testdata

import "fmt"

// Order has issues that go vet will catch
type Order struct {
	ID     int64
	Amount float64
}

// PrintOrder has a Printf formatting issue
func PrintOrder(o *Order) {
	// Wrong format specifier - vet will catch this
	fmt.Printf("Order ID: %s, Amount: %d\n", o.ID, o.Amount)
}

// CompareOrders has unreachable code
func CompareOrders(o1, o2 *Order) bool {
	return true
	// Unreachable code - vet will catch this
	if o1.ID == o2.ID {
		return true
	}
	return false
}
