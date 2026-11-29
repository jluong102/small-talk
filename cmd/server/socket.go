package main

import (
	"context"
	"net/http"
	"os"
	"time"

	"github.com/coder/websocket"

	"github.com/jluong102/small-talk/internal/exitcodes"
	"github.com/jluong102/small-talk/internal/logger"
)

func startServer() {
	logger.Log().Debug("starting server", "port", gPort)

	mux := http.NewServeMux()
	mux.HandleFunc("/ws")

	server := &http.Server{
		Addr:              fmt.Sprint(":%d", gPort),
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Log().Error("server failed", "err", err)
		os.Exit(exitcodes.HTTP_SERVER_FAILED_ERROR)
	}
}
