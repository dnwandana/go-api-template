package postgres

import (
	"database/sql"
	"regexp"
	"testing"
	"time"

	"github.com/dnwandana/go-api-template/internal/models"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
)

// TestUserCreate tests the create method of UserRepository
func TestUserCreate(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	repo := NewUserRepository(db)

	user := &models.User{
		ID:        "user-123",
		Username:  "testuser",
		Password:  "hashedpassword",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// expect insert query
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO users")).
		WithArgs(user.ID, user.Username, user.Password, user.CreatedAt, user.UpdatedAt).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = repo.Create(user)
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestUserFindByUsername tests the FindByUsername method of UserRepository
func TestUserFindByUsername(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	repo := NewUserRepository(db)

	rows := sqlmock.NewRows([]string{"id", "username", "password", "created_at", "updated_at"}).
		AddRow("user-123", "testuser", "hashed", time.Now(), time.Now())

	// expect select query
	mock.ExpectQuery(regexp.QuoteMeta("SELECT id, username, password, created_at, updated_at FROM users WHERE username = $1")).
		WithArgs("testuser").
		WillReturnRows(rows)

	user, err := repo.FindByUsername("testuser")
	assert.NoError(t, err)
	assert.NotNil(t, user)
	assert.Equal(t, "testuser", user.Username)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestUserFindByUsernameNotFound tests the behavior when a user is not found by username
func TestUserFindByUsernameNotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	repo := NewUserRepository(db)

	// expect select query returning no rows
	mock.ExpectQuery(regexp.QuoteMeta("SELECT id, username, password, created_at, updated_at FROM users WHERE username = $1")).
		WithArgs("unknown").
		WillReturnError(sql.ErrNoRows)

	user, err := repo.FindByUsername("unknown")
	assert.NoError(t, err)
	assert.Nil(t, user)
	assert.NoError(t, mock.ExpectationsWereMet())
}
