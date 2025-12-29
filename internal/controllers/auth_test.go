package controllers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/dnwandana/go-api-template/internal/config"
	"github.com/dnwandana/go-api-template/internal/middleware"
	"github.com/dnwandana/go-api-template/internal/mocks"
	"github.com/dnwandana/go-api-template/internal/models"
	"github.com/dnwandana/go-api-template/internal/utils"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

var testConfig = &config.Config{
	AccessTokenSecret:     "secret",
	RefreshTokenSecret:    "secret",
	AccessTokenExpiresIn:  "15m",
	RefreshTokenExpiresIn: "168h",
}

// TestSignup tests the Signup functionality
func TestSignup(t *testing.T) {
	mockRepo := new(mocks.MockUserRepository)
	controller := NewAuthController(mockRepo, testConfig)

	mockRepo.On("FindByUsername", "newuser").Return((*models.User)(nil), nil)
	mockRepo.On("Create", mock.AnythingOfType("*models.User")).Return(nil)

	body := map[string]string{
		"username": "newuser",
		"password": "password123",
	}
	jsonBody, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/signup", bytes.NewBuffer(jsonBody))
	w := httptest.NewRecorder()

	controller.Signup(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	mockRepo.AssertExpectations(t)
}

// TestSignupDuplicateUser tests Signup with an existing username
func TestSignupDuplicateUser(t *testing.T) {
	mockRepo := new(mocks.MockUserRepository)
	controller := NewAuthController(mockRepo, testConfig)

	existingUser := &models.User{ID: "existing"}
	mockRepo.On("FindByUsername", "existing").Return(existingUser, nil)

	body := map[string]string{
		"username": "existing",
		"password": "password123",
	}
	jsonBody, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/signup", bytes.NewBuffer(jsonBody))
	w := httptest.NewRecorder()

	controller.Signup(w, req)

	assert.Equal(t, http.StatusConflict, w.Code)
}

// TestSignin tests the Signin functionality
func TestSignin(t *testing.T) {
	mockRepo := new(mocks.MockUserRepository)
	controller := NewAuthController(mockRepo, testConfig)

	password := "password123"
	hashed, _ := utils.HashPassword(password)
	user := &models.User{ID: "user-1", Username: "user", Password: hashed}

	mockRepo.On("FindByUsername", "user").Return(user, nil)

	body := map[string]string{
		"username": "user",
		"password": "password123",
	}
	jsonBody, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/signin", bytes.NewBuffer(jsonBody))
	w := httptest.NewRecorder()

	controller.Signin(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

// TestSigninInvalidPassword tests Signin with an incorrect password
func TestSigninInvalidPassword(t *testing.T) {
	mockRepo := new(mocks.MockUserRepository)
	controller := NewAuthController(mockRepo, testConfig)

	password := "password123"
	hashed, _ := utils.HashPassword(password)
	user := &models.User{ID: "user-1", Username: "user", Password: hashed}

	mockRepo.On("FindByUsername", "user").Return(user, nil)

	body := map[string]string{
		"username": "user",
		"password": "wrongpassword",
	}
	jsonBody, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/signin", bytes.NewBuffer(jsonBody))
	w := httptest.NewRecorder()

	controller.Signin(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

// TestRefreshAccessToken tests the RefreshAccessToken functionality
func TestRefreshAccessToken(t *testing.T) {
	controller := NewAuthController(nil, testConfig)

	claims := &utils.Claims{
		UserID: "user-1",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}

	req := httptest.NewRequest("POST", "/refresh", nil)
	ctx := context.WithValue(req.Context(), middleware.UserContextKey, claims)
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	controller.RefreshAccessToken(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}
