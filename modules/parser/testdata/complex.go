package models

// Order represents a customer order
type Order struct {
	ID       int
	UserID   int
	Items    []OrderItem
	Metadata map[string]interface{}
	Total    float64
}

// OrderItem represents an item in an order
type OrderItem struct {
	ProductID int
	Quantity  int
	Price     float64
}
