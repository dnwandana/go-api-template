package postgres

import (
	"regexp"
	"testing"
	"time"

	"github.com/dnwandana/go-api-template/internal/models"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
)

// TestTodoCount tests the count method of TodoRepository
func TestTodoCount(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	repo := NewTodoRepository(db)

	// expect count query
	mock.ExpectQuery(regexp.QuoteMeta("SELECT COUNT(*) FROM todos WHERE user_id = $1")).
		WithArgs("user-123").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(5))

	count, err := repo.Count("user-123")
	assert.NoError(t, err)
	assert.Equal(t, 5, count)
}

// TestTodoFindMany tests the findmany method of TodoRepository
func TestTodoFindMany(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	repo := NewTodoRepository(db)
	now := time.Now()

	rows := sqlmock.NewRows([]string{"id", "user_id", "title", "description", "is_completed", "created_at", "updated_at"}).
		AddRow("todo-1", "user-123", "Title 1", nil, false, now, now).
		AddRow("todo-2", "user-123", "Title 2", "Desc", true, now, now)

	// note: the query uses sprintf, so we match parts of it or the exact resolved string if we knew it exactly.
	// since regex is used, we match keywords.
	mock.ExpectQuery(regexp.QuoteMeta("SELECT id, user_id, title, description, is_completed, created_at, updated_at FROM todos WHERE user_id = $1 ORDER BY updated_at desc LIMIT $2 OFFSET $3")).
		WithArgs("user-123", 10, 0).
		WillReturnRows(rows)

	todos, err := repo.FindMany("user-123", 10, 0, "updated_at", "desc")
	assert.NoError(t, err)
	assert.Len(t, todos, 2)
	assert.Equal(t, "Title 1", todos[0].Title)
}

// TestTodoCreate tests the create method of TodoRepository
func TestTodoCreate(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	repo := NewTodoRepository(db)

	todo := &models.Todo{
		ID:          "todo-1",
		UserID:      "user-123",
		Title:       "Test Todo",
		IsCompleted: false,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// expect insert query
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO todos")).
		WithArgs(todo.ID, todo.UserID, todo.Title, todo.Description, todo.IsCompleted, todo.CreatedAt, todo.UpdatedAt).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = repo.Create(todo)
	assert.NoError(t, err)
}
