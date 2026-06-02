# Backend Architecture

## Принцип

Четыре слоя, каждый знает только о нижележащем:

```
handlers → repository → models
routes   → handlers
main     → routes + DB pool
```

## Правила слоёв

### main.go
- Читает `DATABASE_URL` из env (`os.Getenv`)
- Создаёт pgxpool
- Передаёт pool в репозиторий
- Регистрирует маршруты через `routes.Setup`
- Запускает `router.Run`

### models/
- Только Go-структуры
- Нет методов, нет бизнес-логики
- Теги только `json:` — никаких `db:` или `gorm:`

### repository/
- Принимает `*pgxpool.Pool` в конструкторе
- Все SQL-запросы — здесь и только здесь
- Возвращает модели или ошибки — никакого JSON

### handlers/
- Принимает репозиторий через интерфейс или конкретный тип
- Парсит `gin.Context`, вызывает репо, отдаёт `c.JSON`
- Не содержит SQL

### routes/
- Функция `Setup(router *gin.Engine, ...deps)` 
- Только `router.GET(...)`, `router.POST(...)` и т.д.

## Добавление новой таблицы

1. Миграция в `migrations/` (goose)
2. Структура в `internal/models/`
3. Репозиторий в `internal/repository/`
4. Хендлер в `internal/handlers/`
5. Маршрут в `internal/routes/`

Порядок строгий — сверху вниз, без пропусков.

## Что запрещено

- GORM и любые ORM
- Хардкод строк подключения к БД
- SQL в хендлерах
- Бизнес-логика в репозитории
- Глобальные переменные для пула БД
