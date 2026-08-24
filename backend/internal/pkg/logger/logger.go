package logger

import (
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// L 全局 logger，业务代码使用 logger.L.Info(...)
var L *zap.Logger

// Init 初始化 logger
// level: debug / info / warn / error
func Init(level string) {
	encoderCfg := zap.NewProductionEncoderConfig()
	encoderCfg.TimeKey = "ts"
	encoderCfg.EncodeTime = zapcore.ISO8601TimeEncoder
	encoderCfg.EncodeLevel = zapcore.CapitalLevelEncoder

	var lvl zapcore.Level
	_ = lvl.UnmarshalText([]byte(level))

	core := zapcore.NewCore(
		zapcore.NewJSONEncoder(encoderCfg),
		zapcore.AddSync(os.Stdout),
		lvl,
	)

	L = zap.New(core, zap.AddCaller(), zap.AddStacktrace(zapcore.ErrorLevel))
}

// Sync flush 日志，进程退出前调用
func Sync() {
	if L != nil {
		_ = L.Sync()
	}
}
