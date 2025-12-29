package routes

import (
	"net/http"

	"github.com/dnwandana/go-api-template/internal/config"
	"github.com/dnwandana/go-api-template/internal/controllers"
	"github.com/dnwandana/go-api-template/internal/middleware"
)

// RegisterRoutes configures the application routes and handlers
func RegisterRoutes(mux *http.ServeMux, cfg *config.Config, authController *controllers.AuthController, todoController *controllers.TodoController) {
	// auth routes
	mux.HandleFunc("POST /api/auth/signup", authController.Signup)
	mux.HandleFunc("POST /api/auth/signin", authController.Signin)
	mux.HandleFunc("POST /api/auth/refresh", middleware.RequireRefreshToken(cfg.RefreshTokenSecret, authController.RefreshAccessToken))

	// todo routes
	mux.HandleFunc("GET /api/todos", middleware.RequireAccessToken(cfg.AccessTokenSecret, todoController.GetTodos))
	mux.HandleFunc("POST /api/todos", middleware.RequireAccessToken(cfg.AccessTokenSecret, todoController.CreateTodo))
	mux.HandleFunc("DELETE /api/todos", middleware.RequireAccessToken(cfg.AccessTokenSecret, todoController.DeleteTodos))

	mux.HandleFunc("GET /api/todos/{todo_id}", middleware.RequireAccessToken(cfg.AccessTokenSecret, todoController.GetTodo))
	mux.HandleFunc("PUT /api/todos/{todo_id}", middleware.RequireAccessToken(cfg.AccessTokenSecret, todoController.UpdateTodo))
	mux.HandleFunc("DELETE /api/todos/{todo_id}", middleware.RequireAccessToken(cfg.AccessTokenSecret, todoController.DeleteTodo))
}
