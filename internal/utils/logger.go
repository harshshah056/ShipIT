package utils

import (
	"os"
	"path/filepath"
	"sync"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	logger *zap.SugaredLogger
	once   sync.Once
)

// InitLogger initializes the global logger
func InitLogger() *zap.SugaredLogger {
	once.Do(func() {
		config := zap.NewProductionConfig()
		config.EncoderConfig.TimeKey = "timestamp"
		config.EncoderConfig.EncodeTime = zapcore.TimeEncoderOfLayout(time.RFC3339)
		config.OutputPaths = []string{"stdout"}

		baseLogger, err := config.Build()
		if err != nil {
			panic(err)
		}
		logger = baseLogger.Sugar()
	})
	return logger
}

// GetLogger returns the global logger instance
func GetLogger() *zap.SugaredLogger {
	if logger == nil {
		return InitLogger()
	}
	return logger
}

// InitProjectLogger creates a logger that writes to both stdout and project log file
func InitProjectLogger(projectName string) (*zap.SugaredLogger, error) {
	logDir := "/opt/shipit/logs"
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return nil, err
	}

	logFile := filepath.Join(logDir, projectName+".log")

	config := zap.NewProductionConfig()
	config.EncoderConfig.TimeKey = "timestamp"
	config.EncoderConfig.EncodeTime = zapcore.TimeEncoderOfLayout(time.RFC3339)
	config.OutputPaths = []string{"stdout", logFile}

	baseLogger, err := config.Build()
	if err != nil {
		return nil, err
	}

	return baseLogger.Sugar(), nil
}

