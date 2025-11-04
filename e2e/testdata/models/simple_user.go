package models

// User represents a simple user model for E2E testing
type User struct {
	ID        int64  `json:"id" db:"id"`
	Username  string `json:"username" db:"username" validate:"required,min=3,max=50"`
	Email     string `json:"email" db:"email" validate:"required,email"`
	FirstName string `json:"first_name" db:"first_name"`
	LastName  string `json:"last_name" db:"last_name"`
	Active    bool   `json:"active" db:"active"`
}
