.PHONY: build run test clean docker-build docker-run docker-stop lint fmt

# Переменные
BINARY_NAME=task-manager
DOCKER_IMAGE=task-manager:latest
PORT=8080

# Сборка приложения
build:
	@echo "Building application..."
	go build -o bin/$(BINARY_NAME) .

# Запуск приложения локально
run:
	@echo "Running application..."
	PORT=$(PORT) go run .

# Запуск тестов
test:
	@echo "Running tests..."
	go test -v ./...

# Очистка билдов
clean:
	@echo "Cleaning up..."
	rm -rf bin/
	docker rmi $(DOCKER_IMAGE) 2>/dev/null || true

# Сборка Docker образа
docker-build:
	@echo "Building Docker image..."
	docker build -t $(DOCKER_IMAGE) .

# Запуск через Docker Compose
docker-run:
	@echo "Starting application with Docker Compose..."
	docker-compose up --build

# Остановка Docker Compose
docker-stop:
	@echo "Stopping Docker Compose..."
	docker-compose down

# Линтинг кода (требует golangci-lint)
lint:
	@echo "Running linter..."
	golangci-lint run

# Форматирование кода
fmt:
	@echo "Formatting code..."
	go fmt ./...
	go mod tidy

# Установка зависимостей для разработки
dev-deps:
	@echo "Installing development dependencies..."
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Быстрая разработка (форматирование + сборка + запуск)
dev: fmt build run

# Создание релиза
release: clean fmt lint test build
	@echo "Release build completed successfully!"