package logger

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type Config struct {
	Level  string `env:"LEVEL" envDefault:"debug"`
	Folder string `env:"FOLDER"`
}

type Logger struct {
	*zap.Logger
	file *os.File
}

func NewLogger(cfg Config) (*Logger, error) {
	zapLvl := zap.NewAtomicLevel()
	if err := zapLvl.UnmarshalText([]byte(cfg.Level)); err != nil {
		return nil, fmt.Errorf("unmarshal log level: %w", err)
	}

	zapConfig := zap.NewDevelopmentEncoderConfig()
	zapConfig.EncodeTime = func(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
		enc.AppendString(t.UTC().Format("2006-01-02T15:04:05.000000Z"))
	}

	zapEncoder := zapcore.NewConsoleEncoder(zapConfig)

	cores := []zapcore.Core{
		zapcore.NewCore(zapEncoder, zapcore.AddSync(os.Stdout), zapLvl),
	}

	var logFile *os.File
	if cfg.Folder != "" {
		if err := os.MkdirAll(cfg.Folder, 0o755); err != nil {
			return nil, fmt.Errorf("mkdir log folder: %w", err)
		}

		timestamp := time.Now().UTC().Format("2006-01-02T15-04-05.000000")
		logFilePath := filepath.Join(cfg.Folder, fmt.Sprintf("%s.log", timestamp))

		var err error
		logFile, err = os.OpenFile(logFilePath, os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			return nil, fmt.Errorf("open log file: %w", err)
		}
		cores = append(cores, zapcore.NewCore(zapEncoder, zapcore.AddSync(logFile), zapLvl))
	}

	zapLogger := zap.New(zapcore.NewTee(cores...), zap.AddCaller())

	return &Logger{
		Logger: zapLogger,
		file:   logFile,
	}, nil
}

// With returns a child logger with extra fields (shares the same output).
func (l *Logger) With(fields ...zap.Field) *Logger {
	return &Logger{Logger: l.Logger.With(fields...)}
}

func (l *Logger) Close() {
	_ = l.Logger.Sync()
	if l.file != nil {
		_ = l.file.Close()
	}
}

type ctxKey struct{}

func IntoContext(ctx context.Context, l *Logger) context.Context {
	return context.WithValue(ctx, ctxKey{}, l)
}

func FromContext(ctx context.Context) *Logger {
	log, ok := ctx.Value(ctxKey{}).(*Logger)
	if !ok {
		panic("no logger in context")
	}

	return log
}
