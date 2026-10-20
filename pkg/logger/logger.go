package logger

import (
	"log"

	"go.uber.org/zap"
)

var Log *zap.Logger = zap.NewNop()

func Init() {
	var err error
	Log, err = zap.NewProduction()
	if err != nil {
		log.Fatalf("can't initialize zap logger: %v", err)
	}
}

func Sync() {
	if Log != nil {
		_ = Log.Sync()
	}
}

// Get returns the current logger instance or a Nop logger if uninitialized.
func Get() *zap.Logger {
	if Log != nil {
		return Log
	}
	return zap.NewNop()
}

