package log

import (
	"github.com/arashrasoulzadeh/xli/internal/env"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// InitializeLog configures the global zap logger. Verbosity is set via
// the XLI_LOG_LEVEL environment variable (debug|info|warn|error|...),
// defaulting to info — per twelve-factor, config lives in the
// environment rather than being recompiled into the binary.
func InitializeLog() {
	cfg := zap.NewDevelopmentConfig()
	cfg.Level = zap.NewAtomicLevelAt(levelFromEnv())

	cfg.EncoderConfig.TimeKey = ""
	cfg.EncoderConfig.LevelKey = ""
	cfg.EncoderConfig.CallerKey = ""
	cfg.EncoderConfig.NameKey = ""       // logger name, if you use zap.Named
	cfg.EncoderConfig.StacktraceKey = "" // belt-and-suspenders, on top of AddStacktrace

	dev, _ := cfg.Build(
		zap.AddStacktrace(zapcore.FatalLevel),
	)
	zap.ReplaceGlobals(dev)
}

func levelFromEnv() zapcore.Level {
	lvl, err := zapcore.ParseLevel(env.String("LOG_LEVEL", "info"))
	if err != nil {
		return zapcore.InfoLevel
	}
	return lvl
}
