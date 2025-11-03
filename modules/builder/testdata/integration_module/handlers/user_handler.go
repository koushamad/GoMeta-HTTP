package handlers

import "github.com/test/integration/models"

// GetUser retrieves a user by ID
func GetUser(id int) *models.User {
	return models.NewUser(id, "Test User", "test@example.com")
}

// GetUsers retrieves all users
func GetUsers() []*models.User {
	return []*models.User{
		models.NewUser(1, "Alice", "alice@example.com"),
		models.NewUser(2, "Bob", "bob@example.com"),
	}
}

// CreateUser creates a new user
func CreateUser(name, email string) *models.User {
	return models.NewUser(0, name, email)
}
