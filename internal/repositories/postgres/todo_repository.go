package postgres

import (
	"database/sql"
	"fmt"

	"github.com/dnwandana/go-api-template/internal/models"
)

// TodoRepository implements models.TodoRepository using PostgreSQL
type TodoRepository struct {
	DB *sql.DB
}

// NewTodoRepository creates a new instance of TodoRepository
func NewTodoRepository(db *sql.DB) *TodoRepository {
	return &TodoRepository{DB: db}
}

// Count returns the total number of todos for a user
func (r *TodoRepository) Count(userID string) (int, error) {
	var count int
	err := r.DB.QueryRow("SELECT COUNT(*) FROM todos WHERE user_id = $1", userID).Scan(&count)
	return count, err
}

// FindMany retrieves a list of todos for a user with pagination and sorting
func (r *TodoRepository) FindMany(userID string, limit, offset int, sortBy, sortOrder string) ([]models.Todo, error) {
	// sanitize sort params
	validSorts := map[string]bool{"updated_at": true, "title": true}
	if !validSorts[sortBy] {
		sortBy = "updated_at"
	}
	if sortOrder != "asc" && sortOrder != "desc" {
		sortOrder = "desc"
	}

	// build the query
	query := fmt.Sprintf(`
		SELECT id, user_id, title, description, is_completed, created_at, updated_at 
		FROM todos 
		WHERE user_id = $1 
		ORDER BY %s %s 
		LIMIT $2 OFFSET $3`, sortBy, sortOrder)

	// execute the query
	rows, rErr := r.DB.Query(query, userID, limit, offset)
	if rErr != nil {
		return nil, rErr
	}
	defer rows.Close()

	// iterate over the rows and scan into todo structs
	var todos []models.Todo
	for rows.Next() {
		var t models.Todo
		if err := rows.Scan(&t.ID, &t.UserID, &t.Title, &t.Description, &t.IsCompleted, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		todos = append(todos, t)
	}
	return todos, nil
}

// FindOne retrieves a specific todo by id and user id
func (r *TodoRepository) FindOne(id, userID string) (*models.Todo, error) {
	query := `SELECT id, user_id, title, description, is_completed, created_at, updated_at FROM todos WHERE id = $1 AND user_id = $2`
	row := r.DB.QueryRow(query, id, userID)

	var t models.Todo
	err := row.Scan(&t.ID, &t.UserID, &t.Title, &t.Description, &t.IsCompleted, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &t, nil
}

// Create adds a new todo to the database
func (r *TodoRepository) Create(t *models.Todo) error {
	query := `INSERT INTO todos (id, user_id, title, description, is_completed, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7)`
	_, err := r.DB.Exec(query, t.ID, t.UserID, t.Title, t.Description, t.IsCompleted, t.CreatedAt, t.UpdatedAt)
	return err
}

// Update modifies an existing todo in the database
func (r *TodoRepository) Update(t *models.Todo) error {
	query := `UPDATE todos SET title = $1, description = $2, is_completed = $3, updated_at = $4 WHERE id = $5 AND user_id = $6`
	_, err := r.DB.Exec(query, t.Title, t.Description, t.IsCompleted, t.UpdatedAt, t.ID, t.UserID)
	return err
}

// Delete removes a todo from the database
func (r *TodoRepository) Delete(id, userID string) error {
	query := `DELETE FROM todos WHERE id = $1 AND user_id = $2`
	_, err := r.DB.Exec(query, id, userID)
	return err
}
