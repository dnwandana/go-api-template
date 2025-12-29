package models

import (
	"time"
)

// User represents a user in the system
type User struct {
	ID        string    `json:"id"`
	Username  string    `json:"username"`
	Password  string    `json:"-"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// UserRepository defines the interface for user data access operations
type UserRepository interface {
	// Create adds a new user to the database
	Create(user *User) error
	// FindByUsername retrieves a user by their username
	FindByUsername(username string) (*User, error)
	// FindByID retrieves a user by their id
	FindByID(id string) (*User, error)
}
