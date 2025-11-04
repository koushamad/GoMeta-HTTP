package models

// Product represents a product in the e-commerce system
// @gometa:api endpoints=crud
// @gometa:api base_path=/api/v1/products
type Product struct {
	// ID is the unique identifier
	// @gometa:api readonly=true
	ID string `json:"id"`

	// Name is the product name
	// @gometa:api required=true
	Name string `json:"name"`

	// Description is the product description
	Description string `json:"description"`

	// Price is the product price in cents
	// @gometa:api required=true min=0
	Price int64 `json:"price"`

	// InStock indicates if the product is available
	InStock bool `json:"in_stock"`

	// CreatedAt is the creation timestamp
	// @gometa:api readonly=true
	CreatedAt string `json:"created_at"`
}
