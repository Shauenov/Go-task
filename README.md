# Subscription Service

REST API сервис для управления подписками пользователей. Сервис позволяет создавать, просматривать, обновлять и удалять подписки, а также рассчитывать общие затраты за определенный период с поддержкой пропорционального (pro-rated) расчета.

## 🚀 Функциональность

- **CRUD операций** для подписок (создание, чтение, обновление, удаление).
- **Расчет стоимости**:
  - Обычный расчет (полная стоимость за месяц).
  - **Pro-rated расчет**: учет фактического количества дней использования подписки в запрошенном периоде.
- **Аутентификация**: JWT middleware для защиты эндпоинтов (подготовлено к использованию).
- **Observability (Наблюдаемость)**:
  - **Prometheus Metrics**: сбор метрик HTTP запросов и бизнес-метрик на `/metrics`.
  - **Distributed Tracing**: OpenTelemetry с экспортом трейсов в Jaeger.
- **Swagger Documentation**: интерактивная документация API.
- **Docker Support**: полная контейнеризация приложения и зависимостей (PostgreSQL, Jaeger).

## 🛠 Технологический стек

- **Язык**: Go 1.24
- **Веб-фреймворк**: Chi v5
- **База данных**: PostgreSQL 15 (драйвер pgx/v5)
- **Миграции**: SQL (запускаются при старте)
- **Метрики**: Prometheus
- **Трейсинг**: OpenTelemetry, Jaeger
- **Конфигурация**: Cleanenv (ENV + YAML)
- **Тесты**: Testify, Testcontainers-go (интеграционные тесты с реальной БД)

## 📦 Быстрый старт (Docker)

Самый простой способ запустить проект — использовать Docker Compose.

### Требования
- Docker
- Docker Compose

### Запуск

```bash
# Сборка и запуск контейнеров
docker-compose up --build -d
```

После запуска сервис будет доступен по адрсу: **http://localhost:8080**

### Доступные сервисы

| Сервис | URL | Описание |
|--------|-----|----------|
| **API / Swagger** | [http://localhost:8080/](http://localhost:8080/) | Документация API и endpoints |
| **Prometheus Metrics** | [http://localhost:8080/metrics](http://localhost:8080/metrics) | Метрики приложения |
| **Jaeger UI** | [http://localhost:16686](http://localhost:16686) | Просмотр трейсов запросов |

## 🏃 Запуск локально

Если вы хотите запустить приложение без Docker Compose:

1. **Запустите PostgreSQL**:
   Приложение ожидает базу данных. Вы можете поднять только базу через docker:
   ```bash
   docker run -d --name postgres -e POSTGRES_USER=user -e POSTGRES_PASSWORD=password -e POSTGRES_DB=subscriptions -p 5432:5432 postgres:15-alpine
   ```

2. **(Опционально) Запустите Jaeger**:
   ```bash
   docker run -d --name jaeger -e COLLECTOR_ZIPKIN_HOST_PORT=:9411 -p 16686:16686 -p 14268:14268 -p 14250:14250 jaegertracing/all-in-one:latest
   ```

3. **Настройте переменные окружения** (PowerShell):
   ```powershell
   $env:PG_URL="postgres://user:password@localhost:5432/subscriptions?sslmode=disable"
   $env:JWT_SECRET="secret-key"
   $env:JAEGER_URL="http://localhost:14268/api/traces"
   ```

4. **Запустите приложение**:
   ```bash
   go run cmd/app/main.go
   ```

## 🧪 Тестирование

### Unit тесты
```bash
go test -v ./internal/service/...
```

### Интеграционные тесты
Для запуска интеграционных тестов требуется Docker (так как используется testcontainers).
```bash
go test -v ./tests/integration/...
```

## 📝 API Endpoints

Полная документация доступна в Swagger UI: [http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html)

### Основные методы:

- `POST /api/v1/subscriptions` - Создать подписку
- `GET /api/v1/subscriptions` - Получить список подписок
- `GET /api/v1/subscriptions/{id}` - Получить подписку по ID
- `PUT /api/v1/subscriptions/{id}` - Обновить подписку
- `DELETE /api/v1/subscriptions/{id}` - Удалить подписку
- `GET /api/v1/subscriptions/total` - Рассчитать общую стоимость
  - Параметры: `user_id`, `period_start`, `period_end`
  - Флаг `pro_rate=true` включает расчет по дням

## 📂 Структура проекта

```
.
├── cmd/app/            # Точка входа в приложение
├── internal/
│   ├── config/         # Загрузка конфигурации
│   ├── middleware/     # Auth, Metrics, Tracing middleware
│   ├── model/          # Структуры данных
│   ├── repository/     # Работа с базой данных (PostgreSQL)
│   ├── service/        # Бизнес-логика
│   └── transport/http/ # HTTP хендлеры и роутинг
├── migrations/         # SQL миграции
├── pkg/jwt/            # Утилиты для работы с JWT
├── tests/integration/  # Интеграционные тесты
├── Dockerfile          # Сборка образа приложения
├── docker-compose.yml  # Оркестрация сервисов
└── go.mod              # Зависимости
```
