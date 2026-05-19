# Subscription Service

REST API для агрегации данных об онлайн-подписках пользователей: CRUDL, расчёт суммарной стоимости за период.

## Возможности

- CRUDL операции над подписками
- Фильтрация списка по `user_id` и `service_name`
- Расчёт стоимости: `price` (руб/мес) × число месяцев пересечения с периодом `from`–`to`
- PostgreSQL, миграции, логирование, Swagger, Docker Compose

## Стек

- Go 1.25
- Gin
- PostgreSQL (pgx)
- Zerolog
- Конфигурация: `.env`

## Быстрый старт (Docker)

```bash
cp .env.example .env
docker compose up --build
```

Сервис: **http://localhost:8081**  
Swagger UI: **http://localhost:8081/swagger**  
OpenAPI: **http://localhost:8081/openapi.json**  
Health: **http://localhost:8081/health**

Локальный запуск (без Docker): порт **8082** (см. `.env`), нужен Postgres на `localhost:5432`.

## API

| Метод | Путь | Описание |
|-------|------|----------|
| POST | `/api/v1/subscriptions` | Создать подписку |
| GET | `/api/v1/subscriptions` | Список (пагинация, фильтры) |
| GET | `/api/v1/subscriptions/{id}` | Получить по ID |
| PUT | `/api/v1/subscriptions/{id}` | Обновить |
| DELETE | `/api/v1/subscriptions/{id}` | Удалить |
| GET | `/api/v1/subscriptions/cost` | Суммарная стоимость за период |

### Формат дат

Даты подписки и периода расчёта — **месяц и год** в формате **`MM-YYYY`** (например `07-2025`).

Пример создания (как в ТЗ):

```json
{
  "service_name": "Yandex Plus",
  "price": 400,
  "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
  "start_date": "07-2025"
}
```

Опционально `end_date`: `"12-2025"`.

Расчёт стоимости:

```http
GET /api/v1/subscriptions/cost?user_id=<uuid>&service_name=Yandex%20Plus&from=01-2025&to=12-2025
```

Параметры `user_id`, `service_name`, `from`, `to`, `subscription_id` — опциональны.

## Конфигурация (`.env`)

| Переменная | Описание | Пример |
|------------|----------|--------|
| `DB_URL` | PostgreSQL | `postgres://app:app@localhost:5432/subscriptions?sslmode=disable` |
| `HTTP_PORT` | Порт HTTP | `8082` (локально) / `8081` (Docker) |
| `LOG_LEVEL` | Уровень zerolog | `0` |
| `LOG_FORMAT` | `json` или `console` | `json` |
| `GIN_MODE` | Режим Gin | `release` |

## Миграции

При старте приложения миграции из `migrations/` применяются автоматически.

Вручную:

```bash
migrate -path migrations -database "postgres://app:app@localhost:5432/subscriptions?sslmode=disable" up
```

## Тесты

```bash
go test ./... -count=1
```

## Лицензия

MIT
