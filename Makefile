.PHONY: test test-unit test-integration test-coverage build run clean docker-build docker-run

# Переменные
BINARY_NAME=user-registration-service
MAIN_FILE=cmd/main.go

# Тесты
test: test-unit test-integration

test-unit:
	@echo "🧪 Запуск unit тестов..."
	go test -v ./internal/domain/...
	go test -v ./internal/application/...
	go test -v ./internal/adapters/smtp/...
	go test -v ./internal/adapters/http/...

test-integration:
	@echo "🔗 Запуск интеграционных тестов..."
	go test -v ./tests/...

test-postgres:
	@echo "🗄️ Запуск тестов PostgreSQL..."
	go test -v ./internal/adapters/postgres/...

test-coverage:
	@echo "📊 Запуск тестов с покрытием..."
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "📄 Отчет о покрытии сохранен в coverage.html"

# Сборка
build:
	@echo "🔨 Сборка приложения..."
	go build -o $(BINARY_NAME) $(MAIN_FILE)

# Запуск
run:
	@echo "🚀 Запуск приложения..."
	go run $(MAIN_FILE)

# Очистка
clean:
	@echo "🧹 Очистка..."
	rm -f $(BINARY_NAME)
	rm -f coverage.out
	rm -f coverage.html

# Docker
docker-build:
	@echo "🐳 Сборка Docker образа..."
	docker build -t $(BINARY_NAME) .

docker-run:
	@echo "🐳 Запуск в Docker..."
	docker-compose up --build

docker-stop:
	@echo "🐳 Остановка Docker контейнеров..."
	docker-compose down

# Установка зависимостей
deps:
	@echo "📦 Установка зависимостей..."
	go mod tidy
	go mod download

# Проверка кода
lint:
	@echo "🔍 Проверка кода..."
	golangci-lint run

# Форматирование кода
fmt:
	@echo "✨ Форматирование кода..."
	go fmt ./...

# Валидация модуля
mod-verify:
	@echo "✅ Проверка модуля..."
	go mod verify

# Полная проверка
check: deps mod-verify fmt lint test

# Помощь
help:
	@echo "Доступные команды:"
	@echo "  test           - Запуск всех тестов"
	@echo "  test-unit      - Запуск unit тестов"
	@echo "  test-integration - Запуск интеграционных тестов"
	@echo "  test-postgres  - Запуск тестов PostgreSQL"
	@echo "  test-coverage  - Запуск тестов с покрытием"
	@echo "  build          - Сборка приложения"
	@echo "  run            - Запуск приложения"
	@echo "  clean          - Очистка файлов"
	@echo "  docker-build   - Сборка Docker образа"
	@echo "  docker-run     - Запуск в Docker"
	@echo "  docker-stop    - Остановка Docker контейнеров"
	@echo "  deps           - Установка зависимостей"
	@echo "  lint           - Проверка кода"
	@echo "  fmt            - Форматирование кода"
	@echo "  check          - Полная проверка проекта"
	@echo "  help           - Показать эту справку"
