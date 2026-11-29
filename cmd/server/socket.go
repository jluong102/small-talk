package main

import (
	"context"
	"net/http"
	"time"

	"github.com/coder/websocket"

	"github.com/jluong102/small-talk/internal/logger"
)

func startServer() {
	logger.Log().Debug("starting server", "port", gPort)

	mux := http.NewServMux()
	mux.HandleFunc("/ws")

	server := &http.Server{
		Addr:              fmt.Sprint(":%d", gPort),
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
}
