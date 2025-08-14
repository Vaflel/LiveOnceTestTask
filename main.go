package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"LiveOnceTestTask/internal/config"
	"LiveOnceTestTask/internal/delivery/http/handlers"
	"LiveOnceTestTask/internal/delivery/http/router"
	"LiveOnceTestTask/internal/infrastructure/logger"
	"LiveOnceTestTask/internal/infrastructure/storage"
	"LiveOnceTestTask/internal/repository"
	"LiveOnceTestTask/internal/usecase"
)

func main() {
	// Загружаем конфигурацию
	cfg := config.Load()

	// Создаем асинхронный логгер
	asyncLogger := logger.NewAsyncLogger(100) // буфер на 100 сообщений
	defer asyncLogger.Close()

	// Создаем хранилище
	storage := storage.NewInMemoryStorage()

	// Создаем репозиторий
	taskRepo := repository.NewTaskRepository(storage)

	// Создаем use case
	taskUseCase := usecase.NewTaskUseCase(taskRepo, asyncLogger)

	// Создаем handlers
	taskHandler := handlers.NewTaskHandler(taskUseCase)

	// Создаем роутер
	r := router.NewRouter(taskHandler)

	// Создаем HTTP сервер
	server := &http.Server{
		Addr:         cfg.Address,
		Handler:      r,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  cfg.IdleTimeout,
	}

	// Запускаем сервер в отдельной горутине
	go func() {
		asyncLogger.Info("Starting server on " + cfg.Address)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Ожидаем сигнала завершения
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	asyncLogger.Info("Server is shutting down...")

	// Graceful shutdown с таймаутом
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		asyncLogger.Error("Server forced to shutdown: " + err.Error())
	}

	asyncLogger.Info("Server exited")
}
