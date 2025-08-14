# Task Manager API

REST API для управления задачами с асинхронным логированием, написанный на Go с использованием только стандартных библиотек.

## 🚀 Особенности

- **REST API** для управления задачами (CRUD операции)
- **Асинхронное логирование** через каналы и горутины
- **In-memory хранилище** с thread-safe операциями
- **Чистая архитектура** с разделением на слои
- **Graceful shutdown** с корректным завершением
- **Только стандартные библиотеки** Go
- **Docker** и **Docker Compose** для развертывания
- **Фильтрация задач** по статусу, приоритету и тегам

## 📁 Структура проекта

```
task-manager/
├── cmd/                          # Точки входа в приложение
├── internal/
│   ├── entity/                   # Доменные сущности и ошибки
│   │   ├── task.go
│   │   └── errors.go
│   ├── usecase/                  # Бизнес-логика
│   │   ├── interface.go
│   │   └── task_usecase.go
│   ├── repository/               # Слой данных
│   │   ├── interface.go
│   │   └── task_repository.go
│   ├── infrastructure/           # Внешние зависимости
│   │   ├── logger/
│   │   │   └── async_logger.go
│   │   └── storage/
│   │       └── memory_storage.go
│   ├── delivery/                 # Слой представления
│   │   └── http/
│   │       ├── handlers/
│   │       │   └── task_handler.go
│   │       └── router/
│   │           └── router.go
│   └── config/                   # Конфигурация
│       └── config.go
├── main.go                       # Главный файл
├── go.mod                        # Go модуль
├── Dockerfile                    # Docker конфигурация
├── docker-compose.yml            # Docker Compose
├── Makefile                      # Команды для сборки
├── .env                          # Переменные окружения
└── README.md                     # Документация
```

## 🛠 Установка и запуск

### Требования

- Go 1.21 или выше
- Docker и Docker Compose (для запуска в контейнере)

### Локальная разработка

1. **Клонируйте репозиторий:**
   ```bash
   git clone <repository-url>
   cd task-manager
   ```

2. **Установите зависимости:**
   ```bash
   go mod download
   ```

3. **Запустите приложение:**
   ```bash
   go run .
   ```
   
   Или используя Makefile:
   ```bash
   make run
   ```

4. **Сборка бинарника:**
   ```bash
   make build
   ```

### Запуск через Docker

1. **Быстрый запуск с Docker Compose:**
   ```bash
   docker-compose up --build
   ```
   
   Или через Makefile:
   ```bash
   make docker-run
   ```

2. **Только сборка Docker образа:**
   ```bash
   make docker-build
   ```

3. **Остановка:**
   ```bash
   make docker-stop
   ```

## 📚 API Документация

### Базовый URL
```
http://localhost:8080
```

### Endpoints

#### 1. Создание задачи
```http
POST /tasks
```

**Тело запроса:**
```json
{
  "title": "Изучить Go",
  "description": "Изучить основы языка программирования Go",
  "status": "new",
  "priority": "high",
  "due_date": "2024-12-31T23:59:59Z",
  "tags": ["programming", "learning"]
}
```

**Ответ (201 Created):**
```json
{
  "id": "a1b2c3d4e5f6g7h8i9j0",
  "title": "Изучить Go",
  "description": "Изучить основы языка программирования Go",
  "status": "new",
  "priority": "high",
  "created_at": "2024-08-14T12:00:00Z",
  "updated_at": "2024-08-14T12:00:00Z",
  "due_date": "2024-12-31T23:59:59Z",
  "tags": ["programming", "learning"]
}
```

#### 2. Получение задачи по ID
```http
GET /tasks/{id}
```

**Ответ (200 OK):**
```json
{
  "id": "a1b2c3d4e5f6g7h8i9j0",
  "title": "Изучить Go",
  "description": "Изучить основы языка программирования Go",
  "status": "new",
  "priority": "high",
  "created_at": "2024-08-14T12:00:00Z",
  "updated_at": "2024-08-14T12:00:00Z",
  "due_date": "2024-12-31T23:59:59Z",
  "tags": ["programming", "learning"]
}
```

#### 3. Получение списка задач
```http
GET /tasks
```

**Query параметры:**
- `status` - фильтр по статусу (new, in_progress, completed, cancelled, on_hold)
- `priority` - фильтр по приоритету (low, medium, high)
- `tag` - фильтр по тегу

**Примеры:**
```http
GET /tasks?status=new
GET /tasks?priority=high
GET /tasks?tag=programming
GET /tasks?status=in_progress&priority=high
```

**Ответ (200 OK):**
```json
[
  {
    "id": "a1b2c3d4e5f6g7h8i9j0",
    "title": "Изучить Go",
    "description": "Изучить основы языка программирования Go",
    "status": "new",
    "priority": "high",
    "created_at": "2024-08-14T12:00:00Z",
    "updated_at": "2024-08-14T12:00:00Z",
    "due_date": "2024-12-31T23:59:59Z",
    "tags": ["programming", "learning"]
  }
]
```

#### 4. Получение доступных статусов
```http
GET /tasks/statuses
```

**Ответ (200 OK):**
```json
["new", "in_progress", "completed", "cancelled", "on_hold"]
```

#### 5. Получение доступных приоритетов
```http
GET /tasks/priorities
```

**Ответ (200 OK):**
```json
["low", "medium", "high"]
```

#### 6. Проверка здоровья сервиса
```http
GET /health
```

**Ответ (200 OK):**
```json
{
  "status": "ok",
  "timestamp": "2024-08-14T12:00:00Z"
}
```

### Коды ошибок

- `400 Bad Request` - Неверный запрос или валидационные ошибки
- `404 Not Found` - Задача или endpoint не найден
- `405 Method Not Allowed` - Неподдерживаемый HTTP метод
- `500 Internal Server Error` - Внутренняя ошибка сервера

**Формат ответа об ошибке:**
```json
{
  "type": "validation_error",
  "message": "Task title is required"
}
```

## 🏗 Архитектура

Проект построен на принципах **Clean Architecture**:

1. **Entity Layer** (`internal/entity/`) - бизнес-сущности и правила
2. **Use Case Layer** (`internal/usecase/`) - бизнес-логика приложения
3. **Repository Layer** (`internal/repository/`) - абстракция для работы с данными
4. **Infrastructure Layer** (`internal/infrastructure/`) - внешние зависимости
5. **Delivery Layer** (`internal/delivery/`) - HTTP handlers и роутинг

### Асинхронное логирование

Система логирования работает через каналы:
- Логи отправляются в буферизованный канал
- Отдельная горутина обрабатывает логи асинхронно
- Graceful shutdown ожидает завершения обработки всех логов
- Логи выводятся в формате JSON со структурированной информацией

### In-Memory хранилище

- Thread-safe операции с использованием `sync.RWMutex`
- Собственная реализация без внешних библиотек
- Поддержка фильтрации и поиска

## 🔧 Разработка

### Полезные команды

```bash
# Форматирование кода
make fmt

# Сборка
make build

# Запуск
make run

# Тесты (если добавлены)
make test

# Линтинг (требует golangci-lint)
make lint

# Очистка
make clean

# Быстрая разработка (форматирование + сборка + запуск)
make dev

# Релизная сборка
make release
```

### Переменные окружения

- `PORT` - порт для запуска приложения (по умолчанию: 8080)

## 📖 Примеры использования

### Создание задачи
```bash
curl -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Написать документацию",
    "description": "Создать подробную документацию для API",
    "status": "new",
    "priority": "medium",
    "tags": ["documentation", "api"]
  }'
```

### Получение всех задач
```bash
curl http://localhost:8080/tasks
```

### Получение задач по статусу
```bash
curl "http://localhost:8080/tasks?status=new"
```

### Получение задачи по ID
```bash
curl http://localhost:8080/tasks/a1b2c3d4e5f6g7h8i9j0
```

## 🚦 Тестирование

Для тестирования API можно использовать:
- **curl** (примеры выше)
- **Postman** или **Insomnia**
- **httpie**: `http POST localhost:8080/tasks title="Test" description