# Сервис регистрации пользователей

Простой сервис регистрации пользователей, реализованный в стиле Hexagonal Architecture на Go.

## Архитектура

Проект следует принципам Hexagonal Architecture (Ports and Adapters):

### Домен (Domain)
- `internal/domain/user.go` - доменная модель пользователя

### Порт (Ports)
- `internal/ports/repository.go` - интерфейс репозитория
- `internal/ports/email.go` - интерфейс email сервиса

### Приложение (Application)
- `internal/application/registration_service.go` - бизнес-логика регистрации

### Адаптеры (Adapters)
- `internal/adapters/postgres/user_repository.go` - PostgreSQL адаптер
- `internal/adapters/smtp/email_service.go` - SMTP адаптер
- `internal/adapters/http/` - HTTP адаптеры

### Инфраструктура (Infrastructure)
- `internal/infrastructure/database.go` - подключение к БД

## API Endpoints

### POST /register
Регистрирует нового пользователя

**Request Body:**
```json
{
  "email": "user@example.com",
  "password": "password123",
  "name": "Иван Иванов"
}
```

**Response:**
```json
{
  "id": "uuid-string",
  "email": "user@example.com",
  "name": "Иван Иванов",
  "message": "Пользователь успешно зарегистрирован"
}
```

### GET /health
Проверка состояния сервиса

## Установка и запуск

### Предварительные требования
- Go 1.21+
- PostgreSQL
- SMTP сервер (например, Gmail)

### 1. Клонирование и установка зависимостей
```bash
git clone <repository-url>
cd user-registration-service
go mod tidy
```

### 2. Настройка базы данных
Создайте базу данных PostgreSQL:
```sql
CREATE DATABASE user_registration;
```

### 3. Настройка переменных окружения
Скопируйте `config.env` и настройте параметры:
```bash
cp config.env .env
```

Отредактируйте `.env` файл:
```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=user_registration
DB_SSL_MODE=disable

SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USERNAME=your-email@gmail.com
SMTP_PASSWORD=your-app-password
SMTP_FROM=your-email@gmail.com

SERVER_PORT=8080
```

### 4. Запуск сервиса
```bash
go run cmd/main.go
```

Сервис будет доступен по адресу: `http://localhost:8080`

## Тестирование

### Регистрация пользователя
```bash
curl -X POST http://localhost:8080/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "password123",
    "name": "Тестовый пользователь"
  }'
```

### Проверка здоровья сервиса
```bash
curl http://localhost:8080/health
```

## Особенности реализации

- **Hexagonal Architecture**: Четкое разделение на домен, порты и адаптеры
- **Безопасность**: Пароли хешируются с помощью bcrypt
- **Валидация**: Проверка email и минимальной длины пароля
- **Email уведомления**: Автоматическая отправка приветственных писем
- **CORS**: Поддержка кросс-доменных запросов
- **Конфигурация**: Гибкая настройка через переменные окружения

## Структура проекта

```
user-registration-service/
├── cmd/
│   └── main.go                 # Точка входа приложения
├── internal/
│   ├── domain/
│   │   └── user.go            # Доменная модель
│   ├── ports/
│   │   ├── repository.go      # Интерфейс репозитория
│   │   └── email.go           # Интерфейс email сервиса
│   ├── application/
│   │   └── registration_service.go # Бизнес-логика
│   ├── adapters/
│   │   ├── postgres/
│   │   │   └── user_repository.go # PostgreSQL адаптер
│   │   ├── smtp/
│   │   │   └── email_service.go   # SMTP адаптер
│   │   └── http/
│   │       ├── handlers.go    # HTTP обработчики
│   │       └── routes.go      # Маршруты
│   └── infrastructure/
│       └── database.go        # Подключение к БД
├── go.mod                     # Зависимости Go
├── config.env                 # Конфигурация
└── README.md                  # Документация
```
