// logger/logger.go
package logger

import (
	"os"

	"go.uber.org/zap"
)

// Logger определяет интерфейс для логирования.
// Это позволяет легко подменять реализации (например, для тестов).
type Logger interface {
	Debug(msg string, fields ...zap.Field)
	Info(msg string, fields ...zap.Field)
	Warn(msg string, fields ...zap.Field)
	Error(msg string, fields ...zap.Field)
	Fatal(msg string, fields ...zap.Field)
	Sync() error // Для сброса буферизованных логов, например, при завершении программы
}

// zapLogger - обёртка над *zap.Logger, реализующая наш интерфейс Logger.
type zapLogger struct {
	*zap.Logger
}

// Реализация интерфейса Logger для zapLogger
func (l *zapLogger) Debug(msg string, fields ...zap.Field) {
	l.Logger.Debug(msg, fields...)
}
func (l *zapLogger) Info(msg string, fields ...zap.Field) {
	l.Logger.Info(msg, fields...)
}
func (l *zapLogger) Warn(msg string, fields ...zap.Field) {
	l.Logger.Warn(msg, fields...)
}
func (l *zapLogger) Error(msg string, fields ...zap.Field) {
	l.Logger.Error(msg, fields...)
}
func (l *zapLogger) Fatal(msg string, fields ...zap.Field) {
	l.Logger.Fatal(msg, fields...)
}
func (l *zapLogger) Sync() error {
	return l.Logger.Sync()
}

// NewZapLoggerWithLevel создает новый экземпляр Logger на основе Zap с заданным уровнем и режимом.
func NewZapLoggerWithLevel(isDevelopment bool, level zap.AtomicLevel) (Logger, error) {
	var config zap.Config

	if isDevelopment {
		// Development config: цветной вывод, stacktraces для Warn и выше
		config = zap.NewDevelopmentConfig()
		config.Level = level
		// Убедиться, что уровень в конфиге соответствует переданному
		// config.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder // Уже по умолчанию в Dev
	} else {
		// Production config: JSON, stacktraces только для Error и выше
		config = zap.NewProductionConfig()
		config.Level = level
		// Можно настроить OutputPaths, ErrorOutputPaths если нужно
		// config.OutputPaths = []string{"stdout"}
		// config.ErrorOutputPaths = []string{"stderr"}
	}

	zap_logger, err := config.Build()
	if err != nil {
		return nil, err
	}

	return &zapLogger{zap_logger}, nil
}

// DefaultLogger предоставляет глобальный экземпляр логгера для простоты использования.
// В более сложных приложениях лучше внедрять Logger как зависимость.
var DefaultLogger Logger

// Инициализация DefaultLogger с базовыми настройками (до конфигурации).
// Это нужно, чтобы избежать паники при вызове logger.Info() до полной инициализации.
func init() {
	// Создаем базовый логгер на случай, если инициализация в main "упадет"
	// или если логгирование нужно до вызова NewZapLoggerWithLevel в main.
	// Используем InfoLevel и Production config как "безопасный" вариант по умолчанию.
	config := zap.NewProductionConfig()
	config.Level = zap.NewAtomicLevelAt(zap.InfoLevel)
	// Отключаем вывод в файл по умолчанию
	config.OutputPaths = []string{"stdout"}
	config.ErrorOutputPaths = []string{"stderr"}

	logger, err := config.Build()
	if err != nil {
		// Если даже это не удалось, используем NopLogger (не пишет никуда)
		// чтобы избежать паники при вызове logger.Info() и т.д.
		DefaultLogger = &zapLogger{zap.NewNop()}
		return
	}
	DefaultLogger = &zapLogger{logger}
}

// Удобные функции для логирования через DefaultLogger
func Debug(msg string, fields ...zap.Field) {
	if DefaultLogger != nil {
		DefaultLogger.Debug(msg, fields...)
	}
}
func Info(msg string, fields ...zap.Field) {
	if DefaultLogger != nil {
		DefaultLogger.Info(msg, fields...)
	}
}
func Warn(msg string, fields ...zap.Field) {
	if DefaultLogger != nil {
		DefaultLogger.Warn(msg, fields...)
	}
}
func Error(msg string, fields ...zap.Field) {
	if DefaultLogger != nil {
		DefaultLogger.Error(msg, fields...)
	}
}
func Fatal(msg string, fields ...zap.Field) {
	if DefaultLogger != nil {
		DefaultLogger.Fatal(msg, fields...)
	}
	// На случай, если Fatal не завершит программу (например, в тестах)
	os.Exit(1)
}
