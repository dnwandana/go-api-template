package controllers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dnwandana/go-api-template/internal/middleware"
	"github.com/dnwandana/go-api-template/internal/mocks"
	"github.com/dnwandana/go-api-template/internal/models"
	"github.com/dnwandana/go-api-template/internal/utils"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// TestGetTodos tests the GetTodos functionality
func TestGetTodos(t *testing.T) {
	mockRepo := new(mocks.MockTodoRepository)
	controller := NewTodoController(mockRepo, testConfig)

	claims := &utils.Claims{UserID: "user-1"}

	// mock count and findmany
	mockRepo.On("Count", "user-1").Return(10, nil)
	mockRepo.On("FindMany", "user-1", 10, 0, "updated_at", "desc").Return([]models.Todo{}, nil)

	req := httptest.NewRequest("GET", "/todos?page=1&limit=10", nil)
	ctx := context.WithValue(req.Context(), middleware.UserContextKey, claims)
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	controller.GetTodos(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	mockRepo.AssertExpectations(t)
}

// TestCreateTodo tests the CreateTodo functionality
func TestCreateTodo(t *testing.T) {
	mockRepo := new(mocks.MockTodoRepository)
	controller := NewTodoController(mockRepo, testConfig)

	claims := &utils.Claims{UserID: "user-1"}

	mockRepo.On("Create", mock.AnythingOfType("*models.Todo")).Return(nil)

	body := map[string]string{"title": "New Todo"}
	jsonBody, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/todos", bytes.NewBuffer(jsonBody))
	ctx := context.WithValue(req.Context(), middleware.UserContextKey, claims)
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	controller.CreateTodo(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	mockRepo.AssertExpectations(t)
}

// TestDeleteTodo tests the DeleteTodo functionality
func TestDeleteTodo(t *testing.T) {
	mockRepo := new(mocks.MockTodoRepository)
	controller := NewTodoController(mockRepo, testConfig)

	claims := &utils.Claims{UserID: "user-1"}

	todo := &models.Todo{ID: "todo-1", UserID: "user-1"}
	mockRepo.On("FindOne", "todo-1", "user-1").Return(todo, nil)
	mockRepo.On("Delete", "todo-1", "user-1").Return(nil)

	req := httptest.NewRequest("DELETE", "/todos/todo-1", nil)
	// manually set path value since we are not using the mux here
	req.SetPathValue("todo_id", "todo-1")

	ctx := context.WithValue(req.Context(), middleware.UserContextKey, claims)
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	controller.DeleteTodo(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}
