package logger

import "go.uber.org/zap"

type ILogger interface {
	Init()
	// C logger client
	C() *zap.SugaredLogger
}
