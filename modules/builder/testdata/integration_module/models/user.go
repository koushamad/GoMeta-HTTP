package models

// User represents a user in the system
type User struct {
	ID    int
	Name  string
	Email string
}

// NewUser creates a new user instance
func NewUser(id int, name, email string) *User {
	return &User{
		ID:    id,
		Name:  name,
		Email: email,
	}
}
