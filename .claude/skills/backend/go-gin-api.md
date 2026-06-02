# Go Gin API

## Шаблоны кода

### Model

```go
// internal/models/shpor.go
package models

type Shpor struct {
    ID          int    `json:"id"`
    Title       string `json:"title"`
    Description string `json:"description"`
}
```

### Repository

```go
// internal/repository/shpor_repository.go
package repository

import (
    "context"
    "github.com/jackc/pgx/v5/pgxpool"
    "probn-api/internal/models"
)

type ShporRepository struct {
    db *pgxpool.Pool
}

func NewShporRepository(db *pgxpool.Pool) *ShporRepository {
    return &ShporRepository{db: db}
}

func (r *ShporRepository) GetAll(ctx context.Context) ([]models.Shpor, error) {
    rows, err := r.db.Query(ctx, "SELECT id, title, description FROM shpors")
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var shpors []models.Shpor
    for rows.Next() {
        var s models.Shpor
        if err := rows.Scan(&s.ID, &s.Title, &s.Description); err != nil {
            return nil, err
        }
        shpors = append(shpors, s)
    }
    return shpors, nil
}
```

### Handler

```go
// internal/handlers/shpor_handler.go
package handlers

import (
    "log"
    "net/http"
    "github.com/gin-gonic/gin"
    "probn-api/internal/repository"
)

type ShporHandler struct {
    repo *repository.ShporRepository
}

func NewShporHandler(repo *repository.ShporRepository) *ShporHandler {
    return &ShporHandler{repo: repo}
}

func (h *ShporHandler) GetAll(c *gin.Context) {
    shpors, err := h.repo.GetAll(c.Request.Context())
    if err != nil {
        log.Printf("GetAll shpors error: %v", err)
        c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
        return
    }
    c.JSON(http.StatusOK, shpors)
}
```

### Routes

```go
// internal/routes/routes.go
package routes

import (
    "github.com/gin-gonic/gin"
    "probn-api/internal/handlers"
)

func Setup(router *gin.Engine, shporHandler *handlers.ShporHandler) {
    router.GET("/shpors", shporHandler.GetAll)
}
```

### main.go

```go
package main

import (
    "context"
    "log"
    "os"

    "github.com/gin-gonic/gin"
    "github.com/jackc/pgx/v5/pgxpool"
    "probn-api/internal/handlers"
    "probn-api/internal/repository"
    "probn-api/internal/routes"
)

func main() {
    dbURL := os.Getenv("DATABASE_URL")
    if dbURL == "" {
        log.Fatal("DATABASE_URL is not set")
    }

    pool, err := pgxpool.New(context.Background(), dbURL)
    if err != nil {
        log.Fatalf("failed to connect to database: %v", err)
    }
    defer pool.Close()

    shporRepo := repository.NewShporRepository(pool)
    shporHandler := handlers.NewShporHandler(shporRepo)

    router := gin.Default()
    routes.Setup(router, shporHandler)

    port := os.Getenv("PORT")
    if port == "" {
        port = "8080"
    }
    router.Run(":" + port)
}
```

## Именование

| Элемент         | Шаблон                        |
|-----------------|-------------------------------|
| Файл модели     | `internal/models/<name>.go`   |
| Файл репо       | `internal/repository/<name>_repository.go` |
| Файл хендлера   | `internal/handlers/<name>_handler.go` |
| Тип репо        | `<Name>Repository`            |
| Тип хендлера    | `<Name>Handler`               |
| Конструктор     | `New<Name>Repository/Handler` |

## JSON-ответы

- Успех: `c.JSON(http.StatusOK, data)`
- Ошибка клиента: `c.JSON(http.StatusBadRequest, gin.H{"error": "..."})`
- Ошибка сервера: `c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})`
- Детали ошибки логировать через `log.Printf`, не отдавать клиенту
