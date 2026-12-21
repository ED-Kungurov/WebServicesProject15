# Insurance Claims API (Билет 15)

Веб-сервис на Go для автоматизации урегулирования страховых случаев: от оформления страхового полиса и подачи заявки клиентом до проверки, расчёта выплаты и фиксации оплаты урегулировщиком.

## Описание проекта и решаемая задача

**Цель:** перевести процесс обработки страховых обращений в структурированный REST API с контролем прав доступа, строгими правилами переходов статусов и автоматическим расчётом суммы выплаты.

**Для кого сервис:**
- **Клиент (`client`)** — оформляет и просматривает страховые полисы, подаёт заявки по страховым случаям и отслеживает статус рассмотрения.
- **Урегулировщик (`adjuster`)** — рассматривает заявки, переводит их по этапам урегулирования, утверждает (вручную или по формуле) или отклоняет выплаты и фиксирует оплату.

**Какую задачу решает:** устраняет ручную обработку заявок и ошибки в суммах/статусах за счёт валидации входных данных, ограничений целостности на уровне PostgreSQL, паттерна Strategy для расчёта выплат и прозрачной истории статусов.

## Пользовательские сценарии и функциональность

1. **Регистрация и вход:** пользователь регистрируется (`POST /api/auth/register`) или входит (`POST /api/auth/login`) и получает JWT-токен (HS256) для доступа к защищённым маршрутам.
2. **Управление полисами (`policies`):**
   - создание полиса (`auto`, `health`, `property`) с лимитом покрытия, франшизой и сроком действия;
   - получение списка с фильтрацией по `?userId=` и `?status=`, просмотр полиса по `id`;
   - смена статуса (`active -> expired | cancelled`);
   - удаление полиса (если к нему не привязаны заявки).
3. **Подача страховой заявки (`claims`):**
   - клиент подаёт заявку по активному полису;
   - проверяется, что дата инцидента не в будущем и попадает в период действия полиса `[validFrom, validTo]`;
   - заявка создаётся в статусе `submitted`.
4. **Урегулирование заявки (только `adjuster`):**
   - допустимые переходы статусов:
     `submitted -> under_review -> approved | rejected`, `approved -> paid`;
   - `rejected` и `paid` — финальные статусы (`rejected -> paid` запрещён);
   - при переводе в `approved` без явного `approvedAmount` сумма рассчитывается автоматически через стратегию `PayoutCalculator`;
   - при ручном указании `approvedAmount` проверяются ограничения `<= claimedAmount` и `<= coverageLimit`;
   - при переводе в `paid` утверждённая сумма сохраняется и не может быть изменена.
5. **Документация и мониторинг:**
   - `GET /health` проверяет доступность сервиса и PostgreSQL (`Ping` с контекстом и таймаутом);
   - `GET /swagger` открывает Swagger UI с кнопкой **Authorize** (`BearerAuth`);
   - структурированное JSON-логирование запросов (`log/slog`, `X-Request-ID`) и защита от паник (`Recoverer`).

### Расчёт выплаты (паттерн Strategy)

| Тип полиса | Стратегия | Формула |
|---|---|---|
| `auto` | Безусловная франшиза | `min(max(claimedAmount - deductible, 0), coverageLimit)` |
| `health` | Франшиза + 80% покрытие | `min(max(claimedAmount - deductible, 0) * 0.8, coverageLimit)` |
| `property` | Условная франшиза | `0`, если `claimedAmount <= deductible`; иначе `min(claimedAmount, coverageLimit)` |

## Обоснование выбора технологий

- **Go (`net/http`, `http.NewServeMux`, `database/sql`, `log/slog`, `testing`):**
  - В стандартной библиотеке Go 1.24 уже есть маршрутизатор с поддержкой HTTP-методов и path-параметров (`GET /api/claims/{id}`), структурированное JSON-логирование (`log/slog`), работа с `context.Context`, graceful shutdown и фреймворк тестирования — минимум внешних зависимостей.
  - Высокая производительность, низкое потребление памяти и простая многоэтапная сборка в один статический бинарник (минимальный Docker-образ `alpine`).
  - Строгая статическая типизация и интерфейсы позволяют чисто реализовать слоистую архитектуру (`handlers -> services -> repository`), DI и паттерн Strategy.
- **PostgreSQL + `github.com/jackc/pgx/v5/stdlib`:**
  - Надёжная реляционная СУБД с поддержкой внешних ключей (`policies.user_id -> users.id`, `claims.policy_id -> policies.id`), `CHECK`-ограничений на суммы, роли, статусы и даты, индексов и транзакций.
  - Тип `NUMERIC(14, 2)` обеспечивает точное хранение денежных сумм без ошибок округления с плавающей точкой.
  - Интеграция через `database/sql` сохраняет переносимость слоя репозиториев и позволяет использовать `QueryContext`/`ExecContext` с контекстом запроса.
- **Аутентификация:** `github.com/golang-jwt/jwt/v5` (HS256) и `golang.org/x/crypto/bcrypt`.
- **Документация API:** OpenAPI 3.0.3 (`docs/openapi.yaml`) + встроенный через `//go:embed` Swagger UI на `/swagger`.

## Участники команды и роли

| Участник | Git-аккаунт | Роль и вклад |
|---|---|---|
| Эдуард Кунгуров | `ED` (`eduardkungurov5@gmail.com`) | Инициализация проекта и `config/`, HTTP-обработчики (`handlers/`), маршрутизация (`routes/`), аутентификация JWT/bcrypt и `AuthService`, middleware (`logger`, `recoverer`, `auth`, RBAC), централизованный вывод HTTP-ошибок, сборка в `main.go` |
| Никита Титов | `nikklaud` (`titnik47@gmail.com`) | Схема БД и SQL-миграции (`sql/`), подключение к PostgreSQL и автомиграции (`database/`), доменные модели (`models/`), DTO и валидация (`dto/`), доменные ошибки (`apperror/`), репозитории (`repository/`), бизнес-логика и Strategy-расчёт выплат (`services/`), OpenAPI/Swagger UI (`docs/`), `Dockerfile` и `docker-compose.yml` |

## Архитектура проекта

```text
.
├── main.go              # Точка входа, DI, автомиграции, graceful shutdown
├── config/              # Загрузка и валидация переменных окружения (.env)
├── database/            # Пул PostgreSQL (pgx/v5/stdlib), Ping и Migrate
├── sql/                 # SQL-миграции up/down (встроены через embed)
├── models/              # Доменные сущности (User, Policy, Claim) и enum-ы
├── dto/                 # Структуры запросов/ответов, JSON-теги и валидация
├── apperror/            # Единый формат прикладных ошибок и HTTP-маппинг
├── repository/          # Интерфейсы и PostgreSQL-реализации (весь SQL здесь)
├── services/            # Бизнес-логика (Auth, Policy, Claim) и Strategy
├── handlers/            # HTTP-хендлеры (без SQL и прямой работы с БД)
├── middleware/          # RequestLogger (slog), Recoverer, Auth, RequireRole
├── routes/              # Регистрация маршрутов и раздача /swagger
├── docs/                # OpenAPI 3.0.3 спецификация (openapi.yaml, embed.go)
├── Dockerfile           # Multi-stage сборка (golang:1.24-alpine -> alpine:3.21)
└── docker-compose.yml   # Сервисы postgres:16-alpine (healthcheck) и api
```

## Требования

- **Для запуска через Docker:** Docker и Docker Compose (v2).
- **Для локального запуска:** Go `1.24.2+` и PostgreSQL `16+` (или `18+`).

## Переменные окружения

Шаблон находится в `.env.example`.

| Переменная | Обязательная | По умолчанию | Описание |
|---|---|---|---|
| `APP_NAME` | нет | `Insurance Claims API` | Название сервиса в логах |
| `PORT` | нет | `:8080` | Адрес/порт HTTP-сервера |
| `DB_DSN` | да | — | Строка подключения PostgreSQL (например, `postgres://postgres:postgres@localhost:5432/insurance_claims?sslmode=disable`) |
| `JWT_SECRET` | да | — | Секрет для подписи JWT (HS256) |
| `JWT_TTL` | нет | `24h` | Время жизни JWT-токена (`time.Duration`) |

В `docker-compose.yml` также поддерживаются опциональные переменные `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB`, `POSTGRES_PORT` (по умолчанию `5432`) и `API_PORT` (по умолчанию `8080`).

## Запуск через Docker Compose (рекомендуемый способ)

Одна команда поднимает PostgreSQL 16 (с `healthcheck` и volume `pgdata`), применяет SQL-миграции из `sql/` при старте и запускает API:

```bash
docker compose up --build
```

Если порт `5432` уже занят локальным PostgreSQL:

```bash
POSTGRES_PORT=5433 docker compose up --build
```

Остановка (данные сохраняются в volume `pgdata`):

```bash
docker compose down
```

Полный сброс вместе с базой данных:

```bash
docker compose down -v
```

## Локальный запуск

1. **Подготовьте `.env`:**

   ```bash
   cp .env.example .env
   ```

   При необходимости обновите `DB_DSN` и `JWT_SECRET` в `.env`. Если `APP_NAME` содержит пробелы, оставьте его в кавычках (`APP_NAME="Insurance Claims API"`).

2. **Создайте базу данных (один раз):**

   ```bash
   createdb insurance_claims
   ```

   Если локальный PostgreSQL запущен через Homebrew и роли `postgres` ещё нет:

   ```bash
   psql -d postgres -c "CREATE ROLE postgres WITH LOGIN SUPERUSER PASSWORD 'postgres';"
   ```

3. **Запустите сервис:**

   ```bash
   go run .
   ```

   SQL-миграции `sql/*.up.sql` применятся автоматически при старте (фиксируются в таблице `schema_migrations`).

4. **Ручной откат миграций (при необходимости):**

   ```bash
   set -a && source .env && set +a
   psql "$DB_DSN" -v ON_ERROR_STOP=1 \
     -f sql/003_create_claims.down.sql \
     -f sql/002_create_policies.down.sql \
     -f sql/001_create_users.down.sql
   ```

## Тесты и проверка кода

```bash
go build ./...
go vet ./...
go test -v ./...
```

## Swagger UI

После запуска сервиса откройте в браузере:

- **Swagger UI:** http://localhost:8080/swagger
- **OpenAPI YAML:** http://localhost:8080/swagger/openapi.yaml

Чтобы выполнять защищённые запросы в Swagger UI, вызовите `POST /api/auth/login` (или `POST /api/auth/register`), скопируйте `token` и вставьте его в окно **Authorize** (без префикса `Bearer`).

## Основные эндпоинты

| Метод | URL | Доступ | Описание |
|---|---|---|---|
| `GET` | `/health` | публичный | Проверка сервиса и БД |
| `GET` | `/swagger` | публичный | Swagger UI |
| `POST` | `/api/auth/register` | публичный | Регистрация пользователя (`201`) |
| `POST` | `/api/auth/login` | публичный | Вход и выдача JWT (`200`) |
| `GET` | `/api/policies` | JWT | Список полисов (`?userId=`, `?status=`) |
| `POST` | `/api/policies` | JWT | Создать полис (`201` + `Location`) |
| `GET` | `/api/policies/{id}` | JWT | Получить полис по ID |
| `PATCH` | `/api/policies/{id}` | JWT (`adjuster`) | Сменить статус полиса |
| `DELETE` | `/api/policies/{id}` | JWT (`adjuster`) | Удалить полис (`204`) |
| `GET` | `/api/claims` | JWT | Список заявок (`?policyId=`, `?userId=`, `?status=`) |
| `POST` | `/api/claims` | JWT | Создать заявку (`201` + `Location`) |
| `GET` | `/api/claims/{id}` | JWT | Получить заявку по ID |
| `PATCH` | `/api/claims/{id}` | JWT (`adjuster`) | Сменить статус / утвердить выплату |
| `DELETE` | `/api/claims/{id}` | JWT (`adjuster`) | Удалить заявку (`204`) |

Единый формат ошибок:

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "claimedAmount: must be greater than 0"
  }
}
```

## Примеры `curl`-запросов

### 1. Проверка состояния сервиса

```bash
curl http://localhost:8080/health
```

### 2. Регистрация клиента и урегулировщика

```bash
# Регистрация клиента
curl -i -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "client@example.com",
    "password": "password123",
    "role": "client"
  }'

# Регистрация урегулировщика
curl -i -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "adjuster@example.com",
    "password": "password123",
    "role": "adjuster"
  }'
```

### 3. Вход и сохранение JWT-токенов

```bash
CLIENT_TOKEN=$(curl -s -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"client@example.com","password":"password123"}' \
  | grep -o '"token":"[^"]*"' | cut -d'"' -f4)

ADJUSTER_TOKEN=$(curl -s -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"adjuster@example.com","password":"password123"}' \
  | grep -o '"token":"[^"]*"' | cut -d'"' -f4)
```

### 4. CRUD для полисов (`/api/policies`)

```bash
# Создать полис (201 Created + заголовок Location)
curl -i -X POST http://localhost:8080/api/policies \
  -H "Authorization: Bearer $CLIENT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "userId": 1,
    "policyNumber": "POL-2026-001",
    "type": "auto",
    "coverageLimit": 500000,
    "deductible": 20000,
    "validFrom": "2026-01-01",
    "validTo": "2026-12-31"
  }'

# Список полисов с фильтром
curl -H "Authorization: Bearer $CLIENT_TOKEN" \
  "http://localhost:8080/api/policies?status=active"

# Получить полис по ID
curl -H "Authorization: Bearer $CLIENT_TOKEN" \
  http://localhost:8080/api/policies/1

# Сменить статус полиса (только adjuster)
curl -X PATCH http://localhost:8080/api/policies/1 \
  -H "Authorization: Bearer $ADJUSTER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"status": "cancelled"}'

# Удалить полис (только adjuster; 204 No Content, если нет привязанных заявок)
curl -i -X DELETE http://localhost:8080/api/policies/1 \
  -H "Authorization: Bearer $ADJUSTER_TOKEN"
```

### 5. CRUD и урегулирование заявок (`/api/claims`)

```bash
# Подать заявку по активному полису (201 Created + Location)
curl -i -X POST http://localhost:8080/api/claims \
  -H "Authorization: Bearer $CLIENT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "policyId": 1,
    "incidentDate": "2026-06-15",
    "description": "Повреждение бампера при ДТП",
    "claimedAmount": 120000
  }'

# Список заявок с фильтром
curl -H "Authorization: Bearer $ADJUSTER_TOKEN" \
  "http://localhost:8080/api/claims?status=submitted"

# Перевести заявку в рассмотрение (только adjuster)
curl -X PATCH http://localhost:8080/api/claims/1 \
  -H "Authorization: Bearer $ADJUSTER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"status": "under_review"}'

# Одобрить заявку с автоматическим расчётом выплаты (auto: 120000 - 20000 = 100000)
curl -X PATCH http://localhost:8080/api/claims/1 \
  -H "Authorization: Bearer $ADJUSTER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"status": "approved"}'

# Перевести заявку в статус paid (утверждённая сумма сохраняется)
curl -X PATCH http://localhost:8080/api/claims/1 \
  -H "Authorization: Bearer $ADJUSTER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"status": "paid"}'

# Удалить заявку (только adjuster; 204 No Content)
curl -i -X DELETE http://localhost:8080/api/claims/1 \
  -H "Authorization: Bearer $ADJUSTER_TOKEN"
```
