package postgres

import (
	"database/sql"

	"github.com/dnwandana/go-api-template/internal/models"
)

// UserRepository implements models.UserRepository using PostgreSQL
type UserRepository struct {
	DB *sql.DB
}

// NewUserRepository creates a new instance of UserRepository
func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{DB: db}
}

// Create adds a new user to the database
func (r *UserRepository) Create(user *models.User) error {
	query := `INSERT INTO users (id, username, password, created_at, updated_at) VALUES ($1, $2, $3, $4, $5)`
	_, err := r.DB.Exec(query, user.ID, user.Username, user.Password, user.CreatedAt, user.UpdatedAt)
	return err
}

// FindByUsername retrieves a user by their username
func (r *UserRepository) FindByUsername(username string) (*models.User, error) {
	query := `SELECT id, username, password, created_at, updated_at FROM users WHERE username = $1`
	row := r.DB.QueryRow(query, username)

	var user models.User
	err := row.Scan(&user.ID, &user.Username, &user.Password, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// FindByID retrieves a user by their id
func (r *UserRepository) FindByID(id string) (*models.User, error) {
	query := `SELECT id, username, password, created_at, updated_at FROM users WHERE id = $1`
	row := r.DB.QueryRow(query, id)

	var user models.User
	err := row.Scan(&user.ID, &user.Username, &user.Password, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}
