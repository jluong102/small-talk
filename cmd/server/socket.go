package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/coder/websocket"

	"github.com/jluong102/small-talk/internal/exitcodes"
	"github.com/jluong102/small-talk/internal/logger"
	"github.com/jluong102/small-talk/internal/messages"
)

type Hub struct {
	mu      sync.RWMutex
	clients map[*websocket.Conn]struct{}
}

// Add connection
func (this *Hub) add(conn *websocket.Conn) {
	logger.Log().Debug("adding connection", "conn", conn)
	this.mu.Lock()
	this.clients[conn] = struct{}{}
	count := len(this.clients)
	this.mu.Unlock()

	logger.Log().Info("client connected", "active_clients", count)
}

// Remove connection
func (this *Hub) remove(conn *websocket.Conn) {
	logger.Log().Debug("closing connection", "conn", conn)
	this.mu.Lock()
	defer this.mu.Unlock()

	if _, found := this.clients[conn]; !found {
		logger.Log().Debug("failed to close non-existent connection")
		this.mu.Unlock()

		return
	}

	delete(this.clients, conn)
	count := len(this.clients)

	err := conn.CloseNow()

	if err != nil {
		logger.Log().Error("failed to close connecion", "error", err)
	} else {
		logger.Log().Info("client disconnected", "active_clients", count)
	}
}

// Send messages to clients
func (this *Hub) broadcast(ctx context.Context, conn *websocket.Conn, msgType websocket.MessageType, data []byte) {
	this.mu.Lock()

	targets := make([]*websocket.Conn, 0, len(this.clients))

	// Get list of targets
	for i := range this.clients {
		if i != conn {
			targets = append(targets, i)
		}
	}

	this.mu.Unlock()

	for _, i := range targets {
		writeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		err := i.Write(writeCtx, msgType, data)
		cancel()

		// Remove failed clients
		if err != nil {
			logger.Log().Error("failed to broadcase to client", "error", err)
			this.remove(i)
			i.CloseNow()
		}
	}
}

// Main websocket handler
func wsHandler(hub *Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
			OriginPatterns: []string{fmt.Sprintf("localhost:%d", gPort), fmt.Sprintf("127.0.0.1:%d", gPort)},
		})

		if err != nil {
			logger.Log().Error("websocket failed", "remote_address", r.RemoteAddr, "error", err)
			return
		}

		hub.add(conn)
		defer hub.remove(conn)

		ctx := r.Context()

		if err := sendInit(ctx, conn); err != nil { // Send initial connection payload to client
			logger.Log().Error("failed to send init conn message", "error", err)

			return
		}

		for {
			readCtx, cancel := context.WithTimeout(ctx, time.Minute)
			msgType, data, err := conn.Read(readCtx)
			cancel()

			if err != nil {
				if websocket.CloseStatus(err) == websocket.StatusNormalClosure || errors.Is(err, context.Canceled) {
					errors.Is(err, context.Canceled)

					return
				}

				logger.Log().Warn("read error", "remote_addr", r.RemoteAddr, "error", err)

				return
			}

			processEvent(ctx, conn, hub, msgType, data)
		}
	}
}

// Use to send init message to client
func sendInit(ctx context.Context, conn *websocket.Conn) error {
	writeCtx, cancelWrite := context.WithTimeout(ctx, 5*time.Second)
	defer cancelWrite()

	initMsg := messages.InitConnection{
		Connection: true,
		Room:       "N/A", // TODO: Fix
	}

	payload := &messages.BaseMessage{
		Type:    messages.INIT_CONN,
		Payload: initMsg,
	}

	jsonBytes, err := json.Marshal(payload)

	if err != nil {
		return err
	}

	return conn.Write(writeCtx, websocket.MessageText, jsonBytes)
}

func startServer() {
	logger.Log().Debug("starting server", "port", gPort)

	mux := http.NewServeMux()
	mux.HandleFunc("/ws", wsHandler(&Hub{
		clients: make(map[*websocket.Conn]struct{}),
	}))

	server := &http.Server{
		Addr:              fmt.Sprintf(":%d", gPort),
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	// Actually start server
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Log().Error("server failed", "err", err)
		os.Exit(exitcodes.HTTP_SERVER_FAILED_ERROR)
	}
}
