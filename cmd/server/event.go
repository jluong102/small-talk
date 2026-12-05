package main

import (
	"context"
	"encoding/json"

	"github.com/coder/websocket"

	"github.com/jluong102/small-talk/internal/logger"
	"github.com/jluong102/small-talk/internal/messages"
)

// Use this to handle ws events
func processEvent(ctx context.Context, hub *Hub, msgType websocket.MessageType, data []byte) {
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
		messageEvent(ctx, hub, decoded)
	}
}

// Handle standard message event
func messageEvent(ctx context.Context, hub *Hub, data *messages.BaseMessage) {
	inner, err := messages.ParseInnerPayload[messages.Message](data)

	if err != nil {
		// TODO: Add error
	}

	logger.Log().Info("message received", "data", inner)
}
