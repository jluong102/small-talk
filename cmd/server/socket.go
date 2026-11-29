package main

import (
	"github.com/coder/websocket"

	"github.com/jluong102/small-talk/logger"
)

func startServer() {
	logger.Log().Debug("starting server", "port", gPort)
}
