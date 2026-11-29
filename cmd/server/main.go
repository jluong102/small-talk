package main

import (
	"flag"
	"log/slog"

	"github.com/jluong102/small-talk/internal/logger"
)

// cmdline args
var (
	gPort  int
	gDebug bool
)

func setArgs() {
	flag.IntVar(&gPort, "port", 8888, "Port")
	flag.BoolVar(&gDebug, "debug", false, "Debug Mode")

	flag.Parse()
}

func main() {
	setArgs()
	opts := &slog.HandlerOptions{}

	if gDebug {
		opts.Level = slog.LevelDebug
		opts.AddSource = true
	}

	logger.Init(opts)
	logger.Log().Debug("debug mode enabled")

	startServer()
}
