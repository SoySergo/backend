package logger

import (
	"strings"

	"github.com/SoySergo/backend/config"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Logger представляет собой интерфейс логгера
type Logger interface {
	Debug(msg string, fields ...zapcore.Field)
	Info(msg string, fields ...zapcore.Field)
	Warn(msg string, fields ...zapcore.Field)
	Error(msg string, fields ...zapcore.Field)
	Fatal(msg string, fields ...zapcore.Field)
	With(fields ...zapcore.Field) *zap.Logger
}

// NewLogger создает новый экземпляр логгера
func NewLogger(cfg *config.LoggerConfig, environment string) (*zap.Logger, error) {
	var level zapcore.Level
	if err := level.UnmarshalText([]byte(cfg.Level)); err != nil {
		return nil, err
	}

	// Определение формата логов по окружению
	encoding := strings.ToLower(cfg.Encoding)
	if encoding == "" {
		if environment == "production" {
			encoding = "json"
		} else {
			encoding = "console"
		}
	}

	// Настройка encoder'а
	encoderConfig := zapcore.EncoderConfig{
		TimeKey:        "timestamp",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		FunctionKey:    zapcore.OmitKey,
		MessageKey:     "message",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}

	// Для режима console используем цветное отображение уровней
	if encoding == "console" {
		encoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	} else {
		encoderConfig.EncodeLevel = zapcore.LowercaseLevelEncoder
	}

	zapConfig := zap.Config{
		Level:             zap.NewAtomicLevelAt(level),
		Development:       environment != "production",
		DisableCaller:     false,
		DisableStacktrace: environment == "development",
		Sampling:          nil,
		Encoding:          encoding,
		EncoderConfig:     encoderConfig,
		OutputPaths:       []string{cfg.OutputPath},
		ErrorOutputPaths:  []string{cfg.OutputPath},
	}

	logger, err := zapConfig.Build()
	if err != nil {
		return nil, err
	}

	logger.Info("Логгер инициализирован",
		zap.String("encoding", encoding),
		zap.String("level", cfg.Level))

	return logger, nil
}

// Field создает поле для логгера
func Field(key string, value interface{}) zapcore.Field {
	return zap.Any(key, value)
}
