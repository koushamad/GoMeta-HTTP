package models

// Product represents a product in inventory
type Product struct {
	// ID is the unique identifier
	ID int `json:"id" db:"id"`

	// Name is the product name
	Name string `json:"name" db:"name"`

	// Price is in cents
	Price int64 `json:"price" db:"price"`

	// InStock indicates availability
	InStock bool `json:"in_stock" db:"in_stock"`
}
