package logger

import (
	"fmt"
	"os"
	"path/filepath"
	"radius/internal/config"
	"strings"

	"gopkg.in/natefinch/lumberjack.v2"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type Logger struct {
	*zap.Logger
}

func New(cfg config.LogConfig) (*Logger, error) {
	level := zapcore.InfoLevel
	if err := level.Set(cfg.Level); err != nil {
		level = zapcore.InfoLevel
	}
	zapCfg := zap.NewProductionConfig()
	if cfg.Format == "console" {
		zapCfg = zap.NewDevelopmentConfig()
	}
	zapCfg.Level = zap.NewAtomicLevelAt(level)
	zapCfg.EncoderConfig.TimeKey = "time"
	zapCfg.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	if needsRotatingFile(cfg.Output) {
		log, err := buildRotatingLogger(zapCfg, cfg, level)
		if err != nil {
			return nil, err
		}
		return &Logger{Logger: log}, nil
	}
	outputPaths, errorOutputPaths, err := resolveOutputPaths(cfg)
	if err != nil {
		return nil, err
	}
	zapCfg.OutputPaths = outputPaths
	zapCfg.ErrorOutputPaths = errorOutputPaths
	log, err := zapCfg.Build(zap.AddCaller())
	if err != nil {
		return nil, err
	}
	return &Logger{Logger: log}, nil
}

func buildRotatingLogger(zapCfg zap.Config, cfg config.LogConfig, level zapcore.Level) (*zap.Logger, error) {
	filePath, err := ensureLogFile(cfg.File)
	if err != nil {
		return nil, err
	}

	encoder := zapcore.NewJSONEncoder(zapCfg.EncoderConfig)
	if cfg.Format == "console" {
		encoder = zapcore.NewConsoleEncoder(zapCfg.EncoderConfig)
	}

	fileWriter := zapcore.AddSync(&lumberjack.Logger{
		Filename:   filePath,
		MaxSize:    cfg.MaxSize,
		MaxBackups: cfg.MaxBackups,
		MaxAge:     cfg.MaxAge,
		Compress:   cfg.Compress,
	})

	cores := []zapcore.Core{zapcore.NewCore(encoder, fileWriter, level)}
	output := strings.ToLower(strings.TrimSpace(cfg.Output))
	if output == "both" {
		cores = append(cores, zapcore.NewCore(encoder, zapcore.AddSync(os.Stdout), level))
	}
	return zap.New(zapcore.NewTee(cores...), zap.AddCaller()), nil
}

func needsRotatingFile(output string) bool {
	output = strings.ToLower(strings.TrimSpace(output))
	return output == "file" || output == "both"
}

func resolveOutputPaths(cfg config.LogConfig) ([]string, []string, error) {
	output := strings.ToLower(strings.TrimSpace(cfg.Output))
	if output == "" {
		output = "stdout"
	}

	switch output {
	case "stdout":
		return []string{"stdout"}, []string{"stderr"}, nil
	case "file":
		filePath, err := ensureLogFile(cfg.File)
		if err != nil {
			return nil, nil, err
		}
		return []string{filePath}, []string{filePath}, nil
	case "both":
		filePath, err := ensureLogFile(cfg.File)
		if err != nil {
			return nil, nil, err
		}
		return []string{"stdout", filePath}, []string{"stderr", filePath}, nil
	default:
		return nil, nil, fmt.Errorf("unsupported log.output %q", cfg.Output)
	}
}

func ensureLogFile(filePath string) (string, error) {
	if strings.TrimSpace(filePath) == "" {
		filePath = "logs/app.log"
	}

	dir := filepath.Dir(filePath)
	if dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return "", fmt.Errorf("create log directory %q: %w", dir, err)
		}
	}
	return filePath, nil
}

func (l *Logger) Error(err error) zap.Field {
	return zap.Error(err)
}

func (l *Logger) String(key string, value string) zap.Field {
	return zap.String(key, value)
}
