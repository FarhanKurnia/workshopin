package logger

import (
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Log is the global sugared logger instance.
var Log *zap.SugaredLogger

// New creates a new SugaredLogger based on the environment.
// If env is "local", a development logger with human-friendly output is used.
// Otherwise, a production logger with JSON output is used.
func New(env string) *zap.SugaredLogger {
	var zapLogger *zap.Logger

	if env == "local" {
		config := zap.NewDevelopmentConfig()
		config.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
		config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
		config.OutputPaths = []string{"stdout"}
		zapLogger, _ = config.Build()
	} else {
		config := zap.NewProductionConfig()
		config.EncoderConfig.TimeKey = "timestamp"
		config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
		config.OutputPaths = []string{"stdout"}
		config.ErrorOutputPaths = []string{"stderr"}
		zapLogger, _ = config.Build()
	}

	// Skip caller info in production for performance; keep it in development.
	if env != "local" {
		zapLogger = zapLogger.WithOptions(zap.AddCallerSkip(1))
	}

	Log = zapLogger.Sugar()
	return Log
}

// Sync flushes any buffered log entries. Should be called before app shutdown.
func Sync() {
	if Log != nil {
		_ = Log.Sync()
	}
}

// Fatalf logs a fatal message and exits. Used as a convenience wrapper.
func Fatalf(template string, args ...interface{}) {
	if Log != nil {
		Log.Fatalf(template, args...)
	}
	os.Exit(1)
}
