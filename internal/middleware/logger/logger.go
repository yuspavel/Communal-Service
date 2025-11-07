package logger

import (
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var Logger *zap.Logger

func InitializeLogger() {
	/*if l, err := zap.NewDevelopment(); err != nil {
		fmt.Println("Failed to initialize logger", err)
		os.Exit(1)
	} else {
		Logger = l
	}*/

	config := zap.NewDevelopmentEncoderConfig()
	config.EncodeTime = zapcore.ISO8601TimeEncoder

	consoleEncoder := zapcore.NewConsoleEncoder(config)
	defaultConsoleLevel := zap.ErrorLevel

	core := zapcore.NewTee(zapcore.NewCore(consoleEncoder, zapcore.AddSync(os.Stdout), defaultConsoleLevel))

	Logger = zap.New(core)

}
