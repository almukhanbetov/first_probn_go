# Migrations (goose)

## Инструмент

**goose** — SQL-миграции без кодогенерации.

## Формат файла

```
migrations/<version>_<description>.sql
```

Пример: `migrations/00001_create_shpors.sql`

## Структура файла

```sql
-- +goose Up
CREATE TABLE shpors (
    id          SERIAL PRIMARY KEY,
    title       TEXT NOT NULL,
    description TEXT
);

-- +goose Down
DROP TABLE IF EXISTS shpors;
```

Секции `-- +goose Up` и `-- +goose Down` обязательны.

## Команды

```bash
# Применить все миграции
goose -dir migrations postgres "$DATABASE_URL" up

# Откатить последнюю
goose -dir migrations postgres "$DATABASE_URL" down

# Статус
goose -dir migrations postgres "$DATABASE_URL" status
```

## Правила

- Одна миграция = одно изменение схемы
- Нумерация пятизначная: `00001`, `00002`, ...
- Уже применённые миграции не редактировать — создавать новую
- `Down` всегда писать — даже если откат маловероятен
- Индексы создавать отдельной миграцией после таблицы

## Добавление новой таблицы

1. Создать файл `migrations/<next_version>_create_<table>.sql`
2. Написать `Up` (CREATE TABLE) и `Down` (DROP TABLE)
3. Применить: `goose ... up`
4. Создать модель в `internal/models/`
