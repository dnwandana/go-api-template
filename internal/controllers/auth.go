package controllers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/dnwandana/go-api-template/internal/config"
	"github.com/dnwandana/go-api-template/internal/middleware"
	"github.com/dnwandana/go-api-template/internal/models"
	"github.com/dnwandana/go-api-template/internal/utils"
	"github.com/go-playground/validator/v10"
)

// AuthController handles authentication related requests
type AuthController struct {
	UserRepo models.UserRepository
	Config   *config.Config
	Validate *validator.Validate
}

// NewAuthController creates a new instance of AuthController
func NewAuthController(userRepo models.UserRepository, cfg *config.Config) *AuthController {
	return &AuthController{
		UserRepo: userRepo,
		Config:   cfg,
		Validate: validator.New(),
	}
}

// Signup handles user registration
func (c *AuthController) Signup(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Username string `json:"username" validate:"required,min=3"`
		Password string `json:"password" validate:"required,min=6"`
	}
	// decode request body
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// validate input
	if err := c.Validate.Struct(body); err != nil {
		utils.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	// check if user already exists
	existing, err := c.UserRepo.FindByUsername(body.Username)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if existing != nil {
		utils.WriteError(w, http.StatusConflict, "Username already exists")
		return
	}

	// hash password
	hashedPassword, err := utils.HashPassword(body.Password)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Error hashing password")
		return
	}

	// generate user id
	uuid, err := utils.NewUUID()
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Error generating ID")
		return
	}

	// create user object
	user := &models.User{
		ID:        uuid,
		Username:  body.Username,
		Password:  hashedPassword,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// save user to database
	if err := c.UserRepo.Create(user); err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Error creating user")
		return
	}

	// generate tokens
	accessToken, _ := utils.GenerateToken(user.ID, c.Config.AccessTokenSecret, c.Config.AccessTokenExpiresIn)
	refreshToken, _ := utils.GenerateToken(user.ID, c.Config.RefreshTokenSecret, c.Config.RefreshTokenExpiresIn)

	// return response
	resp := utils.NewAPIResponse(utils.MsgCreated, map[string]any{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
		"user":          user,
	})
	utils.WriteJSON(w, http.StatusCreated, resp)
}

// Signin handles user login
func (c *AuthController) Signin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Username string `json:"username" validate:"required"`
		Password string `json:"password" validate:"required"`
	}
	// decode request body
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// validate input
	if err := c.Validate.Struct(body); err != nil {
		utils.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	// find user by username
	user, err := c.UserRepo.FindByUsername(body.Username)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if user == nil {
		utils.WriteError(w, http.StatusUnauthorized, "Invalid username or password")
		return
	}

	// verify password
	match, err := utils.VerifyPassword(body.Password, user.Password)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Error verifying password")
		return
	}
	if !match {
		utils.WriteError(w, http.StatusUnauthorized, "Invalid username or password")
		return
	}

	// generate tokens
	accessToken, _ := utils.GenerateToken(user.ID, c.Config.AccessTokenSecret, c.Config.AccessTokenExpiresIn)
	refreshToken, _ := utils.GenerateToken(user.ID, c.Config.RefreshTokenSecret, c.Config.RefreshTokenExpiresIn)

	// return response
	resp := utils.NewAPIResponse(utils.MsgOK, map[string]any{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
		"user":          user,
	})
	utils.WriteJSON(w, http.StatusOK, resp)
}

// RefreshAccessToken handles access token refresh
func (c *AuthController) RefreshAccessToken(w http.ResponseWriter, r *http.Request) {
	// get claims from context
	claims, ok := r.Context().Value(middleware.UserContextKey).(*utils.Claims)
	if !ok {
		utils.WriteError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// generate new access token
	accessToken, err := utils.GenerateToken(claims.UserID, c.Config.AccessTokenSecret, c.Config.AccessTokenExpiresIn)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Error generating token")
		return
	}

	// return response
	resp := utils.NewAPIResponse(utils.MsgOK, map[string]any{
		"access_token": accessToken,
	})
	utils.WriteJSON(w, http.StatusOK, resp)
}
