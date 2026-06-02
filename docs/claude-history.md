# probn-api — История создания проекта

## Что было создано

### Инструкции для Claude (.claude/)

| Файл | Содержание |
|------|-----------|
| `.claude/CLAUDE.md` | Главные правила проекта: стек, структура, таблицы, эндпоинты |
| `.claude/skills/backend/backend-architect.md` | Архитектура слоёв, запрещённые паттерны |
| `.claude/skills/backend/go-gin-api.md` | Шаблоны кода: model / repo / handler / routes / main |
| `.claude/skills/backend/migrations.md` | Формат goose-миграций, команды, правила нумерации |

### Код проекта

| Файл | Описание |
|------|----------|
| `main.go` | Точка входа: читает `DATABASE_URL`, поднимает pgxpool, запускает Gin |
| `go.mod` | Модуль `probn-api`, зависимости: gin v1.10, pgx/v5 v5.6 |
| `migrations/00001_create_shpors.sql` | Создание таблицы `shpors` |
| `internal/models/shpor.go` | Структура `Shpor` с `json:`-тегами |
| `internal/repository/shpor_repository.go` | `GetAll` — чистый SQL через pgxpool |
| `internal/handlers/shpor_handler.go` | `GET /shpors` — парсит контекст, вызывает репо, отдаёт JSON |
| `internal/routes/routes.go` | Регистрация маршрутов в Gin |

---

## Структура проекта

```
probn-api/
├── main.go
├── go.mod
├── go.sum
├── docs/
│   └── claude-history.md
├── migrations/
│   └── 00001_create_shpors.sql
├── internal/
│   ├── models/
│   │   └── shpor.go
│   ├── repository/
│   │   └── shpor_repository.go
│   ├── handlers/
│   │   └── shpor_handler.go
│   └── routes/
│       └── routes.go
└── .claude/
    ├── CLAUDE.md
    └── skills/
        └── backend/
            ├── backend-architect.md
            ├── go-gin-api.md
            └── migrations.md
```

### Схема архитектуры

```
main.go
  └─ pgxpool.New(DATABASE_URL)
  └─ repository.NewShporRepository(pool)
  └─ handlers.NewShporHandler(repo)
  └─ routes.Setup(router, handler)
       └─ GET /shpors → handler.GetAll
            └─ repo.GetAll(ctx)
                 └─ SQL: SELECT id, title, description FROM shpors
```

---

## Команды запуска

### Установить зависимости

```bash
go mod tidy
```

### Запустить сервер

```bash
export DATABASE_URL="postgres://user:password@localhost:5432/probn?sslmode=disable"
go run main.go
```

### С кастомным портом

```bash
export DATABASE_URL="postgres://user:password@localhost:5432/probn?sslmode=disable"
export PORT=3000
go run main.go
```

### Собрать бинарник

```bash
go build -o probn-api .
DATABASE_URL="..." ./probn-api
```

### Проверить эндпоинт

```bash
curl http://localhost:8080/shpors
```

---

## Команды goose

### Установить goose

```bash
go install github.com/pressly/goose/v3/cmd/goose@latest
```

### Применить все миграции

```bash
goose -dir migrations postgres "$DATABASE_URL" up
```

### Откатить последнюю миграцию

```bash
goose -dir migrations postgres "$DATABASE_URL" down
```

### Посмотреть статус миграций

```bash
goose -dir migrations postgres "$DATABASE_URL" status
```

### Создать новую миграцию

```bash
goose -dir migrations create <name> sql
# Пример:
goose -dir migrations create add_author_to_shpors sql
# Создаст: migrations/00002_add_author_to_shpors.sql
```

---

## Что делать дальше

### 1. Настроить базу данных

- Поднять PostgreSQL локально (Docker или нативно)
- Создать базу данных `probn`
- Установить `DATABASE_URL` в env

```bash
docker run -d \
  --name probn-postgres \
  -e POSTGRES_USER=probn \
  -e POSTGRES_PASSWORD=secret \
  -e POSTGRES_DB=probn \
  -p 5432:5432 \
  postgres:16
```

### 2. Применить миграции

```bash
export DATABASE_URL="postgres://probn:secret@localhost:5432/probn?sslmode=disable"
goose -dir migrations postgres "$DATABASE_URL" up
```

### 3. Добавить тестовые данные

```sql
INSERT INTO shpors (title, description)
VALUES ('Первый шпор', 'Описание первого шпора'),
       ('Второй шпор', 'Описание второго шпора');
```

### 4. Расширить API (по очереди)

Каждый новый ресурс по схеме:

1. Миграция → `migrations/000XX_<action>.sql`
2. Модель → `internal/models/<name>.go`
3. Репозиторий → `internal/repository/<name>_repository.go`
4. Хендлер → `internal/handlers/<name>_handler.go`
5. Маршрут → `internal/routes/routes.go`

### 5. Возможные следующие эндпоинты

| Метод  | Путь          | Описание                  |
|--------|---------------|---------------------------|
| POST   | /shpors       | Создать shpor             |
| GET    | /shpors/:id   | Получить shpor по ID      |
| PUT    | /shpors/:id   | Обновить shpor            |
| DELETE | /shpors/:id   | Удалить shpor             |

### 6. Опционально

- Добавить `.env` файл + `godotenv` для локальной разработки
- Настроить `Dockerfile` и `docker-compose.yml`
- Добавить health-check эндпоинт `GET /health`
- Добавить пагинацию в `GET /shpors` (`?limit=20&offset=0`)
