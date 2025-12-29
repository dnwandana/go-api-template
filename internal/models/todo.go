package models

import (
	"time"
)

// Todo represents a task in the system
type Todo struct {
	ID          string    `json:"id"`
	UserID      string    `json:"user_id"`
	Title       string    `json:"title"`
	Description *string   `json:"description"`
	IsCompleted bool      `json:"is_completed"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TodoRepository defines the interface for todo data access operations
type TodoRepository interface {
	// Count returns the total number of todos for a user
	Count(userID string) (int, error)
	// FindMany retrieves a list of todos for a user with pagination and sorting
	FindMany(userID string, limit, offset int, sortBy, sortOrder string) ([]Todo, error)
	// FindOne retrieves a specific todo by id and user id
	FindOne(id, userID string) (*Todo, error)
	// Create adds a new todo to the database
	Create(t *Todo) error
	// Update modifies an existing todo in the database
	Update(t *Todo) error
	// Delete removes a todo from the database
	Delete(id, userID string) error
}
