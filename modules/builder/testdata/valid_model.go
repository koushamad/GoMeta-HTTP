package testdata

// User represents a valid user model
type User struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Active   bool   `json:"active"`
}

// GetID returns the user ID
func (u *User) GetID() int64 {
	return u.ID
}

// IsActive checks if the user is active
func (u *User) IsActive() bool {
	return u.Active
}
