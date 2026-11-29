/*
 * This is a singleton package
 * used for setting up a consistent
 * logger.
 */
package logger

import (
	"log/slog"
	"os"
)

var gLogger *slog.Logger

func Init(opts *slog.HandlerOptions) {
	gLogger = slog.New(slog.NewJSONHandler(os.Stdout, opts))
}

func Log() *slog.Logger {
	if gLogger == nil {
		Init(nil)
	}

	return gLogger
}
