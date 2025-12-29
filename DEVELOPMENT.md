# Development Guide

## Adding a New Entity

To extend the application with a new entity (e.g., `Product`), follow this workflow:

### 1. Define Model and Interface

Create a new file `internal/models/product.go`. Define the data structure and the repository interface for data access.

```go
package models

type Product struct {
    ID    string `json:"id"`
    Name  string `json:"name"`
    Price int64  `json:"price"`
}

type ProductRepository interface {
    FindAll() ([]Product, error)
    Create(product *Product) error
}
```

### 2. Implement Repository

Create `internal/repositories/postgres/product_repository.go`. Implement the repository interface using `database/sql`.

```go
package postgres

import (
    "database/sql"
    "github.com/dnwandana/go-api-template/internal/models"
)

type ProductRepository struct {
    DB *sql.DB
}

func NewProductRepository(db *sql.DB) *ProductRepository {
    return &ProductRepository{DB: db}
}

func (r *ProductRepository) FindAll() ([]models.Product, error) {
    // Implementation logic
    return []models.Product{}, nil
}

func (r *ProductRepository) Create(p *models.Product) error {
    // Implementation logic
    return nil
}
```

### 3. Implement Controller

Create `internal/controllers/product.go`. Inject the repository interface to decouple the controller from the data access implementation.

```go
package controllers

import (
    "net/http"
    "github.com/dnwandana/go-api-template/internal/models"
    "github.com/dnwandana/go-api-template/internal/utils"
)

type ProductController struct {
    Repo models.ProductRepository
}

func NewProductController(repo models.ProductRepository) *ProductController {
    return &ProductController{Repo: repo}
}

func (c *ProductController) GetProducts(w http.ResponseWriter, r *http.Request) {
    products, _ := c.Repo.FindAll()
    utils.WriteJSON(w, http.StatusOK, map[string]any{"data": products})
}
```

### 4. Register Routes

Update `internal/routes/router.go` to map the new controller methods to HTTP endpoints.

```go
// Update the function signature to accept the new controller
func RegisterRoutes(mux *http.ServeMux, cfg *config.Config, ..., productController *controllers.ProductController) {
    // ... existing routes
    mux.HandleFunc("GET /api/products", productController.GetProducts)
}
```

### 5. Dependency Injection

Update `cmd/server/main.go` to initialize the new components and inject them.

```go
func main() {
    // ... existing setup

    // Initialize Repository
    productRepo := postgres.NewProductRepository(database.DB)

    // Initialize Controller
    productController := controllers.NewController(productRepo)

    // Register Routes
    routes.RegisterRoutes(mux, cfg, authController, todoController, productController)

    // ... start server
}
```

## Testing

This project uses the standard `testing` package along with `testify` for assertions and mocking.

### Running Tests

To run all tests in the project, execute the following command from the root directory:

```bash
go test ./...
```

This will run tests for all packages, including:

- `internal/controllers`: Unit tests for HTTP handlers.
- `internal/repositories/postgres`: Integration/Unit tests for database repositories.
- `internal/utils`: Tests for utility functions (e.g., JWT, UUID).

To run tests with verbose output:

```bash
go test -v ./...
```

### Writing Tests

- Place test files alongside the source files (e.g., `todo_controller_test.go` next to `todo_controller.go`).
- Use `t.Run` for subtests to organize test cases.
- Use `github.com/stretchr/testify/assert` for readable assertions.
- Use `github.com/DATA-DOG/go-sqlmock` for mocking database interactions in repository tests.
