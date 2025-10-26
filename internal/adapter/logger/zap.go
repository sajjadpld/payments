package logger

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"os"
	"payments/config"
	"payments/internal/adapter/registry"
)

var mappedLogLevels = map[string]zapcore.Level{
	"debug": zapcore.DebugLevel,
	"info":  zapcore.InfoLevel,
	"warn":  zapcore.WarnLevel,
	"error": zapcore.ErrorLevel,
	"fatal": zapcore.FatalLevel,
}

type logger struct {
	service config.Service
	config  config.Logger
	zap     *zap.SugaredLogger
}

func New(registry registry.IRegistry) ILogger {
	client := new(logger)
	registry.Parse(&client.service)
	registry.Parse(&client.config)

	return client
}

func (l *logger) Init() {
	stdoutWriter := zapcore.Lock(os.Stdout)
	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	stdoutCore := zapcore.NewCore(zapcore.NewJSONEncoder(encoderConfig), stdoutWriter, getLogLevel(l.config))

	l.zap = zap.New(stdoutCore, zap.AddCaller(), zap.AddCallerSkip(1), zap.AddStacktrace(zapcore.ErrorLevel)).Sugar()
	l.zap.With("AppName", l.service.Name).With("LoggerName", "ZapLog")
}

func (l *logger) C() *zap.SugaredLogger {
	return l.zap
}

// HELPERS

func getLogLevel(config config.Logger) zapcore.Level {
	level, exists := mappedLogLevels[config.LogLevel]
	if !exists {
		return zapcore.ErrorLevel
	}
	return level
}
