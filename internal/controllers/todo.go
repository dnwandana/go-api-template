package controllers

import (
	"encoding/json"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/dnwandana/go-api-template/internal/config"
	"github.com/dnwandana/go-api-template/internal/middleware"
	"github.com/dnwandana/go-api-template/internal/models"
	"github.com/dnwandana/go-api-template/internal/utils"
	"github.com/go-playground/validator/v10"
	"golang.org/x/sync/errgroup"
)

// TodoController handles todo related requests
type TodoController struct {
	TodoRepo models.TodoRepository
	Config   *config.Config
	Validate *validator.Validate
}

// NewTodoController creates a new instance of TodoController
func NewTodoController(todoRepo models.TodoRepository, cfg *config.Config) *TodoController {
	return &TodoController{
		TodoRepo: todoRepo,
		Config:   cfg,
		Validate: validator.New(),
	}
}

// GetTodos retrieves a list of todos for the authenticated user
func (c *TodoController) GetTodos(w http.ResponseWriter, r *http.Request) {
	// get claims from context
	claims, ok := r.Context().Value(middleware.UserContextKey).(*utils.Claims)
	if !ok {
		utils.WriteError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// query params
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	sortBy := r.URL.Query().Get("sort_by")
	if sortBy == "" {
		sortBy = "updated_at"
	}

	sortOrder := r.URL.Query().Get("sort_order")
	if sortOrder == "" {
		sortOrder = "desc"
	}

	offset := (page - 1) * limit

	var g errgroup.Group
	var total int
	var todos []models.Todo

	// run count and findmany in parallel
	g.Go(func() error {
		var err error
		total, err = c.TodoRepo.Count(claims.UserID)
		return err
	})

	g.Go(func() error {
		var err error
		todos, err = c.TodoRepo.FindMany(claims.UserID, limit, offset, sortBy, sortOrder)
		return err
	})

	if err := g.Wait(); err != nil {
		utils.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if todos == nil {
		todos = []models.Todo{}
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	hasNextPage := page < totalPages
	hasPrevPage := page > 1

	pagination := map[string]any{
		"current_page":      page,
		"total_pages":       totalPages,
		"total_items":       total,
		"items_per_page":    limit,
		"has_next_page":     hasNextPage,
		"has_previous_page": hasPrevPage,
		"next_page":         nil,
		"previous_page":     nil,
	}
	if hasNextPage {
		pagination["next_page"] = page + 1
	}
	if hasPrevPage {
		pagination["previous_page"] = page - 1
	}

	// return response
	resp := utils.NewAPIResponse(utils.MsgOK, map[string]any{
		"todos":      todos,
		"pagination": pagination,
	})
	utils.WriteJSON(w, http.StatusOK, resp)
}

// GetTodo retrieves a single todo by id
func (c *TodoController) GetTodo(w http.ResponseWriter, r *http.Request) {
	// get claims from context
	claims, ok := r.Context().Value(middleware.UserContextKey).(*utils.Claims)
	if !ok {
		utils.WriteError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// get and verify todo id
	id := r.PathValue("todo_id")
	if err := utils.Validate(id); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Invalid todo_id")
		return
	}

	// find todo by id
	todo, err := c.TodoRepo.FindOne(id, claims.UserID)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if todo == nil {
		utils.WriteError(w, http.StatusNotFound, "Todo not found")
		return
	}

	// return response
	utils.WriteJSON(w, http.StatusOK, utils.NewAPIResponse(utils.MsgOK, map[string]any{"todo": todo}))
}

// CreateTodo creates a new todo
func (c *TodoController) CreateTodo(w http.ResponseWriter, r *http.Request) {
	// get claims from context
	claims, ok := r.Context().Value(middleware.UserContextKey).(*utils.Claims)
	if !ok {
		utils.WriteError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var body struct {
		Title       string  `json:"title" validate:"required"`
		Description *string `json:"description"`
		IsCompleted *bool   `json:"is_completed"`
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

	// generate todo id
	uuid, _ := utils.NewUUID()
	isCompleted := false
	if body.IsCompleted != nil {
		isCompleted = *body.IsCompleted
	}

	// create todo object
	todo := &models.Todo{
		ID:          uuid,
		UserID:      claims.UserID,
		Title:       body.Title,
		Description: body.Description,
		IsCompleted: isCompleted,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// save todo to database
	if err := c.TodoRepo.Create(todo); err != nil {
		utils.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// return response
	utils.WriteJSON(w, http.StatusCreated, utils.NewAPIResponse(utils.MsgCreated, map[string]any{"todo": todo}))
}

// UpdateTodo updates an existing todo
func (c *TodoController) UpdateTodo(w http.ResponseWriter, r *http.Request) {
	// get claims from context
	claims, ok := r.Context().Value(middleware.UserContextKey).(*utils.Claims)
	if !ok {
		utils.WriteError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// get and verify todo id
	id := r.PathValue("todo_id")
	if err := utils.Validate(id); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Invalid todo_id")
		return
	}

	var body struct {
		Title       string  `json:"title" validate:"required"`
		Description *string `json:"description"`
		IsCompleted *bool   `json:"is_completed"`
	}
	// decode request body
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// find todo by id
	todo, err := c.TodoRepo.FindOne(id, claims.UserID)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if todo == nil {
		utils.WriteError(w, http.StatusNotFound, "Todo not found")
		return
	}

	// validate input
	if err := c.Validate.Struct(body); err != nil {
		utils.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	// update todo fields
	todo.Title = body.Title
	todo.Description = body.Description
	if body.IsCompleted != nil {
		todo.IsCompleted = *body.IsCompleted
	}
	todo.UpdatedAt = time.Now()

	// save updated todo to database
	if err := c.TodoRepo.Update(todo); err != nil {
		utils.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// return response
	utils.WriteJSON(w, http.StatusOK, utils.NewAPIResponse(utils.MsgOK, map[string]any{"todo": todo}))
}

// DeleteTodo deletes a todo
func (c *TodoController) DeleteTodo(w http.ResponseWriter, r *http.Request) {
	// get claims from context
	claims, ok := r.Context().Value(middleware.UserContextKey).(*utils.Claims)
	if !ok {
		utils.WriteError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// get and verify todo id
	id := r.PathValue("todo_id")
	if err := utils.Validate(id); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Invalid todo_id")
		return
	}

	// find todo by id
	todo, err := c.TodoRepo.FindOne(id, claims.UserID)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if todo == nil {
		utils.WriteError(w, http.StatusNotFound, "Todo not found")
		return
	}

	// delete todo from database
	if err := c.TodoRepo.Delete(id, claims.UserID); err != nil {
		utils.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// return response
	utils.WriteJSON(w, http.StatusOK, utils.NewAPIResponse(utils.MsgOK, nil))
}

// DeleteTodos deletes multiple todos
func (c *TodoController) DeleteTodos(w http.ResponseWriter, r *http.Request) {
	// get claims from context
	claims, ok := r.Context().Value(middleware.UserContextKey).(*utils.Claims)
	if !ok {
		utils.WriteError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	// get ids from query params
	idsStr := r.URL.Query().Get("ids")
	if idsStr == "" {
		utils.WriteError(w, http.StatusBadRequest, "ids required")
		return
	}
	ids := strings.SplitSeq(idsStr, ",")

	// delete each todo
	for id := range ids {
		if err := utils.Validate(id); err != nil {
			utils.WriteError(w, http.StatusBadRequest, "Invalid todo_id")
			return
		}
		_ = c.TodoRepo.Delete(id, claims.UserID)
	}

	// return response
	utils.WriteJSON(w, http.StatusOK, utils.NewAPIResponse(utils.MsgOK, nil))
}
