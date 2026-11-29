/*
 * This is a singleton package
 * used for setting up a consistent
 * logger. 
 */
package logger

import (
	"log/slog"
)

var gLogger *slog.Logger

func Init(opts *slog.HandlerOptions) {
	gLogger = slog.New(slog.NewJSONHandler(os.Stdout, opts))
}

func Info(msg string, args ...any) {
	if gLogger == nil {
		Init(nil)
	}

	gLogger.Info(msg, args)
}

func Warn(msg string, args ...any) {
	if gLogger == nil {
		Init(nil)
	}

	gLogger.Warn(msg, args)
}

func Error(msg string, args ...any) {
	if gLogger == nil {
		Init(nil)
	}

	gLogger.Error(msg, args)
}

func Debug(msg string, args ...any) {
	if gLogger == nil {
		Init(nil)
	}

	gLogger.Debug(msg, args)
}
