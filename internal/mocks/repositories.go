package mocks

import (
	"github.com/dnwandana/go-api-template/internal/models"

	"github.com/stretchr/testify/mock"
)

// MockUserRepository is a mock implementation of UserRepository for testing
type MockUserRepository struct {
	mock.Mock
}

// Create mocks the create method
func (m *MockUserRepository) Create(user *models.User) error {
	args := m.Called(user)
	return args.Error(0)
}

// FindByUsername mocks the FindByUsername method
func (m *MockUserRepository) FindByUsername(username string) (*models.User, error) {
	args := m.Called(username)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

// FindByID mocks the FindByID method
func (m *MockUserRepository) FindByID(id string) (*models.User, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

// MockTodoRepository is a mock implementation of TodoRepository for testing
type MockTodoRepository struct {
	mock.Mock
}

// Count mocks the Count method
func (m *MockTodoRepository) Count(userID string) (int, error) {
	args := m.Called(userID)
	return args.Int(0), args.Error(1)
}

// FindMany mocks the FindMany method
func (m *MockTodoRepository) FindMany(userID string, limit, offset int, sortBy, sortOrder string) ([]models.Todo, error) {
	args := m.Called(userID, limit, offset, sortBy, sortOrder)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]models.Todo), args.Error(1)
}

// FindOne mocks the FindOne method
func (m *MockTodoRepository) FindOne(id, userID string) (*models.Todo, error) {
	args := m.Called(id, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Todo), args.Error(1)
}

// Create mocks the Create method
func (m *MockTodoRepository) Create(t *models.Todo) error {
	args := m.Called(t)
	return args.Error(0)
}

// Update mocks the Update method
func (m *MockTodoRepository) Update(t *models.Todo) error {
	args := m.Called(t)
	return args.Error(0)
}

// Delete mocks the Delete method
func (m *MockTodoRepository) Delete(id, userID string) error {
	args := m.Called(id, userID)
	return args.Error(0)
}
