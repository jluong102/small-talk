package main

import (
	"context"
	"encoding/json"

	"github.com/coder/websocket"

	"github.com/jluong102/small-talk/internal/logger"
	"github.com/jluong102/small-talk/internal/messages"
)

// Use this to handle ws events
func processEvent(ctx context.Context, conn *websocket.Conn, hub *Hub, msgType websocket.MessageType, data []byte) {
	decoded := new(messages.BaseMessage)

	err := json.Unmarshal(data, decoded)

	if err != nil {

	} else if decoded.Type == "" {
		// TODO: Add error here
	}

	logger.Log().Debug("event received", "event", decoded.Type)

	// Cycle possible events
	switch decoded.Type {
	case messages.MESSAGE:
		messageEvent(ctx, conn, hub, msgType, decoded, data)
	}
}

// Handle standard message event
func messageEvent(ctx context.Context, conn *websocket.Conn, hub *Hub, msgType websocket.MessageType, data *messages.BaseMessage, raw []byte) {
	inner, err := messages.ParseInnerPayload[messages.Message](data)

	if err != nil {
		logger.Log().Error("failed to process message event", "error", err)

		return
	} else if _, err = inner.ValidateMessage(); err != nil {
		logger.Log().Error("failed to validate payload", "error", err)

		return
	}

	logger.Log().Info("message received", "data", inner)
	hub.broadcast(ctx, conn, msgType, raw)
}
