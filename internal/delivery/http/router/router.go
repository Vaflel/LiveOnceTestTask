package router

import (
	"net/http"
	"strings"
	"time"

	"LiveOnceTestTask/internal/delivery/http/handlers"
)

// Router представляет HTTP роутер
type Router struct {
	taskHandler *handlers.TaskHandler
}

// NewRouter создает новый роутер
func NewRouter(taskHandler *handlers.TaskHandler) *Router {
	return &Router{
		taskHandler: taskHandler,
	}
}

// ServeHTTP реализует интерфейс http.Handler
func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	// Добавляем middleware для логирования и CORS
	r.loggingMiddleware(
		r.corsMiddleware(
			r.timeoutMiddleware(
				http.HandlerFunc(r.route),
			),
		),
	).ServeHTTP(w, req)
}

// route маршрутизирует запросы
func (r *Router) route(w http.ResponseWriter, req *http.Request) {
	path := req.URL.Path
	method := req.Method

	switch {
	case path == "/tasks" && method == http.MethodPost:
		r.taskHandler.CreateTask(w, req)
	case path == "/tasks" && method == http.MethodGet:
		r.taskHandler.ListTasks(w, req)
	case path == "/tasks/statuses" && method == http.MethodGet:
		r.taskHandler.GetStatuses(w, req)
	case path == "/tasks/priorities" && method == http.MethodGet:
		r.taskHandler.GetPriorities(w, req)
	case strings.HasPrefix(path, "/tasks/") && method == http.MethodGet:
		// Проверяем, что это не специальные эндпоинты
		if !strings.HasSuffix(path, "/statuses") && !strings.HasSuffix(path, "/priorities") {
			r.taskHandler.GetTask(w, req)
		} else {
			r.notFound(w, req)
		}
	case path == "/health" && method == http.MethodGet:
		r.healthCheck(w, req)
	default:
		r.notFound(w, req)
	}
}

// healthCheck обрабатывает запросы проверки здоровья
func (r *Router) healthCheck(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"ok","timestamp":"` + time.Now().Format(time.RFC3339) + `"}`))
}

// notFound обрабатывает запросы к несуществующим эндпоинтам
func (r *Router) notFound(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	w.Write([]byte(`{"type":"not_found","message":"Endpoint not found"}`))
}

// loggingMiddleware логирует входящие запросы
func (r *Router) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		start := time.Now()

		// Создаем обертку для записи статуса ответа
		wrapped := &responseWrapper{ResponseWriter: w, statusCode: http.StatusOK}

		next.ServeHTTP(wrapped, req)

		duration := time.Since(start)

		// Простое логирование в stdout (в реальном проекте лучше использовать структурированные логи)
		println(time.Now().Format("2006-01-02 15:04:05"),
			req.Method, req.URL.Path,
			wrapped.statusCode,
			duration.String(),
			req.RemoteAddr)
	})
}

// corsMiddleware добавляет CORS заголовки
func (r *Router) corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if req.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, req)
	})
}

// timeoutMiddleware добавляет таймаут для запросов
func (r *Router) timeoutMiddleware(next http.Handler) http.Handler {
	return http.TimeoutHandler(next, 30*time.Second, `{"type":"timeout","message":"Request timeout"}`)
}

// responseWrapper оборачивает ResponseWriter для получения статус кода
type responseWrapper struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWrapper) WriteHeader(statusCode int) {
	rw.statusCode = statusCode
	rw.ResponseWriter.WriteHeader(statusCode)
}
