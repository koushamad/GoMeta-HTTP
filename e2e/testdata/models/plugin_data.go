package models

// DataRecord represents a data record for plugin processing
// @gometa:plugin validate=true
// @gometa:plugin transform=normalize
type DataRecord struct {
	// ID is the unique identifier
	ID string `json:"id" validate:"required,uuid"`

	// Email is the user email
	Email string `json:"email" validate:"required,email"`

	// Age must be between 18 and 120
	Age int `json:"age" validate:"gte=18,lte=120"`

	// Status must be one of: active, inactive, pending
	Status string `json:"status" validate:"oneof=active inactive pending"`
}
