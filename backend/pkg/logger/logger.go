package logger

import (
	"os"

	"promentor/pkg/proleadlogger"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var Log *zap.Logger = zap.NewNop()

func Init() {
	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.TimeKey = "ts"
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder

	stdoutCore := zapcore.NewCore(
		zapcore.NewJSONEncoder(encoderConfig),
		zapcore.AddSync(os.Stdout),
		zap.InfoLevel,
	)

	// Prolead Logger core (streams structured logs to Prolead Logger server)
	proleadCore := proleadlogger.NewZapCore(proleadlogger.Default(), zap.InfoLevel)

	combinedCore := zapcore.NewTee(stdoutCore, proleadCore)
	Log = zap.New(combinedCore, zap.AddCaller(), zap.AddStacktrace(zap.ErrorLevel))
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

