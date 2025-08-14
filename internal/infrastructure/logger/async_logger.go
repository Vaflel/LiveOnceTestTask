package logger

import (
	"encoding/json"
	"fmt"
	"log"
	"time"
)

// LogLevel представляет уровень логирования
type LogLevel string

const (
	LevelInfo  LogLevel = "INFO"
	LevelWarn  LogLevel = "WARN"
	LevelError LogLevel = "ERROR"
	LevelDebug LogLevel = "DEBUG"
)

// LogEntry представляет запись в логе
type LogEntry struct {
	Level     LogLevel               `json:"level"`
	Message   string                 `json:"message"`
	Timestamp time.Time              `json:"timestamp"`
	Context   map[string]interface{} `json:"context,omitempty"`
}

// AsyncLogger представляет асинхронный логгер
type AsyncLogger struct {
	logChan chan LogEntry
	done    chan bool
}

// NewAsyncLogger создает новый асинхронный логгер
func NewAsyncLogger(bufferSize int) *AsyncLogger {
	logger := &AsyncLogger{
		logChan: make(chan LogEntry, bufferSize),
		done:    make(chan bool, 1),
	}

	// Запускаем горутину для обработки логов
	go logger.processLogs()

	return logger
}

// processLogs обрабатывает логи в отдельной горутине
func (l *AsyncLogger) processLogs() {
	for {
		select {
		case entry := <-l.logChan:
			l.writeLog(entry)
		case <-l.done:
			// Обрабатываем оставшиеся логи перед завершением
			for {
				select {
				case entry := <-l.logChan:
					l.writeLog(entry)
				default:
					return
				}
			}
		}
	}
}

// writeLog записывает лог в stdout
func (l *AsyncLogger) writeLog(entry LogEntry) {
	jsonData, err := json.Marshal(entry)
	if err != nil {
		log.Printf("Failed to marshal log entry: %v", err)
		return
	}
	fmt.Println(string(jsonData))
}

// log отправляет запись в канал логирования
func (l *AsyncLogger) log(level LogLevel, message string, context map[string]interface{}) {
	entry := LogEntry{
		Level:     level,
		Message:   message,
		Timestamp: time.Now(),
		Context:   context,
	}

	select {
	case l.logChan <- entry:
		// Успешно отправлено
	default:
		// Канал переполнен, записываем напрямую
		log.Printf("Log channel full, writing directly: %s - %s", level, message)
		l.writeLog(entry)
	}
}

// Info записывает информационный лог
func (l *AsyncLogger) Info(message string) {
	l.log(LevelInfo, message, nil)
}

// InfoWithContext записывает информационный лог с контекстом
func (l *AsyncLogger) InfoWithContext(message string, context map[string]interface{}) {
	l.log(LevelInfo, message, context)
}

// Warn записывает предупреждение
func (l *AsyncLogger) Warn(message string) {
	l.log(LevelWarn, message, nil)
}

// WarnWithContext записывает предупреждение с контекстом
func (l *AsyncLogger) WarnWithContext(message string, context map[string]interface{}) {
	l.log(LevelWarn, message, context)
}

// Error записывает ошибку
func (l *AsyncLogger) Error(message string) {
	l.log(LevelError, message, nil)
}

// ErrorWithContext записывает ошибку с контекстом
func (l *AsyncLogger) ErrorWithContext(message string, context map[string]interface{}) {
	l.log(LevelError, message, context)
}

// Debug записывает отладочную информацию
func (l *AsyncLogger) Debug(message string) {
	l.log(LevelDebug, message, nil)
}

// DebugWithContext записывает отладочную информацию с контекстом
func (l *AsyncLogger) DebugWithContext(message string, context map[string]interface{}) {
	l.log(LevelDebug, message, context)
}

// LogTaskAction логирует действие с задачей
func (l *AsyncLogger) LogTaskAction(action, taskID string, additionalContext map[string]interface{}) {
	context := map[string]interface{}{
		"action":  action,
		"task_id": taskID,
	}

	// Объединяем контексты
	for k, v := range additionalContext {
		context[k] = v
	}

	l.InfoWithContext("Task action performed", context)
}

// Close закрывает логгер
func (l *AsyncLogger) Close() {
	l.done <- true
}
